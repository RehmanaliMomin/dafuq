package rules

import (
	"regexp"
	"strings"
)

var (
	mvnUnknownLifecyclePhaseFailedRe    = regexp.MustCompile(`\[ERROR\] Unknown lifecycle phase "(.+)"`)
	mvnUnknownLifecyclePhaseAvailableRe = regexp.MustCompile(`Available lifecycle phases are: (.+) -> \[Help 1\]`)
)

func init() {
	Register(Rule{
		Name: "mvn_unknown_lifecycle_phase",
		Match: forApp(func(c *Command) bool {
			return mvnUnknownLifecyclePhaseAvailableRe.MatchString(c.Output) &&
				mvnUnknownLifecyclePhaseFailedRe.MatchString(c.Output)
		}, "mvn"),
		GetNewCommand: func(c *Command) []string {
			failed := mvnUnknownLifecyclePhaseFailedRe.FindStringSubmatch(c.Output)
			available := mvnUnknownLifecyclePhaseAvailableRe.FindStringSubmatch(c.Output)
			if available == nil || failed == nil {
				return []string{}
			}
			selected := getCloseMatches(failed[1], strings.Split(available[1], ", "), 0.6)
			return replaceCommand(c, failed[1], selected)
		},
	})
}
