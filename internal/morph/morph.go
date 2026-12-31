package morph

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	unidic "github.com/kiki-ki/mecab-dict-slim/unidic-lite-1.0.8"
	mecab "github.com/mattn/go-mecab-wasm2go"
)

type Class string

const (
	Verb        Class = "動詞"
	Adjective   Class = "形容詞"
	Auxiliary   Class = "助動詞"
	Particle    Class = "助詞"
	Conjunction Class = "接続詞"
	Adverb      Class = "副詞"
	Adnominal   Class = "連体詞"
	Pronoun     Class = "代名詞"
	Suffix      Class = "接尾辞"
)

type Form string

const (
	Continuative   Form = "連用形-一般"
	ContinuativeNi Form = "連用形-ニ"
	Volitional     Form = "意志推量形"
)

type Token struct {
	Surface, Base, Lemma, Reading string
	Class                         Class
	Form                          Form
	Conjugation                   string
	sub, detail                   string
	Start, End                    int
	GuessedStart                  bool
}

func (t Token) Inflects() bool {
	return t.Class == Verb || t.InflectsAsAdjective()
}

func (t Token) InflectsAsAdjective() bool {
	return t.Class == Adjective || t.Class == Auxiliary && t.Base == "ない"
}

func (t Token) IsNoun() bool {
	return t.Class == "名詞" || t.Class == "形状詞" || t.Class == Suffix && (t.sub == "名詞的" || t.sub == "形状詞的")
}

func (t Token) IsNumeral() bool { return t.sub == "数詞" }

func (t Token) IsCounter() bool { return t.detail == "助数詞" }

func (t Token) MayBeCounter() bool { return strings.HasPrefix(t.detail, "助数詞") }

func (t Token) IsProperNoun() bool { return t.sub == "固有名詞" }

func (t Token) IsConjunctiveParticle() bool { return t.sub == "接続助詞" }

func (t Token) IsAuxiliaryStem() bool { return t.sub == "助動詞語幹" }

func (t Token) IsKuru() bool { return t.Conjugation == "カ行変格" }

func (t Token) IsFormalNoun() bool {
	return t.sub == "助動詞語幹" || t.IsNoun() && slices.Contains([]string{
		"こと", "事", "とき", "時", "ため", "為", "わけ", "ところ", "所", "もの", "物", "はず", "筈", "まま", "儘",
		"うえ", "うち", "ほう", "とおり", "たび", "かわり", "つもり", "かぎり", "限り",
	}, t.Surface)
}

func (t Token) TakesSuru() bool {
	return t.IsActionNoun() && !t.madeFromVerb()
}

func (t Token) IsActionNoun() bool { return strings.HasPrefix(t.detail, "サ変") }

func (t Token) madeFromVerb() bool {
	last, _ := utf8.DecodeLastRuneInString(t.Surface)
	return unicode.Is(unicode.Hiragana, last)
}

func (t Token) IsAdverbial() bool { return t.detail == "副詞可能" }

func (t Token) IsPrefix() bool { return t.Class == "接頭辞" }

func (t Token) EndsClause() bool {
	return strings.HasPrefix(string(t.Form), "終止形") || strings.HasPrefix(string(t.Form), "連体形")
}

func (t Token) IsPolite() bool {
	return t.Class == Auxiliary && (t.Base == "です" || t.Base == "ます") || t.Surface == "ください" || t.Surface == "下さい"
}

func (t Token) EndsSentence() bool {
	return t.Class == "補助記号" || t.Class == "記号" || t.Class == "空白" || t.sub == "終助詞"
}

// UniDic calls words such as れる, てる and っぽい auxiliaries and suffixes, though they inflect as verbs and adjectives.
func inflectingClass(t Token) Class {
	switch {
	case t.Class == Auxiliary && (isIchidan(t) || isGodan(t)), t.sub == "動詞的":
		return Verb
	case t.sub == "形容詞的":
		return Adjective
	}
	return t.Class
}

// The dictionary writes the origin of a loanword after a hyphen, as in ドラマ-drama.
func IsLoanword(lemma string) bool { return strings.Contains(lemma, "-") }

type Analyzer struct{ tagger mecab.MeCab }

func New() (a *Analyzer, err error) {
	// The engine panics when it cannot reserve address space, about 8 GB, as under ulimit -v.
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("cannot start MeCab: %v", r)
		}
	}()
	tagger, err := mecab.NewFS(unidic.FS, nil)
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
		var f [unidic.NumFeatures]string
		for i := range f {
			f[i], feature, _ = strings.Cut(feature, ",")
		}
		t := Token{
			Surface: surface, Class: Class(f[unidic.POS1]), sub: f[unidic.POS2], detail: f[unidic.POS3],
			Conjugation: f[unidic.CType], Form: Form(f[unidic.CForm]), Lemma: f[unidic.Lemma], Base: f[unidic.OrthBase],
			Reading: f[unidic.PronBase],
		}
		if t.Base == "*" || t.Base == "" {
			t.Base, t.Lemma = surface, surface
		}
		t.Class = inflectingClass(t)
		stem, zuru := strings.CutSuffix(t.Base, "ずる")
		switch {
		case t.Conjugation == "文語サ行変格" && t.Base == "す":
			t.Conjugation, t.Base = "サ行変格", "する"
		case zuru && t.Conjugation == "サ行変格" && surface == stem+"じ":
			t.Conjugation, t.Base = "上一段-ザ行", stem+"じる"
		case t.Class == Adnominal && surface == "ある" && len(tokens) > 0 && tokens[len(tokens)-1].Surface == "で":
			t.Class, t.Conjugation, t.Form, t.Lemma = Verb, "五段-ラ行", "終止形-一般", "有る"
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
