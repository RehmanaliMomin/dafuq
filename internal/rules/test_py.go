package rules

import "strings"

// test.py: running `test.py` (not found) most likely meant pytest.
func init() {
	Register(Rule{
		Name: "test.py",
		Match: func(c *Command) bool {
			return c.Script == "test.py" && strings.Contains(c.Output, "not found")
		},
		GetNewCommand: func(c *Command) []string {
			return one("pytest")
		},
		// Comes before the python_command rule.
		Priority: 900,
	})
}
