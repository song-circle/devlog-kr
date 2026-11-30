import { DEFAULT_SETTINGS, SETTINGS_KEY, type Mode, type Settings } from "./shared/types.ts";
import { CACHE_PREFIX } from "./core/cache.ts";

const enabled = document.getElementById("enabled") as HTMLInputElement;
const modes = document.getElementById("modes") as HTMLFieldSetElement;
const cacheInfo = document.getElementById("cacheInfo") as HTMLSpanElement;
const clear = document.getElementById("clear") as HTMLButtonElement;

let settings: Settings = DEFAULT_SETTINGS;

function render(): void {
  enabled.checked = settings.enabled;
  modes.disabled = !settings.enabled;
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
modes.addEventListener("change", (e) => void save({ mode: (e.target as HTMLInputElement).value as Mode }));
clear.addEventListener("click", async () => {
  await chrome.runtime.sendMessage({ type: "clearCache" });
  await showCacheCount();
});

void chrome.storage.local.get(SETTINGS_KEY).then((v) => {
  settings = { ...DEFAULT_SETTINGS, ...(v[SETTINGS_KEY] as Partial<Settings> | undefined) };
  render();
});
void showCacheCount();
