package cli

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/kiki-ki/katanuki/internal/engine"
	"github.com/kiki-ki/katanuki/internal/rule"
)

const maxPasses = 10

func (a *app) scan(command string, o options, paths []string) (bool, error) {
	var only []rule.Rule
	if command == "find" {
		if len(paths) == 0 {
			return false, errors.New("find needs a word")
		}
		only, paths = []rule.Rule{{Match: paths[:1]}}, paths[1:]
	}
	for _, expr := range o.exprs {
		r, err := rule.ParseInline(expr)
		if err != nil {
			return false, err
		}
		only = append(only, r)
	}
	first := &worker{only: only, spellings: engine.Spellings{}}
	defer first.close()
	if only != nil {
		if _, err := first.engineFor(""); err != nil {
			return false, err
		}
	}
	if len(paths) == 0 {
		return false, errors.New("no files; use - for standard input")
	}
	files, err := expand(paths)
	if err != nil {
		return false, err
	}
	if files, err = a.leaveOut(files, paths); err != nil {
		return false, err
	}

	lines := slices.Repeat([]ranges{everyLine}, len(files))
	if o.base != "" {
		if lines, err = changedLines(files, o.base); err != nil {
			return false, err
		}
	}

	if err := a.countSpellings(first, files); err != nil {
		return false, err
	}

	outcomes := make([]outcome, len(files))
	writes := command == "fix"
	err = eachFile(files, first, !writes, func(w *worker, i int) (err error) {
		outcomes[i], err = a.scanFile(w, files[i], writes, lines[i])
		return err
	})
	if err != nil {
		return false, err
	}
	total := merge(outcomes)
	if err := a.show(command, total, len(files)); err != nil {
		return false, err
	}
	return (len(total.left) > 0) != (command == "find"), nil
}

func (a *app) scanFile(w *worker, file string, fix bool, lines ranges) (o outcome, err error) {
	source, err := a.read(file)
	if err != nil {
		return o, err
	}
	markdown := filepath.Ext(file) != ".txt"
	e, err := w.engineFor(filepath.Dir(file))
	if err != nil {
		return o, err
	}
	check := func() ([]engine.Finding, error) {
		found, err := e.Check(source, markdown)
		if err != nil {
			return nil, rule.Locate(err, rule.Place{File: file}, "")
		}
		return slices.DeleteFunc(found, func(f engine.Finding) bool {
			first, _ := engine.Position(source, f.Start)
			last, _ := engine.Position(source, f.End)
			return !lines.overlap(first, last)
		}), nil
	}
	found, err := check()
	if err != nil {
		return o, err
	}
	if fix {
		for range maxPasses {
			after, applied := engine.Apply(source, found)
			if len(applied) == 0 {
				break
			}
			o.fixed = append(o.fixed, locate(file, source, applied)...)
			source = after
			if found, err = check(); err != nil {
				return o, err
			}
		}
		if len(o.fixed) > 0 || file == "-" {
			if err := a.write(file, source); err != nil {
				return o, err
			}
		}
	}
	o.left = locate(file, source, found)
	return o, nil
}

func locate(file, source string, found []engine.Finding) (results []result) {
	for _, f := range found {
		line, column := engine.Position(source, f.Start)
		results = append(results, result{file, line, column, f.Action, f.Text, f.Suggestions, f.Reason, f.Message, f.Rule.ID})
	}
	return results
}

func (a *app) countSpellings(first *worker, files []string) error {
	if first.only != nil {
		return nil
	}
	var compared []string
	for _, file := range files {
		c, err := a.config(filepath.Dir(file))
		if err != nil {
			return err
		}
		if slices.ContainsFunc(c.Rules, func(r rule.Rule) bool { return r.Style.Spelling }) {
			compared = append(compared, file)
		}
	}
	if compared == nil {
		return nil
	}
	counts := make([]engine.Spellings, len(compared))
	err := eachFile(compared, first, true, func(w *worker, i int) error {
		source, err := a.read(compared[i])
		if err != nil {
			return err
		}
		e, err := w.engineFor(filepath.Dir(compared[i]))
		if err != nil {
			return err
		}
		counts[i], err = e.CountSpellings(source, filepath.Ext(compared[i]) != ".txt")
		return err
	})
	for _, c := range counts {
		first.spellings.Add(c)
	}
	return err
}

func (a *app) read(file string) (string, error) {
	var b []byte
	var err error
	if file == "-" {
		if a.stdin == nil {
			a.stdin, err = io.ReadAll(a.in)
		}
		b = a.stdin
	} else {
		b, err = os.ReadFile(file)
	}
	if err == nil && !utf8.Valid(b) {
		err = &rule.Error{Place: rule.Place{File: file}, Message: "not UTF-8"}
	}
	return string(b), err
}

func (a *app) write(file, text string) error {
	if file == "-" {
		_, err := io.WriteString(a.out, text)
		return err
	}
	info, err := os.Stat(file)
	if err != nil {
		return err
	}
	return os.WriteFile(file, []byte(text), info.Mode().Perm())
}

func (a *app) config(dir string) (c rule.Config, err error) {
	c, loaded := a.configs[dir]
	if loaded {
		return c, nil
	}
	if c, err = rule.Load(dir); err != nil {
		return c, err
	}
	if a.configs == nil {
		a.configs = map[string]rule.Config{}
	}
	a.configs[dir] = c
	return c, nil
}

func (a *app) leaveOut(files, named []string) (kept []string, err error) {
	for _, file := range files {
		if file == "-" {
			kept = append(kept, file)
			continue
		}
		c, err := a.config(filepath.Dir(file))
		if err != nil {
			return nil, err
		}
		ignored, err := c.Ignores(file)
		switch {
		case err != nil:
			return nil, err
		case !ignored:
			kept = append(kept, file)
		case slices.Contains(named, file):
			fmt.Fprintf(a.err, "%s: %s\n", file, entry{kind: "skipped", note: rule.File + " ignores it"})
		}
	}
	return kept, nil
}

func expand(paths []string) (files []string, err error) {
	seen := map[string]bool{}
	add := func(file string) {
		if clean := filepath.Clean(file); !seen[clean] {
			seen[clean] = true
			files = append(files, file)
		}
	}
	for _, path := range paths {
		if path == "-" {
			add(path)
			continue
		}
		err := filepath.WalkDir(path, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() {
				if p != path && (strings.HasPrefix(d.Name(), ".") || d.Name() == "node_modules") {
					return filepath.SkipDir
				}
				return nil
			}
			if ext := filepath.Ext(p); p == path || ext == ".md" || ext == ".txt" {
				add(p)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	return files, nil
}
