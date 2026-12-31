package engine

import (
	"fmt"
	"slices"
	"testing"

	"github.com/kiki-ki/katanuki/internal/rule"
)

func TestSpellingsOfOneWord(t *testing.T) {
	for source, want := range map[string][]string{
		"ユーザを見る。ユーザを探す。ユーザーを消す。":      {"fix ユーザー -> ユーザ"},
		"レンダラーを作る。レンダラーを使う。レンダラを消す。":  {"fix レンダラ -> レンダラー"},
		"ユーザを見る。ユーザーを消す。":             {"suggest ユーザー -> ユーザ"},
		"# ユーザーの一覧\n\nユーザを見る。ユーザを探す。": {"suggest ユーザー -> ユーザ"},
		"例えば赤。例えば青。たとえば白。":            {"suggest たとえば -> 例えば"},
		"処理を行う。検査を行う。計算を行なった。":        {"suggest 行なっ -> 行っ"},
		"すぐに気付く。前に気付いた。後で気づいた。":       {"suggest 気づい -> 気付い"},
		"表を見る。表を見る。試してみる。図をみる。":       nil,
		"写真を撮る。写真を撮る。連絡をとる。":          nil,
		"本を頂く。本を頂く。ご覧いただく。":           nil,
		"異常が無い。異常が無い。大きくない。":          nil,
		"物を運ぶ。物を置く。正しいものとする。":         nil,
		"ドラマを見る。ドラマを作る。ドラマーが叩く。":      nil,
		"時間が過ぎる。食べすぎる。飲みすぎる。":         nil,
		"例を挙げる。例を挙げる。値を上げる。声をあげる。":    nil,
		"3 か所を直す。2 か所を直す。該当する箇所を読む。":  nil,
		"3 か所を直す。2 か所を直す。1 箇所を読む。":    {"suggest 箇所 -> か所"},
		"ご確認ください。ご連絡ください。御社の製品。":      nil,
		"3 ユーザーを足す。ユーザを見る。ユーザを探す。":    {"fix ユーザー -> ユーザ"},
		"論ずる人。論ずる人。彼が論じて終わる。":         nil,
		"速く走る。朝が早い。":                  nil,
		"線を使う。線が使える。":                 nil,
		"ビルを建てる。ビルを見る。ビールを飲む。":        nil,
		"レーザーで切る。レーザーで焼く。レザーを縫う。":     nil,
		"良いものを作る。大きなものを運ぶ。モノレポを使う。":   nil,
		"`ユーザー`を使う。ユーザを見る。ユーザを探す。":    nil,
		"「ユーザー」と書く。ユーザを見る。ユーザを探す。":    nil,
	} {
		e := styleEngine(t, rule.Style{Spelling: true})
		if got := spellingFindings(t, e, source); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", source, got, want)
		}
	}
}

func TestRuleDecidesTheSpelling(t *testing.T) {
	const source = "ユーザを見る。ユーザを探す。ユーザ様へ。ユーザーを消す。"
	a, err := analyzer()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		match, replace string
		want           []string
	}{
		{"ユーザ", "ユーザー", slices.Repeat([]string{"fix ユーザ -> ユーザー"}, 3)},
		{"ユーザ様", "ユーザー様", []string{"fix ユーザ様 -> ユーザー様"}},
		{"利用者", "ユーザー名", nil},
	} {
		e, err := New(a, []rule.Rule{
			{ID: "style.spelling", Style: rule.Style{Spelling: true}},
			{ID: "term-user", Match: []string{tt.match}, Replace: []string{tt.replace}},
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := spellingFindings(t, e, source); !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, want %q", tt.match, got, tt.want)
		}
	}
}

func spellingFindings(t *testing.T, e *Engine, source string) (found []string) {
	t.Helper()
	var err error
	if e.Spellings, err = e.CountSpellings(source, true); err != nil {
		t.Fatal(err)
	}
	for _, f := range check(t, e, source) {
		found = append(found, fmt.Sprintf("%s %s -> %s", f.Action, f.Text, f.Suggestions[0]))
	}
	return found
}
