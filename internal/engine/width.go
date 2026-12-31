package engine

import (
	"regexp"
	"slices"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const (
	halfWidthKana           = `[･ｦ-ﾟ]`
	fullWidthKanaBeforeMark = `[ぁ-ヶ][ﾞﾟ]`
	unjoinedMarks           = "゛゜"

	inName = `[\p{L}\p{M}\p{N}･/\\_.~%=&?:@#+-]*`
)

var (
	halfWidth      = regexp.MustCompile(`[｡､]+|[｢｣]|(?:` + fullWidthKanaBeforeMark + `|` + halfWidthKana + `)` + halfWidthKana + `*`)
	halfWidthQuote = regexp.MustCompile(`｢[^｢｣]*｣`)
	pathOrAddress  = regexp.MustCompile(inName + `(?:[/\\_@]|\.[A-Za-z])` + inName)
	visibleMarks   = strings.NewReplacer("\u3099", "゛", "\u309A", "゜")
)

func widen(text string) string {
	return halfWidth.ReplaceAllStringFunc(text, func(s string) string { return visibleMarks.Replace(norm.NFKC.String(s)) })
}

func checkWidth(source string, blocks []doc.Block, r rule.Rule, taken []Finding) (found []Finding) {
	for _, b := range blocks {
		if !halfWidth.MatchString(b.Text) {
			continue
		}
		report := func(start, end int, replace func(string) string, reason string) {
			f := Finding{Action: Suggest, Rule: r}
			f.Start, f.End = b.Source(start, end)
			if overlapsFix(taken, f.Start, f.End) {
				return
			}
			f.Text = source[f.Start:f.End]
			f.Suggestions = []string{replace(f.Text)}
			switch {
			case b.IsReferenced(start, end):
				f.Reason = linkMayBreak
			case reason != "":
				f.Reason = reason
			default:
				f.Action = Fix
			}
			found = append(found, f)
		}
		quotes, names := halfWidthQuote.FindAllStringIndex(b.Text, -1), pathOrAddress.FindAllStringIndex(b.Text, -1)
		for _, q := range quotes {
			reason := ""
			if start, end := b.Source(q[0], q[1]); !quotationMarksPair(source[start:end]) {
				reason = "the quotation marks inside do not pair"
			}
			report(q[0], q[1], widenQuotationMarks, reason)
		}
		for offset, text := range b.Unbroken() {
			for _, at := range halfWidth.FindAllStringIndex(text, -1) {
				start, end := offset+at[0], offset+at[1]
				overlaps := func(span []int) bool { return span[0] < end && start < span[1] }
				if slices.ContainsFunc(quotes, overlaps) {
					continue
				}
				reason := ""
				switch s := text[at[0]:at[1]]; {
				case s == "｢" || s == "｣":
					reason = "the quotation mark has no pair"
				case slices.ContainsFunc(names, overlaps):
					reason = "may be part of a file name or an address"
				case strings.ContainsAny(widen(s), unjoinedMarks):
					reason = "a voicing mark has no kana to join"
				}
				report(start, end, widen, reason)
			}
		}
	}
	return found
}

func widenQuotationMarks(quote string) string {
	return "「" + strings.TrimSuffix(strings.TrimPrefix(quote, "｢"), "｣") + "」"
}

func quotationMarksPair(text string) bool {
	open := 0
	for _, char := range text {
		switch char {
		case '「', '『':
			open++
		case '」', '』':
			open--
		}
		if open < 0 {
			return false
		}
	}
	return open == 0
}
