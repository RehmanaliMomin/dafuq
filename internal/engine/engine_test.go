package engine

import (
	"testing"

	"github.com/RehmanaliMomin/dafuq/internal/config"
	"github.com/RehmanaliMomin/dafuq/internal/rules"
)

func TestOrganize(t *testing.T) {
	got := Organize([]Candidate{
		{Script: "b", Priority: 3000},
		{Script: "a", Priority: 100},
		{Script: "b", Priority: 50},
		{Script: "c", Priority: 2000},
		{Script: "a", Priority: 200},
	})
	want := []string{"b", "a", "c"}
	if len(got) != len(want) {
		t.Fatalf("%v", got)
	}
	for i := range want {
		if got[i].Script != want[i] {
			t.Fatalf("got %v", got)
		}
	}
}

func TestCorrectEndToEnd(t *testing.T) {
	s := config.Defaults()
	c := rules.NewCommand("git psuh", "git: 'psuh' is not a git command. See 'git --help'.\n\nThe most similar command is\n\tpush\n")
	cands := Correct(c, EnabledRules(s), nil)
	if len(cands) == 0 || cands[0].Script != "git push" {
		t.Fatalf("%+v", cands)
	}
	for _, x := range cands {
		if x.Script == c.Script {
			t.Fatal("identity candidate not filtered")
		}
	}
}

func TestPanickingRuleIsContained(t *testing.T) {
	r := &rules.Rule{Name: "boom", Match: func(*rules.Command) bool { panic("x") }, GetNewCommand: func(*rules.Command) []string { return nil }, Priority: 1}
	if got := Correct(rules.NewCommand("x", "y"), []Rule{{Rule: r, Priority: 1}}, nil); len(got) != 0 {
		t.Fatal(got)
	}
}

func TestNoOutputSkipsOutputRules(t *testing.T) {
	called := false
	r := &rules.Rule{Name: "needs", Match: func(*rules.Command) bool { called = true; return true }, GetNewCommand: func(*rules.Command) []string { return []string{"z"} }, Priority: 1}
	Correct(&rules.Command{Script: "x", NoOutput: true}, []Rule{{Rule: r, Priority: 1}}, nil)
	if called {
		t.Fatal("rule requiring output ran without output")
	}
}
