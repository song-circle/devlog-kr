package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/crypto/scrypt"

	"github.com/song-circle/devlog-kr/codebanjang/internal/proc"
	"github.com/song-circle/devlog-kr/codebanjang/internal/sshlog"
	"github.com/song-circle/devlog-kr/codebanjang/internal/store"
)

// Settings files (.cbset): a developer exports one project's lookup
// settings (DB, SSH, decryption key, a read-only GitHub deploy key and the
// easy screen lock) under a password; on a staff PC "설정 가져오기"
// downloads the code with the deploy key, stores the secrets for that
// Windows user and opens the easy screen in view-only mode (ask, data,
// error log; no "고쳐 줘"). The code is pulled again before lookups so
// answers follow the running code.

type bundle struct {
	Name      string         `json:"name"`
	Remote    string         `json:"remote"`
	Branch    string         `json:"branch"`
	DeployKey string         `json:"deployKey"`
	DSN       string         `json:"dsn"`
	ViaSSH    bool           `json:"viaSSH"`
	AESKey    string         `json:"aesKey"`
	SSH       *sshlog.Target `json:"ssh"`
	Lock      string         `json:"lock"` // easy_lock as stored ("salt$hash")
}

type sealedFile struct {
	V     int    `json:"v"`
	Salt  []byte `json:"salt"`
	Nonce []byte `json:"nonce"`
	Data  []byte `json:"data"`
}

func bundleKey(password string, salt []byte) ([]byte, error) {
	return scrypt.Key([]byte(password), salt, 1<<15, 8, 1, 32)
}

func sealBundle(b bundle, password string) ([]byte, error) {
	plain, _ := json.Marshal(b)
	f := sealedFile{V: 1, Salt: make([]byte, 16), Nonce: make([]byte, 12)}
	rand.Read(f.Salt)
	rand.Read(f.Nonce)
	key, err := bundleKey(password, f.Salt)
	if err != nil {
		return nil, err
	}
	blk, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(blk)
	f.Data = gcm.Seal(nil, f.Nonce, plain, nil)
	return json.Marshal(f)
}

func openBundle(raw []byte, password string) (bundle, error) {
	var f sealedFile
	var b bundle
	if err := json.Unmarshal(raw, &f); err != nil || f.V != 1 || len(f.Nonce) != 12 {
		return b, errors.New("코드반장 설정 파일이 아닙니다")
	}
	key, err := bundleKey(password, f.Salt)
	if err != nil {
		return b, err
	}
	blk, _ := aes.NewCipher(key)
	gcm, _ := cipher.NewGCM(blk)
	plain, err := gcm.Open(nil, f.Nonce, f.Data, nil)
	if err != nil {
		return b, errors.New("암호가 틀렸거나 파일이 손상되었습니다")
	}
	return b, json.Unmarshal(plain, &b)
}

// ExportSettings writes the project's lookup settings to a file chosen by
// the user, encrypted with password. deployKey is a read-only GitHub
// deploy key for the repository. Returns false if cancelled.
func (a *App) ExportSettings(projectID int64, password, deployKey string) (bool, error) {
	if err := a.canSetDB(projectID); err != nil {
		return false, err
	}
	if len(password) < 8 {
		return false, errors.New("파일 암호는 8자 이상으로 하세요")
	}
	if !strings.Contains(deployKey, "PRIVATE KEY") {
		return false, errors.New("읽기 전용 배포 키(개인 키 내용)를 붙여 넣으세요")
	}
	p, err := a.st.Project(projectID)
	if err != nil {
		return false, err
	}
	out, err := proc.NoWindow(exec.Command("git", "-C", p.Repo, "remote", "get-url", "origin")).Output()
	if err != nil {
		return false, errors.New("이 폴더에 origin 원격 저장소가 없습니다")
	}
	b := bundle{Name: p.Name, Remote: strings.TrimSpace(string(out)), Branch: p.ProdBranch, DeployKey: deployKey, ViaSSH: a.ProjectDBViaSSH(projectID)}
	if b.Branch == "" {
		b.Branch = "main"
	}
	if b.DSN, err = a.unseal(dbKey(projectID)); err != nil {
		return false, err
	}
	if b.AESKey, err = a.unseal(aesKeyName(projectID)); err != nil {
		return false, err
	}
	if t, err := a.sshTarget(projectID); err == nil {
		b.SSH = &t
	}
	b.Lock, _ = a.st.Setting(easyLockKey)
	raw, err := sealBundle(b, password)
	if err != nil {
		return false, err
	}
	path, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{Title: "설정 내보내기", DefaultFilename: p.Name + ".cbset",
		Filters: []runtime.FileFilter{{DisplayName: "코드반장 설정 (*.cbset)", Pattern: "*.cbset"}}})
	if err != nil || path == "" {
		return false, err
	}
	return true, os.WriteFile(path, raw, 0o600)
}

// ImportSettings reads a settings file, downloads the code (or reuses the
// folder if it is already there), stores the settings and opens the
// project on the view-only easy screen. Returns false if cancelled.
func (a *App) ImportSettings(password string) (bool, error) {
	if err := a.ready(); err != nil {
		return false, err
	}
	if _, err := exec.LookPath("git"); err != nil {
		return false, errors.New("git이 설치되어 있지 않습니다. https://git-scm.com 에서 설치한 뒤 다시 하세요")
	}
	path, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{Title: "설정 파일 고르기",
		Filters: []runtime.FileFilter{{DisplayName: "코드반장 설정 (*.cbset)", Pattern: "*.cbset"}}})
	if err != nil || path == "" {
		return false, err
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	b, err := openBundle(raw, password)
	if err != nil {
		return false, err
	}
	parent, err := a.pickDir("코드를 내려받을 폴더 고르기 (그 안에 " + b.Name + " 폴더가 생깁니다)")
	if err != nil || parent == "" {
		return false, err
	}
	dest := filepath.Join(parent, b.Name)
	if _, err := os.Stat(filepath.Join(dest, ".git")); err != nil {
		if err := a.gitWithKey(b.DeployKey, "clone", "--branch", b.Branch, "--single-branch", b.Remote, dest); err != nil {
			return false, fmt.Errorf("코드를 내려받지 못했습니다: %w", err)
		}
	}
	p, err := a.registerFolder(dest)
	if err != nil {
		return false, err
	}
	id := p.ID
	set := func(name, v string) error {
		if v == "" {
			return a.st.SetSetting(name, "")
		}
		return a.seal(name, v)
	}
	sshJSON := ""
	if b.SSH != nil {
		j, _ := json.Marshal(b.SSH)
		sshJSON = string(j)
	}
	via := ""
	if b.ViaSSH {
		via = "1"
	}
	for _, err := range []error{
		set(dbKey(id), b.DSN), set(aesKeyName(id), b.AESKey), set(logKeyName(id), sshJSON),
		set(deployKeyName(id), b.DeployKey), a.st.SetSetting(pullBranchName(id), b.Branch), a.st.SetSetting(dbViaName(id), via),
	} {
		if err != nil {
			return false, err
		}
	}
	c, err := a.Easy()
	if err != nil {
		return false, err
	}
	c.Enabled, c.ViewOnly, c.Locked = true, true, false
	j, _ := json.Marshal(c)
	if err := a.st.SetSetting(easyKey, string(j)); err != nil {
		return false, err
	}
	if b.Lock != "" {
		if err := a.st.SetSetting(easyLockKey, b.Lock); err != nil {
			return false, err
		}
	}
	ws, err := a.st.WorkspaceFor(id)
	if err == nil && ws == 0 {
		ws, err = a.st.SaveWorkspace(store.Workspace{Name: p.Name, ProjectIDs: []int64{id}})
	}
	if err != nil {
		return false, err
	}
	a.setWorkspace(ws)
	return true, nil
}

func deployKeyName(projectID int64) string  { return fmt.Sprintf("deploy_key:%d", projectID) }
func pullBranchName(projectID int64) string { return fmt.Sprintf("pull_branch:%d", projectID) }

// gitWithKey runs git with an SSH key written to a temporary file only for
// this command.
func (a *App) gitWithKey(key string, args ...string) error {
	f, err := os.CreateTemp("", "cb-key-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if !strings.HasSuffix(key, "\n") {
		key += "\n"
	}
	f.WriteString(key)
	f.Close()
	// ssh refuses a key others may read.
	proc.NoWindow(exec.Command("icacls", f.Name(), "/inheritance:r", "/grant:r", os.Getenv("USERNAME")+":F")).Run()
	known := filepath.ToSlash(filepath.Join(a.dataDir, "known_hosts"))
	cmd := proc.NoWindow(exec.Command("git", args...))
	cmd.Env = append(os.Environ(), fmt.Sprintf(`GIT_SSH_COMMAND=ssh -i "%s" -o IdentitiesOnly=yes -o StrictHostKeyChecking=accept-new -o UserKnownHostsFile="%s"`, filepath.ToSlash(f.Name()), known))
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%s", strings.TrimSpace(string(out)))
	}
	return nil
}

var lastPull sync.Map // project id -> time.Time

// pullImported brings an imported project's code up to date before a
// lookup, at most every 10 minutes. Failures only go to the log: an
// answer from slightly old code beats no answer.
func (a *App) pullImported(projectID int64) {
	key, _ := a.unseal(deployKeyName(projectID))
	if key == "" {
		return
	}
	if t, ok := lastPull.Load(projectID); ok && time.Since(t.(time.Time)) < 10*time.Minute {
		return
	}
	lastPull.Store(projectID, time.Now())
	p, err := a.st.Project(projectID)
	if err != nil {
		return
	}
	branch, _ := a.st.Setting(pullBranchName(projectID))
	if err := a.gitWithKey(key, "-C", p.Repo, "pull", "--ff-only", "origin", branch); err != nil {
		log.Printf("pull %s: %v", p.Repo, err)
	}
}
