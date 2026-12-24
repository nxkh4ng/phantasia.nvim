package renderer

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"github.com/yuin/goldmark/v2/ast"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer"
	"github.com/yuin/goldmark/v2/renderer/html"
	"github.com/yuin/goldmark/v2/text"
	"github.com/yuin/goldmark/v2/util"
)

type alertSpec struct {
	title  string
	marker string
}

var alertSpecs = map[string]alertSpec{
	"note":      {title: "Note", marker: "[i]"},
	"tip":       {title: "Tip", marker: "[+]"},
	"important": {title: "Important", marker: "[!]"},
	"warning":   {title: "Warning", marker: "[W]"},
	"caution":   {title: "Caution", marker: "[X]"},
}

var alertNodeKind = ast.NewNodeKind("Alert")

type alertNode struct {
	ast.BaseBlock

	kind  string
	title string
}

func newAlertNode(kind, title string) *alertNode {
	n := &alertNode{
		kind:  kind,
		title: title,
	}
	n.Init(n)
	return n
}

func (n *alertNode) Kind() ast.NodeKind {
	return alertNodeKind
}

func (n *alertNode) Dump(_ []byte) *ast.NodeDump {
	return ast.NewNodeDump(n, map[string]any{
		"Kind":  n.kind,
		"Title": n.title,
	})
}

func (n *alertNode) displayTitle() string {
	if n.title != "" {
		return n.title
	}
	return alertSpecs[n.kind].title
}

type alertParserExtension struct{}

func newAlertParserExtension() parser.Extension {
	return alertParserExtension{}
}

func (alertParserExtension) ParserOptions(_ *parser.Config) []parser.Option {
	var t parser.ASTTransformer = alertTransformer{}
	return []parser.Option{
		parser.WithASTTransformers(util.Prioritized(t, 999)),
	}
}

type alertTransformer struct{}

func (alertTransformer) Transform(doc *ast.Document, reader text.Reader, _ parser.Context) {
	source := reader.Source()

	var blockquotes []*ast.Blockquote
	for n := doc.FirstChild(); n != nil; n = n.NextSibling() {
		if bq, ok := n.(*ast.Blockquote); ok {
			blockquotes = append(blockquotes, bq)
		}
	}

	for _, bq := range blockquotes {
		transformBlockquote(bq, source)
	}
}

func transformBlockquote(bq *ast.Blockquote, source []byte) {
	if bq.Parent() == nil {
		return
	}

	p, ok := bq.FirstChild().(*ast.Paragraph)
	if !ok || lineOf(source, bq.Pos()) != lineOf(source, p.Pos()) {
		return
	}

	kind, title, lineEnd, ok := parseAlertHeader(source, p.Pos())
	if !ok || !removeFirstLine(p) {
		return
	}

	if p.FirstChild() == nil {
		bq.RemoveChild(p)
	} else {
		segments := p.Source()
		if len(segments) > 1 {
			p.SetSource(segments[1:])
		} else if len(segments) == 1 && lineEnd < len(source) {
			p.SetSource([]text.Segment{segments[0].WithStart(lineEnd + 1)})
		}
	}

	alert := newAlertNode(kind, title)
	alert.SetPos(bq.Pos())
	alert.SetBlankPreviousLines(bq.HasBlankPreviousLines())

	for c := bq.FirstChild(); c != nil; {
		next := c.NextSibling()
		bq.RemoveChild(c)
		alert.AppendChild(c)
		c = next
	}

	bq.Parent().ReplaceChild(bq, alert)
}

func parseAlertHeader(source []byte, pos int) (kind, title string, lineEnd int, ok bool) {
	if pos < 0 || pos > len(source) {
		return "", "", 0, false
	}

	lineEnd = len(source)
	if nl := bytes.IndexByte(source[pos:], '\n'); nl >= 0 {
		lineEnd = pos + nl
	}

	line := bytes.TrimLeft(source[pos:lineEnd], " \t")
	line = bytes.TrimSuffix(line, []byte("\r"))
	if !bytes.HasPrefix(line, []byte("[!")) {
		return "", "", 0, false
	}

	closeIdx := bytes.IndexByte(line[2:], ']')
	if closeIdx < 0 {
		return "", "", 0, false
	}
	closeIdx += 2

	kind = strings.ToLower(string(line[2:closeIdx]))
	if _, exists := alertSpecs[kind]; !exists {
		return "", "", 0, false
	}

	title = strings.TrimSpace(string(line[closeIdx+1:]))
	return kind, title, lineEnd, true
}

func removeFirstLine(p *ast.Paragraph) bool {
	var remove []ast.Node
	foundBreak := false
	for c := p.FirstChild(); c != nil; c = c.NextSibling() {
		remove = append(remove, c)
		t, ok := c.(*ast.Text)
		if ok && (t.SoftLineBreak() || t.HardLineBreak()) {
			foundBreak = true
			break
		}
	}

	if !foundBreak && len(p.Source()) > 1 {
		return false
	}

	for _, c := range remove {
		p.RemoveChild(c)
	}
	return true
}

type alertHTMLRendererExtension struct{}

func newAlertHTMLRendererExtension() html.Extension {
	return alertHTMLRendererExtension{}
}

func (alertHTMLRendererExtension) RendererOptions(_ *html.Config) []html.Option {
	return []html.Option{
		html.WithNodeRenderer(alertNodeKind, html.NodeRendererFunc(renderAlert)),
	}
}

func renderAlert(
	writer io.Writer,
	source []byte,
	node ast.Node,
	entering bool,
	rc renderer.Context,
) (ast.WalkStatus, error) {
	w, ok := writer.(util.BufWriter)
	if !ok {
		return ast.WalkStop, fmt.Errorf("alert renderer: unsupported writer %T", writer)
	}

	if !entering {
		if _, err := w.WriteString("</div>\n"); err != nil {
			return ast.WalkStop, err
		}
		return ast.WalkContinue, nil
	}

	alert, ok := node.(*alertNode)
	if !ok {
		return ast.WalkStop, fmt.Errorf("alert renderer: unexpected node %T", node)
	}
	spec, ok := alertSpecs[alert.kind]
	if !ok {
		return ast.WalkStop, fmt.Errorf("alert renderer: unknown kind %q", alert.kind)
	}

	open := `<div class="markdown-alert markdown-alert-` + alert.kind + `"`
	if _, err := w.WriteString(open); err != nil {
		return ast.WalkStop, err
	}
	html.RenderAttributes(w, source, node, html.GlobalAttributeFilter, rc)
	if _, err := w.WriteString(">\n<p class=\"markdown-alert-title\">"); err != nil {
		return ast.WalkStop, err
	}

	marker := `<span class="markdown-alert-marker" aria-hidden="true">` + spec.marker + "</span> "
	if _, err := w.WriteString(marker); err != nil {
		return ast.WalkStop, err
	}
	tw := html.ContextTextWriter(rc)
	if _, err := tw.WriteString(alert.displayTitle()); err != nil {
		return ast.WalkStop, err
	}
	if _, err := w.WriteString("</p>\n"); err != nil {
		return ast.WalkStop, err
	}

	return ast.WalkContinue, nil
}
