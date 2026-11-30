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
  entryPoints: ["src/background.ts", "src/content.ts", "src/popup.ts"].map((p) => new URL(p, root).pathname.replace(/^\/(\w:)/, "$1")),
  outdir: dist.pathname.replace(/^\/(\w:)/, "$1"),
  bundle: true,
  format: "iife",
  target: "chrome120",
  charset: "utf8",
  logLevel: "warning",
});

cpSync(new URL("static/", root), dist, { recursive: true });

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
