package engine

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/kiki-ki/katanuki/internal/rule"
)

func styleEngine(t *testing.T, s rule.Style) *Engine {
	t.Helper()
	a, err := analyzer()
	if err != nil {
		t.Fatal(err)
	}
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
		{rule.Polite, "使います。 使いました。 使いません。 使いませんでした。 使いましょう。 便利です。 便利でした。 便利でしょう。 使います（詳しくは見る（例））。 使ってください。 ご確認下さい。 使えますか。 使えますよ。 使います(必ず確かめる)。 使います（例を見る）。"},
		{rule.Plain, "使う。 使った。 使わない。 使わなかった。 使おう。 便利だ。 便利だった。 便利だろう。 便利である。 速い。 速かった。 使えるか。 使うべきだ。 利用しますと書く。 使う(例を見てください)。"},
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

func TestFullStopBeforeStraightQuote(t *testing.T) {
	for _, source := range []string{"使う。\"これも使う。", "（これを使う）。\"これも使う。", "使う！\"これも使う。"} {
		if found := check(t, styleEngine(t, rule.Style{MaxSentenceLength: 9}), source); len(found) != 0 {
			t.Errorf("%s: got %+v, want two short sentences", source, found)
		}
	}
}

func TestToneFollowsTheDocument(t *testing.T) {
	e := styleEngine(t, rule.Style{Tone: rule.Auto})
	for source, want := range map[string][]string{
		"使います。直します。確かめる。": {"確かめる。"},
		"使う。直す。確かめます。":    {"確かめます。"},
		"使う。確かめます。":       {"確かめます。"},
	} {
		if got := texts(check(t, e, source)); !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", source, got, want)
		}
	}
}

func TestStyleOfLines(t *testing.T) {
	e := politeWithin20(t)
	for _, tt := range []struct{ name, line string }{
		{"20 characters", "一二三四五六七八九十一二三四五六七八で。"},
		{"21 characters", "⟦一二三四五六七八九十一二三四五六七八九で。⟧短いです。"},
		{"leading space is not counted", "　一二三四五六七八九十一二三四五六七八で。　一二三四五六七八九十一二三四五六七八で。"},
		{"a symbol of a list is not counted", "・一二三四五六七八九十一二三四五六七八で。"},
		{"code counts as one", "`a very long command to run` を使います。"},
		{"a quotation counts as one", "「一二三四五六七八九十一二三四五六七八九十一二三四五六七八九十」と書きます。"},
		{"a link target is not counted", "[手順](https://example.com/a/very/long/path)を見ます。"},
		{"no Japanese", "It is a very long sentence。"},
		{"no end mark", "一二三四五六七八九十一二三四五六七八九十のとおり"},
		{"a URL ends at 。", "https://example.com/a。⟦次を見る。⟧"},
		{"a URL takes the text attached to it", "https://example.com/aを見る。⟦次を見る。⟧"},
		{"a footnote mark", "使います。[^1]⟦確かめる。⟧"},
		{"a footnote", "[^1]: 例を見る。"},
		{"sentences in parentheses", "使います。（例を見る。確かめる。）⟦次に進む。⟧"},
		{"parentheses at the end", "使います（例を見る。）。⟦確かめる。⟧"},
		{"unclosed parentheses", "これは（閉じます。⟦確かめる。⟧"},
		{"a quotation at the start of parentheses", "使います。（「例」）"},
		{"parentheses do not split a sentence", "⟦一二三四五六七八九十（一二。三四五六七八）で。⟧"},
		{"half-width marks before a space", "一二三四五六七八九十で? 一二三四五六七八九十で! 次です。"},
		{"half-width marks before Japanese", "一二三四五六七八九十で?一二三四五六七八九十で!次です。"},
		{"a half-width mark before a bracket", "一二三四五六七八九十で?「はい」と一二三四五六七八九十です。"},
		{"a half-width mark in a name", "⟦Yahoo!ニュースを使う。⟧⟦Yahoo! ニュースを使う。⟧"},
		{"a half-width mark before a letter", "⟦一二三四五六七八九十一二三四五?abcで。⟧"},
		{"a heading after a byte order mark", "\ufeff# 直す。"},
		{"a sentence after a byte order mark", "\ufeff一二三四五六七八九十一二三四五六七八で。"},
	} {
		t.Run(tt.name, func(t *testing.T) { checkExpectedFindings(t, e, tt.line, true) })
	}
	t.Run("a plain text list after a byte order mark", func(t *testing.T) { checkExpectedFindings(t, e, "\ufeff- 直す。", false) })
}

func TestRepeatTari(t *testing.T) {
	e := styleEngine(t, rule.Style{RepeatTari: true})
	for _, line := range []string{
		"⟦本を読んだり書く。⟧",
		"⟦保存したり、共有することができます。⟧",
		"⟦本を読んだり，書く。⟧",
		"⟦無効だったり古い値を消す。⟧調べたりする。",
		"読んだり書いたりする。",
		"読んだり、書いたり、話したりする。",
		"調べたりする。調べたりします。",
		"通知したりもします。",
		"値を調べたりできます。",
		"値を調べたりいたします。",
		"起動時に割り当てたりなど、使い方はさまざまだ。",
		"「読んだり書く」と書く。",
		"一人たりとも欠けない。",
		"画像を回転したり。",
		"設定に入れたり（例もある）、自由に使う。",
	} {
		t.Run(line, func(t *testing.T) { checkExpectedFindings(t, e, line, true) })
	}
}

func TestStyleOfDocuments(t *testing.T) {
	e := politeWithin20(t)
	files, err := filepath.Glob("testdata/style/*")
	if err != nil || len(files) == 0 {
		t.Fatal("no documents", err)
	}
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			document, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			checkExpectedFindings(t, e, string(document), filepath.Ext(file) == ".md")
		})
	}
}

func politeWithin20(t *testing.T) *Engine {
	t.Helper()
	return styleEngine(t, rule.Style{Tone: rule.Polite, MaxSentenceLength: 20})
}

var expectedFinding = regexp.MustCompile(`(?s)⟦(.*?)⟧`)

func checkExpectedFindings(t *testing.T, e *Engine, document string, markdown bool) {
	t.Helper()
	var want []string
	for _, m := range expectedFinding.FindAllStringSubmatch(document, -1) {
		want = append(want, m[1])
	}
	found, err := e.Check(expectedFinding.ReplaceAllString(document, "$1"), markdown)
	if err != nil {
		t.Fatal(err)
	}
	if got := texts(found); !slices.Equal(got, want) {
		t.Errorf("got %q, want %q", got, want)
	}
}
