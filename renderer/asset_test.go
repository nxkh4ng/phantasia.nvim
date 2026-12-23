package renderer

import (
	"testing"
)

func TestAssetSetGet(t *testing.T) {
	t.Parallel()

	a := NewAssets()

	if _, ok := a.Get(1); ok {
		t.Fatal("Get(1) on empty registry = ok, want false")
	}

	a.Set(1, "/docs")
	got, ok := a.Get(1)
	if !ok || got != "/docs" {
		t.Fatalf("Get(1) = %q, %v; want %q, true", got, ok, "/docs")
	}

	a.Set(1, "")
	if _, ok := a.Get(1); ok {
		t.Fatal("Get(1) after clear = ok, want false")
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
		{name: "simple", dest: "pic.png", want: "/nvim-buf/3/pic.png", ok: true},
		{name: "clean nested", dest: "a/./b/../c.png", want: "/nvim-buf/3/a/c.png", ok: true},
		{name: "encoded space", dest: "a%20b.png", want: "/nvim-buf/3/a%20b.png", ok: true},
		{name: "literal percent", dest: "a%2520b.png", want: "/nvim-buf/3/a%2520b.png", ok: true},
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
				t.Fatalf(
					"rewriteAssetURL(%q) = %q, %v; want %q, %v",
					tt.dest,
					got, ok,
					tt.want, tt.ok,
				)
			}
		})
	}
}
