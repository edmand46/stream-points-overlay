package auth

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"StreamPointsOverlay/internal/domain"

	"github.com/pkg/browser"
	"github.com/zalando/go-keyring"
)

type Service struct {
	client *http.Client
	status domain.AuthStatus
	token  tokenBundle
}

type tokenBundle struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ExpiresAt    time.Time `json:"expires_at"`
	Scopes       []string  `json:"scopes"`
	TokenType    string    `json:"token_type"`
}

func NewService() *Service {
	service := &Service{client: &http.Client{Timeout: 20 * time.Second}}
	_ = service.loadToken()
	return service
}

func (s *Service) Status(clientID string) domain.AuthStatus {
	status := s.status
	status.NeedsClientID = strings.TrimSpace(clientID) == ""
	status.NeedsDeviceAuth = s.token.AccessToken == ""
	if status.Message == "" {
		if status.NeedsClientID {
			status.Message = "Enter your Twitch Client ID to start."
		} else if status.NeedsDeviceAuth {
			status.Message = "Connect Twitch with the device code flow."
		}
	}
	if !s.token.ExpiresAt.IsZero() {
		status.ExpiresAt = s.token.ExpiresAt.UTC().Format(time.RFC3339)
		status.Scopes = s.token.Scopes
	}
	return status
}

func (s *Service) StartDeviceAuth(clientID string) (domain.DeviceAuthSession, error) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return domain.DeviceAuthSession{}, fmt.Errorf("missing Twitch Client ID")
	}

	values := url.Values{}
	values.Set("client_id", clientID)
	values.Set("scopes", domain.TwitchScope)

	req, err := http.NewRequest(http.MethodPost, "https://id.twitch.tv/oauth2/device", strings.NewReader(values.Encode()))
	if err != nil {
		return domain.DeviceAuthSession{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		return domain.DeviceAuthSession{}, err
	}
	defer resp.Body.Close()

	var body struct {
		DeviceCode      string `json:"device_code"`
		UserCode        string `json:"user_code"`
		VerificationURI string `json:"verification_uri"`
		ExpiresIn       int    `json:"expires_in"`
		Interval        int    `json:"interval"`
		Message         string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return domain.DeviceAuthSession{}, err
	}
	if resp.StatusCode >= 400 {
		return domain.DeviceAuthSession{}, fmt.Errorf("device auth failed: %s", body.Message)
	}
	_ = browser.OpenURL(body.VerificationURI)
	return domain.DeviceAuthSession{
		DeviceCode:      body.DeviceCode,
		UserCode:        body.UserCode,
		VerificationURI: body.VerificationURI,
		ExpiresIn:       body.ExpiresIn,
		Interval:        body.Interval,
		Message:         "Open Twitch, enter the code, then poll for completion.",
	}, nil
}

func (s *Service) PollDeviceAuth(clientID, deviceCode string) (domain.AuthStatus, error) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return domain.AuthStatus{}, fmt.Errorf("missing Twitch Client ID")
	}
	values := url.Values{}
	values.Set("client_id", clientID)
	values.Set("device_code", deviceCode)
	values.Set("grant_type", "urn:ietf:params:oauth:grant-type:device_code")

	req, err := http.NewRequest(http.MethodPost, "https://id.twitch.tv/oauth2/token", strings.NewReader(values.Encode()))
	if err != nil {
		return domain.AuthStatus{}, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.client.Do(req)
	if err != nil {
		return domain.AuthStatus{}, err
	}
	defer resp.Body.Close()

	var body struct {
		AccessToken  string   `json:"access_token"`
		RefreshToken string   `json:"refresh_token"`
		ExpiresIn    int      `json:"expires_in"`
		Scope        []string `json:"scope"`
		TokenType    string   `json:"token_type"`
		Status       int      `json:"status"`
		Message      string   `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return domain.AuthStatus{}, err
	}
	if resp.StatusCode == http.StatusBadRequest && strings.Contains(body.Message, "authorization_pending") {
		s.status.Message = "Waiting for Twitch authorization."
		return s.Status(clientID), nil
	}
	if resp.StatusCode >= 400 {
		return domain.AuthStatus{}, fmt.Errorf("device token failed: %s", body.Message)
	}

	s.token = tokenBundle{
		AccessToken:  body.AccessToken,
		RefreshToken: body.RefreshToken,
		ExpiresAt:    time.Now().Add(time.Duration(body.ExpiresIn) * time.Second),
		Scopes:       body.Scope,
		TokenType:    body.TokenType,
	}
	if err := s.saveToken(); err != nil {
		return domain.AuthStatus{}, err
	}
	if err := s.Validate(clientID); err != nil {
		return domain.AuthStatus{}, err
	}
	return s.Status(clientID), nil
}

func (s *Service) AccessToken(clientID string) (string, error) {
	if s.token.AccessToken == "" {
		return "", fmt.Errorf("Twitch is not connected")
	}
	if time.Until(s.token.ExpiresAt) < 5*time.Minute {
		if err := s.Refresh(clientID); err != nil {
			return "", err
		}
	}
	return s.token.AccessToken, nil
}

func (s *Service) Validate(clientID string) error {
	token, err := s.AccessTokenNoRefresh()
	if err != nil {
		return err
	}
	req, err := http.NewRequest(http.MethodGet, "https://id.twitch.tv/oauth2/validate", nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "OAuth "+token)
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	var body struct {
		ClientID  string   `json:"client_id"`
		Login     string   `json:"login"`
		UserID    string   `json:"user_id"`
		Scopes    []string `json:"scopes"`
		ExpiresIn int      `json:"expires_in"`
		Message   string   `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		s.status = domain.AuthStatus{Message: "Token validation failed: " + body.Message}
		return fmt.Errorf("validate token: %s", body.Message)
	}
	if body.ClientID != "" && clientID != "" && body.ClientID != clientID {
		return fmt.Errorf("stored token belongs to a different Client ID")
	}
	expiresAt := time.Now().Add(time.Duration(body.ExpiresIn) * time.Second)
	s.status = domain.AuthStatus{
		Connected:   true,
		UserID:      body.UserID,
		UserLogin:   body.Login,
		DisplayName: body.Login,
		ExpiresAt:   expiresAt.UTC().Format(time.RFC3339),
		Scopes:      body.Scopes,
		Message:     "Twitch connected.",
	}
	s.token.ExpiresAt = expiresAt
	s.token.Scopes = body.Scopes
	_ = s.saveToken()
	return nil
}

func (s *Service) Refresh(clientID string) error {
	if s.token.RefreshToken == "" {
		return fmt.Errorf("missing refresh token")
	}
	values := url.Values{}
	values.Set("client_id", clientID)
	values.Set("grant_type", "refresh_token")
	values.Set("refresh_token", s.token.RefreshToken)

	req, err := http.NewRequest(http.MethodPost, "https://id.twitch.tv/oauth2/token", strings.NewReader(values.Encode()))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var body struct {
		AccessToken  string   `json:"access_token"`
		RefreshToken string   `json:"refresh_token"`
		ExpiresIn    int      `json:"expires_in"`
		Scope        []string `json:"scope"`
		Message      string   `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return err
	}
	if resp.StatusCode >= 400 {
		return fmt.Errorf("refresh token: %s", body.Message)
	}
	s.token.AccessToken = body.AccessToken
	s.token.RefreshToken = body.RefreshToken
	s.token.ExpiresAt = time.Now().Add(time.Duration(body.ExpiresIn) * time.Second)
	s.token.Scopes = body.Scope
	return s.saveToken()
}

func (s *Service) SetUser(id, login, displayName string) {
	s.status.UserID = id
	s.status.UserLogin = login
	s.status.DisplayName = displayName
}

func (s *Service) AccessTokenNoRefresh() (string, error) {
	if s.token.AccessToken == "" {
		return "", fmt.Errorf("Twitch is not connected")
	}
	return s.token.AccessToken, nil
}

func (s *Service) Disconnect() error {
	s.token = tokenBundle{}
	s.status = domain.AuthStatus{Message: "Twitch disconnected."}
	err := keyring.Delete(domain.KeyringService, domain.KeyringTokenUser)
	if errors.Is(err, keyring.ErrNotFound) {
		return nil
	}
	return err
}

func (s *Service) loadToken() error {
	value, err := keyring.Get(domain.KeyringService, domain.KeyringTokenUser)
	if err != nil {
		return err
	}
	return json.NewDecoder(bytes.NewBufferString(value)).Decode(&s.token)
}

func (s *Service) saveToken() error {
	var buf bytes.Buffer
	if err := json.NewEncoder(&buf).Encode(s.token); err != nil {
		return err
	}
	return keyring.Set(domain.KeyringService, domain.KeyringTokenUser, buf.String())
}
