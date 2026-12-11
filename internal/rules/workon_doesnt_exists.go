package rules

import "path/filepath"

// workonDoesntExistsAllEnvironmentsDefault is _get_all_environments: the
// directories inside ~/.virtualenvs.
func workonDoesntExistsAllEnvironmentsDefault() []string {
	root := Sys.ExpandUser("~/.virtualenvs")
	if !Sys.IsDir(root) {
		return nil
	}
	names, err := Sys.ListDir(root)
	if err != nil {
		return nil
	}
	var envs []string
	for _, n := range names {
		if Sys.IsDir(filepath.Join(root, n)) {
			envs = append(envs, n)
		}
	}
	return envs
}

// workonDoesntExistsAllEnvironments is overridable by the parity tests.
var workonDoesntExistsAllEnvironments = workonDoesntExistsAllEnvironmentsDefault

func init() {
	Register(Rule{
		Name: "workon_doesnt_exists",
		Match: forApp(func(c *Command) bool {
			parts := c.ScriptParts()
			return len(parts) >= 2 && !contains(workonDoesntExistsAllEnvironments(), parts[1])
		}, "workon"),
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) < 2 {
				return nil
			}
			misspelled := parts[1]
			createNew := "mkvirtualenv " + misspelled
			available := workonDoesntExistsAllEnvironments()
			if len(available) > 0 {
				return append(replaceCommand(c, misspelled, available), createNew)
			}
			return one(createNew)
		},
	})
}
