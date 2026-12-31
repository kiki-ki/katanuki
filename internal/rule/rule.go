package rule

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Rule struct {
	ID       string
	Match    []string
	Replace  string
	Suggest  []string
	Ask      string
	Except   []string
	Examples []Example
	Style    Style
	Place    Place
	disabled bool
}

type Example struct{ From, To string }

func (r Rule) String() string {
	if r.Style != (Style{}) {
		return r.Style.String()
	}
	to := r.Replace
	switch {
	case len(r.Suggest) > 0:
		to = "suggest: " + strings.Join(r.Suggest, " / ")
	case r.Ask != "":
		to = "ask: " + r.Ask
	}
	return strings.Join(r.Match, " / ") + " -> " + to
}

func (r Rule) Candidates() []string {
	if r.Replace != "" {
		return []string{r.Replace}
	}
	return r.Suggest
}

func (r Rule) validate() error {
	ways := 0
	for _, written := range []bool{r.Replace != "", len(r.Suggest) > 0, r.Ask != ""} {
		if written {
			ways++
		}
	}
	switch {
	case len(r.Match) == 0:
		return errors.New("match is missing")
	case ways != 1:
		return errors.New("write one of replace, suggest or ask")
	case strings.Contains(strings.Join(slices.Concat(r.Match, r.Candidates(), r.Except), ""), "\n"):
		return errors.New("match, replace, suggest and except cannot contain a line break")
	}
	return nil
}

func at(n *yaml.Node, format string, args ...any) error {
	return &Error{Place: Place{Line: n.Line}, Message: fmt.Sprintf(format, args...)}
}

func readTexts(n *yaml.Node) ([]string, error) {
	if n.Kind != yaml.SequenceNode {
		s, err := readText(n)
		return []string{s}, err
	}
	if len(n.Content) == 0 {
		return nil, at(n, "the list is empty")
	}
	return readList(n, readText)
}

func readReplace(n *yaml.Node) (string, error) {
	if n.Kind == yaml.SequenceNode {
		return "", at(n, "write one wording in replace; use suggest for a list of candidates")
	}
	return readText(n)
}

func isFalse(n *yaml.Node) bool { return n.Tag == "!!bool" && n.Value == "false" }

func readText(n *yaml.Node) (string, error) {
	if n.Tag != "!!str" || strings.TrimSpace(n.Value) == "" {
		return "", at(n, "write a string; quote numbers and true")
	}
	return n.Value, nil
}

func readList[T any](n *yaml.Node, read func(*yaml.Node) (T, error)) ([]T, error) {
	if n.Kind != yaml.SequenceNode {
		return nil, at(n, "write a list")
	}
	var list []T
	for _, item := range n.Content {
		x, err := read(item)
		if err != nil {
			return nil, err
		}
		list = append(list, x)
	}
	return list, nil
}

func eachField(n *yaml.Node, read func(key, value *yaml.Node) error) error {
	seen := map[string]bool{}
	for i := 0; i < len(n.Content); i += 2 {
		key, value := n.Content[i], n.Content[i+1]
		if seen[key.Value] {
			return at(key, "duplicate field %s", Quote(key.Value))
		}
		seen[key.Value] = true
		if err := read(key, value); err != nil {
			return err
		}
	}
	return nil
}

func readExample(n *yaml.Node) (x Example, err error) {
	if n.Kind == yaml.MappingNode {
		err = eachField(n, func(key, value *yaml.Node) (err error) {
			switch key.Value {
			case "from":
				x.From, err = readText(value)
			case "to":
				x.To, err = readText(value)
			default:
				err = at(key, "unknown field %s; use from and to", Quote(key.Value))
			}
			return err
		})
	}
	if err == nil && (x.From == "" || x.To == "") {
		err = at(n, "write an example as {from: before, to: after}")
	}
	return x, err
}

type file struct {
	extends []string
	ignore  []ignored
	rules   []Rule
}

func readFile(n *yaml.Node) (f file, err error) {
	if n.Kind != yaml.MappingNode {
		return f, at(n, "write fields such as version, extends and rules")
	}
	if err := checkVersion(n); err != nil {
		return f, err
	}
	err = eachField(n, func(key, value *yaml.Node) (err error) {
		var own []Rule
		switch key.Value {
		case "version":
		case "extends":
			f.extends, err = readTexts(value)
		case "ignore":
			f.ignore, err = readIgnore(value)
		case "style":
			own, err = readStyles(value)
		case "rules":
			own, err = readRules(value)
		default:
			err = at(key, "unknown field %s; use version, extends, ignore, style or rules", Quote(key.Value))
		}
		f.rules = append(f.rules, own...)
		return err
	})
	return f, err
}

func checkVersion(n *yaml.Node) error {
	for i := 0; i < len(n.Content); i += 2 {
		if n.Content[i].Value != "version" {
			continue
		}
		value := n.Content[i+1]
		if value.Tag != "!!int" {
			return at(value, "write version: %d", version)
		}
		switch value.Value {
		case strconv.Itoa(version):
			return nil
		case "1":
			return at(value, "version 1 is no longer read; write a list in replace as suggest, write except in the base form, then set version: %d", version)
		default:
			return at(value, "write version: %d", version)
		}
	}
	return errNoVersion
}

var id = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func readRules(n *yaml.Node) (rules []Rule, err error) {
	if n.Kind != yaml.MappingNode {
		return nil, at(n, "write rules as ID: rule")
	}
	for i := 0; i < len(n.Content); i += 2 {
		key, value := n.Content[i], n.Content[i+1]
		r, err := parseRule(value)
		r.ID, r.Place.Line = key.Value, key.Line
		switch {
		case err != nil:
		case !id.MatchString(r.ID):
			err = errors.New("write the ID in lowercase letters and digits joined by -")
		case slices.ContainsFunc(rules, func(o Rule) bool { return o.ID == r.ID }):
			err = errors.New("another rule has the same ID")
		}
		if err != nil {
			return nil, Locate(err, r.Place, r.ID)
		}
		rules = append(rules, r)
	}
	return rules, nil
}

func parseRule(n *yaml.Node) (r Rule, err error) {
	if isFalse(n) {
		return Rule{disabled: true}, nil
	}
	if n.Kind != yaml.MappingNode {
		return r, at(n, "write match and replace, or false to turn the rule off")
	}
	err = eachField(n, func(key, value *yaml.Node) (err error) {
		switch key.Value {
		case "match":
			r.Match, err = readTexts(value)
		case "replace":
			r.Replace, err = readReplace(value)
		case "suggest":
			r.Suggest, err = readTexts(value)
		case "ask":
			r.Ask, err = readText(value)
		case "except":
			r.Except, err = readTexts(value)
		case "examples":
			r.Examples, err = readList(value, readExample)
		default:
			err = at(key, "unknown field %s; use match, replace, suggest, ask, except or examples", Quote(key.Value))
		}
		return err
	})
	if err != nil {
		return r, err
	}
	return r, r.validate()
}

func ParseInline(s string) (Rule, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(s), &doc); err != nil || len(doc.Content) == 0 || len(doc.Content[0].Content) != 2 || doc.Content[0].Kind != yaml.MappingNode {
		return Rule{}, fmt.Errorf("write the rule as '確認する: 確かめる', not %s", Quote(s))
	}
	pair := doc.Content[0].Content
	replace, err := readReplace(pair[1])
	if err != nil {
		return Rule{}, errors.New(AsError(err).Message)
	}
	r := Rule{Match: []string{pair[0].Value}, Replace: replace}
	return r, r.validate()
}
