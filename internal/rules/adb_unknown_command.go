package rules

import "strings"

var adbUnknownCommandCommands = []string{
	"backup",
	"bugreport",
	"connect",
	"devices",
	"disable-verity",
	"disconnect",
	"enable-verity",
	"emu",
	"forward",
	"get-devpath",
	"get-serialno",
	"get-state",
	"install",
	"install-multiple",
	"jdwp",
	"keygen",
	"kill-server",
	"logcat",
	"pull",
	"push",
	"reboot",
	"reconnect",
	"restore",
	"reverse",
	"root",
	"run-as",
	"shell",
	"sideload",
	"start-server",
	"sync",
	"tcpip",
	"uninstall",
	"unroot",
	"usb",
	"wait-for",
}

func init() {
	Register(Rule{
		Name: "adb_unknown_command",
		Match: func(c *Command) bool {
			return isApp(c, 0, "adb") &&
				strings.HasPrefix(c.Output, "Android Debug Bridge version")
		},
		GetNewCommand: func(c *Command) []string {
			parts := c.ScriptParts()
			if len(parts) == 0 {
				return nil
			}
			for idx, arg := range parts[1:] {
				// allowed params to ADB are a/d/e/s/H/P/L where s, H, P and
				// L take additional args, e.g. 'adb -s 111 logcat'.
				if arg == "" {
					// thefuck raises IndexError on arg[0] here.
					return nil
				}
				if arg[0] != '-' && !contains([]string{"-s", "-H", "-P", "-L"}, parts[idx]) {
					adbCmd := getClosest(arg, adbUnknownCommandCommands, 0.6, true)
					return one(replaceArgument(c.Script, arg, adbCmd))
				}
			}
			return nil
		},
	})
}
