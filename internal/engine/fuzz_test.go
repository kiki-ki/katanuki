package engine

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/rule"
)

func FuzzCheck(f *testing.F) {
	files, err := filepath.Glob("testdata/style/*")
	if err != nil || len(files) == 0 {
		f.Fatal("no seeds", err)
	}
	for _, file := range files {
		document, err := os.ReadFile(file)
		if err != nil {
			f.Fatal(err)
		}
		f.Add(string(document), filepath.Ext(file) == ".md")
	}
	for _, source := range []string{
		"メモ「",
		"各`Node`ごとに設定する。「引用」と`code`がある。",
		"調査を行えば、[原因](a.md)を**特定する**ことができます。",
		"- [ ] サーバの**利用**が可能です\n  続き。\n\n| a | b |\n|---|---|\n| 確認する | ユーザを見る |\n",
		"1. 読んだり書く。\n2. 見て下さい。\n\n> 引用で確認を行う。\n> 2 行目\n",
		"---\ntitle: x\n---\n本文です。本文だ。<br>ユーザ、ユーザー、ユーザー。\n\n[^1]: APIを使う。API を使う。\n",
		"`確認する\n場合`と<code>確認する</code>の場合。\n<div>\n<pre>\n確認する。\n</pre>\n</div>\n",
		"{{< note >}}\nhttps://{{host}}/a を確認する。{% raw %}「{{< x \"」\" >}}」\n{{< /note >}}\n",
		"･ｻｰﾊﾞの**ﾃﾞ**ｰﾀを､｢ﾌｧｲﾙ『ｱ』｣とhttps://example.com/a｡カﾞ、(ﾟДﾟ)。\n",
		"ﾃﾞｰﾀ､｢』｣と｢「｣を確認する。\n",
		"[確認する][]と[![図](a.png) API を確認する](b.md \"題\")。\n\n[確認する]: c.md\n",
	} {
		f.Add(source, true)
		f.Add(source, false)
	}
	a, err := analyzer()
	if err != nil {
		f.Fatal(err)
	}
	config, err := rule.Load("../compare")
	if err != nil {
		f.Fatal(err)
	}
	e, err := New(a, config.Rules)
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, source string, markdown bool) {
		if !utf8.ValidString(source) {
			t.Skip()
		}
		spellings, err := e.CountSpellings(source, markdown)
		if err != nil {
			t.Fatal(err)
		}
		e.Spellings = spellings
		const passes = 10
		for range passes {
			found, err := e.Check(source, markdown)
			if err != nil {
				t.Fatal(err)
			}
			checkRanges(t, source, found)
			fixed, applied := Apply(source, found)
			if before, after := mentioned(source, markdown), mentioned(fixed, markdown); !slices.Equal(before, after) && (!widensQuotation(applied) || !containsInOrder(after, before)) {
				t.Fatalf("%q: %q becomes %q", source, before, after)
			}
			if len(applied) == 0 {
				return
			}
			if !utf8.ValidString(fixed) {
				t.Fatalf("%q becomes %q, which is not valid UTF-8", source, fixed)
			}
			source = fixed
		}
		t.Errorf("still not settled after %d passes: %q", passes, source)
	})
}

func widensQuotation(applied []Finding) bool {
	return slices.ContainsFunc(applied, func(f Finding) bool { return halfWidthQuote.MatchString(f.Text) })
}

func containsInOrder(texts, parts []string) bool {
	rest := strings.Join(texts, "\n")
	for _, part := range parts {
		_, after, found := strings.Cut(rest, part)
		if !found {
			return false
		}
		rest = after
	}
	return true
}

func mentioned(source string, markdown bool) (objects []string) {
	for _, b := range doc.Blocks(source, markdown) {
		for at := range b.Text {
			if strings.HasPrefix(b.Text[at:], doc.Object) {
				objects = append(objects, b.Restore(at, at+len(doc.Object)))
			}
		}
	}
	return objects
}

func checkRanges(t *testing.T, source string, found []Finding) {
	t.Helper()
	fixedTo := 0
	for _, f := range found {
		if f.Start < 0 || f.Start >= f.End || f.End > len(source) || f.Text != source[f.Start:f.End] {
			t.Fatalf("%q: %d to %d is not %q", source, f.Start, f.End, f.Text)
		}
		if f.Action != Fix {
			continue
		}
		if f.Start < fixedTo {
			t.Errorf("%q: the fix of %q overlaps the one before it", source, f.Text)
		}
		fixedTo = f.End
	}
}
