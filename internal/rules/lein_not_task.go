package rules

import (
	"regexp"
	"strings"
)

var leinNotTaskRe = regexp.MustCompile(`'([^']*)' is not a task`)

func init() {
	Register(Rule{
		Name: "lein_not_task",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return strings.HasPrefix(c.Script, "lein") &&
				strings.Contains(c.Output, "is not a task. See 'lein help'") &&
				strings.Contains(c.Output, "Did you mean this?")
		}, "lein")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			m := leinNotTaskRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			news := getAllMatchedCommands(c.Output, "Did you mean this?")
			return replaceCommand(c, m[1], news)
		}),
	})
}
