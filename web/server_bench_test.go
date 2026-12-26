package web

import "testing"

func BenchmarkEncodeEvent(b *testing.B) {
	content64 := benchContent(64 << 10)
	content512 := benchContent(512 << 10)
	tests := []struct {
		name         string
		msg          Message
		contentBytes int
	}{
		{name: "cursor", msg: cursorMessage()},
		{name: "content_64k", msg: contentMessage(content64), contentBytes: len(content64)},
		{name: "content_512k", msg: contentMessage(content512), contentBytes: len(content512)},
		{name: "theme", msg: themeMessage()},
	}

	for _, tt := range tests {
		b.Run(tt.name, func(b *testing.B) {
			if _, err := encodeEvent(tt.msg); err != nil {
				b.Fatal(err)
			}
			b.ReportAllocs()
			if tt.contentBytes > 0 {
				b.SetBytes(int64(tt.contentBytes))
			}
			for b.Loop() {
				_, _ = encodeEvent(tt.msg)
			}
		})
	}
}
