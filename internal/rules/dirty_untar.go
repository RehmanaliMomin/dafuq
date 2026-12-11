package rules

import (
	"archive/tar"
	"bufio"
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"

	"github.com/RehmanaliMomin/dafuq/internal/shells"
)

var dirtyUntarExtensions = []string{".tar", ".tar.Z", ".tar.bz2", ".tar.gz", ".tar.lz",
	".tar.lzma", ".tar.xz", ".taz", ".tb2", ".tbz", ".tbz2",
	".tgz", ".tlz", ".txz", ".tz"}

func dirtyUntarIsTarExtract(cmd string) bool {
	if strings.Contains(cmd, "--extract") {
		return true
	}
	f := strings.Fields(cmd)
	return len(f) > 1 && strings.Contains(f[1], "x")
}

// dirtyUntarFile returns the archive argument and its name without the
// extension (thefuck's _tar_file); ok is false when there is none.
func dirtyUntarFile(parts []string) (file, stem string, ok bool) {
	for _, c := range parts {
		for _, ext := range dirtyUntarExtensions {
			if strings.HasSuffix(c, ext) {
				return c, c[:len(c)-len(ext)], true
			}
		}
	}
	return "", "", false
}

// dirtyUntarNames lists the member names of a tar archive. thefuck opens it
// with tarfile.TarFile (uncompressed only); gzip and bzip2 archives are
// additionally decompressed here since Go's stdlib can read them.
func dirtyUntarNames(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	br := bufio.NewReader(f)
	var r io.Reader = br
	magic, _ := br.Peek(3)
	switch {
	case bytes.HasPrefix(magic, []byte{0x1f, 0x8b}):
		gz, err := gzip.NewReader(br)
		if err != nil {
			return nil, err
		}
		defer gz.Close()
		r = gz
	case bytes.Equal(magic, []byte("BZh")):
		r = bzip2.NewReader(br)
	}
	tr := tar.NewReader(r)
	var names []string
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		// tarfile.getnames() strips trailing slashes from directory names.
		names = append(names, strings.TrimRight(h.Name, "/"))
	}
	return names, nil
}

// dirtyUntarRemoveInCwd removes (unlinks, never rmdirs) every listed file
// that resolves inside the current directory.
func dirtyUntarRemoveInCwd(names []string) error {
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
		// os.remove in thefuck: does not remove directories as we cannot
		// know if they already existed before.
		_ = unix.Unlink(name)
	}
	return nil
}

func init() {
	Register(Rule{
		Name: "dirty_untar",
		Match: forApp(func(c *Command) bool {
			_, _, ok := dirtyUntarFile(c.ScriptParts())
			return !strings.Contains(c.Script, "-C") && dirtyUntarIsTarExtract(c.Script) && ok
		}, "tar"),
		GetNewCommand: func(c *Command) []string {
			_, stem, ok := dirtyUntarFile(c.ScriptParts())
			if !ok {
				return nil
			}
			dir := shells.Current.Quote(stem)
			return one(shells.Current.And("mkdir -p "+dir, c.Script+" -C "+dir))
		},
		SideEffect: func(old *Command, _ string) error {
			file, _, ok := dirtyUntarFile(old.ScriptParts())
			if !ok {
				return errors.New("dirty_untar: no archive in command")
			}
			names, err := dirtyUntarNames(file)
			if err != nil {
				return err
			}
			return dirtyUntarRemoveInCwd(names)
		},
	})
}
