package engine

import (
	"testing"

	"github.com/kiki-ki/katanuki/internal/rule"
)

func TestFullWidthKana(t *testing.T) {
	e := styleEngine(t, rule.Style{FullWidthKana: true})
	for _, tt := range []struct{ name, source, want string }{
		{"a separate dakuten", "ﾃﾞｰﾀとﾊﾟｽとｳﾞｧを使う。", "データとパスとヴァを使う。"},
		{"a dakuten after full-width kana", "カﾞとはﾟを使う。", "ガとぱを使う。"},
		{"a word of both widths", "ﾃﾞｰﾀベースを使う。", "データベースを使う。"},
		{"punctuation", "値､ｱ･ｲを使う｡", "値、ア・イを使う。"},
		{"outside a paragraph", "- ﾃｽﾄ\n\n| ﾃｽﾄ |\n| --- |\n", "- テスト\n\n| テスト |\n| --- |\n"},
		{"markup around a word", "**ﾃｽﾄ**と[ﾃｽﾄ](ﾃｽﾄ.md)を使う。", "**テスト**と[テスト](ﾃｽﾄ.md)を使う。"},
		{"code and a URL", "`ﾃｽﾄ`とhttps://example.com/ﾃｽﾄ｡次を見る。", "`ﾃｽﾄ`とhttps://example.com/ﾃｽﾄ。次を見る。"},
		{"a block of code", "```\nﾃｽﾄ｡\n```\n", "```\nﾃｽﾄ｡\n```\n"},
		{"a quotation", "「ﾃｽﾄ」と｢ﾃｽﾄ｡｣を使う。", "「ﾃｽﾄ」と「ﾃｽﾄ｡」を使う。"},
		{"full-width Latin letters and half-width marks", "ＡＢＣ!?", "ＡＢＣ!?"},
	} {
		if got, _ := Apply(tt.source, check(t, e, tt.source)); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestFullWidthKanaOnlySuggested(t *testing.T) {
	e := styleEngine(t, rule.Style{FullWidthKana: true})
	for _, tt := range []struct{ source, text, suggestion, reason string }{
		{"(ﾟДﾟ)", "ﾟ", "゜", "a voicing mark has no kana to join"},
		{"ｱﾞを使う。", "ｱﾞ", "ア゛", "a voicing mark has no kana to join"},
		{"**ﾃ**ﾞを使う。", "ﾃ**ﾞ", "デ", interrupted},
		{"# ﾃｽﾄ", "ﾃｽﾄ", "テスト", linkMayBreak},
		{"[ﾃｽﾄ][]を見る。\n\n[ﾃｽﾄ]: a.md", "ﾃｽﾄ", "テスト", linkMayBreak},
	} {
		found := check(t, e, tt.source)
		if len(found) == 0 {
			t.Errorf("%s: nothing found", tt.source)
			continue
		}
		if f := found[0]; f.Action != Suggest || f.Text != tt.text || f.Suggestions[0] != tt.suggestion || f.Reason != tt.reason {
			t.Errorf("%s: got %+v", tt.source, f)
		}
	}
}

func TestFullWidthKanaNextToAnotherFix(t *testing.T) {
	for _, styles := range [][]rule.Style{
		{{Spacing: rule.Always}, {FullWidthKana: true}},
		{{FullWidthKana: true}, {Spacing: rule.Always}},
	} {
		e, err := New(newEngine(t).analyzer, []rule.Rule{{ID: "a", Style: styles[0]}, {ID: "b", Style: styles[1]}})
		if err != nil {
			t.Fatal(err)
		}
		source := "このAPIﾃｽﾄを使う。"
		for range 2 {
			found := check(t, e, source)
			checkRanges(t, source, found)
			source, _ = Apply(source, found)
		}
		if want := "この API テストを使う。"; source != want {
			t.Errorf("got %s, want %s", source, want)
		}
	}
}
