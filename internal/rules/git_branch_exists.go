package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var gitBranchExistsRe = regexp.MustCompile(`fatal: A branch named '(.+)' already exists.`)

var gitBranchExistsTemplates = [][]string{
	{"git branch -d {0}", "git branch {0}"},
	{"git branch -d {0}", "git checkout -b {0}"},
	{"git branch -D {0}", "git branch {0}"},
	{"git branch -D {0}", "git checkout -b {0}"},
	{"git checkout {0}"},
}

func init() {
	Register(Rule{
		Name: "git_branch_exists",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Output, "fatal: A branch named '") &&
				strings.Contains(c.Output, "' already exists.")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			m := gitBranchExistsRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			branch := strings.ReplaceAll(m[1], "'", `\'`)
			var out []string
			for _, tpl := range gitBranchExistsTemplates {
				parts := make([]string, len(tpl))
				for i, p := range tpl {
					parts[i] = strings.ReplaceAll(p, "{0}", branch)
				}
				out = append(out, shells.Current.And(parts...))
			}
			return out
		}),
	})
}
