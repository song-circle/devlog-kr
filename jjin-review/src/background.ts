// service worker: 블로그 본문 가져오기 → 판별 → 7일 캐시.
// 어디에도 데이터를 보내지 않는다. 네이버에 보내는 요청은 사용자가 보고 있는 검색 결과의 글 본문뿐.

import { judge } from "./core/detect.ts";
import { extractPost } from "./core/extract.ts";
import { RULES, RULES_VERSION } from "./core/rules.ts";
import { RateLimitedQueue } from "./core/queue.ts";
import { CACHE_PREFIX, CACHE_TTL_MS, cacheKey, isFresh, type CacheEntry } from "./core/cache.ts";
import { bodyUrl } from "./core/postUrl.ts";
import type { CheckResult, Message } from "./shared/types.ts";

const MAX_CONCURRENT = 3;
const GAP_MS = 300;
const FETCH_TIMEOUT_MS = 15_000;

const queue = new RateLimitedQueue(MAX_CONCURRENT, GAP_MS);
const inflight = new Map<string, Promise<CheckResult>>();

async function fetchAndJudge(blogId: string, logNo: string): Promise<CheckResult> {
  const url = bodyUrl({ blogId, logNo });
  try {
    const res = await fetch(url, {
      credentials: "omit",
      signal: AbortSignal.timeout(FETCH_TIMEOUT_MS),
    });
    if (!res.ok) return { status: "failed", error: `HTTP ${res.status}`, checkedAt: Date.now() };
    const post = extractPost(await res.text());
    if (!post) return { status: "failed", error: "본문 영역을 찾지 못함", checkedAt: Date.now() };
    const verdict = judge(post, RULES);
    return { status: verdict.sponsored ? "sponsored" : "clean", verdict, checkedAt: Date.now() };
  } catch (e) {
    return { status: "failed", error: e instanceof Error ? e.message : String(e), checkedAt: Date.now() };
  }
}

async function check(blogId: string, logNo: string): Promise<CheckResult> {
  const key = cacheKey(blogId, logNo);
  const stored = (await chrome.storage.local.get(key))[key] as CacheEntry | undefined;
  if (isFresh(stored, RULES_VERSION, Date.now())) return { ...stored.result, fromCache: true };

  let p = inflight.get(key);
  if (!p) {
    p = queue
      .run(() => fetchAndJudge(blogId, logNo))
      .then(async (result) => {
        if (result.status !== "failed") {
          const entry: CacheEntry = { rulesVersion: RULES_VERSION, result };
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
    .filter(([k, v]) => k.startsWith(CACHE_PREFIX) && !isFresh(v as CacheEntry, RULES_VERSION, now))
    .map(([k]) => k);
  if (stale.length) await chrome.storage.local.remove(stale);
}

async function clearCache(): Promise<number> {
  const keys = Object.keys(await chrome.storage.local.get(null)).filter((k) => k.startsWith(CACHE_PREFIX));
  if (keys.length) await chrome.storage.local.remove(keys);
  return keys.length;
}

chrome.runtime.onMessage.addListener((msg: Message, sender, sendResponse) => {
  if (sender.id !== chrome.runtime.id) return;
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
