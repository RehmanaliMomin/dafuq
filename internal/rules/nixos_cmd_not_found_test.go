package rules

func init() {
	// thefuck's test patches the module object itself
	// (mocker.patch('thefuck.rules.nixos_cmd_not_found')), which has no
	// effect on the already-imported match/get_new_command.
	parityHooks["thefuck.rules.nixos_cmd_not_found"] = func(any) bool { return true }
}
