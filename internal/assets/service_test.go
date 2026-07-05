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
