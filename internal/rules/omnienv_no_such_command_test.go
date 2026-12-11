package rules

import "strings"

func init() {
	// The test sets Popen().stdout.readlines.return_value to a list of
	// bytes objects (recorded as their reprs, e.g. "b'install'").
	parityHooks["thefuck.rules.omnienv_no_such_command.Popen"] = func(v any) bool {
		rv, ok := mockReturn(v)
		if !ok {
			return false
		}
		stdout, ok := mockChild(rv, "stdout")
		if !ok {
			return false
		}
		rl, ok := mockChild(stdout, "readlines")
		if !ok {
			return false
		}
		lines, ok := mockReturn(rl)
		arr, ok2 := lines.([]any)
		if !ok || !ok2 {
			return false
		}
		var b strings.Builder
		for _, l := range arr {
			s, ok := mockText(l)
			if !ok || !strings.HasPrefix(s, "b'") || !strings.HasSuffix(s, "'") || strings.Contains(s, `\`) {
				return false
			}
			b.WriteString(s[2:len(s)-1] + "\n")
		}
		out := b.String()
		Sys.Run = func(string, ...string) (string, string, error) { return out, "", nil }
		return true
	}
}
