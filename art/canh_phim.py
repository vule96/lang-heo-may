"""Painted stills for the scenes: one fills the screen, the camera glides over it, the story is told under it
(internal/scene/film.go). canh_phim.py [name ...] -> assets/phim/<name>.<i>.png (360 x 200), phim.json, and a sheet of all
of them in /tmp/phim.png. A still may move: it is painted several times, p.t = which time, p.q = the same as an angle."""

import json
import os
import sys

from PIL import Image

from bo_nha import *

W, H = 360, 200
_at = json.load(open("../assets/hinh.json"))
_im = np.array(Image.open("../assets/hinh.png").convert("RGBA"))
_ng = json.load(open("../assets/nguoi.json"))
_nim = np.array(Image.open("../assets/nguoi.png").convert("RGBA"))
_me = np.array(Image.open("../assets/nguoi_choi.png").convert("RGBA"))
YY, XX = np.mgrid[0:H, 0:W].astype(float)
BAY = np.tile(BAYER, (H // 4 + 1, W // 4 + 1))[:H, :W]
CANH = {}


def ve(n=1, v=8, chop=False):
    """A still of n pictures, each for v frames; chop: one more, lit by lightning (p.no), which comes now and then."""

    def g(f):
        CANH[f.__name__.rstrip("_")] = (f, n, v, chop)
        return f

    return g


def h_(n, mua=0):
    """A sprite of the game; mua: how it looks in that season."""
    x, y, w, h = _at[next(k for k in (f"{n}.{mua}", n, f"{n}.0") if k in _at)]
    return _im[y : y + h, x : x + w].copy()


def nguoi_(id, huong=0, f=0, lat=False):
    i = _ng["ds"].index(id)
    x, y = (i % _ng["cot"] * 12 + huong * 4 + f) * 30, i // _ng["cot"] * 42
    a = _nim[y : y + 42, x : x + 30].copy()
    return a[:, ::-1] if lat else a


def toi_(huong=0, f=0, net=0, tran=0, lat=False):
    a = _me[(tran * 15 + net) * 42 : (tran * 15 + net) * 42 + 42, (huong * 9 + f) * 30 : (huong * 9 + f) * 30 + 30].copy()
    return a[:, ::-1] if lat else a


class Tranh:
    def __init__(s, seed=1, t=0, n=1, no=False):
        s.a = np.zeros((H, W, 3), float)
        s.r = rng(seed)
        s.seed, s.t, s.q, s.no = seed, t, t * 2 * math.pi / n, no

    def fill(s, m, c, k=1.0):
        s.a[m] = s.a[m] * (1 - k) + np.array(C(c)) * k

    def troi(s, cols, y0=0, y1=H):
        """Sky: bands of colour running into each other as a dither."""
        n = len(cols) - 1
        t = np.clip((YY - y0) / max(1, y1 - y0), 0, 0.999) * n + (BAY - 0.5) * 0.9
        i = np.clip(np.round(t), 0, n).astype(int)
        for k, c in enumerate(cols):
            s.a[i == k] = C(c)

    def sao(s, n=120, y1=120, c=("#ffffff", "#c8d8ff", "#fff0c0")):
        for _ in range(n):
            x, y = int(s.r.integers(W)), int(s.r.integers(y1))
            k = c[int(s.r.integers(len(c)))]
            s.a[y, x] = C(k)
            if s.r.random() < 0.12:
                for i, j in ((1, 0), (-1, 0), (0, 1), (0, -1)):
                    if 0 <= y + j < H and 0 <= x + i < W:
                        s.a[y + j, x + i] = s.a[y + j, x + i] * 0.4 + np.array(C(k)) * 0.6

    def trang(s, x, y, r, c="#fff4cc", quang="#8fa4e0", tham=True):
        d = np.hypot(XX - x, YY - y)
        for i, k in ((r * 2.8, 0.10), (r * 2.1, 0.13), (r * 1.5, 0.18)):
            s.fill((d < i) & (d >= r), quang, k)
        s.fill(d <= r, c)
        if tham:
            for dx, dy, q in ((-0.3, -0.2, 0.24), (0.32, 0.1, 0.17), (-0.05, 0.42, 0.2), (0.3, -0.42, 0.11)):
                s.fill((np.hypot(XX - x - dx * r, YY - y - dy * r) <= q * r), tone_k(c, -0.12))
        s.fill((d <= r) & (np.hypot(XX - x + r * 0.18, YY - y + r * 0.14) > r * 0.98), tone_k(c, -0.10))

    def may_(s, seed, y0, y1, cols, lon=46, nguong=0.5, keo=2.6):
        """Clouds: heaps of noise drawn out sideways, light above and dark below."""
        n = noise(H, int(W / keo) + 2, lon / keo, seed, 3)
        n = cv2.resize(n.astype(np.float32), (W, H), interpolation=cv2.INTER_CUBIC)
        e = np.clip(1 - np.abs((YY - (y0 + y1) / 2) / ((y1 - y0) / 2)), 0, 1) ** 0.6
        v = n * 0.72 + e * 0.42 + (BAY - 0.5) * 0.06
        k = len(cols)
        for i, c in enumerate(cols):
            s.fill((v > nguong + 0.42 + i * 0.055) & (YY >= y0) & (YY < y1), c)
        m = (v > nguong + 0.42) & (YY >= y0) & (YY < y1)
        rim = m & ~sh(m, 0, 1)
        s.fill(rim, tone_k(cols[-1], 0.25))
        return m

    def doi(s, y, c, bien=14, buoc=0.02, seed=1, hat=None):
        """A line of hills; returns its mask and how high it stands at x."""
        r = rng(seed)
        ph = r.random(4) * 6.28
        l = y + bien * (0.55 * np.sin(XX[0] * buoc + ph[0]) + 0.28 * np.sin(XX[0] * buoc * 2.3 + ph[1]) + 0.12 * np.sin(XX[0] * buoc * 6.1 + ph[2]))
        m = YY >= l[None]
        s.fill(m, c)
        s.fill(m & (YY < l[None] + 2), tone_k(c, 0.18))
        if hat:
            for x in range(0, W, 3):
                hh = int(r.integers(2, 8))
                q = np.abs(XX - x) <= np.clip((YY - l[x] + hh) * 0.55, 0, 4)
                s.fill(q & (YY > l[x] - hh) & (YY < l[x] + 3), hat)
        return m, l

    def dan(s, q, x, y, k=1.0, toi=None, m=0.0, den=None):
        """A sprite with the middle of its foot at x, y; toi, m: mixed with a colour; den: only its shape."""
        h, w = q.shape[:2]
        x0, y0 = int(x - w // 2), int(y - h)
        for j in range(h):
            Y = y0 + j
            if not 0 <= Y < H:
                continue
            for i in range(w):
                X = x0 + i
                al = q[j, i, 3] / 255 * k
                if al and 0 <= X < W:
                    c = np.array(C(den), float) if den else q[j, i, :3].astype(float)
                    if toi:
                        c = c * (1 - m) + np.array(C(toi)) * m
                    s.a[Y, X] = s.a[Y, X] * (1 - al) + c * al

    def mua(s, n, nghieng=0.35, dai=(9, 20), c="#bcd4f4", k=0.55):
        r = rng(s.seed * 31 + s.t)
        for _ in range(n):
            x, y, l = r.integers(-40, W + 40), r.integers(-20, H), int(r.integers(*dai))
            for q in range(l):
                X, Y = int(x - q * nghieng), int(y + q)
                if 0 <= X < W and 0 <= Y < H:
                    s.a[Y, X] = s.a[Y, X] * (1 - k) + np.array(C(c)) * k

    def chop(s, x, y, y1, seed=3, c="#fffbe0", quang="#b8b0ff"):
        """A flash of lightning."""
        r = rng(seed)
        pts = [(x, y)]
        while pts[-1][1] < y1:
            pts.append((pts[-1][0] + r.integers(-11, 11), pts[-1][1] + r.integers(7, 15)))
        for w, col, k in ((9, quang, 0.22), (5, quang, 0.45), (2, c, 1.0)):
            m = np.zeros((H, W), np.uint8)
            for p, q in zip(pts, pts[1:]):
                cv2.line(m, (int(p[0]), int(p[1])), (int(q[0]), int(q[1])), 1, w)
            for i in (2, 4):
                if i < len(pts):
                    p = pts[i]
                    cv2.line(m, (int(p[0]), int(p[1])), (int(p[0] + (18 if i == 2 else -16)), int(p[1] + 20)), 1, max(1, w - 2))
            s.fill(m > 0, col, k)

    def sang_(s, x, y, r, c, k=0.6, bac=5):
        """A glow in steps."""
        d = np.hypot(XX - x, YY - y) / r + (BAY - 0.5) * 0.14
        for i in range(bac):
            s.fill(d < 1 - i / bac, c, k / bac)

    def mo_(s, k=0.35, c="#0c0818"):
        """Darker towards the corners."""
        d = np.hypot((XX - W / 2) / (W / 2), (YY - H / 2) / (H / 2)) + (BAY - 0.5) * 0.12
        for i, t in enumerate((0.95, 1.08, 1.2)):
            s.fill(d > t, c, k * 0.5)

    def gach(s, m, c):
        s.fill(m, c)


def lech(a, k):
    """A sprite bent by the wind: rows shifted the more the higher they are."""
    h, w = a.shape[:2]
    e = int(abs(k)) + 1
    o = np.zeros((h, w + 2 * e, 4), np.uint8)
    for j in range(h):
        d = int(round(k * ((h - j) / h) ** 1.6))
        o[j, e + d : e + d + w] = a[j]
    return o


def co_truoc(p, y, cols, seed=5, cao=(7, 20), n=150, nghieng=0.0):
    """Blades of grass before the lens: one row stands before the other down to the edge, so that nothing is left bare."""
    r = rng(seed)
    p.fill(YY >= y + 6, cols[0])
    for k, y0 in enumerate(range(y, H + cao[0], 6)):
        for _ in range(n if k == 0 else n * 2 // 3):
            x, h, c = int(r.integers(-4, W + 4)), int(r.integers(*cao)), cols[int(r.integers(len(cols)))]
            h = h if k == 0 else max(4, h * 2 // 3)
            l = r.uniform(-0.5, 0.5) + nghieng
            for q in range(h + 7):
                X, Y = int(x + l * max(0, h - q) ** 1.35 * 0.35), int(y0 - h + q)
                if 0 <= X < W and 0 <= Y < H:
                    p.a[Y, X] = C(c)
                    if q > h * 0.4 and X + 1 < W:
                        p.a[Y, X + 1] = C(c)


DEM = ("#0c1238", "#141c4c", "#1e2a64", "#2c3c7c", "#40508c")


# ------------------------------------------------------------------ weather
@ve(3, 5, True)
def bao(p):
    p.troi(("#151a38", "#20284c", "#303a60", "#465070", "#5c6478"), 0, 150)
    p.may_(3, -30, 90, ("#1a1e3c", "#262c50", "#363e64", "#4a5278"), 60, 0.36, 3.4)
    p.may_(8, 20, 120, ("#20264a", "#2e365c", "#424a70"), 40, 0.50, 4)
    if p.no:
        p.a = np.clip(p.a * 1.5 + 34, 0, 255)
        p.chop(262, -4, 112, 4)
    p.doi(132, "#1c2c3c", 12, 0.022, 3, "#16242e")
    p.doi(150, "#24403c", 6, 0.03, 6)
    p.dan(h_("n/nha_minh1.0"), 128, 172, toi="#1a2444", m=0.22 if p.no else 0.46)
    p.sang_(118, 154, 26, "#ffb84c", 0.5), p.sang_(150, 154, 22, "#ffb84c", 0.4)
    for x, y, n, k in ((36, 176, "v/cay_dam0", 24), (214, 178, "v/cay_xanh0", 26), (300, 182, "v/cay_dam1", 30), (262, 168, "v/cay_non0", 22)):
        p.dan(lech(h_(n), k + 3 * math.sin(p.q + x)), x, y, toi="#16203c", m=0.30 if p.no else 0.52)
    p.fill(YY > 176, "#16282c"), co_truoc(p, 178, ("#122428", "#1c3834", "#28483c"), 4, (8, 22), 210, 1.2)
    r = rng(5 + p.t)
    for _ in range(46):  # what the wind carries
        x, y, c = int(r.integers(W)), int(r.integers(20, 170)), ("#6c8c4c", "#a8783c", "#c8b080", "#4c6c44")[int(r.integers(4))]
        for i in range(4):
            if x + i < W:
                p.a[y + (i // 2), x + i] = C(c)
    for x, y in ((186, 88), (204, 74), (232, 96)):
        p.dan(h_("v/rao"), x, y, toi="#16203c", m=0.35)
    p.mua(520, 1.5, (12, 26), "#a8bce8", 0.5), p.mo_()


@ve(2, 26)
def han(p):
    p.troi(("#f8c04c", "#fcd468", "#ffe48c", "#fff0b4", "#ffe8a0"), 0, 120)
    for r_, k in ((74, 0.16), (54, 0.22), (40, 0.32)):
        p.sang_(250, 44, r_ + p.t * 5, "#fff8d0", k)
    p.trang(250, 44, 24, "#ffffff", "#ffe890", False)
    p.doi(98, "#d8b068", 12, 0.02, 2), p.doi(108, "#c89850", 7, 0.03, 5)
    p.dan(h_("v/gieng", 2), 76, 132, toi="#f0b050", m=0.22)
    for x, n in ((22, "v/cay_dam0"), (330, "v/cay_non1"), (150, "v/cay_non0")):
        p.dan(h_(n, 2), x, 122, toi="#d8a050", m=0.34)
    g = YY >= 124
    p.fill(g, "#c08c50")
    pts, r = [], rng(9)
    for j in range(7):
        y = 128 + j * j * 1.9 + j * 4
        s_ = 15 + j * 9
        for i in range(-1, int(W / s_) + 2):
            pts.append((i * s_ + r.uniform(-0.3, 0.3) * s_ + (j % 2) * s_ / 2, y + r.uniform(-0.25, 0.25) * s_ * 0.45, s_))
    P = np.array(pts)
    d = ((XX[..., None] - P[:, 0]) ** 2 + ((YY[..., None] - P[:, 1]) * 2.1) ** 2) / P[:, 2] ** 2
    o = np.sort(d, -1)
    who = d.argmin(-1)
    tone = rng(3).random(len(pts))
    for k, c in ((0.33, "#cc9858"), (0.66, "#d8a868")):
        p.fill(g & (tone[who] > k), c)
    e = np.sqrt(o[..., 1]) - np.sqrt(o[..., 0])
    p.fill(g & (e < 0.13), "#8c5830"), p.fill(g & (e < 0.075), "#5c3420")
    p.fill(g & (e >= 0.13) & (sh(e < 0.13, 0, 1)), "#f0c888")
    for x in (120, 168, 214, 268, 312):  # what is left of the rows
        y = 150 + (x % 7) * 3
        for i in range(17):
            X = int(x + math.sin(i / 5) * 5 + i * 0.3)
            p.a[y - i + 4, X] = C("#8c7030")
        for l in ((-7, -4), (8, -7), (-5, -11), (10, -2)):
            for q in range(8):
                p.a[min(H - 1, int(y + 2 + l[1] + q * q * 0.12)), int(x + l[0] * q / 8 + 2)] = C(("#a88838", "#8c7030")[q % 2])
    p.mo_(0.12, "#8c4c1c")


@ve(6, 7)
def lu(p):
    p.troi(("#4c5870", "#5c6c84", "#74849c", "#8c9cac"), 0, 90)
    p.may_(5, -20, 70, ("#3c485f", "#4c5a74", "#627088"), 56, 0.40, 3)
    p.doi(84, "#3c5c54", 10, 0.022, 4, "#34504a")
    p.fill(YY >= 98, "#4c7048"), p.fill(YY >= 98, "#4c7048")
    top, bot = 112 + 5 * np.sin(XX * 0.03) + 2 * np.sin(XX * 0.11), 190 + 4 * np.sin(XX * 0.04 + 2)
    m = (YY >= top) & (YY < bot)
    p.fill(m, "#8c6440")
    n = noise(H, W // 3 + 2, 9, 4, 3)
    n = cv2.resize(n.astype(np.float32), (W, H), interpolation=cv2.INTER_LINEAR)
    v = n * 0.62 + 0.16 + 0.13 * np.sin((YY - 112) * 0.5 + XX * 0.05 - p.q) + 0.15 * np.sin(XX * 0.13 - (YY - 112) * 0.21 - p.q * 2 + n * 5) + (BAY - 0.5) * 0.1
    p.fill(m & (v > 0.62), "#a47c50"), p.fill(m & (v > 0.76), "#c8a478"), p.fill(m & (v > 0.88), "#f4e4c8"), p.fill(m & (v < 0.30), "#6c4830")
    p.fill((YY >= top - 2) & (YY < top + 1), "#f4e4c8")
    G = ("#e0a468", "#b87c48", "#8c5834", "#4c2c20")
    for x0, x1, dy in ((-10, 112, 0), (252, 372, 0)):  # what still stands of the bridge
        for x in range(x0, x1, 9):
            t = (x - x0) / (x1 - x0) if x0 < 0 else (x1 - x) / (x1 - x0)
            y = 116 + (max(0, t - 0.72) * 60 if x0 < 0 else max(0, t - 0.72) * 60)
            for q, c in ((0, G[3]), (1, G[0]), (2, G[1]), (24, G[2]), (30, G[3])):
                p.fill((XX >= x) & (XX < x + 8) & (YY >= y + q) & (YY < y + 32), c)
            p.fill((XX >= x) & (XX < x + 1) & (YY >= y) & (YY < y + 32), G[3])
        for x in range(x0 + 6, x1, 30):
            p.fill((XX >= x) & (XX < x + 5) & (YY >= 92) & (YY < 122), G[3]), p.fill((XX >= x + 1) & (XX < x + 4) & (YY >= 93) & (YY < 121), G[1])
    r = rng(6)
    for i in range(9):  # planks on their way to the sea
        x, y, an, l = r.integers(110, 262), r.integers(122, 176) + int(round(2 * math.sin(p.q + i))), r.uniform(-0.9, 0.9), int(r.integers(12, 26))
        q = np.zeros((H, W), np.uint8)
        cv2.line(q, (int(x), int(y)), (int(x + l * math.cos(an)), int(y + l * math.sin(an))), 1, 6)
        p.fill(q > 0, G[3])
        q[:] = 0
        cv2.line(q, (int(x), int(y)), (int(x + l * math.cos(an)), int(y + l * math.sin(an))), 1, 4)
        p.fill(q > 0, G[i % 2]), p.fill((q > 0) & ~sh(q > 0, 0, 1), "#f8d8a0")
        p.fill((np.hypot(XX - x, (YY - y - 5) * 2.2) < 11) & (v > 0.5) & m, "#f8ecd8")
    co_truoc(p, 188, ("#2c4c34", "#3c6440", "#4c7c48"), 8, (6, 17), 170, 0.4)
    p.mua(420, 0.5, (8, 19), "#dce8f8", 0.45), p.mo_()


@ve(4, 13)
def suong_muoi(p):
    p.troi(DEM, 0, 130), p.sao(150, 100), p.trang(292, 40, 19)
    p.doi(112, "#26386c", 9, 0.024, 4, "#1e2e5c"), p.doi(124, "#2c4470", 5, 0.03, 8)
    p.fill(YY >= 128, "#38508c")
    for j in range(5):  # rows running to the viewer, white with frost
        for i in range(-6, 7):
            for t in np.linspace(0, 1, 60):
                y = 130 + 74 * t**1.5
                x = 180 + (i + 0.0) * (13 + 58 * t**1.5)
                w = 1 + 7 * t
                if j == 0:
                    p.fill((np.abs(XX - x) < w) & (np.abs(YY - y) < 1 + t * 2), ("#5c78b4", "#9cb8e4")[int(t * 60) % 3 > 0])
    p.fill((YY >= 128) & (YY < 134), "#8ca8d8", 0.5)
    L = ("#dcecff", "#a0c0ec", "#6890cc", "#38588c")
    for cx, cy, a, l in ((66, 206, -0.55, 104), (128, 214, 0.18, 92), (18, 200, -0.1, 70)):  # leaves close by
        for t in np.linspace(0, 1, 90):
            x, y = cx + math.sin(a + t * 0.7) * l * t, cy - math.cos(a + t * 0.7) * l * t
            w = 15 * math.sin(math.pi * min(1, t * 0.92 + 0.06)) ** 0.8
            nx, ny = math.cos(a + t * 0.7), math.sin(a + t * 0.7)
            for q in np.arange(-w, w, 0.6):
                X, Y = int(x + nx * q), int(y + ny * q)
                if 0 <= X < W and 0 <= Y < H:
                    k = abs(q) / max(1, w)
                    p.a[Y, X] = C(L[0] if k > 0.86 else L[3] if abs(q) < 0.8 else L[1] if (int(t * 60) + int(q)) % 5 == 0 else L[2])
    r = rng(12)
    for _ in range(70):  # crystals
        x, y, s_ = int(r.integers(0, 190)), int(r.integers(84, 196)), int(r.integers(1, 4))
        if sum(p.a[y, x]) > 300 and r.integers(4) != p.t:
            for q in range(-s_, s_ + 1):
                for X, Y in ((x + q, y), (x, y + q)):
                    if 0 <= X < W and 0 <= Y < H:
                        p.a[Y, X] = C("#ffffff")
    p.mo_()


@ve(4, 4)
def mua_da(p):
    p.troi(("#5c7470", "#6c8880", "#88a094", "#a4b4a0"), 0, 120)
    p.may_(6, -30, 86, ("#4c605f", "#5e7470", "#768c84", "#94a498"), 52, 0.40, 3)
    p.doi(110, "#4c7058", 9, 0.02, 5, "#44644e")
    p.dan(h_("n/chuong_bo"), 292, 138, toi="#5c7870", m=0.34)
    p.fill(YY >= 126, "#7c5c40"), p.fill((YY >= 126) & ((YY.astype(int) - 126) // 9 % 2 == 0), "#8c6a48")
    B = ("#d8f4a0", "#94cc60", "#5c9c48", "#346434", "#1c3c28")
    for x, y, s_ in ((40, 176, 1.0), (112, 190, 1.25), (206, 182, 1.1), (300, 192, 1.35), (158, 152, 0.7), (252, 150, 0.7), (74, 148, 0.65), (330, 150, 0.7)):
        for k, (dx, dy, r_) in enumerate(((-20, 2, 17), (20, 2, 17), (-11, -10, 17), (12, -10, 17), (0, 4, 19), (0, -5, 15))):
            d = np.hypot((XX - x - dx * s_) / 1.15, YY - y - dy * s_) / (r_ * s_)
            p.fill(d <= 1.08, B[4]), p.fill(d <= 0.98, B[2 if k < 4 else 1]), p.fill((d <= 0.98) & (YY < y + dy * s_ - r_ * s_ * 0.45), B[0])
            p.fill((d <= 0.9) & (np.abs(XX - x - dx * s_ - (YY - y - dy * s_) * 0.15 * np.sign(dx)) < 0.8), B[0])
        r = rng(int(x))
        for _ in range(int(5 * s_)):  # torn
            u, v = x + r.uniform(-22, 22) * s_, y + r.uniform(-14, 8) * s_
            p.fill(np.hypot(XX - u, YY - v) < r.uniform(1.6, 3.6) * s_, B[4])
    r = rng(8)
    for i in range(90):
        x, y, q = int(r.integers(W)), int(r.integers(-10, H)), r.choice((2, 2, 3, 4, 5))
        x, y = int(x + p.t * 17) % W, (y + 10 + p.t * 57) % (H + 20) - 10
        for l in range(int(q * 5)):
            X, Y = int(x + l * 0.32), int(y - l - q)
            if 0 <= X < W and 0 <= Y < H:
                p.a[Y, X] = p.a[Y, X] * 0.55 + np.array(C("#ffffff")) * 0.45
        d = np.hypot(XX - x, YY - y)
        p.fill(d <= q + 0.6, "#7c98b4"), p.fill(d <= q - 0.2, "#dcecfa"), p.fill(np.hypot(XX - x + q * 0.3, YY - y + q * 0.3) <= q * 0.45, "#ffffff")
    p.mo_(0.2)


@ve(6, 7)
def sao_bang(p):
    p.troi(("#080c2c", "#101844", "#1a2860", "#2c4080", "#4c5c98", "#7c78a8"), 0, 150)
    n = noise(H, W, 50, 7, 3)
    band = np.exp(-(((YY - 70 + XX * 0.18) / 34) ** 2)) * (0.55 + n * 0.7) + (BAY - 0.5) * 0.12
    p.fill((band > 0.52) & (YY < 140), "#3c4c94", 0.6), p.fill((band > 0.72) & (YY < 140), "#6c74b8", 0.55), p.fill((band > 0.90) & (YY < 140), "#a8a0d8", 0.5)
    p.sao(330, 140)
    r = rng(14)
    for i, (x, y, l) in enumerate(((60, 30, 84), (150, 16, 60), (240, 44, 100), (320, 14, 66), (196, 80, 48), (104, 84, 40), (300, 92, 54), (28, 70, 34))):
        k = (p.t + i * 5) % 6
        if k > 3:
            continue
        x, y = x + 26 - k * 26, y - 14 + k * 14
        for q in range(l):
            X, Y = x + q, int(y - q * 0.52)
            k = 1 - q / l
            for t in range(2 if k > 0.6 else 1):
                if 0 <= X < W and 0 <= Y + t < H:
                    p.a[Y + t, X] = p.a[Y + t, X] * (1 - k) + np.array(C("#fff8d8")) * k
        p.sang_(x, y, 9, "#fff4c0", 0.9, 3), p.fill(np.hypot(XX - x, YY - y) < 1.8, "#ffffff")
    for y, c, s_ in ((142, "#1c2c58", 3), (156, "#182448", 7), (172, "#101a38", 11)):  # hills of tea
        m, l = p.doi(y, c, 11, 0.016, s_)
        for k in range(1, 6):
            p.fill(m & (np.abs(YY - l[None] - k * 7) < 1.2), tone_k(c, 0.10))
    for x, q in ((164, toi_(1, 0)), (188, nguoi_("thu_", 1))):
        p.dan(q, x, 180, den="#0a1028")
    p.fill(YY > 178, "#0a1028"), co_truoc(p, 184, ("#0a1028", "#0e1632"), 9, (5, 15), 130)


@ve(1)
def cau_vong(p):
    p.troi(("#6cb8e8", "#88ccf0", "#a8dcf4", "#cceef8", "#e8f8f4"), 0, 130)
    p.may_(9, 60, 128, ("#c8dce8", "#e4f0f4", "#ffffff"), 40, 0.46, 3)
    p.may_(12, -20, 44, ("#8ca8bc", "#a8c0d0", "#c4d8e2"), 46, 0.50, 3.4)
    cols = ("#b088e0", "#6cb0f0", "#7cd884", "#fff080", "#f8b060", "#f06a6a")
    for b, (R_, k, al) in enumerate(((118, 1, 0.72), (150, -1, 0.40))):
        d = np.hypot((XX - 176) * 0.80, YY - 152) - R_
        for i in range(6):
            c = cols[i] if k > 0 else cols[5 - i]
            p.fill((d >= i * 3.4) & (d < (i + 1) * 3.4) & (YY < 140), c, al)
    p.doi(120, "#74b070", 9, 0.022, 3, "#649c64"), p.doi(134, "#6cc058", 5, 0.03, 6)
    p.fill(YY >= 142, "#62bc4c")
    p.dan(h_("n/nha_minh1.0"), 92, 168), p.dan(h_("n/chuong_bo"), 252, 166), p.dan(h_("v/cay_dam0"), 170, 160), p.dan(h_("v/cay_xanh0"), 332, 172), p.dan(h_("v/cay_non0"), 20, 170)
    for x, y, w in ((150, 184, 34), (264, 190, 44), (60, 192, 26)):  # puddles with the sky in them
        d = np.hypot((XX - x) / w, (YY - y) / 5)
        p.fill(d <= 1.06, "#3c8c44"), p.fill(d <= 0.96, "#a8dcf4"), p.fill((d <= 0.9) & (YY < y), "#e8f8ff")
        for i in range(6):
            p.fill((d <= 0.9) & (np.abs(XX - x + 14 - i * 3) < 1.4) & (YY >= y - 1), cols[5 - i], 0.6)
    p.dan(toi_(1, 0), 196, 182)
    r = rng(3)
    for _ in range(90):
        x, y = int(r.integers(W)), int(r.integers(150, H))
        p.a[y, x] = C(("#ffffff", "#b4f07c", "#e8ffd0")[int(r.integers(3))])


# ------------------------------------------------------------------ strange things
@ve(4, 6)
def sao_roi(p):
    p.troi(("#0c0c30", "#181848", "#2c2460", "#4c306c", "#7c4468", "#b86458"), 0, 150), p.sao(170, 90)
    p.sang_(236, 74, 130, "#ff8c48", 0.55, 7)
    for q in range(190):  # its tail
        t = q / 190
        x, y = 236 + q * 0.92, 74 - q * 0.52
        w = 15 * (1 - t) ** 0.8 + 1 + 2.2 * math.sin(q * 0.21 + p.q)
        d = np.abs((YY - y)) + (BAY - 0.5) * 6 * t
        m = (np.abs(XX - x) < 1.2) & (d < w)
        p.fill(m, "#ff7038" if t > 0.5 else "#ffa040", 1 - t * 0.8), p.fill(m & (d < w * 0.5), "#ffe070", 1 - t)
    d = np.hypot(XX - 232, YY - 76)
    p.fill(d < 19, "#ff8c38"), p.fill(d < 15, "#ffc850"), p.fill(np.hypot(XX - 229, YY - 78) < 10, "#fff4b8"), p.fill(np.hypot(XX - 227, YY - 80) < 5, "#ffffff")
    r = rng(5 + p.t)
    for _ in range(60):
        q = r.uniform(0, 110)
        x, y = int(236 + q * 0.92 + r.uniform(-14, 14)), int(74 - q * 0.52 + r.uniform(-16, 16))
        if 0 <= x < W and 0 <= y < H:
            p.a[y, x] = C(("#ffe080", "#ff9048", "#ffffff")[int(r.integers(3))])
    p.doi(140, "#241c44", 9, 0.02, 4, "#1c1638")
    for x, n in ((44, "n/nha_ong"), (108, "n/dinh_lang"), (196, "n/tap_hoa"), (300, "n/lo_ren")):
        p.dan(h_(n), x, 176, toi="#2c1c48", m=0.60)
    for x, n in ((8, "v/cay_dam0"), (156, "v/cay_non0"), (248, "v/cay_dam1"), (350, "v/cay_xanh0")):
        p.dan(h_(n), x, 180, toi="#241840", m=0.62)
    p.fill(YY > 176, "#1c1638"), co_truoc(p, 184, ("#140f2c", "#1c1638", "#2c1f48"), 3, (5, 14), 140)
    for y in range(120, 176):  # everything has a red edge on that side
        for x in range(1, W - 1):
            if sum(p.a[y, x]) > 90 and sum(p.a[y, x + 1]) < sum(p.a[y, x]) - 60:
                p.a[y, x] = p.a[y, x] * 0.6 + np.array(C("#ff9c60")) * 0.4


@ve(6, 11)
def ho_da(p):
    p.troi(("#4c4c84", "#7c649c", "#b87ca4", "#f0a48c", "#fcd094"), 0, 104)
    p.doi(96, "#5c5480", 9, 0.02, 3, "#4c4670"), p.doi(108, "#4c6450", 5, 0.03, 6)
    p.fill(YY >= 112, "#7c5440")
    for j in range(14):
        y = 112 + j * j * 0.5 + j * 1.6
        p.fill((YY >= y) & (YY < y + 1 + j * 0.24), "#8c6248")
    d = np.hypot((XX - 180) / 118, (YY - 158) / 34)
    n = noise(H, W, 16, 5, 2)
    e = d + (n - 0.5) * 0.12
    p.fill(e < 1.10, "#a47858"), p.fill(e < 1.0, "#4c3034"), p.fill((e < 0.9), "#3a2430"), p.fill((e < 0.72), "#2c1a2c")
    r = rng(4)
    for k in range(17):  # cracks running out from it
        an, x, y = k * 0.37 + 0.1, 180.0, 158.0
        x, y = x + math.cos(an) * 116, y + math.sin(an) * 33
        for i in range(int(r.integers(12, 40))):
            X, Y = int(x), int(y)
            if 0 <= X < W and 114 <= Y < H:
                p.a[Y, X] = C("#3a2430")
                if i < 14 and Y + 1 < H:
                    p.a[Y + 1, X] = C("#3a2430")
            an += r.uniform(-0.35, 0.35)
            x, y = x + math.cos(an) * 1.5, y + math.sin(an) * 0.8
    p.sang_(180, 146, 84 + 5 * math.sin(p.q), "#6cd4ff", 0.55, 6)
    b = Nha(74, 60)
    q = np.hypot((b.xx - 36.5) / 35, (b.yy - 32) / 27) + (noise(60, 74, 13, 9, 2) - 0.5) * 0.34
    b.put(q <= 1.04, "#120c20"), b.put(q <= 0.96, "#3c3458"), b.put((q <= 0.96) & (np.hypot((b.xx - 26) / 30, (b.yy - 20) / 22) < 0.8), "#5c5480"), b.put((q <= 0.96) & (np.hypot((b.xx - 22) / 30, (b.yy - 15) / 22) < 0.42), "#8c84b4")
    v = np.abs(np.sin(b.xx * 0.21 + np.sin(b.yy * 0.27) * 2.2)) + np.abs(np.sin(b.yy * 0.19 + b.xx * 0.05))
    b.put((q <= 0.9) & (v < 0.34), "#38a8f0"), b.put((q <= 0.9) & (v < 0.18), "#d4faff")
    p.dan(b.a, 180, 170)
    for i, (x, y0) in enumerate(((150, 126), (186, 116), (214, 130), (168, 110))):  # smoke
        for q in range(70):
            X, Y = x + 7 * math.sin(q / 11 + i * 2 + p.q), y0 - q
            p.fill(np.hypot(XX - X, (YY - Y) * 1.1) < 3 + q * 0.11, "#cfc0dc", max(0, 0.10 - q * 0.0012))
    p.dan(toi_(1, 0), 66, 188), p.dan(nguoi_("tung", 1), 40, 184), p.dan(h_("a/cho.dom.trai0"), 292, 184)
    p.mo_(0.25)


def cay_lon_(p, cai):
    """It was not there yesterday."""
    p.troi(("#5cb4ec", "#80ccf4", "#a8e0f8", "#d4f2f8"), 0, 130), p.may_(4, 10, 74, ("#d8ecf4", "#f4fafc", "#ffffff"), 42, 0.52, 3)
    tia(p, 330, 20, 300, "#fffbe0", 0.12, 10, p.t * 0.05, 130)
    p.doi(120, "#78b86c", 9, 0.022, 3, "#68a45f"), p.fill(YY >= 138, "#6cc050")
    p.dan(h_("n/nha_minh1.0", 0 if cai else 2), 58, 160), p.dan(h_("v/cay_non0", 0 if cai else 2), 338, 162)
    p.fill(YY >= 160, "#a4744c")
    for j in range(5):
        p.fill((YY >= 162 + j * 9) & (YY < 164 + j * 9), "#8c5c3c")
    x0, y0 = 214, 118
    p.fill(np.hypot((XX - x0 - 8) / 112, (YY - 184) / 9) < 1, "#6c4430", 0.6)
    if cai:
        L = ("#e8fcb8", "#b8ec84", "#7ccc60", "#48a04c", "#246838", "#143c28")
        for dx, rx, ry, dy, k in ((-66, 62, 52, 28, 3), (66, 62, 52, 28, 3), (-40, 66, 62, 14, 2), (42, 66, 62, 14, 2), (0, 72, 84, 0, 1)):
            e = np.hypot((XX - x0 - dx) / rx, (YY - y0 - dy) / ry) + 0.022 * np.sin(np.arctan2(YY - y0 - dy, XX - x0 - dx) * 13)
            p.fill(e < 1.03, L[5]), p.fill(e < 0.99, L[k]), p.fill((e < 0.99) & (np.hypot((XX - x0 - dx + rx * 0.3) / (rx * 0.8), (YY - y0 - dy + ry * 0.3) / (ry * 0.8)) < 0.86), L[k - 1]), p.fill((e > 0.93) & (e < 0.99), L[k - 1])
            u, v = (XX - x0 - dx) / rx, (YY - y0 - dy) / ry
            for a in np.linspace(-1.1, 1.1, 7):  # veins
                p.fill((e < 0.95) & (np.abs(u - a * (0.86 - v) * 0.55 * (1 - 0.3 * abs(a))) < 0.016 + 0.012 * (a == 0)), L[0] if k < 3 else L[1])
        p.fill((np.abs(XX - x0 - 4 * np.sin(YY * 0.05)) < 3) & (YY > 50) & (YY < 184), "#f4ffd8")
        for x, y in ((180, 78), (248, 96), (166, 130), (262, 140), (206, 60)):  # dew
            p.fill(np.hypot((XX - x) / 4, (YY - y) / 5) < 1, "#5cb4a0"), p.fill(np.hypot((XX - x) / 3, (YY - y) / 4) < 1, "#e4fcff"), p.fill(np.hypot(XX - x + 1, YY - y + 1) < 1.2 + p.t * 0.6, "#ffffff")
    else:
        O = ("#ffd884", "#fcb044", "#ec8428", "#c05c20", "#6c2c1c")
        for dx, rx, k in ((-76, 38, 3), (76, 38, 3), (-52, 42, 2), (52, 42, 2), (-27, 40, 1), (27, 40, 2), (0, 36, 1)):
            e = np.hypot((XX - x0 - dx) / rx, (YY - y0 - 6) / (72 - abs(dx) * 0.16))
            p.fill(e < 1.03, O[4]), p.fill(e < 0.98, O[k]), p.fill((e < 0.98) & (np.hypot((XX - x0 - dx + rx * 0.34) / (rx * 0.5), (YY - y0 + 22) / 40) < 1), O[k - 1])
        s_ = (np.abs(XX - x0 - 6 * np.sin((YY - 50) * 0.08)) < 11 - (YY - 40) * 0.06) & (YY > 30) & (YY < 60)
        p.fill(nb(nb(s_)), "#243c1c"), p.fill(s_, "#6cac44"), p.fill(s_ & (XX < x0 - 2), "#a8dc6c")
        for x, y, r_ in ((150, 178, 26), (286, 176, 24)):
            e = np.hypot((XX - x) / r_, (YY - y) / (r_ * 0.62)) + 0.08 * np.sin(np.arctan2(YY - y, XX - x) * 5)
            p.fill(e < 1.05, "#1c4c2c"), p.fill(e < 0.97, "#5cb04c"), p.fill((e < 0.97) & (YY < y - 3), "#98dc60")
    p.dan(toi_(1, 0), 104, 194), p.dan(nguoi_("buoi", 1, p.t % 2), 78, 190), p.dan(nguoi_("ve_", 1), 132, 197), p.dan(h_("a/ga.hoa.trai0"), 330, 194)
    p.mo_(0.12)


@ve(2, 40)
def cai_lon(p):
    cay_lon_(p, True)


@ve(2, 40)
def bi_lon(p):
    cay_lon_(p, False)


@ve(6, 13)
def ho_ly(p):
    p.troi(("#0a1034", "#141c4c", "#202c68", "#344480", "#54609c"), 0, 160), p.sao(130, 110), p.trang(212, 70, 46, "#fff8dc", "#8c9ce8")
    for i, (x, w) in enumerate(((22, 13), (58, 8), (318, 15), (350, 10), (284, 6), (96, 5))):  # trunks on both sides
        c = "#0c1230" if w > 9 else "#182250"
        p.fill(np.abs(XX - x - 3 * np.sin(YY * 0.03 + i)) < w - np.clip(YY - 150, -99, 0) * 0.0, c)
        for y in (20 + i * 13, 58 + i * 7):
            s_ = 1 if x < 180 else -1
            for q in range(40):
                X, Y = int(x + s_ * q * 1.2), int(y - q * 0.4 + 3 * math.sin(q / 5))
                p.fill((np.abs(XX - X) < 1.4) & (np.abs(YY - Y) < 2.6 - q * 0.05), c)
    for x, y, r_ in ((20, 10, 44), (70, -4, 34), (340, 6, 48), (296, -8, 30)):
        d = np.hypot(XX - x, YY - y) + 6 * np.sin(np.arctan2(YY - y, XX - x) * 11)
        p.fill(d < r_, "#0c1230")
    d = np.hypot((XX - 204) / 92, (YY - 196) / 46) + 0.05 * np.sin(XX * 0.13)
    p.fill(d < 1.02, "#0c1230"), p.fill(d < 0.97, "#3c4878"), p.fill((d < 0.97) & (np.hypot((XX - 186) / 70, (YY - 176) / 22) < 1), "#6474ac"), p.fill((d < 0.97) & (YY < 160 + 2 * np.sin(XX * 0.2)), "#a8b4e0")
    b = Nha(104, 96)
    w1, w2, w3, k = "#ffffff", "#dce4fc", "#a4b0e4", "#3c4888"
    def hinh(m, c):
        b.put(nb(m) & ~(b.a[..., 3] > 0), k), b.put(m, c)
    # the tail, a plume over its back
    for t in np.linspace(0, 1, 90):
        x, y = 66 + (30 + 5 * math.sin(p.q) * t) * math.sin(t * 2.5), 82 - 62 * t + 12 * math.sin(t * 3.3)
        r_ = 4 + 15 * math.sin(math.pi * min(1, t * 0.92 + 0.08)) ** 0.8
        q = np.hypot(b.xx - x, b.yy - y)
        b.put(q <= r_ + 1, k)
    for t in np.linspace(0, 1, 90):
        x, y = 66 + (30 + 5 * math.sin(p.q) * t) * math.sin(t * 2.5), 82 - 62 * t + 12 * math.sin(t * 3.3)
        r_ = 4 + 15 * math.sin(math.pi * min(1, t * 0.92 + 0.08)) ** 0.8
        q = np.hypot(b.xx - x, b.yy - y)
        b.put(q <= r_, w2 if t < 0.72 else w1), b.put((q <= r_) & (b.xx > x + r_ * 0.45), w3)
    m = np.hypot((b.xx - 50) / 21, (b.yy - 72) / 19) <= 1
    m |= (np.hypot((b.xx - 38) / 13, (b.yy - 56) / 20) <= 1)
    m |= b.o(28, 70, 6, 23) | b.o(38, 72, 6, 21) | b.o(56, 84, 12, 9)
    hinh(m, w1), b.put(m & (b.xx > 52), w2), b.put(m & (b.yy > 84) & (b.xx > 40), w2)
    h = np.hypot((b.xx - 32) / 13, (b.yy - 36) / 11) <= 1
    h |= b.da_giac((14, 40), (30, 31), (32, 46)) | b.da_giac((26, 30), (24, 12), (36, 27)) | b.da_giac((35, 28), (42, 11), (46, 32))
    hinh(h, w1), b.put(b.da_giac((28, 28), (27, 18), (33, 27)), "#f4b4c8"), b.put(b.da_giac((38, 28), (41, 18), (43, 30)), "#f4b4c8")
    b.put(h & (b.xx > 39), w2)
    b.R(26, 35, 5, 2, "#d84060"), b.R(27, 34, 3, 1, "#d84060"), b.R(14, 40, 3, 3, "#2c2c54")
    b.R(30, 47, 14, 3, "#d83c4c"), b.R(34, 50, 6, 6, "#a87820"), b.R(35, 50, 4, 5, "#ffe07c")
    p.dan(b.a, 214, 164)
    for j in range(3):
        n = noise(H, W // 4 + 1, 14, 20 + j, 2)
        n = cv2.resize(n.astype(np.float32), (W, H), interpolation=cv2.INTER_CUBIC)
        p.fill((n + (BAY - 0.5) * 0.2 > 0.52) & (YY > 150 + j * 12) & (YY < 182 + j * 10), "#8c9cd8", 0.28)
    r = rng(8)
    for _ in range(26):
        x, y, f = int(r.integers(W)), int(r.integers(60, 190)), r.uniform(0, 6.28)
        k = 0.5 + 0.5 * math.sin(p.q + f)
        p.sang_(x + 3 * math.cos(p.q + f), y + 2 * math.sin(p.q + f), 3 + 2 * k, "#d8f48c", 0.75 * k, 2)


@ve(6, 13)
def thuyen_ma(p):
    p.troi(("#0c1a2c", "#142c40", "#1f4454", "#346468", "#548484"), 0, 118), p.sao(70, 60), p.trang(78, 36, 17, "#dcf4e4", "#6cb4a8")
    p.fill(YY >= 118, "#1c4850")
    for y in range(120, H, 3):
        w = 0.4 + (y - 118) * 0.02
        m = (YY == y) & (np.sin(XX * (0.22 - (y - 118) * 0.0012) + y * 1.9 + p.q) > 0.45)
        p.fill(m, "#4c8c8c" if y % 2 else "#346c70")
    for y in range(120, H, 2):
        p.fill((YY == y) & (np.abs(XX - 78 - 5 * np.sin(y * 0.6 + p.q)) < 12 + (y - 118) * 0.1), "#a8dcc8", 0.5)
    def thuyen(cx, cy, s_, al):
        b = Nha(150, 150)
        g, g2, g3 = "#5c8c8c", "#3c6468", "#182c38"
        hull = b.da_giac((14, 104), (136, 98), (122, 128), (34, 130))
        b.put(nb(hull), g3), b.put(hull, g2), b.put(hull & (b.yy < 108), g)
        for x0, w_, t, l in ((66, 40, 14, 84), (104, 26, 34, 62), (34, 22, 40, 58)):
            b.R(x0, t - 8, 3, l + 34, g3)
            sail = b.da_giac((x0 - w_ // 2 - 4, t + l), (x0 - w_ // 2 + 6, t + 6), (x0 + w_ // 2 + 4, t), (x0 + w_ // 2 + 12, t + l - 8))
            b.put(nb(sail) & ~sail, g3), b.put(sail, "#a8d4c4")
            for k in range(1, 6):
                yy_ = t + 4 + k * l // 6
                b.put(sail & (np.abs(b.yy - yy_ + (b.xx - x0) * 0.12) < 0.9), g2)
            b.put(sail & (np.hypot(b.xx - x0 - 4, b.yy - t - l * 0.6) < 5), g3), b.put(sail & (np.hypot(b.xx - x0 + 9, b.yy - t - l * 0.35) < 3.4), g3)
        for x in (28, 58, 92, 124):
            b.R(x, 92, 1, 7, g3), b.B(x - 3, 96, 7, 9, "#c8ffd8", g3)
        a = b.a
        n = int(150 * s_)
        a = cv2.resize(a, (n, n), interpolation=cv2.INTER_NEAREST)
        p.dan(a, cx, cy, al, "#8cc8b8", 0.12)
        for x in (28, 58, 92, 124):
            p.sang_(cx + (x - 75) * s_, cy + (100 - 150) * s_, 17 * s_, "#b8ffd0", 0.7 * al, 4)
    d = math.sin(p.q)
    thuyen(300, 152 + round(d), 0.62, 0.55), thuyen(66, 158 - round(d), 0.72, 0.6), thuyen(186, 190 + round(1.4 * d), 1.12, 0.86)
    for j in range(4):
        n = noise(H, W // 5 + 1, 13, 30 + j, 2)
        n = cv2.resize(n.astype(np.float32), (W, H), interpolation=cv2.INTER_CUBIC)
        p.fill((n + (BAY - 0.5) * 0.2 > 0.50) & (YY > 96 + j * 20) & (YY < 134 + j * 20), "#a4d0c4", 0.22)
    p.mo_()


# ------------------------------------------------------------------ people
@ve(3, 5, True)
def khach_mua(p):
    p.troi(("#101430", "#181e40", "#222a50", "#2e385c"), 0, 160)
    p.doi(120, "#141c38", 9, 0.02, 5, "#10172e"), p.fill(YY >= 158, "#1c2434")
    p.dan(h_("n/nha_minh1.0"), 236, 168, toi="#141a34", m=0.55)
    L = h_("n/nha_minh1.0")
    p.dan(h_("v/cay_dam0"), 24, 172, toi="#0e1428", m=0.66), p.dan(h_("v/cay_dam1"), 338, 176, toi="#0e1428", m=0.66)
    p.fill((XX >= 226) & (XX < 246) & (YY >= 132) & (YY < 164), "#ffdc84")  # the open door
    p.sang_(236, 150, 64, "#ffb850", 0.5, 6)
    if p.no:
        p.a = np.clip(p.a * 1.7 + 40, 0, 255)
    m = (YY >= 164) & (np.abs(XX - 236 + (YY - 164) * 1.1) < 11 + (YY - 164) * 0.9)
    p.fill(m, "#ffc868", 0.45)
    for y in range(168, H, 5):
        p.fill((YY == y) & (np.sin(XX * 0.35 + y) > 0.2) & (YY >= 166), "#5c6c94", 0.6)
    p.dan(toi_(0, 0, 8, 1), 240, 168)
    a = nguoi_("khach_la", 1)
    big = cv2.resize(a, (60, 84), interpolation=cv2.INTER_NEAREST)
    if p.no:  # for a moment one sees him
        for dx, dy in ((-2, 0), (2, 0), (0, -2), (0, 1)):
            p.dan(big, 128 + dx, 198 + dy, den="#e8ecff")
        p.dan(big, 128, 198, toi="#0c1022", m=0.80)
        p.chop(66, -6, 96, 9)
    else:
        p.dan(big, 127, 197, k=0.55, den="#46527e"), p.dan(big, 128, 198, toi="#0c1022", m=0.66)
    p.mua(560, 0.28, (10, 24), "#a8b8e4", 0.45), p.mo_()


@ve(4, 24)
def rung_dem(p):
    p.troi(("#0c1c30", "#122a3c", "#1a3c48", "#245050"), 0, 180)
    for k, (c, n, w0) in enumerate((("#1c4048", 11, 6), ("#143038", 8, 10), ("#0c1e28", 5, 17))):
        r = rng(20 + k)
        for i in range(n):
            x = (i + r.uniform(0.2, 0.8)) * W / n
            if k == 2 and 130 < x < 236:
                continue
            w = w0 * r.uniform(0.7, 1.2)
            p.fill(np.abs(XX - x - 4 * np.sin(YY * 0.02 + i)) < w + np.clip(YY - 172, 0, 40) * 0.5, c)
            for y in r.integers(10, 110, 3):
                s_ = 1 if r.random() < 0.5 else -1
                for q in range(int(26 + w * 2)):
                    p.fill((np.abs(XX - x - s_ * q * 1.1) < 1.2) & (np.abs(YY - y + q * 0.5 + 2 * math.sin(q / 4)) < w * 0.22 * (1 - q / 70) + 0.6), c)
        p.fill(YY > 170 + k * 9 + 3 * np.sin(XX * 0.08 + k), c)
    for i in range(3):  # what light the moon has left
        x = 150 + i * 30
        m = (np.abs(XX - x + (YY) * 0.24) < 7 + YY * 0.05) & (YY < 184)
        p.fill(m, "#7cc0b0", 0.10)
    a = nguoi_("vai_", 0)
    p.sang_(184, 164, 40 + p.t % 2 * 3, "#ffcc6c", 0.55, 5), p.dan(a, 180, 184, toi="#203040", m=0.16)
    p.fill((XX >= 194) & (XX < 201) & (YY >= 164) & (YY < 174), "#ffd860"), p.fill((XX >= 196) & (XX < 199) & (YY >= 166) & (YY < 172), "#fffbe0"), p.fill((XX >= 197) & (XX < 198) & (YY >= 158) & (YY < 164), "#0c1e28")
    for x, y, s_ in ((44, 74, 3), (92, 128, 2), (276, 92, 3), (324, 140, 2), (238, 58, 2), (120, 40, 2)):  # somebody is watching
        if (x + y) % 4 == p.t:
            continue
        for d in (-s_ * 2, s_ * 2):
            q = np.hypot((XX - x - d) / s_, (YY - y) / (s_ * 0.8))
            p.fill(q <= 1, "#ffe86c"), p.fill((np.abs(XX - x - d) < 0.8) & (q <= 0.8), "#1c1c1c")
    for x in range(8, W, 23):
        p.dan(h_("v/duong_xi"), x + (x * 7) % 11, 200, toi="#0c1e28", m=0.72)
    p.mo_(0.45)


@ve(4, 6)
def sap_ham(p):
    p.fill(YY >= 0, "#2a1c1c")
    d = np.hypot((XX - 190) / 150, (YY - 118) / 86)
    n = noise(H, W, 20, 3, 3)
    e = d + (n - 0.5) * 0.34
    for t, c in ((1.16, "#3c2826"), (1.06, "#54382e"), (0.96, "#6c4a38"), (0.84, "#3a2628"), (0.70, "#241820"), (0.52, "#160f18")):
        p.fill(e < t, c)
    DA["ham"] = LOOK_HAM
    r = rng(7)
    for i in range(58):  # the walls, stone by stone
        an = i / 58 * 6.283
        x, y = 190 + math.cos(an) * r.uniform(136, 178), 118 + math.sin(an) * r.uniform(78, 104)
        p.dan(tang(int(r.integers(22, 44)), int(r.integers(17, 30)), int(r.integers(1 << 20)), "ham"), x, y + 12, toi="#2a1820", m=0.30)
    p.fill(YY > 172 + 3 * np.sin(XX * 0.1), "#5c3e30"), p.fill(YY > 184, "#4a3028")
    G = ("#e8b070", "#b87c48", "#84522f", "#3c2018")
    def cot(x0, y0, x1, y1, w):
        for ww, c in ((w + 3, G[3]), (w, G[2]), (max(1, w - 4), G[1])):
            q = np.zeros((H, W), np.uint8)
            cv2.line(q, (x0, y0), (x1, y1), 1, ww)
            p.fill(q > 0, c)
    cot(92, 60, 88, 178, 13), cot(84, 58, 196, 40, 12), cot(214, 58, 296, 92, 12), cot(292, 78, 300, 180, 13), cot(196, 38, 206, 56, 9)
    for i in range(24):  # what comes down
        x, y, s_ = r.integers(128, 272), r.integers(46, 178), int(r.integers(10, 30))
        y = 46 + (y - 46 + p.t * 33) % 132
        p.dan(tang(s_, int(s_ * 0.76), int(r.integers(1 << 20)), "ham"), x, y, toi="#c08c60" if y < 120 else None, m=0.18)
        for q in range(9, 24):
            if y - s_ - q > 0:
                p.a[y - s_ - q, x + (-3 if q % 2 else 3)] = C("#8c6850")
    for i in range(34):
        x, y, s_ = r.integers(110, 288), r.integers(166, 186), int(r.integers(16, 38))
        p.dan(tang(s_, int(s_ * 0.74), int(r.integers(1 << 20)), "ham"), x, y + 8)
    m = (XX < 150) & (np.abs(YY - 142 - (XX - 40) * -0.32) < 3 + (XX - 40) * 0.30) & (XX > 44)
    p.fill(m, "#ffe8a0", 0.34), p.sang_(46, 142, 26, "#fff0b8", 0.8, 4)
    p.dan(nguoi_("tung", 2, 0, True), 34, 182)
    for _ in range(420):
        x, y = int(np.clip(r.normal(200, 60), 0, W - 1)), int(np.clip(r.normal(140, 34), 0, H - 1))
        p.a[y, x] = p.a[y, x] * 0.5 + np.array(C("#d8b088")) * 0.5
    for i in range(7):
        x, y = 130 + i * 24, 168 - (i * 37) % 30
        p.fill(np.hypot(XX - x, (YY - y) * 1.3) < 17 + (i * 13) % 11, "#b88c6c", 0.20)
    p.mo_(0.5)


LOOK_HAM = ("#e8c8a0", "#c49870", "#9c7250", "#74503a", "#50342a", "#28181a")


def lua_(p, x, y, r_, seed=1):
    """Tongues of flame rising from x, y."""
    n = noise(H, W, 7, seed + p.t * 57, 2)
    r_ = r_ * (1 + 0.07 * math.sin(p.q + seed))
    for k, c in ((1.0, "#b82c1c"), (0.82, "#ec5c24"), (0.60, "#ffa034"), (0.38, "#ffe060"), (0.2, "#fffbd0")):
        h = r_ * 2.3 * k
        w = r_ * k * np.clip((YY - y + h) / h, 0, 1) ** 0.7
        p.fill((np.abs(XX - x + (n - 0.5) * r_ * 0.9 * np.clip((y - YY) / h, 0, 1)) < w) & (YY > y - h) & (YY <= y + 2), c)


@ve(4, 7)
def bep_chay(p):
    chay_(p, False)


@ve(4, 7)
def chay(p):
    chay_(p, True)


def chay_(p, nguoi):
    p.troi(("#8c7478", "#b08c80", "#d8a884", "#f4c890", "#fce0a8"), 0, 150), p.may_(6, -30, 90, ("#7c686c", "#947c7c", "#ac9088"), 54, 0.40, 3.2)
    p.doi(118, "#8c8464", 8, 0.02, 4, "#7c7858"), p.fill(YY >= 150, "#b88c64")
    p.sang_(214, 76, 120, "#ff8c3c", 0.5, 7)
    p.dan(h_("n/quan_ba_noi"), 196, 168, toi="#8c4830", m=0.14)
    r = rng(3)
    for i in range(60):  # smoke
        t = i / 60
        x, y = 232 + 34 * math.sin(t * 5 + p.q * 0.5 * t) * t + r.uniform(-9, 9), 62 - t * 74 + r.uniform(-5, 5)
        q = np.hypot(XX - x, YY - y)
        p.fill(q < 9 + t * 21, ("#3a2c38", "#4c3a44", "#5c4850")[i % 3], 0.30)
    for x, y, q in ((214, 88, 15), (236, 94, 19), (258, 104, 14), (226, 128, 8), (166, 132, 7)):
        lua_(p, x, y, q, int(x))
    p.dan(h_("v/cay_dam0"), 22, 170, toi="#a87c50", m=0.26), p.dan(h_("v/cay_xanh0"), 340, 172, toi="#c08048", m=0.24)
    if not nguoi:
        for x, y, q in ((188, 92, 12), (276, 118, 13), (212, 66, 17), (246, 70, 14), (240, 146, 9)):
            lua_(p, x, y, q, int(x) + 3)
        p.dan(nguoi_("te", 2, 1 + p.t // 2, False), 92, 190, toi="#ff9c50", m=0.14), p.dan(nguoi_("nep", 2, 1 + p.t // 2, False), 62, 194, toi="#ff9c50", m=0.12), p.dan(nguoi_("co_vung", 2, 0, True), 128, 192, toi="#ff9c50", m=0.16)
        for x, y in ((104, 146), (74, 150), (140, 146)):  # their cries
            for k in (-0.7, 0, 0.7):
                for t in range(4, 8):
                    p.fill(np.hypot(XX - x - t * math.cos(-0.9 + k), YY - y - t * math.sin(-0.9 + k)) < 0.8, "#fff4d0", (p.t + 1) % 2)
    if nguoi:
        Q = (("thay_nghien", 2), ("nep", 2), ("canh", 2), ("ong_dau", 2), ("buoi", 2))
        b = Nha(12, 11)
        b.put((np.abs(b.xx - 5.5) <= 5.4 - b.yy * 0.18) & (b.yy > 1), "#4c2c20"), b.put((np.abs(b.xx - 5.5) <= 4.4 - b.yy * 0.18) & (b.yy > 2) & (b.yy < 10), "#c08850"), b.R(2, 2, 8, 2, "#8cd4f4"), b.R(1, 6, 9, 1, "#585c70")
        for i, (n, d) in enumerate(Q):
            x = 34 + i * 25
            p.dan(nguoi_(n, d, 1 + (i + p.t // 2) % 2, True), x, 192, toi="#ff9c50", m=0.10), p.dan(b.a, x + 13, 180 - ((i + p.t // 2) % 2) * 5)
        p.dan(toi_(2, 1, 0, 1, True), 164, 192, toi="#ff9c50", m=0.10), p.dan(b.a, 178, 170)
        for i in range(26):  # a bucketful in the air
            x, y = 182 + i * 1.7, 160 - 34 * math.sin(i / 26 * 2.4)
            p.fill(np.hypot(XX - x, YY - y) < 2.6 - i * 0.05, "#8cd4f4" if (i + p.t) % 3 else "#ffffff")
    r = rng(40 + p.t)
    for _ in range(90):
        x, y = int(r.normal(236, 46)), int(r.uniform(0, 120))
        if 0 <= x < W:
            p.a[y, x] = C(("#ffd060", "#ff8c38")[int(r.integers(2))])
    p.mo_(0.3)


@ve(6, 8, True)
def bien_dong(p):
    p.troi(("#1c2440", "#2a3454", "#3c4868", "#54607c"), 0, 100)
    p.may_(7, -30, 84, ("#1e2642", "#2c3656", "#404c6c", "#58647f"), 54, 0.38, 3.2), 
    if p.no:
        p.a = np.clip(p.a * 1.5 + 34, 0, 255)
        p.chop(74, -4, 78, 6)
    S = ("#e8f8fc", "#8cc4d8", "#4c88ac", "#2c5c88", "#1c3c64")
    def song(y0, bien, buoc, ph, c, lop):
        ph, y0 = ph + 0.42 * math.sin(p.q + ph), y0 + 2.4 * math.cos(p.q + ph)
        l = y0 + bien * np.sin(XX[0] * buoc + ph) - bien * 0.5 * np.abs(np.sin(XX[0] * buoc * 0.5 + ph * 0.7)) + 2 * np.sin(XX[0] * buoc * 5 + ph)
        m = YY >= l[None]
        p.fill(m, S[c]), p.fill(m & (YY < l[None] + 3 + lop), S[0]), p.fill(m & (YY >= l[None] + 3 + lop) & (YY < l[None] + 7 + lop * 2), S[1])
        v = (YY - l[None]) * 0.16 + np.sin(XX * 0.05 + ph) * 1.4
        p.fill(m & (YY > l[None] + 9) & (np.abs(v % 2 - 1) < 0.16), S[max(1, c - 1)], 0.7)
        return l
    song(100, 7, 0.045, 1, 4, 0), song(116, 11, 0.036, 3, 3, 1)
    l = song(136, 15, 0.028, 5.3, 3, 2)
    b = Nha(92, 74)
    hull = b.da_giac((4, 38), (88, 34), (74, 58), (20, 60))
    b.put(nb(hull), "#2c1a1c"), b.put(hull, "#a85c3c"), b.put(hull & (b.yy < 43), "#e09c60"), b.put(hull & (b.yy > 52), "#7c3c30")
    b.B(40, 18, 26, 20, "#e8d0a0", "#2c1a1c"), b.B(38, 14, 30, 6, "#8c5a38", "#2c1a1c"), b.R(46, 24, 8, 8, "#ffd860"), b.R(48, 26, 4, 4, "#fff8d0"), b.R(24, 2, 3, 38, "#4c2c20"), b.B(20, 8, 11, 10, "#ffd860", "#4c2c20")
    M = cv2.getRotationMatrix2D((46, 40), -17 + 6 * math.sin(p.q), 1)
    a = cv2.warpAffine(b.a, M, (92, 74), flags=cv2.INTER_NEAREST)
    d = 3 * math.cos(p.q)
    p.sang_(196, 98 + d, 44, "#ffcc6c", 0.5, 5), p.dan(a, 214, 152 + d)
    song(160, 17, 0.024, 2.2, 2, 3), song(186, 12, 0.03, 0.4, 3, 3)
    r = rng(4 + p.t)
    for _ in range(240):  # spray
        x = int(r.integers(W))
        y = int(l[x] - abs(r.normal(0, 13)))
        if 0 <= y < H:
            p.a[y, x] = C("#e8f8fc")
    p.mua(480, 0.8, (10, 24), "#c4d8f0", 0.45), p.mo_()


@ve(6, 9)
def noi_chao(p):
    """A pot for the whole village."""
    p.fill(YY >= 0, "#5c3c34")
    for j in range(0, H, 17):
        p.fill((YY >= j) & (YY < j + 15), ("#6c4838", "#64422f", "#704c3a")[j // 17 % 3]), p.fill((YY >= j) & (YY < j + 1), "#8c6048")
    p.fill((XX > 36) & (XX < 112) & (YY > 16) & (YY < 84), "#3c2420"), p.fill((XX > 41) & (XX < 107) & (YY > 21) & (YY < 79), "#8cb4d8"), 
    p.fill((np.abs(XX - 74) < 2) & (YY > 21) & (YY < 79), "#3c2420"), p.fill((np.abs(YY - 50) < 2) & (XX > 41) & (XX < 107), "#3c2420")
    p.fill(YY >= 146, "#a86c44"), p.fill((YY >= 146) & (YY < 150), "#e0a068"), p.fill(YY >= 188, "#7c4c30")
    p.sang_(210, 120, 120, "#ffb45c", 0.34, 6)
    d = np.hypot((XX - 210) / 84, (YY - 112) / 24)
    m = (np.abs(XX - 210) < 84 - np.clip(YY - 128, 0, 60) * 0.5) & (YY >= 112) & (YY < 172)
    p.fill(m | (np.hypot((XX - 210) / 74, (YY - 170) / 14) < 1), "#2c2430"), p.fill(m & (XX > 130) & (XX < 288) & (YY < 168), "#5c5468"), p.fill(m & (XX > 136) & (XX < 160) & (YY < 164), "#9c94ac"), p.fill(m & (XX > 262) & (YY < 168), "#443c50")
    p.fill(d < 1.06, "#2c2430"), p.fill(d < 0.99, "#8c849c"), p.fill(d < 0.90, "#2c2430"), p.fill(np.hypot((XX - 210) / 74, (YY - 114) / 19) < 1, "#f8ecd0"), p.fill(np.hypot((XX - 196) / 44, (YY - 109) / 9) < 1, "#fffaf0")
    r = rng(5)
    for _ in range(90):
        an, q = r.uniform(0, 6.28), r.uniform(0, 1) ** 0.5
        x, y = int(210 + math.cos(an) * q * 68), int(114 + math.sin(an) * q * 16)
        c = ("#4ca848", "#7cd05c", "#f08c3c", "#d84c3c")[int(r.integers(4))]
        p.a[y, x : x + 3] = C(c)
    for x, y in ((66, 178), (116, 186), (316, 180)):
        q = np.hypot((XX - x) / 26, (YY - y + 12) / 8)
        bow = (np.abs(XX - x) < 26 - np.clip(YY - y + 12, 0, 40) * 0.55) & (YY >= y - 12) & (YY < y + 9)
        p.fill(nb(bow), "#2c3c64"), p.fill(bow, "#ffffff"), p.fill(bow & (np.abs(YY - y + 2) < 1.6), "#4c80c8"), p.fill(bow & (XX > x + 9), "#dce4f4")
        p.fill(q < 1.06, "#2c3c64"), p.fill(q < 0.98, "#ffffff"), p.fill(q < 0.84, "#f8ecd0")
        for _ in range(9):
            X, Y = int(x + r.uniform(-15, 15)), int(y - 12 + r.uniform(-4, 4))
            p.a[Y, X : X + 2] = C("#4ca848")
    for i in range(9):  # steam
        for q in range(100):
            X, Y = 150 + i * 15 + 9 * math.sin(q / 13 + i * 1.7 + p.q), 104 - q
            p.fill(np.hypot(XX - X, YY - Y) < 3 + q * 0.09, "#fff8f0", max(0, 0.085 - q * 0.0008))
    p.mo_(0.35)


# ------------------------------------------------------------------ thefts and small guests
@ve(2, 20)
def trom(p):
    p.troi(DEM, 0, 150), p.sao(120, 90), p.trang(236, 66, 42, "#fff4c8", "#7c8cd8")
    p.doi(140, "#141c48", 7, 0.02, 4, "#10173c")
    k = "#0a0e28"
    roof = YY > 142 + np.abs(XX - 150) * 0.05 + 3 * np.sin(XX * 0.02)
    p.fill(roof, k)
    for j in range(8):
        for x in range(-(j % 2) * 6, W, 12):
            p.fill(roof & (np.hypot((XX - x - 6) / 6.5, (YY - 148 - j * 8 - np.abs(x - 150) * 0.05) / 5) < 1) & (YY > 148 + j * 8 + abs(x - 150) * 0.05), "#1a2252")
    b = Nha(96, 100)
    b.put(np.hypot((b.xx - 62) / 26, (b.yy - 42) / 24) <= 1, k)  # the sack on his back
    b.R(48, 14, 8, 14, k)
    b.put(np.hypot(b.xx - 32, b.yy - 22) <= 11, k), b.put(b.da_giac((14, 14), (34, 2), (50, 16)), k)
    b.put(b.da_giac((26, 30), (46, 30), (52, 66), (24, 66)), k)
    b.put(b.da_giac((26, 34), (8, 46), (10, 50), (30, 42)), k), b.R(4, 44, 7, 6, k)
    b.put(b.da_giac((26, 62), (38, 62), (24, 86), (16, 84)), k), b.R(8, 84, 14, 5, k), b.put(b.da_giac((38, 62), (52, 62), (60, 82), (52, 86)), k), b.R(50, 84, 14, 5, k)
    b.R(24, 20, 4, 3, "#fff0b0"), b.R(33, 20, 4, 3, "#fff0b0"), b.R(25, 21, 1, 1, k), b.R(34, 21, 1, 1, k)
    p.dan(b.a, 208, 153 - p.t)
    b = Nha(30, 30)
    b.put(np.hypot((b.xx - 15) / 8, (b.yy - 20) / 9) <= 1, k), b.put(np.hypot(b.xx - 13, b.yy - 10) <= 6, k), b.put(b.da_giac((7, 8), (8, 0), (13, 5)), k), b.put(b.da_giac((14, 5), (19, 0), (19, 8)), k)
    for q in range(12):
        b.R(22 + int(3 * math.sin(q / 3)), 26 - q, 3, 2, k)
    b.R(10, 9, 2, 2, "#c8f46c"), b.R(15, 9, 2, 2, "#c8f46c")
    p.dan(b.a, 84, 148)
    r = rng(2)
    for _ in range(9):
        x, y = int(r.uniform(236, 300)), int(r.uniform(120, 146))
        p.fill(np.hypot(XX - x, YY - y - p.t * 3) < 2.4, "#ffe07c")
    p.mo_(0.4)


@ve(4, 22)
def mat_sang(p):
    p.troi(("#0c1434", "#141e48", "#1e2c5c", "#2c3e70"), 0, 140), p.sao(80, 70), p.trang(300, 34, 15)
    p.dan(h_("n/chuong_ga"), 214, 150, toi="#10183c", m=0.60)
    p.doi(146, "#142038", 3, 0.03, 4)
    for x in range(120, W, 16):
        p.dan(h_("v/rao_tre"), x, 166, toi="#0e1630", m=0.58)
    p.fill(YY >= 166, "#101a30")
    k = "#080c1e"
    for i, (x, y, s_) in enumerate(((52, 176, 1.25), (118, 188, 1.0), (300, 190, 1.15))):  # they have come close
        m = (np.hypot((XX - x) / (27 * s_), (YY - y + 6) / (17 * s_)) < 1) | (np.hypot((XX - x + 19 * s_) / (13 * s_), (YY - y + 24 * s_) / (11 * s_)) < 1)
        for dx in (-26, -14):
            m |= (np.abs(XX - x - dx * s_) < np.clip((YY - y + 42 * s_) * 0.42, 0, 5 * s_)) & (YY < y - 28 * s_)
        p.fill(m, k)
        if p.t == i + 1:
            continue
        for dx in (-24, -14):
            q = np.hypot((XX - x - dx * s_) / (2.9 * s_), (YY - y + 25 * s_) / (2.2 * s_))
            p.fill(q < 1.6, "#ff9c3c", 0.4), p.fill(q < 1, "#ffe050"), p.fill((np.abs(XX - x - dx * s_) < 0.9) & (q < 0.8), k)
    co_truoc(p, 176, ("#0a1022", "#0e1630", "#141e3c"), 6, (12, 34), 260)
    p.mo_(0.45)


@ve(1)
def dau_chan(p):
    p.troi(("#f0b89c", "#f8d0a8", "#fce4c0", "#e8e8d0"), 0, 80)
    p.doi(70, "#7c9c8c", 9, 0.022, 4, "#6c8c80"), p.fill(YY >= 84, "#8cb868")
    for x in range(6, W, 38):
        p.dan(h_(("v/cay_dam0", "v/cay_thong0", "v/cay_xanh0")[x // 38 % 3]), x, 98 + (x * 7) % 9, toi="#a8b8b0", m=0.44)
    p.fill(YY >= 98, "#7cbc58")
    n = noise(H, W, 22, 6, 2)
    p.fill((YY >= 98) & (n + (BAY - 0.5) * 0.14 > 0.62), "#90cc68")
    for x in list(range(-6, 118, 16)) + list(range(238, W + 10, 16)):
        a = cv2.resize(h_("v/rao"), None, fx=2, fy=2, interpolation=cv2.INTER_NEAREST)
        p.dan(a, x * 1.0 + 8, 140)
    for x, an in ((132, 0.6), (222, -0.9)):  # broken rails
        q = np.zeros((H, W), np.uint8)
        cv2.line(q, (x, 138), (int(x + 32 * math.cos(an)), int(138 - 12 * math.sin(an))), 1, 7)
        p.fill(q > 0, "#4c2c20")
        q[:] = 0
        cv2.line(q, (x, 138), (int(x + 32 * math.cos(an)), int(138 - 12 * math.sin(an))), 1, 4)
        p.fill(q > 0, "#c08850")
    for i in range(9):  # and off it went
        t = i / 8
        x, y, s_ = 150 + 42 * math.sin(t * 2.4) + (10 - 8 * t) * (1 if i % 2 else -1), 194 - 92 * t**0.8, 9 * (1 - t) + 2.4
        for dx in (-0.42, 0.42):
            q = np.hypot((XX - x - dx * s_) / (s_ * 0.40), (YY - y) / (s_ * 0.62))
            p.fill(q <= 1, "#4c7038"), p.fill((q <= 1) & (YY > y + s_ * 0.2), "#64904a")
    b = Nha(26, 24)
    q = np.abs(b.xx - 13) <= 4 + np.clip(b.yy - 5, 0, 20) * 0.42
    b.put(q & (b.yy > 3) & (b.yy < 19), "#6c4414"), b.put(q & (b.yy > 4) & (b.yy < 18) & (np.abs(b.xx - 13) <= 3 + np.clip(b.yy - 5, 0, 20) * 0.42), "#f0b838"), b.R(9, 6, 2, 9, "#fff0a0"), b.R(11, 19, 5, 4, "#6c4414"), b.R(10, 0, 7, 4, "#a83c34")
    p.dan(b.a, 268, 188)
    p.fill(np.hypot((XX - 268) / 16, (YY - 188) / 3) < 1, "#5c9444", 0.5)
    p.mo_(0.12)


@ve(4, 13)
def sau(p):
    """A guest on a leaf."""
    p.troi(("#8cd4ec", "#a8e0ec", "#c8ecdc", "#dcf4c8"), 0, H)
    r = rng(5)
    for _ in range(26):
        x, y = r.integers(W), r.integers(H)
        p.fill(np.hypot(XX - x, YY - y) < r.integers(9, 24), ("#a4dc8c", "#b8e8a4", "#94cc84")[int(r.integers(3))], 0.5)
    L = ("#d4f890", "#8cd858", "#58b048", "#348440", "#1c5030")
    lx, ly = 176, 128
    d = np.hypot((XX - lx) / 176, (YY - ly - (XX - lx) * 0.10) / (58 + 14 * np.sin((XX - 20) * 0.012)))
    p.fill(d < 1.02, L[4]), p.fill(d < 0.99, L[2]), p.fill((d < 0.99) & (YY < ly + (XX - lx) * 0.10), L[1])
    mid = np.abs(YY - ly - (XX - lx) * 0.10)
    p.fill((d < 0.99) & (mid < 2.6), L[0]), p.fill((d < 0.99) & (mid >= 2.6) & (mid < 3.6), L[3])
    for k in range(-7, 8):
        x0 = lx + k * 24
        for s_ in (-1, 1):
            m = (np.abs((XX - x0) - s_ * (YY - ly - (XX - lx) * 0.10) * 0.75) < 1.1) & (s_ * (YY - ly - (XX - lx) * 0.10) > 2)
            p.fill(m & (d < 0.96), L[0] if s_ < 0 else L[3], 0.75)
    for x, y, q in ((276, 96, 19), (300, 112, 15), (250, 88, 12), (318, 132, 12), (92, 166, 9), (118, 172, 6), (66, 100, 8)):  # eaten
        e = np.hypot(XX - x, YY - y) + 2.4 * np.sin(np.arctan2(YY - y, XX - x) * 7)
        p.fill((e < q + 2) & (d < 0.99), "#c8b050"), p.fill((e < q) & (d < 1.03), "#b8e4b4")
    B = ("#fff4a0", "#f4c83c", "#d08c24", "#5c3414")
    for i in range(11):
        k = abs(math.sin(i * 0.52 + p.q / 2))
        x, y = 118 + i * 13.4 + 2 * math.sin(p.q), 104 - 19 * k - i * 0.4
        q = np.hypot((XX - x) / 11.5, (YY - y) / 12.5)
        p.fill(q < 1.09, B[3]), p.fill(q < 0.98, B[1] if i % 2 else B[0]), p.fill((q < 0.98) & (YY > y + 5), B[2]), p.fill(np.hypot((XX - x + 3) / 4, (YY - y + 5) / 3) < 1, "#ffffff", 0.7)
        p.fill((np.abs(XX - x) < 1.6) & (YY > y + 11) & (YY < y + 17), B[3])
    hx, hy = 262 + 2 * math.sin(p.q), 86 - 8 * abs(math.sin(5.72 + p.q / 2))
    q = np.hypot((XX - hx) / 15.5, (YY - hy) / 15)
    p.fill(q < 1.07, B[3]), p.fill(q < 0.98, "#f08c3c"), p.fill((q < 0.98) & (YY > hy + 6), "#c8602c"), p.fill(np.hypot((XX - hx + 5) / 5, (YY - hy + 7) / 4) < 1, "#ffc890")
    for dx in (-3, 7):
        p.fill(np.hypot(XX - hx - dx, YY - hy + 1) < 4.6, "#ffffff"), p.fill(np.hypot(XX - hx - dx - 1.4, YY - hy) < 2.6, "#2c1c24"), p.fill(np.hypot(XX - hx - dx - 0.6, YY - hy + 1.4) < 0.9, "#ffffff")
    p.fill((np.abs(XX - hx - 4) < 4) & (np.abs(YY - hy - 8) < 1), B[3])
    for s_ in (-5, 5):
        for t in range(14):
            p.fill(np.hypot(XX - hx - s_ - t * 0.22 * np.sign(s_), YY - hy + 14 + t) < 1.1, B[3])
        p.fill(np.hypot(XX - hx - s_ - 3.4 * np.sign(s_), YY - hy + 28) < 2.8, B[3])
    p.mo_(0.12, "#205030")


@ve(2, 16)
def chuot(p):
    p.fill(YY >= 0, "#241c30")
    for x in range(0, W, 22):
        p.fill((XX >= x) & (XX < x + 21), ("#2c2238", "#30263e", "#2a2034")[x // 22 % 3])
    p.fill((XX > 226) & (XX < 306) & (YY > 14) & (YY < 80), "#1a1424"), p.fill((XX > 231) & (XX < 301) & (YY > 19) & (YY < 75), "#34508c"), p.fill(np.hypot(XX - 278, YY - 36) < 9, "#fff4c8"), p.fill(((np.abs(XX - 266) < 2) | (np.abs(YY - 47) < 2)) & (XX > 231) & (XX < 301) & (YY > 19) & (YY < 75), "#1a1424")
    p.fill(YY >= 146, "#3a2c3c")
    for y in range(146, H, 13):
        p.fill((YY >= y) & (YY < y + 1), "#241a2a")
    m = (YY > 80) & (np.abs(XX - 266 + (YY - 80) * 0.75) < 36 + (YY - 80) * 0.12)
    S = ("#fff0cc", "#e0c490", "#b8945c", "#5c402c")
    for x, y, s_ in ((60, 160, 1.0), (122, 162, 1.1), (92, 128, 0.95), (180, 164, 0.9)):
        q = np.hypot((XX - x) / (33 * s_), (YY - y + 20) / (30 * s_))
        p.fill(q < 1.04, S[3]), p.fill(q < 0.97, S[1]), p.fill((q < 0.97) & (np.hypot((XX - x + 9) / (26 * s_), (YY - y + 29) / (22 * s_)) < 0.8), S[0]), p.fill((q < 0.97) & (XX > x + 16), S[2])
        p.fill((np.abs(XX - x) < 11) & (YY > y - 58 * s_) & (YY < y - 45 * s_), S[3]), p.fill((np.abs(XX - x) < 9) & (YY > y - 57 * s_) & (YY < y - 47 * s_), S[1]), p.fill((np.abs(XX - x) < 13) & (np.abs(YY - y + 46 * s_) < 2), "#a83c34")
    p.fill(m, "#6c84c8", 0.20)
    r = rng(6)
    for _ in range(150):
        x, y = int(r.normal(208, 34)), int(r.uniform(160, 196))
        if 0 <= x < W - 2:
            p.a[y, x : x + 2] = C(("#fff0b0", "#f0cc70", "#d8a848")[int(r.integers(3))])
    def con(x, y, s_, lat=1, an=False):
        b = Nha(56, 38)
        c = ("#b4a8b8", "#847888", "#5c5064", "#2a2030")
        b.put(np.hypot((b.xx - 24) / 16, (b.yy - 24) / 11) <= 1.08, c[3]), b.put(np.hypot((b.xx - 40) / 10, (b.yy - 22) / 8) <= 1.1, c[3]), b.put(np.hypot(b.xx - 34, b.yy - 12) <= 6.4, c[3])
        b.put(np.hypot((b.xx - 24) / 16, (b.yy - 24) / 11) <= 0.98, c[1]), b.put(np.hypot((b.xx - 22) / 12, (b.yy - 19) / 6) <= 1, c[0]), b.put(np.hypot((b.xx - 40) / 10, (b.yy - 22) / 8) <= 0.96, c[1]), b.put(np.hypot(b.xx - 34, b.yy - 12) <= 5.2, "#f0a8b4"), b.put(np.hypot(b.xx - 34, b.yy - 12) <= 3, "#c87888")
        b.R(43, 19, 3, 3, "#1a1018"), b.R(43, 19, 1, 1, "#ffffff"), b.R(49, 23, 3, 3, "#f08c9c"), b.R(16, 33, 6, 3, "#f0a8b4"), b.R(32, 33, 6, 3, "#f0a8b4")
        for q in range(16):
            b.R(max(0, 8 - q), int(27 + 4 * math.sin(q / 3)), 2, 2, "#e898a4")
        y += (int(x) + p.t) % 2
        a = b.a if lat > 0 else b.a[:, ::-1]
        a = cv2.resize(a, None, fx=s_, fy=s_, interpolation=cv2.INTER_NEAREST)
        p.dan(a, x, y, toi="#241c38", m=0.14)
    con(238, 184, 1.3, -1), con(176, 192, 1.1, 1), con(300, 170, 0.9, -1), con(124, 104, 0.8, 1), con(52, 186, 1.0, 1)
    p.mo_(0.45)


@ve(4, 6)
def chim_sa(p):
    p.troi(("#f8b478", "#fcc88c", "#ffdca4", "#fff0c4"), 0, 120), p.trang(70, 72, 20, "#fff8d8", "#ffd880", False)
    p.doi(112, "#a88c70", 9, 0.02, 4, "#94795f"), p.fill(YY >= 126, "#c49c58")
    for i in range(-9, 10):
        for t in np.linspace(0, 1, 50):
            y, x = 128 + 76 * t**1.4, 190 + i * (9 + 42 * t**1.4)
            p.fill((np.abs(XX - x) < 1 + 6 * t) & (np.abs(YY - y) < 1.6 + 2 * t), ("#8c9c3c", "#b4b84c")[int(t * 50) % 4 > 1])
    b = Nha(1, 1)
    k = "#3c2c3c"
    r = rng(11)
    for i in range(74):
        x, y = r.uniform(-10, W + 10), r.uniform(4, 128)
        s_ = 1.6 + (y / 128) * 4.4
        f = math.sin(p.q + i * 1.3) * 1.1
        for q in np.linspace(0, 1, 14):
            for sgn in (-1, 1):
                X, Y = x + sgn * q * s_ * 2.6, y - math.sin(q * 2.2 + f) * s_ * 1.1
                p.fill((np.abs(XX - X) < 1.1) & (np.abs(YY - Y) < max(0.7, s_ * 0.34 * (1 - q))), k)
        p.fill(np.hypot((XX - x) / (s_ * 0.9), (YY - y - s_ * 0.3) / (s_ * 0.55)) < 1, k)
    for i in range(17):  # those already at table
        x, y = r.uniform(20, W - 20), r.uniform(146, 194)
        s_ = 5 + (y - 140) * 0.09
        y0 = y + (3 if (i + p.t) % 4 == 0 else 0)
        p.fill(np.hypot((XX - x) / (s_ * 1.3), (YY - y) / (s_ * 0.8)) < 1, k), p.fill(np.hypot(XX - x - s_, YY - y0 + s_ * 0.8) < s_ * 0.5, k), p.fill((np.abs(YY - y0 + s_ * 0.7) < 1) & (XX > x + s_) & (XX < x + s_ * 1.9), "#e89c3c"), p.fill(np.hypot(XX - x - s_, YY - y0 + s_ * 0.9) < 0.8, "#ffffff")
    p.mo_(0.14, "#6c3c2c")


@ve(2, 34)
def sinh_doi(p):
    p.fill(YY >= 0, "#7c4c30")
    for y in range(0, 110, 15):
        p.fill((YY >= y) & (YY < y + 14), ("#8c5838", "#7f4f32", "#94603e")[y // 15 % 3]), p.fill((YY >= y) & (YY < y + 1), "#b87c50")
    p.fill((np.abs(XX - 176) < 1) & (YY < 30), "#3c241c"), p.sang_(176, 44, 130, "#ffc860", 0.55, 7)
    p.fill((np.abs(XX - 176) < 9) & (YY > 30) & (YY < 56), "#5c3824"), p.fill((np.abs(XX - 176) < 7) & (YY > 33) & (YY < 53), "#ffd860"), p.fill((np.abs(XX - 176) < 4) & (YY > 36) & (YY < 50), "#fffbe0")
    p.fill(YY >= 110, "#b8843c")
    r = rng(4)
    for _ in range(1500):
        x, y, l, d = int(r.integers(W)), int(r.integers(108, H)), int(r.integers(4, 12)), r.uniform(-0.6, 0.6)
        c = ("#ffeca8", "#f0cc6c", "#d8a848", "#9c6c2c")[int(r.integers(4))]
        for q in range(l):
            X, Y = x + q, int(y + q * d)
            if X < W and 108 <= Y < H:
                p.a[Y, X] = C(c)
    def bo(n, x, y, s_, lat=False):
        a = h_(n)
        a = a[:, ::-1] if lat else a
        a = cv2.resize(a, None, fx=s_, fy=s_, interpolation=cv2.INTER_NEAREST)
        p.fill(np.hypot((XX - x) / (a.shape[1] * 0.46), (YY - y) / 5) < 1, "#6c4420", 0.45)
        p.dan(a, x, y, toi="#ffb850", m=0.07)
    me = [k for k in _at if k.startswith("a/bo.dom.trai")]
    con = [k for k in _at if k.startswith("a/be.") and "trai" in k] or [k for k in _at if k.startswith("a/bo") and "con" in k and "trai" in k] or me
    bo(me[-1], 200, 172, 3), bo(con[0], 96, 182, 2), bo(con[0], 292, 188, 2, True)
    for x, y in ((128, 116 - p.t * 4), (252, 108 + p.t * 4), (178, 104 - p.t * 5)):
        p.fill((np.abs(XX - x) + np.abs(YY - y) * 0.9 < 6) | (np.hypot(XX - x + 3, YY - y + 4) < 4) | (np.hypot(XX - x - 3, YY - y + 4) < 4), "#ff7c94")
    p.mo_(0.45)


# ------------------------------------------------------------------ things
@ve(4, 14)
def chai(p):
    p.troi(("#64b4ec", "#8cccf4", "#b8e4f8", "#e4f6f8"), 0, 84), p.may_(5, 4, 74, ("#d4e8f4", "#f0f8fc", "#ffffff"), 44, 0.47, 3.2), p.trang(262, 26, 13, "#fffbe0", "#fff0a8", False)
    p.fill(YY >= 80, "#3c94c4")
    for y in range(82, 132, 3):
        p.fill((YY == y) & (np.sin(XX * (0.26 - (y - 80) * 0.002) + y * y * 0.7 + p.q) > 0.3), "#8cd4ec"), p.fill((YY == y) & (np.abs(XX - 250 - 6 * np.sin(y + p.q)) < 16 + (y - 80) * 0.4), "#f4fcff", 0.8)
    l = 134 + 5 * np.sin(XX * 0.03) + 3 * np.sin(XX * 0.09) + 2.5 * math.sin(p.q)
    p.fill(YY >= l, "#f0d8a0"), p.fill((YY >= l) & (YY < l + 5), "#ffffff"), p.fill((YY >= l + 5) & (YY < l + 16), "#d0b078")
    n = noise(H, W, 26, 3, 2)
    p.fill((YY >= l + 16) & (n + (BAY - 0.5) * 0.2 > 0.55), "#f8e8bc")
    b = Nha(150, 60)
    g, g1, g2, g3 = "#2c6c5c", "#8ce0c0", "#d8fff0", "#143c38"
    body = b.da_giac((10, 16), (92, 12), (106, 22), (128, 23), (128, 37), (106, 39), (92, 50), (10, 48))
    b.put(nb(nb(body)), g3), b.put(body, g), b.put(body & (b.yy < 24), "#4c9c84")
    b.put(b.da_giac((20, 24), (84, 21), (84, 42), (20, 43)), "#5c3c24"), b.put(b.da_giac((22, 26), (82, 23), (82, 40), (22, 41)), "#fff0c8"), b.put(b.da_giac((22, 34), (82, 32), (82, 40), (22, 41)), "#e0c490"), b.R(48, 22, 5, 21, "#d83c44")
    b.put(b.da_giac((14, 19), (90, 15), (90, 19), (14, 23)), g1), b.put(b.da_giac((18, 19), (50, 17), (50, 19), (18, 21)), g2), b.R(108, 25, 17, 2, g1)
    b.B(127, 23, 15, 14, "#c89058", "#5c3820"), b.R(128, 24, 12, 3, "#ecc08c")
    M = cv2.getRotationMatrix2D((75, 30), 13, 1)
    a = cv2.warpAffine(b.a, M, (150, 60), flags=cv2.INTER_NEAREST)
    p.fill(np.hypot((XX - 150) / 74, (YY - 186) / 9) < 1, "#8c6848", 0.6), p.dan(a, 146, 194)
    for x, y in ((40, 178), (300, 170), (328, 190)):
        p.fill(np.hypot((XX - x) / 9, (YY - y) / 7) < 1, "#f8a8b4")
        for k in range(-2, 3):
            p.fill((np.hypot((XX - x) / 9, (YY - y) / 7) < 1) & (np.abs(XX - x - k * (y + 8 - YY) * 0.28) < 0.7), "#c86c84")
    p.mo_(0.14, "#4c3c2c")


@ve(4, 9)
def ban_do(p):
    p.fill(YY >= 0, "#4c2c20")
    for y in range(0, H, 27):
        p.fill((YY >= y) & (YY < y + 26), ("#5c3826", "#54321f", "#623e2a")[y // 27 % 3]), p.fill((YY >= y) & (YY < y + 1), "#84543a")
    p.sang_(306, 60, 150, "#ffbc5c", 0.5, 7)
    n = noise(H, W, 9, 3, 2)
    e = np.maximum(np.abs(XX - 162) / 134, np.abs(YY - 102) / 84) + (n - 0.5) * 0.05
    p.fill((np.maximum(np.abs(XX - 167) / 134, np.abs(YY - 108) / 84) + (n - 0.5) * 0.05) < 1, "#2a1610", 0.6)
    p.fill(e < 1.0, "#a87c44"), p.fill(e < 0.975, "#f0d8a0")
    q = noise(H, W, 34, 8, 2) + (BAY - 0.5) * 0.14
    p.fill((e < 0.975) & (q > 0.66), "#e0c084"), p.fill((e < 0.975) & (q < 0.24), "#fae8bc"), p.fill((e < 0.975) & (e > 0.90), "#d0a868", 0.6)
    for x in (108, 216):
        p.fill((np.abs(XX - x) < 1) & (e < 0.975), "#c49c60")
    p.fill((np.abs(YY - 102) < 1) & (e < 0.975), "#c49c60")
    I = "#7c4c2c"
    for x, y, s_ in ((60, 60, 13), (78, 66, 17), (100, 58, 14)):
        for k in range(int(s_)):
            p.fill((np.abs(np.abs(XX - x) - k * 0.8) < 0.8) & (np.abs(YY - y + s_ - k) < 0.8), I)
    for x, y in ((206, 52), (220, 46), (236, 54), (250, 48), (226, 62)):
        p.fill(np.abs(np.hypot(XX - x, YY - y) - 5) < 0.8, I), p.fill((np.abs(XX - x) < 0.8) & (YY > y + 5) & (YY < y + 10), I)
    for k in range(3):
        p.fill((np.abs(YY - 150 - k * 6 - 2.4 * np.sin(XX * 0.22 + k)) < 0.8) & (XX > 46) & (XX < 124), "#4c7c98")
    p.fill((np.abs(XX - 262) < 12) & (np.abs(np.abs(XX - 262) - 11) < 1) & (YY > 124) & (YY < 142), I), p.fill((np.abs((YY - 112) - np.abs(XX - 262) * 0.7) < 1) & (np.abs(XX - 262) < 16), I), p.fill((np.abs(YY - 141) < 1) & (np.abs(XX - 262) < 12), I)
    pts = dong([(252, 146, 1), (214, 128, 1), (176, 142, 1), (150, 112, 1), (166, 84, 1), (140, 74, 1)], 14)
    for i, (x, y, _) in enumerate(pts):
        if i % 3 < 2:
            p.fill(np.hypot(XX - x, YY - y) < 1.5, "#b8442c")
    for d in range(-9, 10):
        p.fill((np.abs(XX - 134 - d) < 1.6) & (np.abs(YY - 70 - d) < 1.6), "#d8302c"), p.fill((np.abs(XX - 134 - d) < 1.6) & (np.abs(YY - 70 + d) < 1.6), "#d8302c")
    for k in range(4):
        an = k * math.pi / 2
        for t in range(13):
            w = (13 - t) * 0.24
            p.fill((np.hypot(XX - 72 - math.sin(an) * t, YY - 118 + math.cos(an) * t) < w + 0.5), I if k else "#d8302c")
    p.fill((np.abs(XX - 316) < 11) & (YY > 66) & (YY < 104), "#c8b890"), p.fill((np.abs(XX - 316) < 9) & (YY > 66) & (YY < 104), "#fff8e4"), p.fill(np.hypot((XX - 316) / 24, (YY - 106) / 8) < 1, "#8c5c2c"), p.fill(np.hypot((XX - 316) / 21, (YY - 104) / 6) < 1, "#d8a048")
    lua_(p, 316, 64, 6, 2), p.sang_(316, 52, 30 + 2 * math.sin(p.q), "#fff0a0", 0.6, 4)
    p.mo_(0.5)


@ve(6, 8)
def giay_bay(p):
    p.troi(("#7cc0ec", "#9cd4f0", "#c4e8f0", "#ecf4dc"), 0, 120), p.may_(3, 6, 80, ("#d4e8f0", "#f0f8fa", "#ffffff"), 40, 0.50, 3.4)
    p.fill(YY >= 122, "#74c054")
    for x, n in ((50, "n/thu_vien"), (176, "n/tap_hoa"), (312, "n/buu_tram")):
        p.dan(h_(n), x, 146)
    p.fill(YY >= 146, "#c88468")
    for y in range(146, H, 7):
        for x in range(-(y // 7 % 2) * 9, W, 18):
            p.fill((XX >= x) & (XX < x + 17) & (YY >= y) & (YY < y + 6), ("#d8947a", "#cc886c", "#e0a084")[(x * 3 + y) % 3])
    r = rng(6)
    for i in range(17):
        x, y, s_, an = r.uniform(16, W - 16), r.uniform(14, 178), r.uniform(10, 25), r.uniform(-1.2, 1.2)
        x, y, an = x + 5 * math.cos(p.q + i), y + 5 * math.sin(p.q + i * 1.7), an + 0.16 * math.sin(p.q + i * 2.3)
        c, s = math.cos(an), math.sin(an)
        u, v = (XX - x) * c + (YY - y) * s, -(XX - x) * s + (YY - y) * c + 3 * np.sin((XX - x) * 0.2)
        m = (np.abs(u) < s_ * 0.62) & (np.abs(v) < s_ * 0.8)
        p.fill(nb(m), "#7c6c84"), p.fill(m, "#fffdf4"), p.fill(m & (u > s_ * 0.3), "#e4e0ec")
        for k in range(-3, 4):
            p.fill(m & (np.abs(v - k * s_ * 0.2) < 0.6) & (np.abs(u) < s_ * 0.44), "#8c84a0")
        for q in range(24):
            X, Y = int(x - 14 - q * 1.6), int(y + 6 * math.sin(q / 7 + i))
            if 0 <= X < W and 0 <= Y < H and q % 3:
                p.a[Y, X] = p.a[Y, X] * 0.5 + 127
    for _ in range(40):
        x, y = int(r.integers(W - 4)), int(r.integers(20, 190))
        p.a[y, x : x + 3] = C(("#94cc54", "#f0b04c", "#5c9c44")[int(r.integers(3))])
    p.dan(nguoi_("thu_", 2, 1 + p.t // 3 % 2, True), 128, 196)


@ve(4, 18)
def mat_chuong(p):
    p.troi(("#84b0dc", "#acc8e4", "#d8dce0", "#fce4c4", "#fcd8a4"), 0, 170), p.may_(5, 20, 130, ("#d0d8e4", "#e8ecec", "#fcf8ec"), 48, 0.48, 3.4), p.trang(88, 92, 24, "#fffbe8", "#ffe8b0", False)
    p.doi(150, "#7c9484", 9, 0.022, 4, "#6c8474")
    G = ("#e08860", "#b05440", "#7c3430", "#34141c")
    for x in (118, 292):
        p.fill((np.abs(XX - x) < 12) & (YY > 34), G[3]), p.fill((np.abs(XX - x) < 10) & (YY > 34), G[1]), p.fill((XX > x - 10) & (XX < x - 5) & (YY > 34), G[0]), p.fill((XX > x + 5) & (XX < x + 10) & (YY > 34), G[2])
    p.fill((XX > 92) & (XX < 318) & (YY > 42) & (YY < 62), G[3]), p.fill((XX > 94) & (XX < 316) & (YY > 44) & (YY < 60), G[1]), p.fill((XX > 94) & (XX < 316) & (YY > 44) & (YY < 48), G[0]), p.fill((XX > 94) & (XX < 316) & (YY > 55) & (YY < 60), G[2])
    roof = (YY < 36 - 8 * np.cos((XX - 205) * 0.028) + 6) & (YY > 6)
    p.fill((np.abs(XX - 205) < 132) & (YY > 14 - np.clip(np.abs(XX - 205) - 96, 0, 60) * 0.3) & (YY < 38 - np.clip(np.abs(XX - 205) - 96, 0, 60) * 0.42), G[3])
    for x in range(78, 334, 11):
        p.fill((np.abs(XX - x - 5) < 5) & (YY > 16) & (YY < 35 - max(0, abs(x - 205) - 96) * 0.4), "#c05c3c"), p.fill((np.abs(XX - x - 3) < 1.4) & (YY > 16) & (YY < 33 - max(0, abs(x - 205) - 96) * 0.4), "#f09468")
    p.fill((np.abs(XX - 205) < 3) & (YY > 60) & (YY < 72), "#2c1c24"), p.fill(np.abs(np.hypot(XX - 205, YY - 76) - 5) < 1.8, "#8c8498")  # the hook, and what is left of a rope
    for q in range(20):
        p.fill(np.hypot(XX - 205 - 3 * math.sin(q / 5) - q * 0.16 * math.sin(p.q), YY - 81 - q) < 2.4, ("#e8c890", "#b89058")[q // 2 % 2])
    for dx in (-3, 0, 3):
        p.fill((np.abs(XX - 206 - dx - 3.4 * math.sin(p.q)) < 0.8) & (YY > 100) & (YY < 108 + abs(dx)), "#e8c890")
    m = (np.abs(XX - 205) < 34 + np.clip(YY - 84, 0, 80) * 0.24) & (YY > 82) & (YY < 156)
    e = m & nb(~m)
    p.fill(e & ((XX + YY).astype(int) % 7 < 4), "#a86c4c", 0.8)  # where it used to be
    b = Nha(20, 16)
    k = "#1c1428"
    b.put(np.hypot((b.xx - 9) / 7, (b.yy - 9) / 5) <= 1, k), b.put(np.hypot(b.xx - 15, b.yy - 5) <= 3.4, k), b.R(18, 5, 2, 2, "#e8a040"), b.R(0, 8, 5, 3, k), b.R(8, 13, 1, 3, k), b.R(11, 13, 1, 3, k), b.R(15, 4, 1, 1, "#ffffff")
    p.dan(b.a, 256, 44)
    p.fill(YY >= 176, "#b4a090"), p.fill((YY >= 176) & (YY < 179), "#dcccb8")
    p.dan(nguoi_("ong_tu", 1), 178, 192), p.dan(toi_(1, 0), 226, 194)
    p.mo_(0.3)


# ------------------------------------------------------------------ what came of it
def to(n, k, mua=0):
    """A sprite k times as large."""
    a = n if isinstance(n, np.ndarray) else h_(n, mua)
    return cv2.resize(a, None, fx=k, fy=k, interpolation=cv2.INTER_NEAREST)


def dau(id_, k, cao=18, huong=0, lat=False):
    """The head of somebody, k times as large."""
    a = nguoi_(id_, huong, 0, lat) if id_ != "ta" else toi_(huong, 0, 0, 1, lat)
    y = int(np.nonzero(a[..., 3].any(1))[0][0])
    return to(a[y : y + cao], k)


def tia(p, x, y, l, c="#fff4c0", k=0.16, n=9, q=0.0, y1=H):
    """Rays going out from a light."""
    an = np.arctan2(YY - y, XX - x) + q
    d = np.hypot(XX - x, YY - y)
    p.fill((np.sin(an * n) > 0.35) & (d < l) & (YY < y1), c, k), p.fill((np.sin(an * n) > 0.35) & (d < l * 0.6) & (YY < y1), c, k)


@ve(2, 40)
def gio_yen(p):
    p.troi(("#7c9cc4", "#9cb8d4", "#d4d8d0", "#fce8b8", "#fcd890"), 0, 112)
    p.may_(5, -30, 74, ("#8c98b0", "#a8b4c8", "#c8d0dc"), 60, 0.44, 3.2)
    tia(p, 300, 62, 330, q=p.t * 0.03), p.sang_(300, 62, 50, "#fff4c8", 0.8, 5)
    p.doi(106, "#6c9c84", 9, 0.022, 4, "#5c8c74"), p.dan(h_("n/nha_minh1.0"), 70, 132)
    p.fill(YY >= 122, "#8cc060"), p.fill(YY >= 134, "#b8845c")
    for j in range(5):
        p.fill((YY >= 136 + j * j * 3 + j * 8) & (YY < 139 + j * j * 3 + j * 10), "#9c6c48")
    r = rng(8)
    for j in range(4):  # everything lies down one way
        for i in range(12 - j):
            x, y, s_ = 14 + i * (30 + j * 6) + r.uniform(-5, 5), 140 + j * j * 3.4 + j * 9, 1 + j // 2
            a = lech(to(("v/vuon_bap", "v/vuon_ca_chua", "v/vuon_bap_cai")[(i + j) % 3], s_), 11 * s_)
            p.dan(a[a.shape[0] // 5 :], x, y)
    for x, y, an in ((40, 176, 0.5), (130, 188, -0.3), (232, 160, 0.2), (322, 182, -0.6)):  # branches
        for t in np.linspace(-20, 20, 90):
            p.fill(np.hypot(XX - x - t * math.cos(an), YY - y - t * math.sin(an) * 0.6) < 1.8, "#6c4430")
        for t in (-9, 3, 12):
            p.fill(np.hypot((XX - x - t * math.cos(an)) / 7, (YY - y - t * math.sin(an) * 0.6 + 4) / 4) < 1, "#5c9c48")
    a = Image.fromarray(h_("v/rao")).rotate(38, expand=True, resample=0)
    for x, y in ((206, 142), (236, 138), (262, 144)):
        p.dan(to(np.array(a), 2), x, y)
    d = np.hypot((XX - 180) / 21, (YY - 183 - (XX - 180) * 0.12) / 8.5)  # and one sandal
    p.fill(np.hypot((XX - 182) / 24, (YY - 189) / 6) < 1, "#7c5438", 0.6), p.fill(d < 1.08, "#3c2434"), p.fill(d < 0.94, "#e8604c"), p.fill((d < 0.94) & (YY < 180 + (XX - 180) * 0.12), "#f88c70")
    for s_ in (-1, 1):
        for t in np.linspace(0, 1, 40):
            p.fill(np.hypot(XX - 188 + 17 * t, YY - 183 + s_ * 7 * t - 7 * math.sin(t * 3)) < 1.6, "#fff0c0")


@ve(4, 11)
def ganh_nuoc(p):
    p.troi(("#4c3c78", "#8c5488", "#e0787c", "#fca468", "#ffd47c", "#ffe8a0"), 0, 150)
    p.trang(262, 96, 34, "#fff4c4", "#ffb86c", False)
    p.may_(9, 20, 90, ("#c8688c", "#f08c84", "#ffb488"), 46, 0.52, 4)
    p.doi(138, "#7c4470", 10, 0.02, 4, "#6c3c64")
    k = "#24183c"
    m = YY > 176 - np.clip(XX - 40, 0, 400) * 0.22 + 2 * np.sin(XX * 0.05)
    p.fill(m, k)
    for j in range(6):  # tea, row above row
        l = 186 - np.clip(XX - 40, 0, 400) * 0.22 + j * 9 + 2.4 * np.sin(XX * 0.32 + j)
        p.fill((np.abs(YY - l) < 1.5), "#3c2850")
    p.dan(h_("n/nha_ba_voi"), 306, 130, den=k), p.fill((np.abs(XX - 292) < 4) & (np.abs(YY - 112) < 5), "#ffe08c"), p.sang_(292, 112, 13, "#ffc060", 0.5, 3)
    g = Nha(110, 66)
    s = round(1.5 * math.sin(p.q))
    b = to(toi_(3 if False else 2, 1 + p.t % 2, 0, 1, True), 1)
    a = b[..., 3] > 0
    yy, xx = np.nonzero(a)
    g.a[yy + 20, xx + 40] = (*C(k), 255)
    for t in np.linspace(-1, 1, 240):  # the pole bends under its load
        g.put(np.hypot(g.xx - 55 - t * 42, g.yy - 29 - 7 * t * t - s * (abs(t) - 0.5)) < 1.5, k)
    for x in (13, 97):
        g.put((np.abs(g.xx - x) < 1) & (g.yy > 36 + s) & (g.yy < 46 + s), k), g.put((np.abs(g.xx - x) < 9 - np.clip(g.yy - 46 - s, 0, 14) * 0.2) & (g.yy >= 46 + s) & (g.yy < 59 + s), k), g.put((np.abs(g.xx - x) < 8) & (g.yy == 47 + s), "#ffc88c")
    p.dan(g.a, 152, 154)
    for i in range(3):
        y = 160 - (152 - 45) * 0 + i * 5 + (p.t * 3) % 6
        p.fill(np.hypot(XX - 195 - i * 3, YY - y + 6) < 1.2, "#ffd8a0")
    for x in (60, 80):
        p.dan(h_("v/chum_nuoc"), x, 178, den=k)


@ve(4, 12)
def day_gieng(p):
    """From the bottom of the well."""
    cx, cy = 180, 58
    d = np.hypot(XX - cx, (YY - cy) * 1.12)
    an = np.arctan2(YY - cy, XX - cx)
    p.fill(YY >= 0, "#140e1c")
    R = 34
    G = ("#8c6c54", "#745848", "#5c443c", "#483432", "#36262a", "#281c24", "#1c141c", "#140e18")
    for i in range(11):  # course upon course of stone
        r1 = R * 1.24**i
        m = (d >= r1) & (d < r1 * 1.24)
        c = G[min(7, i)]
        p.fill(m, c)
        n = 16
        p.fill(m & (np.abs(((an / 6.2832 * n + (i % 2) * 0.5) % 1) - 0.5) > 0.47), tone_k(c, -0.18)), p.fill(m & (d < r1 * 1.035), tone_k(c, 0.22)), p.fill(m & (d > r1 * 1.21), tone_k(c, -0.2))
    m = d < R
    p.fill(m, "#8cd0f4"), p.fill(m & (YY > cy + 8), "#b8e4f8"), p.fill(np.hypot((XX - cx + 12) / 13, (YY - cy + 6) / 5) < 1, "#ffffff"), p.sang_(cx, cy, 62, "#d8f0ff", 0.34, 4)
    for id_, x in (("chu_da", cx - 17), ("tung", cx + 17)):  # they look down
        a = nguoi_(id_, 0)[:22]
        p.dan(a, x, cy + 31, toi="#203850", m=0.45)
    p.fill(m & (d > R - 2), "#5c443c")
    x0 = cx + 2 * math.sin(p.q)
    p.fill((np.abs(XX - cx - (x0 - cx) * (YY - cy) / 60) < 1.4) & (YY > cy - 34) & (YY < 116), "#d8b884")
    b = (np.abs(XX - x0) < 12 - np.clip(YY - 116, 0, 20) * 0.2) & (YY >= 116) & (YY < 132)
    p.fill(nb(b), "#281810"), p.fill(b, "#a86c40"), p.fill(b & (XX < x0 - 5), "#d09458"), p.fill(b & (np.abs(YY - 121) < 1.4), "#585c70")
    p.fill((np.abs(np.hypot(XX - x0, YY - 116) - 11) < 1) & (YY < 116), "#585c70")
    w = YY > 184 + 1.6 * np.sin(XX * 0.12 + p.q)
    p.fill(w, "#1c3c5c"), p.fill(w & (np.sin(XX * 0.2 + YY * 1.7 + p.q) > 0.55), "#5ca4d0"), p.fill(w & (np.abs(XX - cx) < 26) & (np.sin(XX * 0.3 + YY + p.q * 2) > 0), "#b8e4f8")
    p.sang_(130, 158, 46, "#ffc060", 0.5, 5)
    p.dan(to(toi_(1, 0, 0, 1), 2), 156, 198), p.fill((np.abs(XX - 124) < 5) & (np.abs(YY - 166) < 7), "#3c2418"), p.fill((np.abs(XX - 124) < 3) & (np.abs(YY - 166) < 5), "#ffe890")
    r = rng(5)
    for _ in range(26):  # drops
        x, y = int(r.integers(20, W - 20)), int((r.integers(0, 190) + p.t * 47) % 190)
        p.fill((np.abs(XX - x) < 0.8) & (YY >= y) & (YY < y + 4), "#8cc8e8", 0.6)
    p.mo_(0.5)


@ve(4, 14)
def bac_cau(p):
    p.troi(("#7488b0", "#a49cb8", "#e0b4a8", "#fcd4a4", "#ffe8b8"), 0, 112), p.may_(6, 0, 80, ("#c0a8bc", "#e4c4bc", "#fce0c8"), 44, 0.5, 3.6)
    p.doi(98, "#5c7c78", 10, 0.022, 4, "#507068")
    p.fill(YY >= 112, "#4c7c94")
    for y in range(114, H, 3):
        p.fill((YY == y) & (np.sin(XX * (0.2 - (y - 112) * 0.0011) + y * y * 0.31 + p.q) > 0.35), "#8cb4bc")
        p.fill((YY == y) & (np.abs(XX - 262 - 7 * np.sin(y * 0.8 + p.q)) < 16 + (y - 112) * 0.2), "#fce0b0", 0.7)
    for x, s_ in ((0, 1), (W, -1)):
        m = (np.abs(XX - x) < 70 + 5 * np.sin(YY * 0.2) + (YY - 120) * 0.35) & (YY > 118)
        p.fill(m, "#3c5c3c"), p.fill(m & (YY < 122), "#6c9c50"), p.fill(m & (YY > 132), "#6c4c38")
    G = ("#f0b878", "#c08850", "#8c5834", "#3c2018")
    for x in (92, 146, 214, 268):  # piers
        p.fill((np.abs(XX - x) < 6) & (YY > 96) & (YY < 176), G[3]), p.fill((np.abs(XX - x) < 4) & (YY > 96) & (YY < 174), G[1]), p.fill((XX > x - 4) & (XX < x - 1) & (YY > 96) & (YY < 174), G[0])
        p.fill((np.abs(XX - x) < 11) & (np.abs(YY - 175) < 1.4), "#d8f0f0", 0.8)
    for x0, x1 in ((40, 152), (208, 322)):  # what is laid already
        p.fill((XX > x0) & (XX < x1) & (YY > 100) & (YY < 113), G[3])
        for x in range(x0 + 1, x1 - 8, 9):
            p.fill((XX >= x) & (XX < x + 8) & (YY > 101) & (YY < 112), G[1] if x // 9 % 3 else G[0]), p.fill((XX >= x) & (XX < x + 8) & (YY > 109) & (YY < 112), G[2])
    q = np.zeros((H, W), np.uint8)
    d = round(1.4 * math.sin(p.q))
    cv2.line(q, (128, 74 + d), (232, 80 - d), 1, 11), p.fill(q > 0, G[3])
    q[:] = 0
    cv2.line(q, (129, 74 + d), (231, 80 - d), 1, 8), p.fill(q > 0, G[1]), p.fill((q > 0) & ~(sh(q > 0, 0, 2)), G[0])
    for id_, x, h, l in (("chu_xoan", 122, 2, True), ("kien", 238, 2, False)):
        p.dan(nguoi_(id_, h, 0, l), x, 102)
    p.dan(toi_(2, 0, 0, 1), 262, 102), p.dan(nguoi_("canh", 0), 66, 102), p.dan(h_("v/dong_go"), 306, 102)


@ve(4, 16)
def dap_rom(p):
    """The field under its blankets."""
    p.troi(DEM, 0, 130), p.sao(170, 100), p.trang(80, 44, 21)
    p.doi(112, "#26386c", 9, 0.024, 6, "#1e2e5c"), p.dan(h_("n/nha_minh1.0"), 284, 132, toi="#1c2c5c", m=0.5)
    for x, y in ((276, 117), (306, 117)):
        p.sang_(x - 2, y, 14, "#ffc868", 0.6, 3)
    p.fill(YY >= 126, "#2c3c6c")
    for j in range(6):
        y = 132 + j * 6 + j * j * 1.9
        s_ = 5 + j * 2.4
        for i in range(-1, int(W / (s_ * 4)) + 2):
            x = i * s_ * 4.3 + (j % 2) * s_ * 2
            d = np.hypot((XX - x) / (s_ * 2.0), (YY - y) / s_)
            m = (d < 1) & (YY < y + s_ * 0.35)
            p.fill(nb(m), "#2c2444"), p.fill(m, "#c09448"), p.fill(m & (YY < y - s_ * 0.35), "#ecc464"), p.fill(m & (YY > y + s_ * 0.02), "#8c6440")
            for k in range(int(9 + s_)):  # straw is laid every way
                u, v, an = x + p.r.uniform(-1.8, 1.8) * s_, y - p.r.uniform(-0.2, 0.9) * s_, p.r.uniform(-0.7, 0.7)
                c = ("#fff0b0", "#8c6440", "#ffe08c")[k % 3]
                for t in np.arange(-s_ * 0.5, s_ * 0.5, 0.7):
                    X, Y = int(u + t * math.cos(an)), int(v + t * math.sin(an))
                    if 0 <= X < W and 0 <= Y < H and m[Y, X]:
                        p.a[Y, X] = C(c)
    r = rng(3)
    for i in range(40):  # and the frost comes for nothing
        x, y = int(r.integers(W)), int((r.integers(0, H) + p.t * 9) % H)
        if (i + p.t) % 3:
            p.a[y, x] = C("#e4f0ff")
            if i % 4 == 0 and 0 < x < W - 1 and 0 < y < H - 1:
                for X, Y in ((x - 1, y), (x + 1, y), (x, y - 1), (x, y + 1)):
                    p.a[Y, X] = C("#a8c0ec")
    p.mo_()


def ngoi(p, id_, x, y, k="#241c34", lat=False, m=0.5, toi="#ff9c50"):
    """Somebody sitting on the ground, seen in the light of a fire."""
    a = toi_(2, 0, 0, 1, lat) if id_ == "ta" else nguoi_(id_, 2, 0, lat)
    a = np.concatenate([a[:30], a[36:]])
    p.fill(np.hypot((XX - x) / 14, (YY - y) / 3) < 1, k, 0.5), p.dan(a, x, y, toi=toi, m=0.16)


@ve(4, 8)
def bon_lua(p):
    p.troi(("#0c1238", "#141c4c", "#1e2a64", "#2c3870", "#44406c"), 0, 130), p.sao(210, 104), p.trang(60, 40, 15)
    p.doi(112, "#1c284c", 9, 0.024, 4, "#161f3e"), p.fill(YY >= 124, "#38304c")
    for x, y, r_ in ((70, 130, 7), (292, 130, 7), (24, 160, 13)):
        p.sang_(x, y - 6, r_ * 7, "#ff9c48", 0.6, 5), lua_(p, x, y, r_, int(x)), p.fill((np.abs(XX - x) < r_ * 1.5) & (np.abs(YY - y - 2) < r_ * 0.25), "#2c1820")
    for j in range(4):
        y = 134 + j * 7 + j * j * 3
        for i in range(16):
            x = 8 + i * (23 + j * 3) + (j % 2) * 9
            if abs(x - 200) > 66 or j < 2:
                p.dan(to("v/vuon_cai_thao", 1 + (j > 2)), x, y, toi="#5c3848", m=0.42)
    p.sang_(206, 160, 116, "#ff9040", 0.7, 7), lua_(p, 206, 170, 21, 9)
    for x, an in ((190, 0.3), (222, -0.3), (206, 0.0)):
        q = np.zeros((H, W), np.uint8)
        cv2.line(q, (int(x - 17), int(173 + an * 10)), (int(x + 17), int(173 - an * 10)), 1, 5), p.fill(q > 0, "#3c2018")
    ngoi(p, "ong_mat", 146, 182, lat=True), ngoi(p, "ba_phan", 118, 176, lat=True), ngoi(p, "canh", 264, 180), ngoi(p, "bac_nho", 292, 174), ngoi(p, "ta", 238, 192)
    r = rng(30 + p.t)
    for _ in range(46):
        x, y = int(r.normal(206, 26)), int(r.uniform(30, 140))
        if 0 <= x < W:
            p.a[y, x] = C(("#ffd060", "#ff8c38")[int(r.integers(2))])
    p.mo_()


@ve(2, 30)
def che_da(p):
    p.fill(YY >= 0, "#f8d8a0")
    for x in range(0, W, 24):
        p.fill((XX >= x) & (XX < x + 12), "#fce4b8")
    p.fill((YY > 12) & (YY < 22), "#d85048")
    for x in range(0, W, 20):
        p.fill((np.hypot(XX - x - 10, (YY - 22) * 1.2) < 10) & (YY >= 22), "#d85048" if x // 20 % 2 else "#fff4e4")
    for i, id_ in enumerate(("nep", "te", "cua", "be_", "vai_", "nhep")):  # chins on the table
        p.dan(dau(id_, 3, 15), 32 + i * 59, 116 + (i % 2) * 5 - (p.t if i % 2 else 1 - p.t) * 2)
    p.fill(YY >= 110, "#b87848"), p.fill((YY >= 110) & (YY < 115), "#e8b078"), p.fill((YY > 128) & (YY < 130), "#9c6038"), p.fill((YY > 158) & (YY < 160), "#9c6038")
    x, y = 180, 152
    bow = (np.abs(XX - x) < 62 - np.clip(YY - y, 0, 60) * 0.02 * (YY - y)) & (YY >= y) & (YY < y + 38)
    p.fill(np.hypot((XX - x) / 58, (YY - y - 40) / 8) < 1, "#7c4c30", 0.5)
    p.fill(nb(bow), "#34507c"), p.fill(bow, "#f0f8ff"), p.fill(bow & (np.abs(YY - y - 14) < 3), "#5c94d8"), p.fill(bow & (XX > x + 24), "#ccdcf0")
    top = np.hypot((XX - x) / 62, (YY - y) / 13)
    p.fill(top < 1.04, "#34507c"), p.fill(top < 0.98, "#ffffff"), p.fill(top < 0.90, "#fff8e8")
    r = rng(6)
    for _ in range(26):  # ice from the sky
        an, q = r.uniform(0, 6.28), r.uniform(0, 1) ** 0.6
        X, Y, s_ = x + math.cos(an) * q * 46, y - 6 + math.sin(an) * q * 8 - (1 - q) * 14, r.uniform(5, 10)
        d = np.hypot(XX - X, YY - Y)
        p.fill(d < s_ + 1, "#8cb8dc"), p.fill(d < s_, "#e4f4fc"), p.fill(np.hypot(XX - X + s_ * 0.3, YY - Y + s_ * 0.35) < s_ * 0.4, "#ffffff")
    for _ in range(60):  # beans
        an, q = r.uniform(0, 6.28), r.uniform(0.2, 1) ** 0.6
        X, Y = x + math.cos(an) * q * 52, y + math.sin(an) * q * 9
        p.fill(np.hypot((XX - X) / 2.6, (YY - Y) / 1.8) < 1, ("#e8c84c", "#a8c84c", "#c87848")[int(r.integers(3))])
    q = np.zeros((H, W), np.uint8)
    cv2.line(q, (214, 150), (258, 104), 1, 6), p.fill(q > 0, "#4c5870")
    q[:] = 0
    cv2.line(q, (214, 150), (257, 105), 1, 3), p.fill(q > 0, "#e4ecf4")
    for i in range(3):
        p.fill((np.hypot(XX - 128 - i * 50, YY - 138 + i % 2 * 14 - p.t * 3) < 1.6), "#ffffff")
    p.mo_(0.1, "#8c4c24")


@ve(4, 15)
def tren_tau(p):
    """A girl at the rail, and far away the only tree she has a letter from."""
    p.troi(("#5cb0ec", "#84c8f4", "#b0e0f8", "#e0f4f8"), 0, 104), p.may_(8, 10, 88, ("#d0e8f4", "#eef8fc", "#ffffff"), 48, 0.47, 3)
    p.fill(YY >= 98, "#3c8cc4")
    for y in range(100, 170, 3):
        p.fill((YY == y) & (np.sin(XX * (0.26 - (y - 98) * 0.0016) + y * y * 0.43 + p.q) > 0.42), "#8cd0ec")
    s = Nha(110, 30)  # the coast
    s.put(s.yy > 22 + 2 * np.sin(s.xx * 0.1), "#7cb478"), s.put(s.yy > 26, "#e8d8a0"), s.put(np.hypot((s.xx - 62) / 15, (s.yy - 11) / 9) < 1, "#3c8450"), s.put(np.hypot((s.xx - 58) / 9, (s.yy - 8) / 5) < 1, "#5cac5c"), s.R(60, 18, 4, 6, "#6c4c38"), s.B(28, 18, 10, 7, "#f8ecd0", "#a85c48"), s.R(27, 15, 12, 3, "#c8583c")
    p.dan(s.a, 76, 101)
    d = round(1.5 * math.sin(p.q))
    G = ("#f0b878", "#c08850", "#8c5834", "#3c2018")
    p.fill(YY >= 168 + d, G[3]), p.fill(YY >= 170 + d, G[1])
    for x in range(-20, W, 33):
        p.fill((np.abs(XX - x - (YY - 170) * (x - 180) * 0.012) < 0.8) & (YY >= 171 + d), G[2])
    for x in range(8, W, 44):
        p.fill((np.abs(XX - x) < 4) & (YY > 134 + d) & (YY < 172 + d), G[3]), p.fill((np.abs(XX - x) < 2.4) & (YY > 135 + d) & (YY < 171 + d), G[1])
    p.fill((YY > 130 + d) & (YY < 139 + d), G[3]), p.fill((YY > 131 + d) & (YY < 137 + d), G[0]), p.fill((YY > 135 + d) & (YY < 138 + d), G[1])
    p.fill((np.abs(XX - 316) < 9), G[3]), p.fill((np.abs(XX - 316) < 7), G[1]), p.fill((XX > 309) & (XX < 313), G[0])  # the mast
    for q in range(120):
        p.fill(np.hypot(XX - 306 + q * 0.9, YY - 6 - q * 1.05) < 1.3, "#d8c08c")
    m = (XX > 262) & (YY < 80 - (XX - 262) * 0.1) & (XX < 308)
    p.fill(m, "#fff4dc"), p.fill(m & (XX > 290), "#e4d4b8"), p.fill(m & (np.abs(YY - 40) < 1), "#d0b890")
    a = to(nguoi_("con_gai.thu_.lon", 1), 2)
    p.dan(a, 168, 196 + d)
    p.fill((np.hypot((XX - 196) / 5, (YY - 128 - d) / 5) < 1), "#f8c8a4")
    for t in np.linspace(0, 1, 60):  # the leaf
        x, y, w = 197 + 13 * t, 127 + d - 27 * t, 9 * math.sin(math.pi * min(1, t * 0.95 + 0.05))
        p.fill((np.abs(YY - y - (XX - x) * 0.5) < 1.2) & (np.abs(XX - x) < w), "#3c7c3c" if t > 0.94 or t < 0.06 else "#7ccc58"), p.fill(np.hypot(XX - x, YY - y) < 1.1, "#d8f4a0")
    c = Nha(26, 40)  # and a tin with something in it
    c.B(5, 22, 16, 16, "#c8ccd8", "#4c5068"), c.R(7, 24, 3, 12, "#f4f8ff"), c.R(6, 28, 14, 5, "#d85048"), c.R(12, 12, 2, 11, "#4c9c48"), c.put(np.hypot((c.xx - 7) / 6, (c.yy - 11) / 3.4) < 1, "#8cdc60"), c.put(np.hypot((c.xx - 19) / 6, (c.yy - 9) / 3.4) < 1, "#6cc050"), c.R(12, 6, 2, 5, "#8cdc60")
    p.dan(c.a, 120, 172 + d), p.dan(nguoi_("song_", 2, 0), 250, 184 + d)


@ve(2, 26)
def hu_bau(p):
    p.fill(YY >= 0, "#6c4430")
    n = noise(H, W, 24, 4, 3) + (BAY - 0.5) * 0.12
    p.fill(n > 0.58, "#7c5038"), p.fill(n > 0.72, "#8c5c40"), p.fill(n < 0.30, "#5c3828")
    d = np.hypot((XX - 180) / 158, (YY - 108) / 92) + (noise(H, W, 18, 9, 2) - 0.5) * 0.14
    p.fill(d < 1.0, "#4c2c24"), p.fill(d < 0.92, "#3a2220"), p.fill(d < 0.6, "#2c1a1c")
    p.sang_(180, 104, 130, "#ffc858", 0.62 + p.t * 0.05, 7)
    r = rng(5)
    J = ("#e8a070", "#b86c48", "#8c4834", "#3c1c1c")
    m = (np.hypot((XX - 150) / 62, (YY - 118) / 58) < 1)
    p.fill(nb(nb(m)), J[3]), p.fill(m, J[1]), p.fill(m & (np.hypot((XX - 132) / 50, (YY - 102) / 46) < 0.8), J[0]), p.fill(m & (np.hypot((XX - 138) / 58, (YY - 106) / 54) > 1), J[2])
    for y in (96, 104):
        p.fill(m & (np.abs(YY - y - 3 * np.sin(XX * 0.2)) < 1), J[2])
    nk = np.hypot((XX - 150) / 34, (YY - 70) / 15)
    p.fill(nk < 1.1, J[3]), p.fill(nk < 1.0, J[0]), p.fill(nk < 0.8, "#2c1418"), p.fill((nk < 0.8) & (YY > 66), "#f8c840")
    def xu(x, y, s_, to_):
        q = np.hypot(XX - x, (YY - y) * (1.0 if to_ else 1.9)) / s_
        p.fill(q < 1.16, "#5c3410"), p.fill(q < 1, "#f8c840"), p.fill((q < 1) & (YY < y - s_ * 0.2), "#fff0a0"), p.fill((np.abs(XX - x) < s_ * 0.26) & (np.abs(YY - y) < s_ * (0.26 if to_ else 0.14)), "#5c3410")
    for _ in range(60):
        an, q = r.uniform(0, 6.28), r.uniform(0.2, 1.0)
        x, y = 196 + math.cos(an) * q * 84, 162 + math.sin(an) * q * 25
        xu(x, y, r.uniform(5, 8), r.random() < 0.4)
    for _ in range(9):
        xu(150 + r.uniform(-20, 20), 68 + r.uniform(-4, 5), 6, False)
    x, y = 262, 122  # a drum of bronze
    b = (np.abs(XX - x) < 34 - 9 * np.exp(-(((YY - y - 10) / 9.0) ** 2))) & (YY > y - 14) & (YY < y + 32)
    p.fill(nb(b), "#1c2c28"), p.fill(b, "#4c8c74"), p.fill(b & (XX < x - 14), "#8cc8a0"), p.fill(b & (XX > x + 18), "#2c5c50"), p.fill(b & ((YY - y).astype(int) % 7 == 0), "#2c5c50")
    t = np.hypot((XX - x) / 37, (YY - y + 14) / 14)
    p.fill(t < 1.06, "#1c2c28"), p.fill(t < 0.99, "#6cac8c"), p.fill((np.abs(t - 0.78) < 0.05) | (np.abs(t - 0.48) < 0.05), "#2c5c50"), p.fill((t < 0.36) & (np.sin(np.arctan2((YY - y + 14) * 2.6, XX - x) * 12) > 0), "#e8d070"), p.fill(t < 0.14, "#fff4b0")
    q = np.zeros((H, W), np.uint8)  # his letter
    cv2.fillPoly(q, [np.array([(36, 126), (96, 112), (112, 168), (50, 184)])], 1)
    p.fill(nb(q > 0), "#3c2418"), p.fill(q > 0, "#fff0c8")
    for i in range(6):
        for u in range(44):
            X, Y = 46 + i * 2.4 + u, 131 + i * 8 - u * 0.23 + 1.3 * math.sin(u * 1.3 + i)
            if i < 5 or u < 24:
                p.a[int(Y), int(X)] = C("#5c4030")
    for x, y in ((206, 146), (120, 60), (262, 102), (170, 168))[p.t :: 2]:  # glints
        for k in range(-6, 7):
            p.fill((np.hypot(XX - x - k, YY - y) < 1.0) | (np.hypot(XX - x, YY - y - k) < 1.0), "#ffffff")
    p.mo_(0.5)


@ve(4, 13)
def chin_ho(p):
    """Nine holes."""
    p.troi(DEM, 0, 116), p.sao(140, 90), p.trang(296, 40, 21)
    p.doi(98, "#26386c", 9, 0.024, 6, "#1e2e5c"), p.fill(YY >= 108, "#34446c")
    n = noise(H, W, 20, 6, 2) + (BAY - 0.5) * 0.14
    p.fill((YY >= 108) & (n > 0.6), "#3c5074")
    p.dan(h_("v/cay_da"), 60, 126, toi="#1a2650", m=0.62)
    k = 0
    for y, l, s_ in ((122, (150, 214, 280), 13), (146, (112, 196, 286), 19), (180, (74, 186, 300), 27)):
        for x in l:
            k += 1
            d = np.hypot((XX - x) / (s_ * 1.55), (YY - y) / (s_ * 0.5))
            h = np.hypot((XX - x - s_ * 1.7) / (s_ * 0.95), (YY - y + 1) / (s_ * 0.62))
            p.fill((h < 1.06) & (YY < y + s_ * 0.24), "#1c1c34"), p.fill((h < 0.96) & (YY < y + s_ * 0.2), "#6c5c64"), p.fill((h < 0.9) & (YY < y - s_ * 0.24), "#948088")
            p.fill(d < 1.1, "#5c5468"), p.fill(d < 0.98, "#141428")
            if k == 8:  # there they are
                p.sang_(x, y - 6, s_ * 2.4, "#ffc058", 0.7 + 0.04 * p.t, 6)
                a, b = nguoi_("ong_hao", 0)[: 24 + p.t % 2 * 2], nguoi_("kim", 0)[:24]
                p.dan(a, x - 13, y + 6), p.dan(b, x + 15, y + 6)
                p.fill((d < 1.1) & (YY > y + s_ * 0.26), "#5c5468"), p.fill((d < 0.98) & (YY > y + s_ * 0.30), "#40354c")
                for i in range(6):
                    p.fill(np.hypot(XX - x - 26 - i * 5, YY - y + 20 + 16 * math.sin(i * 0.6 + p.t * 0.5)) < 1.8, "#948088")
    for x, y in ((246, 172), (120, 168)):
        q = np.zeros((H, W), np.uint8)
        cv2.line(q, (x, y), (x + 9, y - 24), 1, 3), p.fill(q > 0, "#8c6848"), p.fill(np.hypot((XX - x + 1) / 5, (YY - y - 2) / 6) < 1, "#a0a8c0")
    p.mo_()


@ve(6, 9)
def nau_dem(p):
    """Somebody cooks who knows how."""
    p.fill(YY >= 0, "#5c3830")
    for y in range(0, 142, 16):
        p.fill((YY >= y) & (YY < y + 15), ("#6c4436", "#64402f", "#724a3a")[y // 16 % 3]), p.fill((YY >= y) & (YY < y + 1), "#84563f")
    p.fill((XX > 26) & (XX < 104) & (YY > 22) & (YY < 90), "#2c1a1c"), p.fill((XX > 31) & (XX < 99) & (YY > 27) & (YY < 85), "#1c2c54")
    r = rng(40 + p.t)
    for _ in range(46):
        x, y = int(r.integers(31, 97)), int(r.integers(27, 78))
        p.fill((np.abs(XX - x + (YY - y) * 0.3) < 0.7) & (YY >= y) & (YY < y + 8) & (XX > 31) & (XX < 99), "#7c9cd0")
    p.fill(((np.abs(XX - 65) < 2) | (np.abs(YY - 56) < 2)) & (XX > 31) & (XX < 99) & (YY > 27) & (YY < 85), "#2c1a1c")
    p.fill(YY >= 142, "#8c5c40")
    for y in range(142, H, 14):
        p.fill((YY >= y) & (YY < y + 1), "#6c4430")
    p.sang_(236, 128, 160, "#ff9c48", 0.62 + 0.03 * math.sin(p.q), 8)
    p.fill((XX > 170) & (XX < 326) & (YY > 100) & (YY < 164), "#3c2424"), p.fill((XX > 173) & (XX < 323) & (YY > 103) & (YY < 161), "#a86850"), p.fill((XX > 173) & (XX < 323) & (YY > 103) & (YY < 110), "#d89070")
    for y in range(110, 161, 9):
        for x in range(173 + (y // 9 % 2) * 9, 323, 18):
            p.fill((np.abs(XX - x) < 0.8) & (YY > y) & (YY < y + 9), "#7c4438")
        p.fill((XX > 173) & (XX < 323) & (YY == y), "#7c4438")
    p.fill((XX > 268) & (XX < 306) & (YY > 124) & (YY < 160), "#2c1418"), lua_(p, 287, 158, 12, 4)
    for x, w in ((286, 30), (212, 22)):  # pots
        m = (np.abs(XX - x) < w - np.clip(YY - 96, 0, 20) * 0.35) & (YY > 76) & (YY < 102)
        p.fill(nb(m), "#1c1824"), p.fill(m, "#4c4858"), p.fill(m & (XX < x - w * 0.5), "#8c88a0"), p.fill(np.hypot((XX - x) / (w + 2), (YY - 76) / 6) < 1, "#1c1824"), p.fill(np.hypot((XX - x) / (w - 1), (YY - 76) / 4.4) < 1, "#f0c888")
        for i in range(4):
            for q in range(70):
                X, Y = x - 14 + i * 9 + 6 * math.sin(q / 11 + i * 1.9 + p.q), 72 - q
                p.fill(np.hypot(XX - X, YY - Y) < 2.6 + q * 0.09, "#fff4e4", max(0, 0.09 - q * 0.0011))
    a = to(nguoi_("khach_la", 1), 3)
    p.dan(a, 230, 197, k=0.5, den="#ffb060"), p.dan(a, 232, 196, toi="#ffa850", m=0.12)
    q = np.zeros((H, W), np.uint8)
    cv2.line(q, (262, 134), (282 + round(3 * math.cos(p.q)), 74), 1, 4), p.fill(q > 0, "#c8945c")
    p.dan(to(toi_(2, 0, 1, 1, False), 2), 118, 194)
    p.fill((XX > 26) & (XX < 96) & (YY > 164), "#3c2424"), p.fill((XX > 28) & (XX < 94) & (YY > 166), "#b87c50"), p.fill((XX > 28) & (XX < 94) & (YY > 166) & (YY < 170), "#e0a878")
    for x in (44, 74):
        m = (np.abs(XX - x) < 12 - np.clip(YY - 156, 0, 12) * 0.5) & (YY > 155) & (YY < 166)
        p.fill(nb(m), "#34507c"), p.fill(m, "#ffffff"), p.fill(np.hypot((XX - x) / 11, (YY - 155) / 3) < 1, "#fff0c8")
    p.mo_(0.5)


@ve(6, 12)
def ao_trang(p):
    """In the moonlight everything has a shadow. Everything but her."""
    p.troi(DEM + ("#5868a0",), 0, 124), p.sao(150, 104), p.trang(180, 56, 40, "#fff8dc", "#8c9ce8")
    p.doi(112, "#26386c", 9, 0.024, 9, "#1e2e5c"), p.fill(YY >= 122, "#3c5480")
    for j in range(5):
        y = 126 + j * 6 + j * j * 2.2
        p.fill((YY >= y) & (YY < y + 1.4 + j), "#34486f")
    for x, n in ((34, "v/cay_dam0"), (330, "v/cay_dam1"), (280, "v/cay_non0")):
        a = h_(n)
        for t in range(46):  # its shadow comes towards us
            w = a.shape[1] * (0.18 if t < 14 else 0.46) * (1 + t * 0.012)
            p.fill((np.abs(XX - x - (x - 180) * t * 0.010) < w) & (YY == 138 + t), "#1c2a54", 0.55)
        p.dan(a, x, 140, toi="#1a2856", m=0.6)
    for x in (92, 122):
        for t in range(40):
            p.fill((np.abs(XX - x - (x - 180) * t * 0.012) < 3 + t * 0.05) & (YY == 146 + t), "#1c2a54", 0.55)
        p.dan(h_("v/coc_rao"), x, 148, toi="#1a2856", m=0.5)
    me = to(toi_(2, 0, 0, 1, True), 2)
    m = np.array(Image.fromarray(me).resize((60, 46), 0))[::-1]
    p.dan(m, 122, 234, k=0.55, den="#141e44"), p.dan(me, 128, 192, toi="#243468", m=0.22)
    p.sang_(232, 142, 62, "#d8e4ff", 0.5, 6), p.dan(to(nguoi_("co_trang", 2, 0), 2), 232, 188)
    r = rng(8)
    for _ in range(20):
        x, y, f = int(r.integers(W)), int(r.integers(70, 190)), r.uniform(0, 6.28)
        k = 0.5 + 0.5 * math.sin(p.q + f)
        p.sang_(x + 3 * math.cos(p.q + f), y + 2 * math.sin(p.q + f), 3 + 2 * k, "#d8f48c", 0.75 * k, 2)
    for j in range(2):
        q = noise(H, W // 4 + 1, 14, 50 + j, 2)
        q = cv2.resize(q.astype(np.float32), (W, H), interpolation=cv2.INTER_CUBIC)
        p.fill((q + (BAY - 0.5) * 0.2 > 0.56) & (YY > 168 + j * 10) & (YY < 190 + j * 10), "#8c9cd8", 0.24)


@ve(4, 16)
def la_vang(p):
    """Three quarters of it were leaves."""
    p.fill(YY >= 0, "#4c3430")
    for x in range(0, W, 26):
        p.fill((XX >= x) & (XX < x + 25), ("#5c4038", "#543a33", "#624539")[x // 26 % 3])
    p.fill(YY >= 128, "#7c5440")
    for y in range(128, H, 15):
        p.fill((YY >= y) & (YY < y + 1), "#5c3c30")
    m = (np.abs((XX - 40) - (YY - 10) * 1.05) < 46) & (YY < 180)
    p.fill(m, "#ffe8a8", 0.26), p.fill((np.abs((XX - 40) - (YY - 10) * 1.05) < 22) & (YY < 180), "#ffe8a8", 0.20)
    B = ("#d88c58", "#a85c3c", "#7c3c30", "#341820")
    lid = (XX > 104) & (XX < 268) & (YY > 40) & (YY < 96)
    p.fill(nb(nb(lid)), B[3]), p.fill(lid, B[2]), p.fill((XX > 112) & (XX < 260) & (YY > 48) & (YY < 96), "#5c2c28")
    for x in (138, 228):
        p.fill((np.abs(XX - x) < 6) & lid, "#c8a048"), p.fill((XX > x - 6) & (XX < x - 3) & lid, "#f8dc88")
    box = (XX > 98) & (XX < 274) & (YY > 108) & (YY < 180)
    p.fill(np.hypot((XX - 188) / 110, (YY - 180) / 11) < 1, "#3c2420", 0.7), p.fill(nb(nb(box)), B[3]), p.fill(box, B[1]), p.fill(box & (YY < 116), B[0]), p.fill(box & (YY > 164), B[2]), p.fill(box & (np.abs(YY - 140) < 1), B[2])
    for x in (138, 228):
        p.fill((np.abs(XX - x) < 6) & box, "#c8a048"), p.fill((XX > x - 6) & (XX < x - 3) & box, "#f8dc88")
    p.fill((np.abs(XX - 183) < 10) & (YY > 106) & (YY < 128), B[3]), p.fill((np.abs(XX - 183) < 8) & (YY > 108) & (YY < 126), "#f0c858"), p.fill(np.hypot(XX - 183, YY - 115) < 2.6, B[3])
    def la(x, y, s_, an, c):  # a fan with a cleft
        u, v = (XX - x) * math.cos(an) + (YY - y) * math.sin(an), -(XX - x) * math.sin(an) + (YY - y) * math.cos(an)
        d, t = np.hypot(u, v), np.arctan2(u, -v)
        q = (d < s_ * (1 + 0.06 * np.sin(t * 14))) & (np.abs(t) < 1.05) & ~((np.abs(t) < 0.10) & (d > s_ * 0.55))
        p.fill(nb(q), "#a86818"), p.fill(q, c), p.fill(q & (np.sin(t * 22) > 0.7), tone_k(c, -0.12)), p.fill((np.abs(u) < 0.9) & (v > 0) & (v < s_ * 0.8), "#c88c30")
    r = rng(8)
    CL = ("#ffd840", "#f8c030", "#ffe878", "#f0ac28")
    for i in range(96):
        x, y = r.uniform(104, 268), 104 - abs(r.normal(0, 13)) * (1 - abs(r.uniform(-1, 1)) * 0.5)
        la(x, y, r.uniform(7, 12), r.uniform(-3.1, 3.1), CL[int(r.integers(4))])
    for i in range(34):
        la(r.uniform(40, 330), r.uniform(178, 196), r.uniform(8, 13), r.uniform(-3.1, 3.1), CL[int(r.integers(4))])
    for i in range(9):  # some are still falling
        x, y = 60 + i * 34 + 9 * math.sin(p.q + i), (i * 47 + p.t * 11) % 120
        la(x, y, 9, p.q + i * 1.3, CL[i % 4])
    for x, y in ((150, 104), (164, 107), (206, 103), (244, 106)):
        p.fill(np.hypot(XX - x, YY - y) < 6, "#5c3410"), p.fill(np.hypot(XX - x, YY - y) < 5, "#e8ecf4"), p.fill((np.abs(XX - x) < 1.4) & (np.abs(YY - y) < 1.4), "#5c3410")
    q = np.zeros((H, W), np.uint8)
    cv2.fillPoly(q, [np.array([(284, 150), (330, 142), (338, 176), (292, 184)])], 1)
    p.fill(nb(q > 0), "#3c2418"), p.fill(q > 0, "#fff8e4")
    for i in range(3):
        for u in range(30):
            p.a[int(157 + i * 8 - u * 0.17 + math.sin(u * 1.2)), int(294 + i * 2 + u)] = C("#6c5c84")
    p.mo_(0.4)


@ve(1)
def vong_chan(p):
    """Seen from above: once round the field, and home."""
    p.fill(YY >= 0, "#84bc60")
    n = noise(H, W, 24, 3, 2) + (BAY - 0.5) * 0.14
    p.fill(n > 0.6, "#94c86c")
    f = (np.abs(XX - 150) < 98) & (np.abs(YY - 104) < 62)
    p.fill((np.abs(XX - 150) < 101) & (np.abs(YY - 104) < 65), "#6c9c4c"), p.fill(f, "#a4704c")
    for x in range(56, 248, 16):
        p.fill(f & (np.abs(XX - x) < 1.4), "#8c5c40")
    for y in range(46, 166, 16):
        p.fill(f & (np.abs(YY - y) < 1.4), "#8c5c40")
        for x in range(64, 246, 16):
            if (x * 7 + y * 3) % 5:
                p.dan(h_(("v/vuon_bap_cai", "v/vuon_dau_tay", "v/vuon_ca_rot")[(y // 16) % 3]), x, y + 14)
    for x, y, n_ in ((330, 60, "v/cay_dam0"), (352, 110, "v/cay_thong0"), (322, 200, "v/cay_dam1"), (300, 34, "v/cay_non0"), (356, 180, "v/cay_dam0"), (340, 20, "v/cay_dam1")):
        p.dan(h_(n_), x, y + 14)
    pts = dong([(150, 178, 1), (60, 176, 1), (34, 150, 1), (32, 60, 1), (60, 32, 1), (240, 30, 1), (264, 60, 1), (266, 150, 1), (240, 178, 1), (164, 180, 1), (150, 178, 1)], 30)
    pts = [q[:2] for q in pts][::7] + [q[:2] for q in dong([(164, 180, 1), (238, 186, 1), (290, 164, 1), (316, 128, 1), (340, 92, 1)], 20)][::7]
    for i, (x, y) in enumerate(pts):
        a, b = pts[min(len(pts) - 1, i + 1)], pts[max(0, i - 1)]
        an = math.atan2(a[1] - b[1], a[0] - b[0])
        x, y = x + (1 if i % 2 else -1) * 3.4 * math.sin(an), y - (1 if i % 2 else -1) * 3.4 * math.cos(an)
        p.fill(np.hypot(XX - x, YY - y) < 2.7, "#4c6c38")
        for k in (-0.8, -0.27, 0.27, 0.8):
            p.fill(np.hypot(XX - x - 4.4 * math.cos(an + k), YY - y - 4.4 * math.sin(an + k)) < 1.2, "#4c6c38")
    p.sang_(150, 178, 16, "#fff4c0", 0.6, 3), p.fill((XX + YY * 0.8) < 60, "#ffe8b0", 0.2), p.mo_(0.12)


@ve(6, 10)
def duoc_sang(p):
    """The torch at the end of the pier, and they see it."""
    p.troi(("#0c1a2c", "#142c40", "#1f4454", "#346468"), 0, 130), p.sao(90, 70)
    p.fill(YY >= 128, "#1c4850")
    for y in range(130, H, 3):
        p.fill((YY == y) & (np.sin(XX * (0.2 - (y - 128) * 0.0012) + y * 1.9 + p.q) > 0.4), "#4c8c8c" if y % 2 else "#346c70")
    a = to("v/thuyen_ma", 2)
    d = round(1.4 * math.sin(p.q))
    p.dan(a, 262, 178 + d, 0.86, "#8cc8b8", 0.12)
    for i, id_ in enumerate(("ma_lai", "ong_chai", "chu_luoi", "cau_mot")):  # they wave
        q = nguoi_(id_, 2, 0, i % 2 > 0)
        p.dan(q[:27], 198 + i * 27, 116 + abs(i - 1.5) * -3 + d - (4 if (i + p.t) % 3 == 0 else 0), 0.86, "#b8fce4", 0.66)
    p.fill((XX < 128) & (YY > 160), "#3c2824"), p.fill((XX < 126) & (YY > 162) & (YY < 172), "#a87048"), p.fill((XX < 126) & (YY > 162) & (YY < 165), "#e0a870")
    for x in range(0, 126, 14):
        p.fill((np.abs(XX - x) < 0.8) & (YY > 162) & (YY < 172), "#6c4430")
    for x in (24, 66, 112):
        p.fill((np.abs(XX - x) < 5) & (YY > 170), "#3c2824"), p.fill((np.abs(XX - x) < 3) & (YY > 170), "#7c5038")
    p.sang_(118, 64, 150, "#ffa848", 0.60, 8)
    q = np.zeros((H, W), np.uint8)
    cv2.line(q, (106, 120), (118, 78), 1, 5), p.fill(q > 0, "#5c3824"), lua_(p, 119, 78, 12, 3)
    m = to(toi_(2, 0, 0, 1, True), 2)
    p.dan(m, 88, 164, toi="#ffb060", m=0.10), p.fill(np.hypot(XX - 107, YY - 118) < 4.6, "#f8c8a4")
    for y in range(174, H, 2):
        p.fill((YY == y) & (np.abs(XX - 132 - 6 * np.sin(y * 0.7 + p.q)) < 18) & (XX > 126), "#ffc070", 0.55)
    p.mo_()


@ve(4, 13)
def khe_nut(p):
    """What the star had inside."""
    p.fill(YY >= 0, "#1c1428")
    n = noise(H, W, 26, 7, 3) + (BAY - 0.5) * 0.12
    e = XX - 180 + 26 * np.sin(YY * 0.034) + 9 * np.sin(YY * 0.13 + 1)
    p.fill(n > 0.44, "#2c2440"), p.fill(n > 0.60, "#403858"), p.fill(n > 0.76, "#5c5478")
    w = 30 - np.abs(YY - 100) * 0.16
    p.sang_(176, 100, 170, "#58b0ff", 0.55 + 0.05 * math.sin(p.q), 8)
    p.fill(np.abs(e) < w + 6, "#120c20"), p.fill(np.abs(e) < w + 2, "#2c5cb8"), p.fill(np.abs(e) < w, "#4c9cf0")
    r = rng(5)
    for i in range(46):  # crystals growing in from both sides
        y, s_ = r.uniform(4, 196), 1 if i % 2 else -1
        x = 180 - 26 * math.sin(y * 0.034) - 9 * math.sin(y * 0.13 + 1) + s_ * (30 - abs(y - 100) * 0.16)
        l, k, an = r.uniform(14, 30), r.uniform(3, 6), r.uniform(-0.6, 0.6)
        u = -(XX - x) * s_ * math.cos(an) + (YY - y) * math.sin(an)
        v = (XX - x) * s_ * math.sin(an) + (YY - y) * math.cos(an)
        m = (u > -2) & (u < l) & (np.abs(v) < k * np.clip((l - u) / 7, 0, 1))
        c = (("#d8e8ff", "#94b4ff", "#4c6ce0"), ("#c0f8ff", "#6cdcff", "#2c94e0"), ("#d8fff4", "#7cf0d8", "#34b4b0"))[int(r.integers(3))]
        p.fill(nb(m), "#281850"), p.fill(m, c[1]), p.fill(m & (v < -k * 0.2), c[0]), p.fill(m & (v > k * 0.4), c[2])
    d = np.hypot((XX - 174) / 15, (YY - 102) / 19)
    p.sang_(174, 102, 54 + 5 * math.sin(p.q), "#ffffff", 0.8, 6), p.fill((np.abs(XX - 174) / 13 + np.abs(YY - 102) / 19) < 1.12, "#4c3ca0"), p.fill((np.abs(XX - 174) / 13 + np.abs(YY - 102) / 19) < 1, "#e4f4ff"), p.fill(((np.abs(XX - 174) / 13 + np.abs(YY - 102) / 19) < 1) & (XX > 174), "#a8d0ff"), p.fill((np.abs(XX - 170) / 4 + np.abs(YY - 95) / 7) < 1, "#ffffff")
    for i in range(16):
        x, y = int(r.uniform(20, 340)), int(r.uniform(10, 190))
        if (i + p.t) % 4 == 0:
            for k in range(-4, 5):
                for X, Y in ((x + k, y), (x, y + k)):
                    if 0 <= X < W and 0 <= Y < H:
                        p.a[Y, X] = C("#fff8ff")
    p.mo_(0.5)


@ve(6, 12)
def goc_cay(p):
    p.troi(("#0c1c30", "#122a3c", "#1a3c48", "#245050"), 0, 180)
    r = rng(12)
    for i in range(9):
        x, w = i * 44 + r.uniform(-9, 9), r.uniform(5, 10)
        p.fill(np.abs(XX - x - 3 * np.sin(YY * 0.02 + i)) < w, "#143038")
    m = np.abs(XX - 196) < 46 + 30 * np.exp(-((190 - YY) / 24.0)) + 5 * np.sin(YY * 0.09) + 16 * np.exp(-(YY / 22.0))
    p.fill(m, "#2c2430"), p.fill(m & (np.sin(XX * 0.5 + np.sin(YY * 0.06) * 3) > 0.5), "#3c303c"), p.fill(m & (XX < 172 + 4 * np.sin(YY * 0.1)), "#4c3c44"), p.fill(m & (XX < 162) & (np.sin(XX * 0.6 + YY * 0.03) > 0.3), "#6c5858")
    h = np.hypot((XX - 206) / 30, (YY - 152) / 44)
    p.fill((h < 1.12) & (YY < 184), "#4c3c44"), p.fill((h < 1) & (YY < 184), "#120e18")
    p.fill(YY > 176 + 3 * np.sin(XX * 0.06), "#14302c"), p.fill(YY > 186 + 2 * np.sin(XX * 0.1), "#0e2422")
    for i in range(2):
        p.fill((np.abs(XX - 250 + i * 60 + YY * 0.34) < 10 + YY * 0.05) & (YY < 186), "#8cd0c0", 0.10)
    p.sang_(204, 160, 58, "#e8f4a0", 0.36, 5)
    a = nguoi_("vai_", 0)
    a = to(np.concatenate([a[:30], a[36:]]), 2)
    p.dan(a, 204, 188, toi="#1c3440", m=0.12)
    p.dan(to("v/nhim", 2), 246, 190 + (p.t in (2, 3)), toi="#1c3440", m=0.14)
    for x in (30, 78, 120, 300, 340):
        p.dan(to("v/duong_xi", 2), x, 202, toi="#0e2422", m=0.66)
    r = rng(8)
    for _ in range(46):
        x, y, f = int(r.normal(200, 80)), int(r.normal(110, 44)), r.uniform(0, 6.28)
        k = 0.5 + 0.5 * math.sin(p.q + f)
        if 0 <= x < W and 0 <= y < H:
            p.sang_(x + 4 * math.cos(p.q + f), y + 3 * math.sin(p.q + f), 4 + 3 * k, "#d8f48c", 0.8 * k, 2), p.fill(np.hypot(XX - x - 4 * math.cos(p.q + f), YY - y - 3 * math.sin(p.q + f)) < 1.1, "#ffffd0", k)
    for q in range(14):
        p.fill(np.hypot(XX - 252 - q * 0.4 - 2 * math.sin(p.q), YY - 160 + q * 1.2) < 0.9, "#ffffff", max(0, 0.5 - q * 0.03))
    p.mo_(0.4)


@ve(4, 9)
def trong_dem(p):
    p.troi(("#241c4c", "#44306c", "#84487c", "#d06c70", "#f8a468"), 0, 140), p.sao(60, 50)
    p.doi(120, "#3c2850", 14, 0.02, 4, "#322146")
    for i in range(16):  # the edge of the woods
        p.dan(h_(("v/cay_thong0", "v/cay_dam0")[i % 2]), 8 + i * 13, 148 + (i * 5) % 7, den="#241a3c")
    p.fill(YY > 146, "#4c3450"), p.fill(YY > 162 + 3 * np.sin(XX * 0.03), "#38263e")
    k = nguoi_("vai_", 2, 1, True)
    p.sang_(92, 146, 20, "#f8c890", 0.5, 3), p.dan(k, 92 + p.t, 160, toi="#38263e", m=0.4)
    cx, cy = 262, 138
    d = np.hypot(XX - cx, (YY - cy) * 1.15)
    for i in range(5):  # one hears it as far as one can see
        r_ = 34 + ((i * 4 + p.t) % 20) * 11
        p.fill((np.abs(d - r_) < 1.6) & (YY < 176), "#ffe0a0", max(0, 0.5 - r_ * 0.0018))
    m = (np.abs(XX - cx) < 27 + 5 * np.sin((YY - 122) / 44 * 3.14)) & (YY > 124) & (YY < 176)
    p.fill(nb(nb(m)), "#2c1420"), p.fill(m, "#c84c40"), p.fill(m & (XX < cx - 10), "#f07c5c"), p.fill(m & (XX > cx + 16), "#8c2c34")
    for x in range(int(cx - 28), int(cx + 30), 8):
        p.fill((np.hypot(XX - x, YY - 133) < 1.8) | (np.hypot(XX - x, YY - 168) < 1.8), "#ffe08c")
    t = np.hypot((XX - cx) / 28, (YY - 124) / 9)
    p.fill(t < 1.08, "#2c1420"), p.fill(t < 0.98, "#f8e4bc"), p.fill((t < 0.5) & (t > 0.42), "#d8b080")
    a = to(nguoi_("binh", 2, 0, False), 2)
    p.dan(a, 316, 184)
    for s_, up in ((-1, p.t < 2), (1, p.t >= 2)):
        q = np.zeros((H, W), np.uint8)
        x1, y1 = cx + 4 + s_ * 8, 124 - (26 if up else 2)
        cv2.line(q, (300, 146 + s_ * 3), (int(x1), int(y1)), 1, 5), p.fill(q > 0, "#2c1420")
        q[:] = 0
        cv2.line(q, (300, 146 + s_ * 3), (int(x1), int(y1)), 1, 2), p.fill(q > 0, "#f0c080"), p.fill(np.hypot(XX - x1, YY - y1) < 4, "#2c1420"), p.fill(np.hypot(XX - x1, YY - y1) < 3, "#ffe0a8")
    p.mo_()


@ve(4, 12)
def anh_den(p):
    """A hole, and light in it."""
    p.fill(YY >= 0, "#120c14")
    n = noise(H, W, 22, 5, 3) + (BAY - 0.5) * 0.1
    p.fill(n > 0.52, "#1c1420"), p.fill(n > 0.7, "#2a1e2a")
    DA["ham"], DA["toi"] = LOOK_HAM, ("#5c4844", "#443436", "#34282c", "#281e24", "#1c1418", "#0e0a10")
    r = rng(7)
    for i in range(70):
        x, y = r.uniform(180, 372), r.uniform(10, 206)
        if math.hypot((x - 262) / 1.15, y - 84) > 34:
            p.dan(tang(int(r.integers(26, 48)), int(r.integers(20, 34)), int(r.integers(1 << 20)), "ham" if math.hypot(x - 262, y - 84) < 78 else "toi"), x, y + 12, toi="#1c1418", m=0.2)
    d = np.hypot((XX - 262) / 1.15, YY - 84) + 1.6 * np.sin(np.arctan2(YY - 84, XX - 262) * 5) + 1.4 * np.sin(np.arctan2(YY - 84, XX - 262) * 3 + 1)
    p.fill(d < 37, "#4c2c20"), p.fill(d < 33, "#ffd070"), p.fill(d < 26, "#fff0b8"), p.fill(d < 17, "#fffce8")
    k = "#5c3424"
    p.dan(to(toi_(0, 0, 1, 1), 1)[:30], 262, 108, toi="#c87838", m=0.35)
    q = np.zeros((H, W), np.uint8)
    cv2.line(q, (238, 92), (218, 116), 1, 6), p.fill(q > 0, "#4c2c20")
    q[:] = 0
    cv2.line(q, (238, 92), (219, 115), 1, 4), p.fill(q > 0, "#f8c8a0"), p.fill(np.hypot(XX - 217, YY - 118) < 5, "#f8c8a0")
    m = (XX < 250) & (np.abs(YY - 84 - (250 - XX) * 0.42) < 14 + (250 - XX) * 0.24)
    p.fill(m, "#ffe0a0", 0.22 + 0.02 * math.sin(p.q)), p.fill((XX < 250) & (np.abs(YY - 84 - (250 - XX) * 0.42) < 6 + (250 - XX) * 0.12), "#ffe8b0", 0.22)
    p.fill(YY > 180 + 3 * np.sin(XX * 0.09), "#241a20")
    a = nguoi_("tung", 2, 0, False)
    a = to(np.concatenate([a[:30], a[36:]]), 2)
    p.dan(a, 96, 190, toi="#ffc070", m=0.10)
    for x, y in ((150, 176), (174, 186), (40, 182), (134, 192)):
        p.dan(tang(30, 21, int(x), "ham"), x, y + 6, toi="#1c1418", m=0.3)
    r = rng(20)
    for i in range(60):
        x, y = r.uniform(40, 250), (r.uniform(40, 180) + p.t * 5) % 180
        if m[int(y), int(x)]:
            p.a[int(y), int(x)] = C("#fff4d0")
    p.mo_(0.55)


@ve(4, 7)
def lua_bai(p):
    p.troi(("#141a34", "#1e2644", "#2a3454", "#384460"), 0, 100), p.may_(7, -30, 90, ("#18203a", "#222c4a", "#303c5a"), 56, 0.38, 3.4)
    p.fill(YY >= 98, "#1c3450")
    for y in range(100, 150, 3):
        p.fill((YY == y) & (np.sin(XX * (0.24 - (y - 98) * 0.002) + y * y * 0.37 + p.q) > 0.4), "#4c7090")
    l = 146 + 4 * np.sin(XX * 0.03 + 1) + 2 * math.sin(p.q)
    p.fill(YY >= l, "#8c7058"), p.fill((YY >= l) & (YY < l + 3), "#d8e4ec"), p.fill((YY >= l + 3) & (YY < l + 10), "#6c5448")
    p.sang_(180, 120, 176, "#ff8c3c", 0.72, 9)
    for y in range(102, 148, 2):
        p.fill((YY == y) & (np.abs(XX - 180 - 8 * np.sin(y * 0.7 + p.q)) < 15 + (y - 100) * 0.3), "#ffb060", 0.6)
    b = Nha(40, 34)  # one small light out there
    b.put(b.da_giac((3, 22), (36, 20), (30, 30), (9, 31)), "#141828"), b.R(19, 4, 2, 18, "#141828"), b.put(b.da_giac((21, 5), (33, 18), (21, 19)), "#2c3450"), b.put(np.hypot(b.xx - 8, b.yy - 17) < 3, "#ff9c50")
    p.dan(b.a, 312, 112 + round(1.4 * math.sin(p.q))), p.sang_(300, 96, 15, "#ffa050", 0.6, 3)
    lua_(p, 180, 176, 36, 5), lua_(p, 160, 178, 19, 9), lua_(p, 202, 178, 21, 13)
    for x0, y0, x1, y1 in ((146, 180, 214, 172), (148, 170, 212, 182), (160, 184, 196, 168)):
        q = np.zeros((H, W), np.uint8)
        cv2.line(q, (x0, y0), (x1, y1), 1, 8), p.fill(q > 0, "#241418")
        q[:] = 0
        cv2.line(q, (x0, y0), (x1, y1), 1, 4), p.fill(q > 0, "#6c3820")
    for i, (id_, x, y, h_x) in enumerate((("ong_chai", 96, 188, 2), ("long", 118, 194, 2), ("yen", 70, 192, 2), ("cua", 252, 190, 2), ("chu_noi", 280, 186, 2), ("ba_voi", 304, 192, 2), ("ta", 236, 197, 2))):
        a = toi_(2, 0, 0, 1) if id_ == "ta" else nguoi_(id_, h_x, 0, x < 180)
        p.dan(a, x, y, toi="#ff8c40", m=0.14)
    r = rng(30 + p.t)
    for _ in range(80):
        x, y = int(r.normal(180, 30)), int(r.uniform(4, 130))
        if 0 <= x < W:
            p.a[y, x] = C(("#ffe080", "#ff8c38")[int(r.integers(2))])
    p.mua(150, 0.4, (6, 12), "#7c94b8", 0.35), p.mo_()


@ve(6, 9)
def va_luoi(p):
    """In the middle of the sea somebody sits and mends his net."""
    p.troi(("#5c6c88", "#7c8ca4", "#a4b0bc", "#ccd0cc"), 0, 100), p.may_(7, -30, 84, ("#5c6880", "#74829c", "#909cb0"), 54, 0.40, 3.2)
    m = np.abs(XX - 210 + YY * 0.5) < 14 + YY * 0.2
    p.fill(m & (YY < 118), "#fff4cc", 0.34)
    S = ("#e8f8fc", "#9cd0dc", "#5c9cb4", "#3c7494", "#2c5878")
    def song(y0, bien, buoc, ph, c, lop):
        ph, y0 = ph + 0.42 * math.sin(p.q + ph), y0 + 2 * math.cos(p.q + ph)
        l = y0 + bien * np.sin(XX[0] * buoc + ph) + 1.6 * np.sin(XX[0] * buoc * 5 + ph)
        q = YY >= l[None]
        p.fill(q, S[c]), p.fill(q & (YY < l[None] + 2 + lop), S[0]), p.fill(q & (YY >= l[None] + 2 + lop) & (YY < l[None] + 5 + lop * 2), S[1])
    song(100, 3, 0.045, 1, 3, 0), song(114, 5, 0.036, 3, 2, 0)
    d = round(2.4 * math.cos(p.q))
    b = Nha(150, 108)
    hull = b.da_giac((14, 72), (136, 68), (118, 98), (34, 99))
    b.R(70, 6, 4, 66, "#4c2c20")
    sail = b.da_giac((75, 8), (118, 52), (76, 62)) & ~(np.hypot(b.xx - 92, b.yy - 40) < 9) & ~b.da_giac((100, 30), (120, 50), (104, 58))
    b.put(nb(sail) & ~sail, "#4c2c20"), b.put(sail, "#f0dcb0"), b.put(sail & (b.xx + b.yy > 130), "#d0b484")
    b.put(nb(hull), "#2c1a1c"), b.put(hull, "#4c8ca0"), b.put(hull & (b.yy < 78), "#8cc4cc"), b.put(hull & (b.yy > 90), "#34647c")
    p.dan(b.a, 236, 150 + d)
    a = nguoi_("chu_luoi", 2, 0, False)
    a = np.concatenate([a[:30], a[36:]])
    p.dan(a, 214, 117 + d)
    net = (np.hypot((XX - 190) / 26, (YY - 122 - d) / 19) < 1) & (YY > 104 + d)
    p.fill(net & (((XX + YY).astype(int) % 5 == 0) | ((XX - YY).astype(int) % 5 == 0)), "#fff4d8")
    hu = b.da_giac((14, 72), (136, 68), (118, 98), (34, 99))
    h2 = Nha(150, 108)
    h2.put(nb(hu), "#2c1a1c"), h2.put(hu, "#4c8ca0"), h2.put(hu & (h2.yy < 78), "#8cc4cc"), h2.put(hu & (h2.yy > 90), "#34647c")
    h2.a[:70] = 0
    p.dan(h2.a, 236, 150 + d)
    song(140, 5, 0.03, 5, 3, 1)
    e = round(2.4 * math.sin(p.q))
    c = Nha(132, 60)
    hull = c.da_giac((4, 22), (126, 18), (112, 44), (20, 46))
    c.put(nb(hull), "#2c1a1c"), c.put(hull, "#c87848"), c.put(hull & (c.yy < 28), "#f0a870"), c.put(hull & (c.yy > 38), "#8c4834")
    for i, id_ in enumerate(("long", "ta", "yen")):  # three who have rowed all morning
        q = toi_(2, 0, 1, 1, True) if id_ == "ta" else nguoi_(id_, 2, 0, True)
        p.dan(q[:32], 46 + i * 28, 147 + e)
        o = np.zeros((H, W), np.uint8)
        s_ = math.sin(p.q)
        cv2.line(o, (52 + i * 28, 146 + e), (int(40 + i * 28 - 14 * s_), 182), 1, 4), p.fill(o > 0, "#4c2c20")
    p.dan(c.a, 76, 180 + e)
    song(170, 6, 0.028, 2.2, 3, 1), song(190, 4, 0.036, 0.4, 4, 1)


@ve(4, 14)
def bong_chuong(p):
    """Children behind a wall, and out there in the fog somebody goes home. Not in a straight line."""
    p.troi(("#8c98b8", "#a8b4cc", "#c4ccd8", "#d8dce0"), 0, 150)
    p.dan(h_("n/dinh_lang"), 200, 140, toi="#a8b4cc", m=0.74), p.dan(h_("v/cay_da"), 330, 146, toi="#a0acc4", m=0.70)
    p.fill(YY >= 138, "#b0b4bc")
    for j in range(3):
        q = noise(H, W // 4 + 1, 14, 60 + j + p.t * 0, 2)
        q = cv2.resize(q.astype(np.float32), (W, H), interpolation=cv2.INTER_CUBIC)
        q = np.roll(q, p.t * 2 * (j + 1), 1)
        p.fill((q + (BAY - 0.5) * 0.2 > 0.48) & (YY > 90 + j * 24) & (YY < 130 + j * 24), "#e4e8ec", 0.34)
    k = "#4c5878"
    an = 0.20 * math.sin(p.q)
    b = Nha(90, 110)
    b.put(np.hypot((b.xx - 44) / 15, (b.yy - 64) / 21) < 1, k), b.put(b.da_giac((34, 76), (46, 78), (38, 104), (28, 102)), k), b.put(b.da_giac((46, 78), (56, 76), (62, 98), (54, 102)), k), b.R(24, 100, 15, 5, k), b.R(52, 98, 15, 5, k)
    b.put(b.da_giac((32, 54), (16, 40), (12, 44), (28, 66)), k), b.put(b.da_giac((56, 54), (74, 42), (77, 47), (60, 66)), k)
    bell = (np.abs(b.xx - 44) < 15 + np.clip(b.yy - 38, 0, 9) * 0.7 + 4 * np.clip((b.yy - 14) / 24, 0, 1)) & (b.yy > 14) & (b.yy < 47)
    b.put(bell & (np.hypot((b.xx - 44) / 19, (b.yy - 32) / 19) < 1.25), "#8c7c4c"), b.put(bell & (b.xx < 38) & (b.yy > 18), "#c0ac64"), b.put(bell & (np.abs(b.yy - 40) < 1.4), "#5c5434"), b.B(40, 6, 9, 9, "#8c7c4c", "#5c5434")
    M = cv2.getRotationMatrix2D((44, 104), -math.degrees(an) - 8, 1)
    a = cv2.warpAffine(b.a, M, (90, 110), flags=cv2.INTER_NEAREST)
    p.dan(a, 212, 170, toi="#a8b4cc", m=0.16)
    for i in range(4):  # boong, boong
        r_ = 24 + ((i * 3 + p.t) % 12) * 7
        q = np.abs(np.hypot(XX - 208, YY - 86) - r_) < 1.1
        p.fill(q & (np.abs(XX - 208) > r_ * 0.7), "#ffffff", 0.6)
    for i in range(12):  # his way so far
        x, y = 236 + i * 10, 172 + 9 * math.sin(i * 0.9) + i * 0.4
        p.fill(np.hypot((XX - x) / 4, (YY - y - (i % 2) * 5) / 2) < 1, "#8c94a4", max(0.2, 0.8 - i * 0.05))
    for id_, x, y in (("cua", 26, 160), ("nhep", 62, 154), ("to_", 98, 162)):
        p.dan(dau(id_, 2, 26, 2, True), x, y + 10 + (p.t % 2) * (x % 4 // 2))
    w = (XX < 126) & (YY > 158)
    p.fill(w, "#5c3c38"), p.fill(w & (XX < 124) & (YY > 161), "#c87c64")
    for y in range(161, H, 10):
        for x in range(-(y // 10 % 2) * 11, 124, 22):
            p.fill(w & (XX > x) & (XX < x + 21) & (YY > y) & (YY < y + 9), ("#d89078", "#cc846c", "#e0a088")[(x + y) % 3])
    p.fill((XX < 130) & (YY > 154) & (YY < 161), "#5c3c38"), p.fill((XX < 128) & (YY > 155) & (YY < 160), "#f0b8a0")


@ve(4, 9)
def duc_chuong(p):
    p.fill(YY >= 0, "#1c141c")
    n = noise(H, W, 26, 5, 2) + (BAY - 0.5) * 0.14
    p.fill(n > 0.55, "#281c26"), p.fill(YY > 160, "#34242a")
    p.sang_(206, 122, 170, "#ff7c30", 0.72 + 0.03 * math.sin(p.q), 9)
    m = (np.abs(XX - 206) < 44 + np.clip(YY - 150, 0, 40) * 0.2) & (YY > 134) & (YY < 188)  # the mould
    p.fill(nb(nb(m)), "#1c1018"), p.fill(m, "#8c5440"), p.fill(m & (XX < 186), "#c07c58"), p.fill(m & (XX > 232), "#5c342c")
    for y in (146, 172):
        p.fill(m & (np.abs(YY - y) < 3), "#4c4454"), p.fill(m & (np.abs(YY - y + 1.4) < 1), "#8c84a0")
    p.fill(np.hypot((XX - 206) / 30, (YY - 134) / 7) < 1.1, "#1c1018"), p.fill(np.hypot((XX - 206) / 30, (YY - 134) / 7) < 1, "#ffb040"), p.fill(np.hypot((XX - 206) / 20, (YY - 134) / 4) < 1, "#fff0a0")
    b = Nha(96, 70)  # the ladle, tipped
    bow = b.da_giac((12, 16), (72, 6), (66, 44), (28, 50))
    b.put(nb(nb(bow)), "#140c14"), b.put(bow, "#5c5064"), b.put(bow & (b.xx < 34), "#8c8094"), b.put(b.da_giac((14, 17), (70, 8), (66, 18), (20, 24)), "#ffc850"), b.put(b.da_giac((20, 18), (62, 11), (58, 16), (24, 21)), "#fff4b0")
    p.dan(b.a, 236, 98)
    for t in range(50):  # a rope of light
        x, y = 204 - 4 * math.sin(t / 50 * 3) + 0.8 * math.sin(t * 0.7 + p.q * 3), 50 + t * 1.7
        p.fill((np.abs(XX - x) < 5) & (np.abs(YY - y) < 1.2), "#ff9c38"), p.fill((np.abs(XX - x) < 2.6) & (np.abs(YY - y) < 1.2), "#fff8c8")
    q = np.zeros((H, W), np.uint8)
    cv2.line(q, (258, 62), (318, 104), 1, 7), p.fill(q > 0, "#1c1018")
    q[:] = 0
    cv2.line(q, (258, 62), (317, 103), 1, 4), p.fill(q > 0, "#8c6448")
    p.dan(to(nguoi_("chu_de", 2, 0, False), 2), 322, 180, toi="#ff8c40", m=0.16)
    p.dan(to(nguoi_("nhien", 2, 0, True), 2), 116, 182 - (p.t == 1) * 4, toi="#ff8c40", m=0.14), p.dan(to(toi_(2, 0, 0, 1, True), 2), 66, 190, toi="#ff8c40", m=0.14)
    r = rng(30 + p.t)
    for _ in range(120):
        an, l = r.uniform(-3.0, -0.14), abs(r.normal(0, 44))
        x, y = int(206 + math.cos(an) * l), int(130 + math.sin(an) * l + l * l * 0.004)
        if 0 <= x < W and 0 <= y < H:
            p.a[y, x] = C(("#fff0a0", "#ffb040", "#ff7830")[int(r.integers(3))])
    p.mo_(0.5)


@ve(4, 16)
def dem_viet(p):
    """Three in the morning, page forty-four."""
    p.fill(YY >= 0, "#24203c")
    for x in range(0, W, 30):
        p.fill((XX >= x) & (XX < x + 15), "#28243f")
    p.fill((XX > 34) & (XX < 140) & (YY > 14) & (YY < 118), "#141024"), p.fill((XX > 40) & (XX < 134) & (YY > 20) & (YY < 112), "#1c2c64")
    p.trang(76, 52, 15) if False else None
    for r_, k in ((30, 0.14), (22, 0.2)):
        p.fill((np.hypot(XX - 72, YY - 50) < r_) & (XX > 40) & (XX < 134) & (YY > 20) & (YY < 112), "#8fa4e0", k)
    p.fill(np.hypot(XX - 72, YY - 50) < 13, "#fff4cc"), p.fill(((np.abs(XX - 87) < 2) | (np.abs(YY - 66) < 2)) & (XX > 40) & (XX < 134) & (YY > 20) & (YY < 112), "#141024")
    r = rng(4)
    for i in range(14):
        x, y = int(r.integers(42, 132)), int(r.integers(22, 64))
        if (i + p.t) % 4:
            p.a[y, x] = C("#e8f0ff")
    p.dan(to("p/ke_sach3", 2), 300, 134, toi="#1c1a34", m=0.5)
    p.sang_(244, 112, 130, "#ffc468", 0.66 + 0.02 * math.sin(p.q), 8)
    a = to(nguoi_("thu_", 0), 3)
    p.dan(a, 180, 204, toi="#ffc880", m=0.06)
    p.fill(YY >= 148, "#5c3828"), p.fill((YY >= 150), "#a86c48"), p.fill((YY >= 150) & (YY < 155), "#e8b080")
    b = Nha(40, 60)
    b.put((np.abs(b.xx - 20) < 15 - np.clip(24 - b.yy, 0, 30) * 0.5) & (b.yy > 4) & (b.yy < 25), "#4c2c20"), b.put((np.abs(b.xx - 20) < 13.4 - np.clip(24 - b.yy, 0, 30) * 0.5) & (b.yy > 5) & (b.yy < 24), "#ffe08c"), b.R(17, 25, 6, 20, "#5c3828"), b.R(18, 25, 2, 20, "#c89058"), b.put(np.hypot((b.xx - 20) / 13, (b.yy - 47) / 5) < 1, "#5c3828"), b.put(np.hypot((b.xx - 20) / 11, (b.yy - 46) / 3.4) < 1, "#c89058")
    p.dan(b.a, 252, 168)
    for x, y, an in ((96, 172, 0.12), (120, 180, -0.1), (182, 176, 0.04), (300, 178, -0.14), (60, 184, 0.2)):
        c, s = math.cos(an), math.sin(an)
        u, v = (XX - x) * c + (YY - y) * s, -(XX - x) * s + (YY - y) * c
        m = (np.abs(u) < 25) & (np.abs(v) < 13)
        p.fill(nb(m), "#7c5c4c"), p.fill(m, "#fffaf0")
        for k in range(-3, 4):
            p.fill(m & (np.abs(v - k * 3.4) < 0.6) & (np.abs(u) < 20 - (k == 3) * 14), "#8c84a0")
    w = 3 * math.sin(p.q)
    p.fill(np.hypot((XX - 204 - w) / 7, (YY - 168) / 6) < 1, "#f8d0b0")
    q = np.zeros((H, W), np.uint8)
    cv2.line(q, (int(202 + w), 174), (int(214 + w), 146), 1, 3), p.fill(q > 0, "#3c3c64"), p.fill(np.hypot((XX - 219 - w) / 5, (YY - 142) / 10) < 1, "#f4f0ff")
    p.mo_(0.5)


@ve(2, 44)
def gac_cong(p):
    """He has walked all night to lie here."""
    p.troi(("#5c5c9c", "#a87cac", "#f0a49c", "#fcc88c", "#ffe8a8"), 0, 128), p.trang(188, 104, 30, "#fff8d0", "#ffd080", False)
    tia(p, 188, 104, 240, "#fff0b0", 0.12, 11, p.t * 0.06, 128)
    p.doi(116, "#7c6090", 9, 0.022, 4, "#6c5482"), p.fill(YY >= 128, "#7c8c60")
    p.fill((np.abs(XX - 188) < 40 + (YY - 128) * 1.3) & (YY >= 128), "#d8b088"), p.fill((np.abs(XX - 188) < 30 + (YY - 128) * 0.9) & (YY >= 128), "#e8c49c")
    for y in range(130, H, 5):
        p.fill((np.abs(XX - 188) < 9 + (YY - 128) * 0.16) & (YY == y), "#fff0c0")
    k = "#3c2840"
    for x in (76, 300):
        p.fill((np.abs(XX - x) < 9) & (YY > 52) & (YY < 160), k), p.fill((np.abs(XX - x) < 6) & (YY > 54) & (YY < 158), "#7c4c4c"), p.fill((XX > x + (3 if x < 188 else -6)) & (XX < x + (6 if x < 188 else -3)) & (YY > 54) & (YY < 158), "#f0a878")
    p.fill((np.abs(XX - 188) < 134) & (np.abs(YY - 58) < 8), k), p.fill((np.abs(XX - 188) < 131) & (np.abs(YY - 58) < 6), "#7c4c4c"), p.fill((np.abs(XX - 188) < 131) & (YY > 61) & (YY < 64), "#f0a878")
    p.fill((np.abs(XX - 188) < 46) & (YY > 66) & (YY < 88), k), p.fill((np.abs(XX - 188) < 43) & (YY > 68) & (YY < 86), "#a86c54")
    for i, w in enumerate((14, 26, 9)):
        p.fill((np.abs(YY - 77) < 1.4) & (np.abs(XX - 158 - i * 28) < w * 0.5), "#fff0c0")
    for x in list(range(-4, 70, 16)) + list(range(312, W + 10, 16)):
        p.dan(h_("v/rao"), x + 6, 152, toi=k, m=0.45)
    b = Nha(96, 58)  # from behind, his head up
    d, d2, d3 = "#5c5468", "#7c7488", "#2c2434"
    b.put(np.hypot((b.xx - 46) / 34, (b.yy - 42) / 15) < 1.06, d3), b.put(np.hypot((b.xx - 72) / 14, (b.yy - 22) / 13) < 1.1, d3), b.put(b.da_giac((60, 18), (62, 2), (72, 12)), d3), b.put(b.da_giac((74, 11), (85, 3), (86, 20)), d3), b.put(b.da_giac((56, 30), (72, 32), (76, 48), (52, 48)), d3)
    b.put(np.hypot((b.xx - 46) / 34, (b.yy - 42) / 15) < 0.98, d), b.put(np.hypot((b.xx - 72) / 14, (b.yy - 22) / 13) < 0.98, d), b.put(b.da_giac((62, 17), (63, 5), (71, 13)), d), b.put(b.da_giac((75, 13), (83, 6), (84, 19)), d), b.put(b.da_giac((58, 30), (72, 32), (74, 46), (54, 46)), d)
    b.put((np.hypot((b.xx - 46) / 34, (b.yy - 42) / 15) < 0.98) & (b.yy < 33 + p.t), "#f0b490"), b.put((np.hypot((b.xx - 72) / 14, (b.yy - 22) / 13) < 0.98) & (b.yy < 13), "#f0b490"), b.put((np.hypot((b.xx - 50) / 30, (b.yy - 38) / 10) < 0.8), d2)
    for q in range(26):
        b.put(np.hypot(b.xx - 14 + q * 0.4, b.yy - 48 - 5 * math.sin(q / 8 + p.t * 0.4)) < 3, d3)
    p.fill(np.hypot((XX - 176) / 56, (YY - 190) / 6) < 1, "#8c6850", 0.6), p.dan(b.a, 180, 192)
    co_truoc(p, 196, ("#4c5c48", "#5c7050", "#6c845c"), 7, (4, 12), 90)


@ve(4, 9)
def ga_ra_quan(p):
    """An army on its way to lunch."""
    p.troi(("#6cc0f0", "#94d4f8", "#c4ecf8"), 0, 90), p.may_(4, 4, 70, ("#d8ecf4", "#f4fafc", "#ffffff"), 40, 0.5, 3)
    p.doi(80, "#74b86c", 8, 0.022, 3, "#64a45c"), p.dan(h_("n/chuong_ga"), 62, 112), p.fill(YY >= 100, "#b07c54")
    for j in range(6):
        y = 104 + j * 7 + j * j * 1.8
        p.fill((YY > y) & (YY < y + 1.5 + j * 0.6), "#94643f")
        for i in range(14):
            x = 118 + i * (20 + j * 5) - j * 22
            if x > 150 - j * 9:
                p.dan(to("v/vuon_cai_thao", 1 + (j > 2) + (j > 4)), x, y + 2)
    l = [("trang", 40, 122), ("ri", 78, 128), ("hoa", 20, 136), ("ac", 58, 142), ("trang", 104, 140), ("ri", 28, 158), ("hoa", 84, 160), ("trang", 130, 164), ("ri", 52, 180), ("ac", 108, 186), ("hoa", 164, 190), ("trang", 18, 196)]
    for i, (c, x, y) in enumerate(l):
        n = f"a/ga.{c}.trai{(i + p.t) % 2 + 1}"
        a = h_(n)[:, ::-1]
        a = to(a, 1 + (y > 134) + (y > 168))
        z = abs(math.sin(p.q / 2 + i)) * 5
        p.fill(np.hypot((XX - x) / (a.shape[1] * 0.36), (YY - y) / 3) < 1, "#6c4430", 0.45), p.dan(a, x, y - z)
        for k in range(3):
            p.fill(np.hypot(XX - x + a.shape[1] * 0.45 + k * 5, YY - y + k * 2) < 3 - k * 0.7, "#e8cca0", 0.7)
    for x, y in ((236, 150), (292, 168), (330, 146)):  # the others have noticed
        d = np.hypot((XX - x) / 9, (YY - y + 8) / 7)
        b = Nha(22, 14)
        for i in range(5):
            b.put(np.hypot(b.xx - 3 - i * 4, b.yy - 9 + abs(math.sin(i * 0.9 + p.q)) * 3) < 3.2, "#3c5c24"), b.put(np.hypot(b.xx - 3 - i * 4, b.yy - 9 + abs(math.sin(i * 0.9 + p.q)) * 3) < 2.3, "#a8e058")
        b.R(18, 6, 1, 2, "#1c1c1c"), b.R(20, 6, 1, 2, "#1c1c1c")
        p.dan(to(b.a, 2), x, y)
        p.fill((np.abs(XX - x - 22) < 1.4) & (YY > y - 34) & (YY < y - 24), "#ffffff"), p.fill((np.abs(XX - x - 22) < 1.4) & (YY > y - 22) & (YY < y - 19), "#ffffff")


@ve(6, 9)
def ruong_buom(p):
    p.troi(("#f8c8a0", "#fcdcb0", "#fff0c8", "#fffae0"), 0, 110), p.trang(262, 78, 22, "#ffffff", "#ffe8a0", False)
    tia(p, 262, 78, 260, "#fffbe0", 0.12, 12, 0, 120)
    p.doi(106, "#8cb890", 9, 0.022, 4, "#7ca884"), p.fill(YY >= 118, "#b0805c")
    for j in range(6):
        y = 122 + j * 6 + j * j * 2
        p.fill((YY > y) & (YY < y + 1.4 + j * 0.6), "#946848")
        for i in range(17):  # nothing left but stalks
            x = 6 + i * (18 + j * 5) - j * 14
            for a, l in ((-0.5, 7), (0.1, 10), (0.6, 7)):
                for q in range(int(l * (0.8 + j * 0.24))):
                    X, Y = int(x + a * q), int(y - q)
                    if 0 <= X < W and 0 <= Y < H:
                        p.a[Y, X] = C("#7c9c4c")
    r = rng(6)
    C4 = (("#ffffff", "#d8e0f8"), ("#ffe878", "#f0b040"), ("#ffb0d0", "#e878a8"), ("#a8dcff", "#6ca8f0"), ("#d8b0ff", "#a47ce8"))
    for i in range(110):
        f = r.uniform(0, 6.28)
        x, y = r.uniform(-4, W + 4) + 5 * math.sin(p.q + f), r.uniform(8, 186) + 4 * math.cos(p.q + f)
        s_ = 1.4 + max(0, (y - 20) / 180) * r.uniform(2, 7)
        w = 0.35 + 0.65 * abs(math.sin(p.q * 1.0 + f))
        c = C4[int(r.integers(5))]
        for d in (-1, 1):
            u = (XX - x) * d / (s_ * w)
            m = (u > 0) & (np.hypot(u - 0.8, (YY - y + s_ * 0.5) / (s_ * 0.8)) < 0.85)
            m2 = (u > 0) & (np.hypot(u - 0.6, (YY - y - s_ * 0.6) / (s_ * 0.6)) < 0.7)
            if s_ > 3:
                p.fill(nb(m | m2), "#5c3c4c")
            p.fill(m, c[0]), p.fill(m2, c[1])
        p.fill((np.abs(XX - x) < max(0.6, s_ * 0.12)) & (np.abs(YY - y) < s_ * 0.9), "#4c2c3c")


@ve(3, 12)
def vien_do(p):
    """On the doorstep."""
    p.fill(YY >= 0, "#8c5438")
    for x in range(0, W, 46):
        p.fill((XX >= x) & (XX < x + 44), ("#a8683f", "#9c6040", "#b07048")[x // 46 % 3]), p.fill((XX >= x) & (XX < x + 3), "#d09060")
    p.fill((YY > 78) & (YY < 92), "#5c3424"), p.fill((YY > 80) & (YY < 86), "#c88858")
    p.fill(YY >= 96, "#c8b8a8"), p.fill((YY >= 96) & (YY < 101), "#f0e4d4"), p.fill(YY >= 172, "#8c7c74"), p.fill(YY >= 178, "#b89878")
    n = noise(H, W, 14, 6, 2) + (BAY - 0.5) * 0.14
    p.fill((YY >= 101) & (YY < 172) & (n > 0.62), "#d8c8b8"), p.fill((YY >= 101) & (YY < 172) & (n < 0.28), "#b4a494"), p.fill((YY >= 178) & (n > 0.55), "#c8a884")
    p.fill((XX * 0.8 + YY) < 150, "#ffe8b0", 0.18)
    for i in range(26):  # someone very small has been here
        t = i / 25
        x, y = 340 - 146 * t + 9 * math.sin(t * 9), 190 - 52 * t
        for d in (-3, 3):
            X, Y = x + d * 0.7, y + d + (i % 2) * 2
            for k in (-1.6, 0, 1.6):
                p.fill(np.hypot(XX - X + 2, YY - Y - k) < 0.8, "#7c6c64")
            p.fill(np.hypot(XX - X, YY - Y) < 1.3, "#7c6c64")
    x, y = 176, 138
    p.fill(np.hypot((XX - x - 6) / 30, (YY - y - 15) / 6) < 1, "#8c7468", 0.7), p.sang_(x, y, 60 + 3 * p.t, "#ff6c6c", 0.36, 5)
    R_ = ("#ffd0d0", "#ff7c84", "#e02c48", "#981c3c", "#480c24")
    g = np.maximum(np.abs(XX - x) / 24, (np.abs(XX - x) + np.abs(YY - y) * 1.35) / 32)
    top = YY < y - 5
    p.fill(g < 1.10, R_[4]), p.fill(g < 1, R_[2]), p.fill((g < 1) & (XX < x - 6), R_[1]), p.fill((g < 1) & (XX > x + 9), R_[3]), p.fill((g < 1) & top, R_[1]), p.fill((g < 1) & top & (np.abs(XX - x) < 11), R_[0]), p.fill((g < 1) & (np.abs(YY - y + 5) < 0.8), R_[0])
    for i, (a, b) in enumerate(((x - 14, y - 9), (x + 17, y + 6), (x + 2, y - 15))):
        if i == p.t:
            for k in range(-7, 8):
                p.fill((np.hypot(XX - a - k, YY - b) < 1) | (np.hypot(XX - a, YY - b - k) < 1), "#ffffff")
    b = Nha(40, 26)
    c = ("#b4a8b8", "#847888", "#2a2030")
    b.put(np.hypot(b.xx - 12, b.yy - 10) < 8, c[2]), b.put(np.hypot(b.xx - 28, b.yy - 10) < 8, c[2]), b.put(np.hypot((b.xx - 20) / 13, (b.yy - 20) / 12) < 1, c[2]), b.put(np.hypot(b.xx - 12, b.yy - 10) < 6.4, "#f0a8b4"), b.put(np.hypot(b.xx - 28, b.yy - 10) < 6.4, "#f0a8b4"), b.put(np.hypot((b.xx - 20) / 11.6, (b.yy - 20) / 10.6) < 1, c[1]), b.put(np.hypot((b.xx - 20) / 8, (b.yy - 15) / 5) < 1, c[0])
    if p.t != 1:
        b.R(14, 17, 3, 4, "#1a1018"), b.R(23, 17, 3, 4, "#1a1018"), b.R(14, 17, 1, 1, "#ffffff"), b.R(23, 17, 1, 1, "#ffffff")
    else:
        b.R(14, 19, 3, 1, "#1a1018"), b.R(23, 19, 3, 1, "#1a1018")
    b.R(19, 23, 2, 2, "#f08c9c")
    p.dan(b.a, 316, 104), p.fill((XX > 290) & (XX < 344) & (YY >= 96) & (YY < 101), "#f0e4d4"), p.fill((XX > 290) & (XX < 344) & (YY >= 101) & (YY < 106), "#c8b8a8")


@ve(4, 14)
def tra_tien(p):
    """He gives it back, one by one."""
    p.fill(YY >= 0, "#1c1a30")
    for x in range(0, W, 26):
        p.fill((XX >= x) & (XX < x + 25), ("#22203a", "#201e36", "#26233f")[x // 26 % 3])
    p.fill(YY >= 146, "#2c2438")
    p.fill((XX > 226) & (XX < 326) & (YY > 10) & (YY < 106), "#100e1c"), p.fill((XX > 232) & (XX < 320) & (YY > 16) & (YY < 100), "#3c5494"), p.fill(np.hypot(XX - 290, YY - 42) < 17, "#fff4cc"), p.fill(((np.abs(XX - 276) < 2) | (np.abs(YY - 58) < 2)) & (XX > 232) & (XX < 320) & (YY > 16) & (YY < 100), "#100e1c")
    m = (YY > 100) & (np.abs(XX - 276 + (YY - 60) * 0.95) < 44 + (YY - 100) * 0.1)
    p.fill(m, "#7c94d0", 0.30)
    B = ("#8c6470", "#5c4458", "#3c2e44", "#141020")
    box = (XX > 96) & (XX < 192) & (YY > 134) & (YY < 184)
    lid = (XX > 100) & (XX < 188) & (YY > 86) & (YY < 122)
    for q in (box, lid):
        p.fill(nb(nb(q)), B[3]), p.fill(q, B[1])
    p.fill(lid & (YY > 92), B[2]), p.fill(box & (YY < 140), B[0]), p.fill((XX > 100) & (XX < 188) & (YY > 122) & (YY < 134), "#0c0a14")
    p.fill((np.hypot((XX - 144) / 40, (YY - 132) / 8) < 1), "#f0c040"), p.fill((np.hypot((XX - 140) / 30, (YY - 130) / 5) < 1), "#ffe890"), p.fill(box & (YY < 140), B[0])
    for x in (116, 172):
        p.fill((np.abs(XX - x) < 4) & (box | lid), "#a89058")
    a = to(nguoi_("cau_mot", 2, 0, False), 3)
    p.dan(a, 236, 200, toi="#1c2448", m=0.46)
    for s_ in range(3):
        p.dan(a, 236, 200, k=0.0)
    p.fill(np.hypot((XX - 196) / 8, (YY - 108) / 6) < 1, "#c89c90"), p.fill((np.abs(YY - 112 - (XX - 196) * 0.6) < 5) & (XX > 196) & (XX < 216), "#5c5474")
    for i in range(3):
        y = 112 + ((i * 7 + p.t * 5) % 21)
        d = np.hypot(XX - 186 + i, (YY - y) * (1 + (i + p.t) % 2))
        p.fill(d < 4.6, "#5c3410"), p.fill(d < 3.6, "#ffd850")
    p.mo_(0.5)


@ve(4, 9)
def noi_lang(p):
    p.troi(("#3c3470", "#7c4c84", "#d87478", "#f8ac74", "#ffdc98"), 0, 118), p.sao(40, 40)
    p.doi(104, "#5c4068", 9, 0.022, 4, "#4c365a")
    for x, n in ((44, "n/dinh_lang"), (318, "n/quan_ba_noi")):
        p.dan(h_(n), x, 138, toi="#6c4060", m=0.40)
    p.fill(YY >= 134, "#b07c5c"), p.fill((YY >= 134) & (YY < 138), "#8c5c4c")
    for x in range(8, W, 30):  # lanterns on a string
        y = 26 + 9 * math.sin(x * 0.026 * 3.14) + math.sin(p.q + x)
        p.fill(np.abs(YY - 24 - 9 * np.sin(XX * 0.026 * 3.14)) < 0.7, "#3c2434"), p.sang_(x, y + 9, 15, "#ffc060", 0.5, 3), p.fill(np.hypot((XX - x) / 6, (YY - y - 9) / 7) < 1, ("#f05c48", "#ffb040", "#f07ca0")[x // 30 % 3]), p.fill(np.hypot((XX - x + 2) / 2, (YY - y - 9) / 5) < 1, "#fff0b8")
    p.sang_(180, 150, 130, "#ff9c48", 0.5, 7), lua_(p, 156, 182, 13, 3), lua_(p, 204, 182, 13, 8), lua_(p, 180, 184, 16, 5)
    m = (np.abs(XX - 180) < 72 - np.clip(YY - 146, 0, 60) * 0.9) & (YY > 118) & (YY < 176)
    p.fill(nb(nb(m)), "#1c1420"), p.fill(m, "#4c4454"), p.fill(m & (XX < 134), "#8c8498"), p.fill(m & (XX > 222), "#342c3c")
    t = np.hypot((XX - 180) / 74, (YY - 118) / 14)
    p.fill(t < 1.06, "#1c1420"), p.fill(t < 0.99, "#9c94a8"), p.fill(t < 0.9, "#f8d088"), p.fill(np.hypot((XX - 170) / 40, (YY - 116) / 6) < 1, "#ffe8b0")
    r = rng(5)
    for _ in range(46):
        an, q = r.uniform(0, 6.28), r.uniform(0, 1) ** 0.5
        x, y = int(180 + math.cos(an) * q * 60), int(118 + math.sin(an) * q * 9)
        p.a[y : y + 2, x : x + 4] = C(("#f08c3c", "#fff4e0", "#7cc050")[int(r.integers(3))])
    for i in range(6):
        for q in range(90):
            X, Y = 134 + i * 18 + 9 * math.sin(q / 13 + i * 1.7 + p.q), 110 - q
            p.fill(np.hypot(XX - X, YY - Y) < 3 + q * 0.09, "#fff0e0", max(0, 0.08 - q * 0.0008))
    l = (("chu_noi", 96, 162, 2, 1), ("co_vung", 70, 168, 2, 1), ("thay_nghien", 44, 176, 2, 1), ("ba_voi", 262, 162, 2, 0), ("buoi", 288, 168, 2, 0), ("ve_", 312, 176, 2, 0), ("cua", 118, 194, 1, 0), ("be_", 148, 197, 1, 0), ("vai_", 232, 195, 1, 0), ("nhep", 258, 198, 1, 0), ("te", 20, 190, 2, 1), ("nep", 338, 190, 2, 0))
    for i, (id_, x, y, h, lat) in enumerate(l):
        p.dan(nguoi_(id_, h, 0, bool(lat)), x, y - (2 if (i + p.t) % 4 == 0 else 0), toi="#ff9c50", m=0.08)
    p.dan(toi_(1, 0, 0, 1), 190, 199)


@ve(4, 14)
def u_be(p):
    """The whole night with it under one blanket."""
    p.fill(YY >= 0, "#3c2830")
    for y in range(0, 116, 15):
        p.fill((YY >= y) & (YY < y + 14), ("#4c3434", "#443030", "#523838")[y // 15 % 3]), p.fill((YY >= y) & (YY < y + 1), "#64463f")
    p.fill((XX > 252) & (XX < 326) & (YY > 16) & (YY < 80), "#20161c"), p.fill((XX > 257) & (XX < 321) & (YY > 21) & (YY < 75), "#1c2c5c")
    r = rng(4)
    for i in range(12):
        x, y = int(r.integers(259, 320)), int(r.integers(23, 74))
        if (i + p.t) % 4:
            p.a[y, x] = C("#e8f0ff")
    p.fill((np.abs(XX - 289) < 2) & (YY > 21) & (YY < 75), "#20161c"), p.fill((np.abs(YY - 48) < 2) & (XX > 257) & (XX < 321), "#20161c")
    p.sang_(120, 128, 150, "#ffac54", 0.7 + 0.02 * math.sin(p.q), 8)
    p.fill(YY >= 116, "#9c7038")
    r = rng(9)
    for _ in range(1300):
        x, y, l, d = int(r.integers(W)), int(r.integers(114, H)), int(r.integers(4, 12)), r.uniform(-0.6, 0.6)
        c = ("#f0d084", "#d8b058", "#b88840", "#7c5428")[int(r.integers(4))]
        for q in range(l):
            X, Y = x + q, int(y + q * d)
            if X < W and 114 <= Y < H:
                p.a[Y, X] = C(c)
    p.sang_(120, 140, 120, "#ffac54", 0.26, 5)
    b = Nha(22, 34)
    b.B(4, 8, 14, 20, "#ffd860", "#4c2c20"), b.R(8, 12, 6, 12, "#fffbe0"), b.R(2, 27, 18, 5, "#5c3824"), b.R(6, 3, 10, 5, "#5c3824"), b.R(10, 0, 2, 4, "#5c3824")
    p.dan(to(b.a, 1), 66, 172)
    a = toi_(0, 0, 0, 1)
    a = to(np.concatenate([a[:30], a[36:]]), 3)
    p.dan(a, 164, 192)
    z = round(1.2 * math.sin(p.q))
    c = to(h_("a/bo_con.dom.trai0"), 3)
    p.dan(c, 206, 194 - z)
    m = (np.hypot((XX - 196) / 66, (YY - 184) / 32) < 1) & (YY > 160 - z + 4 * np.sin(XX * 0.08))  # the blanket
    p.fill(nb(m), "#4c1c2c"), p.fill(m, "#c84c58"), p.fill(m & ((XX.astype(int) // 13 + YY.astype(int) // 11) % 2 == 0), "#e87c74"), p.fill(m & (YY > 188), "#8c3044"), p.fill(m & (YY < 164 - z + 4 * np.sin(XX * 0.08)), "#ffd0b8")
    p.mo_(0.5)


@ve(1)
def dep_trai(p):
    """Forty of them, all left."""
    G = ("#f0b878", "#c08850", "#8c5834", "#3c2018")
    p.fill(YY >= 0, "#8cbc64")
    n = noise(H, W, 24, 3, 2) + (BAY - 0.5) * 0.14
    p.fill(n > 0.6, "#9cc870"), p.fill((XX < 20) | (XX > 340), "#8cbc64")
    m = (np.abs(XX - 180) < 158) & (np.abs(YY - 102) < 90)
    p.fill(nb(nb(m)), G[3]), p.fill(m, G[1]), p.fill(m & (YY < 20), G[0])
    p.fill((np.abs(XX - 180) < 144) & (np.abs(YY - 102) < 76), G[3]), p.fill((np.abs(XX - 180) < 141) & (np.abs(YY - 102) < 73), "#5c3a28")
    for x in (28, 332):
        for y in (22, 182):
            p.fill(np.hypot(XX - x, YY - y) < 3, "#585c70")
    r = rng(7)
    cl = (("#f0685c", "#b83c40"), ("#5cb0e8", "#3478b8"), ("#ffc04c", "#d08820"), ("#7cd070", "#409848"), ("#e88cc0", "#b45090"), ("#a48ce8", "#6c54b8"))
    k = 0
    for j in range(4):
        for i in range(10):
            x, y = 54 + i * 28 + r.uniform(-4, 4), 48 + j * 36 + r.uniform(-4, 4)
            an = r.uniform(-0.6, 0.6)
            c, s = math.cos(an), math.sin(an)
            u, v = (XX - x) * c + (YY - y) * s, -(XX - x) * s + (YY - y) * c
            cc = cl[(i * 7 + j * 3) % 6]
            m = (np.hypot((u + v * 0.08) / (9.5 - np.clip(v, -20, 20) * 0.10), v / 19) < 1)
            p.fill(nb(m), "#2c1820"), p.fill(m, cc[0]), p.fill(m & (u > 4), cc[1]), p.fill(m & (np.hypot(u / 6, (v - 10) / 6) < 1), cc[1], 0.4)
            for s_ in (-1, 1):  # the strap, its toe hole on the right: a left one
                for t in np.linspace(0, 1, 16):
                    p.fill(np.hypot(u - 2 + t * (6.5 * s_ + 2) - 0, v + 11 - t * 13) < 1.3, "#fff4dc")
            k += 1
    p.fill((XX * 0.7 + YY) < 120, "#fff4c0", 0.16), p.mo_(0.3)


@ve(2, 34)
def hot_giong(p):
    """The whole village looks at a grain."""
    p.fill(YY >= 0, "#cc9870")
    n = noise(H, W, 16, 6, 3) + (BAY - 0.5) * 0.14
    p.fill(n > 0.58, "#d8a880"), p.fill(n > 0.74, "#e4b890"), p.fill(n < 0.3, "#b88460")
    l = ("ong_hao", "ba_voi", "chu_tinh", "chi_tam", "bac_nho", "mo_")
    for i, id_ in enumerate(l):
        x, y = 32 + i * 59, 96 + (i % 2) * 7
        p.fill(np.hypot((XX - x) / 24, (YY - y) / 5) < 1, "#8c5c40", 0.6), p.dan(to(nguoi_(id_, 0), 2), x, y + (p.t if i % 2 else 1 - p.t))
    d = np.hypot((XX - 180) / 128, (YY - 138) / 46)
    p.fill(d < 1, "#fff0c8", 0.24), p.fill(d < 0.7, "#fff0c8", 0.24)
    p.fill((np.hypot((XX - 190) / 26, (YY - 156) / 5) < 1), "#8c5c40", 0.7)
    q = np.hypot((XX - 180) / 17, (YY - 142) / 14)
    p.fill(q < 1.1, "#241418"), p.fill(q < 0.98, "#6c4438"), p.fill((q < 0.98) & (np.hypot((XX - 175) / 13, (YY - 136) / 9) < 1), "#94685a")
    for i in range(12):
        an = i * 0.52
        p.fill((q < 0.9) & (np.abs((XX - 180) * math.sin(an) - (YY - 142) * math.cos(an) + 3 * np.sin(XX * 0.5 + YY * 0.4)) < 0.7), "#4c2c28")
    p.fill(np.hypot((XX - 173) / 3, (YY - 134) / 2) < 1, "#e8c8b8")
    a = to(nguoi_("anh_mom", 2, 0, False)[:40], 2)
    p.dan(a, 322, 196)
    for x, y in ((302, 118), (310, 128)):
        p.fill((np.abs(XX - x) < 2 - np.clip(y - YY, 0, 4) * 0.4) & (np.abs(YY - y - p.t * 2) < 4), "#8cd4f8")
    p.mo_(0.2, "#5c3020")


def cho_(p, len_):
    """A board for the price: what everybody looks at, on market day and on any other."""
    p.troi(("#fcd890", "#fce4a8", "#fff0c8") if len_ else ("#8c98b0", "#a8b0c0", "#c4c8cc"), 0, 116)
    if not len_:
        p.may_(4, -20, 90, ("#7c88a0", "#94a0b4", "#acb4c4"), 50, 0.42, 3.2)
    p.fill(YY >= 118, "#d8a468" if len_ else "#a88c78")
    for x, n in ((38, "n/tap_hoa"), (326, "n/buu_tram")):
        p.dan(h_(n), x, 128, toi="#fcd890" if len_ else "#98a0b0", m=0.45)
    G = ("#e8b070", "#b87c48", "#84522f", "#3c2018")
    for x in (120, 240):
        p.fill((np.abs(XX - x) < 7) & (YY > 26) & (YY < 172), G[3]), p.fill((np.abs(XX - x) < 5) & (YY > 26) & (YY < 172), G[1])
    p.fill((XX > 98) & (XX < 262) & (YY > 24) & (YY < 118), G[3]), p.fill((XX > 101) & (XX < 259) & (YY > 27) & (YY < 115), G[1]), p.fill((XX > 107) & (XX < 253) & (YY > 33) & (YY < 109), "#34705c"), p.fill((XX > 107) & (XX < 253) & (YY > 33) & (YY < 36), "#24503f")
    c = "#ffe070" if len_ else "#f49c8c"
    z = round(3 * math.sin(p.q)) * (-1 if len_ else 1)
    s_ = 1 if len_ else -1
    m = ((np.abs(XX - 180) < 12) & (np.abs(YY - 71 - s_ * 16 - z) < 17)) | ((np.abs(XX - 180) < (YY - 38 - z) * 1.05 if len_ else np.abs(XX - 180) < (104 + z - YY) * 1.05) & ((YY < 64 + z) if len_ else (YY > 78 + z)) & (np.abs(XX - 180) < 28))
    r = rng(5)
    p.fill(m, c), p.fill(m & (((XX * 3 + YY * 5).astype(int) % 11) == 0), "#34705c", 0.5)
    for x in (130, 230):  # coins, or none
        for i in range(4 if len_ else 1):
            d = np.hypot((XX - x) / 14, (YY - 98 + i * 9) / 5)
            p.fill(d < 1, "#ffffff" if len_ else "#c8d8d0"), p.fill(d < 0.74, "#e0b83c" if len_ else "#8c9c90")
    for i, (x, k) in enumerate(((32, "i/cu_cai"), (86, "i/ca_chua"), (274, "i/bi_do"), (328, "i/ca_rot"))):
        a = np.hypot((XX - x) / 28, (YY - 178) / 18)
        p.fill(a < 1.05, "#5c3820"), p.fill(a < 0.97, "#c89050"), p.fill((a < 0.97) & (((XX + YY).astype(int) // 4 + (XX - YY).astype(int) // 4) % 2 == 0), "#a87038"), p.fill(np.hypot((XX - x) / 27, (YY - 166) / 7) < 1, "#5c3820")
        if not len_ or i % 2 == 0:
            for dx, dy in ((-13, 0), (0, -3), (13, 0), (-6, 5), (7, 5)):
                p.dan(h_(k), x + dx, 172 + dy)
    if len_:
        for i, (id_, x) in enumerate((("chi_tam", 128), ("bac_nho", 158), ("co_sim", 206), ("ong_dau", 236))):
            p.dan(nguoi_(id_, 1), x, 192 - (3 if (i + p.t) % 2 else 0))
    else:
        p.dan(nguoi_("bac_nho", 1), 160, 192), p.dan(nguoi_("co_sim", 1), 206, 194)
    p.mo_(0.14, "#6c3c1c")


@ve(4, 11)
def gia_len(p):
    cho_(p, True)


@ve(4, 14)
def gia_xuong(p):
    cho_(p, False)


@ve(6, 13)
def tau_lon(p):
    p.troi(("#7cb4e0", "#a4ccec", "#d4e4ec", "#fce8cc", "#fcd8a8"), 0, 118), p.may_(6, 10, 100, ("#d8e0e8", "#f0f0ec", "#ffffff"), 50, 0.46, 3.2)
    p.fill(YY >= 112, "#3c84ac")
    for y in range(114, H, 3):
        p.fill((YY == y) & (np.sin(XX * (0.22 - (y - 112) * 0.0012) + y * y * 0.37 + p.q) > 0.4), "#8cc8dc")
    d = round(1.3 * math.sin(p.q))
    b = Nha(230, 170)
    G = ("#e8a870", "#b06c44", "#7c4434", "#2c1820")
    for x0, w, t, l in ((114, 70, 8, 78), (166, 46, 26, 62), (62, 46, 22, 64)):
        b.R(x0 - 2, 0 + t - 8, 5, 128 - t, G[3]), b.R(x0 - 1, t - 7, 2, 126 - t, G[1])
        sail = b.da_giac((x0 - w // 2, t + 4), (x0 + w // 2, t), (x0 + w // 2 + 6, t + l), (x0 - w // 2 + 4, t + l + 5))
        b.put(nb(sail), G[3]), b.put(sail, "#f8ecd0"), b.put(sail & (b.xx > x0 + w * 0.18), "#e0ccA4".lower())
        for k in range(1, 6):
            b.put(sail & (np.abs(b.yy - t - 2 - k * l // 6) < 1), "#c8a878")
        q = w * 0.012
        b.put(sail & ((np.hypot((b.xx - x0 + 3 * q) / (11 * q), (b.yy - t - l * 0.46) / (6 * q)) < 1) | ((np.abs(b.yy - t - l * 0.46) < (b.xx - x0 - 5 * q) * 0.8) & (b.xx < x0 + 14 * q) & (b.xx > x0 + 5 * q))), "#3c7cb0")
    hull = b.da_giac((6, 104), (40, 116), (184, 116), (226, 96), (204, 156), (34, 158))
    b.put(nb(nb(hull)), G[3]), b.put(hull, G[1]), b.put(hull & (b.yy < 122), G[0]), b.put(hull & (b.yy > 142), G[2]), b.put(hull & (np.abs(b.yy - 130) < 2), "#f8dc98")
    for x in range(52, 190, 22):
        b.put(np.hypot(b.xx - x, b.yy - 138) < 4.4, G[3]), b.put(np.hypot(b.xx - x, b.yy - 138) < 3, "#ffd860")
    b.put((np.hypot((b.xx - 212) / 4, (b.yy - 108) / 3) < 1), "#ffffff"), b.put((np.hypot((b.xx - 213) / 1.6, (b.yy - 108) / 1.6) < 1), G[3])
    p.dan(b.a, 208, 172 + d)
    for x in range(100, 320, 5):
        p.fill(np.hypot(XX - x, (YY - 168 - d - math.sin(x)) * 1.8) < 5, "#d8f0f4", 0.8)
    p.fill((YY > 176) | ((XX < 78) & (YY > 164)), G[3]), p.fill((YY > 178) & (YY < 186), G[0]), p.fill((YY >= 186), G[1])
    for x in range(0, W, 21):
        p.fill((np.abs(XX - x) < 0.8) & (YY > 178), G[2])
    for x, y, n in ((30, 180, "v/thung_ganh"), (66, 184, "v/gio_qua"), (106, 186, "v/dong_qua"), (318, 188, "v/thung_roi")):
        p.dan(h_(n), x, y + 4)
    p.dan(nguoi_("song_", 2, 0, True), 148, 194), p.dan(toi_(2, 0, 0, 1), 180, 195), p.dan(nguoi_("ong_chai", 2, 0, True), 262, 195), p.dan(nguoi_("nom_nam", 2, 1 + p.t // 3, True) if False else nguoi_("ke", 2, 1 + p.t // 3 % 2, True), 236, 197)


# ------------------------------------------------------------------ how it begins
@ve(4, 9)
def thu_ong(p):
    """A flat in the city, and a letter with one line."""
    p.fill(YY >= 0, "#2c3048")
    for x in range(0, W, 34):
        p.fill((XX >= x) & (XX < x + 17), "#30344e")
    p.fill((XX > 126) & (XX < 342) & (YY > 8) & (YY < 118), "#181a2c"), p.fill((XX > 132) & (XX < 336) & (YY > 14) & (YY < 112), "#26345c")
    g = (XX > 132) & (XX < 336) & (YY > 14) & (YY < 112)
    p.fill(g & (YY > 60), "#34406c")
    r = rng(5)
    for i in range(15):  # houses without end
        x, w, h = 128 + i * 15 + r.uniform(-4, 4), r.uniform(9, 17), r.uniform(24, 78)
        m = g & (XX > x) & (XX < x + w) & (YY > 112 - h)
        p.fill(m, ("#1c2440", "#222b4c", "#182038")[i % 3])
        for y in range(int(116 - h), 110, 6):
            for u in range(int(x + 2), int(x + w - 2), 4):
                if r.random() < 0.42:
                    p.fill(g & (XX >= u) & (XX < u + 2) & (YY >= y) & (YY < y + 3), ("#ffd880", "#ffe8b0", "#8cc8f0")[int(r.integers(3))])
    q = rng(60 + p.t)
    for _ in range(80):  # rain on the pane
        x, y, l = int(q.integers(132, 336)), int(q.integers(10, 108)), int(q.integers(4, 10))
        p.fill(g & (np.abs(XX - x + (YY - y) * 0.25) < 0.7) & (YY >= y) & (YY < y + l), "#8ca4d8", 0.6)
    p.fill(((np.abs(XX - 234) < 3) | (np.abs(YY - 64) < 2)) & g, "#181a2c")
    p.fill((XX > 120) & (XX < 348) & (YY > 112) & (YY < 121), "#4c4864"), p.fill((XX > 120) & (XX < 348) & (YY > 113) & (YY < 115), "#6c6888")
    p.sang_(84, 86, 150, "#ffc878", 0.62 + 0.02 * math.sin(p.q), 8)
    p.fill(YY >= 140, "#5c3c34"), p.fill(YY >= 142, "#8c5c48"), p.fill((YY >= 142) & (YY < 146), "#c08c6c"), p.fill(np.abs(YY - 172) < 0.8, "#74493c")
    b = Nha(64, 96)  # the lamp
    b.put((np.abs(b.xx - 30) < 22 - np.clip(34 - b.yy, 0, 40) * 0.42) & (b.yy > 6) & (b.yy < 35), "#3c2424"), b.put((np.abs(b.xx - 30) < 20 - np.clip(34 - b.yy, 0, 40) * 0.42) & (b.yy > 8) & (b.yy < 34), "#ffe49c"), b.R(28, 35, 5, 46, "#3c2424"), b.R(29, 35, 2, 46, "#c8a070"), b.put(np.hypot((b.xx - 30) / 19, (b.yy - 84) / 7) < 1, "#3c2424"), b.put(np.hypot((b.xx - 30) / 17, (b.yy - 83) / 5) < 1, "#a87850")
    p.dan(b.a, 66, 160)
    q = np.zeros((H, W), np.uint8)
    cv2.fillPoly(q, [np.array([(138, 150), (246, 144), (258, 190), (142, 196)])], 1)
    p.fill(sh(q > 0, 3, 3), "#4c3028", 0.6), p.fill(nb(q > 0), "#4c3028"), p.fill(q > 0, "#fff4d8"), p.fill((q > 0) & (np.abs(YY - 170 + (XX - 200) * 0.05) < 0.8), "#e0cca4")
    for u in range(70):
        X, Y = 164 + u, 162 - u * 0.055 + 2.2 * math.sin(u * 0.9) * (1 if u % 13 < 9 else 0.1)
        if u % 13 < 11:
            for t in range(2):
                p.a[int(Y) + t, int(X)] = C("#3c4878")
    q = np.zeros((H, W), np.uint8)  # its envelope
    cv2.fillPoly(q, [np.array([(268, 152), (330, 158), (324, 194), (262, 188)])], 1)
    p.fill(nb(q > 0), "#4c3028"), p.fill(q > 0, "#e8c898"), p.fill((q > 0) & (np.abs((YY - 172) - np.abs(XX - 297) * 0.5 + 9) < 0.9), "#b89060"), p.fill((np.abs(XX - 316) < 5) & (np.abs(YY - 163) < 5), "#c8584c")
    a = to(toi_(2, 0, 1, 1, True), 2)
    m = np.zeros((H, W), np.uint8)
    k = Nha(30, 26)  # a cup gone cold
    k.B(4, 8, 16, 15, "#e4ecf4", "#3c3450"), k.R(6, 9, 3, 12, "#ffffff"), k.B(20, 11, 6, 8, "#8c94b0", "#3c3450"), k.put(np.hypot((k.xx - 12) / 7, (k.yy - 9) / 2) < 1, "#6c4430")
    p.dan(k.a, 116, 176)
    p.mo_(0.5)


def xe_do_(t=0):
    """The country bus."""
    b = Nha(132, 74)
    k, c, c2, c3 = "#2c2438", "#4cb4b0", "#8ce0d4", "#2c7c84"
    b.B(20, 4, 74, 11, "#b07c4c", k)  # what people take along
    for x, w, h, q in ((22, 18, 10, "#d85c4c"), (42, 14, 7, "#f0c860"), (58, 20, 11, "#8c6cb0"), (80, 12, 8, "#7cb458")):
        b.B(x, 13 - h, w, h, q, k)
    b.R(16, 14, 88, 2, k)
    body = b.da_giac((6, 24), (12, 16), (108, 16), (122, 36), (126, 38), (126, 60), (6, 60))
    b.put(nb(nb(body)), k), b.put(body, "#fff4dc"), b.put(body & (b.yy > 38), c), b.put(body & (b.yy > 38) & (b.yy < 42), c2), b.put(body & (b.yy > 53), c3)
    for x in (12, 32, 52, 72):
        b.B(x, 21, 17, 14, "#8cc8e8", k), b.put((b.xx > x) & (b.xx < x + 16) & (b.yy > 21) & (b.yy < 34) & (b.xx + b.yy - x < 32), "#d4f0fc")
    b.put(nb(b.da_giac((93, 21), (106, 21), (117, 36), (93, 36))), k), b.put(b.da_giac((93, 21), (106, 21), (117, 36), (93, 36)), "#a8d8f0")
    b.R(120, 44, 6, 6, "#fff0a0"), b.R(4, 56, 124, 3, "#c8ccd8")
    for x in (30, 98):
        b.put(np.hypot(b.xx - x, b.yy - 60) < 12, k), b.put(np.hypot(b.xx - x, b.yy - 60) < 6, "#c8ccd8")
        for i in range(4):
            an = t + i * math.pi / 2
            b.put(np.hypot(b.xx - x - 4 * math.cos(an), b.yy - 60 - 4 * math.sin(an)) < 1.3, "#5c5870")
    q = toi_(2, 0, 0, 1)[4:22]  # and the only one in it
    yy, xx = np.nonzero(q[..., 3])
    for y, x in zip(yy, xx):
        if 22 <= y + 20 < 34 and 53 <= x + 45 < 68:
            b.a[y + 20, x + 45] = q[y, x]
    return b.a


@ve(4, 5)
def xe_do(p):
    """Out of the city, against the stream."""
    p.troi(("#6ca8dc", "#94c4e8", "#c8e0e8", "#fce8cc", "#fcd4a4"), 0, 112), p.trang(278, 78, 19, "#fffbe4", "#ffe4a8", False), p.may_(6, 6, 90, ("#e4dce0", "#f8ece0", "#ffffff"), 48, 0.47, 3.2)
    p.doi(88, "#8cb0b8", 16, 0.016, 4), p.doi(102, "#6c9c8c", 10, 0.024, 8, "#5f8f80")
    p.fill(YY >= 112, "#8cc460")
    for j in range(8):  # rice, field behind field
        y = 113 + j * 3 + j * j * 0.55
        p.fill((YY >= y) & (YY < y + 1.2), "#5c9c4c")
        p.fill((YY >= y + 1.2) & (np.sin(XX * (0.9 - j * 0.07) + j * 2) > 0.2) & (YY < y + 3 + j * 0.6), ("#b4e07c", "#a4d470")[j % 2])
    for x, n, s_ in ((36, "v/cay_dua", 1), (322, "v/cay_cau", 1), (128, "v/cay_tre", 1)):
        if any(k.startswith(n) for k in _at):
            p.dan(h_(n), x, 146, toi="#b8d0a0", m=0.14)
    p.fill(YY >= 150, "#d8a870"), p.fill((YY >= 150) & (YY < 153), "#5c9c4c"), p.fill((YY > 153) & (YY < 156), "#f0c890"), p.fill(YY >= 188, "#7cb854"), p.fill((YY >= 186) & (YY < 188), "#b88450")
    r = rng(4)
    for i in range(60):
        x, y = int((r.integers(0, W) - p.t * 9) % W), int(r.integers(158, 185))
        p.a[y, x : x + 3] = C(("#c08c58", "#f0c890")[i % 2])
    z = (0, 1, 0, 1)[p.t]
    p.fill(np.hypot((XX - 186) / 62, (YY - 184) / 4) < 1, "#8c6440", 0.6), p.dan(xe_do_(p.q / 2), 186, 184 - z)
    for i in range(9):  # dust
        x, y, s_ = 116 - i * 11 - p.t * 2, 178 - i * 1.7 - (i * 5 + p.t) % 4, 4 + i * 1.5
        p.fill(np.hypot(XX - x, (YY - y) * 1.2) < s_, "#f4dcb0", 0.5 - i * 0.045)
    for i, (x, y) in enumerate(((92, 40), (108, 34), (126, 42), (70, 50))):
        f = 1 if (p.t + i) % 4 < 2 else -1
        for q in range(1, 5):
            for d in (-1, 1):
                p.fill((np.abs(XX - x - d * q) < 0.8) & (np.abs(YY - y + f * (q // 2)) < 0.8), "#4c5878")
    co_truoc(p, 194, ("#4c8c44", "#5ca04c", "#74b858"), 7, (4, 11), 120)


@ve(6, 12)
def dau_lang(p):
    """The gate, the banyan, and nobody else."""
    p.troi(("#74b4e8", "#9ccdf0", "#cce8f4", "#f4f4e4"), 0, 112), p.may_(4, 2, 84, ("#dce8f0", "#f4f8f8", "#ffffff"), 46, 0.47, 3.2)
    p.doi(94, "#8cbca8", 12, 0.02, 5), p.doi(108, "#74ac80", 8, 0.026, 9, "#669c74")
    for x, n in ((156, "n/nha_ba_voi"), (246, "n/nha_ong"), (92, "n/tap_hoa")):
        p.dan(h_(n), x, 136, toi="#d0e4e0", m=0.36)
    p.fill(YY >= 126, "#84c45c")
    m = (np.abs(XX - 180 - 12 * np.sin(YY * 0.05)) < 14 + (YY - 126) * 0.52) & (YY >= 126)
    p.fill(m, "#e8c48c"), p.fill(m & (np.sin(XX * 0.7 + YY * 1.3) > 0.93), "#c89c68")
    for i in range(3):  # smoke from a kitchen
        for q in range(46):
            X, Y = 250 + i * 3 + 6 * math.sin(q / 9 + p.q + i), 66 - q
            p.fill(np.hypot(XX - X, YY - Y) < 2 + q * 0.1, "#ffffff", max(0, 0.16 - q * 0.003))
    p.dan(h_("v/cay_da"), 292, 172), p.dan(h_("n/cong_lang"), 180, 176)
    for x in (22, 60, 98):
        p.dan(h_("v/cay_dao0"), x, 168 + (x % 7), 1)
    r = rng(6)
    for i in range(46):  # the first blossom comes down
        x, y = (r.integers(0, W) + int(5 * math.sin(p.q + i)) + p.t * 4) % W, (r.integers(0, H) + p.t * (H // 6)) % H
        p.fill((np.abs(XX - x) < 1.1) & (np.abs(YY - y) < 0.8), ("#ffb8cc", "#ffe0e8")[i % 2])
    p.fill(np.hypot((XX - 176) / 17, (YY - 194) / 3) < 1, "#a87c50", 0.6)
    b = Nha(20, 18)
    b.B(1, 5, 17, 12, "#a8603c", "#3c2018"), b.R(2, 9, 15, 2, "#e0a060"), b.B(6, 1, 7, 5, "#a8603c", "#3c2018"), b.R(7, 3, 5, 2, "#ffffff"), b.R(8, 9, 3, 3, "#ffe08c")
    p.dan(b.a, 194, 195), p.dan(toi_(1, 0, 0, 1), 174, 195)
    co_truoc(p, 196, ("#4c9444", "#5ca84c", "#7cc45c"), 9, (3, 9), 90)


@ve(2, 36)
def nha_hoang(p):
    """Three years nobody has worked the field; the house is swept."""
    p.troi(("#94b8cc", "#b0ccd4", "#d4dcd0", "#e8e0c0"), 0, 116), p.may_(9, 10, 90, ("#c0ccd0", "#d4dcd8", "#e8ece4"), 50, 0.46, 3.2)
    p.doi(102, "#84a48c", 9, 0.022, 6, "#769680"), p.fill(YY >= 118, "#8ca858")
    p.dan(h_("n/nha_minh1.0"), 110, 150, toi="#a89c7c", m=0.30)
    r = rng(3)
    q = np.array(Image.fromarray(h_("v/rao")).rotate(-24, expand=True, resample=0))
    for x, y, t in ((206, 152, 0), (224, 156, 1), (262, 152, 0), (296, 156, 1), (318, 152, 0)):
        p.dan(q if t else h_("v/rao"), x, y, toi="#8c8468", m=0.3)
    p.dan(h_("v/gieng"), 188, 146, toi="#a89c7c", m=0.25)
    for j in range(5):
        y = 154 + j * 9
        for i in range(26):
            x = i * 15 + (j % 2) * 8 + r.uniform(-5, 5)
            k = r.random()
            n = "v/co1" if k < 0.42 else "v/co2" if k < 0.66 else "v/da" if k < 0.76 else "v/gocay" if k < 0.82 else "v/canh" if k < 0.9 else None
            if n:
                p.dan(h_(n), x, y)
    co_truoc(p, 184, ("#5c7c3c", "#7c9c48", "#a4b85c", "#c8c078"), 11, (14, 44), 230, 0.25 if p.t else -0.1)
    for x, y in ((64, 150), (232, 146), (330, 158), (150, 158)):
        p.fill(np.hypot(XX - x, YY - y) < 3, "#ffe070"), p.fill(np.hypot(XX - x, YY - y) < 1.2, "#c87c34")
    p.mo_(0.16)


@ve(4, 16)
def hai_ong_chau(p):
    """Long ago: a whole afternoon for one seedling."""
    p.troi(("#f0b468", "#fccc80", "#ffe4a4", "#fff0c4"), 0, 120), p.trang(262, 84, 26, "#fffbe4", "#ffe098", False), tia(p, 262, 84, 300, "#fff8d8", 0.12, 11, 0.02 * p.t, 126)
    p.doi(110, "#d8a868", 10, 0.02, 4, "#c89858"), p.dan(h_("n/nha_minh1.0"), 74, 146, toi="#ffcc80", m=0.34), p.dan(h_("v/cay_dam0"), 330, 152, toi="#ffc070", m=0.38)
    p.fill(YY >= 134, "#c89460")
    for j in range(5):
        p.fill((YY > 140 + j * 8 + j * j) & (YY < 142 + j * 9 + j * j), "#b07c4c")
    x, y = 196, 178
    p.fill(np.hypot((XX - x) / 26, (YY - y) / 7) < 1, "#8c5c38"), p.fill(np.hypot((XX - x) / 22, (YY - y + 1) / 5) < 1, "#a46c44")
    z = 0.10 * math.sin(p.q)
    for t in np.linspace(0, 1, 40):
        p.fill(np.hypot(XX - x - 3 * math.sin(t * 2 + z), YY - y + t * 19) < 1.3, "#5ca44c")
    for s_ in (-1, 1):
        an = -0.5 + z
        u, v = (XX - x - 3 * math.sin(2 + z)) * s_, YY - y + 19
        p.fill(np.hypot((u - 8) / 8, (v + 3 + u * 0.2) / 4) < 1.12, "#3c7c3c"), p.fill(np.hypot((u - 8) / 8, (v + 3 + u * 0.2) / 4) < 0.96, "#a4e46c")
    p.sang_(x, y - 18, 30, "#fffcd8", 0.5, 4)
    a = to(nguoi_("ong_nghe", 2, 0, True), 2)  # one sees his back and his straw hat
    b = to(np.concatenate([nguoi_("ong_roi", 2, 0, True)[:31], nguoi_("ong_roi", 2, 0, True)[37:]]), 2)
    c = to(np.concatenate([nguoi_("cua", 2, 0, False)[:33], nguoi_("cua", 2, 0, False)[37:]]), 2)
    for q, X in ((b, 136), (c, 254)):
        p.fill(np.hypot((XX - X) / 28, (YY - 188) / 5) < 1, "#8c5c38", 0.6), p.dan(q, X, 190, den="#6c3c34"), p.dan(q, X, 190, 0.34)
    r = rng(7)
    for i in range(34):
        x, y = (r.integers(0, W) + p.t * 3) % W, (r.integers(20, 180) - p.t * 4) % H
        p.fill(np.hypot(XX - x, YY - y) < 1.1, "#fffbe0", 0.8)


# ------------------------------------------------------------------ the title, in four seasons
def tua_(p, m):
    """The village from the hill above it."""
    import tranh_lang

    nho = lambda n, k: tranh_lang.nho(n, m, k, "#3c2838")
    sky = (("#84c0ec", "#a8d4f0", "#d0e8f0", "#fce8e4", "#fcd8d0"), ("#4c9ce4", "#6cb4ec", "#98ccf0", "#c8e8f8", "#e8f6f8"), ("#e88c58", "#f4a868", "#fcc880", "#ffe0a0", "#fff0c4"), ("#8c9cd0", "#a8b4dc", "#c8cce8", "#e4dcec", "#f8e4e0"))[m]
    p.troi(sky, 0, 92)
    if m == 2:
        p.trang(236, 66, 17, "#fffbe4", "#ffe098", False)
        tia(p, 236, 66, 260, "#fff4c8", 0.10, 13, 0.02 * p.t, 100)
    p.may_(21 + m, 0, 74, (("#e8dce8", "#f4ecf0", "#ffffff"), ("#c4dcf4", "#e4f0fc", "#ffffff"), ("#f0a878", "#f8c898", "#ffe8c4"), ("#b8c0e0", "#d0d4ec", "#ecebf8"))[m], 44, 0.44, 3.4)
    far = (("#a8c0dc", "#c0d4e8"), ("#88b0d8", "#a8c8e4"), ("#c89c98", "#dcb4a4"), ("#a4b0d4", "#c4cce4"))[m]
    r = rng(12)
    top = np.full(W, 99.0)
    who = np.zeros(W)
    for x, y, t in ((20, 46, 0.62), (74, 30, 0.6), (128, 50, 0.66), (300, 40, 0.58), (348, 30, 0.6), (190, 60, 0.7)):
        c = y + np.abs(np.arange(W) - x) * t + 1.5 * np.sin(np.arange(W) * 0.7 + x) + 0.9 * np.sin(np.arange(W) * 1.9)
        who = np.where(c < top, np.arange(W) - x, who)
        top = np.minimum(top, c)
    z = YY >= top[None]
    p.fill(z, far[0]), p.fill(z & (who[None] + 2 * np.sin(YY * 0.8) < 0), far[1])
    p.fill(z & (YY - top[None] < 9 + 3 * np.sin(XX * 0.9)), "#ffffff" if m != 2 else "#fff0dc", 0.92)
    p.fill(z & (YY - top[None] < 9 + 3 * np.sin(XX * 0.9)) & (who[None] > 0), ("#d4e0f0", "#d0e4f4", "#f0c8b0", "#ccd4ec")[m], 0.9)
    hill = (("#7cb894", "#6cac84"), ("#5ca880", "#4c9870"), ("#c08c58", "#b07c4c"), ("#a8bcd8", "#98acc8"))[m]
    p.doi(86, hill[0], 9, 0.021, 5, hill[1]), p.doi(97, tone_k(hill[0], -0.1), 6, 0.03, 8)
    gr = (("#9cd868", "#84c850", "#68b044"), ("#80cc50", "#68b844", "#4c9c3c"), ("#e4c064", "#d0a84c", "#b48c3c"), ("#f4f8fc", "#e0e8f4", "#c8d4ec"))[m]
    p.fill(YY >= 104 + 2 * np.sin(XX * 0.03), gr[1])
    p.fill((YY >= 104) & (noise(H, W, 30, 4) + (BAY - 0.5) * 0.2 > 0.56), gr[0]), p.fill((YY >= 104) & (noise(H, W, 26, 9) + (BAY - 0.5) * 0.2 < 0.36), gr[2])
    # the river, from the hills to the right corner
    path = np.array([(258, 100), (246, 108), (262, 118), (292, 126), (304, 138), (288, 152), (270, 168), (262, 186), (270, 204)], np.float32)
    w = np.zeros((H, W), bool)
    pts = tranh_lang.duong(path)
    for i, (x, y) in enumerate(pts):
        w |= np.hypot(XX - x, (YY - y) * 1.6) < 2.5 + 10 * (i / len(pts)) ** 1.3
    rim = nb(nb(w)) & ~w
    p.fill(rim, ("#4c8c44", "#3c8038", "#a47838", "#b0bcd8")[m]), p.fill(w, ("#6cbce8", "#4cacec", "#e8a878", "#a8c4e8")[m]), p.fill(w & sh(rim, 0, 1), ("#a8dcf4", "#94d4f8", "#ffd8a0", "#dce8f8")[m])
    q = rng(30 + p.t)
    for _ in range(60):
        x, y = int(q.integers(200, W - 4)), int(q.integers(100, H))
        if w[y, x] and w[y, x + 3]:
            p.a[y, x : x + 3] = C(("#e8f8ff", "#ffffff", "#fff4d0", "#ffffff")[m])
    # the village
    for n, k, x, y in (("n/den_lang", 0.34, 28, 116), ("n/nha_truong_lang", 0.34, 78, 113), ("n/dinh_lang", 0.4, 158, 117), ("n/thu_vien", 0.36, 226, 113), ("n/nha_hao", 0.34, 318, 113), ("v/cay_dam0", 0.4, 50, 116), ("v/cay_xanh0", 0.4, 104, 114), ("v/cay_dao0", 0.42, 204, 114), ("v/cay_thong0", 0.4, 284, 112), ("v/cay_dam1", 0.4, 350, 116),
                       ("n/quan_ba_noi", 0.36, 54, 134), ("n/tap_hoa", 0.36, 218, 133), ("v/cay_xanh1", 0.44, 14, 134), ("v/cay_non0", 0.44, 92, 134), ("v/cay_dao1", 0.44, 188, 135), ("n/nha_det", 0.34, 336, 134), ("v/cay_non1", 0.44, 310, 128)):
        p.dan(nho(n, k), x, y)
    lit = "#ffe07c"
    if m in (2, 3):  # lamps are lit already
        for x, y in ((36, 128), (72, 129), (212, 128), (228, 128), (146, 112), (170, 112), (320, 108), (336, 128)):
            p.sang_(x, y, 9, lit, 0.55, 4)
    for x, y in ((62, 104), (228, 104), (326, 88)):  # smoke of the kitchens
        for u in range(30):
            X, Y = x + 4 * math.sin(u / 6 + p.q + x) + u * 0.25, y - u
            p.fill(np.hypot(XX - X, YY - Y) < 1.2 + u * 0.09, "#ffffff", max(0, 0.26 - u * 0.009))
    # rice below it
    c = (("#bce8ec", "#7cc860", "#5cac4c"), ("#8cd860", "#5cbc48", "#409c3c"), ("#fcdc6c", "#ecb83c", "#c89030"), ("#ecf0f8", "#d0d8ec", "#b4c0dc"))[m]
    for j in range(5):
        y0 = 140 + j * 9 + 5 * np.sin(XX * 0.018 + 1.2 + j * 0.3)
        band = (YY >= y0) & (YY < y0 + 8) & (XX < 250 - j * 7 + 6 * np.sin(YY)) & ~w & ~nb(nb(w))
        p.fill(band, c[0]), p.fill(band & (YY > y0 + 6.4), c[2])
        rr, x = rng(50 + j), 1.0
        while x < 250:  # plant by plant
            X, y = int(x), int(140 + j * 9 + 5 * math.sin(x * 0.018 + 1.2 + j * 0.3) + 6)
            for u, v, cc in ((0, 0, c[2]), (0, -1, c[1]), (0, -2, c[1]), (-1, -3, c[1]), (1, -3, tone_k(c[1], 0.3)), (0, -3, c[1]), (1, -1, c[2])):
                if 0 <= X + u < W and band[min(H - 1, y + v), X + u]:
                    p.a[y + v, X + u] = C(cc)
            x += rr.uniform(3.1, 4.4) + j * 0.25
        p.fill((YY >= y0 + 8) & (YY < y0 + 9.6) & (XX < 252 - j * 7), ("#a87c48", "#9c7440", "#a4703c", "#c8d0e4")[m])
    # the hill one looks from
    front = YY >= 178 - 16 * np.exp(-(((XX - 62) / 62) ** 2)) - 14 * np.exp(-(((XX - 340) / 50) ** 2)) + 1.5 * np.sin(XX * 0.2)
    g2 = (("#5cac40", "#74c44c", "#94dc60"), ("#3c9438", "#54ac40", "#74c850"), ("#a87830", "#c4943c", "#e0b450"), ("#c4d0e8", "#dce4f4", "#f8fcff"))[m]
    p.fill(front, g2[0]), p.fill(front & (noise(H, W, 14, 3) + (BAY - 0.5) * 0.3 > 0.5), g2[1]), p.fill(front & ~sh(front, 0, 2), g2[2])
    p.dan(h_("v/cay_da", m), 352, 194)
    p.fill(np.hypot((XX - 62) / 30, (YY - 176) / 4) < 1, tone_k(g2[0], -0.25), 0.5)
    p.dan(toi_(1, 0), 56, 177)
    p.dan(h_("a/cho.vang.len0", m), 82, 178)
    rr = rng(3)
    for _ in range(170):
        x, h, cc = int(rr.integers(0, W)), int(rr.integers(3, 11)), g2[int(rr.integers(1, 3))]
        l_ = rr.uniform(-0.4, 0.4) + 0.12 * math.sin(p.q + x * 0.05)
        ys = np.nonzero(front[:, x])[0]
        b = max(int(ys[0]) + int(rr.integers(4, 26)), 182 if 30 < x < 100 else 0)
        for u in range(h):
            X, Y = int(x + l_ * u), b - u
            if 0 <= X < W and 0 <= Y < H:
                p.a[Y, X] = C(cc)


@ve(4, 12)
def tua_0(p):
    tua_(p, 0)


@ve(4, 12)
def tua_1(p):
    tua_(p, 1)


@ve(4, 12)
def tua_2(p):
    tua_(p, 2)


@ve(4, 12)
def tua_3(p):
    tua_(p, 3)


if __name__ == "__main__":
    import time

    import canh_nam  # the stills of the years and of the old stone

    CANH.update(canh_nam.CANH)

    os.makedirs("../assets/phim", exist_ok=True)
    from ve_dat import luu_png

    l = [n for n in sys.argv[1:] if n in CANH] or list(CANH)
    if len(l) == len(CANH):
        for n in os.listdir("../assets/phim"):
            os.remove(f"../assets/phim/{n}")
    tam, tong = [], 0
    for n in l:
        f, k, v, chop = CANH[n]
        t0, kb = time.time(), 0
        for t in range(k + chop):
            p = Tranh(sum(map(ord, n)), t if t < k else 0, k, t == k)
            f(p)
            a = np.clip(p.a, 0, 255).astype(np.uint16) >> 3
            a = ((a << 3) | (a >> 2)).astype(np.uint8)
            luu_png(a, f"../assets/phim/{n}.{t}.png")
            kb += os.path.getsize(f"../assets/phim/{n}.{t}.png") // 1024
            if t in (0, k):
                tam.append(a)
        tong += kb
        print(f"{n}: {k + chop} pictures, {kb} KB, {time.time() - t0:.1f} s", flush=True)
    json.dump({n: [k + c, v, int(c)] for n, (_, k, v, c) in CANH.items()}, open("../assets/phim/phim.json", "w"), separators=(",", ":"))
    print(tong, "KB")
    c = 4
    o = np.zeros(((len(tam) + c - 1) // c * (H + 4), c * (W + 4), 3), np.uint8)
    for i, a in enumerate(tam):
        o[i // c * (H + 4) : i // c * (H + 4) + H, i % c * (W + 4) : i % c * (W + 4) + W] = a
    Image.fromarray(o).save("/tmp/phim.png")
