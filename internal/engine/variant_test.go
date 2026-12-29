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
		"画面で見る。表を見る。試してみる。読んでみる。":     nil,
		"画面で見る。表を見る。図をみる。":            {"suggest みる -> 見る"},
		"時間が過ぎる。食べすぎる。飲みすぎる。":         nil,
		"例を挙げる。例を挙げる。値を上げる。声をあげる。":    nil,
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
	const source = "ユーザを見る。ユーザを探す。ユーザーを消す。"
	a, err := analyzer()
	if err != nil {
		t.Fatal(err)
	}
	e, err := New(a, []rule.Rule{
		{ID: "style.spelling", Style: rule.Style{Spelling: true}},
		{ID: "term-user", Match: []string{"ユーザ"}, Replace: []string{"ユーザー"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got, want := spellingFindings(t, e, source), slices.Repeat([]string{"fix ユーザ -> ユーザー"}, 2); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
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
