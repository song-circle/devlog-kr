<script lang="ts">
  import { onMount } from 'svelte'
  import { Easy, Employees, SaveEasy, SetEasyPassword } from '../wailsjs/go/main/App'
  import type { main } from '../wailsjs/go/models'

  let { onswitch }: { onswitch: () => void } = $props()

  let c = $state<main.EasyConfig | null>(null)
  let staff = $state<main.EmployeeView[]>([])
  let error = $state('')
  let saved = $state('')

  const modes = [
    { v: 'solo', name: '혼자 개발', slots: ['dev'] },
    { v: 'team', name: '팀', slots: ['pm', 'dev'] },
    { v: 'review', name: '팀 + QA 리뷰', slots: ['pm', 'dev', 'qa'] },
  ]
  const slotName: Record<string, string> = { pm: 'PM', dev: '개발자', qa: 'QA' }
  let slots = $derived(modes.find((m) => m.v === c?.codeMode)?.slots ?? [])

  onMount(async () => {
    try {
      ;[c, staff] = await Promise.all([Easy(), Employees().then((x) => x ?? [])])
    } catch (e) {
      error = String(e)
    }
  })

  // Lock: leaving the easy screen asks for this password.
  let pwCurrent = $state('')
  let pwNext = $state('')
  let pwNext2 = $state('')
  let pwMsg = $state('')
  async function setPassword(remove: boolean) {
    pwMsg = ''
    if (!remove && pwNext !== pwNext2) {
      pwMsg = '새 암호 두 칸이 다릅니다'
      return
    }
    try {
      await SetEasyPassword(pwCurrent, remove ? '' : pwNext)
      pwCurrent = pwNext = pwNext2 = ''
      c = await Easy()
      pwMsg = remove ? '잠금을 풀었습니다' : '암호를 정했습니다'
    } catch (e) {
      pwMsg = String(e)
    }
  }

  async function save(andSwitch: boolean) {
    if (!c) return
    error = ''
    saved = ''
    try {
      c.enabled = andSwitch
      await SaveEasy({ ...c, budgetUsd: Number(c.budgetUsd), fixRounds: Number(c.fixRounds) } as any)
      saved = '저장했습니다'
      if (andSwitch) onswitch()
    } catch (e) {
      error = String(e)
    }
  }
</script>

<h1>쉬운 화면</h1>
<p class="muted">코드를 모르는 사람이 쓰는 화면입니다. 요청 한 칸과 <b>물어보기</b>·<b>고쳐 줘</b> 버튼만 보이고, 누가 어떻게 일할지는 여기서 정한 값을 씁니다.
  답과 보고는 코드 용어 없이 쓰게 하고, 고친 요청은 끝나면 바뀐 내용을 쉬운 말로 설명합니다(설명 한 번에 haiku로 몇 센트).</p>

{#if c}
  <div class="grid">
    <div>
      <label for="ask">물어보기 — 답할 직원</label>
      <select id="ask" bind:value={c.askId}>
        {#each staff as e}<option value={e.id}>{e.name} · {e.model}</option>{/each}
      </select>
    </div>
    <div>
      <label for="mode">고쳐 줘 — 진행 방식</label>
      <select id="mode" bind:value={c.codeMode}>
        {#each modes as m}<option value={m.v}>{m.name}</option>{/each}
      </select>
    </div>
    {#each slots as slot (slot)}
      <div>
        <label for={'s-' + slot}>{slotName[slot]}</label>
        <select id={'s-' + slot} bind:value={c.team[slot]}>
          {#each staff.filter((e) => e.role === slot) as e}
            <option value={e.id}>{e.name} · {e.model}</option>
          {:else}
            <option value={0}>이 역할의 직원이 없습니다</option>
          {/each}
        </select>
      </div>
    {/each}
    <div>
      <label for="budget">요청 하나당 사용 한도 (API 환산 USD — 넘으면 멈춤)</label>
      <input id="budget" type="number" min="0.1" step="0.5" bind:value={c.budgetUsd} />
    </div>
    <div>
      <label for="fix">검사 실패 시 최대 수정 횟수</label>
      <input id="fix" type="number" min="0" max="10" bind:value={c.fixRounds} />
    </div>
  </div>
  <label class="chk"><input type="checkbox" bind:checked={c.viewOnly} /> 조회 전용 ('고쳐 줘'를 숨기고 물어보기·데이터 보기·운영 오류 로그만)</label>
  <p class="muted small">반영은 '개발 서버에 반영'(개발 브랜치)까지만 할 수 있습니다. 운영 반영은 지금처럼 작업 현황 화면의 PR로만 합니다.</p>
  <h2>잠금</h2>
  <p class="muted small">암호를 정하면 쉬운 화면에서 전체 화면으로 돌아갈 때 암호를 묻습니다(5번 틀리면 30초 대기). 실수로 설정을 건드리지 않게 하는 장치이고,
    이 PC의 폴더나 데이터를 막지는 않습니다.</p>
  <div class="grid">
    {#if c.locked}
      <div>
        <label for="pwc">지금 암호 (바꾸거나 풀 때)</label>
        <input id="pwc" type="password" bind:value={pwCurrent} />
      </div>
      <div></div>
    {/if}
    <div>
      <label for="pwn">{c.locked ? '새 암호' : '암호'} (4자 이상)</label>
      <input id="pwn" type="password" bind:value={pwNext} />
    </div>
    <div>
      <label for="pwn2">한 번 더</label>
      <input id="pwn2" type="password" bind:value={pwNext2} />
    </div>
  </div>
  <div class="actions">
    <button disabled={!pwNext} onclick={() => setPassword(false)}>{c.locked ? '암호 바꾸기' : '암호 정하기'}</button>
    {#if c.locked}<button disabled={!pwCurrent} onclick={() => setPassword(true)}>잠금 풀기</button>{/if}
    <span class="muted">{c.locked ? '🔒 잠금 켜짐' : '잠금 없음'}{pwMsg ? ' · ' + pwMsg : ''}</span>
  </div>

  <div class="actions final">
    <button onclick={() => save(false)}>저장</button>
    <button class="primary" onclick={() => save(true)}>저장하고 쉬운 화면으로 전환</button>
    {#if saved}<span class="muted">{saved}</span>{/if}
  </div>
{/if}
{#if error}<p class="err">{error}</p>{/if}

<style>
  h1 { margin: 0 0 6px; font-size: 22px; }
  .muted { color: var(--muted); line-height: 1.6; }
  .small { font-size: 12px; }
  .grid { display: grid; grid-template-columns: repeat(2, minmax(0, 320px)); gap: 14px 20px; margin-top: 16px; }
  .actions { display: flex; gap: 10px; align-items: center; margin-top: 18px; }
  .final { margin-top: 28px; padding-top: 16px; border-top: 1px solid var(--border); }
  h2 { font-size: 16px; margin: 28px 0 4px; }
  .err { color: var(--red); }
</style>
