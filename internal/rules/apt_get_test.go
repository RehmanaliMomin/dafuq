package rules

func init() {
	// thefuck's tests mock _get_packages, which returns (package, component)
	// tuples; get_package takes packages[0][0].
	parityHooks["thefuck.rules.apt_get._get_packages"] = func(v any) bool {
		rv, ok := mockReturn(v)
		arr, ok2 := rv.([]any)
		if !ok || !ok2 {
			return false
		}
		var pkgs []string
		for _, item := range arr {
			switch x := item.(type) {
			case []any:
				if len(x) == 0 {
					return false
				}
				s, ok := mockText(x[0])
				if !ok {
					return false
				}
				pkgs = append(pkgs, s)
			case string: // a bare string: [0] is its first character
				if x == "" {
					return false
				}
				pkgs = append(pkgs, x[:1])
			default:
				return false
			}
		}
		aptGetPackages = func(string) []string { return pkgs }
		return true
	}
	parityReset["apt_get"] = func() { aptGetPackages = aptGetPackagesDefault }
}
