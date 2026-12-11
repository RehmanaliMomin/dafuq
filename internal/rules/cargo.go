package rules

func init() {
	Register(Rule{
		Name: "cargo",
		Match: func(c *Command) bool {
			return c.Script == "cargo"
		},
		GetNewCommand: func(c *Command) []string {
			return one("cargo build")
		},
	})
}
