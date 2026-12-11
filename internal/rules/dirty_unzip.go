package rules

import (
	"archive/zip"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

// dirtyUnzipNames lists an archive's members. It is a var because Sys has
// no file-reading hook; tests may replace it.
var dirtyUnzipNames = func(file string) ([]string, error) {
	r, err := zip.OpenReader(file)
	if err != nil {
		return nil, err
	}
	defer r.Close()
	names := make([]string, len(r.File))
	for i, f := range r.File {
		names[i] = f.Name
	}
	return names, nil
}

func dirtyUnzipIsBadZip(file string) bool {
	names, err := dirtyUnzipNames(file)
	return err == nil && len(names) > 1
}

// dirtyUnzipFile finds the archive argument:
// unzip [-flags] file[.zip] [file(s) ...] [-x file(s) ...]
func dirtyUnzipFile(c *Command) string {
	parts := c.ScriptParts()
	if len(parts) < 2 {
		return ""
	}
	for _, p := range parts[1:] {
		if !strings.HasPrefix(p, "-") {
			if strings.HasSuffix(p, ".zip") {
				return p
			}
			return p + ".zip"
		}
	}
	return ""
}

func init() {
	Register(Rule{
		Name: "dirty_unzip",
		Match: forApp(func(c *Command) bool {
			if strings.Contains(c.Script, "-d") {
				return false
			}
			if z := dirtyUnzipFile(c); z != "" {
				return dirtyUnzipIsBadZip(z)
			}
			return false
		}, "unzip"),
		GetNewCommand: func(c *Command) []string {
			z := dirtyUnzipFile(c)
			if z == "" {
				return nil
			}
			return one(c.Script + " -d " + shells.Current.Quote(z[:len(z)-4]))
		},
		SideEffect: func(old *Command, _ string) error {
			z := dirtyUnzipFile(old)
			if z == "" {
				return errors.New("dirty_unzip: no archive in command")
			}
			names, err := dirtyUnzipNames(z)
			if err != nil {
				return err
			}
			cwd, err := os.Getwd()
			if err != nil {
				return err
			}
			for _, name := range names {
				abs, err := filepath.Abs(name)
				if err != nil || !strings.HasPrefix(abs, cwd) {
					// it's unsafe to overwrite files outside of the current directory
					continue
				}
				// os.remove: unlink only, directories are left alone as we
				// cannot know if they already existed before.
				_ = unix.Unlink(name)
			}
			return nil
		},
		OutputOptional: true,
	})
}
