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
