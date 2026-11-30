import { DEFAULT_SETTINGS, OCR_ORIGINS, SETTINGS_KEY, type Mode, type Settings } from "./shared/types.ts";
import { CACHE_PREFIX } from "./core/cache.ts";

const enabled = document.getElementById("enabled") as HTMLInputElement;
const modes = document.getElementById("modes") as HTMLFieldSetElement;
const cacheInfo = document.getElementById("cacheInfo") as HTMLSpanElement;
const clear = document.getElementById("clear") as HTMLButtonElement;
const ocr = document.getElementById("ocr") as HTMLInputElement;
const ocrBox = document.getElementById("ocrBox") as HTMLFieldSetElement;

let settings: Settings = DEFAULT_SETTINGS;

function render(): void {
  enabled.checked = settings.enabled;
  modes.disabled = !settings.enabled;
  ocrBox.disabled = !settings.enabled;
  ocr.checked = settings.ocr;
  for (const r of modes.querySelectorAll<HTMLInputElement>("input[name=mode]")) r.checked = r.value === settings.mode;
}

async function save(patch: Partial<Settings>): Promise<void> {
  settings = { ...settings, ...patch };
  render();
  await chrome.storage.local.set({ [SETTINGS_KEY]: settings });
}

async function showCacheCount(): Promise<void> {
  const n = Object.keys(await chrome.storage.local.get(null)).filter((k) => k.startsWith(CACHE_PREFIX)).length;
  cacheInfo.textContent = `저장된 결과 ${n}개`;
}

enabled.addEventListener("change", () => void save({ enabled: enabled.checked }));
ocr.addEventListener("change", async () => {
  if (!ocr.checked) {
    await save({ ocr: false });
    return;
  }
  // 권한 요청은 사용자가 누른 직후에만 할 수 있다.
  const granted = await chrome.permissions.request({ origins: OCR_ORIGINS });
  await save({ ocr: granted });
});
modes.addEventListener("change", (e) => void save({ mode: (e.target as HTMLInputElement).value as Mode }));
clear.addEventListener("click", async () => {
  await chrome.runtime.sendMessage({ type: "clearCache" });
  await showCacheCount();
});

void chrome.storage.local.get(SETTINGS_KEY).then(async (v) => {
  settings = { ...DEFAULT_SETTINGS, ...(v[SETTINGS_KEY] as Partial<Settings> | undefined) };
  // 권한을 크롬 설정에서 직접 빼앗았으면 꺼진 것으로 보여 준다.
  if (settings.ocr && !(await chrome.permissions.contains({ origins: OCR_ORIGINS }))) settings.ocr = false;
  render();
});
void showCacheCount();
