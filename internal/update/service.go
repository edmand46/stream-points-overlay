package update

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"StreamPointsOverlay/internal/domain"
)

type Service struct {
	client *http.Client
}

func NewService() *Service {
	return &Service{client: &http.Client{Timeout: 30 * time.Second}}
}

func (s *Service) Check(includePrerelease bool) (domain.UpdateResult, error) {
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("https://api.github.com/repos/%s/%s/releases", domain.RepoOwner, domain.RepoName), nil)
	if err != nil {
		return domain.UpdateResult{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := s.client.Do(req)
	if err != nil {
		return domain.UpdateResult{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return domain.UpdateResult{Current: domain.AppVersion, Message: "No GitHub releases found yet."}, nil
	}
	if resp.StatusCode >= 400 {
		return domain.UpdateResult{}, fmt.Errorf("GitHub releases request failed: %s", resp.Status)
	}
	var releases []githubRelease
	if err := json.NewDecoder(resp.Body).Decode(&releases); err != nil {
		return domain.UpdateResult{}, err
	}
	for _, release := range releases {
		if release.Draft || (release.Prerelease && !includePrerelease) {
			continue
		}
		if !isNewerVersion(domain.AppVersion, release.TagName) {
			return domain.UpdateResult{Current: domain.AppVersion, Latest: release.TagName, Message: "You are up to date."}, nil
		}
		result := domain.UpdateResult{
			Available:    true,
			Current:      domain.AppVersion,
			Latest:       release.TagName,
			Name:         release.Name,
			URL:          release.HTMLURL,
			Prerelease:   release.Prerelease,
			PublishedAt:  release.PublishedAt,
			ReleaseNotes: release.Body,
			Message:      "Update available.",
		}
		for _, asset := range release.Assets {
			lower := strings.ToLower(asset.Name)
			switch {
			case strings.Contains(lower, "setup") || strings.Contains(lower, "installer") || strings.HasSuffix(lower, ".msi"):
				result.InstallerURL = asset.BrowserDownloadURL
			case strings.HasSuffix(lower, ".exe"):
				result.PortableURL = asset.BrowserDownloadURL
			case strings.Contains(lower, "checksum") || strings.HasSuffix(lower, ".sha256") || strings.HasSuffix(lower, "checksums.txt"):
				result.ChecksumURL = asset.BrowserDownloadURL
			}
		}
		return result, nil
	}
	return domain.UpdateResult{Current: domain.AppVersion, Message: "No eligible releases found."}, nil
}

func (s *Service) DownloadAndLaunch(update domain.UpdateResult) (domain.UpdateResult, error) {
	if runtime.GOOS != "windows" {
		return update, fmt.Errorf("installer launch is only enabled on Windows")
	}
	if update.InstallerURL == "" {
		return update, fmt.Errorf("release does not include a Windows installer asset")
	}
	target := filepath.Join(os.TempDir(), downloadName(update.InstallerURL, "StreamPointsOverlay-"+update.Latest+"-windows-amd64-setup.exe"))
	if err := downloadFile(s.client, update.InstallerURL, target); err != nil {
		return update, err
	}
	if update.ChecksumURL != "" {
		checksums := target + ".checksums.txt"
		if err := downloadFile(s.client, update.ChecksumURL, checksums); err != nil {
			return update, err
		}
		if err := verifyChecksum(target, checksums); err != nil {
			return update, err
		}
	}
	if err := exec.Command(target).Start(); err != nil {
		return update, err
	}
	update.DownloadedTo = target
	update.Message = "Installer launched. Close StreamPoints Overlay when the installer asks."
	return update, nil
}

func downloadName(rawURL, fallback string) string {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return fallback
	}
	name := filepath.Base(parsed.Path)
	if name == "." || name == "/" || name == "" {
		return fallback
	}
	return name
}

type githubRelease struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	HTMLURL     string        `json:"html_url"`
	Body        string        `json:"body"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	PublishedAt string        `json:"published_at"`
	Assets      []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

func downloadFile(client *http.Client, url, target string) error {
	resp, err := client.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("download failed: %s", resp.Status)
	}
	out, err := os.Create(target)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, resp.Body)
	return err
}

func verifyChecksum(target, checksumFile string) error {
	file, err := os.Open(target)
	if err != nil {
		return err
	}
	defer file.Close()
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return err
	}
	actual := hex.EncodeToString(sum.Sum(nil))

	checksums, err := os.Open(checksumFile)
	if err != nil {
		return err
	}
	defer checksums.Close()
	name := filepath.Base(target)
	scanner := bufio.NewScanner(checksums)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.Contains(line, name) {
			fields := strings.Fields(line)
			if len(fields) > 0 && strings.EqualFold(fields[0], actual) {
				return nil
			}
			return fmt.Errorf("checksum mismatch for %s", name)
		}
	}
	return fmt.Errorf("checksum for %s not found", name)
}

func isNewerVersion(current, candidate string) bool {
	cur := parseVersion(current)
	next := parseVersion(candidate)
	for i := 0; i < 3; i++ {
		if next[i] > cur[i] {
			return true
		}
		if next[i] < cur[i] {
			return false
		}
	}
	return false
}

func parseVersion(v string) [3]int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	parts := strings.Split(v, ".")
	var out [3]int
	for i := 0; i < len(parts) && i < 3; i++ {
		n, _ := strconv.Atoi(strings.TrimFunc(parts[i], func(r rune) bool {
			return r < '0' || r > '9'
		}))
		out[i] = n
	}
	return out
}
