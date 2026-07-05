package main

import "StreamPointsOverlay/internal/domain"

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
