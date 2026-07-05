package twitch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"StreamPointsOverlay/internal/domain"

	"github.com/gorilla/websocket"
)

type Auth interface {
	AccessToken(clientID string) (string, error)
	SetUser(id, login, displayName string)
}

type Config interface {
	Config() domain.AppConfig
	ResolveStyle(rewardID string) domain.AlertStyle
}

type Broadcaster interface {
	Broadcast(domain.AlertEvent)
}

type Service struct {
	auth            Auth
	config          Config
	overlay         Broadcaster
	client          *http.Client
	mu              sync.Mutex
	status          domain.TwitchStatus
	cancel          context.CancelFunc
	onReceivedAlert func(domain.AlertEvent)
	onTestAlert     func(domain.AlertEvent)
}

func NewService(auth Auth, config Config, overlay Broadcaster) *Service {
	return &Service{
		auth:    auth,
		config:  config,
		overlay: overlay,
		client:  &http.Client{Timeout: 20 * time.Second},
		status:  domain.TwitchStatus{LastMessage: "Twitch listener is idle."},
	}
}

func (s *Service) OnReceivedAlert(fn func(domain.AlertEvent)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onReceivedAlert = fn
}

func (s *Service) OnTestAlert(fn func(domain.AlertEvent)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onTestAlert = fn
}

func (s *Service) Status() domain.TwitchStatus {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

func (s *Service) Start(ctx context.Context) error {
	cfg := s.config.Config()
	if cfg.TwitchClientID == "" {
		s.setStatus(false, "", "Add a Twitch Client ID before starting EventSub.")
		return nil
	}
	if _, err := s.auth.AccessToken(cfg.TwitchClientID); err != nil {
		s.setStatus(false, "", err.Error())
		return err
	}
	if s.cancel != nil {
		s.cancel()
	}
	runCtx, cancel := context.WithCancel(ctx)
	s.cancel = cancel
	go s.listenLoop(runCtx)
	return nil
}

func (s *Service) Stop() {
	if s.cancel != nil {
		s.cancel()
		s.cancel = nil
	}
	s.setStatus(false, "", "Twitch listener stopped.")
}

func (s *Service) RefreshRewards(ctx context.Context) ([]domain.TwitchReward, error) {
	user, err := s.currentUser(ctx)
	if err != nil {
		return nil, err
	}
	rewards, err := s.fetchRewards(ctx, user.ID)
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.status.Rewards = rewards
	s.mu.Unlock()
	return rewards, nil
}

func (s *Service) SendTestAlert(rewardID string) domain.AlertEvent {
	reward := s.findReward(rewardID)
	title, cost, image := reward.Title, reward.Cost, reward.ImageURL
	if title == "" {
		title = "Hydrate"
	}
	if cost == 0 {
		cost = 420
	}
	if image == "" {
		image = "https://static-cdn.jtvnw.net/community-goal-images/default-2.png"
	}
	event := domain.AlertEvent{
		ID:          fmt.Sprintf("test-%d", time.Now().UnixNano()),
		UserLogin:   "demo_viewer",
		UserID:      "demo",
		UserColor:   "#22c55e",
		RewardID:    rewardID,
		RewardTitle: title,
		RewardCost:  cost,
		RewardImage: image,
		Style:       s.config.ResolveStyle(rewardID),
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	s.overlay.Broadcast(event)

	s.mu.Lock()
	onTestAlert := s.onTestAlert
	s.mu.Unlock()
	if onTestAlert != nil {
		onTestAlert(event)
	}
	return event
}

func (s *Service) listenLoop(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if err := s.connectOnce(ctx, "wss://eventsub.wss.twitch.tv/ws"); err != nil {
			s.setStatus(false, "", "EventSub reconnecting: "+err.Error())
			time.Sleep(5 * time.Second)
		}
	}
}

func (s *Service) connectOnce(ctx context.Context, wsURL string) error {
	conn, _, err := websocket.DefaultDialer.DialContext(ctx, wsURL, nil)
	if err != nil {
		return err
	}
	defer conn.Close()

	for {
		_, data, err := conn.ReadMessage()
		if err != nil {
			return err
		}
		var msg eventSubMessage
		if err := json.Unmarshal(data, &msg); err != nil {
			return err
		}
		switch msg.Metadata.MessageType {
		case "session_welcome":
			var payload struct {
				Session struct {
					ID string `json:"id"`
				} `json:"session"`
			}
			_ = json.Unmarshal(msg.Payload, &payload)
			s.setStatus(true, payload.Session.ID, "EventSub connected.")
			if err := s.createSubscription(ctx, payload.Session.ID); err != nil {
				return err
			}
		case "session_keepalive":
			s.setLastMessage("EventSub keepalive " + time.Now().Format("15:04:05"))
		case "session_reconnect":
			var payload struct {
				Session struct {
					ReconnectURL string `json:"reconnect_url"`
				} `json:"session"`
			}
			_ = json.Unmarshal(msg.Payload, &payload)
			if payload.Session.ReconnectURL != "" {
				newConn, _, err := websocket.DefaultDialer.DialContext(ctx, payload.Session.ReconnectURL, nil)
				if err != nil {
					return err
				}
				_ = conn.Close()
				conn = newConn
			}
		case "notification":
			if err := s.handleNotification(ctx, msg.Payload); err != nil {
				s.setLastMessage("Notification error: " + err.Error())
			}
		case "revocation":
			s.setStatus(false, "", "EventSub subscription revoked.")
		}
	}
}

type eventSubMessage struct {
	Metadata struct {
		MessageType string `json:"message_type"`
	} `json:"metadata"`
	Payload json.RawMessage `json:"payload"`
}

func (s *Service) createSubscription(ctx context.Context, sessionID string) error {
	user, err := s.currentUser(ctx)
	if err != nil {
		return err
	}
	body := map[string]any{
		"type":    "channel.channel_points_custom_reward_redemption.add",
		"version": "1",
		"condition": map[string]string{
			"broadcaster_user_id": user.ID,
		},
		"transport": map[string]string{
			"method":     "websocket",
			"session_id": sessionID,
		},
	}
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(body)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "https://api.twitch.tv/helix/eventsub/subscriptions", &buf)
	if err != nil {
		return err
	}
	if err := s.addHeaders(req); err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		var problem struct {
			Message string `json:"message"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&problem)
		return fmt.Errorf("create EventSub subscription: %s", problem.Message)
	}
	rewards, _ := s.fetchRewards(ctx, user.ID)
	s.mu.Lock()
	s.status.Rewards = rewards
	s.mu.Unlock()
	return nil
}

func (s *Service) handleNotification(ctx context.Context, raw json.RawMessage) error {
	var payload struct {
		Subscription struct {
			Type string `json:"type"`
		} `json:"subscription"`
		Event struct {
			ID        string `json:"id"`
			UserID    string `json:"user_id"`
			UserLogin string `json:"user_login"`
			Reward    struct {
				ID     string `json:"id"`
				Title  string `json:"title"`
				Cost   int    `json:"cost"`
				Prompt string `json:"prompt"`
			} `json:"reward"`
		} `json:"event"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		return err
	}
	if payload.Subscription.Type != "channel.channel_points_custom_reward_redemption.add" {
		return nil
	}
	reward := s.findReward(payload.Event.Reward.ID)
	userColor := s.fetchUserColor(ctx, payload.Event.UserID)
	event := domain.AlertEvent{
		ID:          payload.Event.ID,
		UserLogin:   payload.Event.UserLogin,
		UserID:      payload.Event.UserID,
		UserColor:   userColor,
		RewardID:    payload.Event.Reward.ID,
		RewardTitle: payload.Event.Reward.Title,
		RewardCost:  payload.Event.Reward.Cost,
		RewardImage: reward.ImageURL,
		Style:       s.config.ResolveStyle(payload.Event.Reward.ID),
		CreatedAt:   time.Now().UTC().Format(time.RFC3339),
	}
	s.overlay.Broadcast(event)

	s.mu.Lock()
	onReceivedAlert := s.onReceivedAlert
	s.mu.Unlock()
	if onReceivedAlert != nil {
		onReceivedAlert(event)
	}
	return nil
}

type twitchUser struct {
	ID          string
	Login       string
	DisplayName string
}

func (s *Service) currentUser(ctx context.Context) (twitchUser, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.twitch.tv/helix/users", nil)
	if err != nil {
		return twitchUser{}, err
	}
	if err := s.addHeaders(req); err != nil {
		return twitchUser{}, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return twitchUser{}, err
	}
	defer resp.Body.Close()
	var body struct {
		Data []struct {
			ID          string `json:"id"`
			Login       string `json:"login"`
			DisplayName string `json:"display_name"`
		} `json:"data"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return twitchUser{}, err
	}
	if resp.StatusCode >= 400 || len(body.Data) == 0 {
		return twitchUser{}, fmt.Errorf("get Twitch user: %s", body.Message)
	}
	user := twitchUser{ID: body.Data[0].ID, Login: body.Data[0].Login, DisplayName: body.Data[0].DisplayName}
	s.auth.SetUser(user.ID, user.Login, user.DisplayName)
	return user, nil
}

func (s *Service) fetchRewards(ctx context.Context, broadcasterID string) ([]domain.TwitchReward, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.twitch.tv/helix/channel_points/custom_rewards?broadcaster_id="+broadcasterID, nil)
	if err != nil {
		return nil, err
	}
	if err := s.addHeaders(req); err != nil {
		return nil, err
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var body struct {
		Data []struct {
			ID              string `json:"id"`
			Title           string `json:"title"`
			Cost            int    `json:"cost"`
			Prompt          string `json:"prompt"`
			BackgroundColor string `json:"background_color"`
			Image           *struct {
				URL4X string `json:"url_4x"`
			} `json:"image"`
			DefaultImage *struct {
				URL4X string `json:"url_4x"`
			} `json:"default_image"`
		} `json:"data"`
		Message string `json:"message"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("fetch rewards: %s", body.Message)
	}
	rewards := make([]domain.TwitchReward, 0, len(body.Data))
	for _, item := range body.Data {
		image := ""
		if item.Image != nil {
			image = item.Image.URL4X
		} else if item.DefaultImage != nil {
			image = item.DefaultImage.URL4X
		}
		rewards = append(rewards, domain.TwitchReward{
			ID:              item.ID,
			Title:           item.Title,
			Cost:            item.Cost,
			Prompt:          item.Prompt,
			BackgroundColor: item.BackgroundColor,
			ImageURL:        image,
		})
	}
	return rewards, nil
}

func (s *Service) fetchUserColor(ctx context.Context, userID string) string {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.twitch.tv/helix/chat/color?user_id="+userID, nil)
	if err != nil {
		return ""
	}
	if err := s.addHeaders(req); err != nil {
		return ""
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	var body struct {
		Data []struct {
			Color string `json:"color"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil || len(body.Data) == 0 {
		return ""
	}
	return body.Data[0].Color
}

func (s *Service) addHeaders(req *http.Request) error {
	cfg := s.config.Config()
	token, err := s.auth.AccessToken(cfg.TwitchClientID)
	if err != nil {
		return err
	}
	req.Header.Set("Client-ID", cfg.TwitchClientID)
	req.Header.Set("Authorization", "Bearer "+token)
	return nil
}

func (s *Service) findReward(id string) domain.TwitchReward {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, reward := range s.status.Rewards {
		if reward.ID == id {
			return reward
		}
	}
	return domain.TwitchReward{ID: id}
}

func (s *Service) setStatus(connected bool, sessionID, message string) {
	s.mu.Lock()
	s.status.Connected = connected
	s.status.SessionID = sessionID
	s.status.LastMessage = message
	s.mu.Unlock()
}

func (s *Service) setLastMessage(message string) {
	s.mu.Lock()
	s.status.LastMessage = message
	s.mu.Unlock()
}
