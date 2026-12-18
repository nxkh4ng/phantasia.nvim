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
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			md := newMarkdown()
			got, err := md.render(tt.input)
			if err != nil {
				t.Fatalf("render(%q) error = %v, want nil", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("render(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
