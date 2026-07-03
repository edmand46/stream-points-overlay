package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

type ConfigService struct {
	dataDir   string
	assetsDir string
	path      string
	config    AppConfig
}

func NewConfigService() (*ConfigService, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dataDir := filepath.Join(base, appName)
	assetsDir := filepath.Join(dataDir, "assets")
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return nil, err
	}
	service := &ConfigService{
		dataDir:   dataDir,
		assetsDir: assetsDir,
		path:      filepath.Join(dataDir, "config.json"),
		config:    defaultConfig(),
	}
	if err := service.Load(); err != nil {
		return nil, err
	}
	return service, nil
}

func defaultConfig() AppConfig {
	return AppConfig{
		Version:                 configVersion,
		OverlayPort:             defaultPort,
		IncludePrereleaseUpdate: false,
		DefaultStyle: AlertStyle{
			TitleTemplate:   "{user} redeemed {reward}",
			Volume:          0.6,
			DurationMS:      8000,
			BackgroundColor: "#2e1263",
			TextColor:       "#ffffff",
			AccentColor:     "#7c3aed",
			Animation:       "pop",
			ConfettiEnabled: true,
			ConfettiMode:    "user",
		},
		RewardOverrides: map[string]AlertStyle{},
		Assets:          []Asset{},
	}
}

func (s *ConfigService) Load() error {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s.Save(s.config)
	}
	if err != nil {
		return err
	}
	cfg := defaultConfig()
	if err := json.Unmarshal(data, &cfg); err != nil {
		return fmt.Errorf("parse config: %w", err)
	}
	s.config = normalizeConfig(cfg)
	return nil
}

func normalizeConfig(cfg AppConfig) AppConfig {
	if cfg.Version == 0 {
		cfg.Version = configVersion
	}
	if cfg.OverlayPort == 0 {
		cfg.OverlayPort = defaultPort
	}
	if cfg.DefaultStyle.DurationMS == 0 {
		cfg.DefaultStyle = defaultConfig().DefaultStyle
	}
	if cfg.DefaultStyle.Volume == 0 {
		cfg.DefaultStyle.Volume = 0.6
	}
	if cfg.RewardOverrides == nil {
		cfg.RewardOverrides = map[string]AlertStyle{}
	}
	if cfg.Assets == nil {
		cfg.Assets = []Asset{}
	}
	return cfg
}

func (s *ConfigService) Save(cfg AppConfig) error {
	cfg = normalizeConfig(cfg)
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

func (s *ConfigService) Config() AppConfig {
	return s.config
}

func (s *ConfigService) DataDir() string {
	return s.dataDir
}

func (s *ConfigService) AssetsDir() string {
	return s.assetsDir
}

func (s *ConfigService) ResolveStyle(rewardID string) AlertStyle {
	style := s.config.DefaultStyle
	if override, ok := s.config.RewardOverrides[rewardID]; ok {
		style = mergeStyle(style, override)
	}
	return style
}

func mergeStyle(base AlertStyle, override AlertStyle) AlertStyle {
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

func (s *ConfigService) FindAsset(id string) (Asset, bool) {
	for _, asset := range s.config.Assets {
		if asset.ID == id {
			return asset, true
		}
	}
	return Asset{}, false
}

func (s *ConfigService) UpsertAsset(asset Asset) error {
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
