<script lang="ts">
  import { onMount } from 'svelte'
  import { LastProjectID, Projects, StartEasy } from '../wailsjs/go/main/App'
  import type { store } from '../wailsjs/go/models'

  let { onstarted }: { onstarted: (id: string) => void } = $props()

  let projects = $state<store.Project[]>([])
  let projectId = $state(0)
  let request = $state('')
  let busy = $state(false)
  let error = $state('')

  onMount(async () => {
    try {
      projects = (await Projects()) ?? []
      const last = await LastProjectID()
      projectId = projects.some((p) => p.id === last) ? last : (projects[0]?.id ?? 0)
    } catch (e) {
      error = String(e)
    }
  })

  async function start(kind: 'ask' | 'fix') {
    error = ''
    busy = true
    try {
      const id = await StartEasy({ projectId, request, kind } as any)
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
    <div class="buttons">
      <button class="big" disabled={busy || !projectId || !request.trim()} onclick={() => start('ask')}>
        <b>물어보기</b><span>프로그램은 그대로 두고 답만 받습니다</span>
      </button>
      <button class="big primary" disabled={busy || !projectId || !request.trim()} onclick={() => start('fix')}>
        <b>고쳐 줘</b><span>따로 고쳐 보고, 확인한 뒤에 반영합니다</span>
      </button>
    </div>
    <p class="muted small">고친 내용은 바로 반영되지 않습니다. 끝나면 무엇이 바뀌었는지 설명을 보고 '개발 서버에 반영'을 눌러야 반영됩니다.</p>
  {/if}
  {#if error}<p class="err">{error}</p>{/if}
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
</style>
