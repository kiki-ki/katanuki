package engine

import (
	"slices"

	"github.com/kiki-ki/katanuki/internal/morph"
)

// respellsInKana tells whether a rule only writes one word in kana, such as 下さる to くださる.
func (p *pattern) respellsInKana() bool {
	if len(p.from) != 1 || len(p.to) != 1 || p.from[0].kind != "" {
		return false
	}
	from, to := p.from[0].word, p.to[0].last
	return to.Start == 0 && from.Lemma == to.Lemma && kanji(from.Base) != "" && kanji(to.Base) == ""
}

// inKanjiUse tells whether ts[i] keeps the meaning that official documents write in kanji,
// as in 事に当たる and 本を下さい, unlike 作る事 and 見て下さい.
func inKanjiUse(ts []morph.Token, i int) bool {
	var helps func(prev morph.Token) bool
	switch ts[i].Lemma {
	case "事":
		helps = modifiesNoun
	case "下さる", "頂く", "頂ける":
		helps = takesHelper
	default:
		return false
	}
	return i == 0 || !helps(ts[i-1])
}

func modifiesNoun(t morph.Token) bool {
	return t.EndsClause() || t.POS == "連体詞" || t.Surface == "の"
}

func takesHelper(t morph.Token) bool {
	afterTe := t.Sub == "接続助詞" && slices.Contains([]string{"て", "で"}, t.Surface)
	return afterTe || t.POS == "動詞" || t.IsActionNoun() || t.Lemma == "御覧"
}
