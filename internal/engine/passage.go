package engine

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/rule"
)

type passage struct {
	start, end int
	rules      []string
}

type passages []passage

var directive = regexp.MustCompile(`^<!--\s*katanuki-(\S*)\s*(.*?)\s*-->$`)

func (e *Engine) readPassages(source string, comments []doc.Comment) (list passages, err error) {
	open := false
	fail := func(at int, format string, args ...any) error {
		line, _ := Position(source, at)
		return &rule.Error{Place: rule.Place{Line: line}, Message: fmt.Sprintf(format, args...)}
	}
	for _, c := range comments {
		m := directive.FindStringSubmatch(c.Text)
		if m == nil {
			continue
		}
		names := strings.FieldsFunc(m[2], func(r rune) bool { return r == ',' || r == ' ' })
		switch {
		case m[1] == "disable" && open:
			return nil, fail(c.Start, "write katanuki-enable before another katanuki-disable")
		case m[1] == "disable":
			for _, name := range names {
				if !e.knows(name) {
					return nil, fail(c.Start, "katanuki-disable names %s, but no such rule is in effect", rule.Quote(name))
				}
			}
			list, open = append(list, passage{start: c.Start, rules: names}), true
		case m[1] == "enable" && len(names) > 0:
			return nil, fail(c.Start, "write katanuki-enable without a rule")
		case m[1] == "enable" && !open:
			return nil, fail(c.Start, "there is no katanuki-disable before this katanuki-enable")
		case m[1] == "enable":
			list[len(list)-1].end, open = c.Start, false
		default:
			return nil, fail(c.Start, "unknown comment katanuki-%s; use katanuki-disable or katanuki-enable", m[1])
		}
	}
	if open {
		return nil, fail(list[len(list)-1].start, "katanuki-disable needs katanuki-enable after it")
	}
	return list, nil
}

func (e *Engine) knows(id string) bool {
	return slices.ContainsFunc(e.rules, func(r rule.Rule) bool { return r.ID == id || r.ID == "" })
}

func (list passages) leaveOut(id string, start, end int) bool {
	return slices.ContainsFunc(list, func(p passage) bool {
		return start < p.end && end > p.start && (len(p.rules) == 0 || slices.Contains(p.rules, id))
	})
}
