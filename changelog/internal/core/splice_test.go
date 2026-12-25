package core

import (
	"fmt"
	"slices"
	"testing"
)

func TestCommandsKeepTheFileClean(t *testing.T) {
	steps := []struct {
		name string
		run  func([]byte) ([]byte, error)
	}{
		{"add to an existing kind", func(s []byte) ([]byte, error) { got, _, err := Add(s, kindAdded, "x"); return got, err }},
		{"add a new kind", func(s []byte) ([]byte, error) { got, _, err := Add(s, "security", "x"); return got, err }},
		{"add a kind between", func(s []byte) ([]byte, error) { got, _, err := Add(s, "changed", "x"); return got, err }},
		{"edit", func(s []byte) ([]byte, error) {
			got, _, err := Edit(s, entryHash(kindFixed, "f"), "x")
			return got, err
		}},
		{"remove an entry", func(s []byte) ([]byte, error) { return Remove(s, entryHash(kindAdded, "a")) }},
		{"remove a kind", func(s []byte) ([]byte, error) { return Remove(s, entryHash(kindFixed, "f")) }},
		{"release", func(s []byte) ([]byte, error) { return Release(s, vv11, releaseDate) }},
	}
	files := map[string]string{
		"LF":     "# Changelog\n\n## [Unreleased]\n\n### Added\n\n- a\n- b\n\n### Fixed\n\n- f\n\n## [v1.0.0] - 2026-01-02\n\n### Added\n\n- d\n\n[Unreleased]: https://example.com\n",
		crlfName: "# Changelog\r\n\r\n## [Unreleased]\r\n\r\n### Added\r\n\r\n- a\r\n- b\r\n\r\n### Fixed\r\n\r\n- f\r\n\r\n## [v1.0.0] - 2026-01-02\r\n\r\n### Added\r\n\r\n- d\r\n",
	}
	for name, source := range files {
		if findings := Check(Parse([]byte(source))); len(findings) != 0 {
			t.Fatalf("%s: the file is not clean: %v", name, findings)
		}
		for _, step := range steps {
			t.Run(fmt.Sprintf("%s %s", name, step.name), func(t *testing.T) {
				got, err := step.run([]byte(source))
				if err != nil {
					t.Fatal(err)
				}
				if findings := Check(Parse(got)); !slices.Equal(findings, nil) {
					t.Fatalf("findings = %v in %q", findings, got)
				}
			})
		}
	}
}
