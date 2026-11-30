// 화면에 안 보이는 확장 페이지: 이미지 글자 인식(OCR). service worker는 Web Worker를 만들 수 없어서 여기서 돌린다.
// 글자 인식 엔진(tesseract.js)과 한국어 모델은 확장 패키지 안에 들어 있고, 외부에서 받아 오지 않는다.

import { createWorker, OEM, type Worker } from "tesseract.js";
import type { OcrRequest, OcrResponse } from "./shared/types.ts";

const FETCH_TIMEOUT_MS = 15_000;
const MAX_IMAGE_BYTES = 5 * 1024 * 1024;

let workerPromise: Promise<Worker> | null = null;

function getWorker(): Promise<Worker> {
  workerPromise ??= createWorker("kor", OEM.LSTM_ONLY, {
    workerPath: chrome.runtime.getURL("ocr/worker.min.js"),
    corePath: chrome.runtime.getURL("ocr/tesseract-core-simd-lstm.wasm.js"),
    langPath: chrome.runtime.getURL("ocr/lang"),
    workerBlobURL: false,
    cacheMethod: "none",
  });
  return workerPromise;
}

async function readImage(url: string): Promise<string> {
  const res = await fetch(url, { credentials: "omit", signal: AbortSignal.timeout(FETCH_TIMEOUT_MS) });
  if (!res.ok) throw new Error(`HTTP ${res.status}`);
  const blob = await res.blob();
  if (blob.size > MAX_IMAGE_BYTES) throw new Error(`이미지가 너무 큼(${blob.size} bytes)`);
  if (!blob.type.startsWith("image/")) throw new Error(`이미지 아님(${blob.type})`);
  const worker = await getWorker();
  const { data } = await worker.recognize(blob);
  return data.text.replace(/\s+/g, " ").trim();
}

// 한 번에 하나씩 처리(글자 인식은 CPU를 많이 씀).
let chain: Promise<unknown> = Promise.resolve();

chrome.runtime.onMessage.addListener((msg: OcrRequest, sender, sendResponse) => {
  if (msg?.target !== "offscreen" || sender.id !== chrome.runtime.id) return;
  const job = chain.then(async (): Promise<OcrResponse> => {
    const results: OcrResponse["results"] = [];
    for (const imageUrl of msg.urls) {
      try {
        results.push({ imageUrl, text: await readImage(imageUrl) });
      } catch (e) {
        results.push({ imageUrl, error: e instanceof Error ? e.message : String(e) });
      }
    }
    return { results };
  });
  chain = job.catch(() => undefined);
  job.then(sendResponse);
  return true;
});
