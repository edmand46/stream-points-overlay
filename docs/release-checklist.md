# Release Checklist

Use this checklist before creating or pushing a release tag.

- [ ] Version is updated in `internal/domain/types.go`.
- [ ] Version is updated in `wails.json`.
- [ ] README mentions the current release version.
- [ ] README screenshot was captured fresh from the current application version.
- [ ] Screenshot source is not `.design-qa/`, a temporary crop, or an old artifact.
- [ ] Screenshot contains only the application window or intended application surface.
- [ ] Screenshot does not show Codex UI, desktop clutter, local secrets, real Twitch user data, or an old version label.
- [ ] Final `docs/screenshots/configurator.png` was opened and visually accepted before commit.
- [ ] `rg --files -g '*_test.go'` has the expected result for the current test policy.
- [ ] `go test ./...` was run.
- [ ] `npm run build` was run from `frontend/`.
- [ ] Tag is created only after the release commit passes the checks above.
