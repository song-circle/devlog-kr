"""같은 CPU 비교 기준표(app/reference.json)에 점수 기록을 하나 더한다 (Python 표준 라이브러리만 사용).

기록은 앱의 [결과 보내기]가 만든 JSON(GitHub 이슈 본문의 ```json 블록) 또는 러너 `score --json` 출력이다.
  python -X utf8 tools/reference_add.py result.json --source "GitHub #12"
  python -X utf8 tools/reference_add.py issue-body.md --source "GitHub #12"   (본문에서 json 블록을 찾음)
점수 체계가 다르거나, 무효이거나, 측정 중 방해받은 기록은 넣지 않는다. 같은 CPU 이름 정리 규칙은 app/Compare.cs의 Key와 같다.
"""
import argparse
import datetime
import json
import pathlib
import re
import sys

TABLE = pathlib.Path(__file__).resolve().parent.parent / "app" / "reference.json"

NOISE = [
    (r"\((r|tm|c)\)", re.I),
    (r"\b\d+(st|nd|rd|th)\s+gen(eration)?\b", re.I),
    (r"@.*$", 0),
    (r"\b\d+-core\b", re.I),
    (r"\b(cpu|processor)\b", re.I),
    (r"\bw(ith|/)\s+radeon.*$", re.I),
]


def key(cpu: str) -> str:
    s = cpu
    for pat, flags in NOISE:
        s = re.sub(pat, " ", s, flags=flags)
    return re.sub(r"\s+", " ", s.lower()).strip()


def load_record(path: pathlib.Path) -> dict:
    text = path.read_text(encoding="utf-8-sig")
    m = re.search(r"```json\s*(\{.*?\})\s*```", text, re.S)
    return json.loads(m.group(1) if m else text)


def memory_of(rec: dict) -> str:
    return rec.get("memory") or ""


def main() -> int:
    p = argparse.ArgumentParser()
    p.add_argument("record", type=pathlib.Path)
    p.add_argument("--source", required=True, help='어디서 온 기록인지, 예: "GitHub #12" 또는 "개발 PC"')
    a = p.parse_args()

    rec = load_record(a.record)
    table = json.loads(TABLE.read_text(encoding="utf-8"))
    if rec.get("score_version") != table["score_version"]:
        print(f"거부: 점수 체계 v{rec.get('score_version')} (기준표는 v{table['score_version']})", file=sys.stderr)
        return 1
    if not rec.get("valid") or rec.get("disturbed"):
        print("거부: 무효이거나 측정 중 다른 프로그램의 방해를 받은 기록", file=sys.stderr)
        return 1

    cpu = rec["cpu"].strip()
    row = next((r for r in table["cpus"] if key(r["cpu"]) == key(cpu)), None)
    if row is None:
        row = {"cpu": cpu, "samples": []}
        table["cpus"].append(row)
    source = a.source + (f", {memory_of(rec)}" if memory_of(rec) else "")
    row["samples"].append({"single": round(rec["single"]), "multi": round(rec["multi"]), "source": source})
    table["cpus"].sort(key=lambda r: key(r["cpu"]))
    table["updated"] = datetime.date.today().isoformat()
    TABLE.write_text(json.dumps(table, ensure_ascii=False, indent=2) + "\n", encoding="utf-8")
    n = len(row["samples"])
    print(f"추가: {cpu} — 싱글 {round(rec['single'])}, 멀티 {round(rec['multi'])} ({source}), 이 CPU 기록 {n}건")
    return 0


if __name__ == "__main__":
    sys.exit(main())
