// dist/에 크롬에 바로 올릴 수 있는 확장 폴더를 만든다. --zip이면 웹스토어 제출용 zip도 만든다.
import { build } from "esbuild";
import { cpSync, mkdirSync, rmSync, readFileSync, readdirSync, writeFileSync } from "node:fs";
import { execFileSync } from "node:child_process";
import { join } from "node:path";

const root = new URL("..", import.meta.url);
const dist = new URL("dist/", root);
rmSync(dist, { recursive: true, force: true });
mkdirSync(dist, { recursive: true });

await build({
  entryPoints: ["src/background.ts", "src/content.ts", "src/popup.ts", "src/offscreen.ts"].map((p) => new URL(p, root).pathname.replace(/^\/(\w:)/, "$1")),
  outdir: dist.pathname.replace(/^\/(\w:)/, "$1"),
  bundle: true,
  format: "iife",
  target: "chrome120",
  charset: "utf8",
  logLevel: "warning",
});

cpSync(new URL("static/", root), dist, { recursive: true });

// 글자 인식 엔진과 한국어 모델을 패키지 안에 넣는다(원격 코드·원격 모델 없음).
// 코어는 SIMD 버전 하나만(크롬 91+ 지원), 모델은 정수 양자화 버전(4.0.0_best_int, 1.5MB. tesseract.js 기본값).
const ocrDir = new URL("ocr/", dist);
mkdirSync(new URL("lang/", ocrDir), { recursive: true });
cpSync(new URL("node_modules/tesseract.js/dist/worker.min.js", root), new URL("worker.min.js", ocrDir));
cpSync(
  new URL("node_modules/tesseract.js-core/tesseract-core-simd-lstm.wasm.js", root),
  new URL("tesseract-core-simd-lstm.wasm.js", ocrDir),
);
cpSync(
  new URL("node_modules/@tesseract.js-data/kor/4.0.0_best_int/kor.traineddata.gz", root),
  new URL("lang/kor.traineddata.gz", ocrDir),
);

// manifest 버전을 package.json과 맞춘다.
const pkg = JSON.parse(readFileSync(new URL("package.json", root), "utf8"));
const manifestUrl = new URL("manifest.json", dist);
const manifest = JSON.parse(readFileSync(manifestUrl, "utf8"));
manifest.version = pkg.version;
writeFileSync(manifestUrl, JSON.stringify(manifest, null, 2));

if (process.argv.includes("--zip")) {
  const zip = `jjin-review-filter-${pkg.version}.zip`;
  rmSync(new URL(zip, root), { force: true });
  // manifest.json이 zip 맨 위에 있어야 한다. Windows 10+ 기본 tar(bsdtar)로 만든다.
  const tar = join(process.env.SystemRoot ?? "C:/Windows", "System32", "tar.exe");
  execFileSync(tar, ["-a", "-c", "-f", `../${zip}`, ...readdirSync(dist)], { cwd: dist, stdio: "inherit" });
  console.log(zip);
}
console.log("dist/ 빌드 완료", pkg.version);
