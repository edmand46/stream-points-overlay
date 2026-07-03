package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"mime"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

type AssetService struct {
	config *ConfigService
}

func NewAssetService(config *ConfigService) *AssetService {
	return &AssetService{config: config}
}

func (s *AssetService) Import(kind string, app *App) (Asset, error) {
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
	return s.ImportPath(kind, path)
}

func (s *AssetService) ImportPath(kind, source string) (Asset, error) {
	info, err := os.Stat(source)
	if err != nil {
		return Asset{}, err
	}
	id, err := randomID()
	if err != nil {
		return Asset{}, err
	}
	ext := strings.ToLower(filepath.Ext(source))
	name := filepath.Base(source)
	target := filepath.Join(s.config.AssetsDir(), id+ext)
	if err := copyFile(source, target); err != nil {
		return Asset{}, err
	}
	asset := Asset{
		ID:        id,
		Kind:      kind,
		Name:      name,
		Path:      target,
		MIME:      mime.TypeByExtension(ext),
		Size:      info.Size(),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.config.UpsertAsset(asset); err != nil {
		return Asset{}, err
	}
	return asset, nil
}

func randomID() (string, error) {
	var b [12]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func copyFile(source, target string) error {
	in, err := os.Open(source)
	if err != nil {
		return err
	}
	defer in.Close()

	out, err := os.Create(target)
	if err != nil {
		return err
	}
	defer out.Close()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}
