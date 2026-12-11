package rules

import (
	"fmt"
	"path/filepath"
	"strings"
)

// cdCorrectionMaxAllowedDiff is thefuck's MAX_ALLOWED_DIFF.
const cdCorrectionMaxAllowedDiff = 0.6

// cdCorrectionSubDirs lists the child directories of parent. ok is false
// when parent cannot be listed (os.listdir raising in thefuck).
func cdCorrectionSubDirs(parent string) ([]string, bool) {
	names, err := Sys.ListDir(parent)
	if err != nil {
		return nil, false
	}
	var out []string
	for _, n := range names {
		if Sys.IsDir(filepath.Join(parent, n)) {
			out = append(out, n)
		}
	}
	return out, true
}

func init() {
	Register(Rule{
		Name: "cd_correction",
		Match: sudoMatch(forApp(func(c *Command) bool {
			out := strings.ToLower(c.Output)
			return strings.HasPrefix(c.Script, "cd ") && containsAny(out,
				"no such file or directory", "cd: can't cd to", "does not exist")
		}, "cd")),
		// Rebuild the path by spellchecking each directory; fall back to
		// cd_mkdir when a component has no close enough match.
		GetNewCommand: sudoNew(func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) < 2 {
				return nil
			}
			dest := strings.Split(parts[1], "/")
			if dest[len(dest)-1] == "" {
				dest = dest[:len(dest)-1]
			}
			if len(dest) == 0 {
				return nil // thefuck: IndexError on dest[0]
			}
			var cwd string
			if dest[0] == "" {
				cwd = "/"
				dest = dest[1:]
			} else {
				wd, err := Sys.Getwd()
				if err != nil {
					return nil
				}
				cwd = wd
			}
			for _, directory := range dest {
				switch directory {
				case ".":
					continue
				case "..":
					cwd = filepath.Dir(cwd)
					continue
				}
				subs, ok := cdCorrectionSubDirs(cwd)
				if !ok {
					return nil
				}
				best := getCloseMatches(directory, subs, cdCorrectionMaxAllowedDiff)
				if len(best) > 0 {
					cwd = filepath.Join(cwd, best[0])
				} else {
					if r := Get("cd_mkdir"); r != nil {
						return r.GetNewCommand(c)
					}
					return nil
				}
			}
			return one(fmt.Sprintf("cd \"%s\"", cwd))
		}),
	})
}
