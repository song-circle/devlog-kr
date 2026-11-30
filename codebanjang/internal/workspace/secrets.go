package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/song-circle/devlog-kr/codebanjang/internal/engine"
)

// While an AI works in a request's work folder, the secret files git
// ignores (a copied .env, keys a setup command wrote) are moved out of it,
// into a folder next to it; commands (setup, checks) run with them back in
// place. The engine's deny rules are the first wall; this is the second, so
// a rule the engine fails to apply still finds nothing to read. Files git
// tracks stay: moving them would show up as a deletion in the diff.

// secretStash is where HideSecrets keeps a work folder's secret files.
func secretStash(dir string) string { return filepath.Clean(dir) + ".secrets" }

// HideSecrets moves the git-ignored files matching patterns out of dir.
// Returns the moved paths (slash-separated, relative to dir).
func HideSecrets(dir string, patterns []string) ([]string, error) {
	out, err := git(dir, "ls-files", "--others", "--ignored", "--exclude-standard", "-z")
	if err != nil {
		return nil, err
	}
	var moved []string
	for _, rel := range strings.Split(out, "\x00") {
		if rel == "" || !engine.IsSecret(patterns, rel) {
			continue
		}
		src := filepath.Join(dir, filepath.FromSlash(rel))
		dst := filepath.Join(secretStash(dir), filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return moved, err
		}
		os.Remove(dst) // a leftover from an earlier run: the work folder's copy is newer
		if err := os.Rename(src, dst); err != nil {
			return moved, err
		}
		moved = append(moved, rel)
	}
	return moved, nil
}

// RevealSecrets moves the files HideSecrets took out of dir back. A file
// that exists in dir again is kept and the hidden one dropped. Safe to call
// when nothing is hidden.
func RevealSecrets(dir string) ([]string, error) {
	stash := secretStash(dir)
	if _, err := os.Stat(stash); errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	var back []string
	err := filepath.WalkDir(stash, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(stash, p)
		dst := filepath.Join(dir, rel)
		if _, err := os.Lstat(dst); err == nil {
			return nil
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.Rename(p, dst); err != nil {
			return err
		}
		back = append(back, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		return back, err
	}
	return back, os.RemoveAll(stash)
}

// DropSecrets deletes a work folder's hidden secret files (when the work
// folder itself is removed).
func DropSecrets(dir string) error { return os.RemoveAll(secretStash(dir)) }
