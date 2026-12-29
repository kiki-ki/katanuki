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

var hunk = regexp.MustCompile(`(?m)^@@ -\S+ \+(\d+)(?:,(\d+))? @@`)

func changedLines(file, base string) (ranges, error) {
	if file == "-" {
		return nil, errors.New("--changed and --changed-since do not work with standard input")
	}
	git := func(args ...string) (string, error) {
		out, err := exec.Command("git", append([]string{"-C", filepath.Dir(file)}, args...)...).Output()
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			err = fmt.Errorf("git: %s", strings.TrimSpace(string(exit.Stderr)))
		}
		return string(out), err
	}
	path := "./" + filepath.Base(file)
	tracked, err := git("ls-files", "--", path)
	if err != nil {
		return nil, err
	}
	if tracked == "" {
		return everyLine, nil
	}
	diff, err := git("diff", "--unified=0", "--no-color", "--no-ext-diff", "--merge-base", "--end-of-options", base, "--", path)
	if err != nil {
		return nil, err
	}
	var r ranges
	for _, m := range hunk.FindAllStringSubmatch(diff, -1) {
		first, _ := strconv.Atoi(m[1])
		count := 1
		if m[2] != "" {
			count, _ = strconv.Atoi(m[2])
		}
		if count > 0 {
			r = append(r, lineRange{first, first + count - 1})
		}
	}
	return r, nil
}
