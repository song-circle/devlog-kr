<script lang="ts">
  import { onMount } from 'svelte'
  import { Easy, Employees, SaveEasy } from '../wailsjs/go/main/App'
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
      <label for="budget">요청 하나당 예산 (USD)</label>
      <input id="budget" type="number" min="0.1" step="0.5" bind:value={c.budgetUsd} />
    </div>
    <div>
      <label for="fix">검사 실패 시 최대 수정 횟수</label>
      <input id="fix" type="number" min="0" max="10" bind:value={c.fixRounds} />
    </div>
  </div>
  <p class="muted small">반영은 '개발 서버에 반영'(개발 브랜치)까지만 할 수 있습니다. 운영 반영은 지금처럼 작업 현황 화면의 PR로만 합니다.</p>
  <div class="actions">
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
  .err { color: var(--red); }
</style>
