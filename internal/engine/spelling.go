package engine

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/rule"
)

const (
	longVowel = 'ー'

	// The dictionary may cut a shorter one out of an unrelated word, as it does with ブル in セレクタブル.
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
