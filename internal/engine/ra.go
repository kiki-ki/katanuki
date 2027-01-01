package engine

import (
	"github.com/kiki-ki/katanuki/internal/doc"
	"github.com/kiki-ki/katanuki/internal/morph"
)

func (e *Engine) checkRa(source string, b doc.Block, ts []morph.Token, taken []Finding) (found []Finding, err error) {
	for i, t := range ts {
		start, missing, ok, err := e.analyzer.DropsRa(ts, i)
		if err != nil {
			return nil, err
		}
		if !ok {
			continue
		}
		f := Finding{Action: UsualAction(*e.keepRa), Suggestions: []string{b.Text[start:missing] + "ら" + b.Text[missing:t.End]}, Rule: *e.keepRa}
		f.Start, f.End = b.Source(start, t.End)
		if overlaps(taken, f.Start, f.End) {
			continue
		}
		f.Text = source[f.Start:f.End]
		if f.Text != b.Text[start:t.End] {
			f.Reason = interrupted
		}
		found = append(found, f)
	}
	return found, nil
}
