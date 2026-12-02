package orchestrator

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/song-circle/devlog-kr/codebanjang/internal/store"
)

// A request from the easy screen tells employees to talk in plain words,
// and its change can be explained and stored for the request.
func TestPlainRequestAndExplain(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t,
		dev: []func(string){
			func(dir string) { os.WriteFile(filepath.Join(dir, "a.txt"), []byte("a\n"), 0o644) },
			func(string) {}, // the explanation
		},
		devText: []string{"", "가격 표시에 쉼표가 들어갑니다."},
	}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	out, err := o.Run(context.Background(), Config{Repo: repo, Request: "a 만들어 줘", Mode: ModeSolo, BudgetUSD: 1, Plain: true})
	if err != nil || out.Status != store.ReqDone {
		t.Fatalf("%v %+v", err, out)
	}
	if !strings.Contains(fe.calls[0].SystemPrompt, "개발자가 아니고") {
		t.Errorf("developer was not told to use plain words")
	}
	r, _ := st.GetRequest(out.RequestID)
	got, err := o.Explain(context.Background(), r, "did it", "+a", Agent{})
	if err != nil || got != "가격 표시에 쉼표가 들어갑니다." {
		t.Fatalf("explain %q %v", got, err)
	}
	c := fe.calls[len(fe.calls)-1]
	if c.Model != "haiku" || !strings.Contains(c.Prompt, "+a") || !strings.Contains(c.Prompt, "a 만들어 줘") {
		t.Errorf("explain call model %q prompt %q", c.Model, c.Prompt)
	}
	if s := st.PlainSummary(out.RequestID); s != got {
		t.Errorf("stored %q", s)
	}
	if _, err := o.Explain(context.Background(), r, "", "", Agent{}); err == nil {
		t.Error("explained an empty change")
	}
}

// Without the easy screen the instructions stay as they were.
func TestNotPlainByDefault(t *testing.T) {
	repo := newRepo(t)
	data := t.TempDir()
	st, _ := store.Open(filepath.Join(data, "aio.db"))
	defer st.Close()
	fe := &fakeEngine{t: t, dev: []func(string){func(string) {}}}
	o := &Orchestrator{Engine: fe, Store: st, DataDir: data}
	if _, err := o.Run(context.Background(), Config{Repo: repo, Request: "구조는?", Mode: ModeAsk}); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(fe.calls[0].SystemPrompt, "개발자가 아니고") {
		t.Error("plain rule added without the easy screen")
	}
}
