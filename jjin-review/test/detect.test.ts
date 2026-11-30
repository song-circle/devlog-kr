import { test } from "node:test";
import assert from "node:assert/strict";
import { judge, phraseToRegExp, findBanners } from "../src/core/detect.ts";
import { RULES } from "../src/core/rules.ts";
import { SPONSORED, NORMAL } from "./fixtures/posts.ts";

for (const f of SPONSORED) {
  test(`협찬 표기 있음: ${f.name}`, () => {
    const v = judge({ text: f.text, urls: f.urls }, RULES);
    assert.equal(v.sponsored, true, JSON.stringify(v));
  });
}

for (const f of NORMAL) {
  test(`협찬 표기 없음: ${f.name}`, () => {
    const v = judge({ text: f.text, urls: f.urls }, RULES);
    assert.equal(v.sponsored, false, JSON.stringify(v));
  });
}

test("근거: 걸린 문구 원문과 앞뒤 문맥", () => {
  const v = judge({ text: SPONSORED[1].text, urls: [] }, RULES);
  const hit = v.phrases.find((p) => p.phrase === "제품을 제공받");
  assert.ok(hit);
  assert.equal(hit.match, "제품을\n제공받");
  assert.match(hit.context, /브랜드로부터 제품을 제공받아/);
});

test("근거: 걸린 배너 주소", () => {
  const v = judge({ text: SPONSORED[4].text, urls: SPONSORED[4].urls }, RULES);
  assert.equal(v.phrases.length, 0);
  assert.equal(v.banners.length, 1);
  assert.match(v.banners[0].url, /cloudfront\.net\/contract\/track\//);
});

test("정규식: 공백·줄바꿈 허용, 특수문자 이스케이프", () => {
  const re = phraseToRegExp("소정의 원고료");
  assert.ok(re.test("소정의원고료"));
  assert.ok(re.test("소 정 의\n원고료"));
  assert.ok(!re.test("소정한 원고료"));
  assert.ok(phraseToRegExp("a.b").test("a.b"));
  assert.ok(!phraseToRegExp("a.b").test("axb"));
});

test("도메인: 하위 도메인은 걸리고 비슷한 이름은 안 걸림", () => {
  const domains = [{ domain: "example.com", name: "예시" }];
  assert.equal(findBanners(["https://img.example.com/a.png"], domains).length, 1);
  assert.equal(findBanners(["https://EXAMPLE.com/a.png"], domains).length, 1);
  assert.equal(findBanners(["https://notexample.com/a.png"], domains).length, 0);
  assert.equal(findBanners(["https://example.com.evil.net/a.png"], domains).length, 0);
  assert.equal(findBanners(["not a url"], domains).length, 0);
});
