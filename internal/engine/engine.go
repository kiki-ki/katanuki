package engine

import (
	"cmp"
	"slices"
	"strings"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

type Action string

const (
	Fix     Action = "fix"
	Suggest Action = "suggest"
	Ask     Action = "ask"
	Revise  Action = "revise"
	Found   Action = "found"
)

type Finding struct {
	Start, End  int
	Text        string
	Action      Action
	Suggestions []string
	Reason      string
	Message     string
	Rule        rule.Rule
}

type Engine struct {
	analyzer *morph.Analyzer
	patterns []pattern
	styles   []rule.Rule

	// Spellings counts the files checked together. Fill it before Check.
	Spellings Spellings
	spelling  *rule.Rule
	decided   map[word]bool
}

func New(a *morph.Analyzer, rules []rule.Rule) (*Engine, error) {
	e := &Engine{analyzer: a}
	for _, r := range rules {
		switch {
		case r.Style.Spelling:
			e.spelling = &r
		case r.Style != (rule.Style{}):
			e.styles = append(e.styles, r)
		}
		for _, wording := range r.Match {
			p, err := e.compile(r, wording)
			if err != nil {
				return nil, rule.Locate(err, r.Place, r.ID)
			}
			e.patterns = append(e.patterns, p)
		}
	}
	var err error
	if e.spelling != nil {
		e.decided, err = e.spellingsInRules(rules)
	}
	return e, err
}

func (e *Engine) Check(source string, markdown bool) ([]Finding, error) {
	var found []Finding
	var sentences []sentence
	var spaces []gap
	for _, b := range doc.Blocks(source, markdown) {
		ts, err := e.analyze(b.Text)
		if err != nil {
			return nil, err
		}
		sentences = append(sentences, split(b, ts)...)
		if b.Paragraph {
			spaces = append(spaces, gaps(b)...)
		}
		inRules := len(found)
		exceptedTo := map[string]int{}
		for i := 0; i < len(ts); {
			var best match
			for k := range e.patterns {
				if i < exceptedTo[e.patterns[k].rule.ID] {
					continue
				}
				if m, ok := e.patterns[k].match(ts, i); ok && m.end >= best.end && !m.alreadyRight(b.Text, ts) {
					best = m
				}
			}
			if best.pattern == nil {
				i++
				continue
			}
			if r := best.pattern.rule; excepted(r.Except, b.Text, ts[i].Start, ts[best.end-1].End) {
				exceptedTo[r.ID] = best.end
				continue
			}
			f, err := e.report(source, b, ts, best)
			if err != nil {
				return nil, err
			}
			found = append(found, f)
			i = best.end
		}
		if e.spelling != nil {
			found = append(found, e.checkSpellings(source, b, ts, found[inRules:])...)
		}
	}
	for _, r := range e.styles {
		if r.Style.Spacing != "" {
			found = append(found, checkSpacing(source, spaces, r, found)...)
			continue
		}
		found = append(found, checkStyle(source, sentences, r)...)
	}
	slices.SortStableFunc(found, func(a, b Finding) int { return cmp.Compare(a.Start, b.Start) })
	return found, nil
}

// analyze reads what the writer only mentions as a noun, and leaves it in the tokens as doc.Object, which no rule matches.
func (e *Engine) analyze(text string) ([]morph.Token, error) {
	const noun = "Ｘ"
	ts, err := e.analyzer.Analyze(strings.ReplaceAll(text, doc.Object, noun))
	for i, t := range ts {
		if s := text[t.Start:t.End]; s != t.Surface {
			ts[i].Surface, ts[i].Base, ts[i].Lemma, ts[i].Reading = s, s, s, ""
		}
	}
	return ts, err
}

func excepted(except []string, text string, start, end int) bool {
	for _, x := range except {
		for from := max(0, start-len(x)); from < end; from++ {
			if strings.HasPrefix(text[from:], x) && from+len(x) > start {
				return true
			}
		}
	}
	return false
}

func (e *Engine) report(source string, b doc.Block, ts []morph.Token, m match) (f Finding, err error) {
	place := func(end int) {
		f.Start, f.End = b.Source(ts[m.start].Start, end)
		f.Text = source[f.Start:f.End]
	}
	f.Rule = m.pattern.rule
	place(ts[m.end-1].End)
	switch {
	case f.Rule.Ask != "":
		f.Action, f.Message = Ask, f.Rule.Ask
		return f, nil
	case len(f.Rule.Replace) == 0:
		f.Action = Found
		return f, nil
	}

	f.Action = Suggest
	r := m.rewrite(b.Text, ts)
	f.Suggestions = m.rewriteWith(b.Restore, ts).candidates
	place(r.end)
	if len(r.candidates) > 1 {
		return f, nil
	}
	f.Reason, err = e.doubt(b, ts, m, f.Text, r)
	if err == nil && f.Reason == "" {
		f.Action = Fix
	}
	return f, err
}

func Apply(source string, found []Finding) (string, int) {
	n := 0
	for _, f := range slices.Backward(found) {
		if f.Action == Fix {
			source = source[:f.Start] + f.Suggestions[0] + source[f.End:]
			n++
		}
	}
	return source, n
}

func Position(source string, at int) (line, column int) {
	before := source[:at]
	return strings.Count(before, "\n") + 1, len([]rune(before[strings.LastIndex(before, "\n")+1:])) + 1
}
