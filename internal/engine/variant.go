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
	lemma, reading, pos string
}

type tally struct {
	spelling, lemma string
	count           int
}

type Spellings map[word][]tally

func (s Spellings) add(w word, new tally) {
	at := slices.IndexFunc(s[w], func(t tally) bool { return t.spelling == new.spelling })
	if at < 0 {
		s[w] = append(s[w], new)
	} else {
		s[w][at].count += new.count
	}
}

func (s Spellings) Add(other Spellings) {
	for w, tallies := range other {
		for _, t := range tallies {
			s.add(w, t)
		}
	}
}

func (s Spellings) of(w word, spelling string) tally {
	for _, t := range s[w] {
		if t.spelling == spelling {
			return t
		}
	}
	return tally{}
}

func (s Spellings) most(w word) (most tally) {
	for i, t := range s[w] {
		for _, other := range s[w][:i] {
			if differentKanji(t.spelling, other.spelling) || isLoanword(t.lemma) && isLoanword(other.lemma) && t.lemma != other.lemma {
				return tally{}
			}
		}
		if t.count > most.count {
			most = t
		}
	}
	return most
}

// The dictionary writes the origin of a loanword after a hyphen, as in ドラマ-drama.
func isLoanword(lemma string) bool { return strings.Contains(lemma, "-") }

func differentKanji(a, b string) bool {
	missing := func(from, in string) bool {
		return strings.ContainsFunc(from, func(r rune) bool { return isKanji(r) && !strings.ContainsRune(in, r) })
	}
	return missing(a, b) && missing(b, a)
}

func wordAt(ts []morph.Token, i int) (w word, ok bool) {
	t := ts[i]
	if t.IsFormalNoun() || t.Inflects() && (t.Lemma == "無い" || !strings.ContainsFunc(t.Base, isKanji)) {
		return w, false
	}
	if t.POS == "助詞" || t.POS == "助動詞" || t.EndsSentence() || t.Sub == "固有名詞" || t.Sub == "数詞" || t.Type == "カ行変格" {
		return w, false
	}
	if !strings.ContainsFunc(t.Base, func(r rune) bool { return !isKatakana(r) }) && (t.Reading == "" || isLoanword(t.Lemma)) {
		reading := t.Reading
		if reading == "" {
			reading = t.Base
		}
		return word{reading: strings.TrimSuffix(reading, string(longVowel))}, utf8.RuneCountInString(t.Base) >= shortestSpelling
	}
	return word{t.Lemma, t.Reading, t.POS}, t.Reading != ""
}

func (e *Engine) CountSpellings(source string, markdown bool) (Spellings, error) {
	s := Spellings{}
	for _, b := range doc.Blocks(source, markdown) {
		ts, err := e.analyzer.Analyze(b.Text)
		if err != nil {
			return nil, err
		}
		for i, t := range ts {
			if w, ok := wordAt(ts, i); ok {
				s.add(w, tally{t.Base, t.Lemma, 1})
			}
		}
	}
	return s, nil
}

func (e *Engine) spellingsInRules(rules []rule.Rule) (map[word]bool, error) {
	decided := map[word]bool{}
	for _, r := range rules {
		inRule := Spellings{}
		for _, wording := range slices.Concat(r.Match, r.Replace) {
			ts, err := e.analyzer.Analyze(wording)
			if err != nil {
				return nil, err
			}
			for i, t := range ts {
				if w, ok := wordAt(ts, i); ok {
					inRule.add(w, tally{spelling: t.Base})
					decided[w] = decided[w] || len(ts) == 1 || len(inRule[w]) > 1
				}
			}
		}
	}
	return decided, nil
}

func (e *Engine) checkSpellings(source string, b doc.Block, ts []morph.Token, inRules []Finding) (found []Finding) {
	for i, t := range ts {
		w, ok := wordAt(ts, i)
		if !ok || len(e.Spellings[w]) < 2 || e.decided[w] || w.lemma != "" && insideKatakana(b.Text, t) {
			continue
		}
		most := e.Spellings.most(w)
		output, ok := respell(t, most.spelling)
		if !ok {
			continue
		}
		start, end := b.SourceOffsets[t.Start], b.SourceOffsets[t.End-1]+1
		if slices.ContainsFunc(inRules, func(f Finding) bool { return start < f.End && f.Start < end }) {
			continue
		}
		f := Finding{Start: start, End: end, Text: source[start:end], Action: Suggest, Suggestions: []string{output}, Rule: *e.spelling}
		own := e.Spellings.of(w, t.Base)
		f.Note = fmt.Sprintf("%d of %d places use %s", most.count, most.count+own.count, rule.Quote(most.spelling))
		onlyLongVowel := strings.TrimSuffix(t.Surface, string(longVowel)) == strings.TrimSuffix(output, string(longVowel))
		if onlyLongVowel && own.count < most.count && isLoanword(own.lemma) == isLoanword(most.lemma) && f.Text == t.Surface && !b.LinkTarget && spellingRisk(b.Text, t.Start, t.End, output) == "" {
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
