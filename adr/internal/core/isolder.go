package core

import "strings"

// IsOlder reports whether the version is older than the other by semver.org
// precedence. A version that is not X.Y.Z or X.Y.Z-prerelease counts as older.
func IsOlder(version, than string) bool {
	older, ok := parseVersion(version)
	if !ok {
		return true
	}
	newer, ok := parseVersion(than)
	return !ok || isLess(older, newer)
}

type semver struct {
	numbers [3]string
	pre     []string
}

func parseVersion(text string) (semver, bool) {
	release, pre, hasPre := strings.Cut(text, "-")
	parts := strings.Split(release, ".")
	if len(parts) != 3 {
		return semver{}, false
	}
	var v semver
	for i, part := range parts {
		if !isNumber(part) {
			return semver{}, false
		}
		v.numbers[i] = part
	}
	if hasPre {
		v.pre = strings.Split(pre, ".")
		for _, id := range v.pre {
			if id == "" || strings.Trim(id, identifierChars) != "" || (isDigits(id) && !isNumber(id)) {
				return semver{}, false
			}
		}
	}
	return v, true
}

const identifierChars = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz-"

func isDigits(text string) bool {
	return text != "" && strings.Trim(text, "0123456789") == ""
}

func isNumber(text string) bool {
	// A number without a leading zero compares by length, then as text, so that
	// no integer type limits it.
	return isDigits(text) && (text == "0" || text[0] != '0')
}
