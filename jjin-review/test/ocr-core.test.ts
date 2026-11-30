import { test } from "node:test";
import assert from "node:assert/strict";
import { bannerCandidates, downloadableImageUrl, extractPost } from "../src/core/extract.ts";
import { judge, withImageTexts } from "../src/core/detect.ts";
import { RULES } from "../src/core/rules.ts";

const img = (w: number, h: number, n: number) => ({ url: `https://x.example/${n}.png`, width: w, height: h });

test("배너 후보: 가로로 긴 이미지만, 많으면 앞 2개 + 뒤 2개", () => {
  const photos = [img(800, 600, 0), img(600, 800, 1)];
  assert.deepEqual(bannerCandidates(photos), []);
  const wide = [img(520, 78, 10), img(800, 200, 11), img(900, 300, 12), img(1000, 100, 13), img(700, 100, 14), img(600, 100, 15)];
  const got = bannerCandidates([...photos, ...wide]).map((i) => i.url);
  assert.deepEqual(got, [wide[0].url, wide[1].url, wide[4].url, wide[5].url]);
  assert.deepEqual(bannerCandidates([img(500, 201, 20)]), [], "큰 이미지는 비율 2.5 미만이면 제외");
  // 실험 004에서 놓쳤던 작은 "#협찬" 스티커(100x51)
  assert.equal(bannerCandidates([img(100, 51, 21)]).length, 1, "작은 스티커는 비율 1.5 이상이면 후보");
  assert.deepEqual(bannerCandidates([img(120, 100, 22)]), [], "작아도 정사각형에 가까우면 제외");
});

test("pstatic 이미지 주소에 크기 지정(없으면 404)", () => {
  assert.equal(downloadableImageUrl("https://mblogthumb-phinf.pstatic.net/a/b.png"), "https://mblogthumb-phinf.pstatic.net/a/b.png?type=w800");
  assert.equal(downloadableImageUrl("https://postfiles.pstatic.net/a.png?type=w966"), "https://postfiles.pstatic.net/a.png?type=w966");
  assert.equal(downloadableImageUrl("https://d3i7y4ugnppb9p.cloudfront.net/b.png"), "https://d3i7y4ugnppb9p.cloudfront.net/b.png");
});

test("글 HTML에서 이미지 원본 크기를 읽음(내려받기 전)", () => {
  const html = `<div class="se-main-container"><a href="#" data-linkdata='{"src" : "https://mblogthumb-phinf.pstatic.net/x.png", "originalWidth" : "520", "originalHeight" : "78"}'><img></a>
  <a href="#" data-linkdata='{"src" : "https://mblogthumb-phinf.pstatic.net/y.jpg", "originalWidth" : "800", "originalHeight" : "600"}'><img></a></div>`;
  const post = extractPost(html)!;
  assert.deepEqual(post.images, [
    { url: "https://mblogthumb-phinf.pstatic.net/x.png?type=w800", width: 520, height: 78 },
    { url: "https://mblogthumb-phinf.pstatic.net/y.jpg?type=w800", width: 800, height: 600 },
  ]);
  assert.equal(bannerCandidates(post.images).length, 1);
});

test("이미지 글자(OCR 결과)에서 문구가 걸리면 협찬 표기 있음 + 근거에 이미지 주소", () => {
  const base = judge({ text: "돈카츠가 두툼했어요.", urls: [] }, RULES);
  assert.equal(base.sponsored, false);
  // 2026-11-30 실제 배너를 tesseract.js로 읽은 결과("앱"을 "앰"으로 잘못 읽음)
  const ocrText = "623410다니 이 글은 슈퍼멤버스 앰을 통해 본 업체에서 할인을 제공받아 작성되었습니다.";
  const v = withImageTexts(base, [{ imageUrl: "https://x.example/banner.png", text: ocrText }], RULES);
  assert.equal(v.sponsored, true);
  assert.ok(v.imageTexts!.length >= 1);
  assert.equal(v.imageTexts![0].imageUrl, "https://x.example/banner.png");
  // 실험 004에서 실제로 읽은 이미지 표기들
  for (const s of [
    "이 글은 서물오빠를 통해 본 업체의 제품 또는 서비스를 제공받아 작성한 글입니다.",
    "해당 제품을 협찬받았으며 네이버 쇼핑 커넥트 활동의 일환으로 판매 발생 시 수수료를 제공받습니다",
    "본 포스팅은 업체로부터 체험권을 제공받아 작성한 후기입니다.",
    "이 글은 파우더룸 체험단을 통해 제품 또는 서비스를 협찬받아 작성한 후기입니다.",
    "[다]#협찬",
    "64 #협찬",
  ]) {
    assert.equal(withImageTexts(base, [{ imageUrl: "u", text: s }], RULES).sponsored, true, s);
  }
  const none = withImageTexts(base, [{ imageUrl: "https://x.example/menu.png", text: "돈카츠 정식 12,000원" }], RULES);
  assert.equal(none.sponsored, false);
});
