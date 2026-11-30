import type { Verdict } from "../core/detect.ts";

export type Status = "sponsored" | "clean" | "failed";

export interface CheckResult {
  status: Status;
  verdict?: Verdict;
  error?: string;
  checkedAt: number; // ms
  fromCache?: boolean;
}

export interface CheckRequest {
  type: "check";
  blogId: string;
  logNo: string;
}

export interface ClearCacheRequest {
  type: "clearCache";
}

/** background → offscreen: 이미지 글자 읽기 */
export interface OcrRequest {
  target: "offscreen";
  type: "ocr";
  urls: string[];
}

export interface OcrResponse {
  results: { imageUrl: string; text?: string; error?: string }[];
}

export type Message = CheckRequest | ClearCacheRequest;

export type Mode = "badge" | "dim" | "hide";

export interface Settings {
  enabled: boolean;
  mode: Mode;
  ocr: boolean; // 이미지 속 글자도 확인(선택 권한 필요)
}

export const DEFAULT_SETTINGS: Settings = { enabled: true, mode: "badge", ocr: false };

/** 이미지 판별에 필요한 선택 권한. 배너는 아무 도메인에나 있을 수 있다. */
export const OCR_ORIGINS = ["https://*/*"];
export const SETTINGS_KEY = "settings";
