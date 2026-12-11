package rules

import (
	"regexp"
	"strings"
)

var (
	yarnCommandNotFoundRe = regexp.MustCompile(`error Command "(.*)" not found.`)
	// npm_commands: npm commands with a different yarn name.
	yarnCommandNotFoundNpmCommands = map[string]string{"require": "add"}
)

// yarnCommandNotFoundTasks is _get_all_tasks (parses `yarn --help`).
func yarnCommandNotFoundTasks() []string {
	out, _, _ := Sys.Run("yarn", "--help")
	var tasks []string
	shouldYield := false
	for _, line := range readLines(out) {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "Commands:") {
			shouldYield = true
			continue
		}
		if shouldYield && strings.Contains(line, "- ") {
			f := strings.Split(line, " ")
			tasks = append(tasks, f[len(f)-1])
		}
	}
	return tasks
}

func init() {
	Register(Rule{
		Name: "yarn_command_not_found",
		Match: forApp(func(c *Command) bool {
			return yarnCommandNotFoundRe.MatchString(c.Output)
		}, "yarn"),
		GetNewCommand: func(c *Command) []string {
			m := yarnCommandNotFoundRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			misspelled := m[1]
			if yarnCmd, ok := yarnCommandNotFoundNpmCommands[misspelled]; ok {
				return one(replaceArgument(c.Script, misspelled, yarnCmd))
			}
			return replaceCommand(c, misspelled, yarnCommandNotFoundTasks())
		},
	})
}
