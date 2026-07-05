package main

import (
	"os"
	"strings"
	"testing"
)

func TestLegacyBackendShimFilesRemoved(t *testing.T) {
	legacyFiles := []string{
		"auth_service.go",
		"config_service.go",
		"overlay_server.go",
		"twitch_service.go",
		"update_service.go",
	}

	for _, path := range legacyFiles {
		if _, err := os.Stat(path); err == nil {
			t.Fatalf("legacy backend shim file %q still exists", path)
		} else if !os.IsNotExist(err) {
			t.Fatalf("stat %q: %v", path, err)
		}
	}
}

func TestAssetDialogAdapterDoesNotExposeLegacyServiceAPI(t *testing.T) {
	source, err := os.ReadFile("asset_service.go")
	if err != nil {
		t.Fatalf("read asset_service.go: %v", err)
	}

	content := string(source)
	disallowed := []string{
		"type AssetService =",
		"func NewAssetService(",
	}

	for _, snippet := range disallowed {
		if strings.Contains(content, snippet) {
			t.Fatalf("asset_service.go still exposes legacy API snippet %q", snippet)
		}
	}
}
