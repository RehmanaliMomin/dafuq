package rules

import (
	"regexp"
	"slices"
	"strings"
)

var (
	gitFlagAfterFilenameRe  = regexp.MustCompile(`fatal: bad flag '(.*?)' used after filename`)
	gitFlagAfterFilenameRe2 = regexp.MustCompile(`fatal: option '(.*?)' must come before non-option arguments`)
)

func gitFlagAfterFilenameMatch(c *Command) []string {
	if m := gitFlagAfterFilenameRe.FindStringSubmatch(c.Output); m != nil {
		return m
	}
	return gitFlagAfterFilenameRe2.FindStringSubmatch(c.Output)
}

func init() {
	Register(Rule{
		Name: "git_flag_after_filename",
		Match: gitSupport(func(c *Command) bool {
			return gitFlagAfterFilenameMatch(c) != nil
		}),
		GetNewCommand: gitSupport(func(c *Command) []string {
			parts := slices.Clone(c.ScriptParts())
			m := gitFlagAfterFilenameMatch(c)
			if m == nil {
				return nil
			}
			// find the bad flag
			badIdx := slices.Index(parts, m[1])
			if badIdx < 0 {
				return nil // Python raises ValueError
			}
			// find the filename
			fileIdx := -1
			for i := badIdx - 1; i >= 0; i-- {
				if parts[i] == "" {
					return nil // Python raises IndexError
				}
				if !strings.HasPrefix(parts[i], "-") {
					fileIdx = i
					break
				}
			}
			if fileIdx < 0 {
				return nil // Python raises UnboundLocalError
			}
			// swap them
			parts[badIdx], parts[fileIdx] = parts[fileIdx], parts[badIdx]
			return one(strings.Join(parts, " "))
		}),
	})
}
