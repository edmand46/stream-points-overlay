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
	if cfg.DefaultStyle.BackgroundColor != "#1a1a22" {
		t.Fatalf("BackgroundColor = %q", cfg.DefaultStyle.BackgroundColor)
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
