package rules

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"os"
	"slices"
	"testing"
)

// dirtyUntarMakeFixture reproduces thefuck's tar_error fixture: an
// (uncompressed, whatever the extension) archive holding a, b, c and d/e,
// extracted into the current directory.
func dirtyUntarMakeFixture(name string) error {
	files := []string{"a", "b", "c", "d/e"}
	if err := os.Mkdir("d", 0o755); err != nil {
		return err
	}
	f, err := os.Create(name)
	if err != nil {
		return err
	}
	tw := tar.NewWriter(f)
	for _, file := range files {
		if err := tw.WriteHeader(&tar.Header{Name: file, Mode: 0o644, Size: 1, Typeflag: tar.TypeReg}); err != nil {
			return err
		}
		if _, err := tw.Write([]byte("*")); err != nil {
			return err
		}
	}
	if err := tw.Close(); err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	for _, file := range files {
		if err := os.WriteFile(file, []byte("*"), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// dirtyUntarCheckListing asserts the cwd (and ./d) contain exactly want.
func dirtyUntarCheckListing(want []string) error {
	got, err := Sys.ListDir(".")
	if err != nil {
		return err
	}
	slices.Sort(got)
	want = slices.Clone(want)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		return fmt.Errorf("listdir . = %q, want %q", got, want)
	}
	return nil
}

func init() {
	paritySetup["dirty_untar"] = func(t *testing.T, c *parityCase) string {
		file, _, ok := dirtyUntarFile(NewCommand(c.Script, "").ScriptParts())
		if !ok {
			return "no archive name in script"
		}
		if err := dirtyUntarMakeFixture(file); err != nil {
			return err.Error()
		}
		if err := dirtyUntarCheckListing([]string{file, "a", "b", "c", "d"}); err != nil {
			return err.Error()
		}
		return ""
	}
	paritySideEffect["dirty_untar"] = func(t *testing.T, c *parityCase) error {
		cmd := NewCommand(c.Script, "")
		file, _, _ := dirtyUntarFile(cmd.ScriptParts())
		if err := Get("dirty_untar").SideEffect(cmd, ""); err != nil {
			return err
		}
		return dirtyUntarCheckListing([]string{file, "d"})
	}
}

// Beyond thefuck (whose side effect only reads uncompressed tars): gzip
// archives are decompressed before listing their members.
func TestDirtyUntarGzipSideEffect(t *testing.T) {
	t.Chdir(t.TempDir())
	f, err := os.Create("x.tar.gz")
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(f)
	tw := tar.NewWriter(gz)
	_ = tw.WriteHeader(&tar.Header{Name: "a", Mode: 0o644, Size: 1, Typeflag: tar.TypeReg})
	_, _ = tw.Write([]byte("*"))
	_ = tw.Close()
	_ = gz.Close()
	_ = f.Close()
	_ = os.WriteFile("a", []byte("*"), 0o644)
	if err := Get("dirty_untar").SideEffect(NewCommand("tar xzf x.tar.gz", ""), ""); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat("a"); !os.IsNotExist(err) {
		t.Fatalf("a still exists: %v", err)
	}
}
