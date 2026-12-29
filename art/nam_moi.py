"""What a year leaves on the ground: puddles, cracks, wild flowers, frost, dry tufts; and the caterpillars of a bad one."""

import numpy as np

from ve_dat import C, rng


def trong(w, h):
    return np.zeros((h, w, 4), np.uint8)


def cham(a, x, y, c, al=255):
    if 0 <= x < a.shape[1] and 0 <= y < a.shape[0]:
        a[y, x] = (*C(c), al)


def vung(w, h, v):
    """A puddle: a dark rim of wet earth, the sky in it, two streaks of light."""
    a, g = trong(w, h), rng(500 + v)
    yy, xx = np.mgrid[0:h, 0:w]
    th = np.arctan2((yy - h / 2 + 0.5) / h, (xx - w / 2 + 0.5) / w)
    k = g.random(3) * 6
    r = np.hypot((xx - w / 2 + 0.5) / (w / 2), (yy - h / 2 + 0.5) / (h / 2)) + 0.07 * np.sin(2 * th + k[0]) + 0.06 * np.sin(3 * th + k[1])
    a[r < 0.97] = (*C("#6c4a34"), 96)
    a[r < 0.84] = (*C("#4f86b4"), 236)
    a[r < 0.74] = (*C("#79b8dc"), 240)
    a[(r < 0.70) & (yy > h * 0.46)] = (*C("#94cce8"), 240)
    for x0, y0, n in ((w * 0.30, h * 0.34, w * 0.26), (w * 0.52, h * 0.62, w * 0.18)):
        for i in range(int(n)):
            if r[int(y0), int(x0) + i] < 0.72:
                cham(a, int(x0) + i, int(y0), "#e4f6ff")
    return a


def nut(w, h, v):
    """Cracks in dry ground: a few lines that branch, light on their lower side."""
    a, g = trong(w, h), rng(620 + v)
    for _ in range(2 + v % 2):
        x, y = w / 2 + g.integers(-3, 4), h / 2 + g.integers(-1, 2)
        d = g.random() * 6.28
        for i in range(int(w * 0.55)):
            cham(a, int(x), int(y) + 1, "#fff0c4", 90)
            cham(a, int(x), int(y), "#7a5030", 210)
            d += (g.random() - 0.5) * 1.1
            x, y = x + np.cos(d), y + np.sin(d) * 0.6
            if i == 4:
                X, Y, D = x, y, d + 1.2
                for _ in range(5):
                    cham(a, int(X), int(Y), "#8a6040", 190)
                    X, Y = X + np.cos(D), Y + np.sin(D) * 0.6
    return a


HOA = [("#ffffff", "#ffd84c"), ("#ffe04c", "#f09828"), ("#ff9cc0", "#fff0a0"), ("#c49cf4", "#fff4b0"), ("#ff7060", "#ffe070"), ("#88b8fc", "#ffffff"), ("#fff4b8", "#f4b040"), ("#f4b0f0", "#ffffff")]


def hoa_dai(v):
    """Two or three small flowers on their stalks."""
    a, g = trong(11, 11), rng(700 + v)
    p, m = HOA[v]
    for i, (x, y) in enumerate(((3, 4), (8, 2), (6, 7))[: 2 + v % 2]):
        y += int(g.integers(0, 2))
        for j in range(y + 1, min(11, y + 4 + i % 2)):
            cham(a, x, j, "#3c8c40")
        for dx, dy in ((0, -1), (-1, 0), (1, 0), (0, 1)):
            cham(a, x + dx, y + dy, p)
        cham(a, x, y, m)
        cham(a, x + 1, y + 1, "#2c5c30", 90)
    return a


def suong_muoi(v):
    """White rime on the blades of grass."""
    a, g = trong(16, 12), rng(740 + v)
    for _ in range(26):
        x, y = int(g.integers(0, 16)), int(g.integers(1, 12))
        cham(a, x, y, "#ffffff", 215)
        cham(a, x, y - 1, "#e6f4ff", 160)
    return a


def co_kho(v):
    """A tuft that has gone yellow."""
    a, g = trong(11, 8), rng(770 + v)
    for i in range(6):
        x, n = 1 + i * 2 - i % 2, 3 + int(g.integers(0, 4))
        for j in range(n):
            cham(a, x + (j > 2) * (1 if i > 2 else -1), 7 - j, "#e8c464" if j > 1 else "#b8883c")
    return a


def sau(t):
    """A green caterpillar that hunches its back in the second picture."""
    a = trong(12, 8)
    xs = [1, 3, 5, 7, 9]
    up = [0, 0, 0, 0, 0] if t == 0 else [0, 2, 3, 2, 0]
    for i, x in enumerate(xs):
        x += 0 if t == 0 else [1, 1, 0, -1, -1][i]
        y = 5 - up[i]
        for dx in range(-1, 2):
            for dy in range(-1, 2):
                if abs(dx) + abs(dy) < 2 and a[min(7, y + dy), min(11, x + dx), 3] == 0:
                    cham(a, x + dx, y + dy, "#245c2c")
        for dx in (0, 1):
            cham(a, x + dx, y, "#8cdc4c" if i % 2 else "#64bc3c")
            cham(a, x + dx, y - 1, "#c4f47c" if i % 2 else "#a0e45c")
    x = 10 if t == 0 else 9
    cham(a, x, 5, "#f8b04c")
    cham(a, x, 4, "#e08830")
    cham(a, x + 1, 5, "#3c2418")
    return a


NAM = {}
for i_, (w_, h_) in enumerate(((22, 10), (30, 13), (15, 8), (26, 11))):
    NAM[f"v/vung{i_}"] = vung(w_, h_, i_)
for i_, (w_, h_) in enumerate(((22, 13), (18, 11), (26, 14), (15, 10))):
    NAM[f"v/nut{i_}"] = nut(w_, h_, i_)
for i_ in range(8):
    NAM[f"v/hoa_dai{i_}"] = hoa_dai(i_)
for i_ in range(3):
    NAM[f"v/suong_muoi{i_}"] = suong_muoi(i_)
    NAM[f"v/co_kho{i_}"] = co_kho(i_)
NAM["c/sau0"], NAM["c/sau1"] = sau(0), sau(1)
if __name__ == "__main__":
    from PIL import Image

    o = np.zeros((120, 260, 3), np.uint8)
    o[:60], o[60:] = C("#8cd850"), C("#f0c880")
    for row in range(2):
        x, y = 4, 4 + row * 60
        for n, a in NAM.items():
            h, w = a.shape[:2]
            if x + w > 256:
                x, y = 4, y + 18
            t = o[y : y + h, x : x + w]
            al = a[..., 3:] / 255
            t[:] = t * (1 - al) + a[..., :3] * al
            x += w + 4
    Image.fromarray(o).resize((1040, 480), 0).save("/tmp/nam_moi.png")
