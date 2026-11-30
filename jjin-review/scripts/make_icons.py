# 아이콘 생성: 주황 원 안에 흰 돋보기(+체크). 포털 로고와 닮지 않게 단순한 모양만 쓴다.
# 실행: python -X utf8 scripts/make_icons.py
from pathlib import Path
from PIL import Image, ImageDraw

out = Path(__file__).resolve().parent.parent / "static" / "icons"
out.mkdir(parents=True, exist_ok=True)
for size in (16, 32, 48, 128):
    S = size * 8
    im = Image.new("RGBA", (S, S), (0, 0, 0, 0))
    d = ImageDraw.Draw(im)
    d.ellipse((0, 0, S - 1, S - 1), fill=(232, 93, 4, 255))
    w = S // 12
    cx, cy, r = S * 0.44, S * 0.44, S * 0.22
    d.ellipse((cx - r, cy - r, cx + r, cy + r), outline="white", width=w)
    d.line((cx + r * 0.7, cy + r * 0.7, S * 0.76, S * 0.76), fill="white", width=int(w * 1.3))
    d.line((cx - r * 0.45, cy, cx - r * 0.1, cy + r * 0.4, cx + r * 0.5, cy - r * 0.35), fill="white", width=int(w * 0.8), joint="curve")
    im.resize((size, size), Image.LANCZOS).save(out / f"{size}.png")
print("ok", out)
