package rules

import (
	"errors"
	"strings"
	"testing"
)

var errPacmanTest = errors.New("unexpected helper command")

// PKGFILE_OUTPUT_* from thefuck's tests/rules/test_pacman.py.
const (
	pacmanTestPkgfileSudo    = "core/sudo 1.8.13-13/usr/bin/sudo"
	pacmanTestPkgfileConvert = "extra/imagemagick 6.9.1.0-1\t/usr/bin/convert"
	pacmanTestPkgfileVim     = "extra/gvim 7.4.712-1        \t/usr/bin/vim\n" +
		"extra/gvim-python3 7.4.712-1\t/usr/bin/vim\n" +
		"extra/vim 7.4.712-1         \t/usr/bin/vim\n" +
		"extra/vim-minimal 7.4.712-1 \t/usr/bin/vim\n" +
		"extra/vim-python3 7.4.712-1 \t/usr/bin/vim"
)

func init() {
	// The *_mocked tests use @patch('thefuck.specific.archlinux.subprocess')
	// with check_output.return_value set per parametrized case; the
	// extractor did not record decorator patches, so reproduce them here
	// from the test's parametrization table (keyed by the command).
	paritySetup["pacman"] = func(t *testing.T, c *parityCase) string {
		if !strings.Contains(c.Test, "_mocked[") {
			return ""
		}
		var out string
		switch strings.TrimPrefix(c.Script, "sudo ") {
		case "vim":
			out = pacmanTestPkgfileVim
		case "convert":
			out = pacmanTestPkgfileConvert
		case "sudo":
			out = pacmanTestPkgfileSudo
		default:
			return "no recorded pkgfile output for " + c.Script
		}
		Sys.Run = func(name string, _ ...string) (string, string, error) {
			if name != "pkgfile" {
				return "", "", errPacmanTest
			}
			return out, "", nil
		}
		return ""
	}
}
