// 검색 결과 페이지: 블로그 글마다 배지를 붙이고, 화면에 보이는 글만 판별을 요청한다.

import { SELECTORS, SCREEN_READER_TEXT } from "./selectors.ts";
import { parsePostUrl, type PostId } from "./core/postUrl.ts";
import { DEFAULT_SETTINGS, SETTINGS_KEY, type CheckResult, type Settings } from "./shared/types.ts";
import { createBadge, closePanel, setBadgeState, type BadgeHandle } from "./ui/badge.ts";

const ATTR_ITEM = "data-jjinf"; // 글 묶음(검색 결과 한 칸)에 붙이는 판정 표시
const ATTR_MODE = "data-jjinf-mode"; // <html>에 붙이는 처리 방식
const STYLE_ID = "jjinf-page-style";

interface Entry {
  id: PostId;
  key: string;
  title: HTMLAnchorElement;
  badge: BadgeHandle;
  item: Element;
  requested: boolean;
}

let settings: Settings = DEFAULT_SETTINGS;
const entries = new Map<HTMLAnchorElement, Entry>();
let io: IntersectionObserver | null = null;
let mo: MutationObserver | null = null;
let scanTimer: number | undefined;
let seenLinks = new WeakSet<HTMLAnchorElement>(); // 이미 처리한 링크(다시 훑을 때 건너뜀)
let seenItems = new WeakSet<Element>();

const keyOf = (id: PostId) => `${id.blogId.toLowerCase()}/${id.logNo}`;

function linkText(a: Element): string {
  return (a.textContent ?? "").replace(SCREEN_READER_TEXT, "").trim();
}

/** 같은 글을 가리키는 링크 중 배지를 붙일 제목 링크를 고른다. */
function pickTitle(links: HTMLAnchorElement[]): HTMLAnchorElement | null {
  const textLinks = links.filter((a) => !a.querySelector(SELECTORS.thumbnailInside) && linkText(a).length > 0);
  for (const hint of SELECTORS.titleLinkHints) {
    const hit = textLinks.find((a) => a.matches(hint));
    if (hit) return hit;
  }
  return textLinks[0] ?? null;
}

/** 제목 링크에서 위로 올라가며, 다른 글 링크가 섞이기 직전까지를 검색 결과 한 칸으로 본다. */
function findItem(title: HTMLAnchorElement, key: string): Element {
  let item: Element = title;
  for (let p = title.parentElement; p && p !== document.body; p = p.parentElement) {
    const other = [...p.querySelectorAll<HTMLAnchorElement>(SELECTORS.postLink)].some((a) => {
      const id = parsePostUrl(a.href);
      return id !== null && keyOf(id) !== key;
    });
    if (other) break;
    item = p;
  }
  return item;
}

function scan(): void {
  if (!settings.enabled) return;
  const byKey = new Map<string, { id: PostId; links: HTMLAnchorElement[] }>();
  for (const a of document.querySelectorAll<HTMLAnchorElement>(SELECTORS.postLink)) {
    if (seenLinks.has(a)) continue;
    seenLinks.add(a);
    const id = parsePostUrl(a.href);
    if (!id) continue;
    const key = keyOf(id);
    const g = byKey.get(key) ?? { id, links: [] };
    g.links.push(a);
    byKey.set(key, g);
  }
  // 같은 글이 화면 여러 곳(예: 통합검색 블록 두 곳)에 나오면 칸마다 배지를 붙인다.
  for (const [key, { id, links }] of byKey) {
    const groups = new Map<Element, HTMLAnchorElement[]>();
    for (const a of links) {
      const item = findItem(a, key);
      const g = groups.get(item) ?? [];
      g.push(a);
      groups.set(item, g);
    }
    for (const [item, group] of groups) {
      if (seenItems.has(item)) continue;
      const title = pickTitle(group);
      if (!title) continue;
      seenItems.add(item);
      const badge = createBadge(title);
      const entry: Entry = { id, key, title, badge, item, requested: false };
      entries.set(title, entry);
      io?.observe(title);
    }
  }
}

function applyResult(entry: Entry, result: CheckResult): void {
  setBadgeState(entry.badge, result);
  entry.item.setAttribute(ATTR_ITEM, result.status);
}

async function request(entry: Entry): Promise<void> {
  if (entry.requested) return;
  entry.requested = true;
  try {
    const result = (await chrome.runtime.sendMessage({
      type: "check",
      blogId: entry.id.blogId,
      logNo: entry.id.logNo,
    })) as CheckResult;
    if (entries.get(entry.title) === entry) applyResult(entry, result);
  } catch (e) {
    // 확장을 다시 불러온 직후 등: 연결이 끊긴 경우
    applyResult(entry, { status: "failed", error: String(e), checkedAt: Date.now() });
  }
}

function ensurePageStyle(): void {
  if (document.getElementById(STYLE_ID)) return;
  const style = document.createElement("style");
  style.id = STYLE_ID;
  style.textContent = `
html[${ATTR_MODE}="dim"] [${ATTR_ITEM}="sponsored"] { opacity: .35 !important; transition: opacity .15s; }
html[${ATTR_MODE}="dim"] [${ATTR_ITEM}="sponsored"]:hover { opacity: 1 !important; }
html[${ATTR_MODE}="hide"] [${ATTR_ITEM}="sponsored"] { display: none !important; }
`;
  document.head.append(style);
}

function start(): void {
  ensurePageStyle();
  document.documentElement.setAttribute(ATTR_MODE, settings.mode);
  io = new IntersectionObserver(
    (records) => {
      for (const r of records) {
        if (!r.isIntersecting) continue;
        const entry = entries.get(r.target as HTMLAnchorElement);
        io?.unobserve(r.target);
        if (entry) void request(entry);
      }
    },
    { rootMargin: "200px 0px" },
  );
  // 더보기·무한 스크롤·탭 전환으로 결과가 바뀌면 다시 훑는다(짧게 모아서 한 번).
  mo = new MutationObserver(() => {
    window.clearTimeout(scanTimer);
    scanTimer = window.setTimeout(scan, 250);
  });
  // 탭 전환 때 결과 영역 자체가 바뀔 수 있어 body 전체를 본다.
  mo.observe(document.body, { childList: true, subtree: true });
  scan();
}

function stop(): void {
  io?.disconnect();
  mo?.disconnect();
  io = mo = null;
  window.clearTimeout(scanTimer);
  closePanel();
  for (const e of entries.values()) {
    e.badge.host.remove();
    e.item.removeAttribute(ATTR_ITEM);
  }
  entries.clear();
  seenLinks = new WeakSet();
  seenItems = new WeakSet();
  document.documentElement.removeAttribute(ATTR_MODE);
}

function applySettings(next: Settings): void {
  const wasEnabled = settings.enabled;
  settings = next;
  if (!next.enabled) {
    if (wasEnabled) stop();
    return;
  }
  if (!wasEnabled || !io) start();
  else document.documentElement.setAttribute(ATTR_MODE, next.mode);
}

chrome.storage.onChanged.addListener((changes, area) => {
  if (area === "local" && changes[SETTINGS_KEY]) {
    applySettings({ ...DEFAULT_SETTINGS, ...(changes[SETTINGS_KEY].newValue as Partial<Settings>) });
  }
});

void chrome.storage.local.get(SETTINGS_KEY).then((v) => {
  settings = { ...DEFAULT_SETTINGS, ...(v[SETTINGS_KEY] as Partial<Settings> | undefined) };
  if (settings.enabled) start();
});
