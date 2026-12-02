package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

// The easy screen's lock: leaving it for the full screen asks for a
// password set by whoever set the screen up. It keeps people from
// wandering into settings by accident; it is not a security boundary
// (anyone using the PC can still reach the database or the folders).

const (
	easyLockKey  = "easy_lock" // "salt$hash", hex; kept apart from easy_config
	lockIter     = 200_000
	lockMinLen   = 4
	lockMaxTries = 5
	lockCooldown = 30 * time.Second
)

// lockState counts wrong passwords; after lockMaxTries, a cooldown.
type lockState struct {
	mu    sync.Mutex
	fails int
	until time.Time
}

var easyLock lockState

func hashPassword(pw string, salt []byte) []byte {
	key, _ := pbkdf2.Key(sha256.New, pw, salt, lockIter, 32)
	return key
}

func (a *App) easyLocked() bool {
	v, _ := a.st.Setting(easyLockKey)
	return v != ""
}

// checkEasyPassword compares with the stored password (nil if no lock).
func (a *App) checkEasyPassword(pw string) error {
	v, _ := a.st.Setting(easyLockKey)
	if v == "" {
		return nil
	}
	easyLock.mu.Lock()
	defer easyLock.mu.Unlock()
	if wait := time.Until(easyLock.until); wait > 0 {
		return fmt.Errorf("암호를 여러 번 틀렸습니다. %d초 뒤에 다시 하세요", int(wait.Seconds())+1)
	}
	saltHex, hashHex, ok := strings.Cut(v, "$")
	salt, err1 := hex.DecodeString(saltHex)
	want, err2 := hex.DecodeString(hashHex)
	if !ok || err1 != nil || err2 != nil {
		return errors.New("저장된 잠금 암호가 손상되었습니다")
	}
	if subtle.ConstantTimeCompare(hashPassword(pw, salt), want) == 1 {
		easyLock.fails = 0
		return nil
	}
	easyLock.fails++
	if easyLock.fails >= lockMaxTries {
		easyLock.fails = 0
		easyLock.until = time.Now().Add(lockCooldown)
	}
	return errors.New("암호가 맞지 않습니다")
}

// SetEasyPassword sets, changes or (with an empty new one) removes the
// lock. Changing or removing needs the current password.
func (a *App) SetEasyPassword(current, next string) error {
	if err := a.ready(); err != nil {
		return err
	}
	if err := a.checkEasyPassword(current); err != nil {
		return err
	}
	if next == "" {
		return a.st.SetSetting(easyLockKey, "")
	}
	if len([]rune(next)) < lockMinLen {
		return fmt.Errorf("암호는 %d자 이상으로 정하세요", lockMinLen)
	}
	salt := make([]byte, 16)
	rand.Read(salt)
	return a.st.SetSetting(easyLockKey, hex.EncodeToString(salt)+"$"+hex.EncodeToString(hashPassword(next, salt)))
}

// LeaveEasy switches back to the full screen, with the password if the
// easy screen is locked.
func (a *App) LeaveEasy(password string) error {
	if err := a.ready(); err != nil {
		return err
	}
	if err := a.checkEasyPassword(password); err != nil {
		return err
	}
	c, err := a.Easy()
	if err != nil {
		return err
	}
	c.Enabled = false
	b, _ := json.Marshal(c)
	return a.st.SetSetting(easyKey, string(b))
}
