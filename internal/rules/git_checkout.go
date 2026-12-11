package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var gitCheckoutPathspecRe = regexp.MustCompile(`error: pathspec '([^']*)' did not match any file\(s\) known to git`)

// gitCheckoutBranches is thefuck's get_branches: local and remote branch
// names from `git branch -a`, without the remote prefix.
func gitCheckoutBranches() []string {
	stdout, _, _ := Sys.Run("git", "branch", "-a", "--no-color", "--no-column")
	var out []string
	for _, line := range readLines(stdout) {
		if strings.Contains(line, "->") { // remote HEAD like "remotes/origin/HEAD -> origin/master"
			continue
		}
		if strings.HasPrefix(line, "*") {
			if f := strings.Split(line, " "); len(f) > 1 {
				line = f[1]
			} else {
				continue // Python raises IndexError here
			}
		}
		if strings.HasPrefix(strings.TrimSpace(line), "remotes/") {
			f := strings.Split(line, "/")
			if len(f) > 2 {
				line = strings.Join(f[2:], "/")
			} else {
				line = ""
			}
		}
		out = append(out, strings.TrimSpace(line))
	}
	return out
}

func init() {
	Register(Rule{
		Name: "git_checkout",
		Match: gitSupport(func(c *Command) bool {
			return strings.Contains(c.Output, "did not match any file(s) known to git") &&
				!strings.Contains(c.Output, "Did you forget to 'git add'?")
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			m := gitCheckoutPathspecRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			missing := m[1]
			closest := getClosest(missing, gitCheckoutBranches(), 0.6, false)
			var cmds []string
			if closest != "" {
				cmds = append(cmds, replaceArgument(c.Script, missing, closest))
			}
			parts := c.ScriptParts()
			if len(parts) < 2 {
				return nil // Python raises IndexError
			}
			if parts[1] == "checkout" {
				cmds = append(cmds, replaceArgument(c.Script, "checkout", "checkout -b"))
			}
			if len(cmds) == 0 {
				cmds = append(cmds, shells.Current.And("git branch "+missing, c.Script))
			}
			return cmds
		}),
	})
}
