package cli

import (
	"errors"
	"fmt"
	"math"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/kiki-ki/katanuki/internal/rule"
)

type lineRange struct{ first, last int }

type ranges []lineRange

var everyLine = ranges{{1, math.MaxInt}}

func (r ranges) overlap(first, last int) bool {
	for _, x := range r {
		if first <= x.last && last >= x.first {
			return true
		}
	}
	return false
}

type repository struct {
	tracked map[string]bool
	changed map[string]ranges
}

func changedLines(files []string, base string) ([]ranges, error) {
	lines := make([]ranges, len(files))
	repositories := map[string]*repository{}
	locations := map[string][]string{}
	for i, file := range files {
		if file == "-" {
			return nil, errors.New("--changed and --changed-since do not work with standard input")
		}
		dir := filepath.Dir(file)
		if locations[dir] == nil {
			out, err := git(dir, "rev-parse", "--show-toplevel", "--show-prefix")
			if err != nil {
				return nil, rule.Locate(err, rule.Place{File: file}, "")
			}
			locations[dir] = strings.Split(out, "\n")
		}
		root, path := locations[dir][0], locations[dir][1]+filepath.Base(file)
		if repositories[root] == nil {
			r, err := openRepository(root, base)
			if err != nil {
				return nil, rule.Locate(err, rule.Place{File: file}, "")
			}
			repositories[root] = r
		}
		lines[i] = everyLine
		if r := repositories[root]; r.tracked[path] {
			lines[i] = r.changed[path]
		}
	}
	return lines, nil
}

var fileOrHunk = regexp.MustCompile(`(?m)^(?:\+\+\+ (.+?)\t?|@@ -\S+ \+(\d+)(?:,(\d+))? @@.*)$`)

func openRepository(root, base string) (*repository, error) {
	files, err := git(root, "ls-files", "-z")
	if err != nil {
		return nil, err
	}
	diff, err := git(root, "-c", "core.quotePath=false", "diff", "--unified=0", "--no-color", "--no-ext-diff",
		"--find-renames", "--dst-prefix=", "--output-indicator-new=>", "--merge-base", "--end-of-options", base, "--")
	if err != nil {
		return nil, err
	}
	r := &repository{tracked: map[string]bool{}, changed: map[string]ranges{}}
	for file := range strings.SplitSeq(files, "\x00") {
		r.tracked[file] = true
	}
	file := ""
	for _, m := range fileOrHunk.FindAllStringSubmatch(diff, -1) {
		if m[1] != "" {
			file = m[1]
			if unquoted, err := strconv.Unquote(file); err == nil {
				file = unquoted
			}
			continue
		}
		first, _ := strconv.Atoi(m[2])
		count := 1
		if m[3] != "" {
			count, _ = strconv.Atoi(m[3])
		}
		if count > 0 {
			r.changed[file] = append(r.changed[file], lineRange{first, first + count - 1})
		}
	}
	return r, nil
}

func git(dir string, args ...string) (string, error) {
	out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		err = fmt.Errorf("git: %s", strings.TrimSpace(string(exit.Stderr)))
	}
	return string(out), err
}
