package twitch

import (
	"testing"

	"StreamPointsOverlay/internal/domain"
)

type fakeAuth struct{}

func (fakeAuth) AccessToken(string) (string, error)    { return "token", nil }
func (fakeAuth) SetUser(id, login, displayName string) {}

type fakeStyles struct{}

func (fakeStyles) Config() domain.AppConfig { return domain.DefaultConfig() }
func (fakeStyles) ResolveStyle(rewardID string) domain.AlertStyle {
	return domain.AlertStyle{TitleTemplate: rewardID}
}

type fakeBroadcaster struct {
	event domain.AlertEvent
}

func (f *fakeBroadcaster) Broadcast(event domain.AlertEvent) { f.event = event }

func TestSendTestAlertBroadcastsAndNotifiesCallback(t *testing.T) {
	broadcaster := &fakeBroadcaster{}
	service := NewService(fakeAuth{}, fakeStyles{}, broadcaster)

	var callbackEvent domain.AlertEvent
	service.OnTestAlert(func(event domain.AlertEvent) {
		callbackEvent = event
	})

	event := service.SendTestAlert("reward-1")

	if event.RewardID != "reward-1" {
		t.Fatalf("RewardID = %q, want %q", event.RewardID, "reward-1")
	}
	if broadcaster.event.ID == "" {
		t.Fatal("broadcaster event ID is empty")
	}
	if broadcaster.event.ID != event.ID {
		t.Fatalf("broadcaster event ID = %q, want %q", broadcaster.event.ID, event.ID)
	}
	if callbackEvent.ID != event.ID {
		t.Fatalf("callback event ID = %q, want %q", callbackEvent.ID, event.ID)
	}
}
