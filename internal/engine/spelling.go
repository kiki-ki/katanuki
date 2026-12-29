package engine

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const longVowel = "ー"

func isKatakana(r rune) bool { return unicode.Is(unicode.Katakana, r) || string(r) == longVowel }

func spelling(word string) string {
	return strings.NewReplacer(longVowel, "", "・", "").Replace(word)
}

func changesOnlySpelling(r rule.Rule, wording string) bool {
	return len(r.Replace) == 1 && spelling(wording) == spelling(r.Replace[0]) &&
		!strings.ContainsFunc(spelling(wording), func(c rune) bool { return !isKatakana(c) })
}

// The dictionary reads a compound that it does not know, such as クラウドスケジューラ, as one word.
func (e *Engine) splitCompounds(ts []morph.Token) ([]morph.Token, error) {
	for _, p := range e.patterns {
		if p.spelling == "" {
			continue
		}
		for i := 0; i < len(ts); i++ {
			parts, err := e.splitAt(ts[i], p.spelling)
			if err != nil {
				return nil, err
			}
			if parts != nil {
				ts = slices.Replace(ts, i, i+1, parts...)
				i += len(parts) - 1
			}
		}
	}
	return ts, nil
}

func (e *Engine) splitAt(t morph.Token, word string) ([]morph.Token, error) {
	before, after, found := strings.Cut(t.Surface, word)
	if !found || t.IsKnown() || before+after == "" || strings.HasPrefix(after, longVowel) {
		return nil, nil
	}
	head, err := e.knownWords(before, t.Start)
	if err != nil || head == nil && before != "" {
		return nil, err
	}
	start := t.Start + len(before)
	tail, err := e.knownWords(after, start+len(word))
	if err != nil || tail == nil && after != "" {
		return nil, err
	}
	middle := t
	middle.Surface, middle.Base, middle.Start, middle.End = word, word, start, start+len(word)
	return slices.Concat(head, []morph.Token{middle}, tail), nil
}

func (e *Engine) knownWords(text string, at int) ([]morph.Token, error) {
	ts, err := e.analyzer.Analyze(text)
	if err != nil || slices.ContainsFunc(ts, func(t morph.Token) bool { return !t.IsKnown() }) {
		return nil, err
	}
	for i := range ts {
		ts[i].Start, ts[i].End = ts[i].Start+at, ts[i].End+at
	}
	return ts, nil
}

func spellingRisk(ts []morph.Token, m match) string {
	first, last := ts[m.start], ts[m.end-1]
	if m.start > 0 {
		prev := ts[m.start-1]
		end, _ := utf8.DecodeLastRuneInString(prev.Surface)
		if prev.End == first.Start && isKatakana(end) && !prev.IsKnown() {
			return partOfPreceding
		}
	}
	if m.end < len(ts) {
		next := ts[m.end]
		start, _ := utf8.DecodeRuneInString(next.Surface)
		if next.Start == last.End && isKatakana(start) {
			return partOfFollowing
		}
	}
	return ""
}
