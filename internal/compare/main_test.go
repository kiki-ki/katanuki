package main

import "testing"

func TestSummary(t *testing.T) {
	const same = "docs/a.md:9:1: ask: \"適宜\": いつか [vague]\n"
	before := same + "docs/a.md:1:1: fix: \"存在し\" -> \"あら\" [verb]\ndocs/a.md:2:1: fix: \"[a]: b\" -> \"あら\" [verb]\n"
	after := same + "docs/a.md:1:1: suggest: \"存在し\" -> \"ある\" (cannot inflect) [verb]\n"
	want := "-2     +0     fix verb\n-0     +1     suggest verb\n"
	if got := summary(before, after); got != want {
		t.Errorf("got:\n%swant:\n%s", got, want)
	}
	if got := summary(same, same); got != "no finding changed\n" {
		t.Errorf("without a difference: %s", got)
	}
}
