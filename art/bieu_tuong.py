"""The program's icon, 32x32 enlarged: the farmhouse on its hill at sunrise. Writes assets/bieu_tuong.png, cmd/heomay/heomay.ico and app/heomay.icns."""

import json
import math
import numpy as np
from PIL import Image, ImageDraw

N = 32
sheet, at = Image.open("../assets/hinh.png").convert("RGBA"), json.load(open("../assets/hinh.json"))


def spr(n):
    x, y, w, h = at[n]
    return sheet.crop((x, y, x + w, y + h))


def rgb(h):
    return tuple(int(h[i : i + 2], 16) for i in (1, 3, 5))


a = np.zeros((N, N, 4), np.uint8)
sky = ["#58b4f0", "#74c4f6", "#94d6fa", "#b8e6fc", "#e4f4ec", "#fff0c0"]
for y in range(N):
    a[y] = (*rgb(sky[min(5, y * 6 // 20)]), 255)
yy, xx = np.mgrid[0:N, 0:N]
a[(xx - 24) ** 2 + (yy - 8) ** 2 < 17] = (*rgb("#fff4a8"), 255)
a[(xx - 24) ** 2 + (yy - 8) ** 2 < 9] = (*rgb("#ffd24d"), 255)
for x in range(N):
    h = int(17 + 2.4 * math.sin(x * 0.21 + 0.6))
    a[h:, x] = (*rgb("#8fd860"), 255)
    a[h, x] = (*rgb("#c8f08c"), 255)
    g = int(23 + 1.6 * math.sin(x * 0.27 + 2))
    a[g:, x] = (*rgb("#58b04c"), 255)
    a[g, x] = (*rgb("#7cc85c"), 255)
for k in range(4):  # furrows
    a[26 + k * 2 - (k > 1), 3 + k : 29 - k : 1] = (*rgb("#b57442" if k % 2 else "#8a5236"), 255)
im = Image.fromarray(a)
house = spr("u/n_nha")
im.alpha_composite(house.resize((house.width, house.height)), ((N - house.width) // 2 - 2, 24 - house.height + 1))

# Macs want the picture in a smooth rounded square with air round it.
big, mask = Image.new("RGBA", (1024, 1024)), Image.new("L", (1024, 1024))
pen = ImageDraw.Draw(big)
pen.rounded_rectangle((100, 100, 923, 923), 185, fill=rgb("#1f5a3c"))
ImageDraw.Draw(mask).rounded_rectangle((122, 122, 901, 901), 163, fill=255)
big.paste(im.resize((832, 832), 0), (96, 96), mask.crop((96, 96, 928, 928)))
big.save("../app/heomay.icns")

a = np.array(im)
d = np.minimum(np.minimum(xx, N - 1 - xx), np.minimum(yy, N - 1 - yy))
c = np.minimum(xx, N - 1 - xx) + np.minimum(yy, N - 1 - yy)
a[(d == 0) | (c <= 4)] = (*rgb("#1f5a3c"), 255)
a[c < 4] = 0
im = Image.fromarray(a)
im.resize((256, 256), 0).save("../assets/bieu_tuong.png")
im.resize((256, 256), 0).save(
    "../cmd/heomay/heomay.ico", sizes=[(256, 256), (128, 128), (64, 64), (48, 48), (32, 32), (16, 16)]
)
