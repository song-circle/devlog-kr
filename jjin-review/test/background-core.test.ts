import { test } from "node:test";
import assert from "node:assert/strict";
import { RateLimitedQueue } from "../src/core/queue.ts";
import { cacheKey, isFresh, CACHE_TTL_MS, type CacheEntry } from "../src/core/cache.ts";
import { parsePostUrl, bodyUrl } from "../src/core/postUrl.ts";

const sleep = (ms: number) => new Promise((r) => setTimeout(r, ms));

test("큐: 동시 실행은 최대 3개, 시작 간격 지킴", async () => {
  const q = new RateLimitedQueue(3, 40);
  let running = 0;
  let maxRunning = 0;
  const starts: number[] = [];
  const t0 = Date.now();
  const tasks = Array.from({ length: 8 }, () =>
    q.run(async () => {
      running++;
      maxRunning = Math.max(maxRunning, running);
      starts.push(Date.now() - t0);
      await sleep(150);
      running--;
    }),
  );
  await Promise.all(tasks);
  assert.equal(maxRunning, 3);
  assert.equal(starts.length, 8);
  for (let i = 1; i < starts.length; i++) {
    assert.ok(starts[i] - starts[i - 1] >= 35, `간격 ${starts[i] - starts[i - 1]}ms`);
  }
});

test("큐: 작업이 실패해도 다음 작업은 진행", async () => {
  const q = new RateLimitedQueue(1, 0);
  await assert.rejects(q.run(async () => { throw new Error("x"); }));
  assert.equal(await q.run(async () => 7), 7);
});

const entry = (status: "sponsored" | "clean" | "failed", checkedAt: number, v = "1.1"): CacheEntry => ({
  rulesVersion: v,
  result: { status, checkedAt },
});

test("캐시: 7일 안이면 사용, 지나면/규칙이 바뀌면/실패면 다시 판정", () => {
  const now = 1_000_000_000_000;
  assert.ok(isFresh(entry("clean", now - 1000), "1.1", now));
  assert.ok(!isFresh(entry("clean", now - CACHE_TTL_MS), "1.1", now));
  assert.ok(!isFresh(entry("clean", now - 1000, "1.0"), "1.1", now));
  assert.ok(!isFresh(entry("failed", now - 1000), "1.1", now));
  assert.ok(!isFresh(undefined, "1.1", now));
  assert.ok(!isFresh(entry("clean", now + 60_000), "1.1", now), "미래 시각(시계 변경)은 무효");
});

test("글 주소: PC·모바일·PostView 모두 같은 글로", () => {
  const want = { blogId: "abc_1", logNo: "224497164193" };
  assert.deepEqual(parsePostUrl("https://blog.naver.com/abc_1/224497164193"), want);
  assert.deepEqual(parsePostUrl("https://m.blog.naver.com/abc_1/224497164193?referrerCode=0"), want);
  assert.deepEqual(parsePostUrl("https://blog.naver.com/PostView.naver?blogId=abc_1&logNo=224497164193"), want);
  assert.equal(parsePostUrl("https://blog.naver.com/abc_1"), null);
  assert.equal(parsePostUrl("https://blog.naver.com/MyBlog.naver"), null);
  assert.equal(parsePostUrl("https://cafe.naver.com/abc/123"), null);
  assert.equal(parsePostUrl("https://blog.naver.com.evil.net/a/1"), null);
  assert.equal(cacheKey("ABC_1", "1"), cacheKey("abc_1", "1"));
  assert.equal(bodyUrl(want), "https://m.blog.naver.com/abc_1/224497164193");
});
