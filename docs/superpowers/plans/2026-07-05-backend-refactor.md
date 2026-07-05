# StreamPointsOverlay Backend Refactor Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Refactor the backend into domain-centered internal packages while preserving existing Wails-facing behavior.

**Architecture:** Keep `App` in `package main` as the Wails facade and move backend ownership into `internal/domain`, `internal/config`, `internal/assets`, `internal/auth`, `internal/overlay`, `internal/twitch`, and `internal/update`. Internal packages depend on shared domain DTOs and small interfaces; they must not depend on Wails runtime APIs.

**Tech Stack:** Go 1.23, Wails v2, gorilla/websocket, zalando/go-keyring, standard `testing` package.

---

## File Structure

- Create: `internal/domain/types.go` for shared constants, version metadata, DTOs, and default capabilities.
- Create: `internal/domain/config.go` for default config/style helpers used across packages.
- Create: `internal/domain/config_test.go` for default config and style merge tests.
- Create: `internal/config/service.go` for config file persistence, config normalization, style resolution, and asset metadata lookup/upsert.
- Create: `internal/config/service_test.go` for load/save and style behavior.
- Create: `internal/assets/service.go` for backend-only asset import from a source path.
- Create: `internal/auth/service.go` for Twitch OAuth/keyring behavior.
- Create: `internal/overlay/server.go` for HTTP/WebSocket overlay runtime.
- Create: `internal/overlay/fonts/*.woff2` as package-local copies of the overlay font assets required by `go:embed`.
- Create: `internal/overlay/origin_test.go` for localhost origin checks.
- Create: `internal/twitch/service.go` for EventSub, Twitch API, status, reward fetching, alert mapping, and test alerts.
- Create: `internal/update/service.go` for GitHub release/update behavior.
- Create: `internal/update/version_test.go` for version comparison behavior.
- Modify: `app.go` to wire internal services and emit Wails events from callbacks.
- Modify: `types.go` to remove moved domain definitions or delete it if empty.
- Remove or leave empty after migration: `asset_service.go`, `auth_service.go`, `config_service.go`, `overlay_server.go`, `twitch_service.go`, `update_service.go`.

Use a workspace-local Go build cache for all test commands:

```bash
mkdir -p .cache/go-build
GOCACHE="$PWD/.cache/go-build" go test ./...
```

## Task 1: Domain Package

**Files:**
- Create: `internal/domain/types.go`
- Create: `internal/domain/config.go`
- Create: `internal/domain/config_test.go`
- Modify: `types.go`

- [ ] **Step 1: Write failing domain tests**

Create `internal/domain/config_test.go`:

```go
package domain

import "testing"

func TestDefaultConfigUsesExpectedOverlayDefaults(t *testing.T) {
	cfg := DefaultConfig()

	if cfg.Version != ConfigVersion {
		t.Fatalf("Version = %d, want %d", cfg.Version, ConfigVersion)
	}
	if cfg.OverlayPort != DefaultPort {
		t.Fatalf("OverlayPort = %d, want %d", cfg.OverlayPort, DefaultPort)
	}
	if cfg.DefaultStyle.TitleTemplate != "{user} redeemed {reward}" {
		t.Fatalf("TitleTemplate = %q", cfg.DefaultStyle.TitleTemplate)
	}
	if cfg.DefaultStyle.AccentColor != "#9146ff" {
		t.Fatalf("AccentColor = %q", cfg.DefaultStyle.AccentColor)
	}
	if !cfg.DefaultStyle.ConfettiEnabled {
		t.Fatal("ConfettiEnabled = false, want true")
	}
	if cfg.RewardOverrides == nil {
		t.Fatal("RewardOverrides is nil")
	}
	if cfg.Assets == nil {
		t.Fatal("Assets is nil")
	}
}

func TestMergeStyleAppliesOnlyExplicitOverrideValues(t *testing.T) {
	base := DefaultConfig().DefaultStyle
	override := AlertStyle{
		TitleTemplate:   "{user} triggered {reward}",
		Volume:          0.8,
		DurationMS:      3000,
		BackgroundColor: "#000000",
		ConfettiEnabled: false,
	}

	merged := MergeStyle(base, override)

	if merged.TitleTemplate != override.TitleTemplate {
		t.Fatalf("TitleTemplate = %q", merged.TitleTemplate)
	}
	if merged.Volume != override.Volume {
		t.Fatalf("Volume = %v", merged.Volume)
	}
	if merged.DurationMS != override.DurationMS {
		t.Fatalf("DurationMS = %d", merged.DurationMS)
	}
	if merged.BackgroundColor != override.BackgroundColor {
		t.Fatalf("BackgroundColor = %q", merged.BackgroundColor)
	}
	if merged.AccentColor != base.AccentColor {
		t.Fatalf("AccentColor = %q, want inherited %q", merged.AccentColor, base.AccentColor)
	}
	if merged.ConfettiEnabled {
		t.Fatal("ConfettiEnabled = true, want false override")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
mkdir -p .cache/go-build
GOCACHE="$PWD/.cache/go-build" go test ./internal/domain
```

Expected: FAIL because package `internal/domain` or `DefaultConfig` does not exist.

- [ ] **Step 3: Create domain package**

Create `internal/domain/types.go` with constants, variables, and DTOs currently in `types.go`. Use exported names:

```go
package domain

const (
	AppName          = "StreamPoints Overlay"
	DefaultPort      = 38427
	ConfigVersion    = 1
	TwitchScope      = "channel:read:redemptions"
	KeyringService   = "StreamPoints Overlay"
	KeyringTokenUser = "twitch_tokens"
)

var (
	AppVersion = "0.1.2"
	RepoOwner  = "edmand46"
	RepoName   = "stream-points-overlay"
)

type AppState struct {
	Config       AppConfig     `json:"config"`
	Auth         AuthStatus    `json:"auth"`
	Twitch       TwitchStatus  `json:"twitch"`
	OverlayURL   string        `json:"overlayUrl"`
	DataDir      string        `json:"dataDir"`
	AssetsDir    string        `json:"assetsDir"`
	Version      string        `json:"version"`
	LastUpdate   *UpdateResult `json:"lastUpdate,omitempty"`
	LastError    string        `json:"lastError,omitempty"`
	Capabilities Capabilities  `json:"capabilities"`
}

type Capabilities struct {
	TwitchDeviceCode bool `json:"twitchDeviceCode"`
	KeyringTokens    bool `json:"keyringTokens"`
	LocalOverlay     bool `json:"localOverlay"`
	GitHubUpdates    bool `json:"githubUpdates"`
	TrayBackground   bool `json:"trayBackground"`
}

type AppConfig struct {
	Version                 int                   `json:"version"`
	OverlayPort             int                   `json:"overlayPort"`
	TwitchClientID          string                `json:"twitchClientId"`
	IncludePrereleaseUpdate bool                  `json:"includePrereleaseUpdates"`
	DefaultStyle            AlertStyle            `json:"defaultStyle"`
	RewardOverrides         map[string]AlertStyle `json:"rewardOverrides"`
	Assets                  []Asset               `json:"assets"`
}

type AlertStyle struct {
	TitleTemplate   string  `json:"titleTemplate"`
	ImageAssetID    string  `json:"imageAssetId"`
	SoundAssetID    string  `json:"soundAssetId"`
	Volume          float64 `json:"volume"`
	DurationMS      int     `json:"durationMs"`
	BackgroundColor string  `json:"backgroundColor"`
	TextColor       string  `json:"textColor"`
	AccentColor     string  `json:"accentColor"`
	Animation       string  `json:"animation"`
	ConfettiEnabled bool    `json:"confettiEnabled"`
	ConfettiMode    string  `json:"confettiMode"`
}

type Asset struct {
	ID        string `json:"id"`
	Kind      string `json:"kind"`
	Name      string `json:"name"`
	Path      string `json:"path"`
	MIME      string `json:"mime"`
	Size      int64  `json:"size"`
	CreatedAt string `json:"createdAt"`
}

type AuthStatus struct {
	Connected       bool     `json:"connected"`
	UserID          string   `json:"userId"`
	UserLogin       string   `json:"userLogin"`
	DisplayName     string   `json:"displayName"`
	ExpiresAt       string   `json:"expiresAt"`
	Scopes          []string `json:"scopes"`
	Message         string   `json:"message"`
	NeedsClientID   bool     `json:"needsClientId"`
	NeedsDeviceAuth bool     `json:"needsDeviceAuth"`
}

type DeviceAuthSession struct {
	DeviceCode      string `json:"deviceCode"`
	UserCode        string `json:"userCode"`
	VerificationURI string `json:"verificationUri"`
	ExpiresIn       int    `json:"expiresIn"`
	Interval        int    `json:"interval"`
	Message         string `json:"message"`
}

type TwitchStatus struct {
	Connected   bool           `json:"connected"`
	SessionID   string         `json:"sessionId"`
	LastMessage string         `json:"lastMessage"`
	Rewards     []TwitchReward `json:"rewards"`
}

type TwitchReward struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	Cost            int    `json:"cost"`
	Prompt          string `json:"prompt"`
	BackgroundColor string `json:"backgroundColor"`
	ImageURL        string `json:"imageUrl"`
}

type AlertEvent struct {
	ID          string     `json:"id"`
	UserLogin   string     `json:"userLogin"`
	UserID      string     `json:"userId"`
	UserColor   string     `json:"userColor"`
	RewardID    string     `json:"rewardId"`
	RewardTitle string     `json:"rewardTitle"`
	RewardCost  int        `json:"rewardCost"`
	RewardImage string     `json:"rewardImage"`
	Style       AlertStyle `json:"style"`
	CreatedAt   string     `json:"createdAt"`
}

type UpdateResult struct {
	Available    bool   `json:"available"`
	Current      string `json:"current"`
	Latest       string `json:"latest"`
	Name         string `json:"name"`
	URL          string `json:"url"`
	InstallerURL string `json:"installerUrl"`
	PortableURL  string `json:"portableUrl"`
	ChecksumURL  string `json:"checksumUrl"`
	Prerelease   bool   `json:"prerelease"`
	PublishedAt  string `json:"publishedAt"`
	ReleaseNotes string `json:"releaseNotes"`
	Message      string `json:"message"`
	DownloadedTo string `json:"downloadedTo,omitempty"`
}
```

Create `internal/domain/config.go`:

```go
package domain

func DefaultCapabilities() Capabilities {
	return Capabilities{
		TwitchDeviceCode: true,
		KeyringTokens:    true,
		LocalOverlay:     true,
		GitHubUpdates:    true,
		TrayBackground:   true,
	}
}

func DefaultConfig() AppConfig {
	return AppConfig{
		Version:                 ConfigVersion,
		OverlayPort:             DefaultPort,
		IncludePrereleaseUpdate: false,
		DefaultStyle: AlertStyle{
			TitleTemplate:   "{user} redeemed {reward}",
			Volume:          0.6,
			DurationMS:      8000,
			BackgroundColor: "#1a1a22",
			TextColor:       "#ffffff",
			AccentColor:     "#9146ff",
			Animation:       "pop",
			ConfettiEnabled: true,
			ConfettiMode:    "user",
		},
		RewardOverrides: map[string]AlertStyle{},
		Assets:          []Asset{},
	}
}

func MergeStyle(base AlertStyle, override AlertStyle) AlertStyle {
	if override.TitleTemplate != "" {
		base.TitleTemplate = override.TitleTemplate
	}
	if override.ImageAssetID != "" {
		base.ImageAssetID = override.ImageAssetID
	}
	if override.SoundAssetID != "" {
		base.SoundAssetID = override.SoundAssetID
	}
	if override.Volume > 0 {
		base.Volume = override.Volume
	}
	if override.DurationMS > 0 {
		base.DurationMS = override.DurationMS
	}
	if override.BackgroundColor != "" {
		base.BackgroundColor = override.BackgroundColor
	}
	if override.TextColor != "" {
		base.TextColor = override.TextColor
	}
	if override.AccentColor != "" {
		base.AccentColor = override.AccentColor
	}
	if override.Animation != "" {
		base.Animation = override.Animation
	}
	if override.ConfettiMode != "" {
		base.ConfettiMode = override.ConfettiMode
	}
	base.ConfettiEnabled = override.ConfettiEnabled
	return base
}
```

Replace `types.go` with package-main aliases so the frontend bindings remain compatible during migration:

```go
package main

import "StreamPointsOverlay/internal/domain"

type AppState = domain.AppState
type Capabilities = domain.Capabilities
type AppConfig = domain.AppConfig
type AlertStyle = domain.AlertStyle
type Asset = domain.Asset
type AuthStatus = domain.AuthStatus
type DeviceAuthSession = domain.DeviceAuthSession
type TwitchStatus = domain.TwitchStatus
type TwitchReward = domain.TwitchReward
type AlertEvent = domain.AlertEvent
type UpdateResult = domain.UpdateResult

const (
	appName          = domain.AppName
	defaultPort      = domain.DefaultPort
	configVersion    = domain.ConfigVersion
	twitchScope      = domain.TwitchScope
	keyringService   = domain.KeyringService
	keyringTokenUser = domain.KeyringTokenUser
)

var (
	appVersion = domain.AppVersion
	repoOwner  = domain.RepoOwner
	repoName   = domain.RepoName
)
```

- [ ] **Step 4: Run test to verify it passes**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/domain
```

Expected: PASS.

- [ ] **Step 5: Run full tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./...
```

Expected: PASS.

- [ ] **Step 6: Commit**

Run:

```bash
git add internal/domain types.go
git commit -m "refactor: introduce backend domain package"
```

## Task 2: Config Package

**Files:**
- Create: `internal/config/service.go`
- Create: `internal/config/service_test.go`
- Modify: `config_service.go`
- Modify: `app.go`

- [ ] **Step 1: Write failing config tests**

Create `internal/config/service_test.go`:

```go
package config

import (
	"path/filepath"
	"testing"

	"StreamPointsOverlay/internal/domain"
)

func TestServiceLoadCreatesDefaultConfig(t *testing.T) {
	dir := t.TempDir()
	service := NewServiceAt(dir)

	if err := service.Load(); err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	cfg := service.Config()
	if cfg.OverlayPort != domain.DefaultPort {
		t.Fatalf("OverlayPort = %d, want %d", cfg.OverlayPort, domain.DefaultPort)
	}
	if service.DataDir() != dir {
		t.Fatalf("DataDir = %q, want %q", service.DataDir(), dir)
	}
	if service.AssetsDir() != filepath.Join(dir, "assets") {
		t.Fatalf("AssetsDir = %q", service.AssetsDir())
	}
}

func TestServiceResolveStyleMergesRewardOverride(t *testing.T) {
	dir := t.TempDir()
	service := NewServiceAt(dir)
	cfg := domain.DefaultConfig()
	cfg.RewardOverrides["reward-1"] = domain.AlertStyle{
		TitleTemplate: "{user} picked {reward}",
		AccentColor:   "#22c55e",
	}
	if err := service.Save(cfg); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	style := service.ResolveStyle("reward-1")
	if style.TitleTemplate != "{user} picked {reward}" {
		t.Fatalf("TitleTemplate = %q", style.TitleTemplate)
	}
	if style.AccentColor != "#22c55e" {
		t.Fatalf("AccentColor = %q", style.AccentColor)
	}
	if style.DurationMS != domain.DefaultConfig().DefaultStyle.DurationMS {
		t.Fatalf("DurationMS = %d", style.DurationMS)
	}
}
```

- [ ] **Step 2: Run tests to verify they fail**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/config
```

Expected: FAIL because package `internal/config` does not exist.

- [ ] **Step 3: Create config service**

Move the config implementation into `internal/config/service.go`:

```go
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"StreamPointsOverlay/internal/domain"
)

type Service struct {
	dataDir   string
	assetsDir string
	path      string
	config    domain.AppConfig
}

func NewService() (*Service, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	return newService(filepath.Join(base, domain.AppName))
}

func NewServiceAt(dataDir string) *Service {
	service, err := newService(dataDir)
	if err != nil {
		return &Service{dataDir: dataDir, assetsDir: filepath.Join(dataDir, "assets"), path: filepath.Join(dataDir, "config.json"), config: domain.DefaultConfig()}
	}
	return service
}

func newService(dataDir string) (*Service, error) {
	assetsDir := filepath.Join(dataDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return nil, err
	}
	service := &Service{
		dataDir:   dataDir,
		assetsDir: assetsDir,
		path:      filepath.Join(dataDir, "config.json"),
		config:    domain.DefaultConfig(),
	}
	return service, nil
}

func (s *Service) Load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s.Save(s.config)
	}
	if err != nil {
		return err
	}
	cfg := domain.DefaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}
	s.config = Normalize(cfg)
	return nil
}

func Normalize(cfg domain.AppConfig) domain.AppConfig {
	if cfg.Version == 0 {
		cfg.Version = domain.ConfigVersion
	}
	if cfg.OverlayPort == 0 {
		cfg.OverlayPort = domain.DefaultPort
	}
	defaults := domain.DefaultConfig()
	if cfg.DefaultStyle.DurationMS == 0 {
		cfg.DefaultStyle = defaults.DefaultStyle
	}
	if cfg.DefaultStyle.Volume == 0 {
		cfg.DefaultStyle.Volume = 0.6
	}
	if cfg.RewardOverrides == nil {
		cfg.RewardOverrides = map[string]domain.AlertStyle{}
	}
	if cfg.Assets == nil {
		cfg.Assets = []domain.Asset{}
	}
	return cfg
}

func (s *Service) Save(cfg domain.AppConfig) error {
	cfg = Normalize(cfg)
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.dataDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(s.path, data, 0o600); err != nil {
		return err
	}
	s.config = cfg
	return nil
}

func (s *Service) Config() domain.AppConfig {
	return s.config
}

func (s *Service) DataDir() string {
	return s.dataDir
}

func (s *Service) AssetsDir() string {
	return s.assetsDir
}

func (s *Service) ResolveStyle(rewardID string) domain.AlertStyle {
	style := s.config.DefaultStyle
	if override, ok := s.config.RewardOverrides[rewardID]; ok {
		style = domain.MergeStyle(style, override)
	}
	return style
}

func (s *Service) FindAsset(id string) (domain.Asset, bool) {
	for _, asset := range s.config.Assets {
		if asset.ID == id {
			return asset, true
		}
	}
	return domain.Asset{}, false
}

func (s *Service) UpsertAsset(asset domain.Asset) error {
	cfg := s.config
	for i := range cfg.Assets {
		if cfg.Assets[i].ID == asset.ID {
			cfg.Assets[i] = asset
			return s.Save(cfg)
		}
	}
	cfg.Assets = append(cfg.Assets, asset)
	return s.Save(cfg)
}
```

- [ ] **Step 4: Update main aliases and app wiring**

Replace `config_service.go` with:

```go
package main

import "StreamPointsOverlay/internal/config"

type ConfigService = config.Service

var NewConfigService = config.NewService
```

Update `app.go` fallback config construction to use `config.NewServiceAt("")` only if needed, or keep a package-main helper:

```go
config, err := NewConfigService()
app := &App{config: config}
if err != nil {
	app.lastErr = err.Error()
	config = configpkg.NewServiceAt("")
	app.config = config
}
```

Use an import alias in `app.go`:

```go
configpkg "StreamPointsOverlay/internal/config"
```

- [ ] **Step 5: Run config tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/config
```

Expected: PASS.

- [ ] **Step 6: Run full tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./...
```

Expected: PASS.

- [ ] **Step 7: Commit**

Run:

```bash
git add internal/config config_service.go app.go
git commit -m "refactor: move config service into internal package"
```

## Task 3: Assets Package

**Files:**
- Create: `internal/assets/service.go`
- Modify: `asset_service.go`
- Modify: `app.go`

- [ ] **Step 1: Write failing asset package compile test**

Create `internal/assets/service_test.go`:

```go
package assets

import (
	"os"
	"path/filepath"
	"testing"

	"StreamPointsOverlay/internal/config"
)

func TestImportPathCopiesAssetAndStoresMetadata(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "sound.wav")
	if err := os.WriteFile(source, []byte("audio"), 0o644); err != nil {
		t.Fatalf("write source: %v", err)
	}
	cfg := config.NewServiceAt(filepath.Join(dir, "data"))
	service := NewService(cfg)

	asset, err := service.ImportPath("sound", source)
	if err != nil {
		t.Fatalf("ImportPath() error = %v", err)
	}

	if asset.Kind != "sound" {
		t.Fatalf("Kind = %q", asset.Kind)
	}
	if asset.Name != "sound.wav" {
		t.Fatalf("Name = %q", asset.Name)
	}
	if _, err := os.Stat(asset.Path); err != nil {
		t.Fatalf("copied asset stat: %v", err)
	}
	if _, ok := cfg.FindAsset(asset.ID); !ok {
		t.Fatal("asset metadata was not stored")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/assets
```

Expected: FAIL because package `internal/assets` does not exist.

- [ ] **Step 3: Create assets service**

Move backend-only logic to `internal/assets/service.go`:

```go
package assets

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"StreamPointsOverlay/internal/domain"
)

type Store interface {
	AssetsDir() string
	UpsertAsset(domain.Asset) error
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) ImportPath(kind, source string) (domain.Asset, error) {
	if kind != "image" && kind != "sound" {
		return domain.Asset{}, fmt.Errorf("unsupported asset kind %q", kind)
	}
	info, err := os.Stat(source)
	if err != nil {
		return domain.Asset{}, err
	}
	id, err := randomID()
	if err != nil {
		return domain.Asset{}, err
	}
	ext := strings.ToLower(filepath.Ext(source))
	name := filepath.Base(source)
	target := filepath.Join(s.store.AssetsDir(), id+ext)
	if err := copyFile(source, target); err != nil {
		return domain.Asset{}, err
	}
	asset := domain.Asset{
		ID:        id,
		Kind:      kind,
		Name:      name,
		Path:      target,
		MIME:      mime.TypeByExtension(ext),
		Size:      info.Size(),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.store.UpsertAsset(asset); err != nil {
		return domain.Asset{}, err
	}
	return asset, nil
}

func randomID() (string, error) {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func copyFile(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(target)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
```

- [ ] **Step 4: Keep Wails file dialog in App layer**

Replace `asset_service.go` with a Wails adapter that delegates to `internal/assets`:

```go
package main

import (
	"fmt"

	assetspkg "StreamPointsOverlay/internal/assets"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type AssetService = assetspkg.Service

func NewAssetService(config *ConfigService) *AssetService {
	return assetspkg.NewService(config)
}

func importAssetWithDialog(service *AssetService, kind string, app *App) (Asset, error) {
	filters := []runtime.FileFilter{}
	switch kind {
	case "image":
		filters = append(filters, runtime.FileFilter{DisplayName: "Images", Pattern: "*.png;*.jpg;*.jpeg;*.gif;*.webp"})
	case "sound":
		filters = append(filters, runtime.FileFilter{DisplayName: "Audio", Pattern: "*.mp3;*.wav;*.ogg"})
	default:
		return Asset{}, fmt.Errorf("unsupported asset kind %q", kind)
	}

	path, err := runtime.OpenFileDialog(app.ctx, runtime.OpenDialogOptions{
		Title:   "Import " + kind,
		Filters: filters,
	})
	if err != nil {
		return Asset{}, err
	}
	if path == "" {
		return Asset{}, fmt.Errorf("no file selected")
	}
	return service.ImportPath(kind, path)
}
```

Change `App.ImportAsset` in `app.go`:

```go
func (a *App) ImportAsset(kind string) (Asset, error) {
	return importAssetWithDialog(a.assets, kind, a)
}
```

- [ ] **Step 5: Run asset tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/assets
```

Expected: PASS.

- [ ] **Step 6: Run full tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./...
```

Expected: PASS.

- [ ] **Step 7: Commit**

Run:

```bash
git add internal/assets asset_service.go app.go
git commit -m "refactor: move asset import logic into internal package"
```

## Task 4: Overlay Package

**Files:**
- Create: `internal/overlay/server.go`
- Create: `internal/overlay/fonts/nunito-v16-latin-regular.woff2`
- Create: `internal/overlay/fonts/nunito-latin-600.woff2`
- Create: `internal/overlay/fonts/nunito-latin-700.woff2`
- Create: `internal/overlay/fonts/nunito-latin-800.woff2`
- Create: `internal/overlay/origin_test.go`
- Modify: `overlay_server.go`
- Modify: `app.go`

- [ ] **Step 1: Write failing origin tests**

Create `internal/overlay/origin_test.go`:

```go
package overlay

import (
	"net/http"
	"testing"
)

func TestSameLocalWebSocketOriginAllowsMatchingLocalOrigin(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:38427/overlay/events", nil)
	req.Host = "127.0.0.1:38427"
	req.Header.Set("Origin", "http://127.0.0.1:38427")

	if !sameLocalWebSocketOrigin(req) {
		t.Fatal("sameLocalWebSocketOrigin() = false, want true")
	}
}

func TestSameLocalWebSocketOriginRejectsMismatchedOrigin(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:38427/overlay/events", nil)
	req.Host = "127.0.0.1:38427"
	req.Header.Set("Origin", "http://localhost:38427")

	if sameLocalWebSocketOrigin(req) {
		t.Fatal("sameLocalWebSocketOrigin() = true, want false")
	}
}

func TestSameLocalWebSocketOriginRejectsRemoteHost(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "http://example.com/overlay/events", nil)
	req.Host = "example.com"

	if sameLocalWebSocketOrigin(req) {
		t.Fatal("sameLocalWebSocketOrigin() = true, want false")
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/overlay
```

Expected: FAIL because package `internal/overlay` does not exist.

- [ ] **Step 3: Move overlay server**

Move `overlay_server.go` implementation into `internal/overlay/server.go` with:

```go
package overlay
```

Copy the current overlay font assets into package-local embed paths before compiling:

```bash
mkdir -p internal/overlay/fonts
cp frontend/src/assets/fonts/nunito-v16-latin-regular.woff2 internal/overlay/fonts/
cp frontend/src/assets/fonts/nunito-latin-600.woff2 internal/overlay/fonts/
cp frontend/src/assets/fonts/nunito-latin-700.woff2 internal/overlay/fonts/
cp frontend/src/assets/fonts/nunito-latin-800.woff2 internal/overlay/fonts/
```

Update all domain types and constants:

```go
import "StreamPointsOverlay/internal/domain"
```

Use these interfaces and names:

```go
type ConfigProvider interface {
	Config() domain.AppConfig
	FindAsset(id string) (domain.Asset, bool)
}

type Server struct {
	config   ConfigProvider
	server   *http.Server
	upgrader websocket.Upgrader
	mu       sync.Mutex
	clients  map[*websocket.Conn]struct{}
	port     int
}

func NewServer(config ConfigProvider) *Server
func (s *Server) Start(port int) error
func (s *Server) Stop(ctx context.Context) error
func (s *Server) URL() string
func (s *Server) Broadcast(event domain.AlertEvent)
```

Keep the embedded font declaration in this package:

```go
//go:embed fonts/*.woff2
```

- [ ] **Step 4: Replace package-main overlay file with aliases**

Replace `overlay_server.go` with:

```go
package main

import "StreamPointsOverlay/internal/overlay"

type OverlayServer = overlay.Server

var NewOverlayServer = overlay.NewServer
```

- [ ] **Step 5: Run overlay tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/overlay
```

Expected: PASS.

- [ ] **Step 6: Run full tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./...
```

Expected: PASS.

- [ ] **Step 7: Commit**

Run:

```bash
git add internal/overlay overlay_server.go
git commit -m "refactor: move overlay server into internal package"
```

## Task 5: Update Package

**Files:**
- Create: `internal/update/service.go`
- Create: `internal/update/version_test.go`
- Modify: `update_service.go`

- [ ] **Step 1: Write failing version tests**

Create `internal/update/version_test.go`:

```go
package update

import "testing"

func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		current   string
		candidate string
		want      bool
	}{
		{"0.1.2", "v0.1.3", true},
		{"0.1.2", "v0.2.0", true},
		{"0.1.2", "v1.0.0", true},
		{"0.1.2", "v0.1.2", false},
		{"0.1.2", "v0.1.1", false},
	}

	for _, tt := range tests {
		if got := isNewerVersion(tt.current, tt.candidate); got != tt.want {
			t.Fatalf("isNewerVersion(%q, %q) = %v, want %v", tt.current, tt.candidate, got, tt.want)
		}
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/update
```

Expected: FAIL because package `internal/update` does not exist.

- [ ] **Step 3: Move update service**

Move `update_service.go` implementation into `internal/update/service.go` with:

```go
package update
```

Rename `UpdateService` to `Service`, `NewUpdateService` to `NewService`, and use domain types/constants:

```go
import "StreamPointsOverlay/internal/domain"

func (s *Service) Check(includePrerelease bool) (domain.UpdateResult, error)
func (s *Service) DownloadAndLaunch(update domain.UpdateResult) (domain.UpdateResult, error)
```

Replace `appVersion`, `repoOwner`, and `repoName` with `domain.AppVersion`, `domain.RepoOwner`, and `domain.RepoName`.

- [ ] **Step 4: Replace package-main update file with aliases**

Replace `update_service.go` with:

```go
package main

import "StreamPointsOverlay/internal/update"

type UpdateService = update.Service

var NewUpdateService = update.NewService
```

- [ ] **Step 5: Run update tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/update
```

Expected: PASS.

- [ ] **Step 6: Run full tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./...
```

Expected: PASS.

- [ ] **Step 7: Commit**

Run:

```bash
git add internal/update update_service.go
git commit -m "refactor: move update service into internal package"
```

## Task 6: Auth Package

**Files:**
- Create: `internal/auth/service.go`
- Modify: `auth_service.go`

- [ ] **Step 1: Write failing auth status test**

Create `internal/auth/service_test.go`:

```go
package auth

import (
	"testing"

	"StreamPointsOverlay/internal/domain"
)

func TestStatusReportsMissingClientIDAndDeviceAuth(t *testing.T) {
	service := &Service{}

	status := service.Status("")

	if !status.NeedsClientID {
		t.Fatal("NeedsClientID = false, want true")
	}
	if !status.NeedsDeviceAuth {
		t.Fatal("NeedsDeviceAuth = false, want true")
	}
	if status.Message != "Enter your Twitch Client ID to start." {
		t.Fatalf("Message = %q", status.Message)
	}
}

func TestStatusUsesTwitchScopeConstant(t *testing.T) {
	if domain.TwitchScope != "channel:read:redemptions" {
		t.Fatalf("TwitchScope = %q", domain.TwitchScope)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/auth
```

Expected: FAIL because package `internal/auth` does not exist.

- [ ] **Step 3: Move auth service**

Move `auth_service.go` implementation into `internal/auth/service.go` with:

```go
package auth
```

Rename `AuthService` to `Service`, `NewAuthService` to `NewService`, and update domain references:

```go
func NewService() *Service
func (s *Service) Status(clientID string) domain.AuthStatus
func (s *Service) StartDeviceAuth(clientID string) (domain.DeviceAuthSession, error)
func (s *Service) PollDeviceAuth(clientID, deviceCode string) (domain.AuthStatus, error)
```

Replace constants with `domain.TwitchScope`, `domain.KeyringService`, and `domain.KeyringTokenUser`.

- [ ] **Step 4: Replace package-main auth file with aliases**

Replace `auth_service.go` with:

```go
package main

import "StreamPointsOverlay/internal/auth"

type AuthService = auth.Service

var NewAuthService = auth.NewService
```

- [ ] **Step 5: Run auth tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/auth
```

Expected: PASS.

- [ ] **Step 6: Run full tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./...
```

Expected: PASS.

- [ ] **Step 7: Commit**

Run:

```bash
git add internal/auth auth_service.go
git commit -m "refactor: move auth service into internal package"
```

## Task 7: Twitch Package And Wails Event Boundary

**Files:**
- Create: `internal/twitch/service.go`
- Create: `internal/twitch/alert_test.go`
- Modify: `twitch_service.go`
- Modify: `app.go`

- [ ] **Step 1: Write failing alert callback test**

Create `internal/twitch/alert_test.go`:

```go
package twitch

import (
	"testing"

	"StreamPointsOverlay/internal/domain"
)

type fakeStyles struct{}

func (fakeStyles) ResolveStyle(rewardID string) domain.AlertStyle {
	return domain.AlertStyle{TitleTemplate: rewardID}
}

type fakeBroadcaster struct {
	event domain.AlertEvent
}

func (f *fakeBroadcaster) Broadcast(event domain.AlertEvent) {
	f.event = event
}

func TestSendTestAlertBroadcastsAndNotifiesCallback(t *testing.T) {
	broadcaster := &fakeBroadcaster{}
	service := NewService(nil, fakeStyles{}, broadcaster)

	var callbackEvent domain.AlertEvent
	service.OnAlert(func(event domain.AlertEvent) {
		callbackEvent = event
	})

	event := service.SendTestAlert("reward-1")

	if event.RewardID != "reward-1" {
		t.Fatalf("RewardID = %q", event.RewardID)
	}
	if broadcaster.event.ID != event.ID {
		t.Fatalf("broadcast ID = %q, want %q", broadcaster.event.ID, event.ID)
	}
	if callbackEvent.ID != event.ID {
		t.Fatalf("callback ID = %q, want %q", callbackEvent.ID, event.ID)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/twitch
```

Expected: FAIL because package `internal/twitch` does not exist.

- [ ] **Step 3: Move Twitch service and remove Wails dependency**

Move `twitch_service.go` implementation into `internal/twitch/service.go` with:

```go
package twitch
```

Use these interfaces:

```go
type Auth interface {
	AccessToken(clientID string) (string, error)
}

type Config interface {
	Config() domain.AppConfig
	ResolveStyle(rewardID string) domain.AlertStyle
}

type Broadcaster interface {
	Broadcast(domain.AlertEvent)
}
```

Rename `TwitchService` to `Service`, `NewTwitchService` to `NewService`, and remove `AttachApp`. Add callback support:

```go
type Service struct {
	auth      Auth
	config    Config
	broadcast Broadcaster
	client    *http.Client
	mu        sync.Mutex
	status    domain.TwitchStatus
	cancel    context.CancelFunc
	onAlert   func(domain.AlertEvent)
}

func (s *Service) OnAlert(fn func(domain.AlertEvent)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onAlert = fn
}

func (s *Service) emitAlert(event domain.AlertEvent) {
	s.broadcast.Broadcast(event)
	s.mu.Lock()
	onAlert := s.onAlert
	s.mu.Unlock()
	if onAlert != nil {
		onAlert(event)
	}
}
```

In `SendTestAlert` and `handleNotification`, replace direct overlay/Wails calls with:

```go
s.emitAlert(event)
```

- [ ] **Step 4: Replace package-main twitch file with aliases**

Replace `twitch_service.go` with:

```go
package main

import "StreamPointsOverlay/internal/twitch"

type TwitchService = twitch.Service

var NewTwitchService = twitch.NewService
```

- [ ] **Step 5: Wire Wails runtime events from App**

Update `NewApp` in `app.go` after creating `a.twitch`:

```go
app.twitch.OnAlert(func(event AlertEvent) {
	if app.ctx != nil {
		runtime.EventsEmit(app.ctx, "alert:received", event)
	}
})
```

Update `SendTestAlert` in `App` if test alerts should continue emitting `alert:test` separately:

```go
func (a *App) SendTestAlert(rewardID string) AlertEvent {
	event := a.twitch.SendTestAlert(rewardID)
	if a.ctx != nil {
		runtime.EventsEmit(a.ctx, "alert:test", event)
	}
	return event
}
```

If this would duplicate `alert:received` for test alerts, keep test alerts on `alert:test` only by adding a separate `OnReceivedAlert` callback for live notifications. Preserve current behavior observed before refactor.

- [ ] **Step 6: Run twitch tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./internal/twitch
```

Expected: PASS.

- [ ] **Step 7: Run full tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./...
```

Expected: PASS.

- [ ] **Step 8: Commit**

Run:

```bash
git add internal/twitch twitch_service.go app.go
git commit -m "refactor: move twitch listener into internal package"
```

## Task 8: Cleanup Aliases And Verify Boundaries

**Files:**
- Modify: `app.go`
- Modify or delete: `types.go`
- Modify or delete: `asset_service.go`
- Modify or delete: `auth_service.go`
- Modify or delete: `config_service.go`
- Modify or delete: `overlay_server.go`
- Modify or delete: `twitch_service.go`
- Modify or delete: `update_service.go`

- [ ] **Step 1: Search for Wails imports in internal packages**

Run:

```bash
rg -n "wailsapp/wails|pkg/runtime" internal
```

Expected: no matches.

- [ ] **Step 2: Search for package-main dependency from internal packages**

Run:

```bash
rg -n "package main|StreamPointsOverlay\"" internal
```

Expected: no `package main` and no imports of the root module except allowed `StreamPointsOverlay/internal/...` imports.

- [ ] **Step 3: Remove unnecessary root aliases**

If Wails bindings compile without root aliases, delete empty wrapper files. Keep `types.go` aliases if Wails generation or frontend type bindings still need `main.AppState`, `main.AppConfig`, and related names.

- [ ] **Step 4: Run gofmt**

Run:

```bash
gofmt -w app.go types.go asset_service.go auth_service.go config_service.go overlay_server.go twitch_service.go update_service.go internal/domain/*.go internal/config/*.go internal/assets/*.go internal/auth/*.go internal/overlay/*.go internal/twitch/*.go internal/update/*.go
```

Expected: command exits 0.

- [ ] **Step 5: Run full tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./...
```

Expected: PASS.

- [ ] **Step 6: Inspect git diff for accidental frontend changes**

Run:

```bash
git diff --stat
git diff --name-only
```

Expected: backend/internal files only, plus any existing unrelated user changes still unstaged. Do not stage unrelated frontend files.

- [ ] **Step 7: Commit cleanup**

Run:

```bash
git add app.go types.go asset_service.go auth_service.go config_service.go overlay_server.go twitch_service.go update_service.go internal
git commit -m "refactor: clean backend package boundaries"
```

## Final Verification

- [ ] **Step 1: Run full Go tests**

Run:

```bash
GOCACHE="$PWD/.cache/go-build" go test ./...
```

Expected: PASS.

- [ ] **Step 2: Verify Wails-facing method signatures**

Run:

```bash
rg -n "func \\(a \\*App\\) (GetAppState|SaveConfig|ImportAsset|StartDeviceAuth|PollDeviceAuth|DisconnectTwitch|RefreshRewards|SendTestAlert|CheckForUpdates|DownloadAndInstallUpdate|OpenOverlay|RevealDataDir|QuitApp)" app.go
```

Expected: all methods are still present.

- [ ] **Step 3: Verify no internal Wails imports**

Run:

```bash
rg -n "wailsapp/wails|pkg/runtime" internal
```

Expected: no matches.

- [ ] **Step 4: Review final diff**

Run:

```bash
git diff --stat HEAD
```

Expected: no uncommitted backend refactor changes after the final cleanup commit. Existing unrelated user changes may remain.
