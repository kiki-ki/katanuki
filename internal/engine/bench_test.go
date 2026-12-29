package engine

import (
	"os"
	"testing"

	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

func BenchmarkCheck(b *testing.B) {
	source, err := os.ReadFile("testdata/benchmark.md")
	if err != nil {
		b.Fatal(err)
	}
	analyzer, err := morph.New()
	if err != nil {
		b.Fatal(err)
	}
	defer analyzer.Close()
	rules, err := rule.Load(b.TempDir())
	if err != nil {
		b.Fatal(err)
	}
	e, err := New(analyzer, rules)
	if err != nil {
		b.Fatal(err)
	}
	b.SetBytes(int64(len(source)))
	b.ReportAllocs()
	for b.Loop() {
		if _, err := e.Check(string(source), true); err != nil {
			b.Fatal(err)
		}
	}
}
