package renderer

import "testing"

func TestLineOf(t *testing.T) {
	t.Parallel()

	src := []byte("a\nbb\n\nccc")
	tests := []struct {
		name string
		pos  int
		want int
	}{
		{name: "negative position", pos: -1, want: 0},
		{name: "start of file", pos: 0, want: 1},
		{name: "second line", pos: 2, want: 2},
		{name: "third line", pos: 5, want: 3},
		{name: "fourth line", pos: 6, want: 4},
		{name: "beyond end clamps", pos: 100, want: 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := lineOf(src, tt.pos); got != tt.want {
				t.Fatalf("lineOf(%q, %d) = %d, want %d", src, tt.pos, got, tt.want)
			}
		})
	}
}
