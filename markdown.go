package main

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/extension"
	"github.com/yuin/goldmark/v2/parser"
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
