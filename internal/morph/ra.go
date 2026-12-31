package morph

import (
	"slices"
	"strings"
)

// DropsRa reports whether the verb that ends with token i is one such as 食べれる, which lacks the ら of 食べられる.
// The verb starts at start, and ら belongs at missing.
func (a *Analyzer) DropsRa(ts []Token, i int) (start, missing int, ok bool, err error) {
	verb, start, missing, err := a.verbBeforeReru(ts, i)
	if err != nil || !strings.Contains(verb.Conjugation, "一段") && !verb.IsKuru() || isPotential(verb) || slices.Contains(stativeVerbs, verb.Lemma) {
		return 0, 0, false, err
	}
	godan, err := a.alsoGodan(verb)
	return start, missing, !godan, err
}

// UniDic takes 食べれる as one word, as 食べ and れる, or as the form of 食べる in 食べれば.
func (a *Analyzer) verbBeforeReru(ts []Token, i int) (verb Token, start, missing int, err error) {
	t := ts[i]
	stem, reru := strings.CutSuffix(t.Base, "れる")
	switch {
	case t.Class != Verb:
	case reru && stem == "":
		if i > 0 && ts[i-1].End == t.Start && ts[i-1].Surface+"る" == ts[i-1].Base {
			return ts[i-1], ts[i-1].Start, t.Start, nil
		}
	case reru:
		found, err := a.Analyze(stem + "る")
		if err == nil && len(found) == 1 && found[0].Lemma == t.Lemma && readsAsPotential(t, found[0]) {
			return found[0], t.Start, t.Start + len(stem), nil
		}
		return Token{}, 0, 0, err
	case t.Form == "仮定形-一般" && i+1 < len(ts) && !ts[i+1].EndsSentence() && !slices.Contains([]string{"ば", "ど", "ども"}, ts[i+1].Surface):
		return t, t.Start, t.End - len("れ"), nil
	}
	return Token{}, 0, 0, nil
}

// UniDic also lists 忘る, an old spelling of 忘れる, which its reading tells from a verb of its own.
func readsAsPotential(t, verb Token) bool {
	return verb.IsKuru() || strings.TrimSuffix(verb.Reading, "ル")+"レル" == t.Reading
}

func isPotential(verb Token) bool {
	return !strings.HasSuffix(verb.Lemma, "る") || strings.HasSuffix(verb.Base, "れる") && !strings.HasSuffix(verb.Lemma, "れる")
}

// UniDic also lists 寝る as a rare spelling of 静まる, unlike 居る, which is the headword of both いる and おる.
func (a *Analyzer) alsoGodan(verb Token) (bool, error) {
	ts, err := a.Analyze(withoutLast(verb.Base) + "らない")
	if err != nil || len(ts) != 2 || !isGodan(ts[0]) || ts[0].Base != verb.Base {
		return false, err
	}
	return ts[0].Reading == verb.Reading || ts[0].Lemma == ts[0].Base, nil
}
