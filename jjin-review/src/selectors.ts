// 네이버 검색 결과 페이지에 의존하는 선택자는 전부 여기에만 둔다. 네이버가 구조를 바꾸면 이 파일만 고친다.
// 2026-11-30 실제 페이지(통합검색, 블로그 탭 ssc=tab.blog.all)에서 확인.
//
// 확인한 점:
// - 클래스 이름 대부분이 해시(예: ytDPcpjbDgWpELEc)라 배포마다 바뀔 수 있어서 쓰지 않는다.
// - 대신 글 링크 주소 형식 blog.naver.com/{blogId}/{logNo}로 글을 찾는다(postUrl.ts).
// - 한 글에 링크가 여러 개(제목, 요약, 썸네일, 프로필)라 배지를 붙일 "제목 링크"를 고른다.

export const SELECTORS = {

  /** 글 후보 링크(주소 형식은 postUrl.ts의 parsePostUrl로 다시 거른다). */
  postLink: 'a[href*="blog.naver.com/"]',

  /** 제목 링크 표시. 위에서부터 먼저 맞는 것. */
  titleLinkHints: [
    // 블로그 탭: 제목 글자가 이 클래스의 span 안에 있다.
    "a:has(.sds-comps-text-type-headline1)",
    // 통합검색 리뷰 블록·카드: 제목/본문 링크의 heatmap 표시.
    'a[data-heatmap-target=".link"]',
    'a[data-heatmap-target=".con"]',
  ],

  /** 썸네일 링크(배지를 붙이지 않음) 판별: 안에 이미지가 있으면 썸네일. */
  thumbnailInside: "img, [class*='sds-comps-image']",
} as const;

/** 링크 글자에서 빼는 화면 낭독용 문구. */
export const SCREEN_READER_TEXT = /새 창 열림/g;
