package rule

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"go.yaml.in/yaml/v3"

	"github.com/kiki-ki/katanuki/presets"
)

const File = "katanuki.yaml"

const (
	standard = "standard"
	version  = 1
)

func Load(dir string) ([]Rule, error) {
	path, err := find(dir)
	if err != nil {
		return nil, err
	}
	rules, err := load(path, nil)
	if err == nil && len(rules) == 0 {
		err = fmt.Errorf("%s: 規則がない", path)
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
			return standard, nil
		}
		dir = parent
	}
}

func load(path string, parents []string) ([]Rule, error) {
	if slices.Contains(parents, path) {
		return nil, fmt.Errorf("%s: extends が循環している", path)
	}
	source, err := presets.Standard, error(nil)
	if path != standard {
		source, err = os.ReadFile(path)
	}
	if err != nil {
		return nil, err
	}
	var f file
	d := yaml.NewDecoder(bytes.NewReader(source))
	d.KnownFields(true)
	if err := d.Decode(&f); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if f.Version != version {
		return nil, fmt.Errorf("%s: 先頭に version: %d を書く", path, version)
	}
	var rules []Rule
	for _, name := range f.Extends {
		if name != standard {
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
	own := slices.Concat(f.Style, styles(f.Rules))
	for i := range own {
		own[i].Place = fmt.Sprintf("%s:%d", path, own[i].line)
	}
	return merge(rules, own)
}

func merge(base, over []Rule) ([]Rule, error) {
	for _, r := range over {
		at := slices.IndexFunc(base, func(b Rule) bool { return b.ID == r.ID })
		switch {
		case r.disabled && at < 0:
			return nil, fmt.Errorf("%s: 外す規則が見つからない: %s", r.Place, r.ID)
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
