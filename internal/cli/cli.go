package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"regexp"
	"slices"
	"strings"

	"github.com/kiki-ki/katanuki/internal/rule"
)

const guide = `# katanuki

Proofread Japanese text with the rules in effect, listed at the end.

1. Read the usage and the kinds of findings: katanuki --help
2. Check the text: katanuki check --changed FILE
3. Handle the findings and check again. Tell the user why you left any as they are.

When the user states a preference for wording, add a rule to katanuki.yaml and run katanuki test.
Follow the schema: https://raw.githubusercontent.com/kiki-ki/katanuki/%s/katanuki.schema.json

## Rules in effect

`

var released = regexp.MustCompile(`^\d+\.\d+\.\d+$`)

var usage = fmt.Sprintf(`katanuki is a linter that proofreads Japanese text.

Usage:
  katanuki check FILE...        show what breaks the rules
  katanuki fix FILE...          fix what is safe to fix, and show the rest
  katanuki find WORD FILE...    find a word in any inflected form
  katanuki rules [WORD|ID]      list the rules in effect
  katanuki test                 check the examples of the rules
  katanuki --skill              print the guide for agents
  katanuki --version

FILE can also be a directory, or - for standard input.
In a directory, .md and .txt files are read.

Options for check, fix and find:
  --changed                  look only at lines changed since the last commit in git
  --changed=main             look only at lines changed since the branch left main
  --json                     print {"findings": [...]}, or {"error": {...}}, as JSON

Options for check and fix:
  -e '確認する: 確かめる'    use this rule instead of the rules in effect; can be repeated

Kinds of findings:
%s
Exit codes: 0 for no findings, 1 for findings, 2 for an error. find exits with 0 when it finds the word.

Agents: run katanuki --skill first if you have not read the guide.
`, describeKinds())

type app struct {
	in       io.Reader
	stdin    []byte
	configs  map[string]rule.Config
	out, err io.Writer
	asJSON   bool
	report   io.Writer
}

func Run(args []string, version string, in io.Reader, out, errOut io.Writer) (exitCode int) {
	a := &app{in: in, out: out, err: errOut, report: out}
	found, err := a.run(args, version)
	switch {
	case err != nil:
		a.fail(err)
		return 2
	case found:
		return 1
	}
	return 0
}

func (a *app) run(args []string, version string) (bool, error) {
	if len(args) == 0 {
		return false, errors.New("no command; see katanuki --help")
	}
	command, args := args[0], args[1:]
	if slices.Contains([]string{"--help", "-h", "help"}, command) {
		fmt.Fprint(a.out, usage)
		return false, nil
	}
	if _, known := mostArguments[command]; !known {
		return false, fmt.Errorf("unknown command %s; see katanuki --help", rule.Quote(command))
	}
	o, args, err := a.parse(command, args)
	if errors.Is(err, flag.ErrHelp) {
		fmt.Fprint(a.out, usage)
		return false, nil
	}
	if err != nil {
		return false, err
	}
	switch command {
	case "--version":
		fmt.Fprintln(a.out, "katanuki", version)
		return false, nil
	case "--skill":
		return false, a.guide(version)
	case "rules":
		return false, a.rules(strings.Join(args, ""))
	case "test":
		return a.test()
	}
	return a.scan(command, o, args)
}

func (a *app) guide(version string) error {
	config, err := rule.Load(".")
	if err != nil {
		return err
	}
	ref := "main"
	if released.MatchString(version) {
		ref = "v" + version
	}
	fmt.Fprintf(a.out, guide, ref)
	for _, r := range config.Rules {
		fmt.Fprintln(a.out, "-", describe(r))
	}
	return nil
}

func (a *app) rules(word string) error {
	config, err := rule.Load(".")
	if err != nil {
		return err
	}
	found := false
	for _, r := range config.Rules {
		if line := describe(r).String(); strings.Contains(line, word) {
			found = true
			fmt.Fprintf(a.out, "%s: %s\n", r.Place, line)
		}
	}
	if !found {
		return fmt.Errorf("no rule contains %s", rule.Quote(word))
	}
	return nil
}

func (a *app) test() (bool, error) {
	config, err := rule.Load(".")
	if err != nil {
		return false, err
	}
	var w worker
	defer w.close()
	examples, failed := 0, 0
	for _, r := range config.Rules {
		e, err := w.compile([]rule.Rule{r})
		if err != nil {
			return false, err
		}
		for _, x := range r.Examples {
			examples++
			found, err := e.Check(x.From, false)
			if err != nil {
				return false, err
			}
			var got []string
			for _, f := range found {
				for _, s := range f.Suggestions {
					got = append(got, x.From[:f.Start]+s+x.From[f.End:])
				}
			}
			if !slices.Contains(got, x.To) {
				failed++
				fmt.Fprintf(a.out, "%s: %s\n", r.Place, entry{kind: "fail", texts: []string{x.From}, candidates: got, note: "want " + rule.Quote(x.To), rule: r.ID})
			}
		}
	}
	fmt.Fprintln(a.out, summarize(count{"rules", len(config.Rules)}, count{"examples", examples}, count{"failed", failed}))
	return failed > 0, nil
}
