package rule

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"

	"go.yaml.in/yaml/v3"

	"github.com/kiki-ki/katanuki/presets"
)

const File = "katanuki.yaml"

const version = 1

func Load(dir string) ([]Rule, error) {
	path, err := find(dir)
	if err != nil {
		return nil, err
	}
	rules, err := load(path, nil)
	if err == nil && len(rules) == 0 {
		err = &Error{Place: Place{File: path}, Message: "no rules"}
	}
	return rules, err
}

func find(dir string) (string, error) {
	dir, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	for {
		path := filepath.Join(dir, File)
		_, err := os.Stat(path)
		if err == nil {
			return path, nil
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return presets.Standard, nil
		}
		dir = parent
	}
}

func load(path string, parents []string) ([]Rule, error) {
	if slices.Contains(parents, path) {
		return nil, &Error{Place: Place{File: path}, Message: "extends refers back to this file"}
	}
	source, preset := presets.Sources[path]
	if !preset {
		var err error
		if source, err = os.ReadFile(path); err != nil {
			return nil, err
		}
	}
	f, err := parse(source)
	if err != nil {
		return nil, Locate(err, Place{File: path}, "")
	}
	var rules []Rule
	for _, name := range f.extends {
		if _, preset := presets.Sources[name]; !preset {
			name = filepath.Join(filepath.Dir(path), name)
		}
		base, err := load(name, append(slices.Clone(parents), path))
		if err != nil {
			return nil, err
		}
		if rules, err = merge(rules, base); err != nil {
			return nil, err
		}
	}
	for i := range f.rules {
		f.rules[i].Place.File = path
	}
	return merge(rules, f.rules)
}

var errNoVersion = fmt.Errorf("write version: %d at the top", version)

var syntaxError = regexp.MustCompile(`^yaml: (?:line (\d+): )?(.*)$`)

func parse(source []byte) (file, error) {
	var doc yaml.Node
	if err := yaml.Unmarshal(source, &doc); err != nil {
		e := &Error{Message: err.Error()}
		if m := syntaxError.FindStringSubmatch(e.Message); m != nil {
			e.Line, _ = strconv.Atoi(m[1])
			e.Message = m[2]
		}
		return file{}, e
	}
	if len(doc.Content) == 0 {
		return file{}, errNoVersion
	}
	return readFile(doc.Content[0])
}

func merge(base, over []Rule) ([]Rule, error) {
	for _, r := range over {
		at := slices.IndexFunc(base, func(b Rule) bool { return b.ID == r.ID })
		switch {
		case r.disabled && at < 0:
			return nil, &Error{Place: r.Place, Rule: r.ID, Message: "there is no such rule to turn off"}
		case r.disabled:
			base = slices.Delete(base, at, at+1)
		case at < 0:
			base = append(base, r)
		default:
			base[at] = r
		}
	}
	return base, nil
}
