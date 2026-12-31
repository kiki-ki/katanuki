package engine

import (
	"slices"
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
		{"over two lines", "これを使う｡\nﾃｽﾄを使う｡", "これを使う。\nテストを使う。"},
		{"next to markup", "**ﾃｽﾄ**ﾃﾞｰﾀと[ﾃｽﾄ](ﾃｽﾄ.md)を使う。", "**テスト**データと[テスト](ﾃｽﾄ.md)を使う。"},
		{"next to Latin letters", "APIﾃｽﾄのv1.0ﾃｽﾄを使う。", "APIテストのv1.0テストを使う。"},
		{"code", "`ﾃｽﾄ`を使う。\n\n```\nﾃｽﾄ｡\n```\n", "`ﾃｽﾄ`を使う。\n\n```\nﾃｽﾄ｡\n```\n"},
		{"a URL", "https://example.com/?q=｢ｱ｣､ｲ｡ を見る。", "https://example.com/?q=｢ｱ｣､ｲ｡ を見る。"},
		{"a quotation", "「ｱ｣ｲ」と「｢」を使う。", "「ｱ｣ｲ」と「｢」を使う。"},
		{"a quotation in half-width marks", "｢ﾃｽﾄ｡\n**ｱ** `ｲ`｣を使う｡", "「ﾃｽﾄ｡\n**ｱ** `ｲ`」を使う。"},
		{"a width mentioned in another section", "# 表記\n\n半角スペースを使う。\n\n## 例\n\nﾃｽﾄを使う。", "# 表記\n\n半角スペースを使う。\n\n## 例\n\nテストを使う。"},
		{"a section after one about width", "## 半角カナ\n\n### 例\n\nｱを使う。\n\n## 他\n\nｱを使う。", "## 半角カナ\n\n### 例\n\nｱを使う。\n\n## 他\n\nアを使う。"},
		{"other characters", "ＡＢＣ!?①㌔", "ＡＢＣ!?①㌔"},
	} {
		if got, _ := Apply(tt.source, check(t, e, tt.source)); got != tt.want {
			t.Errorf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestFullWidthKanaInDoubt(t *testing.T) {
	const (
		name     = "may be part of a file name or an address"
		unpaired = "the quotation mark has no pair"
		unjoined = "a voicing mark has no kana to join"
		about    = "the section mentions the width of characters"
	)
	e := styleEngine(t, rule.Style{FullWidthKana: true})
	for _, tt := range []struct {
		source string
		want   []string
	}{
		{"/share/ﾃﾞｰﾀ/売上ﾘｽﾄの表.csvを開く。", []string{"ﾃﾞｰﾀ -> データ " + name, "ﾘｽﾄ -> リスト " + name}},
		{"www.example.com/ﾃｽﾄを見る。", []string{"ﾃｽﾄ -> テスト " + name}},
		{"(ﾟДﾟ)と**ﾞ**とｱﾞ。", []string{"ﾟ -> ゜ " + unjoined, "ﾟ -> ゜ " + unjoined, "ﾞ -> ゛ " + unjoined, "ｱﾞ -> ア゛ " + unjoined}},
		{"値｣と｢値。", []string{"｣ -> 」 " + unpaired, "｢ -> 「 " + unpaired}},
		{"# ﾃｽﾄ", []string{"ﾃｽﾄ -> テスト " + linkMayBreak}},
		{"[ﾃｽﾄ][]を見る。\n\n[ﾃｽﾄ]: a.md", []string{"ﾃｽﾄ -> テスト " + linkMayBreak}},
		{"---\ntitle: 半角カナ\n---\n\n# 例\n\nｱｲｳ", []string{"ｱｲｳ -> アイウ " + about}},
		{"# 例\n\n`半角`の値。\n\n- ｱｲｳ\n", []string{"ｱｲｳ -> アイウ " + about}},
		{"| 半角カナ |\n| --- |\n| ｱｲｳ |\n", []string{"ｱｲｳ -> アイウ " + about}},
	} {
		var got []string
		for _, f := range check(t, e, tt.source) {
			if f.Action != Suggest {
				t.Errorf("%s: %s is not only suggested", tt.source, f.Text)
			}
			got = append(got, f.Text+" -> "+f.Suggestions[0]+" "+f.Reason)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.source, got, tt.want)
		}
	}
}

func TestFullWidthKanaNextToAnotherFix(t *testing.T) {
	width, spacing := rule.Style{FullWidthKana: true}, rule.Style{Spacing: rule.Always}
	for _, styles := range [][]rule.Style{{spacing, width}, {width, spacing}} {
		e, err := New(newEngine(t).analyzer, []rule.Rule{{ID: "a", Style: styles[0]}, {ID: "b", Style: styles[1]}})
		if err != nil {
			t.Fatal(err)
		}
		source := "このAPIﾃｽﾄと｢次のAPIを使う｣を使う。"
		for range 3 {
			found := check(t, e, source)
			checkRanges(t, source, found)
			source, _ = Apply(source, found)
		}
		if want := "この API テストと「次のAPIを使う」を使う。"; source != want {
			t.Errorf("got %s, want %s", source, want)
		}
	}
}

func TestSpellingsAreCountedInFullWidth(t *testing.T) {
	e := styleEngine(t, rule.Style{Spelling: true})
	want := []string{"fix ユーザー -> ユーザ"}
	if got := spellingFindings(t, e, "ﾕｰｻﾞを見る。ﾕｰｻﾞを探す。ユーザーを消す。"); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
