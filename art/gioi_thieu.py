"""The three pictures of the README: docs/gioi-thieu.jpg, bon-mua.jpg, dan-lang.jpg. They come straight out of the workshop
(cmd/xuong): python gioi_thieu.py. None of them may show a surprise."""

import json
import subprocess
import sys
import tempfile

import numpy as np
from PIL import Image, ImageDraw

sys.path.insert(0, "lib")
import pixfont

PAPER, INK, GREEN = (255, 247, 222), (74, 48, 32), (38, 122, 52)
BAMBOO, DARK = (70, 150, 58), (36, 92, 36)
TMP = tempfile.mkdtemp()


def write(im, s, x, y, col, k=3):
    m = Image.fromarray((np.asarray(pixfont.bitmap(s)) * 255).astype("uint8"))
    im.paste(col, (x, y), m.resize((m.width * k, m.height * k), 0))
    return m.width * k


def width(s, k=3):
    return pixfont.bitmap(s).shape[1] * k


def framed(im, p, x, y, w, h):
    d = ImageDraw.Draw(im)
    for grow, c in (8, DARK), (6, BAMBOO), (2, DARK):
        d.rectangle([x - grow, y - grow, x + w + grow - 1, y + h + grow - 1], fill=c)
    im.paste(p.resize((w, h), Image.LANCZOS), (x, y))


def caption(im, mid, y, name, words=""):
    x = mid - (width(name) + (width(words) + 15 if words else 0)) // 2
    x += write(im, name, x, y, GREEN) + 15
    if words:
        write(im, words, x, y, INK)


def shot(*words):
    out = f"{TMP}/shot.png"
    subprocess.run(["go", "run", "./cmd/xuong", "anh", out, "k=3", *words], cwd="..", check=True, stdout=subprocess.DEVNULL)
    return Image.open(out).convert("RGB")


CLEAN = "dem=nha:3+bo_chi_dan:1"
SCENES = [
    (("scene=title",), "Làng Heo May", "nông trại ông nội để lại"),
    (("map=nong_trai", "x=27", "y=31", "field=1", "day=38", "at=930", CLEAN), "Nông trại", "43 loại cây, bốn mùa"),
    (("map=nong_trai", "x=53", "y=42", "day=12", "at=1000", "nuoi=bo:3+cuu:2+de:1+ga:3+vit:2+cho:1", "tim=6", "ra=1", "frames=200", CLEAN), "Vật nuôi", "thân thì chạy ra đón"),
    (("ham=mo_thac:34", "day=20", CLEAN), "Hầm mỏ", "hai hầm, sâu tới 255 tầng"),
    (("map=quan_ba_noi", "day=40", "at=1900", "x=10", "y=10", "met=1", CLEAN), "Trong làng", "nhà nào cũng vào được"),
    (("scene=cut:cap_phao_hoa:yen", "day=53", "at=2000", "frames=700"), "Hẹn hò", "bảy cô gái, bảy câu chuyện"),
    (("scene=cut:dam_cuoi:suong", "day=20", "frames=560"), "Đám cưới", "cả làng tới dự"),
    (("map=lang_giua", "x=49", "y=24", "day=0", "at=1000", "frames=200", CLEAN), "Lễ hội", "20 hội mỗi năm"),
    (("scene=assembly", "day=359", "frames=200"), "Ba năm", "cả làng họp, chín kết cục"),
]
W, H = 600, 338
im = Image.new("RGB", (1920, 3 * (H + 84) + 24), PAPER)
for i, (get, name, words) in enumerate(SCENES):
    x, y = 30 + i % 3 * 630, 30 + i // 3 * (H + 84)
    framed(im, shot(*get), x, y, W, H)
    caption(im, x + W // 2, y + H + 8, name, words)
im.save("../docs/gioi-thieu.jpg", quality=88)

im = Image.new("RGB", (1920, 2 * 560 + 14), PAPER)
for i, (day, name) in enumerate([(10, "Xuân"), (40, "Hạ"), (70, "Thu"), (100, "Đông")]):
    p = shot("scene=toan", "map=lang_giua", f"day={day}")
    w = int(p.width * 0.96)
    left, top = int(p.width * 0.02), int(p.height * 0.08)
    x, y = 30 + i % 2 * 945, 30 + i // 2 * 560
    framed(im, p.crop((left, top, left + w, top + w * 470 // 915)), x, y, 915, 470)
    caption(im, x + 457, y + 480, name)
im.save("../docs/bon-mua.jpg", quality=86)

names = {p["id"]: p["ten"] for p in json.load(open("../data/dan_lang.json"))}
girls = ["man", "suong", "nhien", "thu_", "yen", "cham", "nang_nguon"]
elders = ["ong_thuan", "ba_hoa", "ong_hao", "chu_noi", "ba_dong", "chu_co", "chu_de"]
im = Image.new("RGB", (30 + 7 * 270, 730), PAPER)
for i, who in enumerate(girls + elders):
    p = Image.open(f"../assets/chan_dung/{who}.png").convert("RGBA").crop((0, 0, 168, 184))
    back = Image.new("RGBA", p.size, (205, 237, 176, 255))
    back.alpha_composite(p)
    x, y = 30 + i % 7 * 270, 26 + i // 7 * 370
    framed(im, back.convert("RGB"), x, y, 240, 263)
    caption(im, x + 120, y + 277, names[who][0].upper() + names[who][1:])
im.save("../docs/dan-lang.jpg", quality=88)
