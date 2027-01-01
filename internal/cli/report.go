package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"slices"
	"strings"

	"github.com/kiki-ki/katanuki/internal/engine"
	"github.com/kiki-ki/katanuki/internal/rule"
)

type result struct {
	File        string        `json:"file"`
	Line        int           `json:"line"`
	Column      int           `json:"column"`
	Action      engine.Action `json:"action"`
	Text        string        `json:"text"`
	Suggestions []string      `json:"suggestions,omitempty"`
	Reason      string        `json:"reason,omitempty"`
	Message     string        `json:"message,omitempty"`
	Rule        string        `json:"rule,omitempty"`
}

var kinds = []struct {
	action  engine.Action
	meaning string
}{
	{engine.Fixed, "corrected by katanuki fix"},
	{engine.Fix, "has one safe correction, which katanuki fix makes"},
	{engine.Suggest, "may be better in other words; the context decides"},
	{engine.Revise, "needs the whole sentence rewritten with the same meaning"},
	{engine.Ask, "lacks something that only the writer knows"},
}

func describeKinds() (lines string) {
	for _, k := range kinds {
		lines += fmt.Sprintf("  %-9s %s\n", k.action, k.meaning)
	}
	return lines
}

type outcome struct{ fixed, left []result }

func merge(outcomes []outcome) outcome {
	total := outcome{left: []result{}}
	for _, o := range outcomes {
		total.fixed = append(total.fixed, o.fixed...)
		total.left = append(total.left, o.left...)
	}
	return total
}

func (a *app) show(command string, o outcome, files int) error {
	if a.asJSON {
		return printJSON(a.report, map[string][]result{"findings": o.left})
	}
	for _, r := range o.fixed {
		fmt.Fprintln(a.err, r)
	}
	for _, r := range o.left {
		fmt.Fprintln(a.report, r)
	}
	if command != "find" {
		fmt.Fprintln(a.err, o.summary(files))
	}
	return nil
}

func (o outcome) summary(files int) string {
	found := map[engine.Action]int{}
	for _, r := range slices.Concat(o.fixed, o.left) {
		found[r.Action]++
	}
	switch {
	case files == 0:
		return "no files to check"
	case len(found) == 0 && files == 1:
		return "🍬 Clean cut! No findings in 1 file."
	case len(found) == 0:
		return fmt.Sprintf("🍬 Clean cut! No findings in %d files.", files)
	}
	var counts []count
	for _, k := range kinds {
		if n := found[k.action]; n > 0 {
			counts = append(counts, count{string(k.action), n})
		}
	}
	return summarize(counts...)
}

type count struct {
	name string
	n    int
}

func summarize(counts ...count) string {
	line := "summary:"
	for _, c := range counts {
		line += fmt.Sprintf(" %s=%d", c.name, c.n)
	}
	return line
}

func printJSON(w io.Writer, value any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	return enc.Encode(value)
}

func (a *app) fail(err error) {
	e := rule.AsError(err)
	if a.asJSON {
		if printJSON(a.report, map[string]*rule.Error{"error": e}) == nil {
			return
		}
	}
	fmt.Fprintln(a.err, "katanuki:", e)
}

func (r result) String() string {
	return fmt.Sprintf("%s:%d:%d: %s", r.File, r.Line, r.Column, entry{
		kind:       string(r.Action),
		texts:      []string{shorten(r)},
		candidates: r.Suggestions,
		note:       cmp.Or(r.Reason, r.Message),
		rule:       r.Rule,
	})
}

type entry struct {
	kind              string
	texts, candidates []string
	note, rule        string
}

func (e entry) String() string {
	text := quoteAll(e.texts)
	switch {
	case len(e.candidates) > 0:
		text += " -> " + quoteAll(e.candidates)
		if e.note != "" {
			text += " (" + e.note + ")"
		}
	case text != "" && e.note != "":
		text += ": " + e.note
	case e.note != "":
		text = e.note
	}
	if e.rule != "" {
		text += " [" + e.rule + "]"
	}
	return e.kind + ": " + text
}

func describe(r rule.Rule) entry {
	e := entry{texts: r.Match, candidates: r.Candidates(), note: r.Ask, rule: r.ID}
	switch {
	case r.Style != (rule.Style{}):
		e.kind, e.note = "style", r.Style.String()
	case r.Ask != "":
		e.kind = string(engine.Ask)
	case len(r.Suggest) > 0:
		e.kind = string(engine.Suggest)
	default:
		e.kind = string(engine.Fix)
	}
	return e
}

func quoteAll(texts []string) string {
	var quoted []string
	for _, s := range texts {
		quoted = append(quoted, rule.Quote(s))
	}
	return strings.Join(quoted, " or ")
}

const shownLength = 30

func shorten(r result) string {
	if text := []rune(r.Text); r.Action == engine.Revise && len(text) > shownLength {
		return string(text[:shownLength]) + "..."
	}
	return r.Text
}
