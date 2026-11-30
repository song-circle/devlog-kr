// 협찬 표기 판별. DOM·chrome API를 쓰지 않는 순수 함수만 둔다(단위 테스트 대상).

export interface Rules {
  phrases: string[];
  domains: { domain: string; name: string }[];
}

export interface PhraseHit {
  phrase: string; // 규칙에 적힌 문구
  match: string; // 본문에서 실제로 걸린 원문
  context: string; // 앞뒤 문장 조금
}

export interface BannerHit {
  url: string;
  domain: string; // 규칙의 도메인
  name: string;
}

export interface ImageTextHit extends PhraseHit {
  imageUrl: string; // 글자를 읽은 이미지
}

export interface Verdict {
  sponsored: boolean;
  phrases: PhraseHit[];
  banners: BannerHit[];
  imageTexts?: ImageTextHit[]; // 이미지 속 글자에서 걸린 문구(이미지 판별을 켠 경우)
}

export interface PostContent {
  text: string;
  urls: string[];
}

function escapeRegExp(s: string): string {
  return s.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");
}

/** "소정의 원고료" → 글자 사이 공백·줄바꿈을 허용하는 정규식. */
export function phraseToRegExp(phrase: string): RegExp {
  const chars = [...phrase.replace(/\s+/g, "")].map(escapeRegExp);
  return new RegExp(chars.join("\\s*"), "u");
}

const CONTEXT_CHARS = 30;

export function findPhrases(text: string, phrases: string[]): PhraseHit[] {
  const hits: PhraseHit[] = [];
  for (const phrase of phrases) {
    const m = phraseToRegExp(phrase).exec(text);
    if (!m) continue;
    const start = Math.max(0, m.index - CONTEXT_CHARS);
    const end = Math.min(text.length, m.index + m[0].length + CONTEXT_CHARS);
    hits.push({
      phrase,
      match: m[0],
      context: text.slice(start, end).replace(/\s+/g, " ").trim(),
    });
  }
  return hits;
}

function hostOf(url: string): string | null {
  try {
    return new URL(url).hostname.toLowerCase();
  } catch {
    return null;
  }
}

export function findBanners(urls: string[], domains: Rules["domains"]): BannerHit[] {
  const hits: BannerHit[] = [];
  const seen = new Set<string>();
  for (const url of urls) {
    const host = hostOf(url);
    if (!host) continue;
    for (const d of domains) {
      const dom = d.domain.toLowerCase();
      if (host === dom || host.endsWith("." + dom)) {
        if (!seen.has(url)) {
          seen.add(url);
          hits.push({ url, domain: d.domain, name: d.name });
        }
        break;
      }
    }
  }
  return hits;
}

export interface ImageText {
  imageUrl: string;
  text: string;
}

/** 글자 인식(OCR)으로 읽은 이미지 글자에서 같은 문구 규칙으로 찾는다. */
export function findImagePhrases(images: ImageText[], phrases: string[]): ImageTextHit[] {
  const hits: ImageTextHit[] = [];
  for (const img of images) {
    for (const h of findPhrases(img.text, phrases)) hits.push({ ...h, imageUrl: img.imageUrl });
  }
  return hits;
}

/** 이미지 판별 결과를 기존 판정에 더한다. */
export function withImageTexts(v: Verdict, images: ImageText[], rules: Rules): Verdict {
  const imageTexts = findImagePhrases(images, rules.phrases);
  return { ...v, imageTexts, sponsored: v.sponsored || imageTexts.length > 0 };
}

export function judge(post: PostContent, rules: Rules): Verdict {
  const phrases = findPhrases(post.text, rules.phrases);
  const banners = findBanners(post.urls, rules.domains);
  return { sponsored: phrases.length > 0 || banners.length > 0, phrases, banners };
}
