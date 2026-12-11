package rules

import (
	"regexp"
	"strings"
)

var (
	// thefuck: (?<=Invalid choice: ')(.*)(?=', maybe you meant:) -- the
	// lookarounds become literal context around a capture group.
	awsCliInvalidChoiceRe = regexp.MustCompile(`Invalid choice: '(.*)', maybe you meant:`)
	awsCliOptionsRe       = regexp.MustCompile(`(?m)^\s*\*\s(.*)`)
)

func init() {
	Register(Rule{
		Name: "aws_cli",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "usage:") &&
				strings.Contains(c.Output, "maybe you meant:")
		}, "aws"),
		GetNewCommand: func(c *Command) []string {
			m := awsCliInvalidChoiceRe.FindStringSubmatch(c.Output)
			if m == nil {
				return nil
			}
			mistake := m[1]
			var out []string
			for _, o := range awsCliOptionsRe.FindAllStringSubmatch(c.Output, -1) {
				out = append(out, replaceArgument(c.Script, mistake, o[1]))
			}
			return out
		},
	})
}
