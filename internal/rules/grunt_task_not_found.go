package rules

import (
	"regexp"
	"strings"
)

var gruntTaskNotFoundRe = regexp.MustCompile(`Warning: Task "(.*)" not found.`)

// gruntTaskNotFoundAllTasks is thefuck's _get_all_tasks: parses
// `grunt --help`.
func gruntTaskNotFoundAllTasks() []string {
	stdout, _, _ := Sys.Run("grunt", "--help")
	var out []string
	should := false
	for _, line := range readLines(stdout) {
		line = strings.TrimSpace(line)
		if strings.Contains(line, "Available tasks") {
			should = true
			continue
		}
		if should && line == "" {
			return out
		}
		if strings.Contains(line, "  ") {
			out = append(out, strings.Split(line, " ")[0])
		}
	}
	return out
}

func init() {
	Register(Rule{
		Name: "grunt_task_not_found",
		Match: forApp(func(c *Command) bool {
			return gruntTaskNotFoundRe.MatchString(c.Output)
		}, "grunt"),
		GetNewCommand: func(c *Command) []string {
			m := gruntTaskNotFoundRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			misspelled := strings.Split(m[1], ":")[0]
			fixed := getClosest(misspelled, gruntTaskNotFoundAllTasks(), 0.6, true)
			if fixed == "" {
				return nil // thefuck raises IndexError on an empty task list
			}
			return one(strings.ReplaceAll(c.Script, " "+misspelled, " "+fixed))
		},
	})
}
