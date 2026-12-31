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
	counts := map[engine.Action]int{}
	for _, r := range slices.Concat(o.fixed, o.left) {
		counts[r.Action]++
	}
	if len(counts) == 0 {
		unit := "files"
		if files == 1 {
			unit = "file"
		}
		return fmt.Sprintf("🍬 Clean cut! No findings in %d %s.", files, unit)
	}
	line := "summary:"
	for _, action := range []engine.Action{engine.Fixed, engine.Fix, engine.Suggest, engine.Revise, engine.Ask} {
		if n := counts[action]; n > 0 {
			line += fmt.Sprintf(" %s=%d", action, n)
		}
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
	text := rule.Quote(shorten(r))
	switch detail := cmp.Or(r.Reason, r.Message); {
	case len(r.Suggestions) == 0 && detail != "":
		text += ": " + detail
	case len(r.Suggestions) > 0:
		text += " -> " + quoteAll(r.Suggestions)
		if detail != "" {
			text += " (" + detail + ")"
		}
	}
	if r.Rule != "" {
		text += " [" + r.Rule + "]"
	}
	return fmt.Sprintf("%s:%d:%d: %s: %s", r.File, r.Line, r.Column, r.Action, text)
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
