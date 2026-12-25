package core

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
		blocks = append(blocks, block{node: n, end: trimmedEnd(source, next)})
	}
	c := &Changelog{source: source}
	var section *Section
	var kind *Kind
	for _, b := range blocks {
		heading, isHeading := b.node.(*ast.Heading)
		isDefinition := b.node.Kind() == ast.KindLinkReferenceDefinition
		switch {
		case isDefinition:
		case isHeading && heading.Level <= 2:
			section, kind = nil, nil
			if heading.Level == 2 {
				title := headingText(source, b.node)
				c.Sections = append(c.Sections, Section{Title: title, Label: label(title), Line: line(source, b.node.Pos()), headStart: lineStart(source, b.node.Pos()), start: b.end, end: b.end})
				section = &c.Sections[len(c.Sections)-1]
			}
		case section == nil:
		default:
			if isHeading && heading.Level == 3 {
				section.Kinds = append(section.Kinds, Kind{Name: headingText(source, b.node), Line: line(source, b.node.Pos()), start: lineStart(source, b.node.Pos()), headEnd: b.end, end: b.end})
				kind = &section.Kinds[len(section.Kinds)-1]
			} else if list, ok := b.node.(*ast.List); ok && !list.IsOrdered() {
				addEntries(source, section, kind, list, b.end)
			}
			if kind != nil {
				kind.end = b.end
			}
			section.end = b.end
		}
		if !isDefinition {
			c.end = b.end
		}
	}
	return c
}

func addEntries(source []byte, section *Section, kind *Kind, list *ast.List, end int) {
	for item := list.FirstChild(); item != nil; item = item.NextSibling() {
		section.hasEntries = section.hasEntries || item.HasChildren()
		if kind == nil {
			continue
		}
		itemEnd := end
		if next := item.NextSibling(); next != nil {
			itemEnd = trimmedEnd(source, next.Pos())
		}
		e := Entry{Line: line(source, item.Pos()), Offset: item.Pos(), End: itemEnd}
		e.Hash = entryHash(kind.Name, e.Text(source))
		kind.Entries = append(kind.Entries, e)
	}
}

func trimmedEnd(source []byte, next int) int {
	return len(bytes.TrimRight(source[:next], " \t\r\n"))
}

func lineStart(source []byte, offset int) int {
	return bytes.LastIndexByte(source[:offset], '\n') + 1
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
