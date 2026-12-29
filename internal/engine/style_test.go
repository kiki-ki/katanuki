package engine

import (
	"os"
	"path/filepath"
	"regexp"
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

func TestStyleOfDocuments(t *testing.T) {
	e := styleEngine(t, rule.Style{Tone: rule.Polite, MaxSentenceLength: 20})
	files, err := filepath.Glob("testdata/style/*")
	if err != nil || len(files) == 0 {
		t.Fatal("no documents", err)
	}
	marked := regexp.MustCompile(`(?s)⟦(.*?)⟧`)
	for _, file := range files {
		t.Run(filepath.Base(file), func(t *testing.T) {
			b, err := os.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}
			var want []string
			for _, m := range marked.FindAllStringSubmatch(string(b), -1) {
				want = append(want, m[1])
			}
			source := marked.ReplaceAllString(string(b), "$1")
			found, err := e.Check(source, filepath.Ext(file) == ".md")
			if got := texts(found); err != nil || !slices.Equal(got, want) {
				t.Errorf("got %q, want %q, %v", got, want, err)
			}
		})
	}
}
