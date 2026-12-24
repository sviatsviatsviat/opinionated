package core

import "testing"

func TestInit(t *testing.T) {
	want := "# Changelog\n\nAll notable changes to this project are documented here.\n\nThe format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow [Semantic Versioning](https://semver.org/).\n\n## [Unreleased]\n"
	if got := Init(); got != want {
		t.Fatalf("Init = %q, want %q", got, want)
	}
	if findings := Check(Parse([]byte(Init()))); len(findings) != 0 {
		t.Fatalf("findings = %v", findings)
	}
}
