package rules

import "regexp"

// longFormHelpPattern matches a suggested help command in the tool output.
const longFormHelpPattern = `(?:Run|Try) '([^']+)'(?: or '[^']+')? for (?:details|more information).`

var (
	longFormHelpRe  = regexp.MustCompile(longFormHelpPattern)
	longFormHelpReI = regexp.MustCompile(`(?i)` + longFormHelpPattern)
)

func init() {
	Register(Rule{
		Name: "long_form_help",
		Match: func(c *Command) bool {
			return longFormHelpReI.MatchString(c.Output) || containsAny(c.Output, "--help")
		},
		GetNewCommand: func(c *Command) []string {
			if longFormHelpRe.MatchString(c.Output) {
				return one(longFormHelpReI.FindStringSubmatch(c.Output)[1])
			}
			return one(replaceArgument(c.Script, "-h", "--help"))
		},
		Priority: 5000,
	})
}
