package workspace

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/song-circle/devlog-kr/codebanjang/internal/engine"
)

func TestHideAndRevealSecrets(t *testing.T) {
	repo := newRepo(t) // ignores .env and config/local/
	write(t, filepath.Join(repo, "config", "local", "server.key"), "KEY\n")
	write(t, filepath.Join(repo, "tracked.pem"), "PUBLIC\n") // git sees it: stays
	pats := engine.Secrets(nil)

	moved, err := HideSecrets(repo, pats)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(moved)
	if !slices.Equal(moved, []string{".env", "config/local/server.key"}) {
		t.Errorf("moved %v", moved)
	}
	for _, p := range []string{".env", "config/local/server.key"} {
		if _, err := os.Stat(filepath.Join(repo, p)); err == nil {
			t.Errorf("%s still in the work folder", p)
		}
	}
	for _, p := range []string{"tracked.pem", "config/local/a.json", "notes.txt"} {
		if _, err := os.Stat(filepath.Join(repo, p)); err != nil {
			t.Errorf("%s should stay: %v", p, err)
		}
	}
	if again, _ := HideSecrets(repo, pats); len(again) != 0 {
		t.Errorf("second hide moved %v", again)
	}

	// A command recreated .env meanwhile: that one wins.
	write(t, filepath.Join(repo, ".env"), "KEY=new\n")
	back, err := RevealSecrets(repo)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(back, []string{"config/local/server.key"}) {
		t.Errorf("revealed %v", back)
	}
	if b, _ := os.ReadFile(filepath.Join(repo, ".env")); string(b) != "KEY=new\n" {
		t.Errorf(".env overwritten: %q", b)
	}
	if _, err := os.Stat(secretStash(repo)); !os.IsNotExist(err) {
		t.Errorf("stash left behind: %v", err)
	}
	if back, err := RevealSecrets(repo); err != nil || len(back) != 0 {
		t.Errorf("reveal with nothing hidden: %v %v", back, err)
	}
}
