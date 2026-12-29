package engine

import (
	"slices"
	"strings"
	"testing"

	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

func styleEngine(t *testing.T, s rule.Style) *Engine {
	t.Helper()
	a, err := morph.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	e, err := New(a, []rule.Rule{{ID: "style", Style: s}})
	if err != nil {
		t.Fatal(err)
	}
	return e
}

func texts(found []Finding) (texts []string) {
	for _, f := range found {
		texts = append(texts, f.Text)
	}
	return texts
}

func TestToneOfSentence(t *testing.T) {
	polite, plain := styleEngine(t, rule.Style{Tone: rule.Polite}), styleEngine(t, rule.Style{Tone: rule.Plain})
	for _, tt := range []struct {
		tone      rule.Tone
		sentences string
	}{
		{rule.Polite, "使います。 使いました。 使いません。 使いませんでした。 使いましょう。 便利です。 便利でした。 便利でしょう。 使ってください。 ご確認下さい。 使えますか。 使えますよ。 使います(必ず確かめる)。 使います（例を見る）。"},
		{rule.Plain, "使う。 使った。 使わない。 使わなかった。 使おう。 便利だ。 便利だった。 便利だろう。 便利である。 速い。 速かった。 使えるか。 使うべきだ。 使う(例を見てください)。"},
		{"", "使用。 次のとおり。 使うこと。 使って。 しまった！ 使うか？ 「使う」。 (使う)。 `run`。 It works。"},
	} {
		for _, s := range strings.Fields(tt.sentences) {
			if got := len(check(t, polite, s)) > 0; got != (tt.tone == rule.Plain) {
				t.Errorf("%s: flagged as plain: %v", s, got)
			}
			if got := len(check(t, plain, s)) > 0; got != (tt.tone == rule.Polite) {
				t.Errorf("%s: flagged as polite: %v", s, got)
			}
		}
	}
}

func TestToneFollowsTheDocument(t *testing.T) {
	e := styleEngine(t, rule.Style{Tone: rule.Auto})
	for source, want := range map[string][]string{
		"使います。直します。確かめる。":                                              {"確かめる。"},
		"使う。直す。\n\n確かめます。":                                             {"確かめます。"},
		"使う。確かめます。":                                                    {"確かめます。"},
		"使います。\n\n- 直す。\n1. 直す。\n\n   続ける。\n\n> 直す。":                   nil,
		"使います。\n\n# 直す。\n\n| 直す。 |\n|---|\n\n前置き\na|b\n---|---\nx|直す。": nil,
		"使います。\n\n確かめる。\n====\n\n確かめる。\n---\n":                         nil,
		"使います。\n・直す。\n":                                                nil,
		"使います。\n\n`cat x | grep y` を直す。":                               {"`cat x | grep y` を直す。"},
		"使います。\n\na|b\n---|---\nx|直す。\n\n確かめる。":                        {"確かめる。"},
		"使います。直します。（例を見る。確かめる。）次に進む。":                                  {"）次に進む。"},
		"使います（例を見る。）。直します。確かめる。":                                       {"確かめる。"},
		"使います。\n\n<p>直す。</p>\n\n・直す。":                                  nil,
	} {
		if got := texts(check(t, e, source)); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", source, got, want)
		}
	}
}

func TestPlainTextLists(t *testing.T) {
	e := styleEngine(t, rule.Style{Tone: rule.Polite, MaxSentenceLength: 10})
	for _, source := range []string{"- 直す。", "1. 直す。", "・直す。", "- 一二三四の\n- 五六七八の\n- 九十です。"} {
		found, err := e.Check(source, false)
		if err != nil || len(found) > 0 {
			t.Errorf("%q: got %q, %v", source, texts(found), err)
		}
	}
}

func TestSentenceLength(t *testing.T) {
	e := styleEngine(t, rule.Style{MaxSentenceLength: 10})
	for source, want := range map[string][]string{
		"一二三四五六七八で。":                         nil,
		"短い。一二三四五六七八九で。短い。":                  {"一二三四五六七八九で。"},
		"- 一二三四五\n  六七八九で。":                  {"一二三四五\n  六七八九で。"},
		"`a very long command` を使う。":         nil,
		"[手順](https://example.com/long)を見る。": nil,
		"「一二三四五六七八九十」と書く。":                   nil,
		"It is a very long sentence。":        nil,
		"一二三四五六七八九十のとおり":                     nil,
		"一二三四五の  \n六七八九で。":                   nil,
		"一二三四五の\\\n六七八九で。":                   nil,
		"一二三四五の<br>六七八九で。":                   nil,
	} {
		if got := texts(check(t, e, source)); !slices.Equal(got, want) {
			t.Errorf("%q: got %q, want %q", source, got, want)
		}
	}
}
