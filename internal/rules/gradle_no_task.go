package rules

import (
	"regexp"
	"strings"
)

var gradleNoTaskRe = regexp.MustCompile(`Task '(.*)' (is ambiguous|not found)`)

// gradleNoTaskAllTasks is thefuck's _get_all_tasks: parses `gradle tasks`.
func gradleNoTaskAllTasks(gradle string) []string {
	stdout, _, _ := Sys.Run(gradle, "tasks")
	var out []string
	should := false
	for _, line := range readLines(stdout) {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "----") {
			should = true
			continue
		}
		if line == "" {
			should = false
			continue
		}
		if should && !strings.HasPrefix(line, "All tasks runnable from root project") {
			out = append(out, strings.Split(line, " ")[0])
		}
	}
	return out
}

func init() {
	Register(Rule{
		Name: "gradle_no_task",
		Match: forApp(func(c *Command) bool {
			return gradleNoTaskRe.MatchString(c.Output)
		}, "gradle", "gradlew"),
		GetNewCommand: func(c *Command) []string {
			m := gradleNoTaskRe.FindStringSubmatch(c.Output)
			parts := c.ScriptParts()
			if m == nil || len(parts) == 0 {
				return nil
			}
			return replaceCommand(c, m[1], gradleNoTaskAllTasks(parts[0]))
		},
	})
}
