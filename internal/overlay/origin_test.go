package overlay

import (
	"net/http"
	"testing"
)

func TestSameLocalWebSocketOriginAllowsMatchingLocalOrigin(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:38427/overlay/events", nil)
	req.Host = "127.0.0.1:38427"
	req.Header.Set("Origin", "http://127.0.0.1:38427")

	if !sameLocalWebSocketOrigin(req) {
		t.Fatal("sameLocalWebSocketOrigin() = false, want true")
	}
}

func TestSameLocalWebSocketOriginRejectsMismatchedOrigin(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "http://127.0.0.1:38427/overlay/events", nil)
	req.Host = "127.0.0.1:38427"
	req.Header.Set("Origin", "http://localhost:38427")

	if sameLocalWebSocketOrigin(req) {
		t.Fatal("sameLocalWebSocketOrigin() = true, want false")
	}
}

func TestSameLocalWebSocketOriginRejectsRemoteHost(t *testing.T) {
	req, _ := http.NewRequest(http.MethodGet, "http://example.com/overlay/events", nil)
	req.Host = "example.com"

	if sameLocalWebSocketOrigin(req) {
		t.Fatal("sameLocalWebSocketOrigin() = true, want false")
	}
}
