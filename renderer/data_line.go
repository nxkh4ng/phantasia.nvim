package renderer

import (
	"bytes"
	"fmt"
	"io"
	"strconv"

	"github.com/yuin/goldmark/v2/ast"
	extast "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
)

func stampDataLines(doc ast.Node, src []byte) error {
	return ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch n.Kind() {
		case alertNodeKind,
			ast.KindHeading,
			ast.KindParagraph,
			ast.KindListItem,
			ast.KindThematicBreak,
			extast.KindTableHeader,
			extast.KindTableRow:
		default:
			return ast.WalkContinue, nil
		}

		line := lineOf(src, n.Pos())
		if line == 0 {
			return ast.WalkContinue, nil
		}

		n.SetAttribute(
			"data-line",
			text.NewMultiLineValueFromString(strconv.Itoa(line), text.IdentityDecoder),
		)
		return ast.WalkContinue, nil
	})
}

func lineOf(src []byte, pos int) int {
	if pos < 0 {
		return 0
	}
	pos = min(pos, len(src))
	return 1 + bytes.Count(src[:pos], []byte{'\n'})
}

func codeBlockAnchor(next html.NodeRenderer) html.NodeRenderer {
	return html.NodeRendererFunc(func(
		w io.Writer,
		source []byte,
		n ast.Node,
		entering bool,
		rc renderer.Context,
	) (ast.WalkStatus, error) {
		if entering {
			if line := lineOf(source, n.Pos()); line > 0 {
				if _, err := fmt.Fprintf(w, `<div data-line="%d"></div>`, line); err != nil {
					return ast.WalkStop, err
				}
			}
		}
		return next.Render(w, source, n, entering, rc)
	})
}
