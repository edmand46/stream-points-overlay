package update

import "testing"

func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		current   string
		candidate string
		want      bool
	}{
		{"0.1.2", "v0.1.3", true},
		{"0.1.2", "v0.2.0", true},
		{"0.1.2", "v1.0.0", true},
		{"0.1.2", "v0.1.2", false},
		{"0.1.2", "v0.1.1", false},
	}

	for _, tt := range tests {
		if got := isNewerVersion(tt.current, tt.candidate); got != tt.want {
			t.Fatalf("isNewerVersion(%q, %q) = %v, want %v", tt.current, tt.candidate, got, tt.want)
		}
	}
}
