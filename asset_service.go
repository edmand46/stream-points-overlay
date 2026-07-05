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
