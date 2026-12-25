package core

import (
	"bytes"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/text"
)

func hidden(source []byte, doc ast.Node, withCode bool) []byte {
	// HTML, and code when withCode, become spaces, so that offsets and lines stay.
	view := bytes.Clone(source)
	_ = ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}
		for _, span := range hiddenSpans(n, withCode) {
			for i := span.Start; i < span.Stop && i < len(view); i++ {
				if view[i] != '\n' {
					view[i] = ' '
				}
			}
		}
		return ast.WalkContinue, nil
	})
	return view
}

func hiddenSpans(n ast.Node, withCode bool) []text.Index {
	switch v := n.(type) {
	case *ast.HTMLBlock:
		return segmentSpans(v.Value.Segments())
	case *ast.RawHTML:
		return v.Value.Indices()
	case *ast.CodeBlock:
		if withCode {
			return segmentSpans(v.Value.Segments())
		}
	case *ast.CodeSpan:
		if withCode {
			return v.Value.Indices()
		}
	}
	return nil
}

func segmentSpans(segments []text.Segment) []text.Index {
	spans := make([]text.Index, len(segments))
	for i, s := range segments {
		spans[i] = text.NewIndex(s.Start, s.Stop)
	}
	return spans
}
