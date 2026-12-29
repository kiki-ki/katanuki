package morph

import (
	"embed"
	"strings"

	mecab "github.com/mattn/go-mecab-wasm2go"
)

//go:embed ipadic
var dictionary embed.FS

type Token struct {
	Surface, POS, Sub, Type, Form, Base, Reading string
	Start, End                                   int
}

func (t Token) Inflects() bool {
	return t.POS == "動詞" || t.InflectsAsAdjective()
}

func (t Token) InflectsAsAdjective() bool {
	return t.POS == "形容詞" || t.POS == "助動詞" && t.Base == "ない"
}

func (t Token) IsKnown() bool { return t.Reading != "" }

func (t Token) IsNoun() bool { return t.POS == "名詞" }

func (t Token) IsPolite() bool {
	return t.POS == "助動詞" && (t.Base == "です" || t.Base == "ます") || t.Surface == "ください" || t.Surface == "下さい"
}

func (t Token) EndsSentence() bool {
	return t.POS == "記号" || t.POS == "助詞" && strings.Contains(t.Sub, "終助詞")
}

type Analyzer struct{ tagger mecab.MeCab }

func New() (*Analyzer, error) {
	tagger, err := mecab.NewFS(dictionary, map[string]string{"dicdir": "ipadic"})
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
		var f [9]string
		for i := range f {
			f[i], feature, _ = strings.Cut(feature, ",")
		}
		t := Token{Surface: surface, POS: f[0], Sub: f[1], Type: f[4], Form: f[5], Base: f[6], Reading: f[7]}
		if t.Base == "*" || t.Base == "" {
			t.Base = surface
		}
		if isDearu := t.POS == "助動詞" && t.Base == "ある"; isDearu {
			t.POS = "動詞"
		}
		t.Start = pos + strings.Index(text[pos:], surface)
		t.End = t.Start + len(surface)
		pos = t.End
		tokens = append(tokens, t)
	}
	return tokens, nil
}
