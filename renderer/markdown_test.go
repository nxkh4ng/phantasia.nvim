package renderer

import "testing"

func TestMarkdownRender(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "empty input",
			input: "",
			want:  "",
		},
		{
			name:  "heading",
			input: "# Hi",
			want:  "<h1 data-line=\"1\">Hi</h1>\n",
		},
		{
			name:  "paragraph keeps soft newline",
			input: "a\nb",
			want:  "<p data-line=\"1\">a\nb</p>\n",
		},
		{
			name:  "emphasis and strong",
			input: "**bold** and *em*",
			want:  "<p data-line=\"1\"><strong>bold</strong> and <em>em</em></p>\n",
		},
		{
			name:  "gfm table",
			input: "| a | b |\n| --- | --- |\n| 1 | 2 |",
			want: "<table>\n<thead data-line=\"1\">\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n" +
				"<tbody>\n<tr data-line=\"3\">\n<td>1</td>\n<td>2</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "gfm task list",
			input: "- [x] done\n- [ ] todo",
			want: "<ul>\n<li data-line=\"1\"><input checked=\"\" disabled=\"\" type=\"checkbox\"> done</li>\n" +
				"<li data-line=\"2\"><input disabled=\"\" type=\"checkbox\"> todo</li>\n</ul>\n",
		},
		{
			name:  "gfm strikethrough",
			input: "~~gone~~",
			want:  "<p data-line=\"1\"><del>gone</del></p>\n",
		},
		{
			name:  "gfm autolink",
			input: "https://example.com",
			want:  "<p data-line=\"1\"><a href=\"https://example.com\">https://example.com</a></p>\n",
		},
		{
			name:  "raw html is omitted",
			input: "<b>raw</b>",
			want:  "<p data-line=\"1\"><!-- raw HTML omitted -->raw<!-- raw HTML omitted --></p>\n",
		},
		{
			name:  "dangerous link is blocked",
			input: "[x](javascript:alert(1))",
			want:  "<p data-line=\"1\"><a href=\"\">x</a></p>\n",
		},
		{
			name:  "relative image rewritten for buffer",
			input: "![alt](pic.png)",
			want:  "<p data-line=\"1\"><img src=\"/nvim-buf/7/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image in subdirectory rewritten",
			input: "![alt](images/pic.png)",
			want:  "<p data-line=\"1\"><img src=\"/nvim-buf/7/images/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image path normalized stays inside root",
			input: "![alt](sub/../pic.png)",
			want:  "<p data-line=\"1\"><img src=\"/nvim-buf/7/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image with space is escaped once",
			input: "![alt](<my pic.png>)",
			want:  "<p data-line=\"1\"><img src=\"/nvim-buf/7/my%20pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image with unicode is escaped",
			input: "![alt](ảnh.png)",
			want:  "<p data-line=\"1\"><img src=\"/nvim-buf/7/%E1%BA%A3nh.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "pre-encoded space is not double encoded",
			input: "![alt](a%20b.png)",
			want:  "<p data-line=\"1\"><img src=\"/nvim-buf/7/a%20b.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image with alt and title keeps them",
			input: "![alt text](pic.png \"Title\")",
			want:  "<p data-line=\"1\"><img src=\"/nvim-buf/7/pic.png\" alt=\"alt text\" title=\"Title\"></p>\n",
		},
		{
			name:  "reference style image is rewritten",
			input: "![alt][ref]\n\n[ref]: pic.png \"Ref title\"\n",
			want:  "<p data-line=\"1\"><img src=\"/nvim-buf/7/pic.png\" alt=\"alt\" title=\"Ref title\"></p>\n",
		},
		{
			name:  "image with query and fragment keeps them",
			input: "![alt](pic.png?v=1#top)",
			want:  "<p data-line=\"1\"><img src=\"/nvim-buf/7/pic.png?v=1#top\" alt=\"alt\"></p>\n",
		},
		{
			name:  "external https image is kept",
			input: "![alt](https://example.com/a.png)",
			want:  "<p data-line=\"1\"><img src=\"https://example.com/a.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "protocol relative image is kept",
			input: "![alt](//cdn.example.com/a.png)",
			want:  "<p data-line=\"1\"><img src=\"//cdn.example.com/a.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "data image is kept",
			input: "![alt](data:image/png;base64,AAAA)",
			want:  "<p data-line=\"1\"><img src=\"data:image/png;base64,AAAA\" alt=\"alt\"></p>\n",
		},
		{
			name:  "absolute path image is kept",
			input: "![alt](/home/me/pic.png)",
			want:  "<p data-line=\"1\"><img src=\"/home/me/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "parent directory escape is kept",
			input: "![alt](../pic.png)",
			want:  "<p data-line=\"1\"><img src=\"../pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "percent encoded parent escape is kept",
			input: "![alt](%2e%2e/pic.png)",
			want:  "<p data-line=\"1\"><img src=\"%2e%2e/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "fragment only image is kept",
			input: "![alt](#top)",
			want:  "<p data-line=\"1\"><img src=\"#top\" alt=\"alt\"></p>\n",
		},
		{
			name:  "dangerous image is blocked",
			input: "![alt](javascript:alert(1))",
			want:  "<p data-line=\"1\"><img src=\"\" alt=\"alt\"></p>\n",
		},
		{
			name:  "heading and paragraph source lines",
			input: "# Hi\nfirst\nsecond",
			want:  "<h1 data-line=\"1\">Hi</h1>\n<p data-line=\"2\">first\nsecond</p>\n",
		},
		{
			name:  "paragraph after blank line source line",
			input: "# Hi\n\nfirst\nsecond",
			want:  "<h1 data-line=\"1\">Hi</h1>\n<p data-line=\"3\">first\nsecond</p>\n",
		},
		{
			name:  "fenced code block chrome",
			input: "para\n\n```go\nfmt.Println(\"hi\")\n```",
			want: "<p data-line=\"1\">para</p>\n" +
				"<div class=\"code-block\" data-line=\"3\">" +
				"<button type=\"button\" class=\"code-copy\" aria-label=\"Copy code\" " +
				"title=\"Copy to clipboard\">Copy</button>" +
				"<pre><code class=\"language-go\">" +
				"fmt.Println(&quot;hi&quot;)\n</code></pre>\n</div>\n",
		},
		{
			name:  "fenced code block without language",
			input: "para\n\n```\nplain\n```",
			want: "<p data-line=\"1\">para</p>\n" +
				"<div class=\"code-block\" data-line=\"3\">" +
				"<button type=\"button\" class=\"code-copy\" aria-label=\"Copy code\" " +
				"title=\"Copy to clipboard\">Copy</button>" +
				"<pre><code>plain\n</code></pre>\n</div>\n",
		},
		{
			name:  "indented code block",
			input: "    indented\n",
			want: "<div class=\"code-block\" data-line=\"1\">" +
				"<button type=\"button\" class=\"code-copy\" aria-label=\"Copy code\" " +
				"title=\"Copy to clipboard\">Copy</button>" +
				"<pre><code>indented\n</code></pre>\n</div>\n",
		},
		{
			name:  "code block language is escaped",
			input: "```a<b&c\nx\n```",
			want: "<div class=\"code-block\" data-line=\"1\">" +
				"<button type=\"button\" class=\"code-copy\" aria-label=\"Copy code\" " +
				"title=\"Copy to clipboard\">Copy</button>" +
				"<pre><code class=\"language-a&lt;b&amp;c\">" +
				"x\n</code></pre>\n</div>\n",
		},
		{
			name:  "thematic break line",
			input: "a\n\n---",
			want:  "<p data-line=\"1\">a</p>\n<hr data-line=\"3\">\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			testBuf := 7
			md := NewMarkdown()
			got, err := md.Render(tt.input, testBuf)
			if err != nil {
				t.Fatalf("render(%q) error = %v, want nil", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("render(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
