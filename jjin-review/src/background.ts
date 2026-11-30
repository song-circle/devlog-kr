// service worker: 블로그 본문 가져오기 → 판별 → 7일 캐시.
// 어디에도 데이터를 보내지 않는다. 네이버에 보내는 요청은 사용자가 보고 있는 검색 결과의 글 본문뿐.

import { judge, withImageTexts, type ImageText } from "./core/detect.ts";
import { bannerCandidates, extractPost } from "./core/extract.ts";
import { RULES, RULES_VERSION } from "./core/rules.ts";
import { RateLimitedQueue } from "./core/queue.ts";
import { CACHE_PREFIX, CACHE_TTL_MS, cacheKey, isFresh, type CacheEntry } from "./core/cache.ts";
import { bodyUrl } from "./core/postUrl.ts";
import {
  DEFAULT_SETTINGS,
  OCR_ORIGINS,
  SETTINGS_KEY,
  type CheckResult,
  type Message,
  type OcrRequest,
  type OcrResponse,
  type Settings,
} from "./shared/types.ts";

const MAX_CONCURRENT = 3;
const GAP_MS = 300;
const FETCH_TIMEOUT_MS = 15_000;

const queue = new RateLimitedQueue(MAX_CONCURRENT, GAP_MS);
const inflight = new Map<string, Promise<CheckResult>>();

// ---- 이미지 글자 인식(선택 기능) ----

/** 이미지 판별을 켰고 권한도 있으면 true. 캐시 키에 넣어 켜고 끌 때 다시 판정되게 한다. */
async function ocrActive(): Promise<boolean> {
  const v = (await chrome.storage.local.get(SETTINGS_KEY))[SETTINGS_KEY] as Partial<Settings> | undefined;
  if (!{ ...DEFAULT_SETTINGS, ...v }.ocr) return false;
  return chrome.permissions.contains({ origins: OCR_ORIGINS });
}

const OFFSCREEN_URL = "offscreen.html";
let creatingOffscreen: Promise<void> | null = null;
let closeTimer: ReturnType<typeof setTimeout> | undefined;
const OFFSCREEN_IDLE_MS = 120_000;

async function ensureOffscreen(): Promise<void> {
  const url = chrome.runtime.getURL(OFFSCREEN_URL);
  const existing = await chrome.runtime.getContexts({
    contextTypes: [chrome.runtime.ContextType.OFFSCREEN_DOCUMENT],
    documentUrls: [url],
  });
  if (existing.length) return;
  creatingOffscreen ??= chrome.offscreen
    .createDocument({
      url: OFFSCREEN_URL,
      reasons: [chrome.offscreen.Reason.WORKERS],
      justification: "블로그 글의 배너 이미지 속 협찬 표기 문구를 글자 인식으로 확인",
    })
    .finally(() => (creatingOffscreen = null));
  await creatingOffscreen;
}

async function readImages(urls: string[]): Promise<ImageText[]> {
  if (!urls.length) return [];
  await ensureOffscreen();
  clearTimeout(closeTimer);
  const res = (await chrome.runtime.sendMessage({ target: "offscreen", type: "ocr", urls } satisfies OcrRequest)) as OcrResponse;
  // 한동안 안 쓰면 닫아서 메모리를 돌려준다.
  closeTimer = setTimeout(() => void chrome.offscreen.closeDocument().catch(() => undefined), OFFSCREEN_IDLE_MS);
  return res.results.filter((r) => r.text).map((r) => ({ imageUrl: r.imageUrl, text: r.text! }));
}

async function fetchAndJudge(blogId: string, logNo: string, ocr: boolean): Promise<CheckResult> {
  const url = bodyUrl({ blogId, logNo });
  try {
    const res = await fetch(url, {
      credentials: "omit",
      signal: AbortSignal.timeout(FETCH_TIMEOUT_MS),
    });
    if (!res.ok) return { status: "failed", error: `HTTP ${res.status}`, checkedAt: Date.now() };
    const post = extractPost(await res.text());
    if (!post) return { status: "failed", error: "본문 영역을 찾지 못함", checkedAt: Date.now() };
    let verdict = judge(post, RULES);
    // 글자·배너 도메인으로 이미 걸렸으면 이미지는 읽지 않는다(시간·요청 절약).
    if (ocr && !verdict.sponsored) {
      const candidates = bannerCandidates(post.images).map((i) => i.url);
      verdict = withImageTexts(verdict, await readImages(candidates), RULES);
    }
    return { status: verdict.sponsored ? "sponsored" : "clean", verdict, checkedAt: Date.now() };
  } catch (e) {
    return { status: "failed", error: e instanceof Error ? e.message : String(e), checkedAt: Date.now() };
  }
}

async function check(blogId: string, logNo: string): Promise<CheckResult> {
  const key = cacheKey(blogId, logNo);
  const ocr = await ocrActive();
  const version = ocr ? `${RULES_VERSION}+ocr` : RULES_VERSION;
  const stored = (await chrome.storage.local.get(key))[key] as CacheEntry | undefined;
  if (isFresh(stored, version, Date.now())) return { ...stored.result, fromCache: true };

  let p = inflight.get(key);
  if (!p) {
    p = queue
      .run(() => fetchAndJudge(blogId, logNo, ocr))
      .then(async (result) => {
        if (result.status !== "failed") {
          const entry: CacheEntry = { rulesVersion: version, result };
          await chrome.storage.local.set({ [key]: entry });
        }
        return result;
      })
      .finally(() => inflight.delete(key));
    inflight.set(key, p);
  }
  return p;
}

async function pruneCache(): Promise<void> {
  const all = await chrome.storage.local.get(null);
  const now = Date.now();
  const stale = Object.entries(all)
    .filter(
      ([k, v]) =>
        k.startsWith(CACHE_PREFIX) &&
        !isFresh(v as CacheEntry, RULES_VERSION, now) &&
        !isFresh(v as CacheEntry, `${RULES_VERSION}+ocr`, now),
    )
    .map(([k]) => k);
  if (stale.length) await chrome.storage.local.remove(stale);
}

async function clearCache(): Promise<number> {
  const keys = Object.keys(await chrome.storage.local.get(null)).filter((k) => k.startsWith(CACHE_PREFIX));
  if (keys.length) await chrome.storage.local.remove(keys);
  return keys.length;
}

chrome.runtime.onMessage.addListener((msg: Message | OcrRequest, sender, sendResponse) => {
  if (sender.id !== chrome.runtime.id || "target" in msg) return;
  if (msg.type === "check") {
    if (!/^[A-Za-z0-9_-]+$/.test(msg.blogId) || !/^\d+$/.test(msg.logNo)) {
      sendResponse({ status: "failed", error: "잘못된 글 주소", checkedAt: Date.now() } satisfies CheckResult);
      return;
    }
    check(msg.blogId, msg.logNo).then(sendResponse);
    return true; // 비동기 응답
  }
  if (msg.type === "clearCache") {
    clearCache().then((n) => sendResponse({ removed: n }));
    return true;
  }
});

chrome.runtime.onStartup.addListener(() => void pruneCache());
chrome.runtime.onInstalled.addListener(() => void pruneCache());

// 개발 확인용: 캐시 유지 기간이 바뀌지 않았는지 콘솔에서 볼 수 있게.
console.debug(`[찐후기 필터] rules ${RULES_VERSION}, cache ${CACHE_TTL_MS / 86_400_000}일`);
