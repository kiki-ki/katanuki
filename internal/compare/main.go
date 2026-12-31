package main

import (
	_ "embed"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
)

//go:embed katanuki.yaml
var rules []byte

var finding = regexp.MustCompile(`: (\w+): .* \[(.+)\]$`)

func main() {
	log.SetFlags(0)
	if len(os.Args) != 5 {
		log.Fatal("usage: compare BASE_PROGRAM HEAD_PROGRAM DOCUMENTS TARGET_DIR")
	}
	if err := compare(os.Args[1], os.Args[2], os.Args[3], os.Args[4]); err != nil {
		log.Fatal(err)
	}
}

func compare(base, head, documents, target string) error {
	if err := os.RemoveAll(target); err != nil {
		return err
	}
	var before, after string
	var beforeErr, afterErr error
	var wait sync.WaitGroup
	wait.Go(func() { before, beforeErr = checkAndFix(base, documents, filepath.Join(target, "base")) })
	wait.Go(func() { after, afterErr = checkAndFix(head, documents, filepath.Join(target, "head")) })
	wait.Wait()
	if err := errors.Join(beforeErr, afterErr); err != nil {
		return err
	}
	fmt.Print(summary(before, after))
	return nil
}

func checkAndFix(program, documents, dir string) (findings string, err error) {
	if err := os.CopyFS(filepath.Join(dir, "docs"), os.DirFS(documents)); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "katanuki.yaml"), rules, 0o600); err != nil {
		return "", err
	}
	if findings, err = katanuki(program, "check", dir); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "findings.txt"), []byte(findings), 0o600); err != nil {
		return "", err
	}
	_, err = katanuki(program, "fix", dir)
	return findings, err
}

func katanuki(program, command, dir string) (string, error) {
	program, err := filepath.Abs(program)
	if err != nil {
		return "", err
	}
	cmd := exec.Command(program, command, "docs")
	cmd.Dir = dir
	out, err := cmd.Output()
	if exit := (*exec.ExitError)(nil); errors.As(err, &exit) {
		if exit.ExitCode() == 1 {
			return string(out), nil
		}
		return "", fmt.Errorf("%s: %w: %s", cmd, err, exit.Stderr)
	}
	return string(out), err
}

func summary(before, after string) string {
	surplus := map[string]int{}
	for line := range strings.Lines(before) {
		surplus[line]--
	}
	for line := range strings.Lines(after) {
		surplus[line]++
	}
	type change struct{ gone, added int }
	changes := map[string]change{}
	for line, n := range surplus {
		if n == 0 {
			continue
		}
		kind := strings.Join(finding.FindStringSubmatch(strings.TrimSpace(line))[1:], " ")
		c := changes[kind]
		c.gone += max(0, -n)
		c.added += max(0, n)
		changes[kind] = c
	}
	if len(changes) == 0 {
		return "no finding changed\n"
	}
	var b strings.Builder
	for _, kind := range slices.Sorted(maps.Keys(changes)) {
		fmt.Fprintf(&b, "-%-5d +%-5d %s\n", changes[kind].gone, changes[kind].added, kind)
	}
	return b.String()
}
