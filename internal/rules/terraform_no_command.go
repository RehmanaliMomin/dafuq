package rules

import (
	"regexp"
	"strings"
)

var (
	// thefuck: (?<=Terraform has no command named ")([^"]+)(?="\.) and
	// (?<=Did you mean ")([^"]+)(?="\?) -- lookarounds become literal
	// context around group 1.
	terraformNoCommandMistakeRe = regexp.MustCompile(`Terraform has no command named "([^"]+)"\.`)
	terraformNoCommandFixRe     = regexp.MustCompile(`Did you mean "([^"]+)"\?`)
)

func init() {
	Register(Rule{
		Name: "terraform_no_command",
		Match: forApp(func(c *Command) bool {
			return terraformNoCommandMistakeRe.MatchString(c.Output) &&
				terraformNoCommandFixRe.MatchString(c.Output)
		}, "terraform"),
		GetNewCommand: func(c *Command) []string {
			mistake := terraformNoCommandMistakeRe.FindStringSubmatch(c.Output)
			fix := terraformNoCommandFixRe.FindStringSubmatch(c.Output)
			if mistake == nil || fix == nil {
				return nil
			}
			return one(strings.ReplaceAll(c.Script, mistake[1], fix[1]))
		},
	})
}
