package rules

import (
	"strings"
)

// scmCorrectionPathToScm keeps thefuck's dict order (.git checked first).
var scmCorrectionPathToScm = [][2]string{
	{".git", "git"},
	{".hg", "hg"},
}

var scmCorrectionWrongPatterns = map[string]string{
	"git": "fatal: Not a git repository",
	"hg":  "abort: no repository found",
}

// scmCorrectionGetActualScmDefault is _get_actual_scm: the SCM whose
// metadata directory exists in the current directory, or "".
func scmCorrectionGetActualScmDefault() string {
	for _, p := range scmCorrectionPathToScm {
		if Sys.IsDir(p[0]) {
			return p[1]
		}
	}
	return ""
}

// scmCorrectionGetActualScm is overridable by the parity tests.
var scmCorrectionGetActualScm = scmCorrectionGetActualScmDefault

func init() {
	Register(Rule{
		Name: "scm_correction",
		Match: forApp(func(c *Command) bool {
			// KeyError in thefuck for e.g. /usr/bin/git: no match.
			pattern, ok := scmCorrectionWrongPatterns[c.ScriptParts()[0]]
			return ok && strings.Contains(c.Output, pattern) && scmCorrectionGetActualScm() != ""
		}, "git", "hg"),
		GetNewCommand: func(c *Command) []string {
			scm := scmCorrectionGetActualScm()
			if scm == "" {
				return nil
			}
			parts := c.ScriptParts()
			out := []string{scm}
			if len(parts) > 1 {
				out = append(out, parts[1:]...)
			}
			return one(strings.Join(out, " "))
		},
	})
}
