// 배지와 근거 패널. 네이버 페이지 스타일과 섞이지 않게 Shadow DOM 안에 그린다.

import type { CheckResult } from "../shared/types.ts";

export interface BadgeHandle {
  host: HTMLElement;
  button: HTMLButtonElement;
  result: CheckResult | null;
}

const LABEL = {
  pending: "확인 중",
  sponsored: "협찬 표기 있음",
  clean: "협찬 표기 없음",
  failed: "확인 실패",
} as const;

const BADGE_CSS = `
:host { all: initial; display: inline-block; vertical-align: middle; margin-left: 6px; line-height: 1; }
button {
  all: unset; box-sizing: border-box; cursor: pointer; white-space: nowrap;
  font: 600 11px/1 -apple-system, "Malgun Gothic", "Apple SD Gothic Neo", sans-serif;
  padding: 3px 6px; border-radius: 4px; border: 1px solid transparent;
}
button:focus-visible { outline: 2px solid #1a73e8; outline-offset: 1px; }
.pending { color: #666; background: #f1f3f4; border-color: #dadce0; }
.sponsored { color: #fff; background: #d93025; }
.clean { color: #444; background: #e8eaed; }
.failed { color: #8a6d00; background: #fff8e1; border-color: #f2d37a; }
`;

export function createBadge(anchor: HTMLElement): BadgeHandle {
  const host = document.createElement("span");
  host.className = "jjinf-badge-host";
  const shadow = host.attachShadow({ mode: "closed" });
  const style = document.createElement("style");
  style.textContent = BADGE_CSS;
  const button = document.createElement("button");
  button.type = "button";
  button.className = "pending";
  button.textContent = LABEL.pending;
  button.title = "협찬 표기를 확인하는 중";
  shadow.append(style, button);
  const handle: BadgeHandle = { host, button, result: null };
  button.addEventListener("click", (e) => {
    e.preventDefault();
    e.stopPropagation();
    togglePanel(handle);
  });
  anchor.insertAdjacentElement("afterend", host);
  return handle;
}

export function setBadgeState(handle: BadgeHandle, result: CheckResult): void {
  handle.result = result;
  handle.button.className = result.status;
  handle.button.textContent = LABEL[result.status];
  handle.button.title = "눌러서 판별 근거 보기";
}

// ---- 근거 패널(페이지에 하나만) ----

const PANEL_CSS = `
:host { all: initial; position: fixed; z-index: 2147483647; }
.panel {
  box-sizing: border-box; width: 340px; max-height: 60vh; overflow: auto;
  background: #fff; color: #202124; border: 1px solid #dadce0; border-radius: 8px;
  box-shadow: 0 4px 16px rgba(0,0,0,.18); padding: 12px 14px;
  font: 13px/1.5 -apple-system, "Malgun Gothic", "Apple SD Gothic Neo", sans-serif;
}
h2 { font-size: 14px; margin: 0 0 6px; }
h3 { font-size: 12px; margin: 10px 0 4px; color: #5f6368; }
ul { margin: 0; padding-left: 18px; }
li { margin: 2px 0; word-break: break-all; }
mark { background: #fde293; color: inherit; }
code { font: 11px/1.4 Consolas, monospace; }
.note { color: #5f6368; font-size: 12px; margin-top: 10px; }
.close { all: unset; float: right; cursor: pointer; color: #5f6368; font-size: 16px; line-height: 1; padding: 0 2px; }
`;

let panelHost: HTMLElement | null = null;
let panelOwner: BadgeHandle | null = null;

function el<K extends keyof HTMLElementTagNameMap>(tag: K, text?: string): HTMLElementTagNameMap[K] {
  const e = document.createElement(tag);
  if (text !== undefined) e.textContent = text;
  return e;
}

function renderPanel(result: CheckResult | null): HTMLElement {
  const box = el("div");
  box.className = "panel";
  const close = el("button", "×");
  close.className = "close";
  close.setAttribute("aria-label", "닫기");
  close.addEventListener("click", closePanel);
  box.append(close);

  if (!result) {
    box.append(el("h2", "확인 중"), el("p", "글 본문을 가져와 협찬 표기를 찾고 있습니다."));
    return box;
  }
  if (result.status === "failed") {
    box.append(el("h2", "확인 실패"), el("p", `본문을 확인하지 못했습니다. (${result.error ?? "알 수 없는 이유"})`));
    return box;
  }
  const v = result.verdict!;
  box.append(el("h2", result.status === "sponsored" ? "협찬 표기 있음" : "협찬 표기 없음"));
  if (v.phrases.length) {
    box.append(el("h3", "걸린 문구"));
    const ul = el("ul");
    for (const p of v.phrases) {
      const li = el("li");
      const i = p.context.replace(/\s+/g, " ").indexOf(p.match.replace(/\s+/g, " "));
      const ctx = p.context.replace(/\s+/g, " ");
      const m = p.match.replace(/\s+/g, " ");
      if (i >= 0) li.append(`…${ctx.slice(0, i)}`, el("mark", m), `${ctx.slice(i + m.length)}…`);
      else li.append(el("mark", m));
      ul.append(li);
    }
    box.append(ul);
  }
  if (v.banners.length) {
    box.append(el("h3", "걸린 배너 주소"));
    const ul = el("ul");
    for (const b of v.banners) {
      const li = el("li");
      li.append(`${b.name}: `, el("code", b.url));
      ul.append(li);
    }
    box.append(ul);
  }
  if (v.imageTexts?.length) {
    box.append(el("h3", "이미지 속 문구 (글자 인식)"));
    const ul = el("ul");
    for (const p of v.imageTexts) {
      const li = el("li");
      const a = el("a", "이미지 열기");
      a.href = p.imageUrl;
      a.target = "_blank";
      a.rel = "noopener noreferrer";
      li.append(el("mark", p.match), ` — "${p.context}" `, a);
      ul.append(li);
    }
    box.append(ul);
  }
  if (result.status === "clean") {
    box.append(el("p", "본문에서 협찬 표기 문구와 체험단 배너를 찾지 못했습니다."));
  }
  const when = new Date(result.checkedAt).toLocaleString("ko-KR");
  box.append(
    el(
      "p",
      `표기가 없다고 해서 광고가 아니라는 뜻은 아닙니다. 목록에 없는 업체의 이미지 배너나 표기 없이 쓴 광고는 찾지 못합니다. · 확인: ${when}${result.fromCache ? " (저장된 결과)" : ""}`,
    ),
  );
  box.lastElementChild!.className = "note";
  return box;
}

function placePanel(host: HTMLElement, anchor: HTMLElement): void {
  const r = anchor.getBoundingClientRect();
  const width = 340;
  const left = Math.max(8, Math.min(r.left, window.innerWidth - width - 8));
  const below = r.bottom + 6;
  host.style.left = `${left}px`;
  if (below + 200 < window.innerHeight) {
    host.style.top = `${below}px`;
    host.style.bottom = "";
  } else {
    host.style.top = "";
    host.style.bottom = `${window.innerHeight - r.top + 6}px`;
  }
}

function togglePanel(handle: BadgeHandle): void {
  if (panelOwner === handle) {
    closePanel();
    return;
  }
  closePanel();
  const host = document.createElement("div");
  host.className = "jjinf-panel-host";
  const shadow = host.attachShadow({ mode: "closed" });
  const style = el("style", PANEL_CSS);
  shadow.append(style, renderPanel(handle.result));
  document.body.append(host);
  placePanel(host, handle.host);
  panelHost = host;
  panelOwner = handle;
}

export function closePanel(): void {
  panelHost?.remove();
  panelHost = null;
  panelOwner = null;
}

document.addEventListener("keydown", (e) => {
  if (e.key === "Escape") closePanel();
});
document.addEventListener(
  "click",
  (e) => {
    if (panelHost && !e.composedPath().includes(panelHost) && !e.composedPath().includes(panelOwner!.host)) closePanel();
  },
  true,
);
window.addEventListener("scroll", closePanel, { passive: true });
