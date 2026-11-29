// Package browser launches isolated, visible Chromium sessions for explicitly
// configured provider-owned web applications.
package browser

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/target"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/remote"

	"github.com/nkiyohara/corresync/internal/filelock"
	"github.com/nkiyohara/corresync/internal/session"
)

// ErrBrowserSessionUnavailable is a content-free liveness signal. Provider
// adapters translate it to their typed authentication boundary instead of
// reusing an authorization snapshot after the owning browser has exited.
var ErrBrowserSessionUnavailable = errors.New("browser-owned session is unavailable")

// Options define the browser-owned authentication boundary.
type Options struct {
	Origin            string
	AdditionalOrigins []string
	StartURL          string
	ProfileDir        string
	Executable        string
	Headless          bool
	// BrowserOwnedOnly disables the Outlook network authorization observer.
	// Closed semantic DOM drivers use this mode so cookies, bearer tokens, and
	// browser storage remain exclusively inside the browser process.
	BrowserOwnedOnly bool
}

// Browser owns a Chromium process, target, observer, and session manager.
type Browser struct {
	context         context.Context
	cancelContext   context.CancelFunc
	cancelAllocator context.CancelFunc
	sessions        *session.Manager
	sessionErrors   chan error
	sessionErrorMu  sync.Mutex
	sessionError    error
	allowedOrigins  map[string]struct{}
	interactionMu   sync.Mutex
	teamsState      *teamsBrowserState
	closeOnce       sync.Once
	closeErr        error
	profileLock     *filelock.Lock
}

// Launch opens a visible, isolated browser and navigates to Outlook Web. It
// returns before authentication completes; call WaitForSession afterward.
func Launch(parent context.Context, options Options) (*Browser, error) {
	if err := validateOptions(options); err != nil {
		return nil, err
	}
	if !options.Headless {
		if err := RequireGraphicalSession(); err != nil {
			return nil, err
		}
	}
	executable, err := ResolveExecutable(options.Executable)
	if err != nil {
		return nil, err
	}

	var manager *session.Manager
	if !options.BrowserOwnedOnly {
		manager, err = session.NewManager(options.Origin)
		if err != nil {
			return nil, err
		}
	}
	profileLock, err := prepareProfile(parent, options.ProfileDir)
	if err != nil {
		return nil, err
	}
	execOptions := allocatorOptions(executable, options.ProfileDir, options.Headless)
	observation := &networkObservation{}
	if manager != nil {
		execOptions = append(execOptions, chromedp.WithDialer(observation.dial))
	}
	allocatorContext, cancelAllocator := chromedp.NewExecAllocator(parent, execOptions...)
	browserContext, cancelContext := chromedp.NewContext(allocatorContext)
	instance := &Browser{
		profileLock:     profileLock,
		context:         browserContext,
		cancelContext:   cancelContext,
		cancelAllocator: cancelAllocator,
		sessions:        manager,
		sessionErrors:   make(chan error, 1),
		allowedOrigins:  allowedBrowserOrigins(options),
	}
	if manager != nil {
		observation.observer = newRequestObserver(manager, instance.reportSessionError)
		if err := chromedp.Do(browserContext); err != nil {
			_ = instance.Close()
			return nil, launchFailure(parent, "start the browser", err)
		}
		observation.bind(chromedp.FromContext(browserContext).Target.SessionID)
		if _, err := chromedp.Call(browserContext, network.Enable, network.EnableParams{}); err != nil {
			_ = instance.Close()
			return nil, fmt.Errorf("start browser network observer: %w", err)
		}
	}
	loginURL := options.StartURL
	if loginURL == "" {
		loginURL = strings.TrimSuffix(options.Origin, "/") + "/mail/"
	}
	if err := openLoginPage(browserContext, loginURL, options.Headless); err != nil {
		_ = instance.Close()
		return nil, launchFailure(parent, "open the sign-in page", err)
	}
	closeRestoredPages(browserContext)
	return instance, nil
}

func openLoginPage(ctx context.Context, loginURL string, headless bool) error {
	if !headless {
		return chromedp.Do(ctx, chromedp.Navigate(loginURL))
	}
	// The headless login views cannot show or dismiss Chromium's native
	// authenticator prompt. Reject the unavailable operation before the
	// provider can get stuck waiting for that prompt.
	return chromedp.Do(ctx, chromedp.Func(func(ctx context.Context, target *chromedp.Target) error {
		_, err := cdp.Call(ctx, target, page.AddScriptToEvaluateOnNewDocument, page.AddScriptToEvaluateOnNewDocumentParams{
			Source: `(() => {
				if (typeof CredentialsContainer === "undefined") return;
				const originalGet = CredentialsContainer.prototype.get;
				Object.defineProperty(CredentialsContainer.prototype, "get", {
					value: function get(options) {
						if (options?.publicKey != null) {
							return Promise.reject(new DOMException(
								"Passkey sign-in is unavailable in this login view.", "NotAllowedError"
							));
						}
						return Reflect.apply(originalGet, this, arguments);
					}
				});
			})();`,
		})
		return err
	}), chromedp.Navigate(loginURL))
}

// launchFailure keeps a failed browser start readable. When Chromium cannot
// start, its whole crash output and stack trace arrive inside the error; a
// person needs the cause in one line, and the sandbox case has fixed guidance.
func launchFailure(parent context.Context, step string, err error) error {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%s: %w", step, err)
	}
	if errors.Is(classifyProbeError(parent, err, runtime.GOOS), ErrLinuxSandboxUnavailable) {
		return fmt.Errorf("%s: %w", step, ErrLinuxSandboxUnavailable)
	}
	detail, _, _ := strings.Cut(strings.TrimSpace(err.Error()), "\n")
	const limit = 200
	if len(detail) > limit {
		detail = strings.ToValidUTF8(detail[:limit], "") + "…"
	}
	return fmt.Errorf("%s: %s", step, detail)
}

// closeRestoredPages closes the tabs Chromium reopens from the profile's
// previous run. They would otherwise pile up on every launch of a reused
// profile and can leave the owned tab hidden behind them. Failures are left
// alone: a stray tab is not worth failing a launch.
func closeRestoredPages(browserContext context.Context) {
	owned := chromedp.FromContext(browserContext)
	if owned == nil || owned.Target == nil || owned.Browser == nil {
		return
	}
	bounded, cancel := context.WithTimeout(browserContext, 3*time.Second)
	defer cancel()
	pages, err := chromedp.Targets(bounded)
	if err != nil {
		return
	}
	for _, info := range pages {
		if info.Type == "page" && info.TargetID != owned.Target.TargetID {
			_, _ = cdp.Call(bounded, owned.Browser, target.CloseTarget, target.CloseTargetParams{TargetID: info.TargetID})
		}
	}
}

func allocatorOptions(executable, profileDirectory string, headless bool) []chromedp.ExecAllocatorOption {
	options := append(
		[]chromedp.ExecAllocatorOption{},
		chromedp.DefaultExecAllocatorOptions[:]...,
	)
	return append(
		options,
		// Preserve the existing loopback transport across the API migration.
		remote.WebSocket,
		chromedp.Flag("remote-debugging-address", "127.0.0.1"),
		chromedp.ExecPath(executable),
		// chromedp otherwise adds --no-sandbox implicitly for root processes.
		chromedp.Flag("no-sandbox", false),
		chromedp.UserDataDir(profileDirectory),
		chromedp.Flag("headless", headless),
		chromedp.Flag("disable-gpu", false),
		chromedp.NoFirstRun,
		chromedp.NoDefaultBrowserCheck,
	)
}

// WaitForSession waits for an authorized first-party Outlook Web request.
func (browser *Browser) WaitForSession(ctx context.Context) (session.Credentials, error) {
	if err := ctx.Err(); err != nil {
		return session.Credentials{}, err
	}
	if current, err := browser.CurrentSession(); !errors.Is(err, session.ErrNotReady) {
		return current, err
	}
	if browser.sessions == nil {
		return session.Credentials{}, errors.New(
			"authorization observation is disabled for this browser",
		)
	}
	select {
	case <-ctx.Done():
		return session.Credentials{}, ctx.Err()
	case <-browser.context.Done():
		return session.Credentials{}, ErrBrowserSessionUnavailable
	case failure := <-browser.sessionErrors:
		return session.Credentials{}, failure
	case <-browser.sessions.Ready():
		return browser.CurrentSession()
	}
}

func (browser *Browser) reportSessionError(failure error) {
	if browser == nil || failure == nil {
		return
	}
	browser.sessionErrorMu.Lock()
	if browser.sessionError == nil {
		browser.sessionError = failure
	}
	browser.sessionErrorMu.Unlock()
	select {
	case browser.sessionErrors <- failure:
	default:
	}
}

// CurrentSession returns the current browser-observed authorization snapshot
// without waiting for a new request.
func (browser *Browser) CurrentSession() (session.Credentials, error) {
	browser.sessionErrorMu.Lock()
	failure := browser.sessionError
	browser.sessionErrorMu.Unlock()
	if failure != nil {
		return session.Credentials{}, failure
	}
	if browser.sessions == nil {
		return session.Credentials{}, errors.New(
			"authorization observation is disabled for this browser",
		)
	}
	return browser.sessions.Current()
}

// Apply applies the newest browser-observed credentials to an exact-origin
// request without exposing them to callers.
func (browser *Browser) Apply(request *http.Request) error {
	if browser == nil || browser.context == nil {
		return ErrBrowserSessionUnavailable
	}
	select {
	case <-browser.context.Done():
		return ErrBrowserSessionUnavailable
	default:
	}
	if browser.sessions == nil {
		return errors.New(
			"authorization observation is disabled for this browser",
		)
	}
	return browser.sessions.Apply(request)
}

// Close gracefully closes the target and its owned browser process once.
func (browser *Browser) Close() error {
	browser.closeOnce.Do(func() {
		browser.closeErr = chromedp.Cancel(browser.context)
		browser.cancelContext()
		browser.cancelAllocator()
		if browser.profileLock != nil {
			browser.closeErr = errors.Join(browser.closeErr, browser.profileLock.Close())
		}
	})
	return browser.closeErr
}

func validateOptions(options Options) error {
	if options.ProfileDir == "" {
		return errors.New("browser profile directory is required")
	}
	if !filepath.IsAbs(options.ProfileDir) {
		return errors.New("browser profile directory must be absolute")
	}
	if strings.ContainsAny(options.Executable, "\r\n\x00") {
		return errors.New("browser executable contains a forbidden character")
	}
	if _, err := session.NewManager(options.Origin); err != nil {
		return fmt.Errorf("validate browser origin: %w", err)
	}
	allowed := allowedBrowserOrigins(options)
	for _, origin := range options.AdditionalOrigins {
		if _, err := session.NewManager(origin); err != nil {
			return fmt.Errorf("validate additional browser origin: %w", err)
		}
	}
	if options.StartURL != "" {
		target, err := url.Parse(options.StartURL)
		if err != nil || target.User != nil ||
			strings.ContainsAny(options.StartURL, "\r\n\x00") {
			return errors.New("browser start URL is malformed")
		}
		if _, exists := allowed[browserRequestOrigin(target)]; !exists {
			return errors.New("browser start URL is outside the approved origins")
		}
	}
	return nil
}

func allowedBrowserOrigins(options Options) map[string]struct{} {
	result := make(map[string]struct{}, 1+len(options.AdditionalOrigins))
	for _, raw := range append([]string{options.Origin}, options.AdditionalOrigins...) {
		parsed, err := url.Parse(raw)
		if err == nil {
			if origin := browserRequestOrigin(parsed); origin != "" {
				result[origin] = struct{}{}
			}
		}
	}
	return result
}

func browserRequestOrigin(target *url.URL) string {
	if target == nil || target.Scheme != "https" || target.Host == "" ||
		target.User != nil {
		return ""
	}
	return "https://" + strings.ToLower(target.Host)
}
