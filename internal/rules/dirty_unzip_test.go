package rules

import (
	"archive/zip"
	"os"
	"testing"
)

// dirtyUnzipMakeFixture reproduces thefuck's zip_error fixture: an archive
// holding a, b, c and d/e, extracted into the current directory.
func dirtyUnzipMakeFixture(name string) error {
	files := [][2]string{{"a", "1"}, {"b", "2"}, {"c", "3"}, {"d/e", "4"}}
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	zw := zip.NewWriter(f)
	for _, kv := range files {
		w, err := zw.Create(kv[0])
		if err != nil {
			return err
		}
		if _, err := w.Write([]byte(kv[1])); err != nil {
			return err
		}
	}
	if err := zw.Close(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	if err := os.Mkdir("d", 0o755); err != nil {
		return err
	}
	for _, kv := range files {
		if err := os.WriteFile(kv[0], []byte(kv[1]), 0o644); err != nil {
			return err
		}
	}
	return nil
}

func init() {
	paritySetup["dirty_unzip"] = func(t *testing.T, c *parityCase) string {
		// thefuck's test names the archive after the typed argument, except
		// for the quoted "foo bar.zip" get_new_command case, which only
		// needs some archive to exist.
		name := dirtyUnzipFile(NewCommand(c.Script, ""))
		if name == "foo bar.zip" {
			name = "foo.zip"
		}
		if err := dirtyUnzipMakeFixture(name); err != nil {
			return err.Error()
		}
		if err := dirtyUntarCheckListing([]string{name, "a", "b", "c", "d"}); err != nil {
			return err.Error()
		}
		return ""
	}
	paritySideEffect["dirty_unzip"] = func(t *testing.T, c *parityCase) error {
		cmd := NewCommand(c.Script, "")
		if err := Get("dirty_unzip").SideEffect(cmd, ""); err != nil {
			return err
		}
		return dirtyUntarCheckListing([]string{dirtyUnzipFile(cmd), "d"})
	}
}
