package rules

import (
	"reflect"
	"testing"
)

func TestCpp11(t *testing.T) {
	r := Get("cpp11")
	const gccErr = "error: #error This file requires compiler and library support for the " +
		"ISO C++ 2011 standard. This support must be enabled with the -std=c++11 or -std=gnu++11 compiler options."
	matches := []struct {
		script, output string
		want           bool
	}{
		{"g++ foo.cpp", gccErr, true},
		{"clang++ foo.cpp", "warning: 'auto' type specifier is a C++11 extension [-Wc++11-extensions]", true},
		{"g++ foo.cpp", "foo.cpp:1:1: error: expected unqualified-id", false},
		{"gcc foo.cpp", gccErr, false},
		{"clang foo.cpp", "[-Wc++11-extensions]", false},
	}
	for _, m := range matches {
		if got := r.Match(NewCommand(m.script, m.output)); got != m.want {
			t.Errorf("match(%q, %q) = %v, want %v", m.script, m.output, got, m.want)
		}
	}
	got := r.GetNewCommand(NewCommand("g++ foo.cpp", gccErr))
	if want := []string{"g++ foo.cpp -std=c++11"}; !reflect.DeepEqual(got, want) {
		t.Errorf("get_new_command = %q, want %q", got, want)
	}
	if r.Priority != DefaultPriority || !r.RequiresOutput() || !r.EnabledByDefault() {
		t.Errorf("unexpected rule attributes: %+v", r)
	}
}
