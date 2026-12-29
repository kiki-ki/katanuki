package rule

import (
	"path"
	"path/filepath"
	"strings"

	"go.yaml.in/yaml/v3"
)

type ignored struct{ dir, pattern string }

func readIgnore(n *yaml.Node) ([]ignored, error) {
	patterns, err := readTexts(n)
	if err != nil {
		return nil, err
	}
	list := make([]ignored, len(patterns))
	for i, p := range patterns {
		if strings.Contains(p, "**") {
			return nil, at(n, "write each folder instead of ** in %s", Quote(p))
		}
		if _, err := path.Match(p, ""); err != nil {
			return nil, at(n, "cannot read the pattern %s", Quote(p))
		}
		list[i].pattern = path.Clean(p)
	}
	return list, nil
}

func (c Config) Ignores(file string) (bool, error) {
	file, err := filepath.Abs(file)
	if err != nil {
		return false, err
	}
	for _, x := range c.ignore {
		rel, err := filepath.Rel(x.dir, file)
		if err != nil {
			return false, err
		}
		for p := filepath.ToSlash(rel); p != "." && p != ".."; p = path.Dir(p) {
			if ok, _ := path.Match(x.pattern, p); ok {
				return true, nil
			}
		}
	}
	return false, nil
}
