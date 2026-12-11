package rules

// Package-manager helpers shared by several rules, ported from thefuck's
// thefuck/specific/{apt,brew,npm,archlinux,dnf,yum,nix}.py.
//
// thefuck evaluates the `*_available` constants once at import time; here
// they are functions so the answer reflects the current PATH (via Sys).

import (
	"regexp"
	"strings"
)

// aptAvailable is thefuck.specific.apt.apt_available.
func aptAvailable() bool { return which("apt-get") != "" }

// brewAvailable is thefuck.specific.brew.brew_available.
func brewAvailable() bool { return which("brew") != "" }

// npmAvailable is thefuck.specific.npm.npm_available.
func npmAvailable() bool { return which("npm") != "" }

// dnfAvailable is thefuck.specific.dnf.dnf_available.
func dnfAvailable() bool { return which("dnf") != "" }

// yumAvailable is thefuck.specific.yum.yum_available.
func yumAvailable() bool { return which("yum") != "" }

// nixAvailable is thefuck.specific.nix.nix_available.
func nixAvailable() bool { return which("nix") != "" }

// brewPathPrefix is get_brew_path_prefix: `brew --prefix`, or "" (None) on
// any failure.
func brewPathPrefix() string {
	out, _, err := Sys.Run("brew", "--prefix")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

var npmScriptLineRe = regexp.MustCompile(`^  [^ ]+`)

// npmGetScripts is thefuck.specific.npm.get_scripts: the custom scripts
// listed by `npm run-script`.
func npmGetScripts() []string {
	// Popen semantics: whatever reached stdout is parsed.
	out, _, _ := Sys.Run("npm", "run-script")
	var scripts []string
	shouldYield := false
	for _, line := range readLines(out) {
		if strings.Contains(line, "available via `npm run-script`:") {
			shouldYield = true
			continue
		}
		if shouldYield && npmScriptLineRe.MatchString(line) {
			scripts = append(scripts, strings.Split(strings.TrimSpace(line), " ")[0])
		}
	}
	return scripts
}

// archlinuxGetPkgfile is thefuck.specific.archlinux.get_pkgfile: the packages
// providing the given command according to `pkgfile -b -v`. A leading
// "sudo " is skipped. It returns nil when pkgfile fails (thefuck raises,
// which its rule runner turns into "no match").
func archlinuxGetPkgfile(command string) []string {
	command = strings.TrimSpace(command)
	command = strings.TrimPrefix(command, "sudo ")
	command = strings.Split(command, " ")[0]
	out, _, err := Sys.Run("pkgfile", "-b", "-v", command)
	if err != nil {
		return nil
	}
	var pkgs []string
	for _, line := range splitLines(out) {
		f := strings.Fields(line)
		if len(f) == 0 {
			return nil // IndexError in thefuck
		}
		pkgs = append(pkgs, f[0])
	}
	return pkgs
}

// archlinuxEnv is thefuck.specific.archlinux.archlinux_env: whether the
// Arch rules are enabled by default (pkgfile installed) and which pacman
// front-end to use ("" when none is installed).
func archlinuxEnv() (enabled bool, pacman string) {
	switch {
	case which("yay") != "":
		pacman = "yay"
	case which("pikaur") != "":
		pacman = "pikaur"
	case which("yaourt") != "":
		pacman = "yaourt"
	case which("pacman") != "":
		pacman = "sudo pacman"
	default:
		return false, ""
	}
	return which("pkgfile") != "", pacman
}
