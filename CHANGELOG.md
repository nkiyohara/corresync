# Changelog

All notable user-facing changes are recorded here. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## 0.10.2 - 2026-11-29

- Fix a hang during headless Outlook Web sign-in when the provider requests a
  passkey. The browser returns an error promptly, allowing the provider to
  offer another method if your organization allows it.

See the [release notes](docs/releases/v0.10.2.md).

## 0.10.1 - 2026-11-27

- Start first sign-in from an agent on a supported desktop. Review new or
  changed destinations in the local Corresync dialog before signing in.
- An interactive CLI upgrade offers to refresh installed managed Skills.
  The running release supplies its matching Skill, including after a binary-only
  update. Corresync preserves edited copies and reports when a reload is needed.

See the [release notes](docs/releases/v0.10.1.md).

## 0.10.0 - 2026-11-25

- Rewrite the command line in plain language: grouped `corr --help`, shorter
  command and flag help with examples, clearer previews and empty results, and
  errors that say what happened and what to run next. Command names, flags,
  JSON output, and exit statuses are unchanged.
- `corr setup` starts with your email address, offers the other ways to connect
  when nothing is found, and explains what a connection needs before asking
  for it. `corr settings` no longer leaves cancelled prompts on screen.
- An AI agent can ask to sign you in: the new `account_sign_in` MCP tool makes
  your MCP client ask you, names the sign-in page, and starts the usual browser
  sign-in only if you accept. It works for accounts you already signed in to
  from the terminal with the same connection settings (ADR 0039).
- The forwarded login view shows its state and the time left, has a Paste
  button, relays pointer movement, and skips unchanged frames. `--host` needs
  0.10.0 on both computers.
- `corr auth login` prints the page it will sign in to before anything opens.
  `corr auth status` shows a sign-in that is still in progress.
- Fix OAuth providers reporting "outcome unknown" for a write that was never
  sent when a token was revoked during sleep; they now ask you to sign in.
- `corr update check` asks again instead of repeating a cached failure, and
  says why a check failed.
- Update all dependencies; generate the compatibility tables from one catalog
  checked against the code; add opt-in live observation harnesses.
- The private daemon protocol is now 33; the MCP catalog has 72 tools.
- Deprecation: the `corresync` command name will be removed in 0.11.0. Use
  `corr`. Running `corresync` on a terminal prints a notice.

See the [release notes](docs/releases/v0.10.0.md) for details and limits.

## 0.9.5 - 2026-11-25

- Fix sign-in on hosts without a display. The forwarded login view (`--web`
  and `--host`) never completed in 0.9.1 through 0.9.4, because the client
  rejected every screen frame the daemon returned. On Linux without a display,
  `corr auth login` now uses that view by itself.
- In the login view, Enter now submits sign-in forms, and a page that redirects
  while its picture is taken no longer stalls the login. Signing in again with
  a saved browser profile was the common case that hung.
- A new `corr auth login` replaces an unfinished login for the same account, a
  dropped terminal or SSH connection cancels it, and the terminal prints why a
  login failed. `--host` finds `corr` in the usual install directories.
- Saving a draft now reports the To, Cc, and subject the provider resolved, and
  says when a reply leaves out people from the original message. Help and
  errors name `reply-all` (#221). The private daemon protocol is now 30.
- Pin Go 1.27.4 and the fixed gorilla/websocket revision for GO-2026-6859 and
  GO-2026-6278.
- Rewrite the README and the website in plainer language, in all five
  languages, and correct outdated statements found on the way.

See the [release notes](docs/releases/v0.9.5.md) for details and limits.

## 0.9.4 - 2026-11-06

- Fix Outlook Web search result windows so later pages and shrinking lookahead
  requests can reach matches beyond the first page (#195).
- Reject stalled searches and prevent contradictory terminal flags from
  presenting incomplete search results as exhausted.
- Add synthetic multi-page, cross-account, Japanese-query, archive-scope, and
  search-bound regression coverage; document remaining live-verification limits.
- Refresh direct and transitive Go libraries, including browser, SMTP, calendar,
  CLI parsing, and signature verification dependencies. Pin Go 1.27.3 and
  compatible analysis tools; macOS binaries require macOS 13 or later.

See the [release notes](docs/releases/v0.9.4.md) for validation and upgrade limits.

## 0.9.3 - 2026-10-27

- Expand Outlook Web draft/send attachments to 20 MiB per file and in total.
- Align approval and daemon payload bounds with encoded attachment/body sizes;
  retain aggregate approval memory bounds and exact preview/commit binding.
- Allow cross-account pagination beyond offset 400 within the existing workset.
- Distinguish stable releases from preview tracking and preserve package-manager
  upgrade guidance when preview selects a stable release.
- Keep unsupported upload routes explicit and reject large inputs before writes.

See the [release notes](docs/releases/v0.9.3.md) for limits and upgrade guidance.

## 0.9.2 - 2026-10-22

- Enable verified automatic installation for new standalone configurations,
  including interactive bare `corr`; preserve existing preferences.
- Coordinate verified replacement with config-scoped daemon shutdown/restart
  and run the requested command in the updated executable.
- Drain admitted requests before retiring obsolete daemon images; serialize
  installers and prevent an older CLI from replacing a newer owner.
- Preserve package-manager ownership and non-interactive/MCP exclusions.
- Report browser authorization observation failures in terminal and graphical
  login rather than leaving them pending (#202).
- Distinguish local logout from explicit account-scoped saved-browser storage
  clearing with `auth logout --account ALIAS --clear-browser` (#202).

See the [release notes](docs/releases/v0.9.2.md) for upgrade instructions and
compatibility limits.

## 0.9.1 - 2026-10-22

The 0.9 line is stable; future development and releases use main. The 0.8
maintenance line is closed. See the [release notes](docs/releases/v0.9.1.md)
for upgrade guidance, preview verification limits, and contributor credits.

The 0.9.0 tag was reserved but not published. Daemon-owned expiry now closes
abandoned login browsers even after an abrupt CLI disconnect.

### Remote graphical login

- Use `corr auth login --host HOST --account ALIAS` on your local computer, or
  `--web` on the remote host with the printed SSH forwarding instructions, to
  operate the dedicated Outlook Web browser graphically. The temporary UI is
  loopback-only, paired, bounded, and human-operated. The authenticated session
  stays remote. Real Mac-to-Linux provider login remains live-unobserved.

### Messaging previews

- Enable explicitly selected Teams Graph, Teams Web, and Mattermost routes
  through the existing guarded CLI/MCP contracts. These are preview features
  with live compatibility still unverified; Slack remains disabled.
- Keep missing release evidence visible and preserve the fixed Teams
  capability intersection, exact-account checks, and approval-bound writes.

### Per-account services

- Enable or disable each configured Mail, Calendar, Tasks, or Messaging service
  in account settings. Defaults remain enabled; disabled routes retain their
  settings but cannot authenticate or dispatch operations. Changes stop existing
  sessions and invalidate pending approvals. Schema v11 migrates to v12.

### Outlook Web attachment sends

- Accept the one response message per attachment that Outlook Web returns when
  `corr mail send` or `corr mail draft` attaches several files in one request.
  A send with more than one attachment previously stopped with an unknown
  outcome after the draft and all of its attachments were saved.
- Read the draft's new change key from the attachment identity in the last
  response message. A draft saved with attachments previously returned the
  change key from before attaching, which `corr mail send-draft` rejects as a
  changed draft and which a send would submit as a stale version.
- Reject attachment responses with a missing parent identity or change key, or
  a parent other than the exact draft being composed, before attempting send.
- A short, extra, partial, or different-parent attachment response still stops
  before the send with an unknown outcome; this does not add a new
  live-compatibility claim.

## 0.9.0-rc.8 - 2026-10-20

### Preview release scope

- Keep 0.9 in the preview channel pending maintainer testing on macOS and
  a separate final-release decision. No stable 0.9 tag is published.
- Keep all messaging routes disabled pending their existing evidence gates.
  Slack is removed from the planned cohort; use the existing Slack connector
  in your agent host. Teams live observations remain outstanding.
- Preserve exact-account approval, browser-owned authentication, and explicit
  capability limitations. This release adds no live-provider compatibility claim.

### Outlook Web attachment reads

- Allow `corr mail attachment --output` to save one Outlook Web attachment of
  up to 30 MiB. The previous 2 MiB bound, shared with sends, rejected ordinary
  decks and PDFs.
- Raise the Outlook Web response bound and the daemon IPC response bound to
  48 MiB so a 30 MiB attachment fits after base64 encoding.
- Keep sends, drafts and the MCP `mail_get_attachment` tools at 2 MiB, since
  MCP returns attachment content inline to the calling model. A larger MCP read
  fails with an error that names the CLI route and returns no content.
- Other providers keep the 2 MiB read bound.
- Advance the private daemon protocol so older session owners are replaced
  before serving the larger attachment reads.

### Dependencies

- Refresh compatible Go dependencies and the pinned mise GitHub Action.
- Upgrade chromedp to 0.21.0 and cdproto to 0.158.0 with typed browser actions
  and selectors. Preserve sandboxed browser-owned sessions and the existing
  loopback transport.
- Keep Outlook network observations synchronous and bound to the owned tab,
  without unbounded event subscription queues. Bound event parsing and pending
  request state; other provider sessions never install the observer.

## 0.9.0-rc.7 - 2026-10-16

### Outlook saved drafts and security

- Correct Outlook Web saved-draft reads, recipient shapes, and submission through
  the provider's version-bound update operation. Stale or conflicting drafts
  fail without sending, and ambiguous outcomes remain non-retryable.
- Add synthetic contracts for rejected and uncertain draft-send outcomes; this
  does not add a new live-compatibility claim.
- Update the Go toolchain to 1.26.9, gRPC to 1.83.2, and golang.org/x/net to
  0.60.0 to address the reachable security advisories in the previous baseline.
- Refresh compatible Go dependencies and pinned CI actions. Keep the current
  browser automation API and group future chromedp upgrades separately.

## 0.9.0-rc.6 - 2026-09-07

### Authentication usability

- Minimize the dedicated Outlook window after successful browser login when
  supported, retaining the same browser-owned session for CLI and MCP use.
- Keep terminal login input in raw mode throughout the interaction, restore
  terminal settings on exit, and render newlines correctly. Arrow and function
  keys no longer unexpectedly leave password input or contaminate the menu.
- Show native button captions such as Next and Sign in instead of internal DOM
  IDs, while keeping editable form values out of the terminal projection.
- Fail promptly when a selected browser control has disappeared, and cancel
  the original terminal login session even when an action returns an error.
- Handle concurrent creation of an authentication lock on macOS without
  dropping either operation or weakening file-identity checks.
- Preserve the real terminal through accessible settings, repair incomplete
  account sessions, and retain existing sessions when queued login/logout is
  cancelled. Provider panics no longer leak active session leases.

### Authentication boundaries

- Apply the same release gates to ordinary and terminal authentication; private
  IPC callers cannot start terminal login from an MCP surface.
- Bind persisted OAuth grants to their exact provider endpoints, protocol, and
  Microsoft cloud, and suppress provider response content in OAuth errors.
  Grants saved by rc.5 and earlier require fresh explicit CLI authorization;
  background refresh never opens a browser or migrates an unbound grant.

### Mail, calendar, and tasks

- Preserve complete MIME bodies when flushing quoted-printable encoding,
  decode declared text charsets, and wrap base64 attachment lines correctly.
- Handle JMAP submission's implicit draft update, selected sender identity,
  and uploaded attachment shape; reject truncated JMAP body reads explicitly.
- Decode padded Gmail base64url, fetch external text bodies, and obtain label
  counts from the provider's detail response instead of inventing zero counts.
- Preserve approved calendar instants across timezone conversion and use
  observed Outlook calendar permissions. Outlook and Graph reject repeated
  local times that their offset-free write shape cannot disambiguate; use UTC
  for those instants. Correct CalDAV recurrence end dates and bound expansion.
- Refuse an Outlook attachment response that substitutes a different draft.
  Keep every recipient visible in terminal send and saved-draft reviews.
- Require reply/reply-all to be saved as drafts before sending, so resolved
  recipients are reviewed and the configured recipient limit is enforced.
  Use exact-version `mail send-draft` where supported, or the provider's UI.
- Enumerate complete bounded mail/task sources before global pagination,
  avoiding omissions and duplicates caused by provider-specific ordering.
- Preserve Google subtask parents on order-only moves, bind Todoist reminders
  into task versions, and implement bounded TickTick cross-list reads.
- Preserve no-replay error classification after a completed write when result
  assembly or execution-audit recording fails.

### Local tools and distribution

- Update the transitive gRPC dependency to 1.83.1, including the fix for
  excessive HTTP/2 receive-buffer memory overhead (GHSA-vp52-pcj8-j9qc).
- Avoid provider-neutral config nil dereferences and preserve sovereign cloud
  selection when cloning the default Graph calendar route.
- Quote printed shell commands literally, inspect exact Codex/Claude scoped
  launch arguments, and report uncertain host mutations accurately. Hosts
  exposing only ambiguous text cannot trigger automatic setup/repair.
- Enforce cumulative mixed-MBOX scan budgets and preserve original calendar
  timezone/context data in staged ICS objects. Rescanning an older staged ICS
  may conservatively report a changed object or identity conflict.
- Accept the public discovery Worker's current response schema in the browser.
- Allow successful Windows installer blank-line output and enforce download
  deadlines through response-body reads. Reject unsafe paths, links, duplicate
  entries, and invalid executable entries during release archive verification.
- Harden dormant messaging identity evidence, pagination, reactions, and
  delegated edit outcomes. Messaging release gates remain closed.

## 0.9.0-rc.5 - 2026-08-26

### Authentication and discovery

- Fail closed on generic 4xx and HTML responses during credential-free CalDAV
  and JMAP discovery, while preserving TLS, redirect, and no-authorization
  guarantees.
- Select the live-observed `outlook.cloud.microsoft` Microsoft 365 web origin,
  stop advertising the unsupported consumer Outlook Web authorization route,
  and report exact-origin or authorization-scheme mismatches promptly without
  exposing authorization values.
- Clean up failed terminal-login startup state so a retry creates a fresh
  browser interaction. Keep successful Outlook windows explicitly
  browser-owned, reuse their private provider session on later human-invoked
  login, and keep signed-out, MFA, consent, cancellation, and failure paths
  human-owned.

### MCP and configuration safety

- Validate mail, calendar, task, and messaging inputs before authenticated
  session resolution at both the daemon client and shared session backend.
- Give everyday settings updates an explicit global operation scope, retaining
  caller-bound, single-use, audited preview/commit and daemon restart behavior
  when no account is configured or the account catalog changes concurrently.

### CLI and daemon

- Return stable, path-free daemon status categories for missing, malformed,
  unreadable, unauthorized, incompatible, timed-out, and unreachable local
  session owners. JSON now distinguishes `ready` and `unavailable` without
  exposing IPC credentials or state paths.
- Fit guided settings forms to narrow, 80-column, 88-column, and wide
  terminals with a deterministic non-terminal fallback while preserving the
  accessible line-oriented mode.

## 0.9.0-rc.4 - 2026-08-21

### Account lifecycle

- Allow the final configured account to be removed through CLI settings or the
  caller-bound MCP preview/commit flow, clearing `default_account` and
  restarting into the provider-neutral empty configuration.
- Bind MCP account-add approval to its planned opaque identity so an empty
  configuration can be populated again without a surrogate default account.

## 0.9.0-rc.3 - 2026-08-21

### Crash diagnostics

- Preserve one private, bounded, replace-in-place crash record for CLI, MCP,
  detached daemon, request, monitor, and owned background panic boundaries.
  The record excludes panic values, raw errors, arguments, paths, identifiers,
  credentials, and provider content; explicit `corr feedback --last-error` can
  review it locally, while automatic public feedback remains ineligible.

## 0.9.0-rc.2 - 2026-08-21

### Fixed

- Keep the browser-owned Outlook Web session attached to the daemon lifetime
  after the interactive login request returns, so the first bounded read does
  not immediately require reauthentication.
- Compare projection authentication actions by value after daemon JSON
  transport, preserving structured partial failures instead of exposing an
  internal agenda consistency error.
- Sign each macOS `corr` binary once, copy its exact signed bytes to the finite
  `corresync` compatibility entry, and reject any release archive where the two
  commands differ.

## 0.9.0-rc.1 - 2026-08-18

### User-owned Google OAuth

- Make Gmail, Google Calendar, Google Meet event links, and Google Tasks
  available through an explicitly selected Desktop OAuth client in a Google
  Cloud project the signed-in human controls. Corresync-managed Google OAuth
  remains release-disabled and is never an automatic fallback.
- Add bounded Desktop-client JSON import into the OS keyring, guided setup for
  selecting Google services, transient client-credential resolution for code
  exchange and refresh, and configuration schema v11. Legacy Google routes
  fail closed instead of manufacturing the new credential consent.
- Publish a five-language setup guide and update Pages, the domain-only
  compatibility checker, security documentation, and agent-integration
  metadata. The adapters remain synthetic-contract covered and live-unobserved.

### Private saved queries

- Save bounded mail and calendar query definitions as private, owner-only,
  account-local state without persisting provider results or creating a shadow
  mailbox. Catalog size, definition count, fields, and file paths are closed
  and mechanically bounded.
- Execute every saved query against the selected provider and report explicit
  live freshness. An unavailable provider returns a typed failure instead of a
  stale successful page.
- Require explicit CLI approval or caller-bound MCP preview/commit for local
  definition changes. Saved queries cannot enable monitoring, notifications,
  agent dispatch, or data egress.

### Explicit authentication recovery

- Return one typed recovery action for the exact account and service when a
  read needs authentication, without starting login, reading a keyring, or
  accepting a credential through MCP.
- Resume only after the human completes the browser, terminal, MFA, or secure
  credential flow and the same service reports ready. Reads may retry once;
  writes always require a new preview and approval.
- Preserve provider and account selection, bound `Retry-After`, and keep
  cancellation, ambiguity, and unavailable terminal access explicit instead of
  silently switching routes.

### Release-gated messaging foundations

- Add provider-neutral message contracts and synthetic adapters for Teams
  Graph, Teams Web, Slack, and Mattermost behind the same typed application
  use cases used by CLI and MCP.
- Keep the immutable source-owned release gate closed before setup choices,
  catalogs, session construction, credential access, browser launch, or
  provider traffic. Messaging remains unavailable and unadvertised in this RC
  pending exact-revision live observation and approval.
- Bind consequential messaging writes to the exact account, workspace, actor,
  target version, payload, and caller through preview/commit. Code inclusion
  does not claim observed provider capability.

## 0.8.6 - 2026-08-18

### Account service selection

- Let guided setup choose mail, calendar, and task services independently for
  each account through one reviewed multi-select step, while preserving the
  deterministic non-interactive account commands.
- Derive only compatible provider routes from the selected services, show the
  resulting authentication boundary before account creation, and leave every
  unselected service unconfigured.

### TickTick tasks

- Add an explicit TickTick task route for bounded project and Inbox discovery,
  list/get/search, create, update, complete, delete, recurrence, checklists,
  labels, one assignee, ordering, date and zoned time, and deletion-aware
  snapshot polling. Unsupported reopen, reminder, and recurring-completion
  semantics fail closed.
- Add TickTick's documented confidential authorization-code exchange with
  `tasks:read` or `tasks:write`, HTTP Basic client authentication, no invented
  PKCE or refresh flow, and a separately consented external client-secret
  handle. Personal API tokens are not accepted, and unexpected refresh tokens
  are discarded.
- Introduce configuration schema v9, strict v8 migration, synthetic provider
  contracts, and an opt-in read-only live harness. Publish the available route
  naturally across all five Pages languages while retaining its
  live-unobserved evidence label.

### Approval-gated Google Tasks

- Add a bounded Google Tasks adapter for task-list discovery, task CRUD/state,
  ETag-conditional writes, subtasks, ordering, output-only source links, and
  deletion-aware `updatedMin` polling. Due values remain date-only and assigned
  task restrictions fail closed.
- Introduce an independent task-only Google OAuth profile with exactly
  `tasks.readonly` or `tasks`, verified account identity, and secret-free
  configuration schema v8. Migration from v7 preserves every route and cannot
  manufacture or smuggle a Google Tasks grant.
- Keep account setup, OAuth, keyring access, sessions, and provider traffic
  unreachable behind the existing production-approval gate. The code ships as
  deterministic, live-unobserved RC scaffolding and is not advertised as
  available.

### CalDAV VTODO tasks

- Add an independent CalDAV task route with VTODO-only collection discovery,
  bounded list/get/search, date/floating/zoned time, recurrence, alarms,
  RELATED-TO parents, categories, and explicit degradations for unsupported
  properties.
- Protect create, update, completion, reopen, and deletion with strong ETag
  conditions while preserving unknown iCalendar extensions on exact updates.
  Add RFC 6578 sync-token changes with one bounded invalid-token reset.
- Introduce secret-free configuration schema v7 and direct CLI setup for a
  separately consented external task credential. Migration from v6 preserves
  all existing routes and grants no new authority. Compatibility remains
  synthetic and live-unobserved.

### Resumable guided setup

- Make no-argument `corr setup` a current-state coordinator for optional
  user-local shell completion, the existing multi-account registration and
  authentication flow, detected agent selection, integration preview/apply,
  per-host verification, and a Ready / Needs attention / Optional later
  summary.
- Keep `corr setup ADDRESS`, JSON, piped, and non-TTY use deterministic and
  non-interactive. Re-running the guided flow skips configured accounts unless
  the user chooses to add another, and EOF, Escape, or interruption never
  approves a completion or agent-host change.
- Reuse the Charm `huh` forms and the existing typed integration lifecycle;
  setup does not install an agent, own provider logic, or introduce a second
  configuration writer.

### Generated native agent integrations

- Generate combined local MCP + Agent Skill packages for Codex/OpenAI, the
  shared Claude Code/GitHub Copilot CLI/VS Code plugin format, Gemini CLI, and
  Kiro IDE from one reviewed public bundle specification. Keep config-only
  metadata explicit for other editors and distinguish every thin package from
  the self-contained Claude Desktop MCPB.
- Render stable and preview release versions into a fresh staging tree, derive
  the MCPB and MCP Registry manifest from the same identity, and bind the
  registry entry to the exact MCPB SHA-256. CI now rejects generated drift and
  validates the portable Skill plus Claude plugin with pinned upstream tools.
- Keep integration packages local-only, credential-free, and unable to
  auto-approve writes. Hosted ChatGPT, Kiro Web, and remote sandboxes are
  explicitly unsupported by the local stdio packages.

### Local agent-host catalog and detection

- Add `corr integrations detect/list/show` with stable JSON, a typed catalog,
  and content-free local/SSH/WSL evidence. Detection is read-only, bounded,
  symlink-aware, cross-platform, and never executes an agent or reads its
  configuration or conversations.
- Distinguish installation evidence, connection inspection, support maturity,
  MCP/Skill/native-package capabilities, and selected-but-missing state. Render
  the technical support matrix from the same catalog and fail CI on drift.
- Route existing Codex, Claude Code, GitHub Copilot CLI, Gemini CLI, Qwen Code,
  and Qoder setup labels, official commands, adapter IDs, and verification argv
  through the catalog without changing their command contracts.

### iCloud guided onboarding

- Add a first-class `corr setup` preset that composes iCloud Mail and Calendar
  over the provider-neutral IMAP/SMTP and CalDAV routes. Detection uses Apple's
  documented address families or the complete verified Apple service-record
  set for a custom iCloud domain; it never relies on a display-name or suffix
  guess.
- Keep the app-specific password outside the Corresync process by handing the
  reviewed credential reference to an operating-system-owned secure prompt.
  Add a content-free status check that reports Mail and Calendar's last
  authenticated TLS/authorization state independently without reading folder,
  message, event, contact, or attachment metadata.
- Publish natural iCloud setup and provider guidance in English, Japanese,
  Simplified Chinese, Traditional Chinese, and Korean, with refreshed search
  descriptions and sitemap dates.

### Localized Pages

- Publish complete English, Japanese, Simplified Chinese, Traditional Chinese,
  and Korean journeys for every public Pages route, including localized setup,
  provider guidance, safety information, privacy disclosures, terms, copy
  controls, and compatibility-checker results.
- Add explicit language navigation, reciprocal `hreflang` and Open Graph locale
  metadata, and a 35-URL multilingual sitemap without automatic redirects or
  browser-language tracking. Extend the site verifier and Pages checks so every
  locale remains a complete, internally linked static artifact.

## 0.8.6-rc.5 - 2026-08-12

### Provider compatibility checker

- Use the Cloudflare Workers-supported manual redirect mode for fixed-origin
  DNS-over-HTTPS requests, while continuing to reject every redirect response.
  This restores live provider detection for domains outside the built-in
  catalog, including Microsoft 365 domains identified by public MX and
  Autodiscover records. Published standards records remain supporting evidence
  rather than overriding a recognized provider or an approval-closed route.

## 0.8.6-rc.4 - 2026-08-11

### Approval-gated Gmail API route

- Replace the staged Google mail transport with bounded Gmail API operations
  using the future `gmail.modify` scope while preserving search, selected
  reads, MIME attachments, drafts, send/reply/forward, labels, archive, and
  Trash. Immediate permanent deletion remains unavailable.
- Keep every Google account-add, login, keyring, session, and provider-network
  path disabled behind a release-owned constant while production OAuth
  approval is pending. RC inclusion does not activate the route and no runtime
  override exists.

### Private provider compatibility checker

- Add a beginner-facing compatibility checker that derives an address domain
  in the browser and sends only that domain in a request body. The local part
  is cleared, never transmitted or persisted, and the checker never starts
  authentication.
- Add a single-purpose Cloudflare Worker with a generated provider catalog,
  fixed DNS-over-HTTPS destination, strict CORS and request schema, bounded
  parsing, global rate limiting, no application cache or logs, typed route
  results, and adversarial DNS/redirect/SSRF fixtures.
- Make multiple isolated work and personal accounts, familiar address
  families, available routes, and the approval-pending Google status clear in
  Pages copy, setup guidance, SEO metadata, privacy disclosures, and terms.

## 0.8.6-rc.2 - 2026-08-03

### Explicit automatic feedback

- Add a default-off `feedback.auto_submit` setting for interactive CLI
  failures. Enabling requires an authenticated GitHub CLI and an explicit
  acknowledgement that the generated issue and GitHub username are public.
- Construct automatic reports from a smaller closed allowlist containing only
  validated build/platform atoms, installation method, command and flag names,
  a content-free fingerprint, and fixed error classes. Raw errors, values,
  paths, account/provider data, credentials, mail, and calendar data are not
  representable.
- Use the user's external `gh` authentication without reading or storing its
  token, impose a short deadline, and attempt each build/error fingerprint at
  most once. MCP cannot enable the setting; MCP, machine-output,
  configuration-management, and non-interactive commands never submit.

## 0.8.6-rc.1 - 2026-08-03

### Session owner reliability

- Derive the Unix session-owner socket and singleton lock from only the current
  user and config/state namespace, so shells and MCP hosts cannot start two
  owners merely because `XDG_RUNTIME_DIR` or `TMPDIR` differs.
- Authentically drain one owner left at a v0.8.5-and-earlier runtime location
  before moving it to the canonical endpoint. Detect an already split runtime
  before reading or rotating another credential and refuse to guess which
  owner is authoritative.
- Keep settings and daemon lifecycle guidance out of the former
  `daemon authorization failed` loop, while preserving fail-closed bearer,
  peer-identity, config-digest, and exact-generation checks.

## 0.8.5 - 2026-08-03

### Settings experience

- Replace the numbered settings menu with an arrow-key form organized around
  accounts, updates, safety, and browser sign-in; every choice explains its
  effect and shows the equivalent non-interactive command.
- Add a nested Accounts category containing account creation, the configured
  account list, and per-account graphical or terminal sign-in, rename, default,
  and removal actions. Removal reviews local state deletion and selects a
  replacement default when required; running session owners are stopped and
  restarted around account configuration changes.
- Add an accessible line-oriented mode through `CORRESYNC_ACCESSIBLE=true` and
  use Huh v2 for validated terminal selections and inputs.
- Expose everyday settings to MCP through read-only `settings_show` and the
  caller-bound `settings_update` / `settings_update_commit` approval pair;
  account aliases continue to use `account_rename` and its commit tool.
- Share validation, dependency handling, optimistic stale-write rejection, and
  atomic persistence between the interactive CLI and MCP settings paths.

## 0.8.5-rc.4 - 2026-08-03

### Guided settings

- Add `corr settings`, an interactive guided menu for renaming accounts,
  choosing the default account, update preferences, safety mode, and browser
  login timeout while retaining typed CLI commands for scripts.
- Point account and configuration views to the guided menu and show the exact
  direct account-rename command where the current alias is visible.

### Preview update reliability

- Fetch the same bounded window of 20 preview releases as four independently
  bounded pages so SBOM-rich release metadata cannot exceed one monolithic
  response limit.
- Apply the updater's trusted HTTPS redirect boundary to read-only release
  checks as well as verified installation.

## 0.8.5-rc.3 - 2026-08-03

### Terminal control semantics

- Treat checkbox, radio, and button-like HTML inputs as activations instead of
  text fields, and show checked state after each bounded browser interaction.

## 0.8.5-rc.2 - 2026-08-03

### Terminal Outlook login

- Wait for the initial terminal login page to become interactive instead of
  requiring a manual refresh after the browser starts.
- Follow form submissions through transient disabled controls and Microsoft
  sign-in progress pages until the next bounded interactive view is stable.

## 0.8.5-rc.1 - 2026-08-03

### Release channels

- Add a default `stable` and opt-in `preview` release channel, configurable
  with `corr config set updates.channel stable|preview` and used consistently
  by startup checks, explicit checks, and verified direct self-update.
- Give stable and preview releases the same signed artifact gates while keeping
  Homebrew, Scoop, WinGet, and native package catalogs stable-only; managed
  installs never receive a misleading preview upgrade command.
- Migrate schema-v4 configurations deterministically to the stable channel,
  isolate update caches by channel, compare prerelease versions with SemVer
  precedence, and refuse channel-switch downgrades.

### Outlook login

- Detect a missing Linux graphical session before attempting visible Outlook
  Web login and point SSH users to the account-specific `--terminal` command
  instead of exposing Chromium portal and Crashpad diagnostics.
- After a terminal-relay activation or form submission, wait for either an
  authenticated session or a changed bounded browser view; when neither is
  visible yet, explain how to refresh instead of silently redisplaying the
  same controls.

## 0.8.4 - 2026-07-30

### macOS release trust

- Sign both amd64 and arm64 macOS release binaries with the project's Apple
  Developer ID, hardened runtime, and secure timestamp, then require Apple
  notarization to be accepted before publication.
- Rebuild the macOS archives, platform-universal MCPB, SBOMs, package catalogs,
  and checksum inventory from the exact signed binaries so no unsigned Darwin
  executable can survive the release gate.
- Isolate Apple credentials in an ephemeral release keychain, keep them out of
  artifacts and logs, and retain GitHub Actions Sigstore provenance as a
  separate verification layer.

## 0.8.3 - 2026-07-30

### MCP Bundle distribution

- Publish one platform-universal `.mcpb` for local stdio installation on
  macOS, Linux, and Windows across amd64 and arm64.
- Package the exact verified release binaries, project and third-party
  licenses, Privacy Policy metadata, and local launchers without adding a
  hosted relay, remote MCP endpoint, credential field, or Docker image.
- Add deterministic bundle construction, manifest and binary identity checks,
  per-bundle SPDX/CycloneDX SBOMs, and signed-checksum coverage to the release
  gate.

### Privacy, terms, provider disclosure, and Google verification

- Make `https://corresync.org/` the canonical site origin across Pages,
  install commands, package metadata, OAuth disclosures, social metadata, and
  the sitemap.
- Expand the Privacy Policy and Terms beyond Google to disclose the actual
  Outlook Web, Microsoft Graph, JMAP, IMAP/SMTP, CalDAV, local-import, client,
  and monitoring boundaries; publish complete favicon, Apple touch icon, and
  web-app manifest assets from the current Corresync mark.
- Publish same-domain Privacy Policy and Terms of Use pages with complete
  Google scope, access, use, local storage, disclosure, retention, deletion,
  Limited Use, open-source license, and third-party-service boundaries.
- Link both policies from the public homepage, every site footer, README, and
  sitemap; validate their canonical metadata and internal references as part of
  the Pages artifact.
- Add a project-specific Google OAuth production and restricted-scope
  verification runbook with exact Cloud project state, canonical URLs, scope
  justifications, local-only architecture, synthetic demo, and submission gate.
- Replace the obsolete Google Web description in the security policy with the
  system-browser OAuth, OS-keyring, Gmail IMAP/SMTP XOAUTH2, and Calendar API
  design.
- Mark the local OAuth completion response as non-cacheable and add a
  deny-by-default content policy, no-referrer policy, anti-framing policy, and
  MIME-sniffing protection.

### Automatic updates

- Check for a cached stable release at eligible interactive CLI startup, show
  the exact standalone or package-manager action, and add the default-off
  `updates.auto_install = true` option for verified direct self-updates.
- Never invoke Homebrew, Scoop, WinGet, or a system package manager, and keep
  all automatic checking and installation out of MCP, configuration management,
  daemon, completion, feedback, JSON, piped, and non-interactive execution.

### Google connection

- Complete the observed Google Desktop token exchange with a bounded
  process-environment client credential while keeping it out of configuration,
  CLI/MCP input, browser URLs, stored grants, logs, and public artifacts.
- Start Google authorization in English for stable verification evidence,
  ignore Gmail `\Noselect` hierarchy containers during folder discovery, and
  accept path-escaped Calendar IDs such as subscribed holiday calendars.
- Replace the Gmail REST mail route with one `google` route that opens the
  normal system browser for OAuth and then uses Gmail IMAP/SMTP XOAUTH2 at
  provider-pinned TLS endpoints. Passwords, app passwords, automated Google
  Web sign-in, configurable Gmail hosts, and silent fallback are not supported.
- Keep Google Calendar and Google Meet on the Calendar API, sharing the same
  account-scoped public-client grant as Gmail when both services are enabled.
- Migrate schema-v3 `google-api` accounts to schema v4 in memory while
  preserving stable identity, policy, public-client metadata, authorization
  handle, and reusable matching grants.
- Add synthetic XOAUTH2/TLS, OAuth projection, migration, account-isolation,
  fixed-endpoint, and Calendar-only REST contracts, plus updated CLI,
  documentation, and website onboarding.

## 0.8.2 - 2026-07-29

### Google sign-in safety and onboarding

- Stop offering the `google-web` route after live sign-in was rejected by
  Google's software-controlled-browser protection. Corresync does not disguise
  browser automation or attempt to bypass that control.
- Keep Google discovery credential-free and advertise only the explicit
  `google-api` candidate. Guided setup now explains that a public OAuth client
  is required and that Workspace administrator policy may approve or block API
  and standards routes.
- Reject new `google-web` selection and fail legacy v0.8.0-v0.8.1 Google Web
  accounts before any browser is launched, while keeping those configurations
  loadable for safe inspection and removal.
- Align README, the multipage website, authentication, configuration, CLI,
  protocol, threat-model, and compatibility guidance with the supported Google
  routes.

## 0.8.1 - 2026-07-29

### Installation and user documentation

- Fix the provider-neutral first-run flow: fresh configuration no longer
  creates a legacy Outlook Web placeholder. `corr setup ADDRESS` now creates
  an empty secret-free configuration when needed, performs credential-free
  discovery, adds only a safely auto-selectable route, and directs the user to
  a separate account-specific login. Existing configurations are never
  rewritten during upgrade.
- Add a no-sudo Linux installer at
  `https://corresync.org/install.sh`. It selects the latest
  stable amd64/arm64 archive, requires the exact checksum entry, verifies the
  release workflow identity when `cosign` is available, validates candidate
  version/OS/architecture, and atomically installs `corr` plus the finite-window
  `corresync` compatibility command in a user-owned directory.
- Repair direct v0.7-to-v0.8 command migration: running `corresync update` now
  installs a missing sibling `corr` from the same verified release, including
  when the compatibility binary is already at the latest stable version.
- Rebuild README and the multipage site around an MCP-first user journey with
  copyable per-OS installation, internal getting-started/features/provider/
  safety guides, accessible command copying, responsive presentation, unique
  search metadata, an exact sitemap, and an original social preview card.
- Add pinned `shfmt` and ShellCheck formatting/lint gates plus deterministic
  installer tests for fresh install, idempotent PATH setup, v0.7 recovery,
  custom paths, and fail-closed checksum handling.

## 0.8.0 - 2026-07-29

### Accounts and providers

- Add atomic account discovery/add/rename/remove with stable opaque identities,
  explicit mail/calendar routes, account-local state, and credential-free
  discovery.
- Add idempotent account-targeted logout that drains in-flight operations,
  cancels account-local monitors and previews, closes only that account's
  provider sessions, and preserves every other account and the daemon.
- Keep independently authorized mail and calendar providers isolated within
  each account and across accounts, including hybrid Google/Graph routes with
  service-minimal OAuth scopes and provider-qualified result provenance.
- Offer Microsoft Graph as a credential-free discovery candidate for known
  Microsoft domains and Microsoft-hosted MX records, while requiring explicit
  selection before any OAuth authorization begins.
- Add a read-only MCP `account_status` tool that exposes content-free runtime
  state, separate mail/calendar providers, observed capabilities, and typed
  degradations without opening authentication or reading credentials.
- Add a bounded read-only Google Web adapter plus write-capable Google API,
  Microsoft Graph, JMAP, IMAP/SMTP, and CalDAV adapters alongside Outlook Web,
  with typed capabilities, visible degradations, synthetic contracts, explicit
  selection, and no automatic provider fallback.
- Make calendar create/update/cancel reviews carry the selected route's typed
  attendee-notification and cancellation-disposition semantics instead of
  inheriting Outlook-specific behavior.
- Complete Gmail API read-state, label/folder movement, Trash movement, and
  permanent deletion after exact source-version revalidation. The permanent
  deletion contract requires an explicit `https://mail.google.com/` grant and
  therefore forces fresh consent instead of silently reusing an older grant.
- Complete Graph reply, reply-all, forward, and message move through
  source-version revalidation followed by the provider's typed action and
  response-draft flow.
- Preserve provider-derived Reply-To semantics and remove reply-all duplicates
  across To/Cc for Gmail, Graph, JMAP, IMAP/SMTP, and Outlook Web.
- Assemble Graph file attachments through the created draft's attachment
  collection for new, reply, reply-all, and forward flows, refresh the final
  draft identity before returning it, and report any partial draft as an
  outcome requiring reconciliation rather than risking a duplicate send.
- Report Gmail Trash-to-label moves and Graph/JMAP draft-then-submit failures
  as partial outcomes requiring reconciliation after any confirmed first
  stage, and never retry them automatically.
- Traverse Microsoft Graph mail-folder hierarchies through bounded child-folder
  collections and origin-checked provider continuation URLs.
- Add Microsoft Graph v1.0 permanent message deletion after exact source-version
  revalidation, using the delegated account's confirmed immutable user identity
  and a single outcome-safe provider action.
- Expand CalDAV recurrence safely whether a server returns expanded instances
  or an unexpanded recurrence master, with unique instance identities and
  bounded local expansion.
- Keep CalDAV recurring-instance updates and cancellation scoped through
  `RECURRENCE-ID` exceptions and master `EXDATE` updates instead of mutating or
  deleting the complete series.
- Detect RFC 6638 server-managed CalDAV scheduling and protect attendee
  invitation, update, and cancellation writes with schedule-tag conditions;
  unsupported servers now fail before silently changing an attendee event.
- Add recurrence replacement and removal to the shared CLI/MCP calendar update
  contract and implement it for Outlook Web, Google Calendar, Microsoft Graph,
  and CalDAV. Recurrence removal no longer requires an unrelated start/end
  rewrite.
- Add provider-neutral online-meeting creation: Microsoft routes provision
  Teams, while Google Calendar requests a unique Google Meet conference only
  after observing `hangoutsMeet` support. Keep the v0.7 Teams-only input as a
  compatibility alias that fails on non-Microsoft routes.
- Preserve short bounded Google Web result snapshots in cross-account mail
  search instead of misclassifying their honest non-terminal marker as a
  provider failure.
- Fail closed when Gmail or Google Calendar exposes neither recognized semantic
  rows nor a structural empty-state marker, and collect every UTC date in a
  bounded multi-day Google Web agenda window with deterministic deduplication.
- Discover bounded Outlook Web calendar hierarchies through the existing typed
  `FindFolder` action, filter exact calendar folder classes, expose observed
  effective rights, and keep the distinguished calendar as the stable default.
- Save successful SMTP submissions to the discovered IMAP Sent mailbox and
  return its resolvable message identity; fail before SMTP when no Sent mailbox
  exists, and report an unknown partial outcome if post-submit append fails.
- Add a targeted IMAP move fallback using UID COPY, deleted marking, and UID
  EXPUNGE only when UIDPLUS makes it safe for the selected message.
- Treat IMAP APPEND/STORE confirmation failures and JMAP attachment-upload
  followed by draft rejection as partial outcomes requiring reconciliation.
- Add interactive public-client OAuth with PKCE and OS-keyring grants for
  Google/Graph, plus approved external credential handles for standards
  providers. No password, token, helper output, or client secret enters config.

### Read, import, and monitoring workflows

- Add isolated cross-account mail search and agenda projections with stable
  ordering, provenance, global bounds, and explicit partial failures.
- Add read-only, identity-bound local import scanning/staging for recognized
  exports, archives, Maildir, and Thunderbird profiles, plus safe account-local
  purge.
- Add opt-in monitoring modes (`off -> notify -> queue -> agent`) with durable
  recovery/deduplication, quiet hours, bounds, loop prevention, rate limits,
  circuit breaking, direct no-shell runners, and separate remote-egress
  approval.
- Add read-only MCP monitor/event resources and tools; monitoring setup, runner
  consent, egress approval, and queue purge remain CLI-only.

### Safety and experience

- Make `corr` the primary command while keeping an identical `corresync`
  compatibility entry for the finite v0.8–v0.9 transition. Completion detection
  installs one idempotent `corr` file and never appends shell startup lines.
- Authenticate and pin Unix runtime directories, locks, sockets, identities,
  and peer UIDs before transmitting the rotating daemon bearer; reject
  symlinks, wrong types/owners/modes, squatters, and replacement races.
- Authenticate the Windows named-pipe owner, server process SID, protected
  DACL, and credential-file owner before transmitting the daemon bearer, and
  explicitly assign both IPC objects to the current user.
- Bind account lifecycle commits to previewed opaque identities even if aliases
  change, including the replacement default during removal; reject alias/ID
  ambiguity, and require explicit local CLI login after an MCP account addition.
- Restrict JMAP API/upload/download URLs to the configured session origin,
  require absolute credential-helper executables, drop malformed inherited IMAP
  reply headers, reject LF-only IMAP control lines, and give each response to
  the pinned IMAP parser once through a forward-only, CPU-bounded capture that
  bounds literals individually and per operation across implicit TLS and
  STARTTLS.
- Route MCP account add/rename/remove through effect policy and content-free
  prepare/commit/execution audit; show exact credential handles in add review
  and reject cross-account handle reuse before preview and atomic persistence.
- Keep attacker-controlled notification metadata behind native argument
  boundaries, escape Linux notification markup, reject NUL metadata, time-bound
  notification utilities, persist notification events in a delivery-bound
  outbox, advance provider cursors monotonically across deferrals and failures,
  drain pending deliveries before new scan commits, expire terminal events
  without evicting pending data or their dedup identities, bound matched-only
  deduplication with safe oldest-first eviction, paginate recovery by returned
  item count, distinguish provider-attested mailbox end from incomplete bounded
  recovery, preserve valid cursors across empty listings and ACKs that race
  delivery completion, and reject Windows `notify` setup until Corresync has a
  registered AppUserModelID.
- Reject plain and percent-encoded dot path segments at the shared authorized
  REST boundary, with provider ID validation as a second guard, so opaque
  provider identifiers cannot be normalized into a different collection path.
- Add `corr feedback`, an allowlisted deterministic report with an optional
  bounded generalized last-error record. Generation is local; copy/save/open
  actions occur only after full display, and GitHub is never submitted
  automatically.
- Refresh CLI/MCP help, README, Pages, plugin/Skill, feature/evidence tables,
  architecture, security guidance, runbooks, and icon for the implemented
  multi-provider surface.

## 0.7.0 - 2026-07-28

### Corresync

- Rename the product, repository, Go module, executable, release artifacts,
  package catalogs, configuration and state roots, MCP identity, plugin, Skill,
  completions, manual, and Pages site to Corresync in one coordinated release.
- Keep old names only as exact migration inputs for v0.6 config, state, daemon,
  installation detection, release artifacts, and signed workflow identity; the
  canonical release publishes no legacy command or directory aliases.
- Add the v0.6.2 bridge path and a rollback-aware v0.7 migration guide. Config
  v1 is copied to schema v2 while the original remains byte-exact; browser
  profiles move into the stable account-ID namespace after the old daemon
  stops, and IPC credentials are never copied.

### Provider-neutral safety core

- Give every configured account a stable opaque ID and explicit provider ID,
  independent of its editable alias or address.
- Bind every consequential preview and commit digest to one account, provider,
  mailbox or calendar target, and expose capability and provenance metadata
  through the shared application, daemon, CLI, and MCP paths.
- Accept the provider-neutral scope, capability/degradation, account isolation,
  discovery, import, and monitoring architecture while clearly shipping only
  the Outlook Web adapter in this release.
- Advance the private authenticated daemon protocol to version 12 and isolate
  the v0.6 shutdown protocol behind a migration-only client.

### Experience and documentation

- Add `corresync completion install` with Bash, Zsh, and Fish detection,
  idempotent no-op behavior, explicit safe replacement, and symlink rejection.
- Redesign Pages as a static, accessible light/dark site with the Corresync
  icon system, one-core/two-interface mental model, explicit shipped-versus-
  planned scope, and a careful explanation of the no-Graph-app use case.
- Regenerate package manifests, release verification, completions, plugin
  metadata, manuals, examples, and security guidance for the canonical names.

## 0.6.2 - 2026-07-28

### Corresync update bridge

- Preserve verified direct updates across the coordinated repository rename by
  accepting only the exact tagged release-workflow identities for
  `nkiyohara/owa-bridge` and `nkiyohara/corresync`.
- Select signed Corresync release archives and their renamed executable while
  retaining exact legacy-archive support for the compatibility window.
- Keep the existing checksum, transparency-log, platform, version, and
  rollback checks unchanged; the migration uses a finite identity allowlist,
  never a wildcard.

## 0.6.1 - 2026-07-25

### Attachment compatibility

- Use the current Outlook Web `GetAttachment` JSON contract so bounded file
  attachment reads work against Microsoft 365 instead of returning HTTP 500.
- Pin the exact request attachment type in deterministic coverage and record
  the successful live metadata, body, and attachment-content observation.

## 0.6.0 - 2026-07-25

### Complete command-line lifecycle

- Add conventional `--version` and `-V` flags, `owa help <command>`, stable
  usage exit code `2`, and keep the detailed `version --json` build record.
- Add `owa auth login`, content-free `auth status`, and `auth logout`; retain
  top-level `owa login` as a hidden compatibility alias.
- Add validated `config show`, typed `config get` and `config set`, and safe
  `config edit` with atomic replacement only after strict TOML validation.

### Diagnostics and presentation

- Make offline doctor inspect an existing session owner without repairing it,
  report an absent owner as skipped, and fail clearly on an incompatible
  daemon protocol.
- Use one Lip Gloss visual language for root help, version, auth, config,
  doctor, daemon, login, and update output while preserving unstyled pipes and
  JSON and honoring `NO_COLOR` and `TERM=dumb`.
- Advance authenticated local IPC to protocol version 11 for content-free
  session status and cover the expanded lifecycle with deterministic tests.
- Refresh the manual, shell completions, release documentation, and dependency
  metadata.

## 0.5.0 - 2026-07-24

### Verified self-update

- Make `owa update` the default update action: direct installations verify the
  exact tagged GitHub Actions Sigstore identity, signed checksum manifest,
  archive, version, OS, and architecture before rollback-capable replacement.
- Keep package-manager ownership intact and display the exact Homebrew, WinGet,
  Scoop, deb, RPM, or APK upgrade path instead of modifying managed files.
- Present compact styled status and progress on interactive terminals while
  preserving stable, unstyled JSON, MCP, daemon, completion, and piped output.
- Move the quiet cached update notice to CLI startup and consistently direct
  users to `owa update`.
- Remove misleading `upgrade` and `installMethod` fields from current
  `owa update check --json` results and test root-help descriptions against the
  executable command model.

## 0.4.2 - 2026-07-24

### Session owner upgrades

- Detect a session owner left running by an older installed release, drain it
  through the authenticated local control API, and start the current binary
  automatically before handling the requested command.
- Limit cross-version retries to read-only status inspection and graceful
  shutdown after the old daemon proves the original request was rejected.
  Mailbox and calendar operations remain strictly non-retried.
- Verify the exact config digest before automatic replacement so a policy edit
  still requires an explicit `owa daemon stop`.
- Bind replacement shutdown to the rotating credential observed during status
  inspection, preventing a delayed concurrent updater from stopping the new
  owner, and close the old browser before releasing its singleton lock.
- Preserve the final local IPC failure when a detached session owner does not
  become ready instead of reporting only a generic timeout.

## 0.4.1 - 2026-07-22

### Update checking

- Accept the full GitHub latest-release response after the release asset set
  grew beyond the former 64 KiB safety limit.
- Version the private update cache so this fix discards failure records written
  by affected builds instead of replaying them for 24 hours.

### Catalog publication

- Publish each stable release's verified Homebrew and Scoop manifests to their
  dedicated repositories automatically.
- Submit the same verified WinGet manifests for Microsoft's validation and
  review with a checksum-pinned WinGetCreate client.
- Keep catalog credentials least-privilege and skip every catalog for
  prereleases.

## 0.4.0 - 2026-07-22

### Agent discovery

- Add a portable Agent Skill that teaches compatible agents when to use
  Outlook mail and calendar tools, how to stay metadata-first, and how to keep
  reviewed writes explicit.
- Add a polished Codex plugin and repository marketplace plus a
  dual-compatible Claude Code plugin and marketplace.
- Expand MCP server instructions and the three metadata entry-tool
  descriptions with task-oriented discovery guidance.
- Rename the default client connection from `owa` to the clearer
  `outlook-web`; existing registrations and `--name owa` remain supported.

### Client support

- Support seven agent clients: Codex, Claude Code, GitHub Copilot CLI, Gemini
  CLI, Qwen Code, Qoder, and Kimi Code CLI.
- Add official CLI setup for GitHub Copilot CLI, Gemini CLI, Qwen Code, and
  Qoder alongside Codex and Claude Code.
- Add native configuration generators for GitHub Copilot CLI, Gemini CLI,
  Qwen Code, Qoder, and Kimi Code CLI.
- Make every successful setup print its verification command and remind users
  to start a new agent session before asking it to use Outlook.

### Documentation and website

- Rework the README and MCP manual around a three-step install, connect, and
  ask workflow, including Skill installation, migration, and troubleshooting.
- Redesign GitHub Pages with a responsive agent quickstart, supported-client
  overview, capability summary, and safety architecture.
- Include the agent plugin and both marketplace manifests in verified release
  archives and native Linux packages.

### Updates

- Add `owa update check` plus quiet, 24-hour-cached stable-release notices for
  human-facing interactive commands.
- Detect Homebrew, WinGet, Scoop, deb, RPM, APK, and direct installs and print
  the matching upgrade guidance without replacing a binary.
- Keep update notices out of MCP, completion, daemon, and JSON output; cache
  endpoint failure, support config and environment opt-out, and expose a
  non-failing update row in `owa doctor`.

## 0.3.2 - 2026-07-20

### Homebrew

- Install the compiled executable as `owa` instead of inheriting the Formula
  name as the Go build output.

## 0.3.1 - 2026-07-20

### Package catalogs

- Add a source-building Homebrew Formula, a Scoop bucket manifest, and WinGet
  manifests bound to the verified release checksum inventory.
- Preserve catalog metadata separately from release publication so catalog
  updates cannot rebuild or replace a published artifact.
- Add a tagged source archive for Homebrew builds and document package-manager
  installation without asking users to bypass macOS Gatekeeper.

## 0.3.0 - 2026-07-20

### Mail composition and attachments

- Add reviewed reply, reply-all, and forward composition for drafts and sends,
  with exact source message IDs and change keys.
- Add text or HTML bodies plus bounded file attachments whose sizes and SHA-256
  digests are visible in the review.
- Return bounded attachment metadata with body reads and retrieve one explicit
  file attachment through a separate sensitive-read tool.
- Add mandatory destructive preview and commit for one exact message hard
  delete.

### Calendar fields

- Add all-day creation, explicit Exchange/Windows time-zone IDs, reminders,
  and bounded daily, weekly, absolute-monthly, and absolute-yearly recurrence.
- Add versioned updates for all-day status, reminders, and complete required/
  optional attendee-list replacement.

### Mailbox routing and public documentation

- Add explicit shared/delegated mailbox aliases for mailboxes the interactive
  Outlook Web user is already authorized to access.
- Advance local IPC to protocol version 10 and expand the MCP surface to 24
  typed tools.
- Clarify on GitHub Pages and in the README that owa-bridge is a local Outlook
  MCP that does not require a Microsoft Graph app registration or hosted relay.

### Compatibility limits

- Keep new OWA contracts marked deterministic-only until a separately
  authorized live observation is recorded.
- Continue to omit Inbox-rule mutation because Exchange warns that updating
  rules can remove client-only rules, as well as recurrence editing,
  delegate-permission management, and generic property mutation.

## 0.2.0 - 2026-07-19

### Authentication

- Add experimental `owa login --terminal` authentication for interactive SSH
  sessions without a display server.
- Project a bounded text view and numbered controls from a dedicated headless
  Chromium profile over caller-bound, authenticated local IPC.
- Relay one key at a time without accepting piped input or returning complete
  form values; mask sensitive browser fields and support refresh, back, and
  cancellation controls.
- Advance the local IPC protocol to version 8 for terminal-login requests,
  events, input, and cancellation.

### Compatibility evidence

- Observe headless Google Chrome reaching the Microsoft sign-in page on Linux
  amd64, rendering its text and controls, focusing the email field, returning
  with Escape, and cancelling cleanly.
- Keep full authentication, MFA, Conditional Access, and session capture marked
  unobserved because no credentials or MFA values were entered during the live
  check.

### Terminal authentication limits

- CAPTCHA, passkeys, security keys, client certificates, native dialogs, and
  custom graphical authentication may still require a visible browser.

## 0.1.0 - 2026-07-18

Initial public release.

### Mail

- Discover Outlook folders and list or AQS-search bounded message metadata.
- Read one explicit plain-text body through configurable sensitive-read review.
- Save plain-text drafts without sending and send new messages only after an
  exact, caller-bound preview.
- Move one exact message version and set its read or unread state.

### Calendar

- List bounded calendar windows without bodies, attendees, or join URLs.
- Create reviewed appointments and meetings with required and optional
  attendees.
- Ask Outlook to provision a Microsoft Teams join link at event creation.
- Update supported fields or cancel one exact event version with mandatory
  preview and commit.

### Runtime and distribution

- Share the same typed application use cases across the CLI and twenty MCP
  tools for Codex and Claude Code.
- Keep interactive Outlook authentication in a dedicated browser-owned session
  behind authenticated local IPC.
- Ship macOS, Linux, and Windows archives, Linux native packages, SHA-256
  checksums, SPDX and CycloneDX SBOMs, and a Sigstore checksum bundle.
- Deploy concise documentation through GitHub Pages.

### Known limits

- Outlook Web actions are undocumented and can drift between deployments.
- Binaries are not Apple-notarized or Windows Authenticode-signed.
- Reply, forward, HTML composition, attachments, permanent deletion,
  recurrence editing, attendee replacement, and general Teams access are not
  implemented.
