package rule

import (
	"errors"
	"fmt"
	"strconv"

	"go.yaml.in/yaml/v3"
)

type Style struct {
	Tone              Tone
	MaxSentenceLength int
}

type Tone string

const (
	Auto   Tone = "auto"
	Polite Tone = "polite"
	Plain  Tone = "plain"
)

func (t Tone) String() string {
	switch t {
	case Polite:
		return "「です・ます」"
	case Plain:
		return "「だ・である」"
	}
	return "文書の中で多いほう"
}

func (s Style) String() string {
	if s.Tone != "" {
		return fmt.Sprintf("本文の文体を%sにそろえる", s.Tone)
	}
	return fmt.Sprintf("1 文を %d 字までにする", s.MaxSentenceLength)
}

type styles []Rule

func (s *styles) UnmarshalYAML(n *yaml.Node) error {
	if n.Kind != yaml.MappingNode {
		return fmt.Errorf("line %d: style は「項目: 値」の形で書く", n.Line)
	}
	return eachField(n, func(key string, value *yaml.Node) error {
		r := Rule{ID: "style." + key, line: value.Line}
		var err error
		switch key {
		case "tone":
			r.Style.Tone, err = readTone(value)
		case "max-sentence-length":
			r.Style.MaxSentenceLength, err = readLimit(value)
		default:
			return fmt.Errorf("line %d: style に知らない項目: %s。使えるのは tone、max-sentence-length", value.Line, key)
		}
		if r.disabled = isFalse(value); err != nil && !r.disabled {
			return fmt.Errorf("line %d: %s: %w", value.Line, r.ID, err)
		}
		*s = append(*s, r)
		return nil
	})
}

func readTone(n *yaml.Node) (Tone, error) {
	switch t := Tone(n.Value); t {
	case Auto, Polite, Plain:
		return t, nil
	}
	return "", errors.New("auto、polite、plain のどれかを書く。検査を外すときは false を書く")
}

func readLimit(n *yaml.Node) (int, error) {
	limit, err := strconv.Atoi(n.Value)
	if err != nil || n.Tag != "!!int" || limit < 1 {
		return 0, errors.New("1 以上の整数を書く。検査を外すときは false を書く")
	}
	return limit, nil
}
