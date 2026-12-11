package rules

import (
	"reflect"
	"testing"
)

func TestCargo(t *testing.T) {
	r := Get("cargo")
	if r == nil {
		t.Fatal("cargo rule not registered")
	}
	if !r.Match(NewCommand("cargo", "")) {
		t.Error("cargo should match")
	}
	for _, s := range []string{"cargo build", "cargo run", "carg", ""} {
		if r.Match(NewCommand(s, "")) {
			t.Errorf("%q should not match", s)
		}
	}
	if got := r.GetNewCommand(NewCommand("cargo", "")); !reflect.DeepEqual(got, []string{"cargo build"}) {
		t.Errorf("got %q", got)
	}
	if !r.RequiresOutput() || !r.EnabledByDefault() || r.Priority != DefaultPriority {
		t.Error("unexpected rule metadata")
	}
}
