package main

import (
	"bytes"
	"fmt"

	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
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
		),
	}
}

func (md *markdown) render(source string) (string, error) {
	src := []byte(source)
	doc := md.parser.Parse(src)

	var buf bytes.Buffer
	if err := md.renderer.Render(&buf, src, doc); err != nil {
		return "", fmt.Errorf("rendering markdown: %w", err)
	}

	return buf.String(), nil
}
