package main

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/song-circle/devlog-kr/codebanjang/internal/dbquery"
	"github.com/song-circle/devlog-kr/codebanjang/internal/engine"
	"github.com/song-circle/devlog-kr/codebanjang/internal/engine/claudecode"
	"github.com/song-circle/devlog-kr/codebanjang/internal/orchestrator"
	"github.com/song-circle/devlog-kr/codebanjang/internal/sshlog"
)

// Data lookups ("데이터 보기") let people who do not write SQL read a
// project's database: the AI sees the table layout (never the data) and
// writes one SELECT, which runs on a SELECT-only account in a read-only
// transaction. The DB address is kept per project, encrypted with the
// Windows login (DPAPI), and never sent back to the screen.

func dbKey(projectID int64) string { return fmt.Sprintf("db_dsn:%d", projectID) }

// HasProjectDB tells whether data lookups are set up for a project.
func (a *App) HasProjectDB(projectID int64) bool {
	v, _ := a.st.Setting(dbKey(projectID))
	return v != ""
}

// SetProjectDB stores a project's DB address after checking that it
// connects and that the account can only read. "" turns lookups off.
// viaSSH connects through the project's SSH server (its own tunnel), so no
// tunnel has to be running on the PC.
func (a *App) SetProjectDB(projectID int64, dsn string, viaSSH bool) error {
	if err := a.canSetDB(projectID); err != nil {
		return err
	}
	dsn = strings.TrimSpace(dsn)
	if dsn == "" {
		return a.st.SetSetting(dbKey(projectID), "")
	}
	db, done, err := a.openDB(projectID, dsn, viaSSH)
	if err != nil {
		return err
	}
	defer done()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("DB에 연결하지 못했습니다: %w", err)
	}
	if err := dbquery.ReadOnlyAccount(ctx, db); err != nil {
		return err
	}
	via := ""
	if viaSSH {
		via = "1"
	}
	if err := a.st.SetSetting(dbViaName(projectID), via); err != nil {
		return err
	}
	return a.seal(dbKey(projectID), dsn)
}

func dbViaName(projectID int64) string { return fmt.Sprintf("db_via_ssh:%d", projectID) }

// ProjectDBViaSSH tells whether the DB is reached through the SSH server.
func (a *App) ProjectDBViaSSH(projectID int64) bool {
	v, _ := a.st.Setting(dbViaName(projectID))
	return v == "1"
}

// openDB opens the project's DB, through its SSH server when viaSSH; done
// closes both.
func (a *App) openDB(projectID int64, dsn string, viaSSH bool) (*sql.DB, func(), error) {
	if !viaSSH {
		db, err := dbquery.Open(dsn)
		if err != nil {
			return nil, nil, err
		}
		return db, func() { db.Close() }, nil
	}
	t, err := a.sshTarget(projectID)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	client, _, err := sshlog.Connect(ctx, t)
	if err != nil {
		return nil, nil, err
	}
	db, err := dbquery.OpenVia(dsn, client.DialContext)
	if err != nil {
		client.Close()
		return nil, nil, err
	}
	return db, func() { db.Close(); client.Close() }, nil
}

func (a *App) canSetDB(projectID int64) error {
	if err := a.ready(); err != nil {
		return err
	}
	if !a.inWorkspace(projectID) {
		return errors.New("이 작업공간의 폴더가 아닙니다")
	}
	if cur, err := a.Easy(); err == nil && cur.Enabled && cur.Locked {
		return errors.New("쉬운 화면이 잠겨 있습니다")
	}
	return nil
}

func aesKeyName(projectID int64) string { return fmt.Sprintf("db_aes:%d", projectID) }

// HasProjectAESKey tells whether encrypted columns are shown decrypted.
func (a *App) HasProjectAESKey(projectID int64) bool {
	v, _ := a.st.Setting(aesKeyName(projectID))
	return v != ""
}

// SetProjectAESKey stores the text key the project's own SQL passes to
// AES_DECRYPT(UNHEX(col), key), sealed like the DB address. "" turns it off.
func (a *App) SetProjectAESKey(projectID int64, key string) error {
	if err := a.canSetDB(projectID); err != nil {
		return err
	}
	if key == "" {
		return a.st.SetSetting(aesKeyName(projectID), "")
	}
	return a.seal(aesKeyName(projectID), key)
}

func (a *App) projectDSN(projectID int64) (string, error) {
	dsn, err := a.unseal(dbKey(projectID))
	if err == nil && dsn == "" {
		err = errors.New("이 프로그램에는 데이터 보기가 설정되지 않았습니다. 담당 개발자에게 부탁하세요")
	}
	return dsn, err
}

// seal stores a value encrypted for this Windows user; unseal reads it
// back ("" when not set).
func (a *App) seal(name, value string) error {
	enc, err := dpapi(true, []byte(value))
	if err != nil {
		return err
	}
	return a.st.SetSetting(name, base64.StdEncoding.EncodeToString(enc))
}

func (a *App) unseal(name string) (string, error) {
	v, _ := a.st.Setting(name)
	if v == "" {
		return "", nil
	}
	b, err := base64.StdEncoding.DecodeString(v)
	if err == nil {
		b, err = dpapi(false, b)
	}
	if err != nil {
		return "", errors.New("저장된 값을 풀지 못했습니다(다른 Windows 계정에서 저장했을 수 있음). 다시 설정하세요")
	}
	return string(b), nil
}

// dpapi encrypts (seal) or decrypts data for the current Windows user.
func dpapi(seal bool, data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("빈 값")
	}
	in := windows.DataBlob{Size: uint32(len(data)), Data: &data[0]}
	var out windows.DataBlob
	var err error
	if seal {
		err = windows.CryptProtectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	} else {
		err = windows.CryptUnprotectData(&in, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &out)
	}
	if err != nil {
		return nil, err
	}
	defer windows.LocalFree(windows.Handle(unsafe.Pointer(out.Data)))
	return append([]byte{}, unsafe.Slice(out.Data, out.Size)...), nil
}

// DataAnswer is a lookup's result. SQL is shown only under "자세히".
type DataAnswer struct {
	Note    string          `json:"note"` // plain words: what the table shows, or why there is none
	SQL     string          `json:"sql"`
	Result  *dbquery.Result `json:"result"`
	Error   string          `json:"error"` // the last SQL's error when no table came back
	CostUSD float64         `json:"costUsd"`
}

const dataSystem = "너는 개발자가 아닌 사람의 질문을 MySQL/MariaDB 조회문 하나로 바꾸는 동료다.\n" +
	"규칙:\n" +
	"- 프롬프트의 테이블 구조만 쓴다. 필요하면 프로젝트 코드를 읽어 상태 값·코드 값의 뜻을 확인한다.\n" +
	"- sql은 SELECT(또는 WITH ... SELECT) 한 문장. 세미콜론·주석·INTO·FOR UPDATE·LOCK 금지.\n" +
	"- 열 이름은 AS로 알기 쉬운 한국어 별칭을 붙인다. 코드 값은 CASE로 뜻을 풀어 보여 준다.\n" +
	"- 기간이 없는 목록은 최근 것부터 LIMIT 200.\n" +
	"- note는 마크다운 없이 한국어 1~3줄: 표가 무엇을 보여 주는지, 어떤 기준으로 골랐는지. 확실하지 않은 가정은 적는다.\n" +
	"- 조회로 답할 수 없거나 질문이 데이터를 바꾸라는 것이면 sql을 빈 문자열로 두고 note에 이유를 쓴다."

const dataSchema = `{"type":"object","properties":{"sql":{"type":"string"},"note":{"type":"string"}},"required":["sql","note"]}`

// QueryData answers a question about a project's data with a table. A
// failing SQL goes back to the AI once with the error.
func (a *App) QueryData(projectID int64, question string) (*DataAnswer, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	if !a.inWorkspace(projectID) {
		return nil, errors.New("이 작업공간의 폴더가 아닙니다")
	}
	question = strings.TrimSpace(question)
	if question == "" {
		return nil, errors.New("무엇을 보고 싶은지 적어 주세요")
	}
	proj, err := a.st.Project(projectID)
	if err != nil {
		return nil, err
	}
	dsn, err := a.projectDSN(projectID)
	if err != nil {
		return nil, err
	}
	a.pullImported(projectID)
	db, done, err := a.openDB(projectID, dsn, a.ProjectDBViaSSH(projectID))
	if err != nil {
		return nil, err
	}
	defer done()
	ctx := context.Background()
	schema, err := dbquery.Schema(ctx, db, 60000)
	if err != nil {
		return nil, fmt.Errorf("테이블 구조를 읽지 못했습니다: %w", err)
	}

	// The easy screen's answerer, on its own Claude account; a local
	// (Ollama) answerer is skipped because small models get SQL wrong.
	ag := orchestrator.Agent{Model: "sonnet"}
	if c, err := a.Easy(); err == nil {
		if e, err := a.st.Employee(c.AskID); err == nil {
			if x := a.agentFor(e); !x.Local {
				ag = x
			}
		}
	}
	logDir := filepath.Join(a.dataDir, "data", time.Now().Format("20060102-150405.000"))
	os.MkdirAll(logDir, 0o755)

	ans := &DataAnswer{}
	aesKey, err := a.unseal(aesKeyName(projectID))
	if err != nil {
		return nil, err
	}
	prompt := fmt.Sprintf("테이블 구조:\n%s\n질문:\n%s\n", schema, question)
	if aesKey != "" {
		prompt += "\n암호화된 열(프로젝트 코드에서 AES_DECRYPT(UNHEX(열), 키)로 푸는 열)은 코드를 찾아 확인하고 " +
			"CAST(AES_DECRYPT(UNHEX(열), @aes_key) AS CHAR)로 풀어 보여 준다. 키 값은 몰라도 된다(@aes_key에 들어 있음). " +
			"UNHEX 안에는 열이나 CASE만 쓰고 함수는 넣지 않는다. @aes_key 말고 다른 @변수는 쓰지 않는다.\n"
	}
	for attempt := 1; attempt <= 2; attempt++ {
		res, err := (&claudecode.Engine{}).Run(ctx, engine.Spec{
			Prompt: prompt, Dir: proj.Repo, Model: ag.Model, Tools: []string{"Read", "Glob", "Grep"},
			MaxBudgetUSD: 0.5, Timeout: 4 * time.Minute, LogDir: filepath.Join(logDir, fmt.Sprint(attempt)),
			SystemPrompt: dataSystem, JSONSchema: dataSchema,
			ProfileDir: ag.ProfileDir, Env: ag.Env, Secrets: engine.Secrets(proj.Secrets),
		}, func(engine.Event) {})
		ans.CostUSD += res.Usage.CostUSD
		if err != nil {
			return ans, err
		}
		var out struct{ SQL, Note string }
		if err := json.Unmarshal(res.Structured, &out); err != nil {
			return ans, fmt.Errorf("AI 답을 읽지 못했습니다(%s)", res.Status)
		}
		ans.SQL, ans.Note = strings.TrimSpace(out.SQL), strings.TrimSpace(out.Note)
		if ans.SQL == "" {
			return ans, nil
		}
		r, err := dbquery.Run(ctx, db, ans.SQL, aesKey)
		if err == nil {
			ans.Result, ans.Error = r, ""
			return ans, nil
		}
		ans.Error = err.Error()
		prompt += fmt.Sprintf("\n앞서 만든 조회문:\n%s\n실행 오류:\n%s\n고친 조회문으로 다시 답하라.\n", ans.SQL, ans.Error)
	}
	return ans, nil
}
