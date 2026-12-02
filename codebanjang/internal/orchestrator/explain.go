package orchestrator

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/song-circle/devlog-kr/codebanjang/internal/engine"
	"github.com/song-circle/devlog-kr/codebanjang/internal/store"
)

// Plain words for people who do not read code: the easy screen asks
// employees to talk without code terms, and after a code change an
// employee explains what changed so the person can decide to deploy it
// without reading the diff.

// plainRule is added to every employee's instructions on the easy screen.
// It overrides the read-only modes' rule to cite file paths and lines:
// with both, the answer kept paths, code and markdown (bug 022).
const plainRule = "[가장 중요한 규칙 — 위의 다른 지시와 부딪히면 이 규칙이 우선한다]\n" +
	"요청한 사람은 개발자가 아니고, 답은 마크다운을 그리지 않는 평문 화면에 그대로 보인다. 그 사람에게 하는 말(답변, 보고, 질문)은:\n" +
	"- 화면과 동작 기준의 쉬운 말로 쓴다. 코드, 함수·변수 이름, 파일 경로, 줄 번호를 본문에 쓰지 않는다. 꼭 필요한 용어는 한 번 풀어서 설명한다.\n" +
	"- 마크다운 기호(**, `, #, 표)를 쓰지 않는다. 목록이 필요하면 '1.' 같은 번호만 쓴다.\n" +
	"- 위에서 근거 파일 경로를 적으라고 했더라도 본문에는 쓰지 않고, 맨 끝에 '확인한 곳: 파일 이름' 한 줄로만 남긴다.\n" +
	"- 확실하지 않은 것은 확실하지 않다고 쓴다.\n" +
	"코드와 파일 작업 자체는 평소대로 정확하게 한다."

const explainSystem = "너는 개발자가 아닌 사람에게 코드 변경을 설명하는 동료다. 아래 요청과 실제 변경 내용(diff)을 읽고 설명을 쓴다.\n" +
	"규칙:\n" +
	"- 한국어 3~6줄. 첫 줄은 '무엇이 달라지는지' 한 문장.\n" +
	"- 화면·동작·데이터 기준으로 쓴다. 코드 용어, 파일 경로, 함수 이름은 쓰지 않는다.\n" +
	"- diff에 실제로 있는 변경만 쓴다. 개발자 보고와 diff가 다르면 diff를 믿는다.\n" +
	"- 요청과 다르게 했거나 요청에 없던 것을 바꿨으면 '확인할 점:'으로 시작하는 줄에 쓴다.\n" +
	"- 마크다운 기호(**, `, #) 없이 평문으로, 인사말·머리말 없이 설명만 쓴다."

// maxExplainDiff keeps the prompt small; a longer diff is cut.
const maxExplainDiff = 40000

func explainPrompt(request, report, diff string) string {
	if len(diff) > maxExplainDiff {
		diff = diff[:maxExplainDiff] + "\n... (이하 생략)"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "요청:\n%s\n", request)
	if report = strings.TrimSpace(report); report != "" {
		fmt.Fprintf(&b, "\n개발자의 마지막 보고:\n%s\n", tail(report, 3000))
	}
	fmt.Fprintf(&b, "\n변경 내용(diff):\n%s\n", diff)
	return b.String()
}

// Explain has an employee describe a finished code change in plain words
// and stores it as the request's plain summary.
func (o *Orchestrator) Explain(ctx context.Context, r store.RequestRow, report, diff string, ag Agent) (string, error) {
	if ReadOnly(r.Mode) {
		return "", errors.New("코드 수정 요청만 설명합니다")
	}
	if strings.TrimSpace(diff) == "" {
		return "", errors.New("바뀐 내용이 없습니다")
	}
	model := ag.Model
	if model == "" {
		model = "haiku"
	}
	logDir := filepath.Join(o.DataDir, "requests", r.ID, fmt.Sprintf("explain-%d", time.Now().Unix()))
	os.MkdirAll(logDir, 0o755)
	start := time.Now()
	// Everything it needs is in the prompt; reading the folder is only a
	// fallback, so the read tools stay and secrets stay hidden.
	res, runErr := o.Engine.Run(ctx, engine.Spec{
		Prompt: explainPrompt(r.Text, report, diff), Dir: r.Repo, Model: model, Tools: []string{"Read", "Glob", "Grep"},
		MaxBudgetUSD: 0.3, Timeout: 3 * time.Minute, LogDir: logDir, SystemPrompt: explainSystem,
		ProfileDir: ag.ProfileDir, Env: ag.Env, Secrets: engine.Secrets(secretsOf(r.Config)),
	}, func(engine.Event) {})
	o.Store.AddRun(store.Run{RequestID: r.ID, Role: "explain", Engine: o.Engine.Name(), Model: model, Status: string(res.Status),
		Turns: res.Turns, ToolCalls: res.ToolCalls, ToolErrors: res.ToolErrors, Denials: res.Denials,
		InputTokens: res.Usage.InputTokens, OutputTokens: res.Usage.OutputTokens, CacheRead: res.Usage.CacheReadTokens, CacheWrite: res.Usage.CacheCreateTokens,
		CostUSD: res.Usage.CostUSD, CostEstimated: res.Usage.CostEstimated, Duration: time.Since(start), LogDir: logDir, ResultText: res.Text, StartedAt: start, Agent: ag.Name})
	if runErr != nil {
		return "", runErr
	}
	if res.Status != engine.StatusSuccess {
		return "", fmt.Errorf("설명 만들기 실패: %s", res.Status)
	}
	text := strings.TrimSpace(res.Text)
	if text == "" {
		return "", errors.New("설명이 비어 있습니다")
	}
	if err := o.Store.SetPlainSummary(r.ID, text); err != nil {
		return "", err
	}
	o.log("system", "plain summary written")
	return text, nil
}
