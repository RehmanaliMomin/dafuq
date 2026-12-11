package rules

// cd_cs redirects cs to cd when there is a typo.
func init() {
	Register(Rule{
		Name: "cd_cs",
		Match: func(c *Command) bool {
			parts := c.ScriptParts()
			return len(parts) > 0 && parts[0] == "cs"
		},
		GetNewCommand: func(c *Command) []string {
			if len(c.Script) < 2 {
				return one("cd")
			}
			return one("cd" + c.Script[2:])
		},
		Priority: 900,
	})
}
