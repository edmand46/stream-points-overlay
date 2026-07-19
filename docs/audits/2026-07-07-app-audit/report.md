# StreamPoints Overlay App Audit

Date: 2026-07-07

## Scope

- App: `StreamPointsOverlay`
- Surfaces checked: Go backend, Wails bridge, React frontend, local overlay server, update flow, dependency/security checks, basic UX/accessibility from available runtime evidence.
- Related but not deeply audited: `../GXPoints` static overlay assets.

## Verification Run

- `go test ./...` passed, but every package reported `[no test files]`.
- `npm run build` passed.
- `npm audit --omit=dev` passed with `0 vulnerabilities`.
- `npm audit` passed with `0 vulnerabilities`.
- `govulncheck ./...` reported reachable vulnerabilities in the Go standard library used by the external toolchain.
- `wails dev` compiled, packaged, started dev services, then exited.
- `npm run dev -- --host 127.0.0.1` rendered a blank page outside Wails; screenshot: `01-standalone-vite-blank.png`.

## Findings

### P0 - External Go Toolchain Has Reachable Standard Library Vulnerabilities

`govulncheck ./...` outside the sandbox used `go1.26.2` and reported 4 reachable standard-library vulnerabilities:

- `GO-2026-5039` in `net/textproto`, reachable via `internal/twitch/service.go:163`.
- `GO-2026-5037` in `crypto/x509`, reachable via `internal/overlay/server.go:133` and `internal/twitch/service.go:163`.
- `GO-2026-4971` in `net`, reachable via `internal/twitch/service.go:163` and `internal/overlay/server.go:102`.
- `GO-2026-4918` in `net/http`, reachable via `internal/auth/service.go:261` and `internal/update/service.go:143`.

Fix: upgrade the build/release Go toolchain to at least the fixed versions reported by `govulncheck` (`go1.26.4` for the first two; `go1.26.3` for the latter two, so `go1.26.4+` is the clean target), then rerun `govulncheck ./...`.

Note: the sandbox `go version` reported `go1.25.2`, while the approved external shell reported `go1.26.2`. Release automation should make the intended Go version explicit.

### P1 - No Executable Test Coverage

`go test ./...` found no test files in any package. This leaves important behavior unguarded: config normalization, style merging, asset import, overlay origin checks, EventSub reconnect handling, Twitch auth polling, update checksum verification, and frontend state transitions.

Relevant code surfaces:

- `internal/config/service.go:57` loads and normalizes persistent config.
- `internal/domain/config.go:34` merges default and per-reward style.
- `internal/overlay/server.go:59` validates local WebSocket origin.
- `internal/update/service.go:160` verifies installer checksums.
- `frontend/src/hooks/useAppState.ts:51` detects unsaved config changes.

Fix: add focused unit tests first for pure logic and security boundaries, then add smoke tests around Wails-facing state flows.

### P1 - Frontend Dev Mode Fails Hard Outside Wails

The Vite-only frontend crashes because `useAppState` calls Wails runtime APIs immediately:

- `frontend/src/hooks/useAppState.ts:33` subscribes to Wails events.
- `frontend/src/hooks/useAppState.ts:56` calls `GetAppState`.

In a browser without Wails runtime, console errors include `Cannot read properties of undefined (reading 'EventsOnMultiple')` and `Cannot read properties of undefined (reading 'main')`, leaving a blank page.

Impact: designers/testers cannot inspect UI with normal Vite, browser automation is harder, and frontend regressions are invisible unless the native shell launches correctly.

Fix: add a Wails-runtime adapter with a mock/dev implementation, or guard Wails calls and render a seeded mock app state under Vite.

### P1 - Update Installer Can Launch Without Checksum Enforcement

`DownloadAndLaunch` verifies a checksum only if the release exposes a checksum URL:

- `internal/update/service.go:97` conditionally downloads checksum data.
- `internal/update/service.go:106` launches the installer.

The README promises installer checksum verification, but the code silently skips verification when no checksum asset is present.

Fix: require checksum verification for installer launches. If checksum metadata is missing or does not contain an exact filename match, block install and show a clear message.

### P2 - Asset Import Does Not Validate Kind-Specific MIME Or Size

`ImportPath` accepts any file extension for both `image` and `sound` and records MIME from extension only:

- `internal/assets/service.go:30` accepts `kind`.
- `internal/assets/service.go:45` reads extension.
- `internal/assets/service.go:56` sets MIME from extension.

Impact: users can import unsupported or very large files, causing broken overlay media, slow startup, config bloat, or OBS performance issues.

Fix: validate MIME by sniffing file content, enforce allowlists per kind, and cap file size with a friendly error.

### P2 - EventSub Reconnect Loop Ignores Cancellation During Backoff

When `connectOnce` fails, `listenLoop` sleeps for 5 seconds without selecting on `ctx.Done()`:

- `internal/twitch/service.go:155` handles connection errors.
- `internal/twitch/service.go:157` sleeps.

Impact: shutdown/disconnect can lag and status can briefly show reconnecting after the user stops Twitch.

Fix: replace `time.Sleep` with a `select` on `time.After(backoff)` and `ctx.Done()`.

### P2 - Local Overlay Config Endpoint Exposes Full App Config

`/overlay/config` returns the entire `AppConfig`:

- `internal/overlay/server.go:201` encodes `s.config.Config()`.

Tokens are not in the config, which is good, but the endpoint still exposes Twitch Client ID, local asset paths, and all reward styling to any local process or browser context that can reach `127.0.0.1:<port>`.

Fix: serve a minimal overlay config DTO containing only fields needed by OBS, or remove the endpoint if the overlay only needs websocket events.

### P2 - Accessibility And UX Checks Are Blocked By Runtime Coupling

The real Wails UI could not be captured interactively in this audit run, and the Vite fallback is blank. From static review, the app has good signs: native `<dialog>` use, `aria-labelledby`, icon button labels, visible focus styles, and explicit input labels in several places.

Main gap: without a runnable browser-mode mock, keyboard order, responsive layout, contrast in actual states, and modal interactions cannot be reliably checked by automated/browser tools.

Fix: add a mock browser mode and run visual/a11y checks at 1280px and a narrow width. Keep the Wails app path as the production integration check.

## Strengths

- Overlay HTTP server is bound to `127.0.0.1`, not all interfaces (`internal/overlay/server.go:101`).
- WebSocket origin checks require local host matching (`internal/overlay/server.go:59`).
- Refresh tokens are stored in OS keyring, not config JSON (`internal/auth/service.go:335`).
- Config is written with `0600` permissions (`internal/config/service.go:108`).
- Overlay template uses `textContent` / DOM nodes for user-controlled alert text rather than HTML injection (`internal/overlay/server.go:305`).
- Frontend production build is small and passes TypeScript/Vite build.

## Recommended Next Order

1. Pin/upgrade Go in release tooling and rerun `govulncheck`.
2. Add unit tests for update verification, overlay origin handling, config/style logic, and asset import validation.
3. Add guarded/mock Wails runtime for Vite so UI/a11y tests can run.
4. Make installer checksum mandatory.
5. Add MIME/size validation for imported assets.
6. Re-run a visual UX/accessibility audit against the mock and real Wails app.

