package main

import (
	assetspkg "StreamPointsOverlay/internal/assets"
	authpkg "StreamPointsOverlay/internal/auth"
	configpkg "StreamPointsOverlay/internal/config"
	"StreamPointsOverlay/internal/overlay"
	"StreamPointsOverlay/internal/twitch"
	updatepkg "StreamPointsOverlay/internal/update"
	"context"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type App struct {
	ctx     context.Context
	config  *configpkg.Service
	assets  *assetspkg.Service
	auth    *authpkg.Service
	twitch  *twitch.Service
	overlay *overlay.Server
	updates *updatepkg.Service
	lastErr string
}

func NewApp() *App {
	config, err := configpkg.NewService()
	app := &App{config: config}
	if err != nil {
		app.lastErr = err.Error()
		config = configpkg.NewServiceAt("")
		app.config = config
	}
	app.assets = assetspkg.NewService(app.config)
	app.auth = authpkg.NewService()
	app.overlay = overlay.NewServer(app.config)
	app.twitch = twitch.NewService(app.auth, app.config, app.overlay)
	app.updates = updatepkg.NewService()
	app.twitch.OnReceivedAlert(func(event AlertEvent) {
		if app.ctx != nil {
			runtime.EventsEmit(app.ctx, "alert:received", event)
		}
	})
	app.twitch.OnTestAlert(func(event AlertEvent) {
		if app.ctx != nil {
			runtime.EventsEmit(app.ctx, "alert:test", event)
		}
	})
	return app
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	if err := a.overlay.Start(a.config.Config().OverlayPort); err != nil {
		a.lastErr = err.Error()
	}
	_ = a.auth.Validate(a.config.Config().TwitchClientID)
	_ = a.twitch.Start(ctx)
	go func() {
		update, err := a.updates.Check(a.config.Config().IncludePrereleaseUpdate)
		if err == nil && update.Available {
			runtime.EventsEmit(ctx, "update:available", update)
		}
	}()
}

func (a *App) shutdown(ctx context.Context) {
	a.twitch.Stop()
	_ = a.overlay.Stop(ctx)
}

func (a *App) beforeClose(ctx context.Context) bool {
	runtime.WindowHide(ctx)
	return true
}

func (a *App) GetAppState() AppState {
	return a.state(nil)
}

func (a *App) SaveConfig(cfg AppConfig) (AppState, error) {
	oldCfg := a.config.Config()
	if cfg.OverlayPort != oldCfg.OverlayPort {
		if err := a.overlay.Start(cfg.OverlayPort); err != nil {
			return a.state(nil), err
		}
	}
	if err := a.config.Save(cfg); err != nil {
		if cfg.OverlayPort != oldCfg.OverlayPort {
			_ = a.overlay.Start(oldCfg.OverlayPort)
		}
		return a.state(nil), err
	}
	return a.state(nil), nil
}

func (a *App) ImportAsset(kind string) (Asset, error) {
	return importAssetWithDialog(a.assets, kind, a)
}

func (a *App) StartDeviceAuth(clientID string) (DeviceAuthSession, error) {
	cfg := a.config.Config()
	cfg.TwitchClientID = clientID
	if err := a.config.Save(cfg); err != nil {
		return DeviceAuthSession{}, err
	}
	return a.auth.StartDeviceAuth(clientID)
}

func (a *App) PollDeviceAuth(deviceCode string) (AppState, error) {
	_, err := a.auth.PollDeviceAuth(a.config.Config().TwitchClientID, deviceCode)
	if err != nil {
		return a.state(nil), err
	}
	_ = a.twitch.Start(a.ctx)
	return a.state(nil), nil
}

func (a *App) DisconnectTwitch() (AppState, error) {
	a.twitch.Stop()
	if err := a.auth.Disconnect(); err != nil {
		return a.state(nil), err
	}
	return a.state(nil), nil
}

func (a *App) RefreshRewards() (AppState, error) {
	_, err := a.twitch.RefreshRewards(a.ctx)
	return a.state(nil), err
}

func (a *App) SendTestAlert(rewardID string) AlertEvent {
	return a.twitch.SendTestAlert(rewardID)
}

func (a *App) CheckForUpdates() (UpdateResult, error) {
	update, err := a.updates.Check(a.config.Config().IncludePrereleaseUpdate)
	return update, err
}

func (a *App) DownloadAndInstallUpdate(update UpdateResult) (UpdateResult, error) {
	return a.updates.DownloadAndLaunch(update)
}

func (a *App) OpenOverlay() error {
	runtime.BrowserOpenURL(a.ctx, a.overlay.URL())
	return nil
}

func (a *App) RevealDataDir() error {
	runtime.BrowserOpenURL(a.ctx, "file://"+a.config.DataDir())
	return nil
}

func (a *App) QuitApp() {
	runtime.Quit(a.ctx)
}

func (a *App) state(update *UpdateResult) AppState {
	cfg := a.config.Config()
	return AppState{
		Config:     cfg,
		Auth:       a.auth.Status(cfg.TwitchClientID),
		Twitch:     a.twitch.Status(),
		OverlayURL: a.overlay.URL(),
		DataDir:    a.config.DataDir(),
		AssetsDir:  a.config.AssetsDir(),
		Version:    appVersion,
		LastUpdate: update,
		LastError:  a.lastErr,
		Capabilities: Capabilities{
			TwitchDeviceCode: true,
			KeyringTokens:    true,
			LocalOverlay:     true,
			GitHubUpdates:    true,
			TrayBackground:   true,
		},
	}
}

func (a *App) DebugSummary() string {
	return fmt.Sprintf("%s %s overlay=%s at=%s", appName, appVersion, a.overlay.URL(), time.Now().Format(time.RFC3339))
}
