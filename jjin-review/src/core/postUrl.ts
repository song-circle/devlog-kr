// 블로그 글 주소 해석. 검색 결과 링크 → (blogId, logNo), 본문을 가져올 주소.

export interface PostId {
  blogId: string;
  logNo: string;
}

const PATH_FORM = /^https?:\/\/(?:m\.)?blog\.naver\.com\/([A-Za-z0-9_-]+)\/(\d+)\/?(?:[?#]|$)/;

export function parsePostUrl(href: string): PostId | null {
  const m = PATH_FORM.exec(href);
  if (m) return { blogId: m[1], logNo: m[2] };
  try {
    const u = new URL(href);
    if (!/^(m\.)?blog\.naver\.com$/.test(u.hostname)) return null;
    if (!/^\/PostView\.(naver|nhn)$/.test(u.pathname)) return null;
    const blogId = u.searchParams.get("blogId");
    const logNo = u.searchParams.get("logNo");
    if (blogId && logNo && /^[A-Za-z0-9_-]+$/.test(blogId) && /^\d+$/.test(logNo)) return { blogId, logNo };
  } catch {
    /* 주소 아님 */
  }
  return null;
}

/** PC 주소는 iframe 껍데기(약 3KB)라 본문이 있는 모바일 주소를 쓴다(2026-11-30 확인). */
export function bodyUrl(id: PostId): string {
  return `https://m.blog.naver.com/${encodeURIComponent(id.blogId)}/${id.logNo}`;
}
