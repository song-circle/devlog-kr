package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/wailsapp/wails/v2/pkg/runtime"

	"github.com/song-circle/devlog-kr/codebanjang/internal/engine/claudecode"
	"github.com/song-circle/devlog-kr/codebanjang/internal/orchestrator"
	"github.com/song-circle/devlog-kr/codebanjang/internal/store"
	"github.com/song-circle/devlog-kr/codebanjang/internal/workspace"
)

// The easy screen is for people who do not read code: one box and two
// buttons ("ask" and "change it"). Who works, how, and with what budget
// is set once on the normal screen and kept in EasyConfig. Answers and
// reports are written in plain words, and a finished change comes with a
// short plain explanation instead of a diff.

// EasyConfig holds the easy screen's switch and the defaults it uses.
type EasyConfig struct {
	Enabled   bool             `json:"enabled"`
	AskID     int64            `json:"askId"`    // who answers questions
	CodeMode  string           `json:"codeMode"` // solo / team / review
	Team      map[string]int64 `json:"team"`     // pm / dev / qa -> employee id
	BudgetUSD float64          `json:"budgetUsd"`
	FixRounds int              `json:"fixRounds"`
	Locked    bool             `json:"locked"` // leaving needs a password (read only, see easylock.go)
	ViewOnly  bool             `json:"viewOnly"` // no "고쳐 줘": ask, data and error log only
}

const easyKey = "easy_config"

// explainAgent writes the plain explanation: a light model on the PC's
// default login (it reads only the request and the diff).
var explainAgent = orchestrator.Agent{Name: "설명", Model: "haiku"}

// Easy returns the easy screen settings, filling unset ones with the
// first employee of each role.
func (a *App) Easy() (*EasyConfig, error) {
	if err := a.ready(); err != nil {
		return nil, err
	}
	c := &EasyConfig{CodeMode: orchestrator.ModeSolo, BudgetUSD: 2, FixRounds: 3, Team: map[string]int64{}}
	if v, _ := a.st.Setting(easyKey); v != "" {
		json.Unmarshal([]byte(v), c)
	}
	if c.Team == nil {
		c.Team = map[string]int64{}
	}
	c.Locked = a.easyLocked()
	staff, err := a.st.Employees()
	if err != nil {
		return nil, err
	}
	exists := func(id int64, role string) bool {
		for _, e := range staff {
			if e.ID == id && (role == "" || e.Role == role) {
				return true
			}
		}
		return false
	}
	first := func(role string) int64 {
		for _, e := range staff {
			if role == "" || e.Role == role {
				return e.ID
			}
		}
		return 0
	}
	if !exists(c.AskID, "") {
		c.AskID = first("")
	}
	for _, role := range []string{"pm", "dev", "qa"} {
		if !exists(c.Team[role], role) {
			c.Team[role] = first(role)
		}
	}
	return c, nil
}

// SaveEasy stores the easy screen settings.
func (a *App) SaveEasy(c EasyConfig) error {
	if err := a.ready(); err != nil {
		return err
	}
	if cur, err := a.Easy(); err == nil && cur.Enabled && cur.Locked {
		return errors.New("쉬운 화면이 잠겨 있습니다. 암호로 전체 화면에 돌아간 뒤 바꾸세요")
	}
	c.Locked = false // derived from the stored password, never saved
	if orchestrator.ReadOnly(c.CodeMode) {
		return errors.New("고쳐 줘의 진행 방식은 혼자 개발·팀·팀 + QA 리뷰 중 하나입니다")
	}
	if _, err := slotsFor(c.CodeMode); err != nil {
		return err
	}
	if c.BudgetUSD <= 0 {
		return errors.New("예산은 0보다 커야 합니다")
	}
	if c.FixRounds < 0 || c.FixRounds > 10 {
		return errors.New("최대 수정 횟수는 0~10입니다")
	}
	b, _ := json.Marshal(c)
	return a.st.SetSetting(easyKey, string(b))
}

// EasyStartInput is the easy screen's form: kind "ask" or "fix".
type EasyStartInput struct {
	ProjectID int64  `json:"projectId"`
	Request   string `json:"request"`
	Kind      string `json:"kind"`
}

// StartEasy starts a request with the easy screen's defaults.
func (a *App) StartEasy(in EasyStartInput) (string, error) {
	c, err := a.Easy()
	if err != nil {
		return "", err
	}
	s := StartInput{ProjectID: in.ProjectID, Request: in.Request, BudgetUSD: c.BudgetUSD, FixRounds: c.FixRounds, Plain: true}
	switch in.Kind {
	case "ask":
		a.pullImported(in.ProjectID)
		s.Mode, s.Team = orchestrator.ModeAsk, map[string]int64{"ask": c.AskID}
	case "fix":
		if c.ViewOnly {
			return "", errors.New("조회 전용 화면에서는 고칠 수 없습니다")
		}
		s.Mode, s.Team = c.CodeMode, c.Team
	default:
		return "", fmt.Errorf("알 수 없는 요청 종류: %s", in.Kind)
	}
	return a.Start(s)
}

// requestDiff is the change a code request made so far ("" if none).
func (a *App) requestDiff(r store.RequestRow) string {
	var d string
	switch r.Status {
	case store.ReqDone, store.ReqApproved:
		d, _ = workspace.DiffBranch(r.Repo, r.Base, r.Branch)
	case store.ReqDev:
		if work := a.st.WorkCommit(r.ID); work != "" {
			d, _ = workspace.DiffBranch(r.Repo, r.Base, work)
		}
	}
	return d
}

func (a *App) explain(ctx context.Context, id string) (string, error) {
	r, err := a.st.GetRequest(id)
	if err != nil {
		return "", err
	}
	if readOnly(r) {
		return "", errors.New("코드 수정 요청만 설명합니다")
	}
	start := time.Now()
	o := &orchestrator.Orchestrator{Engine: &claudecode.Engine{}, Store: a.st, DataDir: a.dataDir,
		Log: func(role, line string) {
			runtime.EventsEmit(a.ctx, "log", LogLine{ID: id, Seconds: time.Since(start).Seconds(), Role: role, Line: line})
		}}
	return o.Explain(ctx, r, a.st.LastResult(id, "dev"), a.requestDiff(r), explainAgent)
}

// Explain (re)writes the plain explanation of a request's change.
func (a *App) Explain(id string) (string, error) {
	if err := a.ready(); err != nil {
		return "", err
	}
	return a.explain(context.Background(), id)
}

// autoExplain explains a change once it passed, for requests made on the
// easy screen. Errors are only logged: the screen offers a retry button.
func (a *App) autoExplain(id string) {
	r, err := a.st.GetRequest(id)
	if err != nil || readOnly(r) || r.Status != store.ReqDone || !isPlain(r.Config) {
		return
	}
	if _, err := a.explain(context.Background(), id); err != nil {
		runtime.EventsEmit(a.ctx, "log", LogLine{ID: id, Role: "system", Line: "쉬운 설명 만들기 실패: " + err.Error()})
	}
}

func isPlain(config string) bool {
	var c struct {
		Plain bool `json:"plain"`
	}
	json.Unmarshal([]byte(config), &c)
	return c.Plain
}
