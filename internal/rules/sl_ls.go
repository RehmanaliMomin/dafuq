package rules

// sl_ls: typing really fast, `ls` comes out as `sl`.
func init() {
	Register(Rule{
		Name: "sl_ls",
		Match: func(c *Command) bool {
			return c.Script == "sl"
		},
		GetNewCommand: func(c *Command) []string {
			return one("ls")
		},
	})
}
