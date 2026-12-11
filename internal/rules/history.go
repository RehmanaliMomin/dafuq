package rules

func init() {
	Register(Rule{
		Name: "history",
		Match: func(c *Command) bool {
			return len(getCloseMatches(c.Script, Sys.HistoryWithoutCurrent(c), 0.6)) > 0
		},
		GetNewCommand: func(c *Command) []string {
			hist := Sys.HistoryWithoutCurrent(c)
			if len(hist) == 0 {
				return nil // thefuck: IndexError in get_closest
			}
			return one(getClosest(c.Script, hist, 0.6, true))
		},
		Priority: 9999,
	})
}
