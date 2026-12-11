package rules

import "testing"

// hasExistsScriptMatchCalls counts replayed test_match cases. thefuck's
// test_match makes three calls under `with patch('os.path.exists',
// return_value=True)` and then one under return_value=False; context-manager
// patches are not recorded by the extractor, so reproduce them by position.
var hasExistsScriptMatchCalls int

func init() {
	paritySetup["has_exists_script"] = func(t *testing.T, c *parityCase) string {
		if c.Test != "test_match" {
			return ""
		}
		exists := hasExistsScriptMatchCalls%4 < 3
		hasExistsScriptMatchCalls++
		Sys.Exists = func(string) bool { return exists }
		return ""
	}
}
