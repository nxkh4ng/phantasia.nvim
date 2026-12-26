package renderer

import (
	"fmt"
	"strings"
	"testing"
)

func markdownFixture(blocks int) string {
	lines := make([]string, 0, blocks*3)
	for i := range blocks {
		lines = append(
			lines,
			fmt.Sprintf("## Heading %d", i),
			"",
			fmt.Sprintf("Paragraph *%d* with `code`.", i),
		)
	}
	return strings.Join(lines, "\n")
}

func gfmTableFixture(rows int) string {
	lines := make([]string, 0, rows+2)
	lines = append(lines, "| a | b | c |", "| --- | --- | --- |")
	for i := range rows {
		lines = append(lines, fmt.Sprintf("| %d | value %d | note %d |", i, i, i))
	}
	return strings.Join(lines, "\n")
}

func codeBlocksFixture(blocks int) string {
	lines := make([]string, 0, blocks*6)
	for i := range blocks {
		lines = append(
			lines,
			"```go",
			fmt.Sprintf("func f%d() int {", i),
			fmt.Sprintf("\treturn %d", i),
			"}",
			"```",
			"",
		)
	}
	return strings.Join(lines, "\n")
}

func alertsFixture(blocks int) string {
	kinds := []string{"NOTE", "TIP", "IMPORTANT", "WARNING", "CAUTION"}
	lines := make([]string, 0, blocks*3)
	for i := range blocks {
		kind := kinds[i%len(kinds)]
		lines = append(
			lines,
			fmt.Sprintf("> [!%s] Title %d", kind, i),
			fmt.Sprintf("> body %d", i),
			"",
		)
	}
	return strings.Join(lines, "\n")
}

func imagesFixture(blocks int) string {
	lines := make([]string, 0, blocks*4)
	for i := range blocks {
		var image string
		switch i % 3 {
		case 0:
			image = fmt.Sprintf("![alt %d](images/pic-%d.png?raw=true#frag)", i, i)
		case 1:
			image = fmt.Sprintf("![alt %d](images/ảnh-%d.png)", i, i)
		case 2:
			image = fmt.Sprintf("![alt %d](<my pic %d.png>)", i, i)
		}
		lines = append(lines, fmt.Sprintf("Paragraph %d", i), "", image, "")
		if i%5 == 0 {
			lines = append(lines, "![external](https://example.com/pic.png)", "")
		}
		if i%7 == 0 {
			lines = append(lines, "![escape](../pic.png)", "")
		}
	}
	return strings.Join(lines, "\n")
}

func BenchmarkMarkdownRender(b *testing.B) {
	tests := []struct {
		name   string
		blocks int
	}{
		{name: "1k", blocks: 1000},
		{name: "10k", blocks: 10000},
		{name: "50k", blocks: 50000},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			md := NewMarkdown()
			src := markdownFixture(tt.blocks)
			b.ReportAllocs()
			b.SetBytes(int64(len(src)))
			for b.Loop() {
				if _, err := md.Render(src, 1); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

func BenchmarkMarkdownRenderFeatures(b *testing.B) {
	tests := []struct {
		name string
		src  string
	}{
		{name: "table", src: gfmTableFixture(200)},
		{name: "code", src: codeBlocksFixture(100)},
		{name: "alerts", src: alertsFixture(200)},
		{name: "images", src: imagesFixture(200)},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			md := NewMarkdown()
			b.ReportAllocs()
			b.SetBytes(int64(len(tt.src)))
			for b.Loop() {
				if _, err := md.Render(tt.src, 1); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
