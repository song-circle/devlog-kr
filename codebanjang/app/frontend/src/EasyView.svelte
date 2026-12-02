<script lang="ts">
  import { Approve, Detail, Discard, Explain, FollowUp, Stop } from '../wailsjs/go/main/App'
  import type { main } from '../wailsjs/go/models'

  type Log = { id: string; t: number; role: string; line: string }
  let { id, live, isRunning, tick, onchanged }: {
    id: string; live: Log[]; isRunning: boolean; tick: number; onchanged: () => void
  } = $props()

  let d = $state<main.Detail | null>(null)
  let error = $state('')
  let busy = $state(false)
  let explaining = $state(false)
  let more = $state('')
  let showDiff = $state(false)

  let readOnly = $derived(['ask', 'plan', 'audit', 'meeting', 'learn'].includes(d?.request.mode ?? ''))
  // The last round only: deploying runs the checks again (round 101~).
  let lastChecks = $derived.by(() => {
    const all = d?.checks ?? []
    const top = Math.max(-1, ...all.map((c) => c.round))
    return all.filter((c) => c.round === top)
  })
  let passed = $derived(lastChecks.filter((c) => c.exitCode === 0 && !c.timedOut).length)
  // What the team is doing now, from the last log line of a role.
  let doing = $derived.by(() => {
    const step: Record<string, string> = { setup: '작업 준비 중', pm: '할 일을 나누는 중', dev: '고치는 중', qa: '고친 내용을 검토하는 중', ask: '프로그램을 살펴보는 중', check: '검사하는 중' }
    for (let i = live.length - 1; i >= 0; i--) {
      const l = live[i]
      if (l.line.startsWith('check')) return step.check
      if (step[l.role]) return step[l.role]
    }
    return '시작하는 중'
  })

  const statusText: Record<string, string> = {
    RUNNING: '진행 중', DONE: '확인을 기다리는 중', NO_CHANGE: 'AI가 물어봤습니다', FAILED: '하지 못했습니다',
    CANCELLED: '중지했습니다', INTERRUPTED: '중간에 끊겼습니다', APPROVED: '반영했습니다', DEV: '개발 서버에 반영했습니다', DISCARDED: '버렸습니다',
  }

  async function load() {
    try {
      const x = await Detail(id)
      x.checks ??= []
      x.tasks ??= []
      d = x
      error = ''
    } catch (e) {
      error = String(e)
    }
  }
  $effect(() => {
    tick
    live.length
    load()
  })

  async function act(fn: (id: string) => Promise<any>, confirmText: string) {
    if (confirmText && !confirm(confirmText)) return
    busy = true
    error = ''
    try {
      await fn(id)
      await load()
      onchanged()
    } catch (e) {
      error = String(e)
    } finally {
      busy = false
    }
  }

  async function explain() {
    explaining = true
    error = ''
    try {
      await Explain(id)
      await load()
    } catch (e) {
      error = String(e)
    } finally {
      explaining = false
    }
  }

  async function followUp() {
    busy = true
    error = ''
    try {
      await FollowUp({ id, answer: more, allowProtected: false, budgetUsd: 1 } as any)
      more = ''
      onchanged()
      await load()
    } catch (e) {
      error = String(e)
    } finally {
      busy = false
    }
  }

  const diffClass = (l: string) =>
    l.startsWith('+++') || l.startsWith('---') ? 'dh' : l.startsWith('+') ? 'da' : l.startsWith('-') ? 'dd' : l.startsWith('@@') ? 'dh' : ''
</script>

{#if d}
  {@const r = d.request}
  {@const st = isRunning ? 'RUNNING' : r.status}
  <div class="wrap">
    <div class="state s-{st}">{readOnly && st === 'DONE' ? '답했습니다' : (statusText[st] ?? st)}</div>
    <h2>{r.text}</h2>

    {#if isRunning}
      <div class="box running">
        <span class="dot"></span> {doing}…
        <button class="right" disabled={busy} onclick={() => act(async (x) => Stop(x), '그만둘까요? 지금까지 한 작업은 반영되지 않습니다.')}>그만두기</button>
      </div>
    {:else if readOnly}
      {#if d.answer}<div class="box answer">{d.answer}</div>{:else}<p class="muted">답을 받지 못했습니다. {r.reason}</p>{/if}
    {:else}
      {#if r.status === 'DONE' || r.status === 'DEV' || r.status === 'APPROVED'}
        <h3>무엇이 바뀌나요</h3>
        {#if d.plainSummary}
          <div class="box answer">{d.plainSummary}</div>
        {:else if explaining}
          <div class="box muted">설명을 쓰는 중…</div>
        {:else}
          <div class="box muted">아직 설명이 없습니다. <button onclick={explain}>설명 만들기</button></div>
        {/if}
        {#if lastChecks.length}
          <p class:good={passed === lastChecks.length} class="checks">{passed === lastChecks.length ? `✔ 자동 검사 ${lastChecks.length}개를 모두 통과했습니다` : `검사 ${passed}/${lastChecks.length} 통과`}</p>
        {:else}
          <p class="checks muted">이 프로그램에는 자동 검사가 없습니다. 반영 전에 담당 개발자에게 확인을 받으세요.</p>
        {/if}
      {:else if r.status === 'NO_CHANGE'}
        <h3>AI가 물어봤습니다</h3>
        <div class="box answer">{d.lastAnswer || r.reason}</div>
      {:else if r.status === 'FAILED' || r.status === 'INTERRUPTED' || r.status === 'CANCELLED'}
        <div class="box muted">{r.reason || '이유가 기록되지 않았습니다.'}</div>
      {/if}

      {#if r.status === 'DONE'}
        <div class="actions">
          <button class="ok" disabled={busy} onclick={() => act(Approve, d?.deployTarget
            ? '개발 서버에 반영할까요?\n\n다른 사람의 최신 변경과 합친 뒤 검사를 다시 하고, 통과하면 반영합니다. 실제 서비스(운영)에는 담당 개발자가 따로 올립니다.'
            : '이 변경을 반영할까요?')}>{busy ? '반영 중… (검사 다시 실행)' : d.deployTarget ? '개발 서버에 반영' : '반영'}</button>
          <button disabled={busy} onclick={() => act(Discard, '이 변경을 버릴까요? 되돌릴 수 없습니다.')}>버리기</button>
        </div>
      {/if}
      {#if r.status === 'DEV'}<p class="good">개발 서버에 반영했습니다. 실제 서비스에는 담당 개발자가 확인한 뒤 올립니다.</p>{/if}

      {#if ['DONE', 'NO_CHANGE', 'FAILED', 'CANCELLED', 'INTERRUPTED'].includes(r.status)}
        <div class="more">
          <label for="more">{r.status === 'NO_CHANGE' ? '답해 주세요' : r.status === 'DONE' ? '더 고칠 점이 있으면 적어 주세요' : '어떻게 해 보면 좋을지 적어 주세요'}</label>
          <textarea id="more" rows="3" bind:value={more}></textarea>
          <div class="row">
            <button class="primary" disabled={busy || !more.trim()} onclick={followUp}>이어서 시키기</button>
            {#if r.status !== 'DONE'}<button disabled={busy} onclick={() => act(Discard, '이 요청을 버릴까요?')}>버리기</button>{/if}
          </div>
        </div>
      {/if}

      {#if d.diff}
        <button class="link" onclick={() => (showDiff = !showDiff)}>{showDiff ? '자세히 닫기' : '자세히 (개발자용 변경 내용)'}</button>
        {#if showDiff}<pre>{#each d.diff.split('\n') as l}<span class={diffClass(l)}>{l}{'\n'}</span>{/each}</pre>{/if}
      {/if}
    {/if}
    <p class="cost">쓴 비용 ${r.costUsd.toFixed(3)}</p>
  </div>
{/if}
{#if error}<p class="err">{error}</p>{/if}

<style>
  .wrap { max-width: 760px; }
  .state { display: inline-block; font-size: 13px; padding: 3px 10px; border-radius: 12px; background: var(--panel2); border: 1px solid var(--border); }
  .s-RUNNING { color: var(--blue); }
  .s-DONE, .s-NO_CHANGE { color: var(--yellow); }
  .s-DEV, .s-APPROVED { color: var(--green); }
  .s-FAILED, .s-INTERRUPTED { color: var(--red); }
  h2 { font-size: 19px; line-height: 1.5; margin: 12px 0 16px; white-space: pre-wrap; }
  h3 { font-size: 15px; margin: 18px 0 8px; }
  .box { background: var(--panel); border: 1px solid var(--border); border-radius: 8px; padding: 14px 16px; }
  .answer { white-space: pre-wrap; line-height: 1.7; font-size: 15px; }
  .running { display: flex; align-items: center; gap: 10px; }
  .right { margin-left: auto; }
  .dot { width: 10px; height: 10px; border-radius: 50%; background: var(--blue); animation: blink 1.2s infinite; }
  @keyframes blink { 50% { opacity: .2; } }
  .checks { margin: 10px 0 0; }
  .good { color: var(--green); }
  .muted { color: var(--muted); }
  .actions { display: flex; gap: 10px; margin-top: 16px; }
  .ok { background: var(--green); color: #0d1117; border-color: var(--green); font-weight: 600; }
  .more { margin-top: 22px; }
  .row { display: flex; gap: 10px; margin-top: 8px; }
  .link { background: none; border: none; color: var(--blue); padding: 0; margin-top: 20px; font-size: 13px; }
  pre { background: var(--panel); border: 1px solid var(--border); border-radius: 8px; padding: 12px; overflow-x: auto; font-family: var(--mono); font-size: 12px; }
  .da { color: var(--green); }
  .dd { color: var(--red); }
  .dh { color: var(--blue); }
  .cost { color: var(--muted); font-size: 12px; margin-top: 24px; }
  .err { color: var(--red); }
</style>
