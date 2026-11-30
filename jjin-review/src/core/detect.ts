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

export interface Verdict {
  sponsored: boolean;
  phrases: PhraseHit[];
  banners: BannerHit[];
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

export function judge(post: PostContent, rules: Rules): Verdict {
  const phrases = findPhrases(post.text, rules.phrases);
  const banners = findBanners(post.urls, rules.domains);
  return { sponsored: phrases.length > 0 || banners.length > 0, phrases, banners };
}
