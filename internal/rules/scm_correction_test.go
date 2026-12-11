package rules

func init() {
	parityHooks["thefuck.rules.scm_correction._get_actual_scm"] = func(v any) bool {
		rv, ok := mockReturn(v)
		if !ok {
			return false
		}
		scm, _ := rv.(string) // null -> ""
		scmCorrectionGetActualScm = func() string { return scm }
		return true
	}
	parityReset["scm_correction"] = func() {
		scmCorrectionGetActualScm = scmCorrectionGetActualScmDefault
	}
}
