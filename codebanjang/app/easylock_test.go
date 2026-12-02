package main

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/song-circle/devlog-kr/codebanjang/internal/store"
)

func testApp(t *testing.T) *App {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "aio.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	if err := st.SeedEmployees(); err != nil {
		t.Fatal(err)
	}
	a := NewApp()
	a.st = st
	return a
}

func TestEasyLock(t *testing.T) {
	a := testApp(t)
	c, _ := a.Easy()
	c.Enabled = true
	if err := a.SaveEasy(*c); err != nil {
		t.Fatal(err)
	}
	if err := a.SetEasyPassword("", "12"); err == nil {
		t.Error("accepted a 2-letter password")
	}
	if err := a.SetEasyPassword("", "목동1234"); err != nil {
		t.Fatal(err)
	}
	if c, _ := a.Easy(); !c.Locked || !c.Enabled {
		t.Fatalf("locked %v enabled %v", c.Locked, c.Enabled)
	}
	// Locked: settings cannot be changed and leaving needs the password.
	c, _ = a.Easy()
	c.Enabled = false
	if err := a.SaveEasy(*c); err == nil {
		t.Error("left the locked screen through SaveEasy")
	}
	if err := a.LeaveEasy("틀림"); err == nil {
		t.Error("left with a wrong password")
	}
	if err := a.SetEasyPassword("틀림", ""); err == nil {
		t.Error("removed the lock with a wrong password")
	}
	if err := a.LeaveEasy("목동1234"); err != nil {
		t.Fatal(err)
	}
	if c, _ := a.Easy(); c.Enabled || !c.Locked {
		t.Fatalf("after leaving: enabled %v locked %v", c.Enabled, c.Locked)
	}
	// The hash, not the password, is stored.
	if v, _ := a.st.Setting(easyLockKey); strings.Contains(v, "1234") || v == "" {
		t.Errorf("stored %q", v)
	}
	if err := a.SetEasyPassword("목동1234", ""); err != nil {
		t.Fatal(err)
	}
	if c, _ := a.Easy(); c.Locked {
		t.Error("still locked after removing the password")
	}
}

// Five wrong passwords in a row make even the right one wait.
func TestEasyLockCooldown(t *testing.T) {
	a := testApp(t)
	easyLock = lockState{}
	t.Cleanup(func() { easyLock = lockState{} })
	a.SetEasyPassword("", "abcd")
	for i := 0; i < lockMaxTries; i++ {
		a.LeaveEasy("x")
	}
	if err := a.LeaveEasy("abcd"); err == nil || !strings.Contains(err.Error(), "초 뒤") {
		t.Errorf("no cooldown: %v", err)
	}
}
