package assets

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

	"StreamPointsOverlay/internal/domain"
)

type Store interface {
	AssetsDir() string
	UpsertAsset(domain.Asset) error
}

type Service struct {
	store Store
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func (s *Service) ImportPath(kind, source string) (domain.Asset, error) {
	switch kind {
	case "image", "sound":
	default:
		return domain.Asset{}, fmt.Errorf("unsupported asset kind %q", kind)
	}

	info, err := os.Stat(source)
	if err != nil {
		return domain.Asset{}, err
	}
	id, err := randomID()
	if err != nil {
		return domain.Asset{}, err
	}
	ext := strings.ToLower(filepath.Ext(source))
	name := filepath.Base(source)
	target := filepath.Join(s.store.AssetsDir(), id+ext)
	if err := copyFile(source, target); err != nil {
		return domain.Asset{}, err
	}
	asset := domain.Asset{
		ID:        id,
		Kind:      kind,
		Name:      name,
		Path:      target,
		MIME:      mime.TypeByExtension(ext),
		Size:      info.Size(),
		CreatedAt: time.Now().UTC().Format(time.RFC3339),
	}
	if err := s.store.UpsertAsset(asset); err != nil {
		return domain.Asset{}, err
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
