package renderer

import (
	"fmt"
	"testing"
)

func TestAlertSpecs(t *testing.T) {
	t.Parallel()

	want := map[string]alertSpec{
		"note":      {title: "Note", marker: "[i]"},
		"tip":       {title: "Tip", marker: "[+]"},
		"important": {title: "Important", marker: "[!]"},
		"warning":   {title: "Warning", marker: "[W]"},
		"caution":   {title: "Caution", marker: "[X]"},
	}

	if len(alertSpecs) != len(want) {
		t.Fatalf("len(alertSpecs) = %d, want %d", len(alertSpecs), len(want))
	}

	seen := make(map[string]string, len(alertSpecs))
	for kind, expected := range want {
		got, ok := alertSpecs[kind]
		if !ok {
			t.Fatalf("alertSpecs missing kind %q", kind)
		}
		if got != expected {
			t.Fatalf("alertSpecs[%q] = %+v, want %+v", kind, got, expected)
		}
		if len(got.marker) != 3 {
			t.Fatalf("marker %q for %q has length %d, want 3", got.marker, kind, len(got.marker))
		}
		for i := 0; i < len(got.marker); i++ {
			if got.marker[i] >= 0x80 {
				t.Fatalf("marker %q for %q is not ASCII", got.marker, kind)
			}
		}
		if prev, ok := seen[got.marker]; ok {
			t.Fatalf("marker %q used by both %q and %q", got.marker, prev, kind)
		}
		seen[got.marker] = kind
	}
}

func TestMarkdownAlertKinds(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		inputKind string
		kindClass string
		marker    string
		title     string
	}{
		{name: "note", inputKind: "note", kindClass: "note", marker: "[i]", title: "Note"},
		{name: "tip", inputKind: "TIP", kindClass: "tip", marker: "[+]", title: "Tip"},
		{
			name:      "important",
			inputKind: "Important",
			kindClass: "important",
			marker:    "[!]",
			title:     "Important",
		},
		{
			name:      "warning",
			inputKind: "warning",
			kindClass: "warning",
			marker:    "[W]",
			title:     "Warning",
		},
		{
			name:      "caution",
			inputKind: "CAUTION",
			kindClass: "caution",
			marker:    "[X]",
			title:     "Caution",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			input := "> [!" + tt.inputKind + "]\n> body"
			want := fmt.Sprintf(
				"<div class=\"markdown-alert markdown-alert-%s\" data-line=\"1\">\n"+
					"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" "+
					"aria-hidden=\"true\">%s</span> %s</p>\n"+
					"<p data-line=\"2\">body</p>\n"+
					"</div>\n",
				tt.kindClass,
				tt.marker,
				tt.title,
			)

			md := NewMarkdown()
			got, err := md.Render(input, 7)
			if err != nil {
				t.Fatalf("render(%q) error = %v, want nil", input, err)
			}
			if got != want {
				t.Fatalf("render(%q) = %q, want %q", input, got, want)
			}
		})
	}
}

func TestMarkdownAlerts(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "custom title plain text",
			input: "> [!WARNING] Heads up\n> body",
			want: "<div class=\"markdown-alert markdown-alert-warning\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[W]</span> Heads up</p>\n" +
				"<p data-line=\"2\">body</p>\n" +
				"</div>\n",
		},
		{
			name:  "title markdown stays literal",
			input: "> [!TIP] **bold** and `code`\n> body",
			want: "<div class=\"markdown-alert markdown-alert-tip\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[+]</span> **bold** and `code`</p>\n" +
				"<p data-line=\"2\">body</p>\n" +
				"</div>\n",
		},
		{
			name:  "inline markup on title line removed from body",
			input: "> [!NOTE] [x](https://example.com)\n> body",
			want: "<div class=\"markdown-alert markdown-alert-note\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[i]</span> [x](https://example.com)</p>\n" +
				"<p data-line=\"2\">body</p>\n" +
				"</div>\n",
		},
		{
			name:  "title HTML escaped",
			input: "> [!NOTE] <b>x</b> & \"y\"\n> body",
			want: "<div class=\"markdown-alert markdown-alert-note\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[i]</span> &lt;b&gt;x&lt;/b&gt; &amp; &quot;y&quot;</p>\n" +
				"<p data-line=\"2\">body</p>\n" +
				"</div>\n",
		},
		{
			name:  "whitespace title uses default",
			input: "> [!NOTE]   \n> body",
			want: "<div class=\"markdown-alert markdown-alert-note\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[i]</span> Note</p>\n" +
				"<p data-line=\"2\">body</p>\n" +
				"</div>\n",
		},
		{
			name:  "title immediately after bracket",
			input: "> [!NOTE]Title\n> body",
			want: "<div class=\"markdown-alert markdown-alert-note\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[i]</span> Title</p>\n" +
				"<p data-line=\"2\">body</p>\n" +
				"</div>\n",
		},
		{
			name:  "title only",
			input: "> [!CAUTION]",
			want: "<div class=\"markdown-alert markdown-alert-caution\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[X]</span> Caution</p>\n" +
				"</div>\n",
		},
		{
			name:  "title only custom",
			input: "> [!NOTE] Just title",
			want: "<div class=\"markdown-alert markdown-alert-note\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[i]</span> Just title</p>\n" +
				"</div>\n",
		},
		{
			name: "body blocks and image",
			input: "> [!TIP]\n" +
				">\n" +
				"> para **bold** and ![alt](pic.png)\n" +
				">\n" +
				"> - item\n" +
				">\n" +
				"> ```go\n" +
				"> fmt.Println(\"hi\")\n" +
				"> ```",
			want: "<div class=\"markdown-alert markdown-alert-tip\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[+]</span> Tip</p>\n" +
				"<p data-line=\"3\">para <strong>bold</strong> and " +
				"<img src=\"/nvim-buf/7/pic.png\" alt=\"alt\"></p>\n" +
				"<ul>\n" +
				"<li data-line=\"5\">item</li>\n" +
				"</ul>\n" +
				"<div class=\"code-block\" data-line=\"7\">" +
				"<button type=\"button\" class=\"code-copy\" aria-label=\"Copy code\" " +
				"title=\"Copy to clipboard\">Copy</button>" +
				"<pre><code class=\"language-go\">" +
				"fmt.Println(&quot;hi&quot;)\n</code></pre>\n</div>\n" +
				"</div>\n",
		},
		{
			name:  "data line after intro",
			input: "intro\n\n> [!TIP]\n> first\n> second",
			want: "<p data-line=\"1\">intro</p>\n" +
				"<div class=\"markdown-alert markdown-alert-tip\" data-line=\"3\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[+]</span> Tip</p>\n" +
				"<p data-line=\"4\">first\nsecond</p>\n" +
				"</div>\n",
		},
		{
			name:  "blank quoted line after title",
			input: "> [!NOTE]\n>\n> body",
			want: "<div class=\"markdown-alert markdown-alert-note\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[i]</span> Note</p>\n" +
				"<p data-line=\"3\">body</p>\n" +
				"</div>\n",
		},
		{
			name:  "crlf input",
			input: "> [!NOTE]\r\n> body",
			want: "<div class=\"markdown-alert markdown-alert-note\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[i]</span> Note</p>\n" +
				"<p data-line=\"2\">body</p>\n" +
				"</div>\n",
		},
		{
			name:  "unknown kind remains blockquote",
			input: "> [!INFO]\n> body",
			want: "<blockquote>\n" +
				"<p data-line=\"1\">[!INFO]\nbody</p>\n" +
				"</blockquote>\n",
		},
		{
			name:  "alert not on first line remains blockquote",
			input: "> text\n> [!NOTE]\n> body",
			want: "<blockquote>\n" +
				"<p data-line=\"1\">text\n[!NOTE]\nbody</p>\n" +
				"</blockquote>\n",
		},
		{
			name:  "nested blockquote remains blockquote",
			input: "> > [!NOTE]\n> > body",
			want: "<blockquote>\n" +
				"<blockquote>\n" +
				"<p data-line=\"1\">[!NOTE]\nbody</p>\n" +
				"</blockquote>\n" +
				"</blockquote>\n",
		},
		{
			name:  "blockquote inside list remains blockquote",
			input: "- > [!NOTE]\n  > body",
			want: "<ul>\n" +
				"<li data-line=\"1\">\n" +
				"<blockquote>\n" +
				"<p data-line=\"1\">[!NOTE]\nbody</p>\n" +
				"</blockquote>\n" +
				"</li>\n" +
				"</ul>\n",
		},
		{
			name:  "multiple alerts in document",
			input: "> [!NOTE]\n> one\n\n> [!TIP]\n> two",
			want: "<div class=\"markdown-alert markdown-alert-note\" data-line=\"1\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[i]</span> Note</p>\n" +
				"<p data-line=\"2\">one</p>\n" +
				"</div>\n" +
				"<div class=\"markdown-alert markdown-alert-tip\" data-line=\"4\">\n" +
				"<p class=\"markdown-alert-title\"><span class=\"markdown-alert-marker\" " +
				"aria-hidden=\"true\">[+]</span> Tip</p>\n" +
				"<p data-line=\"5\">two</p>\n" +
				"</div>\n",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			md := NewMarkdown()
			got, err := md.Render(tt.input, 7)
			if err != nil {
				t.Fatalf("render(%q) error = %v, want nil", tt.input, err)
			}
			if got != tt.want {
				t.Fatalf("render(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}
