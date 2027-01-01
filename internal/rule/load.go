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

const version = 2

type Config struct {
	Rules  []Rule
	ignore []ignored
}

func Load(dir string) (Config, error) {
	path, err := find(dir)
	if err != nil {
		return Config{}, err
	}
	c, err := load(path, nil)
	if err == nil && len(c.Rules) == 0 {
		err = &Error{Place: Place{File: path}, Message: "no rules"}
	}
	if err != nil {
		e := *AsError(err)
		e.File = fromHere(e.File)
		return c, &e
	}
	for i := range c.Rules {
		c.Rules[i].Place.File = fromHere(c.Rules[i].Place.File)
	}
	return c, nil
}

func fromHere(path string) string {
	here, err := filepath.Abs(".")
	if err != nil {
		return path
	}
	if short, err := filepath.Rel(here, path); err == nil {
		return short
	}
	return path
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

func load(path string, parents []string) (c Config, err error) {
	if slices.Contains(parents, path) {
		return c, &Error{Place: Place{File: path}, Message: "extends refers back to this file"}
	}
	source, preset := presets.Sources[path]
	if !preset {
		if source, err = os.ReadFile(path); err != nil {
			return c, err
		}
	}
	f, err := parse(source)
	if err != nil {
		return c, Locate(err, Place{File: path}, "")
	}
	for _, name := range f.extends {
		if _, preset := presets.Sources[name]; !preset {
			name = filepath.Join(filepath.Dir(path), name)
		}
		base, err := load(name, append(slices.Clone(parents), path))
		if err != nil {
			return c, err
		}
		c.ignore = append(c.ignore, base.ignore...)
		if c.Rules, err = merge(c.Rules, base.Rules); err != nil {
			return c, err
		}
	}
	for i := range f.rules {
		f.rules[i].Place.File = path
	}
	for _, x := range f.ignore {
		x.dir = filepath.Dir(path)
		c.ignore = append(c.ignore, x)
	}
	c.Rules, err = merge(c.Rules, f.rules)
	return c, err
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
