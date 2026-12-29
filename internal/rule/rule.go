package rule

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

type Rule struct {
	ID       string
	Match    []string
	Replace  []string
	Ask      string
	Except   []string
	Examples []Example
	Style    Style
	Place    string
	line     int
	disabled bool
}

type Example struct{ From, To string }

func (r Rule) String() string {
	if r.Style != (Style{}) {
		return r.Style.String()
	}
	to := strings.Join(r.Replace, " / ")
	if r.Ask != "" {
		to = "？" + r.Ask
	}
	return strings.Join(r.Match, " / ") + " → " + to
}

func (r Rule) validate() error {
	switch {
	case len(r.Match) == 0:
		return errors.New("match がない")
	case (len(r.Replace) == 0) == (r.Ask == ""):
		return errors.New("replace か ask のどちらか 1 つを書く")
	case strings.Contains(strings.Join(slices.Concat(r.Match, r.Replace), ""), "\n"):
		return errors.New("match と replace に改行は書けない")
	}
	return nil
}

type texts []string

func (t *texts) UnmarshalYAML(n *yaml.Node) (err error) {
	*t, err = readTexts(n)
	return err
}

func readTexts(n *yaml.Node) ([]string, error) {
	if n.Kind != yaml.SequenceNode {
		s, err := readText(n)
		return []string{s}, err
	}
	if len(n.Content) == 0 {
		return nil, fmt.Errorf("line %d: リストが空", n.Line)
	}
	return readList(n, readText)
}

func isFalse(n *yaml.Node) bool { return n.Tag == "!!bool" && n.Value == "false" }

func readText(n *yaml.Node) (string, error) {
	if n.Tag != "!!str" || strings.TrimSpace(n.Value) == "" {
		return "", fmt.Errorf("line %d: 文字列を書く。数字や true は引用符で囲む", n.Line)
	}
	return n.Value, nil
}

func readList[T any](n *yaml.Node, read func(*yaml.Node) (T, error)) ([]T, error) {
	if n.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("line %d: リストで書く", n.Line)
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

func eachField(n *yaml.Node, read func(key string, value *yaml.Node) error) error {
	seen := map[string]bool{}
	for i := 0; i < len(n.Content); i += 2 {
		key, value := n.Content[i], n.Content[i+1]
		if seen[key.Value] {
			return fmt.Errorf("line %d: 同じ項目がある: %s", key.Line, key.Value)
		}
		seen[key.Value] = true
		if err := read(key.Value, value); err != nil {
			return err
		}
	}
	return nil
}

func readExample(n *yaml.Node) (x Example, err error) {
	if n.Kind == yaml.MappingNode {
		err = eachField(n, func(key string, value *yaml.Node) (err error) {
			switch key {
			case "from":
				x.From, err = readText(value)
			case "to":
				x.To, err = readText(value)
			default:
				err = fmt.Errorf("line %d: 知らない項目: %s", value.Line, key)
			}
			return err
		})
	}
	if err == nil && (x.From == "" || x.To == "") {
		err = fmt.Errorf("line %d: 例は {from: 直す前, to: 直した後} の形で書く", n.Line)
	}
	return x, err
}

type file struct {
	Version int     `yaml:"version"`
	Extends texts   `yaml:"extends"`
	Style   styles  `yaml:"style"`
	Rules   ruleset `yaml:"rules"`
}

type ruleset []Rule

var id = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

func (s *ruleset) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: rules は「ID: 規則」の形で書く", n.Line)
	}
	for i := 0; i < len(n.Content); i += 2 {
		key, value := n.Content[i], n.Content[i+1]
		r, err := parseRule(value)
		r.ID, r.line = key.Value, key.Line
		switch {
		case err != nil:
		case !id.MatchString(r.ID):
			err = errors.New("ID は、英小文字と数字を - でつなぐ")
		case slices.ContainsFunc(*s, func(o Rule) bool { return o.ID == r.ID }):
			err = errors.New("同じ ID の規則がある")
		}
		if err != nil {
			return fmt.Errorf("line %d: %s: %w", key.Line, key.Value, err)
		}
		*s = append(*s, r)
	}
	return nil
}

func parseRule(n *yaml.Node) (r Rule, err error) {
	if isFalse(n) {
		return Rule{disabled: true}, nil
	}
	if n.Kind != yaml.MappingNode {
		return r, errors.New("match と replace を書く。規則を外すときは false を書く")
	}
	err = eachField(n, func(key string, value *yaml.Node) (err error) {
		switch key {
		case "match":
			r.Match, err = readTexts(value)
		case "replace":
			r.Replace, err = readTexts(value)
		case "ask":
			r.Ask, err = readText(value)
		case "except":
			r.Except, err = readTexts(value)
		case "examples":
			r.Examples, err = readList(value, readExample)
		default:
			err = fmt.Errorf("知らない項目: %s。使えるのは match、replace、ask、except、examples", key)
		}
		return err
	})
	if err != nil {
		return r, err
	}
	return r, r.validate()
}

func ParseInline(s string) (Rule, error) {
	var pairs map[string]texts
	if err := yaml.Unmarshal([]byte(s), &pairs); err != nil || len(pairs) != 1 {
		return Rule{}, fmt.Errorf("「確認する: 確かめる」の形で書く: %s", s)
	}
	var r Rule
	for match, replace := range pairs {
		r = Rule{Match: []string{match}, Replace: replace}
	}
	return r, r.validate()
}
