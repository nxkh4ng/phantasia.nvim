package renderer

import (
	"fmt"
	"io"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
)

const (
	codeBlockOpen = `<div class="code-block"`
	codeCopy      = `<button type="button" class="code-copy" ` +
		`aria-label="Copy code" title="Copy to clipboard">Copy</button>`
)

func codeBlockFrame(next html.NodeRenderer) html.NodeRenderer {
	return html.NodeRendererFunc(func(
		w io.Writer,
		source []byte,
		n ast.Node,
		entering bool,
		rc renderer.Context,
	) (ast.WalkStatus, error) {
		if !entering {
			status, err := next.Render(w, source, n, entering, rc)
			if err != nil {
				return status, err
			}
			if _, err := io.WriteString(w, "</div>\n"); err != nil {
				return ast.WalkStop, err
			}
			return status, nil
		}

		if _, err := io.WriteString(w, codeBlockOpen); err != nil {
			return ast.WalkStop, err
		}
		if line := lineOf(source, n.Pos()); line > 0 {
			if _, err := fmt.Fprintf(w, ` data-line="%d"`, line); err != nil {
				return ast.WalkStop, err
			}
		}
		if _, err := io.WriteString(w, ">"+codeCopy); err != nil {
			return ast.WalkStop, err
		}
		return next.Render(w, source, n, entering, rc)
	})
}
