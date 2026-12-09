<script lang="ts">
  import { onMount } from 'svelte'
  import { AddFolder, DefaultSecrets, ExportSettings, GuessProjectConfig, HasProjectAESKey, HasProjectDB, HasProjectSSH, ProjectDBViaSSH, Projects, Release, RemoveFolder, SaveProject, SetProjectAESKey, SetProjectDB, SetProjectLog } from '../wailsjs/go/main/App'
  import type { store } from '../wailsjs/go/models'
  import Knowledge from './Knowledge.svelte'

  let { onchanged, onstarted, draft, ondraftdone }: {
    onchanged: () => void; onstarted: (id: string) => void
    draft: { projectId: number; text: string } | null; ondraftdone: () => void
  } = $props()

  // Folder whose knowledge document is open, and the AI draft to review in it.
  let knowledgeOf = $state<store.Project | null>(null)
  let knowledgeDraft = $state<string | null>(null)

  let list = $state<store.Project[]>([])
  let editing = $state<any | null>(null)
  let error = $state('')

  async function load() {
    try {
      list = (await Projects()) ?? []
    } catch (e) {
      error = String(e)
    }
  }
  let defaults = $state<string[]>([])
  onMount(async () => {
    DefaultSecrets().then((d) => (defaults = d ?? []))
    await load()
    if (draft) {
      knowledgeOf = list.find((p) => p.id === draft.projectId) ?? null
      knowledgeDraft = draft.text
      editing = null
      ondraftdone()
    }
  })

  function openKnowledge(p: store.Project) {
    editing = null
    knowledgeDraft = null
    knowledgeOf = p
  }

  function edit(p: store.Project) {
    error = ''
    knowledgeOf = null
    editing = {
      ...p, checksText: (p.checks ?? []).join('\n'), protectText: (p.protect ?? []).join(', '),
      copyText: (p.copyFiles ?? []).join('\n'), setupText: (p.setup ?? []).join('\n'),
      secretText: (p.secrets ?? []).join('\n'),
    }
  }

  // Data lookups: the DB address is write-only from here (never read back).
  let dbSet = $state(false)
  let dsn = $state('')
  let dbMsg = $state('')
  let dbBusy = $state(false)
  $effect(() => {
    const id = editing?.id
    dsn = ''
    dbMsg = ''
    aesKey = ''
    if (id) HasProjectDB(id).then((v) => (dbSet = v))
    if (id) HasProjectAESKey(id).then((v) => (aesSet = v))
    if (id) HasProjectSSH(id).then((v) => (logSet = v))
    if (id) ProjectDBViaSSH(id).then((v) => (viaSSH = v))
    dsnShow = false
    fillMsg = ''
    lg = { addr: '', user: '', key: '', password: '', path: '' }
    logMsg = ''
  })
  // Production error log over SSH, write-only like the DB address.
  let logSet = $state(false)
  let lg = $state({ addr: '', user: '', key: '', password: '', path: '' })
  let logMsg = $state('')
  async function saveLog(off = false) {
    dbBusy = true
    logMsg = ''
    try {
      await SetProjectLog(editing.id, off ? { addr: '', user: '', key: '', password: '', path: '' } : lg)
      logSet = !off
      lg = { addr: '', user: '', key: '', password: '', path: '' }
      logMsg = off ? 'SSH 설정을 지웠습니다' : '접속을 확인하고 저장했습니다'
    } catch (e) {
      logMsg = String(e)
    } finally {
      dbBusy = false
    }
  }
  // The decryption key, also write-only.
  let aesSet = $state(false)
  let aesKey = $state('')
  async function saveAES(value: string) {
    dbBusy = true
    dbMsg = ''
    try {
      await SetProjectAESKey(editing.id, value)
      aesSet = value !== ''
      aesKey = ''
      dbMsg = value ? '암호 풀기 키를 저장했습니다' : '암호 풀기를 껐습니다'
    } catch (e) {
      dbMsg = String(e)
    } finally {
      dbBusy = false
    }
  }
  let viaSSH = $state(false)
  // Settings file for staff PCs (view-only lookups).
  let exPw = $state('')
  let exKey = $state('')
  let exMsg = $state('')
  async function exportSettings() {
    exMsg = ''
    try {
      if (await ExportSettings(editing.id, exPw, exKey)) {
        exMsg = '내보냈습니다. 파일과 암호를 따로 전달하세요(같은 메신저 창에 함께 보내지 않기).'
        exPw = ''
        exKey = ''
      }
    } catch (e) {
      exMsg = String(e)
    }
  }
  let dsnShow = $state(false)
  // Fill the form from the project's config files; the developer checks and saves.
  let fillMsg = $state('')
  async function fill() {
    fillMsg = ''
    try {
      const g = await GuessProjectConfig(editing.id)
      if (g.sshAddr) lg = { addr: g.sshAddr, user: g.sshUser, key: g.sshKey, password: g.sshPassword, path: lg.path }
      if (g.dsn) { dsn = g.dsn; dsnShow = true; viaSSH = g.viaSSH }
      if (g.aesKey) aesKey = g.aesKey
      fillMsg = g.from?.length ? '찾은 값 (확인하고 각 칸의 저장을 누르세요. DB 계정은 읽기 전용 계정으로 바꾸세요):\n' + g.from.join('\n') : '설정 파일에서 찾은 값이 없습니다'
    } catch (e) {
      fillMsg = String(e)
    }
  }
  async function saveDB(value: string) {
    dbBusy = true
    dbMsg = ''
    try {
      await SetProjectDB(editing.id, value, viaSSH)
      dbSet = value !== ''
      dsn = ''
      dbMsg = value ? '연결을 확인하고 저장했습니다' : '데이터 보기를 껐습니다'
    } catch (e) {
      dbMsg = String(e)
    } finally {
      dbBusy = false
    }
  }

  async function add() {
    error = ''
    try {
      if (await AddFolder()) {
        await load()
        onchanged()
      }
    } catch (e) {
      error = String(e)
    }
  }

  async function save() {
    error = ''
    try {
      await SaveProject({
        id: editing.id, name: editing.name, repo: editing.repo, notes: editing.notes,
        checks: editing.checksText.split('\n'), protect: editing.protectText.split(','),
        copyFiles: editing.copyText.split('\n'), setup: editing.setupText.split('\n'),
        secrets: editing.secretText.split('\n'),
        devBranch: editing.devBranch ?? '', prodBranch: editing.prodBranch ?? '',
      } as any)
      editing = null
      await load()
      onchanged()
    } catch (e) {
      error = String(e)
    }
  }

  // Production release: a GitHub pull request dev → prod.
  let releasing = $state(0)
  let released = $state<Record<number, string>>({})
  async function release(p: store.Project) {
    error = ''
    releasing = p.id
    try {
      const r = await Release(p.id)
      released[p.id] = (r.created ? '운영 반영 요청(PR)을 만들었습니다' : '이미 열려 있는 운영 반영 요청이 있습니다') +
        ` — 변경 ${r.changes?.length ?? 0}건. 브라우저에서 열었습니다: ${r.url}`
    } catch (e) {
      error = String(e)
    } finally {
      releasing = 0
    }
  }

  async function remove(p: store.Project) {
    if (!confirm(`${p.name} 폴더를 이 작업공간에서 뺄까요? 폴더의 파일과 설정, 요청 기록은 그대로 둡니다.`)) return
    error = ''
    try {
      await RemoveFolder(p.id)
      await load()
      onchanged()
    } catch (e) {
      error = String(e)
    }
  }
</script>

<div class="top">
  <div>
    <h1>폴더 설정</h1>
    <p class="hint">이 작업공간에 들어 있는 프로젝트 폴더입니다. 폴더마다 검사 명령, 고칠 수 없는 파일, <b>프로젝트 설명</b>(기술 스택, 지켜야 할 규칙, 배경)을 정합니다. 프로젝트 설명은 모든 직원의 지시에 자동으로 붙습니다.</p>
  </div>
  <button class="primary" onclick={add}>+ 폴더 추가</button>
</div>
{#if error}<p class="err">{error}</p>{/if}

{#if knowledgeOf}
  {#key knowledgeOf.id}
    <Knowledge project={knowledgeOf} draft={knowledgeDraft} onclose={() => { knowledgeOf = null; knowledgeDraft = null }} {onstarted} />
  {/key}
{/if}

{#if editing}
  <div class="card edit">
    <div class="grid2">
      <div>
        <label for="pn">이름</label>
        <input id="pn" bind:value={editing.name} />
      </div>
      <div>
        <span class="lbl">폴더 (git 저장소)</span>
        <div class="mono path">{editing.repo}</div>
      </div>
    </div>
    <div class="grid2">
      <div>
        <label for="pc">검사 명령 (한 줄에 하나, 코드 수정 요청에서 모두 통과해야 완료)</label>
        <textarea id="pc" rows="3" bind:value={editing.checksText} placeholder="go test ./..."></textarea>
      </div>
      <div>
        <label for="pp">AI가 고칠 수 없는 파일 (쉼표로 구분)</label>
        <input id="pp" bind:value={editing.protectText} placeholder="*_test.go" />
      </div>
    </div>
    <div class="prep">
      <b>반영</b>
      <span class="muted">개발 브랜치를 적으면 AI 작업은 GitHub(origin)의 최신 개발 브랜치에서 시작하고, 승인하면 최신 개발 브랜치와 합쳐 검사를 다시 돌린 뒤 push합니다(누구나). 운영 브랜치에는 직접 반영하지 않고 GitHub PR을 만듭니다 — 승인은 GitHub에서. 비우면 이 PC의 저장소에 바로 merge합니다.</span>
    </div>
    <div class="grid2">
      <div>
        <label for="pd">개발 브랜치</label>
        <input id="pd" bind:value={editing.devBranch} placeholder="dev (비우면 이 PC에 바로 반영)" />
      </div>
      <div>
        <label for="pm">운영 브랜치</label>
        <input id="pm" bind:value={editing.prodBranch} placeholder="main" />
      </div>
    </div>
    <div class="prep">
      <b>작업 폴더 준비</b>
      <span class="muted">AI는 요청마다 git에 있는 파일만 든 별도 폴더에서 일합니다. 빌드·검사에 필요한데 git에 없는 파일은 여기서 채웁니다. 코드 수정 요청에서만, AI가 일을 시작하기 전에 실행합니다.</span>
    </div>
    <div class="grid2">
      <div>
        <label for="pf">복사할 파일·폴더 (한 줄에 하나, 프로젝트 폴더 기준, * 사용 가능)</label>
        <textarea id="pf" rows="3" bind:value={editing.copyText} placeholder={'.env\nconfig/local.json'}></textarea>
        <span class="small muted">git이 무시하는(.gitignore에 있는) 파일만 복사합니다. 아래 비밀 파일에 해당하면 AI가 일하는 동안에는 작업 폴더에서 빼 두고, 준비 명령과 검사 때만 넣습니다.</span>
      </div>
      <div>
        <label for="ps">준비 명령 (한 줄에 하나, 차례로 실행, 각 15분 제한)</label>
        <textarea id="ps" rows="3" bind:value={editing.setupText} placeholder={'npm ci\ngo mod download'}></textarea>
        <span class="small muted">실패하거나 git에 잡히는 파일을 바꾸면 요청을 멈춥니다(AI 변경에 섞이지 않게).</span>
      </div>
    </div>
    <div class="prep">
      <b>비밀 파일 (AI가 읽을 수 없음)</b>
      <span class="muted">모든 프로젝트에서 항상 막는 것: <span class="mono">{defaults.join('  ')}</span> — 질문·계획·점검을 포함한 모든 요청에서 AI가 읽거나 검색하거나 고칠 수 없습니다. .env.example 같은 예시 파일도 함께 막힙니다.</span>
    </div>
    <label for="sx">이 프로젝트에서 더 막을 파일 (한 줄에 하나, 파일 이름 또는 프로젝트 폴더 기준 경로, * 사용 가능)</label>
    <textarea id="sx" rows="2" bind:value={editing.secretText} placeholder={'config/production.json\n*.secret'}></textarea>
    <div class="row nowrap">
      <button disabled={dbBusy} onclick={fill}>설정 파일에서 채우기</button>
      <span class="small muted">application*.yml, *.properties, .env에서 SSH·DB 주소·암호화 키를 찾아 아래 칸을 채웁니다(저장은 하지 않음)</span>
    </div>
    {#if fillMsg}<pre class="small muted fill">{fillMsg}</pre>{/if}
    <div class="prep">
      <b>운영 서버 SSH (오류 로그 읽기, DB 터널)</b>
      <span class="muted">로그 경로를 적으면 쉬운 화면에 '운영 오류 로그 보기'가 생기고, 아래 DB를 '이 서버를 거쳐 접속'으로 하면 PC에 터널을 따로 켜지 않아도 됩니다. 서버에서는 로그 파일 끝부분을 읽는 tail 명령만 실행하고, 오류 부분만 개인정보를 가려 보여 줍니다. 로그 읽기만 되는 계정을 권합니다. 접속 정보는 이 PC의 Windows 계정으로 암호화해 두고 다시 보여 주지 않습니다. 지금: {logSet ? '설정됨' : '없음'}</span>
    </div>
    <div class="row nowrap">
      <input placeholder="서버 주소 (예: 10.0.0.5 또는 10.0.0.5:22)" bind:value={lg.addr} />
      <input placeholder="사용자 (예: ncloud)" bind:value={lg.user} />
    </div>
    <input placeholder="오류 로그 파일 경로 (선택, 예: /logs/app.log)" bind:value={lg.path} />
    <textarea rows="3" placeholder="개인 키 내용 붙여 넣기 (-----BEGIN OPENSSH PRIVATE KEY----- …), 암호로 로그인하면 비워 둠" bind:value={lg.key}></textarea>
    <div class="row nowrap">
      <input type="password" autocomplete="off" placeholder="암호 (암호 로그인, 또는 키에 걸린 암호)" bind:value={lg.password} />
      <button disabled={dbBusy || !lg.addr.trim()} onclick={() => saveLog()}>{dbBusy ? '확인 중…' : '접속 확인 후 저장'}</button>
      {#if logSet}<button disabled={dbBusy} onclick={() => saveLog(true)}>끄기</button>{/if}
    </div>
    {#if logMsg}<span class="small muted">{logMsg}</span>{/if}
    <div class="prep">
      <b>데이터 보기 (MySQL/MariaDB, 읽기만)</b>
      <span class="muted">쉬운 화면에 '데이터 보기'가 생깁니다. AI에게는 테이블 구조만 보내고 자료는 보내지 않습니다. SELECT 권한만 있는 계정이어야 저장됩니다. 주소는 이 PC의 Windows 계정으로 암호화해 두고 화면에 다시 보여 주지 않습니다. 지금: {dbSet ? '설정됨' : '없음'}</span>
    </div>
    <label for="db">DB 주소 (예: readonly:암호@tcp(10.0.0.5:3306)/shop)</label>
    <div class="row nowrap">
      <input id="db" type={dsnShow ? 'text' : 'password'} autocomplete="off" bind:value={dsn} placeholder={dbSet ? '바꿀 때만 입력' : ''} />
      <button disabled={dbBusy || !dsn.trim()} onclick={() => saveDB(dsn)}>{dbBusy ? '확인 중…' : '연결 확인 후 저장'}</button>
      {#if dbSet}<button disabled={dbBusy} onclick={() => saveDB('')}>끄기</button>{/if}
    </div>
    <label class="chk"><input type="checkbox" bind:checked={viaSSH} /> 위 운영 서버 SSH를 거쳐 접속 (DB 주소에는 서버 안에서 보이는 DB 주소를 적음)</label>
    {#if dbSet}
      <label for="aes">암호화된 열을 풀어 볼 키 (프로젝트 SQL의 AES_DECRYPT(UNHEX(열), 키)에 쓰는 글자 키, 선택) — 지금: {aesSet ? '설정됨' : '없음'}</label>
      <div class="row nowrap">
        <input id="aes" type="password" autocomplete="off" bind:value={aesKey} placeholder={aesSet ? '바꿀 때만 입력' : ''} />
        <button disabled={dbBusy || !aesKey} onclick={() => saveAES(aesKey)}>키 저장</button>
        {#if aesSet}<button disabled={dbBusy} onclick={() => saveAES('')}>끄기</button>{/if}
      </div>
    {/if}
    {#if dbMsg}<span class="small muted">{dbMsg}</span>{/if}
    <div class="prep">
      <b>직원 PC용 설정 내보내기 (조회 전용)</b>
      <span class="muted">위 DB·SSH·암호화 키와 쉬운 화면 잠금 암호를 암호 건 파일(.cbset) 하나로 묶습니다. 직원 PC에서 '설정 가져오기'로 넣으면 코드를 내려받고 조회 전용 쉬운 화면으로 시작합니다. 직원 PC에 갈 SSH는 로그 읽기·DB 터널만 되는 키로 바꿔 두세요.</span>
    </div>
    <textarea rows="3" placeholder="GitHub 읽기 전용 배포 키의 개인 키 내용 (-----BEGIN OPENSSH PRIVATE KEY----- …)" bind:value={exKey}></textarea>
    <div class="row nowrap">
      <input type="password" autocomplete="off" placeholder="파일 암호 (8자 이상)" bind:value={exPw} />
      <button disabled={!exPw || !exKey.trim()} onclick={exportSettings}>설정 내보내기</button>
    </div>
    {#if exMsg}<span class="small muted">{exMsg}</span>{/if}
    <label for="no">프로젝트 설명 (모든 직원에게 전달)</label>
    <textarea id="no" rows="5" bind:value={editing.notes} placeholder={'예:\n- Go 1.22, 표준 라이브러리만 사용\n- 금액은 정수 센트로 다룬다\n- 사용자 화면 문구는 한국어'}></textarea>
    <div class="actions">
      <button class="primary" onclick={save}>저장</button>
      <button onclick={() => (editing = null)}>취소</button>
    </div>
  </div>
{/if}

<div class="cards">
  {#each list as p (p.id)}
    <div class="card">
      <div class="row">
        <div><b class="name">{p.name}</b> <span class="mono muted">{p.repo}</span></div>
        <div class="btns">
          {#if p.devBranch}<button disabled={releasing === p.id} onclick={() => release(p)}>{releasing === p.id ? '확인 중…' : '운영 반영 요청'}</button>{/if}
          <button onclick={() => openKnowledge(p)}>지식 문서</button>
          <button onclick={() => edit(p)}>설정</button>
          {#if list.length > 1}<button class="danger" onclick={() => remove(p)}>작업공간에서 빼기</button>{/if}
        </div>
      </div>
      <div class="meta">
        <span>검사: {p.checks?.length ? p.checks.join(' · ') : '없음'}</span>
        <span>보호: {p.protect?.length ? p.protect.join(', ') : '없음'}</span>
        <span>반영: {p.devBranch ? `origin/${p.devBranch} → ${p.prodBranch}(PR)` : '이 PC에 바로'}</span>
        <span>비밀 파일: 기본{p.secrets?.length ? ' + ' + p.secrets.join(', ') : ''}</span>
        <span>준비: {[...(p.copyFiles ?? []).map((f) => '복사 ' + f), ...(p.setup ?? [])].join(' · ') || '없음'}</span>
      </div>
      {#if released[p.id]}<p class="ok">{released[p.id]}</p>{/if}
      {#if p.notes}<pre class="notes">{p.notes}</pre>{/if}
    </div>
  {/each}
</div>

<style>
  .top { display: flex; justify-content: space-between; align-items: flex-start; gap: 20px; }
  .top .primary { white-space: nowrap; }
  h1 { margin: 0 0 6px; font-size: 22px; }
  .hint { color: var(--muted); margin: 0 0 14px; line-height: 1.5; max-width: 900px; }
  .cards { display: grid; gap: 12px; }
  .card { background: var(--panel); border: 1px solid var(--border); border-radius: 10px; padding: 14px 16px; }
  .card.edit { border-color: var(--accent); margin-bottom: 16px; }
  .row { display: flex; justify-content: space-between; align-items: center; gap: 12px; }
  .nowrap button { white-space: nowrap; }
  .btns { display: flex; gap: 6px; }
  .name { font-size: 16px; margin-right: 8px; }
  .mono { font-family: var(--mono); font-size: 12px; }
  .path { padding: 8px 0; }
  .lbl { display: block; color: var(--muted); font-size: 12px; margin: 14px 0 6px; }
  .muted { color: var(--muted); }
  .meta { display: flex; gap: 24px; color: var(--muted); font-size: 12px; margin-top: 8px; }
  .notes { margin-top: 10px; color: var(--text); background: var(--panel2); border-radius: 6px; padding: 8px 10px; }
  .grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 14px; }
  .prep { margin-top: 18px; display: flex; flex-direction: column; gap: 4px; }
  .prep .muted, .small { font-size: 12px; line-height: 1.5; }
  .actions { margin-top: 14px; display: flex; gap: 8px; }
  .err { color: var(--red); }
  .ok { color: var(--green); font-size: 13px; margin: 8px 0 0; word-break: break-all; }
  .fill { white-space: pre-wrap; margin: 4px 0 0; }
</style>
