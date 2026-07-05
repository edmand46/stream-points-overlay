package auth

import (
	"testing"

	"StreamPointsOverlay/internal/domain"
)

func TestStatusReportsMissingClientIDAndDeviceAuth(t *testing.T) {
	service := &Service{}

	status := service.Status("")

	if !status.NeedsClientID {
		t.Fatal("NeedsClientID = false, want true")
	}
	if !status.NeedsDeviceAuth {
		t.Fatal("NeedsDeviceAuth = false, want true")
	}
	if status.Message != "Enter your Twitch Client ID to start." {
		t.Fatalf("Message = %q", status.Message)
	}
}

func TestStatusUsesTwitchScopeConstant(t *testing.T) {
	if domain.TwitchScope != "channel:read:redemptions" {
		t.Fatalf("TwitchScope = %q", domain.TwitchScope)
	}
}
