package renderer

import "testing"

func BenchmarkRewriteAssetURL(b *testing.B) {
	tests := []struct {
		name string
		dest string
		want string
		ok   bool
	}{
		{name: "plain", dest: "pic.png", want: "/nvim-buf/1/pic.png", ok: true},
		{name: "nested_clean", dest: "a/./b/../c.png", want: "/nvim-buf/1/a/c.png", ok: true},
		{
			name: "query_fragment",
			dest: "a b.png?v=1#top",
			want: "/nvim-buf/1/a%20b.png?v=1#top",
			ok:   true,
		},
		{name: "rejected_scheme", dest: "https://example.com/a.png"},
		{name: "rejected_escape", dest: "../a.png"},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			got, ok := rewriteAssetURL(tt.dest, 1)
			if got != tt.want || ok != tt.ok {
				b.Fatalf(
					"rewriteAssetURL(%q) = %q, %v; want %q, %v",
					tt.dest,
					got, ok,
					tt.want, tt.ok,
				)
			}
			b.ReportAllocs()
			for b.Loop() {
				_, _ = rewriteAssetURL(tt.dest, 1)
			}
		})
	}
}

func BenchmarkAssets(b *testing.B) {
	b.Run("set", func(b *testing.B) {
		a := NewAssets()
		b.ReportAllocs()
		for b.Loop() {
			a.Set(1, "/docs")
		}
	})

	b.Run("get", func(b *testing.B) {
		a := NewAssets()
		a.Set(1, "/docs")
		b.ReportAllocs()
		for b.Loop() {
			_, _ = a.Get(1)
		}
	})

	b.Run("get_parallel", func(b *testing.B) {
		a := NewAssets()
		for i := range 64 {
			a.Set(i, "/docs")
		}
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				_, _ = a.Get(i % 64)
				i++
			}
		})
	})
}
