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
		{rule.Always, "Tシャツを着る。S3を使う。", "Tシャツを着る。S3 を使う。"},
		{rule.Never, "この API を使う。", "このAPIを使う。"},
		{rule.Always, "2つの`x`を使い、https://example.com/xを見る。", "2つの`x`を使い、https://example.com/xを見る。"},
		{rule.Always, "**API**を使う。「APIを使う」と書く。", "**API**を使う。「APIを使う」と書く。"},
		{rule.Always, "[APIの使い方](a.md)を見る。APIを使う。", "[APIの使い方](a.md)を見る。API を使う。"},
		{rule.Always, "[![図](a.png) APIの使い方](a.md)を見る。APIを使う。", "[![図](a.png) APIの使い方](a.md)を見る。API を使う。"},
		{rule.Always, "{{link(\"APIの一覧\")}}を見る。APIを使う。", "{{link(\"APIの一覧\")}}を見る。API を使う。"},
		{rule.Always, "[長い題の\nAPIの一覧][]を見る。\n\n[長い題の\nAPIの一覧]: ./APIの一覧.md", "[長い題の\nAPIの一覧][]を見る。\n\n[長い題の\nAPIの一覧]: ./APIの一覧.md"},
		{rule.Always, "{{< note\ntitle=\"新しいAPIの一覧\" >}}と{% link 新しいAPIの一覧 %}を見る。", "{{< note\ntitle=\"新しいAPIの一覧\" >}}と{% link 新しいAPIの一覧 %}を見る。"},
		{rule.Always, "図は<img\nalt=\"新しいAPIの図\">を見る。", "図は<img\nalt=\"新しいAPIの図\">を見る。"},
		{rule.Always, "図は<a href=\"https://example.com/x\" title=\"新しいAPIの図\">を見る。", "図は<a href=\"https://example.com/x\" title=\"新しいAPIの図\">を見る。"},
		{rule.Always, "docs/APIの一覧.mdと$APIの数$を見る。", "docs/APIの一覧.mdと$APIの数$を見る。"},
		{rule.Always, "+++\ntitle = \"新しいAPIの一覧\"\n+++\n\nAPIを使う。", "+++\ntitle = \"新しいAPIの一覧\"\n+++\n\nAPI を使う。"},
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

func TestSpacingWithUnclosedQuotation(t *testing.T) {
	e := styleEngine(t, rule.Style{Spacing: rule.AutoSpacing})
	for _, source := range []string{"メモ「", "メモ『", "「", "「XのAPIを"} {
		for _, markdown := range []bool{true, false} {
			if found, err := e.Check(source, markdown); err != nil || len(found) > 0 {
				t.Errorf("%s: got %v, %v", source, found, err)
			}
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
