package doc

import (
	"strings"
	"testing"
)

func TestSource(t *testing.T) {
	const source = "- **`a b`** を「引用『中』」と\n  見る。"
	blocks := Blocks(source, true)
	if len(blocks) != 1 {
		t.Fatalf("got %d blocks, want 1", len(blocks))
	}
	b := blocks[0]
	if want := Object + " を「" + Object + "」と見る。"; b.Text != want {
		t.Fatalf("got %q, want %q", b.Text, want)
	}
	for _, tt := range []struct{ text, source, restored string }{
		{Object + " を", "`a b`** を", "`a b` を"},
		{"「" + Object + "」", "「引用『中』」", "「引用『中』」"},
		{"と見る", "と\n  見る", "と見る"},
	} {
		start := strings.Index(b.Text, tt.text)
		end := start + len(tt.text)
		if from, to := b.Source(start, end); source[from:to] != tt.source {
			t.Errorf("%q is %q in the document, want %q", tt.text, source[from:to], tt.source)
		}
		if got := b.Restore(start, end); got != tt.restored {
			t.Errorf("%q is restored to %q, want %q", tt.text, got, tt.restored)
		}
	}
}
