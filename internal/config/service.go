package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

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
	dataDir := filepath.Join(base, domain.AppName)
	service, err := newServiceAt(dataDir)
	if err != nil {
		return nil, err
	}
	if err := service.Load(); err != nil {
		return nil, err
	}
	return service, nil
}

func NewServiceAt(dataDir string) *Service {
	service, _ := newServiceAt(dataDir)
	return service
}

func newServiceAt(dataDir string) (*Service, error) {
	service := &Service{
		dataDir: dataDir,
		config:  domain.DefaultConfig(),
	}
	if dataDir == "" {
		return service, nil
	}
	service.assetsDir = filepath.Join(dataDir, "assets")
	service.path = filepath.Join(dataDir, "config.json")
	if err := os.MkdirAll(service.assetsDir, 0o755); err != nil {
		return nil, err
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
	if strings.TrimSpace(cfg.TwitchClientID) == "" {
		cfg.TwitchClientID = domain.DefaultTwitchClientID
	}
	if cfg.DefaultStyle.DurationMS == 0 {
		cfg.DefaultStyle = domain.DefaultConfig().DefaultStyle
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
	if s.dataDir == "" || s.path == "" {
		s.config = cfg
		return nil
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
