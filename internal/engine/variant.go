package engine

import (
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

// word is what the spellings of one word have in common.
type word struct {
	lemma, reading, conjugation string
	class                       morph.Class
}

type use struct {
	word
	counter bool
}

type tally struct {
	spelling, lemma string
	count           int
}

type Spellings map[use][]tally

func (s Spellings) add(u use, new tally) {
	at := slices.IndexFunc(s[u], func(t tally) bool { return t.spelling == new.spelling })
	if at < 0 {
		s[u] = append(s[u], new)
	} else {
		s[u][at].count += new.count
	}
}

func (s Spellings) Add(other Spellings) {
	for u, tallies := range other {
		for _, t := range tallies {
			s.add(u, t)
		}
	}
}

func (s Spellings) of(u use, spelling string) tally {
	for _, t := range s[u] {
		if t.spelling == spelling {
			return t
		}
	}
	return tally{}
}

func (s Spellings) most(u use) (most tally) {
	for i, t := range s[u] {
		for _, other := range s[u][:i] {
			if differentKanji(t.spelling, other.spelling) || morph.IsLoanword(t.lemma) && morph.IsLoanword(other.lemma) && t.lemma != other.lemma {
				return tally{}
			}
		}
		if t.count > most.count {
			most = t
		}
	}
	return most
}

func differentKanji(a, b string) bool {
	missing := func(from, in string) bool {
		return strings.ContainsFunc(from, func(r rune) bool { return isKanji(r) && !strings.ContainsRune(in, r) })
	}
	return missing(a, b) && missing(b, a)
}

func useAt(ts []morph.Token, i int) (u use, ok bool) {
	w, ok := wordAt(ts[i])
	mayCount := ts[i].MayBeCounter()
	return use{w, mayCount && i > 0 && ts[i-1].IsNumeral()}, ok
}

func wordAt(t morph.Token) (w word, ok bool) {
	if t.IsFormalNoun() || t.Inflects() && (t.Lemma == "無い" || !strings.ContainsFunc(t.Base, isKanji)) {
		return w, false
	}
	if t.Class == morph.Particle || t.Class == morph.Auxiliary || t.IsPrefix() || t.EndsSentence() || t.IsProperNoun() || t.IsNumeral() || t.IsKuru() {
		return w, false
	}
	if !strings.ContainsFunc(t.Base, func(r rune) bool { return !isKatakana(r) }) && (t.Reading == "" || morph.IsLoanword(t.Lemma)) {
		reading := t.Reading
		if reading == "" {
			reading = t.Base
		}
		return word{reading: strings.TrimSuffix(reading, string(longVowel))}, utf8.RuneCountInString(t.Base) >= shortestSpelling
	}
	return word{t.Lemma, t.Reading, t.Conjugation, t.Class}, t.Reading != ""
}

func (e *Engine) CountSpellings(source string, markdown bool) (Spellings, error) {
	s := Spellings{}
	for _, b := range doc.Blocks(source, markdown) {
		ts, err := e.analyze(widen(b.Text))
		if err != nil {
			return nil, err
		}
		for i, t := range ts {
			if u, ok := useAt(ts, i); ok {
				s.add(u, tally{t.Base, t.Lemma, 1})
			}
		}
	}
	return s, nil
}

func (e *Engine) spellingsInRules(rules []rule.Rule) (map[word]bool, error) {
	decided := map[word]bool{}
	for _, r := range rules {
		for i, wording := range slices.Concat(r.Candidates(), r.Match) {
			ts, err := e.analyzer.Analyze(wording)
			if err != nil {
				return nil, err
			}
			isReplacement := i < len(r.Candidates())
			for _, t := range ts {
				if w, ok := wordAt(t); ok && (isReplacement || len(ts) == 1) {
					decided[w] = true
				}
			}
		}
	}
	return decided, nil
}

func (e *Engine) checkSpellings(source string, b doc.Block, ts []morph.Token, inRules []Finding) (found []Finding) {
	for i, t := range ts {
		u, ok := useAt(ts, i)
		if !ok || len(e.Spellings[u]) < 2 || e.decided[u.word] || u.lemma != "" && insideKatakana(b.Text, t) {
			continue
		}
		most := e.Spellings.most(u)
		output, ok := respell(t, most.spelling)
		if !ok {
			continue
		}
		start, end := b.Source(t.Start, t.End)
		if slices.ContainsFunc(inRules, func(f Finding) bool { return start < f.End && f.Start < end }) {
			continue
		}
		f := Finding{Start: start, End: end, Text: source[start:end], Action: Suggest, Suggestions: []string{output}, Rule: *e.spelling}
		own := e.Spellings.of(u, t.Base)
		f.Message = fmt.Sprintf("%d of %d places use %s", most.count, most.count+own.count, rule.Quote(most.spelling))
		onlyLongVowel := strings.TrimSuffix(t.Surface, string(longVowel)) == strings.TrimSuffix(output, string(longVowel))
		if onlyLongVowel && own.count < most.count && morph.IsLoanword(own.lemma) == morph.IsLoanword(most.lemma) && f.Text == t.Surface && !b.IsReferenced(t.Start, t.End) && spellingRisk(b.Text, t.Start, t.End, output) == "" {
			f.Action = Fix
		}
		found = append(found, f)
	}
	return found
}

func insideKatakana(text string, t morph.Token) bool {
	last, _ := utf8.DecodeLastRuneInString(t.Surface)
	next, _ := utf8.DecodeRuneInString(text[t.End:])
	return isKatakana(last) && isKatakana(next)
}

func respell(t morph.Token, spelling string) (string, bool) {
	if spelling == "" || spelling == t.Base {
		return "", false
	}
	from, to := []rune(t.Base), []rune(spelling)
	for len(from) > 1 && len(to) > 1 && from[len(from)-1] == to[len(to)-1] {
		from, to = from[:len(from)-1], to[:len(to)-1]
	}
	ending, ok := strings.CutPrefix(t.Surface, string(from))
	return string(to) + ending, ok
}
