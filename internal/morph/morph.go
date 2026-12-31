package morph

import (
	"embed"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	mecab "github.com/mattn/go-mecab-wasm2go"

	"github.com/kiki-ki/katanuki/internal/morph/column"
)

//go:embed unidic
var dictionary embed.FS

type Token struct {
	Surface, POS, Sub, Detail, Type, Form, Lemma, Base, Reading string
	Start, End                                                  int
}

func (t Token) Inflects() bool {
	return t.POS == "動詞" || t.InflectsAsAdjective()
}

func (t Token) InflectsAsAdjective() bool {
	return t.POS == "形容詞" || t.POS == "助動詞" && t.Base == "ない"
}

func (t Token) IsNoun() bool {
	return t.POS == "名詞" || t.POS == "形状詞" || t.POS == "接尾辞" && (t.Sub == "名詞的" || t.Sub == "形状詞的")
}

func (t Token) IsNumber() bool {
	return t.Sub == "数詞" && t.Lemma != "幾"
}

func (t Token) IsFormalNoun() bool {
	return t.Sub == "助動詞語幹" || t.IsNoun() && slices.Contains([]string{
		"こと", "事", "とき", "時", "ため", "為", "わけ", "ところ", "所", "もの", "物", "はず", "筈", "まま", "儘",
		"うえ", "うち", "ほう", "とおり", "たび", "かわり", "つもり", "かぎり", "限り",
	}, t.Surface)
}

func (t Token) TakesSuru() bool {
	return t.IsActionNoun() && !t.madeFromVerb()
}

func (t Token) IsActionNoun() bool { return strings.HasPrefix(t.Detail, "サ変") }

func (t Token) madeFromVerb() bool {
	last, _ := utf8.DecodeLastRuneInString(t.Surface)
	return unicode.Is(unicode.Hiragana, last)
}

func (t Token) IsAdverbial() bool { return t.Detail == "副詞可能" }

func (t Token) IsPrefix() bool { return t.POS == "接頭辞" }

func (t Token) EndsClause() bool {
	return strings.HasPrefix(t.Form, "終止形") || strings.HasPrefix(t.Form, "連体形")
}

func (t Token) IsPolite() bool {
	return t.POS == "助動詞" && (t.Base == "です" || t.Base == "ます") || t.Surface == "ください" || t.Surface == "下さい"
}

func (t Token) EndsSentence() bool {
	return t.POS == "補助記号" || t.POS == "記号" || t.POS == "空白" || t.Sub == "終助詞"
}

// UniDic calls words such as れる, てる and っぽい auxiliaries and suffixes, though they inflect as verbs and adjectives.
func inflectingClass(t Token) string {
	switch {
	case t.POS == "助動詞" && (t.Type == "助動詞-レル" || strings.HasPrefix(t.Type, "五段") || strings.Contains(t.Type, "一段")), t.Sub == "動詞的":
		return "動詞"
	case t.Sub == "形容詞的":
		return "形容詞"
	}
	return t.POS
}

type Analyzer struct{ tagger mecab.MeCab }

func New() (a *Analyzer, err error) {
	// The engine panics when it cannot reserve address space, about 8 GB, as under ulimit -v.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("cannot start MeCab: %v", r)
		}
	}()
	tagger, err := mecab.NewFS(dictionary, map[string]string{"dicdir": "unidic"})
	if err != nil {
		return nil, err
	}
	return &Analyzer{tagger}, nil
}

func (a *Analyzer) Close() { a.tagger.Destroy() }

func (a *Analyzer) Analyze(text string) ([]Token, error) {
	out, err := a.tagger.Parse(text)
	if err != nil {
		return nil, err
	}
	tokens := make([]Token, 0, strings.Count(out, "\n"))
	pos := 0
	for line := range strings.SplitSeq(out, "\n") {
		surface, feature, ok := strings.Cut(line, "\t")
		if !ok {
			continue
		}
		var f [column.Count]string
		for i := range f {
			f[i], feature, _ = strings.Cut(feature, ",")
		}
		t := Token{
			Surface: surface, POS: f[column.POS], Sub: f[column.Sub], Detail: f[column.Detail],
			Type: f[column.Type], Form: f[column.Form], Lemma: f[column.Lemma], Base: f[column.Base],
			Reading: f[column.Reading],
		}
		if t.Base == "*" || t.Base == "" {
			t.Base, t.Lemma = surface, surface
		}
		t.POS = inflectingClass(t)
		stem, zuru := strings.CutSuffix(t.Base, "ずる")
		switch {
		case t.Type == "文語サ行変格" && t.Base == "す":
			t.Type, t.Base = "サ行変格", "する"
		case zuru && t.Type == "サ行変格" && surface == stem+"じ":
			t.Type, t.Base = "上一段-ザ行", stem+"じる"
		case t.POS == "連体詞" && surface == "ある" && len(tokens) > 0 && tokens[len(tokens)-1].Surface == "で":
			t.POS, t.Type, t.Form, t.Lemma = "動詞", "五段-ラ行", "終止形-一般", "有る"
		}
		t.Start = pos + strings.Index(text[pos:], surface)
		t.End = t.Start + len(surface)
		pos = t.End
		// An unknown word can join the end of a sentence to the marks after it, as in 。".
		if at := strings.IndexAny(surface, "。！？"); at >= 0 && at+len("。") < len(surface) {
			stop := t
			stop.Surface, t.Surface = surface[:at+len("。")], surface[at+len("。"):]
			stop.End = t.Start + len(stop.Surface)
			t.Start = stop.End
			tokens = append(tokens, stop)
		}
		tokens = append(tokens, t)
	}
	return joinPhrases(text, tokens), nil
}
