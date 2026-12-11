package rules

func init() {
	parityReset["path_from_history"] = func() { pathFromHistoryExists = pathFromHistoryExistsDefault }
	// mocker.patch('thefuck.rules.path_from_history.Path') with
	// Path().expanduser().exists() returning a fixed value.
	parityHooks["thefuck.rules.path_from_history.Path"] = func(v any) bool {
		rv, ok := mockReturn(v)
		if !ok {
			return false
		}
		eu, ok := mockChild(rv, "expanduser")
		if !ok {
			return false
		}
		euRv, ok := mockReturn(eu)
		if !ok {
			return false
		}
		ex, ok := mockChild(euRv, "exists")
		if !ok {
			return false
		}
		f, ok := boolFn(ex)
		pathFromHistoryExists = f
		return ok
	}
}
