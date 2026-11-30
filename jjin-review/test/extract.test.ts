import { test } from "node:test";
import assert from "node:assert/strict";
import { extractPost, sliceBalancedDiv, decodeEntities } from "../src/core/extract.ts";
import { judge } from "../src/core/detect.ts";
import { RULES } from "../src/core/rules.ts";

// m.blog.naver.com 글 페이지 구조를 줄여서 흉내 낸 HTML(2026-11-30 실제 페이지에서 확인한 형태).
const PAGE = `<html><body>
<div class="post_title">제목 영역: 체험단 모집 공지 아님</div>
<div class="se-main-container">
  <div class="se-component se-text"><p class="se-text-paragraph">돈카츠가 두툼했어요&nbsp;&amp; 맛있음</p></div>
  <div class="se-component se-image">
    <a href="#" class="se-module-image-link" data-linkdata='{"id" : "SE-1", "src" : "https://d3i7y4ugnppb9p.cloudfront.net/contract/track/x/banner-small.png", "linkUse" : "false", "link" : "" }'>
      <img src="https://mblogthumb-phinf.pstatic.net/a.png?type=w80_blur" data-lazy-src="https://mblogthumb-phinf.pstatic.net/a.png?type=w800" />
    </a>
  </div>
  <script>var x = "소정의 원고료";</script>
</div>
<div class="footer">이웃 블로그: 소정의 원고료 받는 법</div>
</body></html>`;

test("본문만 자르고(제목·바깥 영역 제외) 스크립트 글자는 무시", () => {
  const post = extractPost(PAGE);
  assert.ok(post);
  assert.match(post.text, /돈카츠가 두툼했어요 & 맛있음/);
  assert.doesNotMatch(post.text, /원고료/);
  assert.doesNotMatch(post.text, /체험단/);
});

test("data-linkdata 안의 배너 이미지 주소를 찾음 (href=\"#\"만 보면 놓침)", () => {
  const post = extractPost(PAGE)!;
  assert.ok(post.urls.some((u) => u.includes("cloudfront.net/contract/track/")));
  assert.ok(post.urls.some((u) => u.endsWith("type=w800")));
  assert.ok(!post.urls.includes("#"));
  const v = judge(post, RULES);
  assert.equal(v.sponsored, true);
  assert.equal(v.phrases.length, 0);
});

test("본문 영역이 없으면 null", () => {
  assert.equal(extractPost("<html><body>점검 중</body></html>"), null);
});

test("div 짝 맞추기", () => {
  const html = `<div a><div b>x</div><div c/>y</div><div d>z</div>`;
  assert.equal(sliceBalancedDiv(html, 0), `<div a><div b>x</div><div c/>y</div>`);
});

test("HTML 엔티티", () => {
  assert.equal(decodeEntities("&lt;a&gt; &quot;q&quot; &#39;s&#39; &#xAC00; &nbsp;"), `<a> "q" 's' 가  `);
});
