package rules

import (
	"regexp"
	"strings"
)

var gulpNotTaskRe = regexp.MustCompile(`Task '([\p{L}\p{N}_]+)' is not in your gulpfile`)

// gulpNotTaskTasks is thefuck's get_gulp_tasks (`gulp --tasks-simple`).
func gulpNotTaskTasks() []string {
	stdout, _, _ := Sys.Run("gulp", "--tasks-simple")
	var out []string
	for _, line := range readLines(stdout) {
		// line[:-1] drops the trailing newline (or last char).
		r := []rune(line)
		out = append(out, string(r[:len(r)-1]))
	}
	return out
}

func init() {
	Register(Rule{
		Name: "gulp_not_task",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "is not in your gulpfile")
		}, "gulp"),
		GetNewCommand: func(c *Command) []string {
			m := gulpNotTaskRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			return replaceCommand(c, m[1], gulpNotTaskTasks())
		},
	})
}
