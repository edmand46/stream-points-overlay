# StreamPoints Overlay

Local Twitch Channel Points alerts for OBS, built with Wails, Go, and React.

![StreamPoints Overlay configurator](docs/screenshots/configurator.png)

## What It Does

StreamPoints Overlay runs on the streamer's computer and serves a local OBS browser source at:

```text
http://127.0.0.1:38427/overlay
```

The desktop app is the visual configurator. The Go backend handles Twitch OAuth, EventSub, reward metadata, local assets, and GitHub Releases update checks.

## Features

- Windows-first Wails desktop app.
- Twitch Device Code Flow with a user-provided Twitch Client ID.
- Refresh tokens stored in the OS keyring, not in the JSON config.
- Channel point redemption alerts through Twitch EventSub WebSockets.
- Default alert style plus per-reward overrides.
- Imported images and sounds copied into the app data folder.
- Local-only OBS overlay server bound to `127.0.0.1`.
- Manual and startup update checks from GitHub Releases.
- Prompted updates only; no silent install.

## Twitch Setup

1. Open the [Twitch Developer Console](https://dev.twitch.tv/console/apps).
2. Create an app and copy its Client ID.
3. Paste the Client ID into StreamPoints Overlay.
4. Click Connect and complete the Twitch device-code flow.
5. Add the OBS browser source URL shown by the app.

The app requests only `channel:read:redemptions`.

## Development

Requirements:

- Go 1.23+
- Node 24+
- Wails CLI v2.12+

Run locally:

```bash
wails dev
```

Build the current platform:

```bash
wails build -clean
```

Windows release builds are produced by GitHub Actions on `v*` tags from `master`.

## Releases And Updates

Release tags use SemVer-style names such as `v0.1.0`.

The release workflow builds:

- portable Windows executable
- NSIS Windows installer
- `checksums.txt`

The app checks `edmand46/stream-points-overlay` GitHub Releases, ignores prereleases unless enabled, verifies checksums when downloading installers, and prompts before launching the installer.

## Windows SmartScreen

v1 binaries are unsigned. Windows SmartScreen may warn on first run until code signing is added.

## Data Locations

Configuration and copied assets are stored under the user's app config directory:

```text
StreamPoints Overlay/
  config.json
  assets/
```

The exact base path depends on the OS. On Windows this resolves under the user's AppData tree.

## License

MIT
