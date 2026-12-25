package core

import (
	"bytes"
	"errors"
	"fmt"
	"slices"
	"strings"
)

func newline(source []byte) string {
	if bytes.Contains(source, []byte("\r\n")) {
		return "\r\n"
	}
	return "\n"
}

func splice(source []byte, from, to int, text, nl string, marker byte) []byte {
	// Lines left next to each other could be read as one block, so a blank line goes between them unless the second is an item.
	head, tail := source[:from], source[to:]
	before := text
	if text == "" {
		before = string(head)
	}
	separator := ""
	gap := len(before) - len(strings.TrimRight(before, " \t\r\n"))
	lead := len(tail) - len(bytes.TrimLeft(tail, " \t\r\n"))
	if lead < len(tail) && strings.Count(before[len(before)-gap:], "\n")+bytes.Count(tail[:lead], []byte("\n")) == 1 && !isItem(tail[lead:], marker) {
		separator = nl
	}
	return slices.Concat(head, []byte(text), []byte(separator), tail)
}

func isItem(line []byte, marker byte) bool {
	// An empty item cannot interrupt a paragraph, and "-" alone underlines it as a heading.
	rest := bytes.TrimLeft(line[1:], " \t")
	return marker != 0 && line[0] == marker && len(rest) < len(line)-1 && len(rest) > 0 && rest[0] != '\r' && rest[0] != '\n'
}

func canonicalKind(name string) (string, int, error) {
	if i := slices.IndexFunc(kindNames, func(k string) bool { return strings.EqualFold(k, name) }); i >= 0 {
		return kindNames[i], i, nil
	}
	return "", 0, fmt.Errorf("unknown kind %q, want one of %s", name, strings.Join(kindNames, ", "))
}

func checkEntry(entry string) (string, error) {
	entry = strings.TrimSpace(entry)
	switch {
	case entry == "":
		return "", fmt.Errorf("the entry is empty")
	case strings.ContainsAny(entry, "\r\n"):
		return "", fmt.Errorf("the entry must be one line")
	case entry[0] == '-' || entry[0] == '*' || entry[0] == '+':
		if len(entry) == 1 || entry[1] == ' ' || entry[1] == '\t' {
			return "", fmt.Errorf("the entry must not start with a list marker, it is added for you")
		}
	}
	if strings.Trim(entry, "- \t") == "" || strings.Trim(entry, "* \t") == "" {
		return "", fmt.Errorf("the entry must not be only - or * characters, a list item of them is a thematic break")
	}
	return entry, nil
}

func verified(changed []byte, want []string, kind, entry string) ([]byte, string, error) {
	hash := entryHash(kind, entry)
	var found []Entry
	if section, ok := Parse(changed).Find("unreleased"); ok {
		for _, k := range section.Kinds {
			for _, e := range k.Entries {
				if e.Hash == hash {
					found = append(found, e)
				}
			}
		}
	}
	switch {
	case len(found) == 1 && found[0].Text(changed) == entry && slices.Equal(outline(changed, found[0].Offset), want):
		return changed, hash, nil
	case len(found) > 1:
		return nil, "", fmt.Errorf("the entry %q would have the hash %s, as another entry of Unreleased does, so none of them could be named: it repeats that entry or, rarely, collides with it", entry, hash)
	}
	return nil, "", fmt.Errorf("the entry %q would not be an entry under %s in Unreleased with everything else unchanged, it would be read as part of other content, such as an unclosed code fence or comment", entry, kind)
}

func unreleasedEntry(source []byte, hash string) (Kind, Entry, error) {
	changelog := Parse(source)
	section, ok := changelog.Find("unreleased")
	if !ok {
		return Kind{}, Entry{}, fmt.Errorf("there is no Unreleased section")
	}
	k, e, err := section.Entry(hash)
	if errors.Is(err, errNoEntry) {
		for _, other := range changelog.Sections {
			if _, _, found := other.Entry(hash); !errors.Is(found, errNoEntry) {
				return Kind{}, Entry{}, fmt.Errorf("entry %s is in %s, and only Unreleased can be edited", hash, other.Label)
			}
		}
	}
	return k, e, err
}

func outline(source []byte, skip int) []string {
	var lines []string
	for _, section := range Parse(source).Sections {
		lines = append(lines, fmt.Sprintf("%s|", section.Title))
		for _, k := range section.Kinds {
			for _, e := range k.Entries {
				if e.Offset != skip {
					lines = append(lines, fmt.Sprintf("%s|%s|%s", section.Title, k.Name, e.Text(source)))
				}
			}
		}
	}
	return lines
}
