package renderer

import (
	"bytes"
	"fmt"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
)

type Markdown struct {
	parser   parser.Parser
	renderer html.Renderer
}

func NewMarkdown() *Markdown {
	return &Markdown{
		parser: parser.New(
			parser.WithExtensions(
				extension.NewGFMParser(),
				newAlertParserExtension(),
			),
		),
		renderer: html.New(
			html.WithExtensions(
				extension.NewGFMHTMLRenderer(),
				newAlertHTMLRendererExtension(),
			),
			html.WithNodeRendererDecorator(ast.KindCodeBlock, codeBlockAnchor),
		),
	}
}

func (md *Markdown) Render(source string, buf int) (string, error) {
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
		return "", fmt.Errorf("stamping data source lines: %w", err)
	}

	var out bytes.Buffer
	if err := md.renderer.Render(&out, src, doc); err != nil {
		return "", fmt.Errorf("rendering markdown: %w", err)
	}

	return out.String(), nil
}
