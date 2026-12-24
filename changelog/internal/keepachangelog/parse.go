package keepachangelog

import (
	"bytes"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
)

type block struct {
	node ast.Node
	end  int
}

// Parse reads source without touching it; every offset in the result points into source.
func Parse(source []byte) *Changelog {
	var blocks []block
	for n := parser.New().Parse(source).FirstChild(); n != nil; n = n.NextSibling() {
		next := len(source)
		if following := n.NextSibling(); following != nil {
			next = following.Pos()
		}
		blocks = append(blocks, block{node: n, end: len(bytes.TrimRight(source[:next], " \t\r\n"))})
	}
	c := &Changelog{}
	var section *Section
	var kind *Kind
	for _, b := range blocks {
		heading, isHeading := b.node.(*ast.Heading)
		switch {
		case b.node.Kind() == ast.KindLinkReferenceDefinition:
		case isHeading && heading.Level <= 2:
			section, kind = nil, nil
			if heading.Level == 2 {
				title := headingText(source, b.node)
				c.Sections = append(c.Sections, Section{Title: title, Label: label(title), Line: line(source, b.node.Pos()), start: b.end, end: b.end})
				section = &c.Sections[len(c.Sections)-1]
			}
		case section == nil:
		case isHeading && heading.Level == 3:
			section.end = b.end
			section.Kinds = append(section.Kinds, Kind{Name: headingText(source, b.node), Line: line(source, b.node.Pos())})
			kind = &section.Kinds[len(section.Kinds)-1]
		default:
			section.end = b.end
			if list, ok := b.node.(*ast.List); ok && !list.IsOrdered() {
				for item := list.FirstChild(); item != nil; item = item.NextSibling() {
					section.hasEntries = section.hasEntries || item.HasChildren()
					if kind != nil {
						kind.Entries = append(kind.Entries, Entry{Number: len(kind.Entries) + 1, Offset: item.Pos()})
					}
				}
			}
		}
	}
	return c
}

func headingText(source []byte, node ast.Node) string {
	text, _, _ := bytes.Cut(source[node.Pos():], []byte("\n"))
	return strings.TrimSpace(strings.TrimLeft(string(text), "#"))
}

func line(source []byte, offset int) int {
	return bytes.Count(source[:offset], []byte("\n")) + 1
}

func label(title string) string {
	if rest, ok := strings.CutPrefix(title, "["); ok {
		inside, _, _ := strings.Cut(rest, "]")
		return inside
	}
	first, _, _ := strings.Cut(title, " ")
	return first
}
