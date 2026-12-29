package engine

import (
	"regexp"
	"slices"
	"strings"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const (
	japanese = `[\p{Hiragana}\p{Katakana}\p{Han}ー]`
	latin    = `[A-Za-z]`
)

var border = regexp.MustCompile(`^(?:(` + japanese + `)( ?)(` + latin + `)|(` + latin + `)( ?)(` + japanese + `))`)

type gap struct {
	start, end    int
	before, after string
	spacing       rule.Spacing
}

func isInside(before, open, closing string) bool {
	return strings.LastIndex(before, open) > strings.LastIndex(before, closing)
}

func gaps(source string, b doc.Block) (found []gap) {
	if !b.Paragraph {
		return nil
	}
	for i := range b.Text {
		m := border.FindStringSubmatch(b.Text[i:])
		if m == nil {
			continue
		}
		start, end := b.SourceOffsets[i], b.SourceOffsets[i+len(m[0])-1]+1
		line := source[strings.LastIndex(source[:start], "\n")+1 : start]
		if source[start:end] != m[0] || isInside(line, "[", "]") || isInside(line, "{{", "}}") {
			continue
		}
		g := gap{start: start, end: end, before: m[1] + m[4], after: m[3] + m[6], spacing: rule.Never}
		if m[2]+m[5] != "" {
			g.spacing = rule.Always
		}
		found = append(found, g)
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
