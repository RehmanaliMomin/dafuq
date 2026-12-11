package rules

import (
	"regexp"
	"strings"
)

const (
	hostscliNoCommand = "Error: No such command"
	hostscliNoWebsite = "hostscli.errors.WebsiteImportError"
)

var hostscliMisspelledRe = regexp.MustCompile(`Error: No such command ".*"`)

func init() {
	Register(Rule{
		Name: "hostscli",
		Match: sudoMatch(forApp(func(c *Command) bool {
			return strings.Contains(c.Output, hostscliNoCommand) ||
				strings.Contains(c.Output, hostscliNoWebsite)
		}, "hostscli")),
		GetNewCommand: sudoNew(func(c *Command) []string {
			if strings.Contains(c.Output, hostscliNoWebsite) {
				return []string{"hostscli websites"}
			}
			// thefuck passes the whole matched error text as the broken word.
			loc := hostscliMisspelledRe.FindStringIndex(c.Output)
			if loc == nil {
				return nil
			}
			misspelled := c.Output[loc[0]:loc[1]]
			commands := []string{"block", "unblock", "websites", "block_all", "unblock_all"}
			return replaceCommand(c, misspelled, commands)
		}),
	})
}
