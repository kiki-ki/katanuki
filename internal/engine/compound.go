package engine

import (
	"cmp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const shortestPart = 3

func isLongPart(s string) bool { return utf8.RuneCountInString(s) >= shortestPart }

func katakanaWords(rules []rule.Rule) (words []string) {
	for _, r := range rules {
		for _, wording := range slices.Concat(r.Match, r.Candidates()) {
			for _, w := range strings.FieldsFunc(wording, func(c rune) bool { return !isKatakana(c) }) {
				if isLongPart(w) {
					words = append(words, w)
				}
			}
		}
	}
	slices.SortFunc(words, func(a, b string) int { return cmp.Or(cmp.Compare(len(b), len(a)), cmp.Compare(a, b)) })
	return slices.Compact(words)
}

func (e *Engine) splitCompounds(ts []morph.Token) ([]morph.Token, error) {
	for i, t := range slices.Backward(ts) {
		if t.Reading != "" || strings.ContainsFunc(t.Surface, func(r rune) bool { return !isKatakana(r) }) {
			continue
		}
		parts, err := e.splitAtRuleWord(t.Surface)
		if err != nil {
			return nil, err
		}
		if parts == nil {
			continue
		}
		start := t.Start
		for k := range parts {
			parts[k].Start, parts[k].End = start, start+len(parts[k].Surface)
			parts[k].GuessedStart = k > 0
			start = parts[k].End
		}
		ts = slices.Replace(ts, i, i+1, parts...)
	}
	return ts, nil
}

func (e *Engine) splitAtRuleWord(text string) ([]morph.Token, error) {
	for _, w := range e.katakana {
		before, after, ok := strings.Cut(text, w)
		if !ok {
			continue
		}
		left, err := e.readPart(before)
		if err != nil {
			return nil, err
		}
		right, err := e.readPart(after)
		if err != nil {
			return nil, err
		}
		if before != "" && (left == nil || !isLongPart(left[len(left)-1].Surface)) ||
			after != "" && (right == nil || !isLongPart(right[0].Surface)) {
			continue
		}
		word, err := e.analyzer.Analyze(w)
		return slices.Concat(left, word, right), err
	}
	return nil, nil
}

func (e *Engine) readPart(text string) ([]morph.Token, error) {
	if !isLongPart(text) {
		return nil, nil
	}
	ts, err := e.analyzer.Analyze(text)
	if err != nil || !slices.ContainsFunc(ts, func(t morph.Token) bool { return t.Reading == "" || !t.IsNoun() }) {
		return ts, err
	}
	return e.splitAtRuleWord(text)
}
