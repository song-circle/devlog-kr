// 블로그 글 HTML(m.blog.naver.com)에서 본문 글자와 본문 안의 링크·이미지 주소를 뽑는다.
// MV3 service worker에는 DOMParser가 없어서 문자열로 처리한다. DOM에 의존하지 않는 순수 함수.

import type { PostContent } from "./detect.ts";

/** 본문 영역 시작 표시. 위에서부터 먼저 찾은 것을 쓴다. */
const BODY_MARKERS: RegExp[] = [
  /<div[^>]*class="[^"]*\bse-main-container\b[^"]*"[^>]*>/, // 스마트에디터 ONE (현재 기본)
  /<div[^>]*id="postViewArea"[^>]*>/, // 옛 에디터 (확인 못 함: 실제 글로 검증 전)
];

/** start 위치의 <div ...>부터 짝이 맞는 </div>까지 잘라 낸다. */
export function sliceBalancedDiv(html: string, start: number): string {
  const tag = /<div\b[^>]*>|<\/div\s*>/gi;
  tag.lastIndex = start;
  let depth = 0;
  let m: RegExpExecArray | null;
  while ((m = tag.exec(html))) {
    if (m[0][1] === "/") {
      depth--;
      if (depth === 0) return html.slice(start, m.index + m[0].length);
    } else if (!m[0].endsWith("/>")) {
      depth++;
    }
  }
  return html.slice(start); // 닫는 태그를 못 찾으면 끝까지
}

const NAMED_ENTITIES: Record<string, string> = {
  amp: "&",
  lt: "<",
  gt: ">",
  quot: '"',
  apos: "'",
  nbsp: " ",
  "#39": "'",
};

export function decodeEntities(s: string): string {
  return s.replace(/&(#x[0-9a-f]+|#\d+|[a-z]+);/gi, (all, name: string) => {
    const lower = name.toLowerCase();
    if (lower.startsWith("#x")) return String.fromCodePoint(parseInt(lower.slice(2), 16));
    if (lower.startsWith("#")) return String.fromCodePoint(parseInt(lower.slice(1), 10));
    return NAMED_ENTITIES[lower] ?? all;
  });
}

function htmlToText(html: string): string {
  return decodeEntities(
    html
      .replace(/<(script|style)\b[\s\S]*?<\/\1\s*>/gi, " ")
      .replace(/<br\s*\/?>/gi, "\n")
      .replace(/<\/(p|div|li|h\d)>/gi, "\n")
      .replace(/<[^>]+>/g, " "),
  )
    .replace(/[ \t ]+/g, " ")
    .replace(/\s*\n\s*/g, "\n")
    .trim();
}

const URL_ATTRS = /\b(?:href|src|data-lazy-src|data-src)\s*=\s*"([^"]*)"/gi;
const LINKDATA_ATTR = /\bdata-linkdata\s*=\s*'([^']*)'|\bdata-linkdata\s*=\s*"([^"]*)"/gi;

function collectUrls(html: string): string[] {
  const out = new Set<string>();
  const add = (raw: string | undefined) => {
    if (!raw) return;
    const u = decodeEntities(raw).trim();
    if (/^https?:\/\//i.test(u)) out.add(u);
  };
  for (const m of html.matchAll(URL_ATTRS)) add(m[1]);
  // 이미지 링크는 <a href="#" data-linkdata='{"src": ..., "link": ...}'> 형태라 href만 보면 놓친다.
  for (const m of html.matchAll(LINKDATA_ATTR)) {
    const raw = decodeEntities(m[1] ?? m[2] ?? "");
    try {
      const data = JSON.parse(raw) as Record<string, unknown>;
      for (const key of ["src", "link", "url"]) {
        if (typeof data[key] === "string") add(data[key] as string);
      }
    } catch {
      for (const u of raw.match(/https?:\/\/[^"'\s,}]+/g) ?? []) add(u);
    }
  }
  return [...out];
}

/** 본문을 못 찾으면 null(구조가 다른 글 → "확인 실패"로 표시). */
export function extractPost(html: string): PostContent | null {
  for (const marker of BODY_MARKERS) {
    const m = marker.exec(html);
    if (!m) continue;
    const body = sliceBalancedDiv(html, m.index);
    return { text: htmlToText(body), urls: collectUrls(body) };
  }
  return null;
}
