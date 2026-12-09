package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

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

// HasProjectLog tells whether error logs are set up for a project.
func (a *App) HasProjectLog(projectID int64) bool {
	v, _ := a.st.Setting(logKeyName(projectID))
	return v != ""
}

// SetProjectLog checks that the log can be read and stores the login with
// the server's host key. An empty address turns it off.
func (a *App) SetProjectLog(projectID int64, in LogInput) error {
	if err := a.canSetDB(projectID); err != nil {
		return err
	}
	t := sshlog.Target{Addr: strings.TrimSpace(in.Addr), User: strings.TrimSpace(in.User), Key: in.Key, Password: in.Password, Path: strings.TrimSpace(in.Path)}
	if t.Addr == "" {
		return a.st.SetSetting(logKeyName(projectID), "")
	}
	if t.User == "" || t.Path == "" {
		return errors.New("사용자와 로그 파일 경로를 적어 주세요")
	}
	_, hostKey, err := sshlog.Tail(context.Background(), t)
	if err != nil {
		return err
	}
	t.HostKey = hostKey
	b, _ := json.Marshal(t)
	return a.seal(logKeyName(projectID), string(b))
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
	v, err := a.unseal(logKeyName(projectID))
	if err != nil {
		return "", err
	}
	if v == "" {
		return "", errors.New("이 프로그램에는 오류 로그가 설정되지 않았습니다. 담당 개발자에게 부탁하세요")
	}
	var t sshlog.Target
	if err := json.Unmarshal([]byte(v), &t); err != nil {
		return "", err
	}
	out, _, err := sshlog.Tail(context.Background(), t)
	if err != nil {
		return "", err
	}
	return sshlog.Mask(strings.Join(sshlog.Errors(out, 15, 40), "\n\n")), nil
}
