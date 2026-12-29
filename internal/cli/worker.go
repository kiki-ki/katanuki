package cli

import (
	"runtime"
	"runtime/debug"
	"sync"
	"sync/atomic"

	"github.com/kiki-ki/katanuki/internal/engine"
	"github.com/kiki-ki/katanuki/internal/morph"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const (
	// An analyzer runs one parse at a time and holds a copy of the dictionary, about 125 MB, so each worker has its own.
	maxWorkers = 2

	// The analyzers live until the end, so the default of 100 would let garbage grow to their size.
	garbagePercent = 25
)

type worker struct {
	only      []rule.Rule
	spellings engine.Spellings
	analyzer  *morph.Analyzer
	engines   map[string]*engine.Engine
}

func (w *worker) close() {
	if w.analyzer != nil {
		w.analyzer.Close()
	}
}

func (w *worker) compile(rules []rule.Rule) (*engine.Engine, error) {
	if w.analyzer == nil {
		analyzer, err := morph.New()
		if err != nil {
			return nil, err
		}
		w.analyzer = analyzer
	}
	e, err := engine.New(w.analyzer, rules)
	if err == nil {
		e.Spellings = w.spellings
	}
	return e, err
}

func (w *worker) engineFor(dir string) (e *engine.Engine, err error) {
	if w.only != nil {
		dir = ""
	}
	if e := w.engines[dir]; e != nil {
		return e, nil
	}
	rules := w.only
	if rules == nil {
		c, err := rule.Load(dir)
		if err != nil {
			return nil, err
		}
		rules = c.Rules
	}
	if e, err = w.compile(rules); err != nil {
		return nil, err
	}
	if w.engines == nil {
		w.engines = map[string]*engine.Engine{}
	}
	w.engines[dir] = e
	return e, nil
}

func eachFile(files []string, first *worker, parallel bool, do func(w *worker, i int) error) error {
	defer debug.SetGCPercent(debug.SetGCPercent(garbagePercent))
	workers := 1
	if parallel {
		workers = min(maxWorkers, runtime.GOMAXPROCS(0), len(files))
	}
	errs := make([]error, len(files))
	var next atomic.Int64
	var failed atomic.Bool
	var group sync.WaitGroup
	for n := range workers {
		group.Go(func() {
			w := first
			if n > 0 {
				w = &worker{only: first.only, spellings: first.spellings}
				defer w.close()
			}
			for !failed.Load() {
				i := int(next.Add(1)) - 1
				if i >= len(files) {
					return
				}
				if errs[i] = do(w, i); errs[i] != nil {
					failed.Store(true)
				}
			}
		})
	}
	group.Wait()
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}
