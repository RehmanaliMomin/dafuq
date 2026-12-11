package rules

import (
	"regexp"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// thefuck's apt_get rule asks Ubuntu's CommandNotFound python module which
// packages provide an executable. dafuq queries the same database through
// its command-line front-end, /usr/lib/command-not-found.
const aptGetCommandNotFound = "/usr/lib/command-not-found"

var aptGetInstallRe = regexp.MustCompile(`(?m)^\s*(?:sudo )?apt(?:-get)? install ([^\s]+)`)

// aptGetPackagesDefault lists the packages providing executable (thefuck's
// _get_packages, reduced to the package names).
func aptGetPackagesDefault(executable string) []string {
	out, errOut, _ := Sys.Run(aptGetCommandNotFound, "--ignore-installed", executable)
	var pkgs []string
	for _, m := range aptGetInstallRe.FindAllStringSubmatch(out+"\n"+errOut, -1) {
		pkgs = append(pkgs, m[1])
	}
	return pkgs
}

// aptGetPackages is overridable for tests (thefuck mocks _get_packages).
var aptGetPackages = aptGetPackagesDefault

func aptGetExecutable(c *Command) string {
	parts := c.ScriptParts()
	if len(parts) == 0 {
		return ""
	}
	if parts[0] == "sudo" {
		if len(parts) < 2 {
			return ""
		}
		return parts[1]
	}
	return parts[0]
}

// aptGetPackage is get_package: the first package providing executable, or
// "" (None).
func aptGetPackage(executable string) string {
	if pkgs := aptGetPackages(executable); len(pkgs) > 0 {
		return pkgs[0]
	}
	return ""
}

func init() {
	Register(Rule{
		Name: "apt_get",
		Match: func(c *Command) bool {
			if !containsAny(c.Output, "not found", "not installed") {
				return false
			}
			parts := c.ScriptParts()
			if len(parts) == 0 || (parts[0] == "sudo" && len(parts) < 2) {
				return false // IndexError in thefuck
			}
			executable := aptGetExecutable(c)
			return which(executable) == "" && aptGetPackage(executable) != ""
		},
		GetNewCommand: func(c *Command) []string {
			name := aptGetPackage(aptGetExecutable(c))
			return one(shells.Current.And("sudo apt-get install "+name, c.Script))
		},
		EnabledByDefaultFn: func() bool {
			return aptAvailable() && Sys.IsFile(aptGetCommandNotFound)
		},
	})
}
