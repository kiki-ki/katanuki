package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"

	"github.com/kiki-ki/katanuki/internal/rule"
)

type options struct {
	exprs []string
	base  string
}

const anyNumber = -1

// withoutValue is what the flag package passes for a flag without a value.
const withoutValue = "true"

var mostArguments = map[string]int{
	"check": anyNumber, "fix": anyNumber, "find": anyNumber,
	"rules": 1, "test": 0, "--skill": 0, "--version": 0,
}

func (a *app) parse(command string, args []string) (o options, rest []string, err error) {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	switch command {
	case "check", "fix":
		flags.Func("e", "", func(value string) error {
			o.exprs = append(o.exprs, value)
			return nil
		})
		fallthrough
	case "find":
		a.asJSON = slices.Contains(args, "--json") || slices.Contains(args, "-json")
		flags.BoolVar(&a.asJSON, "json", a.asJSON, "")
		flags.BoolFunc("changed", "", func(value string) error {
			switch o.base = value; value {
			case "":
				return errors.New("no commit to compare with")
			case withoutValue:
				o.base = "HEAD"
			}
			return nil
		})
	}
	if textOnStdout := command == "fix" && slices.Contains(args, "-"); textOnStdout {
		a.report = a.err
	}
	if rest, err = parseFlags(flags, args); err != nil {
		return o, nil, err
	}
	if most := mostArguments[command]; most != anyNumber && len(rest) > most {
		return o, nil, fmt.Errorf("unexpected argument %s; see katanuki --help", rule.Quote(rest[most]))
	}
	return o, rest, nil
}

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
