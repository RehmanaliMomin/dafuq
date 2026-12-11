package rules

import (
	"errors"
	"strings"
	"testing"
)

var pacmanNotFoundTestErr = errors.New("unexpected helper command")

// PKGFILE_OUTPUT_LLC from thefuck's tests/rules/test_pacman_not_found.py.
const pacmanNotFoundTestPkgfileLlc = "extra/llvm 3.6.0-5      /usr/bin/llc\n" +
	"extra/llvm35 3.5.2-13/usr/bin/llc"

func init() {
	// The *_mocked tests patch thefuck.specific.archlinux.subprocess via a
	// decorator (not recorded by the extractor).
	paritySetup["pacman_not_found"] = func(t *testing.T, c *parityCase) string {
		if !strings.Contains(c.Test, "_mocked[") {
			return ""
		}
		Sys.Run = func(name string, _ ...string) (string, string, error) {
			if name != "pkgfile" {
				return "", "", pacmanNotFoundTestErr
			}
			return pacmanNotFoundTestPkgfileLlc, "", nil
		}
		return ""
	}
}
