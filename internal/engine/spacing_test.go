package engine

import (
	"testing"

	"github.com/kiki-ki/katanuki/internal/rule"
)

func TestSpacing(t *testing.T) {
	for _, tt := range []struct {
		spacing      rule.Spacing
		source, want string
	}{
		{rule.AutoSpacing, "APIを使う。CLI を使う。Webを見る。", "APIを使う。CLIを使う。Webを見る。"},
		{rule.AutoSpacing, "API を使う。CLIを使う。Web を見る。", "API を使う。CLI を使う。Web を見る。"},
		{rule.Always, "このAPIを使う。", "この API を使う。"},
		{rule.Always, "このXを使う。", "この X を使う。"},
		{rule.Never, "この API を使う。", "このAPIを使う。"},
		{rule.Always, "2つの`x`を使い、https://example.com/xを見る。", "2つの`x`を使い、https://example.com/xを見る。"},
		{rule.Always, "**API**を使う。「APIを使う」と書く。", "**API**を使う。「APIを使う」と書く。"},
		{rule.Always, "[APIの使い方](a.md)を見る。APIを使う。", "[APIの使い方](a.md)を見る。API を使う。"},
		{rule.Always, "{{link(\"APIの一覧\")}}を見る。APIを使う。", "{{link(\"APIの一覧\")}}を見る。API を使う。"},
		{rule.Always, "# APIの一覧\n\n- APIを使う\n\n| APIの表 |\n| --- |\n", "# APIの一覧\n\n- APIを使う\n\n| APIの表 |\n| --- |\n"},
	} {
		e, source := styleEngine(t, rule.Style{Spacing: tt.spacing}), tt.source
		for range 2 {
			source, _ = Apply(source, check(t, e, source))
		}
		if source != tt.want {
			t.Errorf("%s: %s: got %s, want %s", tt.spacing, tt.source, source, tt.want)
		}
	}
}

func TestSpacingNextToAnotherFix(t *testing.T) {
	e, err := New(newEngine(t).analyzer, []rule.Rule{
		{ID: "api", Match: []string{"APIを"}, Replace: []string{"CLIを"}},
		{ID: "style.spacing", Style: rule.Style{Spacing: rule.Always}},
	})
	if err != nil {
		t.Fatal(err)
	}
	source := "次にAPIを使う。"
	for range 2 {
		source, _ = Apply(source, check(t, e, source))
	}
	if want := "次に CLI を使う。"; source != want {
		t.Errorf("got %s, want %s", source, want)
	}
}
