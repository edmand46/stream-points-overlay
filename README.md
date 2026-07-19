# StreamPoints Overlay

Local Twitch Channel Points alerts for OBS, built with Wails, Go, and React.

![StreamPoints Overlay configurator](docs/screenshots/configurator.png)

## What It Does

StreamPoints Overlay runs on the streamer's computer and serves a local OBS browser source at:

```text
http://127.0.0.1:38427/overlay
```

The desktop app is a rewards-first configurator for Twitch auth, per-reward alert styling, imported media, OBS setup, and update checks. The Go backend handles Twitch OAuth, EventSub, reward metadata, local assets, the local overlay server, and GitHub Releases updates.

## Features

- Cross-platform Wails desktop app with a dark, compact interface (Windows release builds are produced by CI).
- Twitch Device Code Flow with a user-provided Twitch Client ID.
- Refresh tokens stored in the OS keyring, not in the JSON config.
- Channel point redemption alerts through Twitch EventSub WebSockets.
- Rewards list with a default alert style plus per-reward overrides.
- Expandable style editor: template text, colors, animation, duration, sound, image, and confetti.
- Imported images and sounds copied into the app data folder.
- Local-only OBS overlay server bound to `127.0.0.1`.
- Manual and startup update checks from GitHub Releases.
- Prompted updates only; no silent install.
- Single-instance lock and hide-on-close behavior.

## Twitch Setup

1. Open the [Twitch Developer Console](https://dev.twitch.tv/console/apps).
2. Create an app and copy its Client ID.
3. Open StreamPoints Overlay, click the gear icon to open **Settings**, and paste the Client ID.
4. Click **Connect Twitch** and complete the Twitch device-code flow.
5. Click **Add** to sync your channel point rewards from Twitch.
6. Expand **Default alert** (or any synced reward) to customize its look and sound.
7. Copy the OBS URL from the header or Settings and add it as a Browser Source in OBS.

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

Windows release builds are produced by GitHub Actions on `v*` tags from `master`. The current app version is `0.1.4`.

## Releases And Updates

Release tags use SemVer-style names such as `v0.1.4`.

The release workflow builds:

- portable Windows executable
- NSIS Windows installer
- `checksums.txt`

The app checks `edmand46/stream-points-overlay` GitHub Releases, ignores prereleases unless enabled, verifies checksums when downloading installers, and prompts before launching the installer.

## Windows SmartScreen

Binaries are unsigned. Windows SmartScreen may warn on first run until code signing is added.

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
