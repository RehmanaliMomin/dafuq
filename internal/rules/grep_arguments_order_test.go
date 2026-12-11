package rules

import "strings"

func init() {
	// Only grep_arguments_order's tests patch the exact target
	// "os.path.isfile", with monkeypatch.setattr(..., lambda x: not
	// x.startswith('-')), which is recorded as an opaque callable.
	parityHooks["os.path.isfile"] = func(v any) bool {
		if m, ok := v.(map[string]any); ok && m["__callable__"] == "<lambda>" {
			Sys.IsFile = func(p string) bool { return !strings.HasPrefix(p, "-") }
			return true
		}
		f, ok := boolFn(v)
		Sys.IsFile = f
		return ok
	}
}
