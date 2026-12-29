package engine

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const (
	longVowel = 'ー'

	// Shorter ones also turn up by chance, as ビル does in デビル and キー does in ウィスキー.
	shortestSafeWord = 3
)

func isKatakana(r rune) bool { return unicode.Is(unicode.Katakana, r) || r == longVowel }

func spelling(word string) string {
	return strings.Map(func(r rune) rune {
		if r == longVowel || r == '・' {
			return -1
		}
		return r
	}, word)
}

func changesOnlySpelling(r rule.Rule, wording string) bool {
	return len(r.Replace) == 1 && spelling(wording) == spelling(r.Replace[0])
}

// The dictionary reads a compound that it does not know, such as クラウドスケジューラ, as one word.
func (e *Engine) appendCompounds(found []Finding, source string, b doc.Block, ts []morph.Token) (_ []Finding, err error) {
	for _, p := range e.patterns {
		if p.spelling == "" {
			continue
		}
		for i, t := range ts {
			before, ok := strings.CutSuffix(t.Surface, p.spelling)
			if !ok || before == "" || t.IsKnown() {
				continue
			}
			head, word := t, t
			head.Surface, head.End = before, t.Start+len(before)
			word.Surface, word.Base, word.Start = p.spelling, p.spelling, head.End
			around := slices.Concat(ts[:i], []morph.Token{head, word}, ts[i+1:])
			if m, ok := p.match(around, i+1); ok {
				if found, err = e.appendFinding(found, source, b, around, m); err != nil {
					return nil, err
				}
			}
		}
	}
	return found, nil
}

func spellingRisk(text string, start, end int) string {
	before := text[:start]
	before = before[len(strings.TrimRightFunc(before, isKatakana)):]
	isShort := func(s string) bool { return utf8.RuneCountInString(s) < shortestSafeWord }
	if before != "" && (isShort(before) || isShort(text[start:end])) {
		return partOfPreceding
	}
	if next, _ := utf8.DecodeRuneInString(text[end:]); isKatakana(next) {
		return partOfFollowing
	}
	return ""
}
