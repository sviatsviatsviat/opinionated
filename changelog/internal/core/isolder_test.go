package core

import "testing"

const v040 = "0.4.0"

func TestIsOlder(t *testing.T) {
	for _, tt := range []struct {
		version, than string
		want          bool
	}{
		{"0.3.0", v040, true},
		{v040, v040, false},
		{"0.10.0", "0.9.0", false},
		{"0.4.0-rc.1", v040, true},
		{v040, "0.4.0-rc.1", false},
		{"v0.4.0", v040, true},
		{"", v040, true},
		{v040, "", true},
	} {
		if got := IsOlder(tt.version, tt.than); got != tt.want {
			t.Errorf("IsOlder(%q, %q) = %v, want %v", tt.version, tt.than, got, tt.want)
		}
	}
}
