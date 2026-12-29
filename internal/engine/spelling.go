package engine

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/rule"
)

const (
	longVowel = 'ー'
	separator = '・'

	// With a shorter word, ー often makes a different word, as in ビル and ビール.
	shortestSpelling = 3
)

func isKanji(r rune) bool { return unicode.Is(unicode.Han, r) }

func isKatakana(r rune) bool { return unicode.Is(unicode.Katakana, r) || r == longVowel }

func spelling(word string) string {
	return strings.NewReplacer(string(longVowel), "", string(separator), "").Replace(word)
}

func changesOnlySpelling(r rule.Rule, wording string) bool {
	letters := spelling(wording)
	return len(r.Replace) == 1 && letters == spelling(r.Replace[0]) &&
		min(utf8.RuneCountInString(wording), utf8.RuneCountInString(r.Replace[0])) >= shortestSpelling &&
		!strings.ContainsFunc(letters, func(c rune) bool { return !isKatakana(c) })
}

func spellingRisk(text string, start, end int, output string) string {
	mayJoinItems := strings.Count(text[start:end], string(separator)) != strings.Count(output, string(separator))
	before, _ := utf8.DecodeLastRuneInString(text[:start])
	after, _ := utf8.DecodeRuneInString(text[end:])
	switch {
	case mayJoinItems && before == separator:
		return partOfPreceding
	case mayJoinItems && after == separator || isKatakana(after):
		return partOfFollowing
	}
	return ""
}
