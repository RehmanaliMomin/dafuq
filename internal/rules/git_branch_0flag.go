package rules

import (
	"strings"
	"unicode/utf8"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// gitBranch0flagFirst is thefuck's first_0flag: the first two-character
// argument starting with "0" (e.g. "0d" typed instead of "-d").
func gitBranch0flagFirst(parts []string) string {
	for _, p := range parts {
		if utf8.RuneCountInString(p) == 2 && strings.HasPrefix(p, "0") {
			return p
		}
	}
	return ""
}

func init() {
	Register(Rule{
		Name: "git_branch_0flag",
		Match: gitSupport(func(c *Command) bool {
			parts := c.ScriptParts()
			return len(parts) > 1 && parts[1] == "branch" && gitBranch0flagFirst(parts) != ""
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			branchName := gitBranch0flagFirst(c.ScriptParts())
			if branchName == "" {
				return nil
			}
			fixedFlag := strings.ReplaceAll(branchName, "0", "-")
			fixedScript := strings.ReplaceAll(c.Script, branchName, fixedFlag)
			if strings.Contains(c.Output, "A branch named '") && strings.Contains(c.Output, "' already exists.") {
				return one(shells.Current.And("git branch -D "+branchName, fixedScript))
			}
			return one(fixedScript)
		}),
	})
}
