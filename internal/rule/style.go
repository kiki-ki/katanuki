package rule

import (
	"errors"
	"fmt"
	"slices"
	"strconv"

	"go.yaml.in/yaml/v3"
)

type Style struct {
	Tone              Tone
	MaxSentenceLength int
	RepeatTari        bool
	KeepRa            bool
	Spacing           Spacing
	Spelling          bool
	FullWidthKana     bool
}

type Tone string

const (
	Auto   Tone = "auto"
	Polite Tone = "polite"
	Plain  Tone = "plain"
)

type Spacing string

const (
	AutoSpacing Spacing = "auto"
	Always      Spacing = "always"
	Never       Spacing = "never"
)

func (s Spacing) String() string {
	switch s {
	case Always:
		return "put a space between Japanese and Latin letters"
	case Never:
		return "put no space between Japanese and Latin letters"
	}
	return "match the spacing around Latin letters that most of the document uses"
}

func (t Tone) String() string {
	switch t {
	case Polite:
		return "です・ます"
	case Plain:
		return "だ・である"
	}
	return string(t)
}

func (s Style) String() string {
	if s.Tone == Auto {
		return "match the tone that most of the document uses"
	}
	if s.Tone != "" {
		return "write in " + s.Tone.String()
	}
	if s.Spacing != "" {
		return s.Spacing.String()
	}
	if s.RepeatTari {
		return "repeat たり on every item"
	}
	if s.KeepRa {
		return "keep ら in potential verbs"
	}
	if s.Spelling {
		return "use the spelling used most in the files that are checked together"
	}
	if s.FullWidthKana {
		return "write kana and punctuation in full width"
	}
	return fmt.Sprintf("keep sentences within %d characters", s.MaxSentenceLength)
}

func readStyles(n *yaml.Node) (rules []Rule, err error) {
	if n.Kind != yaml.MappingNode || len(n.Content) == 0 {
		return nil, at(n, "write style as field: value")
	}
	err = eachField(n, func(key, value *yaml.Node) (err error) {
		r := Rule{ID: "style." + key.Value, Place: Place{Line: value.Line}, disabled: isFalse(value)}
		switch {
		case !slices.Contains([]string{"tone", "max-sentence-length", "repeat-tari", "keep-ra", "spacing", "spelling", "full-width-kana"}, key.Value):
			return at(key, "unknown field %s in style; use tone, max-sentence-length, repeat-tari, keep-ra, spacing, spelling or full-width-kana", Quote(key.Value))
		case r.disabled:
		case key.Value == "tone":
			r.Style.Tone, err = readTone(value)
		case key.Value == "repeat-tari":
			r.Style.RepeatTari, err = readOn(value)
		case key.Value == "keep-ra":
			r.Style.KeepRa, err = readOn(value)
		case key.Value == "spacing":
			r.Style.Spacing, err = readSpacing(value)
		case key.Value == "spelling":
			r.Style.Spelling, err = readAuto(value)
		case key.Value == "full-width-kana":
			r.Style.FullWidthKana, err = readOn(value)
		default:
			r.Style.MaxSentenceLength, err = readLimit(value)
		}
		rules = append(rules, r)
		return Locate(err, r.Place, r.ID)
	})
	return rules, err
}

func readTone(n *yaml.Node) (Tone, error) {
	switch t := Tone(n.Value); t {
	case Auto, Polite, Plain:
		return t, nil
	}
	return "", errors.New("write auto, polite or plain, or false to turn the check off")
}

func readSpacing(n *yaml.Node) (Spacing, error) {
	switch s := Spacing(n.Value); s {
	case AutoSpacing, Always, Never:
		return s, nil
	}
	return "", errors.New("write auto, always or never, or false to turn the check off")
}

func readOn(n *yaml.Node) (bool, error) {
	if n.Tag != "!!bool" || n.Value != "true" {
		return false, errors.New("write true, or false to turn the check off")
	}
	return true, nil
}

func readAuto(n *yaml.Node) (bool, error) {
	if n.Value != string(Auto) {
		return false, errors.New("write auto, or false to turn the check off")
	}
	return true, nil
}

func readLimit(n *yaml.Node) (int, error) {
	limit, err := strconv.Atoi(n.Value)
	if err != nil || n.Tag != "!!int" || limit < 1 {
		return 0, errors.New("write an integer of 1 or more, or false to turn the check off")
	}
	return limit, nil
}
