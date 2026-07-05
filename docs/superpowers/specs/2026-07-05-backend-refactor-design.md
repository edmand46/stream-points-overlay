# StreamPointsOverlay Backend Refactor Design

## Goal

Refactor the StreamPointsOverlay backend for clearer ownership boundaries while preserving current product behavior and Wails-facing method names. The main objective is maintainability: make each backend area easier to read, change, and reason about without turning the app into a heavy architecture exercise.

## Current Context

The backend is a compact Wails/Go app with these responsibilities:

- Wails lifecycle and frontend-facing methods in `app.go`.
- Config persistence, defaults, style resolution, and asset metadata in `config_service.go`.
- Asset importing and copying in `asset_service.go`.
- Twitch OAuth device flow, refresh tokens, validation, and keyring storage in `auth_service.go`.
- Local OBS overlay HTTP server, WebSocket clients, asset serving, font serving, and embedded overlay HTML in `overlay_server.go`.
- Twitch EventSub lifecycle, Helix API calls, reward fetching, alert mapping, status, overlay broadcasting, and Wails event emission in `twitch_service.go`.
- GitHub Releases update checks, downloads, checksum verification, and installer launch in `update_service.go`.

The biggest maintainability hotspots are `twitch_service.go` and `overlay_server.go`, because each file currently mixes multiple responsibilities. The project also has in-progress uncommitted backend/frontend changes, so the implementation must preserve and work with the current tree.

## Chosen Approach

Use domain-centered internal packages:

```text
StreamPointsOverlay/
  app.go
  main.go
  internal/
    domain/
    config/
    assets/
    auth/
    overlay/
    twitch/
    update/
```

Keep `App` in `package main` as the Wails facade. `App` wires services together, handles Wails lifecycle details, opens browser/file dialogs, emits runtime events, and assembles `domain.AppState`.

Move shared JSON DTOs and app-level constants into `internal/domain` so service packages share one model instead of depending on `package main`.

## Dependency Direction

Backend dependencies should flow inward to shared domain types:

```text
main/App
  -> internal/config
  -> internal/assets
  -> internal/auth
  -> internal/overlay
  -> internal/twitch
  -> internal/update

internal/* -> internal/domain
```

Avoid dependencies from internal packages back to `main` or Wails runtime APIs. If a service needs to notify the UI, it should expose callbacks or small interfaces that `App` wires to Wails.

## Package Responsibilities

### `internal/domain`

Owns shared constants, DTOs, and pure helpers. This includes:

- App metadata and constants currently in `types.go`.
- `AppState`, `Capabilities`, `AppConfig`, `AlertStyle`, `Asset`, `AuthStatus`, `DeviceAuthSession`, `TwitchStatus`, `TwitchReward`, `AlertEvent`, and `UpdateResult`.
- Pure helpers that are used by multiple packages and do not require I/O, such as shared defaults or small value transformations. Package-specific helpers stay with their package.

### `internal/config`

Owns config storage:

- App data path and assets directory resolution.
- Config load/save.
- Config normalization.
- Style resolution for reward overrides.
- Asset metadata lookup and upsert.

It must not know about Wails, Twitch HTTP, overlay WebSockets, or GitHub Releases.

### `internal/assets`

Owns asset import mechanics:

- Asset kind validation.
- Random asset ID generation.
- File copy.
- MIME detection.
- Returning `domain.Asset` records.

The Wails file picker should stay in `App` or a tiny adapter. The assets package should operate on source paths so it remains backend-only and easier to test later.

### `internal/auth`

Owns Twitch authentication:

- Device code flow.
- Token polling.
- Access token refresh.
- Token validation.
- Keyring persistence.
- Auth status construction.

It should not start EventSub, mutate Twitch reward state, or emit Wails events.

### `internal/overlay`

Owns the local OBS overlay server:

- HTTP server lifecycle.
- `/overlay` HTML.
- `/overlay/config`.
- `/overlay/events` WebSocket clients.
- `/overlay/fonts/` font serving.
- `/assets/` asset serving.
- Localhost origin checks.
- `Broadcast(domain.AlertEvent)`.

It should depend on a narrow config/asset lookup interface rather than the concrete config service.

### `internal/twitch`

Owns Twitch runtime behavior:

- EventSub WebSocket lifecycle.
- Twitch Helix API requests.
- Subscription creation.
- Reward fetching.
- User color fetching.
- Notification-to-`domain.AlertEvent` mapping.
- Twitch listener status.
- Test alert construction.

It should depend on auth token access, style resolution, and a broadcaster interface rather than concrete Wails or overlay implementation details. It should not import Wails runtime APIs.

### `internal/update`

Owns update behavior:

- GitHub Releases checks.
- Release asset selection.
- Installer download.
- Checksum download and verification.
- Windows installer launch.
- Version comparison helpers.

## Data Flow

Frontend-facing flow stays stable:

```text
React/Wails -> App methods -> internal services -> domain DTOs -> AppState
```

Alert flow becomes explicit:

```text
Twitch EventSub notification
  -> internal/twitch maps notification to domain.AlertEvent
  -> internal/overlay broadcasts to OBS WebSocket clients
  -> App emits Wails runtime event "alert:received"
```

Test alerts use the same broadcast and UI event path.

## Error Handling Rules

- Preserve current user-visible messages where practical.
- Keep startup tolerant: overlay/auth/twitch startup failures should update `lastErr` or service status instead of crashing the app.
- Preserve config save rollback behavior when overlay port changes fail.
- Keep the overlay server bound to `127.0.0.1`.
- Preserve local WebSocket origin checks.
- Keep refresh tokens stored in the OS keyring, not in config JSON.
- Avoid frontend/Wails generated binding churn unless a method signature must change.

## Verification Plan

During implementation:

- Add focused tests around pure or low-side-effect behavior while moving code:
  - Config normalization and style merging.
  - Localhost WebSocket origin checks.
  - Version comparison.
  - Checksum verification if update code is touched.
- Use a workspace-local Go build cache so `go test ./...` can run under the sandbox.
- Run `gofmt` on touched Go files.
- Run `go test ./...`.

## Non-Goals

- Do not redesign the frontend.
- Do not change the current Wails method names unless required by package movement.
- Do not introduce a large ports/adapters architecture.
- Do not add broad service interfaces everywhere. Add small interfaces only where they remove package coupling or Wails/runtime dependencies.
- Do not change Twitch scopes, keyring storage strategy, update policy, or overlay URL behavior.
