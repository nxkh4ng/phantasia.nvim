package main

import (
	"bytes"
	"fmt"
	"io"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	extast "github.com/yuin/goldmark/v2/extension/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
)

type markdown struct {
	parser   parser.Parser
	renderer html.Renderer
}

func newMarkdown() *markdown {
	return &markdown{
		parser: parser.New(
			parser.WithExtensions(extension.NewGFMParser()),
		),
		renderer: html.New(
			html.WithExtensions(extension.NewGFMHTMLRenderer()),
			html.WithNodeRendererDecorator(ast.KindCodeBlock, codeBlockAnchor),
		),
	}
}

func (md *markdown) render(source string, buf int) (string, error) {
	src := []byte(source)
	doc := md.parser.Parse(src)

	err := ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		img, ok := n.(*ast.Image)
		if !ok {
			return ast.WalkContinue, nil
		}

		dest := img.Destination.Value(src)
		rewritten, ok := rewriteAssetURL(dest, buf)
		if !ok {
			return ast.WalkContinue, nil
		}

		img.Destination = text.NewSingleLineValueFromString(rewritten, nil)
		return ast.WalkContinue, nil
	})
	if err != nil {
		return "", fmt.Errorf("rewriting image URLs: %w", err)
	}

	if err := stampDataLines(doc, src); err != nil {
		return "", fmt.Errorf("stamping source lines: %w", err)
	}

	var out bytes.Buffer
	if err := md.renderer.Render(&out, src, doc); err != nil {
		return "", fmt.Errorf("rendering markdown: %w", err)
	}

	return out.String(), nil
}

func rewriteAssetURL(dest string, buf int) (string, bool) {
	if dest == "" || strings.HasPrefix(dest, "#") {
		return "", false
	}

	u, err := url.Parse(dest)
	if err != nil || u.Scheme != "" || u.Host != "" {
		return "", false
	}
	if u.Path == "" || strings.HasPrefix(u.Path, "/") || strings.Contains(u.Path, `\`) {
		return "", false
	}

	cleaned := path.Clean(u.Path)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false
	}

	segments := strings.Split(cleaned, "/")
	for i, seg := range segments {
		segments[i] = url.PathEscape(seg)
	}
	finalPath := strings.Join(segments, "/")

	out := fmt.Sprintf("/nvimbuf-%d/%s", buf, finalPath)
	if u.RawQuery != "" {
		out += "?" + u.RawQuery
	}
	if u.Fragment != "" {
		out += "#" + u.EscapedFragment()
	}

	return out, true
}

func stampDataLines(doc ast.Node, src []byte) error {
	return ast.Walk(doc, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if !entering {
			return ast.WalkContinue, nil
		}

		switch n.Kind() {
		case ast.KindHeading,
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
