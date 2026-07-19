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
		TwitchClientID:          DefaultTwitchClientID,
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
