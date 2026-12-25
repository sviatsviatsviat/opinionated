package core

import "testing"

const (
	v010   = "0.1.0"
	v020   = "0.2.0"
	rc1    = "0.1.0-rc.1"
	alpha  = "0.1.0-alpha"
	beta   = "0.1.0-beta"
	rc2    = "0.1.0-rc.2"
	rc10   = "0.1.0-rc.10"
	leadin = "0.1.0-01"
)

func TestIsOlder(t *testing.T) {
	for _, tt := range []struct {
		version, than string
		want          bool
	}{
		{v010, v020, true},
		{v020, v010, false},
		{v010, v010, false},
		{"0.9.0", "0.10.0", true},
		{"1.0.0", "0.99.99", false},
		{v010, "0.1.1", true},
		{"0.1.10", "0.1.9", false},
		{"0.1.99999999999999999999", "0.1.100000000000000000000", true},
		{rc1, v010, true},
		{v010, rc1, false},
		{rc1, rc2, true},
		{rc2, rc10, true},
		{"0.1.0-rc", rc1, true},
		{"0.1.0-1", alpha, true},
		{alpha, "0.1.0-1", false},
		{alpha, beta, true},
		{beta, alpha, false},
		{rc1, rc1, false},
		{"v0.1.0", v020, true},
		{"0.1", v020, true},
		{v010, "next", true},
		{"0.01.0", v020, true},
		{leadin, v020, true},
		{"0.1.0-", v020, true},
		{"0.1.0-a_b", v020, true},
		{"0.1.0+build", v020, true},
		{"", v020, true},
	} {
		if got := IsOlder(tt.version, tt.than); got != tt.want {
			t.Errorf("IsOlder(%q, %q) = %t, want %t", tt.version, tt.than, got, tt.want)
		}
	}
}
