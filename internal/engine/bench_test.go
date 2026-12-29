package engine

import (
	"strings"
	"testing"

	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const document = `# 設定を変更する

設定を変更することができます。変更を反映するには、保存してから再起動してください。

- 使わないわけではない
- 約20名くらいで確認する

| 項目 | 説明 |
|---|---|
| 名前 | [一覧](https://example.com)を参照する |

`

func BenchmarkCheck(b *testing.B) {
	source := strings.Repeat(document, 20)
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
		if _, err := e.Check(source, true); err != nil {
			b.Fatal(err)
		}
	}
}
