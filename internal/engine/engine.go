package engine

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

type Action string

const (
	Fix     Action = "fix"
	Fixed   Action = "fixed"
	Suggest Action = "suggest"
	Ask     Action = "ask"
	Revise  Action = "revise"
	Found   Action = "found"
)

// ActionOf returns what r does where nothing is in doubt. In doubt, Fix becomes Suggest.
func ActionOf(r rule.Rule) Action {
	switch s := r.Style; {
	case s.Tone != "", s.MaxSentenceLength > 0, s.RepeatTari:
		return Revise
	case s.KeepRa, len(r.Suggest) > 0:
		return Suggest
	case r.Ask != "":
		return Ask
	case s != rule.Style{}, r.Replace != "":
		return Fix
	}
	return Found
}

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
	excepts  map[string][]pattern
	katakana []string
	styles   []rule.Rule

	// Spellings counts the files checked together. Fill it before Check.
	Spellings Spellings
	spelling  *rule.Rule
	keepRa    *rule.Rule
	decided   map[word]bool
}

func New(a *morph.Analyzer, rules []rule.Rule) (*Engine, error) {
	e := &Engine{analyzer: a, excepts: map[string][]pattern{}, katakana: katakanaWords(rules)}
	for _, r := range rules {
		switch {
		case r.Style.Spelling:
			e.spelling = &r
		case r.Style.KeepRa:
			e.keepRa = &r
		case r.Style != (rule.Style{}):
			e.styles = append(e.styles, r)
		}
		for _, wording := range r.Except {
			p, err := e.compile(rule.Rule{ID: r.ID}, wording)
			if err != nil {
				return nil, rule.Locate(err, r.Place, r.ID)
			}
			e.excepts[r.ID] = append(e.excepts[r.ID], p)
		}
		for _, wording := range r.Match {
			p, err := e.compile(r, wording)
			if err == nil && len(ranges(e.excepts[r.ID], p.words())) > 0 {
				err = fmt.Errorf("except covers all of match %s", rule.Quote(wording))
			}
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
	blocks := doc.Blocks(source, markdown)
	for _, b := range blocks {
		ts, err := e.analyze(b.Text)
		if err != nil {
			return nil, err
		}
		sentences = append(sentences, split(b, ts)...)
		if b.Paragraph {
			spaces = append(spaces, gaps(b)...)
		}
		inRules := len(found)
		exceptions := map[string][][2]int{}
		for id, ps := range e.excepts {
			exceptions[id] = ranges(ps, ts)
		}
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
			if id := best.pattern.rule.ID; slices.ContainsFunc(exceptions[id], func(x [2]int) bool { return x[0] < best.end && i < x[1] }) {
				exceptedTo[id] = best.end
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
		if e.keepRa != nil {
			dropped, err := e.checkRa(source, b, ts, found[inRules:])
			if err != nil {
				return nil, err
			}
			found = append(found, dropped...)
		}
	}
	for _, r := range e.styles {
		switch {
		case r.Style.Spacing != "":
			found = append(found, checkSpacing(source, spaces, r, found)...)
		case r.Style.FullWidthKana:
			found = append(found, checkWidth(source, blocks, r, found)...)
		default:
			found = append(found, checkStyle(source, sentences, r)...)
		}
	}
	slices.SortStableFunc(found, func(a, b Finding) int { return cmp.Compare(a.Start, b.Start) })
	return found, nil
}

// analyze reads what the writer only mentions as a noun, and leaves it in the tokens as doc.Object, which no rule matches.
func (e *Engine) analyze(text string) ([]morph.Token, error) {
	const noun = "Ｘ"
	ts, err := e.analyzer.Analyze(strings.ReplaceAll(text, doc.Object, noun))
	if err == nil {
		ts, err = e.splitCompounds(ts)
	}
	for i, t := range ts {
		if s := text[t.Start:t.End]; s != t.Surface {
			ts[i].Surface, ts[i].Base, ts[i].Lemma, ts[i].Reading = s, s, s, ""
		}
	}
	return ts, err
}

func ranges(patterns []pattern, ts []morph.Token) (found [][2]int) {
	for k := range patterns {
		for i := range ts {
			if m, ok := patterns[k].match(ts, i); ok {
				found = append(found, [2]int{m.start, m.end})
			}
		}
	}
	return found
}

func (e *Engine) report(source string, b doc.Block, ts []morph.Token, m match) (f Finding, err error) {
	place := func(end int) {
		f.Start, f.End = b.Source(ts[m.start].Start, end)
		f.Text = source[f.Start:f.End]
	}
	f.Rule = m.pattern.rule
	f.Action, f.Message = ActionOf(f.Rule), f.Rule.Ask
	place(ts[m.end-1].End)
	if len(m.pattern.to) == 0 {
		return f, nil
	}

	r := m.rewrite(b.Text, ts)
	f.Suggestions = m.rewriteWith(b.Restore, ts).candidates
	place(r.end)
	if f.Action == Fix {
		f.Reason, err = e.doubt(b, ts, m, f.Text, r)
	}
	if f.Reason != "" {
		f.Action = Suggest
	}
	return f, err
}

func overlaps(found []Finding, start, end int) bool {
	return slices.ContainsFunc(found, func(f Finding) bool { return f.Start < end && f.End > start })
}

func overlapsFix(found []Finding, start, end int) bool {
	return slices.ContainsFunc(found, func(f Finding) bool { return f.Action == Fix && f.Start < end && f.End > start })
}

func Apply(source string, found []Finding) (after string, applied []Finding) {
	for _, f := range slices.Backward(found) {
		if f.Action == Fix {
			source = source[:f.Start] + f.Suggestions[0] + source[f.End:]
			f.Action = Fixed
			applied = append(applied, f)
		}
	}
	slices.Reverse(applied)
	return source, applied
}

func Position(source string, at int) (line, column int) {
	before := source[:at]
	return strings.Count(before, "\n") + 1, len([]rune(before[strings.LastIndex(before, "\n")+1:])) + 1
}
