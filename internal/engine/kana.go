package engine

import (
	"slices"

	"github.com/kiki-ki/katanuki/internal/morph"
)

func (p *pattern) respellsInKana() bool {
	if len(p.from) != 1 || len(p.to) != 1 || p.from[0].kind != "" {
		return false
	}
	from, to := p.from[0].word, p.to[0].last
	return to.Start == 0 && from.Reading == to.Reading && kanji(from.Base) != "" && kanji(to.Base) == ""
}

func mayWriteInKana(ts []morph.Token, i int) bool {
	switch ts[i].Lemma {
	case "事":
		return i > 0 && modifiesNoun(ts[i-1])
	case "下さる", "頂く", "頂ける":
		return i > 0 && takesAuxiliary(ts[i-1])
	case "欲しい":
		return i > 0 && isTe(ts[i-1])
	case "様":
		return ts[i].IsAuxiliaryStem()
	case "通り":
		return i > 0 && modifiesNoun(ts[i-1]) && (i+1 == len(ts) || !marksStreet(ts[i+1]))
	}
	return true
}

func modifiesNoun(t morph.Token) bool {
	return t.EndsClause() || t.Class == morph.Adnominal || t.Surface == "の"
}

func takesAuxiliary(t morph.Token) bool {
	return isTe(t) || t.Class == morph.Verb || t.IsActionNoun() || t.Lemma == "御覧"
}

func isTe(t morph.Token) bool {
	return t.IsConjunctiveParticle() && slices.Contains([]string{"て", "で"}, t.Surface)
}

func marksStreet(next morph.Token) bool {
	return next.Class == morph.Particle && slices.Contains([]string{"は", "が", "を", "へ", "から", "まで"}, next.Surface)
}
