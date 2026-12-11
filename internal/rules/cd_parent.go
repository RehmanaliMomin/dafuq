package rules

// cd_parent adds the missing space in `cd..`.
func init() {
	Register(Rule{
		Name:          "cd_parent",
		Match:         func(c *Command) bool { return c.Script == "cd.." },
		GetNewCommand: func(c *Command) []string { return one("cd ..") },
	})
}
