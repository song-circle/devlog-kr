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

export type Message = CheckRequest | ClearCacheRequest;

export type Mode = "badge" | "dim" | "hide";

export interface Settings {
  enabled: boolean;
  mode: Mode;
}

export const DEFAULT_SETTINGS: Settings = { enabled: true, mode: "badge" };
export const SETTINGS_KEY = "settings";
