package engine

import (
	"os"
	"strings"
	"testing"

	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

func BenchmarkCheck(b *testing.B) {
	document, err := os.ReadFile("testdata/benchmark.md")
	if err != nil {
		b.Fatal(err)
	}
	source := strings.Repeat(string(document), 4)
	analyzer, err := morph.New()
	if err != nil {
		b.Fatal(err)
	}
	defer analyzer.Close()
	config, err := rule.Load(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	e, err := New(analyzer, config.Rules)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(source)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := e.Check(source, true); err != nil {
			b.Fatal(err)
		}
	}
}
