package rules

import "regexp"

var (
	unknownCommandBrokenRe = regexp.MustCompile(`([^:]*): Unknown command.*`)
	unknownCommandMeantRe  = regexp.MustCompile(`Did you mean ([^?]*)?`)
)

func init() {
	Register(Rule{
		Name: "unknown_command",
		Match: func(c *Command) bool {
			return unknownCommandBrokenRe.MatchString(c.Output) &&
				unknownCommandMeantRe.MatchString(c.Output)
		},
		GetNewCommand: func(c *Command) []string {
			broken := unknownCommandBrokenRe.FindStringSubmatch(c.Output)
			if broken == nil {
				return nil
			}
			var matched []string
			for _, m := range unknownCommandMeantRe.FindAllStringSubmatch(c.Output, -1) {
				matched = append(matched, m[1])
			}
			return replaceCommand(c, broken[1], matched)
		},
	})
}
