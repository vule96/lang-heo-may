"""The picture at the side of the installer, 164x314: the farm in the morning. Writes app/side.bmp. Run it after xuat.py."""

import json
import sys

import numpy as np
from PIL import Image

sys.path.insert(0, "lib")
import pixfont

W, H = 164, 314
sheet, at = Image.open("../assets/hinh.png").convert("RGBA"), json.load(open("../assets/hinh.json"))
folk, who = Image.open("../assets/nguoi.png").convert("RGBA"), json.load(open("../assets/nguoi.json"))
me = Image.open("../assets/nguoi_choi.png").convert("RGBA").crop((0, 0, who["w"], who["h"]))


def rgb(h):
    return tuple(int(h[i : i + 2], 16) for i in (1, 3, 5))


def put(im, n, x, y):
    """A sprite with the middle of its foot at x, y."""
    s = n if not isinstance(n, str) else sheet.crop((at[n][0], at[n][1], at[n][0] + at[n][2], at[n][1] + at[n][3]))
    im.alpha_composite(s, (x - s.width // 2, y - s.height))


def neighbour(n):
    i = who["ds"].index(n)
    x, y = i % who["cot"] * 12 * who["w"], i // who["cot"] * who["h"]
    return folk.crop((x, y, x + who["w"], y + who["h"]))


def word(im, s, y):
    m = np.repeat(np.repeat(pixfont.bitmap(s), 3, 0), 3, 1)
    x = (W - m.shape[1]) // 2 + 6
    ink = np.zeros((m.shape[0] + 6, m.shape[1] + 6), bool)
    for dy in range(-2, 5):
        for dx in range(-2, 3):
            ink[2 + dy : 2 + dy + m.shape[0], 2 + dx : 2 + dx + m.shape[1]] |= m
    im.paste(rgb("#1f5a3c"), (x - 2, y - 2), Image.fromarray(ink))
    im.paste(rgb("#fffbe8"), (x, y), Image.fromarray(m))


a = np.zeros((H, W, 4), np.uint8)
sky = ["#58b4f0", "#66bcf4", "#74c4f6", "#86cef8", "#94d6fa", "#a8dffb", "#b8e6fc", "#cfeef6"]
for y in range(H):
    a[y] = (*rgb(sky[min(7, y * 8 // 150)]), 255)
yy, xx = np.mgrid[0:H, 0:W]
a[(xx - 130) ** 2 + (yy - 96) ** 2 < 330] = (*rgb("#fff4a8"), 255)
a[(xx - 130) ** 2 + (yy - 96) ** 2 < 200] = (*rgb("#ffd24d"), 255)
hill = 118 + 7 * np.sin(xx * 0.035 + 0.8)
a[yy > hill] = (*rgb("#a8dc80"), 255)
a[yy > 140] = (*rgb("#8fd860"), 255)
a[yy > 206] = (*rgb("#f0b07a"), 255)
a[(yy > 203) & (yy <= 206)] = (*rgb("#5da544"), 255)
im = Image.fromarray(a)
put(im, "v/tre_nho.0", 16, 186)
put(im, "v/tre_nho.0", 150, 184)
word(im, "Làng", 2)
word(im, "Heo May", 38)
put(im, "n/nha_minh1.0", 84, 190)
for i in range(5):
    for j, c in enumerate(("c/bap.4", "c/dau_tay.4", "c/bap_cai.4", "c/cu_cai.4")):
        x, y = 18 + i * 32, 238 + j * 24
        put(im, "c/datuot", x - 8, y)
        put(im, "c/datuot", x + 8, y)
        put(im, c, x - 8, y - 3)
        put(im, c, x + 8, y - 3)
put(im, me, 58, 202)
put(im, neighbour("man"), 96, 202)
put(im, "a/cho.vang.xuong0", 124, 203)
im.convert("RGB").save("../app/side.bmp")
