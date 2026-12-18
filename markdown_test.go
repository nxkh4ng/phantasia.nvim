package main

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
			want:  "<h1>Hi</h1>\n",
		},
		{
			name:  "paragraph keeps soft newline",
			input: "a\nb",
			want:  "<p>a\nb</p>\n",
		},
		{
			name:  "emphasis and strong",
			input: "**bold** and *em*",
			want:  "<p><strong>bold</strong> and <em>em</em></p>\n",
		},
		{
			name:  "gfm table",
			input: "| a | b |\n| --- | --- |\n| 1 | 2 |",
			want: "<table>\n<thead>\n<tr>\n<th>a</th>\n<th>b</th>\n</tr>\n</thead>\n" +
				"<tbody>\n<tr>\n<td>1</td>\n<td>2</td>\n</tr>\n</tbody>\n</table>\n",
		},
		{
			name:  "gfm task list",
			input: "- [x] done\n- [ ] todo",
			want: "<ul>\n<li><input checked=\"\" disabled=\"\" type=\"checkbox\"> done</li>\n" +
				"<li><input disabled=\"\" type=\"checkbox\"> todo</li>\n</ul>\n",
		},
		{
			name:  "gfm strikethrough",
			input: "~~gone~~",
			want:  "<p><del>gone</del></p>\n",
		},
		{
			name:  "gfm autolink",
			input: "https://example.com",
			want:  "<p><a href=\"https://example.com\">https://example.com</a></p>\n",
		},
		{
			name:  "raw html is omitted",
			input: "<b>raw</b>",
			want:  "<p><!-- raw HTML omitted -->raw<!-- raw HTML omitted --></p>\n",
		},
		{
			name:  "dangerous link is blocked",
			input: "[x](javascript:alert(1))",
			want:  "<p><a href=\"\">x</a></p>\n",
		},
		{
			name:  "relative image rewritten for buffer",
			input: "![alt](pic.png)",
			want:  "<p><img src=\"/nvimbuf-7/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image in subdirectory rewritten",
			input: "![alt](images/pic.png)",
			want:  "<p><img src=\"/nvimbuf-7/images/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image path normalized stays inside root",
			input: "![alt](sub/../pic.png)",
			want:  "<p><img src=\"/nvimbuf-7/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image with space is escaped once",
			input: "![alt](<my pic.png>)",
			want:  "<p><img src=\"/nvimbuf-7/my%20pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image with unicode is escaped",
			input: "![alt](ảnh.png)",
			want:  "<p><img src=\"/nvimbuf-7/%E1%BA%A3nh.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "pre-encoded space is not double encoded",
			input: "![alt](a%20b.png)",
			want:  "<p><img src=\"/nvimbuf-7/a%20b.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "image with alt and title keeps them",
			input: "![alt text](pic.png \"Title\")",
			want:  "<p><img src=\"/nvimbuf-7/pic.png\" alt=\"alt text\" title=\"Title\"></p>\n",
		},
		{
			name:  "reference style image is rewritten",
			input: "![alt][ref]\n\n[ref]: pic.png \"Ref title\"\n",
			want:  "<p><img src=\"/nvimbuf-7/pic.png\" alt=\"alt\" title=\"Ref title\"></p>\n",
		},
		{
			name:  "image with query and fragment keeps them",
			input: "![alt](pic.png?v=1#top)",
			want:  "<p><img src=\"/nvimbuf-7/pic.png?v=1#top\" alt=\"alt\"></p>\n",
		},
		{
			name:  "external https image is kept",
			input: "![alt](https://example.com/a.png)",
			want:  "<p><img src=\"https://example.com/a.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "protocol relative image is kept",
			input: "![alt](//cdn.example.com/a.png)",
			want:  "<p><img src=\"//cdn.example.com/a.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "data image is kept",
			input: "![alt](data:image/png;base64,AAAA)",
			want:  "<p><img src=\"data:image/png;base64,AAAA\" alt=\"alt\"></p>\n",
		},
		{
			name:  "absolute path image is kept",
			input: "![alt](/home/me/pic.png)",
			want:  "<p><img src=\"/home/me/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "parent directory escape is kept",
			input: "![alt](../pic.png)",
			want:  "<p><img src=\"../pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "percent encoded parent escape is kept",
			input: "![alt](%2e%2e/pic.png)",
			want:  "<p><img src=\"%2e%2e/pic.png\" alt=\"alt\"></p>\n",
		},
		{
			name:  "fragment only image is kept",
			input: "![alt](#top)",
			want:  "<p><img src=\"#top\" alt=\"alt\"></p>\n",
		},
		{
			name:  "dangerous image is blocked",
			input: "![alt](javascript:alert(1))",
			want:  "<p><img src=\"\" alt=\"alt\"></p>\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			testBuf := 7
			md := newMarkdown()
			got, err := md.render(tt.input, testBuf)
			if err != nil {
				t.Fatalf("render(%q) error = %v, want nil", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("render(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestRewriteAssetURL(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		dest string
		want string
		ok   bool
	}{
		{name: "simple", dest: "pic.png", want: "/nvimbuf-3/pic.png", ok: true},
		{name: "clean nested", dest: "a/./b/../c.png", want: "/nvimbuf-3/a/c.png", ok: true},
		{name: "encoded space", dest: "a%20b.png", want: "/nvimbuf-3/a%20b.png", ok: true},
		{name: "literal percent", dest: "a%2520b.png", want: "/nvimbuf-3/a%2520b.png", ok: true},
		{name: "empty", dest: ""},
		{name: "fragment", dest: "#top"},
		{name: "scheme", dest: "https://example.com/a.png"},
		{name: "protocol relative", dest: "//example.com/a.png"},
		{name: "absolute", dest: "/a.png"},
		{name: "escape", dest: "a/../../b.png"},
		{name: "encoded escape", dest: "%2e%2e/b.png"},
		{name: "backslash", dest: `..\b.png`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, ok := rewriteAssetURL(tt.dest, 3)
			if got != tt.want || ok != tt.ok {
				t.Fatalf("rewriteAssetURL(%q) = %q, %v; want %q, %v", tt.dest, got, ok, tt.want, tt.ok)
			}
		})
	}
}
