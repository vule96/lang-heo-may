"""The picture at the side of the installer, 164x314: the farm in the morning. Writes app/side.bmp. Run it after xuat.py."""

import math
import sys

import cv2
import numpy as np
from PIL import Image

import canh_phim as c
from bo_nha import C, noise, tone_k

sys.path.insert(0, "lib")
import pixfont

c.W, c.H = 164, 314
c.YY, c.XX = np.mgrid[0 : c.H, 0 : c.W].astype(float)
c.BAY = np.tile(c.BAYER, (c.H // 4 + 1, c.W // 4 + 1))[: c.H, : c.W]
YY, XX, W, H = c.YY, c.XX, c.W, c.H
p = c.Tranh(4)
p.troi(("#5cace8", "#84c4f0", "#b4dcf4", "#e4f0f0", "#fce8d0"), 0, 160)
p.may_(5, 78, 150, ("#dce8f4", "#f4f8fc", "#ffffff"), 40, 0.46, 3)
r = c.rng(3)
top = np.full(W, 999.0)
who = np.zeros(W)
for x, y, t in ((20, 128, 0.8), (84, 112, 0.74), (150, 124, 0.8)):
    l = y + np.abs(np.arange(W) - x) * t + 1.5 * np.sin(np.arange(W) * 0.7 + x)
    who = np.where(l < top, np.arange(W) - x, who)
    top = np.minimum(top, l)
z = YY >= top[None]
p.fill(z, "#a4bcdc"), p.fill(z & (who[None] + 2 * np.sin(YY * 0.8) < 0), "#c0d4ec")
p.fill(z & (YY - top[None] < 10 + 3 * np.sin(XX * 0.9)), "#ffffff", 0.94)
p.doi(156, "#7cb894", 6, 0.04, 5, "#6cac84"), p.doi(166, "#68a87c", 4, 0.05, 8)
gr = YY >= 176 + 1.5 * np.sin(XX * 0.1)
n = noise(H, W, 26, 4) + (c.BAY - 0.5) * 0.2
p.fill(gr, "#84d048"), p.fill(gr & (n > 0.56), "#98dc58"), p.fill(gr & (n < 0.38), "#70c03c")
for x, y, k in ((12, 190, "v/cay_dao0"), (152, 192, "v/cay_dao1"), (134, 184, "v/cay_non0")):
    p.dan(c.h_(k), x, y)
p.dan(c.h_("n/nha_minh1.0"), 74, 214)
way = (np.abs(XX - 74 - 5 * np.sin((YY - 214) * 0.06)) < 9 + (YY - 214) * 0.03) & (YY >= 212)
p.fill(way, "#ecc88c"), p.fill(way & ~c.sh(way, 1, 0), "#c89858"), p.fill(way & ~c.sh(way, -1, 0), "#c89858")
import dat_cuoc

for x0, name in ((4, "ca_chua"), (100, "bap_cai")):  # two beds
    for j in range(4):
        for i in range(4 if x0 < 50 else 4):
            m = (j > 0) + 2 * (i < 3) + 4 * (j < 3) + 8 * (i > 0)
            q = dat_cuoc.DAT[f"c/datuot{(i * 5 + j * 3) % 3}.{int(m)}"]
            p.dan(q, x0 + 8 + i * 16 - (6 if x0 < 50 else 6), 262 + j * 16 - 4)
    for j in range(4):
        for i in range(4):
            k = next(k for k in (f"c/{name}.4", f"c/{name}.3") if k in c._at)
            p.dan(c.h_(k), x0 + 8 + i * 16 - 6, 259 + j * 16 - 4)
p.dan(c.h_("v/hom_thu"), 122, 224) if "v/hom_thu" in c._at else None
for q, x, y in ((c.toi_(0), 62, 240), (c.nguoi_("man", 0), 90, 238), (c.h_("a/cho.vang.xuong0"), 40, 238)):
    p.fill(np.hypot((XX - x) / 11, (YY - y) / 3) < 1, "#4c7c34", 0.4)
    p.dan(q, x, y)
a = np.clip(p.a, 0, 255).astype(np.uint8)


def word(s, y):
    m = np.repeat(np.repeat(pixfont.bitmap(s), 3, 0), 3, 1)
    x = (W - m.shape[1]) // 2
    z = np.zeros((H, W), np.uint8)
    z[y : y + m.shape[0], x : x + m.shape[1]] = m
    e = cv2.dilate(z, cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (7, 7)))
    e |= np.roll(e, 2, 0)
    a[e > 0] = C("#205c38")
    a[z > 0] = C("#fffbe8")


word("Làng", 14), word("Heo May", 50)
Image.fromarray(a).save("../app/side.bmp")
print("side.bmp", a.shape)
