package rules

import (
	"regexp"
	"strings"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var gitAddPathspecRe = regexp.MustCompile(`error: pathspec '([^']*)' did not match any file\(s\) known to git.`)

// gitAddMissingFile is thefuck's _get_missing_file: the pathspec git
// complained about, if it exists on disk (ok=false when it doesn't).
func gitAddMissingFile(c *Command) (pathspec string, found, ok bool) {
	m := gitAddPathspecRe.FindStringSubmatch(c.Output)
	if m == nil {
		return "", false, false
	}
	if Sys.Exists(m[1]) {
		return m[1], true, true
	}
	return "", true, false
}

func init() {
	Register(Rule{
		Name: "git_add",
		Match: gitSupport(func(c *Command) bool {
			if !strings.Contains(c.Output, "did not match any file(s) known to git.") {
				return false
			}
			missing, _, ok := gitAddMissingFile(c)
			return ok && missing != ""
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			missing, found, ok := gitAddMissingFile(c)
			if !found {
				return nil
			}
			if !ok {
				missing = "None" // Python formats the None returned by _get_missing_file
			}
			return one(shells.Current.And("git add -- "+missing, c.Script))
		}),
	})
}
