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

export interface ImageInfo {
  url: string; // 내려받을 주소(네이버 이미지 서버는 크기 지정이 없으면 404라 ?type=w800을 붙임)
  width: number; // 원본 크기(글 HTML에 적힌 값, 내려받기 전에 알 수 있음)
  height: number;
}

export interface ExtractedPost extends PostContent {
  images: ImageInfo[];
}

function parseLinkData(raw: string): Record<string, unknown> | null {
  try {
    return JSON.parse(decodeEntities(raw)) as Record<string, unknown>;
  } catch {
    return null;
  }
}

/** pstatic 이미지 주소는 크기(type) 없이 요청하면 404(2026-11-30 확인). */
export function downloadableImageUrl(src: string): string {
  try {
    const u = new URL(src);
    if (u.hostname.endsWith(".pstatic.net") && !u.searchParams.has("type")) u.searchParams.set("type", "w800");
    return u.toString();
  } catch {
    return src;
  }
}

function collect(html: string): { urls: string[]; images: ImageInfo[] } {
  const out = new Set<string>();
  const images: ImageInfo[] = [];
  const add = (raw: string | undefined) => {
    if (!raw) return;
    const u = decodeEntities(raw).trim();
    if (/^https?:\/\//i.test(u)) out.add(u);
  };
  for (const m of html.matchAll(URL_ATTRS)) add(m[1]);
  // 이미지 링크는 <a href="#" data-linkdata='{"src": ..., "link": ...}'> 형태라 href만 보면 놓친다.
  for (const m of html.matchAll(LINKDATA_ATTR)) {
    const raw = m[1] ?? m[2] ?? "";
    const data = parseLinkData(raw);
    if (!data) {
      for (const u of decodeEntities(raw).match(/https?:\/\/[^"'\s,}]+/g) ?? []) add(u);
      continue;
    }
    for (const key of ["src", "link", "url"]) {
      if (typeof data[key] === "string") add(data[key] as string);
    }
    const width = Number(data.originalWidth);
    const height = Number(data.originalHeight);
    if (typeof data.src === "string" && /^https?:\/\//.test(data.src) && width > 0 && height > 0) {
      images.push({ url: downloadableImageUrl(data.src), width, height });
    }
  }
  return { urls: [...out], images };
}

/** 가로/세로 비율이 이 이상인 이미지만 글자를 읽는다(협찬 배너는 가로로 긴 띠 모양). */
export const BANNER_MIN_RATIO = 2.5;
/** 작은 "#협찬" 스티커(예: 100x51, 비율 1.96)도 잡기 위해: 높이가 이 이하이고 조금이라도 가로로 길면 후보. */
export const STICKER_MAX_HEIGHT = 160;
export const STICKER_MIN_RATIO = 1.5;

export function isBannerLike(i: { width: number; height: number }): boolean {
  const r = i.width / i.height;
  return r >= BANNER_MIN_RATIO || (i.height <= STICKER_MAX_HEIGHT && r >= STICKER_MIN_RATIO);
}
export const MAX_OCR_IMAGES = 4;

/** 글자를 읽어 볼 배너 후보. 배너는 보통 글 맨 앞이나 맨 뒤에 있어서 앞 2개 + 뒤 2개. */
export function bannerCandidates(images: ImageInfo[], max = MAX_OCR_IMAGES): ImageInfo[] {
  const wide = images.filter(isBannerLike);
  if (wide.length <= max) return wide;
  const head = Math.ceil(max / 2);
  return [...wide.slice(0, head), ...wide.slice(wide.length - (max - head))];
}

/** 본문을 못 찾으면 null(구조가 다른 글 → "확인 실패"로 표시). */
export function extractPost(html: string): ExtractedPost | null {
  for (const marker of BODY_MARKERS) {
    const m = marker.exec(html);
    if (!m) continue;
    const body = sliceBalancedDiv(html, m.index);
    return { text: htmlToText(body), ...collect(body) };
  }
  return null;
}
