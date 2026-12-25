package core

import (
	"bytes"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
)

type block struct {
	node       ast.Node
	start, end int
}

type heading struct {
	level      int
	text       string
	raw        string
	line       int
	start, end int
}

var titleLine = regexp.MustCompile(`^\s*# \S`)

var supersedesLine = regexp.MustCompile(`^Supersedes ADR-(\d{4})$`)

func parseRecord(name string, number int, source []byte) *Record {
	doc := parser.New().Parse(source)
	r := &Record{
		Name:   name,
		Number: number,
		source: source,
		noHTML: hidden(source, doc, false),
		noCode: hidden(source, doc, true),
	}
	blocks := blocksOf(source, doc)
	var headings []heading
	for _, b := range blocks {
		if h, ok := b.node.(*ast.Heading); ok {
			headings = append(headings, heading{level: h.Level, raw: rawLine(source, b.start), text: collapsed(headingText(source, b.start)), line: lineOf(r, b.start), start: b.start, end: b.end})
		}
		if list, ok := b.node.(*ast.List); ok && !list.IsOrdered() {
			addItems(r, list, b)
		}
	}
	readSupersedes(r, blocks, readTitle(r, blocks))
	readSections(r, headings)
	readArguments(r, headings)
	return r
}

func blocksOf(source []byte, doc ast.Node) []block {
	var blocks []block
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		next := len(source)
		if following := n.NextSibling(); following != nil {
			next = lineStart(source, following.Pos())
		}
		blocks = append(blocks, block{node: n, start: lineStart(source, n.Pos()), end: trimmedEnd(source, next)})
	}
	return blocks
}

func readTitle(r *Record, blocks []block) int {
	// The title is the first block that is no comment, and it is a heading of level 1.
	for i, b := range blocks {
		if b.node.Kind() == ast.KindHTMLBlock {
			continue
		}
		if h, ok := b.node.(*ast.Heading); ok && h.Level == 1 && titleLine.MatchString(rawLine(r.source, b.start)) {
			r.Title = collapsed(headingText(r.source, b.start))
			return i
		}
		return -1
	}
	return -1
}

func readSupersedes(r *Record, blocks []block, title int) {
	// Only a line of its own in a paragraph between the title and the next heading says it.
	if title < 0 || r.Title == "" {
		return
	}
	for _, b := range blocks[title+1:] {
		if _, ok := b.node.(*ast.Heading); ok {
			return
		}
		if b.node.Kind() != ast.KindParagraph {
			continue
		}
		offset := b.start
		for line := range strings.SplitSeq(string(r.noCode[b.start:b.end]), "\n") {
			if m := supersedesLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
				r.Supersedes = append(r.Supersedes, Mention{Number: numberOf(m[1]), Line: lineOf(r, offset)})
			}
			offset += len(line) + 1
		}
	}
}

func rawLine(source []byte, start int) string {
	line, _, _ := bytes.Cut(source[start:], []byte("\n"))
	return strings.TrimRightFunc(string(line), unicode.IsSpace)
}

func headingText(source []byte, start int) string {
	line, _, _ := bytes.Cut(source[start:], []byte("\n"))
	return strings.TrimSpace(strings.TrimLeft(strings.TrimSpace(string(line)), "#"))
}

func lineStart(source []byte, offset int) int {
	return bytes.LastIndexByte(source[:offset], '\n') + 1
}

func trimmedEnd(source []byte, next int) int {
	return len(bytes.TrimRight(source[:next], " \t\r\n"))
}

func numberOf(digits string) int {
	n := 0
	for _, d := range digits {
		n = n*10 + int(d-'0')
	}
	return n
}

func readSections(r *Record, headings []heading) {
	// Of a name that repeats, the first heading counts.
	for _, def := range requiredSections {
		if i := slices.IndexFunc(headings, func(h heading) bool { return h.raw == "## "+def.heading }); i >= 0 {
			r.Sections = append(r.Sections, sectionAt(r, def, headings, i))
		}
	}
	slices.SortFunc(r.Sections, func(a, b Section) int { return a.Start - b.Start })
}

func sectionAt(r *Record, def sectionDef, headings []heading, i int) Section {
	h := headings[i]
	end := len(r.source)
	for _, next := range headings[i+1:] {
		if next.level <= def.level {
			end = next.start
			break
		}
	}
	return Section{Name: def.name, Line: h.line, Start: h.start, End: trimmedEnd(r.source, end)}
}

func readArguments(r *Record, headings []heading) {
	s, ok := sectionNamed(r, argumentsName)
	if !ok {
		return
	}
	// A part whose title repeats keeps the items of its last occurrence.
	var parts []heading
	for _, h := range headings {
		if h.level == 3 && h.start > s.Start && h.start < s.End {
			parts = append(parts, h)
		}
	}
	for i, h := range parts {
		end := s.End
		if i+1 < len(parts) {
			end = parts[i+1].start
		}
		items := itemsIn(r, Section{Start: h.end, End: end})
		if j := slices.IndexFunc(r.arguments, func(a argument) bool { return a.title == h.text }); j >= 0 {
			r.arguments[j].items = items
			continue
		}
		r.arguments = append(r.arguments, argument{title: h.text, line: h.line, items: items})
	}
}

func addItems(r *Record, list *ast.List, b block) {
	for it := list.FirstChild(); it != nil; it = it.NextSibling() {
		end := b.end
		if next := it.NextSibling(); next != nil {
			end = trimmedEnd(r.source, next.Pos())
		}
		start := it.Pos()
		r.items = append(r.items, item{text: collapsed(string(r.noHTML[start+1 : end])), line: lineOf(r, start), offset: start})
	}
}
