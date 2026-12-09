package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/song-circle/devlog-kr/codebanjang/internal/sshlog"
)

// Production error logs ("오류 로그"): the developer saves the server's SSH
// login and the log path once per project (sealed like the DB address);
// the easy screen then reads only the error entries, with personal data
// hidden, and can hand them to "물어보기".

func logKeyName(projectID int64) string { return fmt.Sprintf("log_ssh:%d", projectID) }

// LogInput is the settings form. Key and Password are never read back.
type LogInput struct {
	Addr     string `json:"addr"`
	User     string `json:"user"`
	Key      string `json:"key"`
	Password string `json:"password"`
	Path     string `json:"path"`
}

// HasProjectSSH tells whether the project's SSH server is saved.
func (a *App) HasProjectSSH(projectID int64) bool {
	v, _ := a.st.Setting(logKeyName(projectID))
	return v != ""
}

// HasProjectLog tells whether error logs are set up (SSH and a log path).
func (a *App) HasProjectLog(projectID int64) bool {
	t, err := a.sshTarget(projectID)
	return err == nil && t.Path != ""
}

// SetProjectLog checks the SSH login (and that the log can be read, when a
// path is given) and stores it with the server's host key. It is also the
// server the DB tunnel goes through. An empty address turns it off.
func (a *App) SetProjectLog(projectID int64, in LogInput) error {
	if err := a.canSetDB(projectID); err != nil {
		return err
	}
	t := sshlog.Target{Addr: strings.TrimSpace(in.Addr), User: strings.TrimSpace(in.User), Key: in.Key, Password: in.Password, Path: strings.TrimSpace(in.Path)}
	if t.Addr == "" {
		return a.st.SetSetting(logKeyName(projectID), "")
	}
	if t.User == "" {
		return errors.New("사용자를 적어 주세요")
	}
	var hostKey string
	if t.Path != "" {
		_, k, err := sshlog.Tail(context.Background(), t)
		if err != nil {
			return err
		}
		hostKey = k
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		c, k, err := sshlog.Connect(ctx, t)
		if err != nil {
			return err
		}
		c.Close()
		hostKey = k
	}
	t.HostKey = hostKey
	b, _ := json.Marshal(t)
	return a.seal(logKeyName(projectID), string(b))
}

func (a *App) sshTarget(projectID int64) (sshlog.Target, error) {
	var t sshlog.Target
	v, err := a.unseal(logKeyName(projectID))
	if err == nil && v == "" {
		err = errors.New("운영 서버 SSH가 설정되지 않았습니다. 담당 개발자에게 부탁하세요")
	}
	if err == nil {
		err = json.Unmarshal([]byte(v), &t)
	}
	return t, err
}

// ProjectLogErrors returns the latest error entries of the production log,
// personal data hidden ("" when there are none).
func (a *App) ProjectLogErrors(projectID int64) (string, error) {
	if err := a.ready(); err != nil {
		return "", err
	}
	if !a.inWorkspace(projectID) {
		return "", errors.New("이 작업공간의 폴더가 아닙니다")
	}
	t, err := a.sshTarget(projectID)
	if err != nil {
		return "", err
	}
	if t.Path == "" {
		return "", errors.New("오류 로그 파일 경로가 설정되지 않았습니다. 담당 개발자에게 부탁하세요")
	}
	out, _, err := sshlog.Tail(context.Background(), t)
	if err != nil {
		return "", err
	}
	return sshlog.Mask(strings.Join(sshlog.Errors(out, 15, 40), "\n\n")), nil
}
