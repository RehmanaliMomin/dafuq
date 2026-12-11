package rules

func init() {
	Register(Rule{
		Name: "php_s",
		Match: forAppAtLeast(func(c *Command) bool {
			parts := c.ScriptParts()
			return contains(parts, "-s") && parts[len(parts)-1] != "-s"
		}, 2, "php"),
		GetNewCommand: func(c *Command) []string {
			return one(replaceArgument(c.Script, "-s", "-S"))
		},
	})
}
