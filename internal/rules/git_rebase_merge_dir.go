package rules

import "strings"

func init() {
	Register(Rule{
		Name: "git_rebase_merge_dir",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Script, " rebase") &&
				strings.Contains(c.Output, "It seems that there is already a rebase-merge directory") &&
				strings.Contains(c.Output, "I wonder if you are in the middle of another rebase")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			cmds := []string{"git rebase --continue", "git rebase --abort", "git rebase --skip"}
			lines := strings.Split(c.Output, "\n")
			if len(lines) < 4 {
				return nil // Python raises IndexError
			}
			cmds = append(cmds, strings.TrimSpace(lines[len(lines)-4]))
			return getCloseMatchesN(c.Script, cmds, 4, 0)
		}),
	})
}
