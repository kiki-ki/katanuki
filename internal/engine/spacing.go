package engine

import (
	"regexp"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/rule"
)

var (
	run       = regexp.MustCompile(`[!-~]+`)
	latinWord = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9.&_+#-]*[A-Za-z0-9+#]$`)
)

type gap struct {
	start, end    int
	before, after string
	spacing       rule.Spacing
}

func newGap(prose string, start, end int) (g gap, ok bool) {
	before, first := utf8.DecodeLastRuneInString(prose[:start])
	after, last := utf8.DecodeRuneInString(prose[end:])
	g = gap{start - first, end + last, string(before), string(after), rule.Never}
	if start < end {
		g.spacing = rule.Always
	}
	return g, isJapanese(before) || isJapanese(after)
}

func isJapanese(r rune) bool {
	return unicode.In(r, unicode.Hiragana, unicode.Katakana, unicode.Han) || r == longVowel
}

func gaps(b doc.Block) (found []gap) {
	for start, prose := range b.UnlinkedText() {
		add := func(from, to int) {
			if g, ok := newGap(prose, from, to); ok {
				g.start, g.end = start+g.start, start+g.end
				found = append(found, g)
			}
		}
		for _, at := range run.FindAllStringIndex(prose, -1) {
			if !latinWord.MatchString(prose[at[0]:at[1]]) {
				continue
			}
			add(len(strings.TrimSuffix(prose[:at[0]], " ")), at[0])
			add(at[1], len(prose)-len(strings.TrimPrefix(prose[at[1]:], " ")))
		}
	}
	return found
}

func checkSpacing(source string, gaps []gap, r rule.Rule, taken []Finding) (found []Finding) {
	want := r.Style.Spacing
	if want == rule.AutoSpacing {
		always := 0
		for _, g := range gaps {
			if g.spacing == rule.Always {
				always++
			}
		}
		want = rule.Never
		if 2*always > len(gaps) {
			want = rule.Always
		}
	}
	space := ""
	if want == rule.Always {
		space = " "
	}
	for _, g := range gaps {
		overlaps := func(f Finding) bool { return f.Action == Fix && f.Start < g.end && f.End > g.start }
		if g.spacing == want || slices.ContainsFunc(taken, overlaps) || slices.ContainsFunc(found, overlaps) {
			continue
		}
		found = append(found, Finding{
			Start: g.start, End: g.end, Text: source[g.start:g.end],
			Action: Fix, Suggestions: []string{g.before + space + g.after}, Rule: r,
		})
	}
	return found
}
