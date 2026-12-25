package core

import (
	"fmt"
	"strings"
)

// Guarded returns change, run only if entry n of kind under Unreleased contains *expect, so that a stale number changes nothing. A nil expect is an error.
func Guarded(kind string, n int, expect *string, change func(source []byte) ([]byte, error)) func(source []byte) ([]byte, error) {
	return func(source []byte) ([]byte, error) {
		k, e, err := unreleasedEntry(source, kind, n)
		if err != nil {
			return nil, err
		}
		entry := e.Text(source)
		switch {
		case expect == nil:
			return nil, fmt.Errorf("give --expect with text the entry contains, as a number that shifted after a removal names another entry; entry %d under %s is: %s", n, k.Name, entry)
		case *expect == "":
			return nil, fmt.Errorf("the text to expect is empty")
		case *expect == "-":
			return nil, fmt.Errorf("--expect does not read stdin; give the text as the argument")
		case !strings.Contains(entry, *expect):
			return nil, fmt.Errorf("entry %d under %s does not contain %q, it is: %s", n, k.Name, *expect, entry)
		}
		return change(source)
	}
}
