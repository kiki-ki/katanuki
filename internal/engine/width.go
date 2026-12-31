package engine

import (
	"cmp"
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
	aboutWidth     = regexp.MustCompile(`[半全]角`)
	visibleMarks   = strings.NewReplacer("\u3099", "゛", "\u309A", "゜")
)

func widen(text string) string {
	return halfWidth.ReplaceAllStringFunc(text, func(s string) string { return visibleMarks.Replace(norm.NFKC.String(s)) })
}

func checkWidth(source string, blocks []doc.Block, r rule.Rule, taken []Finding) (found []Finding) {
	var sections []section
	for _, b := range blocks {
		if !halfWidth.MatchString(b.Text) {
			continue
		}
		if sections == nil {
			sections = sectionsOf(source, blocks)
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
			case slices.ContainsFunc(sections, func(s section) bool { return s.aboutWidth && s.start <= f.Start && f.Start < s.end }):
				f.Reason = "the section mentions the width of characters"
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
			report(q[0], q[1], widenQuotationMarks, "")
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

type section struct {
	start, end int
	aboutWidth bool
}

func sectionsOf(source string, blocks []doc.Block) []section {
	type heading struct {
		start, level int
		aboutWidth   bool
	}
	var headings []heading
	textStart := len(source)
	for _, b := range blocks {
		start, _ := b.Source(0, len(b.Text))
		textStart = min(textStart, start)
		if b.Heading > 0 {
			headings = append(headings, heading{start, b.Heading, aboutWidth.MatchString(b.Restore(0, len(b.Text)))})
		}
	}
	slices.SortFunc(headings, func(a, b heading) int { return cmp.Compare(a.start, b.start) })

	const wholeDocument, nothing = 0, 7
	covering := nothing
	if aboutWidth.MatchString(source[:textStart]) {
		covering = wholeDocument
	}
	current := section{aboutWidth: covering == wholeDocument}
	var sections []section
	closeAt := func(end int) {
		current.end = end
		current.aboutWidth = current.aboutWidth || aboutWidth.MatchString(source[current.start:end])
		sections = append(sections, current)
	}
	for _, h := range headings {
		closeAt(h.start)
		if h.level <= covering && covering != wholeDocument {
			covering = nothing
		}
		if h.aboutWidth {
			covering = min(covering, h.level)
		}
		current = section{start: h.start, aboutWidth: covering != nothing}
	}
	closeAt(len(source))
	return sections
}
