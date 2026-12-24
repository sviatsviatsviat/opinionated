package core

import (
	"bytes"
	"fmt"
	"slices"
	"unicode"
)

// Yank adds [YANKED] to the heading of the release version, which Find looks up.
func Yank(source []byte, version string) ([]byte, error) {
	section, ok := Parse(source).Find(version)
	if !ok {
		return nil, fmt.Errorf("there is no release %q", version)
	}
	r, ok := parseRelease(section)
	switch {
	case !ok:
		return nil, fmt.Errorf("%q is not a valid release heading", fmt.Sprintf("## %s", section.Title))
	case r.yanked:
		return nil, fmt.Errorf("release %s is already yanked", r.version.Original())
	}
	heading, _, _ := bytes.Cut(source[section.headStart:], []byte("\n"))
	end := section.headStart + len(bytes.TrimRightFunc(heading, unicode.IsSpace))
	return slices.Insert(slices.Clone(source), end, []byte(" [YANKED]")...), nil
}
