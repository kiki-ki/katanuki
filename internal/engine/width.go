package engine

import (
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/rule"
)

// A mark such as ﾞ may follow a full-width kana, which it then joins.
var halfWidth = regexp.MustCompile(`[ぁ-ヶ][ﾞﾟ][｡-ﾟ]*|[｡-ﾟ]+`)

const separateMarks = "゛゜"

func widen(s string) string {
	return strings.NewReplacer("\u3099", "゛", "\u309A", "゜").Replace(norm.NFKC.String(s))
}

func checkWidth(source string, blocks []doc.Block, r rule.Rule, taken []Finding) (found []Finding) {
	for _, b := range blocks {
		for _, at := range halfWidth.FindAllStringIndex(b.Text, -1) {
			start, end := b.Source(at[0], at[1])
			if overlapsFix(taken, start, end) {
				continue
			}
			f := Finding{Start: start, End: end, Text: source[start:end], Action: Suggest, Suggestions: []string{widen(b.Text[at[0]:at[1]])}, Rule: r}
			switch {
			case f.Text != b.Text[at[0]:at[1]]:
				f.Reason = interrupted
			case b.IsReferenced(at[0], at[1]):
				f.Reason = linkMayBreak
			case strings.ContainsAny(f.Suggestions[0], separateMarks):
				f.Reason = "a voicing mark has no kana to join"
			default:
				f.Action = Fix
			}
			found = append(found, f)
		}
	}
	return found
}
