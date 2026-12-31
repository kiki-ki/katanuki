package cli

import (
	"errors"
	"flag"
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

// parseFlags lets flags follow file names, which the flag package does not.
func parseFlags(flags *flag.FlagSet, args []string) (rest []string, err error) {
	for {
		if err := flags.Parse(args); err != nil {
			return nil, err
		}
		args = flags.Args()
		if len(args) == 0 {
			return rest, nil
		}
		rest, args = append(rest, args[0]), args[1:]
	}
}

const maxPasses = 10

func (a *app) scan(command string, args []string) (bool, error) {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	var exprs []string
	flags.Func("e", "", func(value string) error {
		exprs = append(exprs, value)
		return nil
	})
	a.asJSON = slices.Contains(args, "--json") || slices.Contains(args, "-json")
	flags.BoolVar(&a.asJSON, "json", a.asJSON, "")
	changed := flags.Bool("changed", false, "")
	var base string
	flags.Func("changed-since", "", func(value string) error {
		if value == "" {
			return errors.New("no commit to compare with")
		}
		base = value
		return nil
	})
	if textOnStdout := command == "fix" && slices.Contains(args, "-"); textOnStdout {
		a.report = a.err
	}
	paths, err := parseFlags(flags, args)
	if err != nil {
		return false, err
	}
	if *changed && base == "" {
		base = "HEAD"
	}
	var only []rule.Rule
	switch {
	case command == "find" && exprs != nil:
		return false, errors.New("-e does not work with find")
	case command == "find":
		if len(paths) == 0 {
			return false, errors.New("find needs a word")
		}
		only, paths = []rule.Rule{{Match: paths[:1]}}, paths[1:]
	}
	for _, expr := range exprs {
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
	if base != "" {
		if lines, err = changedLines(files, base); err != nil {
			return false, err
		}
	}

	if err := a.countSpellings(first, files); err != nil {
		return false, err
	}

	found, fixes := make([][]result, len(files)), make([][]result, len(files))
	writes := command == "fix"
	err = eachFile(files, first, !writes, func(w *worker, i int) (err error) {
		found[i], fixes[i], err = a.scanFile(w, files[i], writes, lines[i])
		return err
	})
	done := slices.Concat(fixes...)
	if !a.asJSON {
		for _, r := range done {
			fmt.Fprintln(a.err, r)
		}
	}
	if err != nil {
		return false, err
	}
	results := append([]result{}, slices.Concat(found...)...)
	if err := print(a.report, results, a.asJSON); err != nil {
		return false, err
	}
	switch {
	case a.asJSON:
	case writes:
		fmt.Fprintln(a.err, summarize(slices.Concat(done, results), fixed))
	case command == "check" && len(results) > 0:
		fmt.Fprintln(a.err, summarize(results, ""))
	case command == "check":
		unit := "files"
		if len(files) == 1 {
			unit = "file"
		}
		fmt.Fprintf(a.err, "🍬 Clean cut! No findings in %d %s.\n", len(files), unit)
	}
	return (len(results) > 0) != (command == "find"), nil
}

func (a *app) scanFile(w *worker, file string, fix bool, lines ranges) (left, done []result, err error) {
	source, err := a.read(file)
	if err != nil {
		return nil, nil, err
	}
	markdown := filepath.Ext(file) != ".txt"
	e, err := w.engineFor(filepath.Dir(file))
	if err != nil {
		return nil, nil, err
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
		return nil, nil, err
	}
	if fix {
		for range maxPasses {
			after, n := engine.Apply(source, found)
			if n == 0 {
				break
			}
			for _, f := range found {
				if f.Action == engine.Fix {
					f.Action = fixed
					done = append(done, locate(file, source, f))
				}
			}
			source = after
			if found, err = check(); err != nil {
				return nil, nil, err
			}
		}
		if len(done) > 0 || file == "-" {
			if err := a.write(file, source); err != nil {
				return nil, nil, err
			}
		}
	}
	for _, f := range found {
		left = append(left, locate(file, source, f))
	}
	return left, done, nil
}

func locate(file, source string, f engine.Finding) result {
	line, column := engine.Position(source, f.Start)
	return result{file, line, column, f.Action, f.Text, f.Suggestions, f.Reason, f.Message, f.Rule.ID}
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
			fmt.Fprintf(a.err, "skipped %s, because katanuki.yaml ignores it\n", file)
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
