package rule

import (
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

type Place struct {
	File string `json:"file,omitempty"`
	Line int    `json:"line,omitempty"`
}

func (p Place) String() string {
	if p.Line == 0 {
		return p.File
	}
	return fmt.Sprintf("%s:%d", p.File, p.Line)
}

type Error struct {
	Place
	Rule    string `json:"rule,omitempty"`
	Message string `json:"message"`
}

func (e *Error) Error() string {
	var parts []string
	for _, s := range []string{e.String(), e.Rule, e.Message} {
		if s != "" {
			parts = append(parts, s)
		}
	}
	return strings.Join(parts, ": ")
}

var escape = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`)

func Quote(s string) string { return `"` + escape.Replace(s) + `"` }

func AsError(err error) *Error {
	if e, ok := errors.AsType[*Error](err); ok {
		return e
	}
	if e, ok := errors.AsType[*fs.PathError](err); ok {
		return &Error{Place: Place{File: e.Path}, Message: e.Err.Error()}
	}
	return &Error{Message: err.Error()}
}

func Locate(err error, at Place, id string) error {
	if err == nil {
		return nil
	}
	e := *AsError(err)
	if e.File == "" {
		e.File = at.File
	}
	if e.Line == 0 {
		e.Line = at.Line
	}
	if e.Rule == "" {
		e.Rule = id
	}
	return &e
}
