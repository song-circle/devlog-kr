<script lang="ts">
  import { onMount } from 'svelte'
  import { Easy, HasProjectDB, HasProjectLog, LastProjectID, ProjectLogErrors, Projects, QueryData, StartEasy } from '../wailsjs/go/main/App'
  import type { store } from '../wailsjs/go/models'

  let { onstarted }: { onstarted: (id: string) => void } = $props()

  let projects = $state<store.Project[]>([])
  let projectId = $state(0)
  let request = $state('')
  let busy = $state(false)
  let error = $state('')
  let hasDB = $state(false)
  let data = $state<any | null>(null)
  let showSQL = $state(false)
  let viewOnly = $state(false)

  $effect(() => {
    const id = projectId
    data = null
    logText = null
    if (id) HasProjectDB(id).then((v) => (hasDB = v))
    if (id) HasProjectLog(id).then((v) => (hasLog = v))
  })

  // Production error log: shown first (personal data hidden), sent to the AI only on request.
  let hasLog = $state(false)
  let logText = $state<string | null>(null)
  async function readLog() {
    error = ''
    busy = true
    logText = null
    try {
      logText = await ProjectLogErrors(projectId)
    } catch (e) {
      error = String(e)
    } finally {
      busy = false
    }
  }
  function askWithLog() {
    const q = request.trim() || '최근 운영 오류가 왜 났는지 코드에서 찾아 쉬운 말로 설명해 줘'
    start('ask', q + '\n\n운영 서버 오류 로그(개인정보는 가림):\n' + logText)
  }

  async function lookup() {
    error = ''
    busy = true
    data = null
    showSQL = false
    try {
      data = await QueryData(projectId, request)
    } catch (e) {
      error = String(e)
    } finally {
      busy = false
    }
  }

  onMount(async () => {
    try {
      viewOnly = (await Easy())?.viewOnly ?? false
      projects = (await Projects()) ?? []
      const last = await LastProjectID()
      projectId = projects.some((p) => p.id === last) ? last : (projects[0]?.id ?? 0)
    } catch (e) {
      error = String(e)
    }
  })

  async function start(kind: 'ask' | 'fix', text = request) {
    error = ''
    busy = true
    try {
      const id = await StartEasy({ projectId, request: text, kind } as any)
      request = ''
      onstarted(id)
    } catch (e) {
      error = String(e)
    } finally {
      busy = false
    }
  }
</script>

<div class="wrap">
  <h1>무엇을 도와드릴까요?</h1>
  {#if projects.length === 0}
    <p class="muted">아직 등록된 프로그램이 없습니다. 담당 개발자에게 등록을 부탁하세요.</p>
  {:else}
    {#if projects.length > 1}
      <label for="proj">어느 프로그램인가요?</label>
      <select id="proj" bind:value={projectId}>
        {#each projects as p}<option value={p.id}>{p.name}</option>{/each}
      </select>
    {/if}
    <textarea rows="7" bind:value={request}
      placeholder={'궁금한 점이나 바꾸고 싶은 점을 평소 말투로 적어 주세요.\n\n예) 주문 목록에서 취소된 주문은 어떻게 보여?\n예) 주문 목록 화면에 "배송 메모" 칸을 추가해 줘.'}></textarea>
    <div class="buttons" class:three={hasDB}>
      <button class="big" disabled={busy || !projectId || !request.trim()} onclick={() => start('ask')}>
        <b>물어보기</b><span>프로그램은 그대로 두고 답만 받습니다</span>
      </button>
      {#if !viewOnly}
        <button class="big primary" disabled={busy || !projectId || !request.trim()} onclick={() => start('fix')}>
          <b>고쳐 줘</b><span>따로 고쳐 보고, 확인한 뒤에 반영합니다</span>
        </button>
      {/if}
      {#if hasDB}
        <button class="big" disabled={busy || !projectId || !request.trim()} onclick={lookup}>
          <b>{busy && !data ? '찾는 중…' : '데이터 보기'}</b><span>저장된 자료를 표로 봅니다 (읽기만 함)</span>
        </button>
      {/if}
    </div>
    {#if hasLog}
      <button class="logbtn" disabled={busy || !projectId} onclick={readLog}>{busy && logText === null ? '읽는 중…' : '운영 오류 로그 보기'}</button>
    {/if}
    {#if !viewOnly}<p class="muted small">고친 내용은 바로 반영되지 않습니다. 끝나면 무엇이 바뀌었는지 설명을 보고 '개발 서버에 반영'을 눌러야 반영됩니다.</p>{/if}
  {/if}
  {#if error}<p class="err">{error}</p>{/if}
  {#if logText !== null}
    <div class="data">
      {#if logText}
        <p class="muted small">최근 오류 (이름·전화번호 등은 가림). 아래 내용만 AI에게 보냅니다. 위 칸에 상황을 적으면 함께 보냅니다.</p>
        <pre class="log">{logText}</pre>
        <button class="primary" disabled={busy} onclick={askWithLog}>이 로그로 원인 찾아 줘</button>
      {:else}
        <p class="muted">최근 로그에 오류가 없습니다.</p>
      {/if}
    </div>
  {/if}
  {#if data}
    <div class="data">
      {#if data.note}<p class="note">{data.note}</p>{/if}
      {#if data.result}
        <p class="muted small">{data.result.rows.length}건{data.result.truncated ? ' (앞의 1000건만 보여 줍니다)' : ''}</p>
        <div class="tbl">
          <table>
            <thead><tr>{#each data.result.columns as c}<th>{c}</th>{/each}</tr></thead>
            <tbody>
              {#each data.result.rows as r}<tr>{#each r as v}<td class:null={v === null}>{v ?? '없음'}</td>{/each}</tr>{/each}
            </tbody>
          </table>
        </div>
      {:else if data.error}
        <p class="err">자료를 가져오지 못했습니다. 질문을 조금 바꿔 다시 해 보세요.</p>
      {/if}
      {#if data.sql}
        <button class="link" onclick={() => (showSQL = !showSQL)}>{showSQL ? '자세히 닫기' : '자세히 (개발자용 조회문)'}</button>
        {#if showSQL}<pre>{data.sql}{data.error ? '\n\n오류: ' + data.error : ''}</pre>{/if}
      {/if}
    </div>
  {/if}
</div>

<style>
  .wrap { max-width: 720px; }
  h1 { margin: 0 0 16px; font-size: 24px; }
  textarea { font-size: 15px; line-height: 1.6; }
  .buttons { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-top: 14px; }
  .big { display: flex; flex-direction: column; gap: 4px; padding: 14px 16px; text-align: left; }
  .big b { font-size: 17px; }
  .big span { font-size: 12px; opacity: .8; }
  .muted { color: var(--muted); line-height: 1.6; }
  .small { font-size: 12px; margin-top: 12px; }
  .err { color: var(--red); }
  .three { grid-template-columns: 1fr 1fr 1fr; }
  .logbtn { margin-top: 12px; }
  .log { max-height: 50vh; overflow: auto; }
  .data { margin-top: 20px; }
  .note { white-space: pre-wrap; line-height: 1.7; }
  .tbl { overflow: auto; max-height: 60vh; border: 1px solid var(--border); border-radius: 8px; }
  table { border-collapse: collapse; font-size: 13px; }
  th, td { padding: 6px 10px; border-bottom: 1px solid var(--border); text-align: left; white-space: nowrap; }
  th { position: sticky; top: 0; background: var(--panel2); }
  .null { color: var(--muted); }
  .link { background: none; border: none; color: var(--blue); padding: 0; margin-top: 12px; font-size: 13px; }
  pre { background: var(--panel); border: 1px solid var(--border); border-radius: 8px; padding: 12px; white-space: pre-wrap; font-family: var(--mono); font-size: 12px; }
</style>
