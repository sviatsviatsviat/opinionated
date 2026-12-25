package core

import "testing"

const (
	first        = "First"
	expectSource = "## [Unreleased]\n\n### Fixed\n\n- First.\n- Second `x`.\n  more\n"
)

func TestGuarded(t *testing.T) {
	changed := false
	change := func(source []byte) ([]byte, error) {
		changed = true
		return source, nil
	}
	text := "`x`"
	if _, err := Guarded(kindFixed, 2, &text, change)([]byte(expectSource)); err != nil || !changed {
		t.Fatalf("Guarded = %v, changed = %v, want nil and true", err, changed)
	}
}

func TestGuarded_errors(t *testing.T) {
	var (
		none, empty, stdin, wrong, ok = (*string)(nil), "", "-", "Second", first
	)
	tests := []struct {
		name, kind, want string
		expect           *string
		n                int
	}{
		{name: "no text shows the entry", kind: kindFixed, n: 1, expect: none, want: "give --expect with text the entry contains, as a number that shifted after a removal names another entry; entry 1 under Fixed is: First."},
		{name: "no text shows continuation lines", kind: kindFixed, n: 2, expect: none, want: "give --expect with text the entry contains, as a number that shifted after a removal names another entry; entry 2 under Fixed is: Second `x`.\n  more"},
		{name: "another entry", kind: kindFixed, n: 1, expect: &wrong, want: `entry 1 under Fixed does not contain "Second", it is: First.`},
		{name: "stdin is not read", kind: kindFixed, n: 1, expect: &stdin, want: "--expect does not read stdin; give the text as the argument"},
		{name: "an empty text", kind: kindFixed, n: 1, expect: &empty, want: "the text to expect is empty"},
		{name: "a missing entry", kind: kindFixed, n: 3, expect: &ok, want: "no entry 3 under Fixed in Unreleased, it has 2"},
		{name: "a missing entry without text", kind: kindFixed, n: 3, expect: none, want: "no entry 3 under Fixed in Unreleased, it has 2"},
		{name: "a missing kind", kind: kindAdded, n: 1, expect: &ok, want: "no Added in Unreleased"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			change := func([]byte) ([]byte, error) {
				t.Fatal("change ran")
				return nil, nil
			}
			if _, err := Guarded(tt.kind, tt.n, tt.expect, change)([]byte(expectSource)); err == nil || err.Error() != tt.want {
				t.Fatalf("Guarded = %v, want error %q", err, tt.want)
			}
		})
	}
}
