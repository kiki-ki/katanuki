package cli

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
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

func print(w io.Writer, results []result, asJSON bool) error {
	if asJSON {
		return printJSON(w, map[string][]result{"findings": results})
	}
	for _, r := range results {
		fmt.Fprintln(w, r)
	}
	return nil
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

const fixed engine.Action = "fixed"

func summarize(results []result, always engine.Action) string {
	counts := map[engine.Action]int{}
	for _, r := range results {
		counts[r.Action]++
	}
	line := "summary:"
	for _, action := range []engine.Action{fixed, engine.Fix, engine.Suggest, engine.Revise, engine.Ask} {
		if counts[action] > 0 || action == always {
			line += fmt.Sprintf(" %s=%d", action, counts[action])
		}
	}
	return line
}
