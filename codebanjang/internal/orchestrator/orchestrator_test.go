package orchestrator

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/song-circle/devlog-kr/codebanjang/internal/engine"
	"github.com/song-circle/devlog-kr/codebanjang/internal/knowledge"
	"github.com/song-circle/devlog-kr/codebanjang/internal/store"
)

// fakeEngine plays the PM, the developer and the reviewer from a script.
type fakeEngine struct {
	t       *testing.T
	calls   []engine.Spec
	dev     []func(dir string) // one per developer call, in order
	reviews []review           // one per review call; approve when exhausted
	rules   []ProposedRule     // answer to a rule proposal
	devText []string           // final answer per developer call; "did it" when missing
	devN    int
	revN    int
}

func (f *fakeEngine) Name() string { return "fake" }

func (f *fakeEngine) Run(ctx context.Context, s engine.Spec, on func(engine.Event)) (engine.Result, error) {
	f.calls = append(f.calls, s)
	res := engine.Result{Status: engine.StatusSuccess, Usage: engine.Usage{CostUSD: 0.10}}
	switch {
	case strings.Contains(s.JSONSchema, `"approved"`): // QA reviewer
		rv := review{Approved: true, Summary: "ok", Issues: []reviewIssue{}}
		if f.revN < len(f.reviews) {
			rv = f.reviews[f.revN]
		}
		f.revN++
		res.Structured, _ = json.Marshal(rv)
		return res, nil
	case strings.Contains(s.JSONSchema, `"rules"`): // rule proposals
		res.Structured, _ = json.Marshal(map[string]any{"rules": f.rules})
		return res, nil
	case s.JSONSchema != "": // PM
		res.Structured, _ = json.Marshal(plan{Summary: "두 단계", Tasks: []planTask{
			{Title: "a 만들기", Instructions: "a.txt", Files: []string{"a.txt"}},
			{Title: "b 만들기", Instructions: "b.txt", Files: []string{"b.txt"}},
		}})
		return res, nil
	}
	if f.devN >= len(f.dev) {
		f.t.Fatalf("unexpected developer call %d", f.devN)
	}
	f.dev[f.devN](s.Dir)
	res.Text = "did it"
	if f.devN < len(f.devText) && f.devText[f.devN] != "" {
		res.Text = f.devText[f.devN]
	}
	f.devN++
	return res, nil
}

// Checks pass, but the reviewer finds a defect once; the developer fixes it
// and the second review approves.
func TestReviewRejectsThenApproves(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t,
		dev: []func(string){
			func(d string) { write(t, d, "a.txt", "a\n") },
			func(d string) { write(t, d, "b.txt", "b\n") },
			func(d string) { write(t, d, "b.txt", "b fixed\n") },
		},
		reviews: []review{{Approved: false, Summary: "b가 명세와 다름", Issues: []reviewIssue{{File: "b.txt", Problem: "fixed가 빠짐", Fix: "fixed 추가"}}}},
	}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	out, err := o.Run(context.Background(), Config{Repo: repo, Request: "x", MaxFixRounds: 2, BudgetUSD: 5,
		Checks: []string{"findstr b b.txt"}, Review: true})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != store.ReqDone {
		t.Fatalf("status %s (%s)", out.Status, out.Reason)
	}
	if fe.revN != 2 || fe.devN != 3 {
		t.Errorf("reviews %d, dev calls %d", fe.revN, fe.devN)
	}
	// The reviewer only reads, and its issues reach the developer.
	for _, c := range fe.calls {
		if strings.Contains(c.JSONSchema, `"approved"`) && strings.Join(c.Tools, ",") != "Read,Glob,Grep" {
			t.Errorf("reviewer tools %v", c.Tools)
		}
	}
	if fix := fe.calls[4].Prompt; !strings.Contains(fix, "fixed가 빠짐") {
		t.Errorf("fix prompt lacks review issue:\n%s", fix)
	}
	if b, _ := os.ReadFile(filepath.Join(out.Worktree.Dir, "b.txt")); strings.TrimSpace(string(b)) != "b fixed" {
		t.Errorf("b.txt = %q", b)
	}
}

func write(t *testing.T, dir, name, content string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func newRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	write(t, dir, "guard.txt", "original\n")
	for _, args := range [][]string{
		{"init", "-q"}, {"add", "-A"},
		{"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "init"},
	} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	return dir
}

// The check passes only when b.txt says "ok". The first attempt writes the
// wrong content and also edits a protected file; the fix round corrects it.
func TestPlanWorkCheckFixCommit(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, err := store.Open(filepath.Join(data, "aio.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()

	fe := &fakeEngine{t: t, dev: []func(string){
		func(d string) { write(t, d, "a.txt", "a\n") },
		func(d string) { write(t, d, "b.txt", "wrong\n"); write(t, d, "guard.txt", "tampered\n") },
		func(d string) { write(t, d, "b.txt", "ok\n") },
	}}
	var lines []string
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data, Log: func(role, l string) { lines = append(lines, role+": "+l) }}
	out, err := o.Run(context.Background(), Config{
		Repo: repo, Request: "a와 b를 만들어", MaxFixRounds: 2, BudgetUSD: 1,
		Checks:  []string{`findstr ok b.txt`},
		Protect: []string{"guard.txt"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != store.ReqDone {
		t.Fatalf("status %s (%s)\n%s", out.Status, out.Reason, strings.Join(lines, "\n"))
	}
	if len(fe.calls) != 4 { // pm, dev a, dev b, fix
		t.Errorf("engine calls = %d", len(fe.calls))
	}
	fix := fe.calls[3].Prompt
	if !strings.Contains(fix, "guard.txt") || !strings.Contains(fix, "findstr") {
		t.Errorf("fix prompt lacks the failure details:\n%s", fix)
	}
	// Protected file was restored; the result is committed on the branch.
	if b, _ := os.ReadFile(filepath.Join(out.Worktree.Dir, "guard.txt")); strings.TrimSpace(string(b)) != "original" {
		t.Errorf("guard.txt = %q", b)
	}
	files, _ := exec.Command("git", "-C", out.Worktree.Dir, "show", "--name-only", "--format=", "HEAD").Output()
	if got := strings.Fields(string(files)); strings.Join(got, ",") != "a.txt,b.txt" {
		t.Errorf("committed files = %v", got)
	}
	// The user's own folder is untouched.
	if _, err := os.Stat(filepath.Join(repo, "a.txt")); err == nil {
		t.Error("a.txt appeared in the original folder")
	}

	var checks, failedChecks, runs int
	var cost float64
	db := st.DB()
	db.QueryRow(`SELECT COUNT(*), SUM(exit_code<>0) FROM checks WHERE request_id=?`, out.RequestID).Scan(&checks, &failedChecks)
	db.QueryRow(`SELECT COUNT(*), SUM(cost_usd) FROM runs WHERE request_id=?`, out.RequestID).Scan(&runs, &cost)
	if checks != 2 || failedChecks != 1 || runs != 4 || cost < 0.399 || cost > 0.401 {
		t.Errorf("checks %d (failed %d), runs %d, cost %.3f", checks, failedChecks, runs, cost)
	}
}

func TestBudgetStopsTheTeam(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){func(d string) { write(t, d, "a.txt", "a") }}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	// PM 0.10 + dev 0.10 = 0.20 spent; the second task finds no money left.
	out, err := o.Run(context.Background(), Config{Repo: repo, Request: "x", BudgetUSD: 0.2})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != store.ReqFailed || !strings.Contains(out.Reason, "예산") {
		t.Errorf("status %s reason %q", out.Status, out.Reason)
	}
	if len(fe.calls) != 2 {
		t.Errorf("engine calls = %d, want 2", len(fe.calls))
	}
}

// An employee assigned to a role brings its own model, account folder and
// extra instructions to every run of that role.
func TestAgentsOverrideRole(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){
		func(d string) { write(t, d, "a.txt", "a") },
		func(d string) { write(t, d, "b.txt", "b") },
	}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	out, err := o.Run(context.Background(), Config{Repo: repo, Request: "x", BudgetUSD: 5, PMModel: "sonnet", DevModel: "sonnet",
		Agents: map[string]Agent{"dev": {Name: "김개발", Model: "opus", ProfileDir: `C:\p\dev`, Prompt: "주석은 한국어로"}}})
	if err != nil || out.Status != store.ReqDone {
		t.Fatalf("%v %+v", err, out)
	}
	pm, dev := fe.calls[0], fe.calls[1]
	if pm.Model != "sonnet" || pm.ProfileDir != "" {
		t.Errorf("pm spec %q %q", pm.Model, pm.ProfileDir)
	}
	if dev.Model != "opus" || dev.ProfileDir != `C:\p\dev` || !strings.Contains(dev.SystemPrompt, "주석은 한국어로") {
		t.Errorf("dev spec model %q profile %q", dev.Model, dev.ProfileDir)
	}
	var agent string
	st.DB().QueryRow(`SELECT agent FROM runs WHERE request_id=? AND role='dev' LIMIT 1`, out.RequestID).Scan(&agent)
	if agent != "김개발" {
		t.Errorf("run agent = %q", agent)
	}
}

// Read-only modes work in the project folder itself, make no branch, only
// get read tools, and see the project notes.
func TestReadOnlyModeMakesNoBranch(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){func(string) {}}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	out, err := o.Run(context.Background(), Config{Repo: repo, Request: "구조를 설명해줘", Mode: ModeAsk,
		ProjectNotes: "Go 1.22, 테스트는 표 방식으로"})
	if err != nil || out.Status != store.ReqDone {
		t.Fatalf("%v %+v", err, out)
	}
	c := fe.calls[0]
	if len(fe.calls) != 1 || strings.Join(c.Tools, ",") != "Read,Glob,Grep" || !strings.Contains(c.SystemPrompt, "테스트는 표 방식으로") {
		t.Errorf("calls %d tools %v", len(fe.calls), c.Tools)
	}
	if got, _ := filepath.Abs(c.Dir); !strings.EqualFold(filepath.Clean(got), filepath.Clean(out.Worktree.Repo)) {
		t.Errorf("ran in %s, want the project folder %s", c.Dir, out.Worktree.Repo)
	}
	branches, _ := exec.Command("git", "-C", repo, "branch", "--list").Output()
	if n := len(strings.Fields(strings.ReplaceAll(string(branches), "*", ""))); n != 1 {
		t.Errorf("branches: %q", branches)
	}
	if b, err := os.ReadFile(filepath.Join(out.Dir, "answer.md")); err != nil || string(b) != "did it" {
		t.Errorf("answer.md %q %v", b, err)
	}
	r, _ := st.GetRequest(out.RequestID)
	if r.Mode != ModeAsk || r.Branch != "" {
		t.Errorf("request mode %q branch %q", r.Mode, r.Branch)
	}
}

// Every employee sees the knowledge document in its instructions.
func TestKnowledgeInInstructions(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){func(string) {}}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	if _, err := o.Run(context.Background(), Config{Repo: repo, Request: "주문 화면은 어디야?", Mode: ModeAsk,
		Knowledge: "## 화면·기능 → 코드 지도\n- 주문 목록: web/orders.go"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fe.calls[0].SystemPrompt, "web/orders.go") {
		t.Errorf("knowledge missing from system prompt")
	}
}

// Learn mode: the current document goes in the prompt to be updated, the
// draft keeps the person's section, and nothing is written to the project
// until the person saves it.
func TestLearnDraftsKnowledge(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){func(string) {}}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	current := "# 문서\n\n## 구조\n옛날\n\n" + knowledge.HumanHeading + "\n- 결제는 건드리지 말 것\n"
	out, err := o.Run(context.Background(), Config{Repo: repo, Request: "", Mode: ModeLearn, Knowledge: current})
	if err != nil || out.Status != store.ReqDone {
		t.Fatalf("%v %+v", err, out)
	}
	c := fe.calls[0]
	if !strings.Contains(c.Prompt, "옛날") || strings.Contains(c.SystemPrompt, "옛날") {
		t.Errorf("current document should be in the prompt only")
	}
	if strings.Join(c.Tools, ",") != "Read,Glob,Grep" {
		t.Errorf("tools %v", c.Tools)
	}
	b, _ := os.ReadFile(filepath.Join(out.Dir, "answer.md"))
	if !strings.HasPrefix(string(b), "did it") || !strings.Contains(string(b), "결제는 건드리지 말 것") {
		t.Errorf("draft = %q", b)
	}
	if _, err := os.Stat(knowledge.Path(repo)); err == nil {
		t.Errorf("learn wrote the document into the project")
	}
}

// newRepoIgnoring is newRepo with a committed .gitignore and an ignored
// .env in the project folder (like a real project's local settings).
func newRepoIgnoring(t *testing.T) string {
	t.Helper()
	dir := newRepo(t)
	write(t, dir, ".gitignore", ".env\nbuild/\n")
	for _, args := range [][]string{{"add", "-A"}, {"-c", "user.name=t", "-c", "user.email=t@t", "commit", "-qm", "ignore"}} {
		if out, err := exec.Command("git", append([]string{"-C", dir}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v %s", args, err, out)
		}
	}
	write(t, dir, ".env", "SECRET=1\n")
	return dir
}

// The work folder gets the ignored files and the setup output before the
// developer starts; the check can use them; none of it is committed. The
// copied .env is a secret: it is out of the folder while the developer
// works and back for the check.
func TestPrepareWorkFolder(t *testing.T) {
	repo := newRepoIgnoring(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	var sawEnv, sawBuild bool
	fe := &fakeEngine{t: t, dev: []func(string){func(d string) {
		_, e1 := os.Stat(filepath.Join(d, ".env"))
		_, e2 := os.Stat(filepath.Join(d, "build", "gen.txt"))
		sawEnv, sawBuild = e1 == nil, e2 == nil
		write(t, d, "a.txt", "a\n")
	}}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	out, err := o.Run(context.Background(), Config{Repo: repo, Request: "a", Mode: ModeSolo, BudgetUSD: 1,
		CopyFiles: []string{".env", ".env.local"},
		Setup:     []string{`mkdir build && echo gen> build\gen.txt`},
		Checks:    []string{`findstr SECRET .env && findstr gen build\gen.txt`}})
	if err != nil || out.Status != store.ReqDone {
		t.Fatalf("%v %+v", err, out)
	}
	if sawEnv || !sawBuild {
		t.Errorf("developer saw .env %v (want false), build output %v (want true)", sawEnv, sawBuild)
	}
	if !slices.Contains(fe.calls[0].Secrets, ".env") {
		t.Errorf("engine not told about secrets: %v", fe.calls[0].Secrets)
	}
	if _, err := os.Stat(filepath.Join(out.Worktree.Dir, ".env")); err != nil {
		t.Errorf(".env not back in the work folder after the checks: %v", err)
	}
	files, _ := exec.Command("git", "-C", out.Worktree.Dir, "show", "--name-only", "--format=", "HEAD").Output()
	if got := strings.Fields(string(files)); strings.Join(got, ",") != "a.txt" {
		t.Errorf("committed files = %v", got)
	}
	tasks, _ := st.Tasks(out.RequestID)
	if tasks[0].Kind != "setup" || tasks[0].Status != store.Completed || !strings.Contains(tasks[0].Result, ".env.local") {
		t.Errorf("setup task %+v", tasks[0])
	}
}

// A setup that fails, or that changes files git sees, stops the request
// before any employee runs.
func TestPrepareFailures(t *testing.T) {
	for name, setup := range map[string]string{
		"fails":         `exit 3`,
		"dirties files": `echo x> generated.txt`,
	} {
		t.Run(name, func(t *testing.T) {
			repo := newRepoIgnoring(t)
			data := t.TempDir()
			st, _ := store.Open(filepath.Join(data, "aio.db"))
			defer st.Close()
			fe := &fakeEngine{t: t}
			o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
			out, err := o.Run(context.Background(), Config{Repo: repo, Request: "a", Mode: ModeSolo, BudgetUSD: 1, Setup: []string{setup}})
			if err != nil || out.Status != store.ReqFailed || !strings.Contains(out.Reason, "작업 폴더 준비") {
				t.Fatalf("%v %+v", err, out)
			}
			if len(fe.calls) != 0 {
				t.Errorf("engine ran %d times", len(fe.calls))
			}
		})
	}
}

// Bug 017: the developer stopped to ask a question and changed nothing.
// The checks pass on the unchanged code, but that is not finished work.
func TestNoChangeIsNotDone(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){func(string) {}}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	out, err := o.Run(context.Background(), Config{Repo: repo, Request: "필드를 추가해", Mode: ModeSolo, BudgetUSD: 1,
		Checks: []string{"exit 0"}})
	if err != nil {
		t.Fatal(err)
	}
	if out.Status != store.ReqNoChange || !strings.Contains(out.Reason, "did it") {
		t.Errorf("status %s reason %q", out.Status, out.Reason)
	}
	if head, _ := exec.Command("git", "-C", out.Worktree.Dir, "rev-parse", "HEAD").Output(); strings.TrimSpace(string(head)) != out.Worktree.Base {
		t.Errorf("a commit was made")
	}
}

// The developer asked a question (NO_CHANGE); the person answers and the
// same request continues in its work folder: changes, checks, commit. A
// second follow-up on the finished work adds another commit.
func TestFollowUp(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){
		func(string) {}, // asks instead of working
		func(d string) { write(t, d, "a.txt", "ok\n") },
		func(d string) { write(t, d, "b.txt", "more\n") },
	}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	cfg := Config{Repo: repo, Request: "a를 만들어", Mode: ModeSolo, BudgetUSD: 5, Checks: []string{"exit 0"}}
	out, err := o.Run(context.Background(), cfg)
	if err != nil || out.Status != store.ReqNoChange {
		t.Fatalf("%v %+v", err, out)
	}
	out2, err := o.FollowUp(context.Background(), cfg, out.RequestID, out.Worktree, "1번으로 진행해")
	if err != nil || out2.Status != store.ReqDone {
		t.Fatalf("%v %+v", err, out2)
	}
	p := fe.calls[1].Prompt
	if !strings.Contains(p, "1번으로 진행해") || !strings.Contains(p, "did it") || !strings.Contains(p, "바뀐 파일은 없다") {
		t.Errorf("follow-up prompt:\n%s", p)
	}
	out3, err := o.FollowUp(context.Background(), cfg, out.RequestID, out.Worktree, "b도 추가해")
	if err != nil || out3.Status != store.ReqDone {
		t.Fatalf("%v %+v", err, out3)
	}
	if !strings.Contains(fe.calls[2].Prompt, "a.txt") {
		t.Errorf("second follow-up does not see earlier changes:\n%s", fe.calls[2].Prompt)
	}
	n, _ := exec.Command("git", "-C", out.Worktree.Dir, "rev-list", "--count", out.Worktree.Base+"..HEAD").Output()
	if strings.TrimSpace(string(n)) != "2" {
		t.Errorf("commits on the request branch = %s", n)
	}
	msg, _ := exec.Command("git", "-C", out.Worktree.Dir, "log", "-1", "--format=%B").Output()
	if !strings.Contains(string(msg), "- 1번으로 진행해") || !strings.Contains(string(msg), "- b도 추가해") {
		t.Errorf("commit message lacks the follow-ups:\n%s", msg)
	}
	tasks, _ := st.Tasks(out.RequestID)
	var kinds []string
	for _, tk := range tasks {
		kinds = append(kinds, tk.Kind)
	}
	if strings.Join(kinds, ",") != "work,followup,followup" {
		t.Errorf("tasks %v", kinds)
	}
}

// After a request where the person had to step in, an employee proposes
// rules; they become pending candidates of the project. A request that
// went through untouched has nothing to learn and costs no run.
func TestProposeRules(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){func(string) {}, func(d string) { write(t, d, "a.txt", "a\n") }},
		rules: []ProposedRule{{Rule: "테스트의 구조체 리터럴은 필드 이름을 쓴다", Why: "사람이 테스트를 그렇게 바꾸라고 했다"}, {Rule: " ", Why: "빈 규칙은 버린다"}}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	cfg := Config{Repo: repo, Request: "필드 추가", Mode: ModeSolo, BudgetUSD: 5, ProjectID: 7}
	out, _ := o.Run(context.Background(), cfg)
	r, _ := st.GetRequest(out.RequestID)
	if _, err := o.ProposeRules(context.Background(), r, "", Agent{}); !errors.Is(err, ErrNothingToLearn) {
		t.Fatalf("untouched request: %v", err)
	}
	calls := len(fe.calls)
	o.FollowUp(context.Background(), cfg, out.RequestID, out.Worktree, "테스트도 필드 이름 있는 형태로 바꿔")
	r, _ = st.GetRequest(out.RequestID)
	got, err := o.ProposeRules(context.Background(), r, "", Agent{})
	if err != nil || len(got) != 1 {
		t.Fatalf("%v %v", got, err)
	}
	p := fe.calls[len(fe.calls)-1]
	if len(fe.calls) != calls+2 || !strings.Contains(p.Prompt, "테스트도 필드 이름 있는 형태로") || p.Model != "haiku" {
		t.Errorf("rules prompt/model: %s %q", p.Model, p.Prompt)
	}
	cs, _ := st.RuleCandidates(7, store.RulePending)
	if len(cs) != 1 || cs[0].RequestID != out.RequestID {
		t.Errorf("candidates %+v", cs)
	}
}

// Read-only modes run in the project folder itself: its .env must stay
// where it is (the engine's rules keep the employee from reading it), and
// the project's own secret patterns reach the engine.
func TestReadOnlyKeepsProjectSecrets(t *testing.T) {
	repo := newRepoIgnoring(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	var sawEnv bool
	fe := &fakeEngine{t: t, dev: []func(string){func(d string) {
		_, err := os.Stat(filepath.Join(d, ".env"))
		sawEnv = err == nil
	}}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	if _, err := o.Run(context.Background(), Config{Repo: repo, Request: "설정은?", Mode: ModeAsk, BudgetUSD: 1,
		Secrets: []string{"config/prod.json"}}); err != nil {
		t.Fatal(err)
	}
	if !sawEnv {
		t.Error("the project's own .env was moved in a read-only mode")
	}
	if s := fe.calls[0].Secrets; !slices.Contains(s, ".env") || !slices.Contains(s, "config/prod.json") {
		t.Errorf("secrets given to the engine: %v", s)
	}
}

// Employees are told that secret files are hidden, so they do not report
// them as missing.
func TestSecretsExplainedToEmployees(t *testing.T) {
	repo := newRepoIgnoring(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){func(string) {}}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	if _, err := o.Run(context.Background(), Config{Repo: repo, Request: "설정은?", Mode: ModeAsk, BudgetUSD: 1}); err != nil {
		t.Fatal(err)
	}
	if s := fe.calls[0].SystemPrompt; !strings.Contains(s, "비밀 파일(.env, .env.*") || !strings.Contains(s, "단정하지 말고") {
		t.Errorf("system prompt does not explain hidden secrets:\n%s", s)
	}
}


func TestIsQuestion(t *testing.T) {
	for text, want := range map[string]bool{
		"질문: 필드를 추가하면 테스트가 깨집니다": true, "**질문:** 어떻게 할까요?": true, "  질문 : 1번?": true, "## 질문：골라 주세요": true,
		"필드를 추가했습니다. 질문: 없음": false, "질문이 있습니다": false, "did it": false,
	} {
		if got := isQuestion(text); got != want {
			t.Errorf("isQuestion(%q) = %v, want %v", text, got, want)
		}
	}
}

// A developer that ends with "질문:" stops the request (bug 020): no fix
// round that could change the request to get the checks to pass, nothing
// committed, NO_CHANGE so the screen asks for an answer.
func TestDeveloperQuestionStops(t *testing.T) {
	for _, tc := range []struct {
		name    string
		dev     []func(string)
		text    []string
		checks  int
		devRuns int
	}{
		{"first run asks", []func(string){func(d string) {}}, []string{"질문: 필드를 추가하면 테스트가 컴파일되지 않습니다. 1) 테스트 수정 허용 2) 보류"}, 0, 1},
		{"fix round asks", []func(string){func(d string) { write(t, d, "a.txt", "a") }, func(d string) {}},
			[]string{"", "질문: 요구사항을 지키면서 검사를 통과할 방법이 없습니다"}, 1, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := newRepo(t)
			data := t.TempDir()
			st, _ := store.Open(filepath.Join(data, "aio.db"))
			defer st.Close()
			fe := &fakeEngine{t: t, dev: tc.dev, devText: tc.text}
			o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
			out, err := o.Run(context.Background(), Config{Repo: repo, Request: "a", Mode: ModeSolo, BudgetUSD: 1, MaxFixRounds: 3,
				Checks: []string{`findstr NEVER a.txt`}})
			if err != nil {
				t.Fatal(err)
			}
			if out.Status != store.ReqNoChange || !strings.Contains(out.Reason, "질문하고 멈췄습니다") {
				t.Errorf("status %s reason %q", out.Status, out.Reason)
			}
			if fe.devN != tc.devRuns {
				t.Errorf("developer ran %d times, want %d", fe.devN, tc.devRuns)
			}
			checks, _ := st.Checks(out.RequestID)
			if len(checks) != tc.checks {
				t.Errorf("checks run %d, want %d", len(checks), tc.checks)
			}
			if out.Worktree.Head() != out.Worktree.Base {
				t.Error("a question must not be committed")
			}
			if tc.checks > 0 && !strings.Contains(out.Reason, "a.txt") {
				t.Errorf("reason should list the changes left in the work folder: %q", out.Reason)
			}
		})
	}
}

func TestDeveloperRulesKeepRequest(t *testing.T) {
	for name, s := range map[string]string{
		"dev": devSystemPrompt(nil, []string{"*_test.go"}), "fix": fixPrompt("필드를 추가해 줘", 1, "FAIL"),
	} {
		if !strings.Contains(s, "질문:") || !strings.Contains(s, "요구사항") {
			t.Errorf("%s prompt does not tell the developer to ask instead of changing the request: %s", name, s)
		}
	}
}
