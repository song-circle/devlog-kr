// 판정 캐시 규칙. chrome.storage 호출은 background.ts에서 하고 여기는 순수 함수만.

import type { CheckResult } from "../shared/types.ts";

export const CACHE_TTL_MS = 7 * 24 * 60 * 60 * 1000;
export const CACHE_PREFIX = "c:";

export interface CacheEntry {
  rulesVersion: string;
  result: CheckResult;
}

/** 글 주소 기준 키. PC·모바일·PostView 주소가 같은 글이면 같은 키. */
export function cacheKey(blogId: string, logNo: string): string {
  return `${CACHE_PREFIX}${blogId.toLowerCase()}/${logNo}`;
}

export function isFresh(entry: CacheEntry | undefined, rulesVersion: string, now: number): entry is CacheEntry {
  return (
    !!entry &&
    entry.rulesVersion === rulesVersion &&
    entry.result.status !== "failed" &&
    now - entry.result.checkedAt < CACHE_TTL_MS &&
    entry.result.checkedAt <= now
  );
}
