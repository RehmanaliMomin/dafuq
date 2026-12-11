package rules

import "strings"

func init() {
	Register(Rule{
		Name: "cpp11",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "This file requires compiler and library support for the "+
				"ISO C++ 2011 standard.") ||
				strings.Contains(c.Output, "-Wc++11-extensions")
		}, "g++", "clang++"),
		GetNewCommand: func(c *Command) []string {
			return one(c.Script + " -std=c++11")
		},
	})
}
