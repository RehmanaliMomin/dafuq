package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_two_dashes",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Output, "error: did you mean `") &&
				strings.Contains(c.Output, "` (with two dashes ?)")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			f := strings.Split(c.Output, "`")
			if len(f) < 2 {
				return nil // Python raises IndexError
			}
			to := f[1]
			from := to
			if r := []rune(to); len(r) > 0 {
				from = string(r[1:])
			}
			return one(replaceArgument(c.Script, from, to))
		}),
	})
}
