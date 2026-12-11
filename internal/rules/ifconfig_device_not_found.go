package rules

import (
	"strings"
	"unicode/utf8"
)

// ifconfigDeviceNotFoundInterfaces is _get_possible_interfaces: the first
// word of every non-indented line of `ifconfig -a`.
func ifconfigDeviceNotFoundInterfaces() []string {
	out, _, _ := Sys.Run("ifconfig", "-a")
	var ifaces []string
	for _, line := range readLines(out) {
		if line != "" && line != "\n" && !strings.HasPrefix(line, " ") {
			ifaces = append(ifaces, strings.Split(line, " ")[0])
		}
	}
	return ifaces
}

func init() {
	Register(Rule{
		Name: "ifconfig_device_not_found",
		Match: forApp(func(c *Command) bool {
			return strings.Contains(c.Output, "error fetching interface information: Device not found")
		}, "ifconfig"),
		GetNewCommand: func(c *Command) []string {
			iface := strings.Split(c.Output, " ")[0]
			if iface != "" {
				_, size := utf8.DecodeLastRuneInString(iface)
				iface = iface[:len(iface)-size]
			}
			return replaceCommand(c, iface, ifconfigDeviceNotFoundInterfaces())
		},
	})
}
