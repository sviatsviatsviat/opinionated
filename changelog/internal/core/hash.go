package core

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"slices"
	"strings"
)

const hashLength = 5

func entryHash(kind, text string) string {
	// Stored nowhere, so this definition must not change: the first 64 bits of the SHA-256 of the lowercase kind, a line break and the text, as hashLength letters.
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s\n%s", strings.ToLower(kind), collapse(text))))
	var n uint64
	for _, b := range sum[:8] {
		n = n<<8 | uint64(b)
	}
	letters := make([]byte, hashLength)
	for i := range letters {
		letters[i] = 'a' + byte(n%26)
		n /= 26
	}
	return string(letters)
}

func collapse(text string) string {
	return strings.Join(strings.Fields(text), " ")
}

// LegacyReference refuses ref followed by next when they are a kind and a number, how entries were named before hashes, unless an entry of Unreleased has ref as its hash.
func LegacyReference(source []byte, ref, next string) error {
	if _, _, err := canonicalKind(ref); err != nil || next == "" || strings.Trim(next, "0123456789") != "" {
		return nil
	}
	if section, ok := Parse(source).Find("unreleased"); ok && validHash(ref) {
		if _, _, err := section.Entry(ref); !errors.Is(err, errNoEntry) {
			return nil
		}
	}
	return fmt.Errorf("entries are named by the %d-letter hash that show prints before an entry, not by kind and number: run show, then edit <hash> <entry> or remove <hash>", hashLength)
}

func validHash(ref string) bool {
	if len(ref) != hashLength {
		return false
	}
	for _, c := range []byte(ref) {
		if c < 'a' || c > 'z' {
			return false
		}
	}
	return true
}

// LegacyArgs returns the error of LegacyReference for a kind and a number that follow edit or remove in the command line, as v0.2.1 took them.
func LegacyArgs(args []string) error {
	command := slices.IndexFunc(args, func(a string) bool { return a == "edit" || a == "remove" })
	if command < 0 {
		return nil
	}
	for i := command + 1; i+1 < len(args); i++ {
		if err := LegacyReference(nil, args[i], args[i+1]); err != nil {
			return err
		}
	}
	return nil
}
