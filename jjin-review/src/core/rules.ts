import phrasesJson from "../rules/phrases.json" with { type: "json" };
import platformsJson from "../rules/platforms.json" with { type: "json" };
import type { Rules } from "./detect.ts";

export const RULES: Rules = {
  phrases: phrasesJson.phrases,
  domains: platformsJson.domains.map((d) => ({ domain: d.domain, name: d.name })),
};

/** 규칙이 바뀌면 캐시를 다시 판정하도록 캐시 키에 넣는다. */
export const RULES_VERSION = `${phrasesJson.rulesVersion}.${platformsJson.rulesVersion}`;
