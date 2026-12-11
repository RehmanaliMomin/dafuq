package rules

import (
	"reflect"
	"testing"
)

func TestTestPy(t *testing.T) {
	r := Get("test.py")
	matches := []struct {
		script, output string
		want           bool
	}{
		{"test.py", "bash: test.py: command not found", true},
		{"test.py", "zsh: command not found: test.py", true},
		{"test.py", "", false},
		{"./test.py", "bash: ./test.py: not found", false},
		{"test.py --verbose", "bash: test.py: command not found", false},
	}
	for _, m := range matches {
		if got := r.Match(NewCommand(m.script, m.output)); got != m.want {
			t.Errorf("match(%q, %q) = %v, want %v", m.script, m.output, got, m.want)
		}
	}
	got := r.GetNewCommand(NewCommand("test.py", "bash: test.py: command not found"))
	if want := []string{"pytest"}; !reflect.DeepEqual(got, want) {
		t.Errorf("get_new_command = %q, want %q", got, want)
	}
	if r.Priority != 900 || !r.RequiresOutput() {
		t.Errorf("priority = %d requires_output = %v, want 900 true", r.Priority, r.RequiresOutput())
	}
}
