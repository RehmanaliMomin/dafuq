package rules

func init() {
	parityHooks["thefuck.rules.workon_doesnt_exists._get_all_environments"] = func(v any) bool {
		rv, ok := mockReturn(v)
		if !ok {
			return false
		}
		envs, ok := mockStrings(rv)
		workonDoesntExistsAllEnvironments = func() []string { return envs }
		return ok
	}
	parityReset["workon_doesnt_exists"] = func() {
		workonDoesntExistsAllEnvironments = workonDoesntExistsAllEnvironmentsDefault
	}
}
