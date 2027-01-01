"""The painted map of the village that hangs beside the calendar, in four seasons: lang.0.png to lang.3.png, and lang.json with
the place of every name and of every map on it. It is drawn from the maps themselves: run it after ban_do.py."""

import json
import math

import cv2
import numpy as np
from PIL import Image

from ve_dat import C, luu_png

W, H = 340, 286
AT = json.load(open("../assets/hinh.json"))
SH = np.array(Image.open("../assets/hinh.png").convert("RGBA"))
# where each map lies on the picture: left, top, pixels for a tile
VUNG = dict(
    nui=(100, 34, 1.16),
    rung=(-4, 60, 1.08),
    xom_tren=(70, 104, 1.12),
    nong_trai=(2, 160, 1.2),
    xom_nghe=(86, 166, 1.12),
    lang_giua=(170, 80, 1.3),
    doi_che=(292, 92, 0.86),
    bai_dau=(168, 190, 0.66),
    ben_thuyen=(208, 170, 1.12),
    dao_dua=(284, 234, 0.92),
)
TEN = {  # the middle of every name on the picture, set by hand so that none lies on another
    "Nông trại": (24, 176),
    "Rừng": (28, 88),
    "Mỏ Thác": (94, 60),
    "Suối nóng": (150, 42),
    "Hồ Gương": (166, 75),
    "Đồi chè": (318, 122),
    "Xưởng mộc": (84, 120),
    "Lò rèn": (132, 181),
    "Trại gà": (88, 203),
    "Trại bò": (130, 203),
    "Đình làng": (226, 100),
    "Thư viện": (274, 66),
    "Tạp hóa": (260, 117),
    "Phòng khám": (292, 138),
    "Quán Ba Nồi": (184, 117),
    "Bến thuyền": (246, 200),
    "Xóm Trên": (106, 92),
    "Xóm Nghề": (110, 218),
    "Làng Giữa": (232, 152),
}
M = {n: json.load(open(f"../assets/ban_do/{n}.json")) for n in VUNG}
YY, XX = np.mgrid[0:H, 0:W].astype(np.float32)
BAY = np.array([[0, 8, 2, 10], [12, 4, 14, 6], [3, 11, 1, 9], [15, 7, 13, 5]]) / 16.0
BAY = np.tile(BAY, (H // 4 + 1, W // 4 + 1))[:H, :W]


def nhieu(seed, k):
    """Soft patches, 0..1."""
    r = np.random.default_rng(seed)
    return cv2.resize(r.random((H // k + 2, W // k + 2)).astype(np.float32), (W, H), interpolation=cv2.INTER_CUBIC)


def duong(p, n=60):
    """A curve through the points."""
    p = np.array([p[0], *p, p[-1]], np.float32)
    o = []
    for i in range(1, len(p) - 2):
        for t in np.linspace(0, 1, n, endpoint=False):
            a, b, c, d = p[i - 1 : i + 3]
            o.append(0.5 * (2 * b + (c - a) * t + (2 * a - 5 * b + 4 * c - d) * t * t + (3 * b - a - 3 * c + d) * t**3))
    return np.array(o)


def ke(m, p, w0, w1=None):
    """Stamp a curve into a mask."""
    p = duong(p)
    for i, (x, y) in enumerate(p):
        w = w0 + ((w1 or w0) - w0) * i / len(p)
        m |= np.hypot(XX - x, (YY - y) * 1.1) < w
    return m


def nen():
    """What lies where: one letter for every pixel, from the maps, joined by hand."""
    k = np.full((H, W), "g")
    bo = 209 + 7 * np.sin(XX * 0.034 + 1) + 2 * np.sin(XX * 0.11) + np.clip(238 - XX, 0, 200) * 0.60
    k[YY > bo - 7], k[YY > bo] = "c", "n"
    for x0, x1, y0, y1, c in ((8, 40, 246, 256, "l"), (44, 74, 246, 256, "l"), (8, 40, 260, 270, "l"), (44, 74, 260, 270, "l"), (-1, 90, 278, 286, "b"), (92, 112, 238, 262, "b"), (318, 341, 146, 176, "b")):
        k[(XX >= x0) & (XX < x1) & (YY >= y0) & (YY < y1)] = c
    song = np.zeros((H, W), bool)
    ke(song, [(125, 104), (140, 113), (152, 132), (154, 152), (158, 170)], 3.2)
    ke(song, [(158, 224), (160, 234), (166, 246), (176, 258), (190, 270)], 3.4, 7)
    song &= k != "n"
    d = np.zeros((H, W), bool)
    for q in (
        [(64, 88), (66, 104), (71, 124)],
        [(104, 162), (84, 164), (60, 158), (38, 161)],
        [(139, 160), (128, 164), (108, 167)],
        [(78, 177), (87, 184)],
        [(161, 184), (170, 176), (166, 150), (166, 128), (173, 121)],
        [(114, 105), (108, 100), (107, 105)],
        [(156, 105), (184, 88), (214, 78), (245, 84)],
        [(289, 120), (294, 113)],
        [(230, 164), (240, 168), (246, 172)],
        [(161, 205), (166, 203), (170, 203)],
    ):
        ke(d, q, 1.5)
    k[song] = "w"
    k[d] = "p"
    k[np.hypot((XX - 160.5) / 19, (YY - 74) / 11.5) < 1] = "w"  # Hồ Gương
    for n, (x0, y0, s) in VUNG.items():
        g = np.array([list(l) for l in M[n]["dat"]])
        h, w = g.shape
        ys, xs = np.arange(max(0, math.ceil(y0)), min(H, int(y0 + h * s))), np.arange(max(0, math.ceil(x0)), min(W, int(x0 + w * s)))
        q = g[np.clip(((ys + 0.5 - y0) / s).astype(int), 0, h - 1)][:, np.clip(((xs + 0.5 - x0) / s).astype(int), 0, w - 1)]
        z = k[np.ix_(ys, xs)]
        if n == "ben_thuyen":
            on = np.isin(q, list("pv"))
        elif n == "dao_dua":
            on = np.isin(q, list("cgpv"))
        elif n == "bai_dau":
            on = np.isin(q, list("p"))
        else:
            on = q != "g"
        z[on] = q[on]
        k[np.ix_(ys, xs)] = z
    return k


def mau(m):
    """Three tones of every kind of ground, taken from the maps of the season."""
    o = {}
    for ch, n in dict(g="lang_giua", p="xom_tren", b="lang_giua", w="nui", n="ben_thuyen", c="ben_thuyen", r="xom_tren", v="nui", s="nong_trai", l="xom_tren").items():
        a = np.array(Image.open(f"../assets/ban_do/{n}.{m}.png").convert("RGB"))
        t = np.array([list(l) for l in M[n]["dat"]]) == ch
        t = np.repeat(np.repeat(cv2.erode(t.astype(np.uint8), np.ones((3, 3), np.uint8)) if ch in "gnpw" else t.astype(np.uint8), 16, 0), 16, 1) > 0
        q = a[: t.shape[0], : t.shape[1]][t[: a.shape[0], : a.shape[1]]].astype(np.float32)
        l = q @ (0.3, 0.59, 0.11)
        i = np.argsort(l)
        o[ch] = [q[i[int(len(i) * f) : int(len(i) * (f + 0.06)) + 1]].mean(0) for f in (0.12, 0.5, 0.86)]
    return o


def nho(name, m, k, vien=None):
    """A picture of the game made small, with a dark rim so that it stays readable."""
    q = AT.get(f"{name}.{m}") or AT.get(name)
    x, y, w, h = q[:4]
    a = SH[y : y + h, x : x + w].astype(np.float32)
    ys, xs = np.nonzero(a[..., 3])
    a = a[ys.min() : ys.max() + 1, xs.min() : xs.max() + 1]
    al = a[..., 3:] / 255
    s = (max(3, round(a.shape[1] * k)), max(3, round(a.shape[0] * k)))
    rgb, al = cv2.resize(a[..., :3] * al, s, interpolation=cv2.INTER_AREA), cv2.resize(al[..., 0], s, interpolation=cv2.INTER_AREA)
    rgb = rgb / np.maximum(al, 1e-3)[..., None]
    g = cv2.GaussianBlur(rgb, (0, 0), 1.0)
    rgb = np.clip((rgb + (rgb - g) * 0.9 - 128) * 1.12 + 134, 0, 255)
    z = np.pad(al > 0.45, 1)
    o = np.zeros((*z.shape, 4), np.uint8)
    o[1:-1, 1:-1, :3] = rgb
    o[..., 3] = z * 255
    if vien:
        r = (cv2.dilate(z.astype(np.uint8), np.array([[0, 1, 0], [1, 1, 1], [0, 1, 0]], np.uint8)) > 0) & ~z
        o[r] = (*C(vien), 255)
    return o


def ve(m):
    """The whole picture in season m."""
    K, T = nen(), mau(m)
    a = np.zeros((H, W, 3), np.float32)
    n1, n2 = nhieu(3, 26), nhieu(7, 9)
    f = n1 * 0.65 + n2 * 0.35
    for ch, t in T.items():
        z = K == ch
        q = np.where((f + (BAY - 0.5) * 0.22 > 0.60)[..., None], t[2], np.where((f + (BAY - 0.5) * 0.22 < 0.36)[..., None], (t[0] + t[1]) / 2, t[1]))
        a[z] = q[z]
    nbr = lambda z: cv2.dilate(z.astype(np.uint8), np.array([[0, 1, 0], [1, 1, 1], [0, 1, 0]], np.uint8)) > 0
    p, w, s, r = K == "p", (K == "w"), (K == "n"), K == "r"
    a[nbr(p) & (K == "g")] = a[nbr(p) & (K == "g")] * 0.82  # the edge of the ways
    # tall grass and tea: rows
    b = K == "b"
    a[b & (((YY + 2 * np.sin(XX * 0.18)).astype(int) % 3) == 0)] = T["b"][0] * 0.92
    a[b & (((YY + 2 * np.sin(XX * 0.18)).astype(int) % 3) == 1)] = T["b"][2]
    l = K == "l"
    a[l & (YY.astype(int) % 2 == 0)] = T["l"][2]
    so = K == "s"
    a[so & (YY.astype(int) % 3 == 0)] = T["s"][0]
    # rock
    a[r] = np.where(((XX * 0.9 + 3 * np.sin(YY * 1.7)).astype(int) % 4 == 0)[..., None], T["r"][0], np.where(((YY + XX * 0.3).astype(int) % 3 == 0)[..., None], T["r"][2], T["r"][1]))[r]
    a[nbr(r) & ~r] *= 0.72
    # water with a shore
    sh = nbr(w) & ~w & ~p
    a[sh] = T["r"][1] * 0.92
    a[w & nbr(~w)] = T["w"][2]
    song_ = np.zeros((H, W), bool)  # short bright strokes on the water
    rg = np.random.default_rng(2)
    for _ in range(420):
        x, y, l_ = int(rg.integers(0, W - 5)), int(rg.integers(44, H)), int(rg.integers(2, 6))
        song_[y, x : x + l_] = True
    e = nbr(s) & (K == "c")
    a[e] = np.array(C("#fff8e4"))
    e1 = s & nbr(~s)
    a[e1] = np.array(C("#ffffff"))
    e2 = s & nbr(nbr(nbr(~s))) & ~e1
    a[e2] = T["n"][2] * 1.02
    deep = s & (cv2.distanceTransform(s.astype(np.uint8), cv2.DIST_L2, 3) + (BAY - 0.5) * 9 > 17)
    a[deep] = a[deep] * 0.86
    a[(s | w) & song_ & ~nbr(~(s | w))] = np.array(C("#c8ecfc"))
    ho = np.hypot((XX - 141.5) / 6.4, (YY - 56) / 3.8)  # the hot spring
    a[ho < 1.35] = T["r"][2]
    a[ho < 1] = np.array(C("#a8f0e4"))
    a[ho < 0.5] = np.array(C("#e4fffa"))
    for q in M["doi_che"]["vat"]:
        if q[0].startswith("che"):
            x0, y0, s_ = VUNG["doi_che"]
            x, y = x0 + q[1] / 16 * s_, y0 + (q[2] + 14) / 16 * s_
            z = (XX >= x) & (XX < x + 3 * s_ + 0.6)
            a[z & (np.abs(YY - y) < 0.6)] = T["b"][2]
            a[z & (np.abs(YY - y - 1) < 0.6)] = T["b"][0]
    # the pier, bridges
    v = K == "v"
    a[v] = np.array(C("#d09050"))
    a[v & (XX.astype(int) % 3 == 0)] = np.array(C("#a86a3c"))
    a[nbr(v) & ~v & (w | s)] *= 0.7
    a = np.clip(a, 0, 255)

    def dat(q, x, y):
        """Foot in the middle at x, y."""
        nonlocal a
        h, w_ = q.shape[:2]
        x, y = int(round(x - w_ / 2)), int(round(y - h + 1))
        X0, Y0, X1, Y1 = max(0, x), max(0, y), min(W, x + w_), min(H, y + h)
        if X0 >= X1 or Y0 >= Y1:
            return
        c = q[Y0 - y : Y1 - y, X0 - x : X1 - x]
        al = c[..., 3:] / 255.0
        a[Y0:Y1, X0:X1] = a[Y0:Y1, X0:X1] * (1 - al) + c[..., :3] * al

    # mountains
    rg = np.random.default_rng(11)
    top = [("#a8c4e4", "#c4daf0", "#8caad0"), ("#7c9cc8", "#9cbce0", "#6484b0"), ("#5c84a0", "#7ca8b4", "#486c88")]
    if m == 3:
        top = [("#c4d4ec", "#e0ecf8", "#a8bcd8"), ("#a4bcdc", "#ccdcf0", "#8ca4c8"), ("#94b0cc", "#c0d4e8", "#7c98b8")]
    if m == 2:
        top = [("#c4c4dc", "#dcdcec", "#a8a8c8"), ("#a49cb8", "#c4bcd0", "#8880a0"), ("#94806c", "#b8a07c", "#786454")]
    sky = {0: ("#a4d8f4", "#e8f4f4"), 1: ("#7cc8f4", "#d4f0fc"), 2: ("#f0d8b8", "#fcecd0"), 3: ("#c4d4e8", "#eef4fc")}[m]
    g = np.clip(YY / 26, 0, 1)[..., None]
    cr = 41 + 3 * np.sin(XX * 0.05) + 2 * np.sin(XX * 0.13 + 2)
    z = YY < cr
    a[z] = (np.array(C(sky[0])) * (1 - g) + np.array(C(sky[1])) * g)[z]
    for i, (lo, hi, dk) in enumerate(top):
        hg = np.full(W, 99.0)
        side = np.zeros(W)
        for x in np.arange(-20, W + 30, (46, 34, 24)[i]):
            x += rg.uniform(-7, 7)
            y, t = (8, 17, 28)[i] + rg.uniform(-4, 4), (1.05, 0.95, 0.8)[i] * rg.uniform(0.9, 1.15)
            c = y + np.abs(np.arange(W) - x) * t * 0.8 + 1.6 * np.sin(np.arange(W) * 0.9 + x)
            side = np.where(c < hg, np.arange(W) - x, side)
            hg = np.minimum(hg, c)
        z = (YY >= hg[None]) & (YY < cr)
        sd = (side[None] + 2.4 * np.sin(YY * 0.7) > 0) & z
        a[z] = np.array(C(lo))
        a[z & ~sd] = np.array(C(hi))
        a[sd & (YY - hg[None] > 9)] = np.array(C(dk))
        if i < 2:  # snow
            z = z & (YY - hg[None] < (9, 5)[i] + 2 * np.sin(XX * 1.3))
            a[z] = np.array(C("#ffffff"))
            a[z & sd] = np.array(C("#d4e4f8"))
    a[np.abs(YY - cr) < 0.8] *= 0.7
    # what stands on it, from north to south
    things = []
    taken = [(141, 62, 13), (150, 60, 13)]
    for n, (x0, y0, s) in VUNG.items():
        for q in M[n]["vat"]:
            if q[0][0] != "@":
                continue
            pic = AT.get(f"n/{q[0][1:]}.{m}") or AT.get(f"n/{q[0][1:]}")
            x, y = x0 + (q[1] + pic[2] / 2) / 16 * s, y0 + (q[2] + pic[3]) / 16 * s
            kk = {"doi_che": 0.18, "bai_dau": 0.16, "lang_giua": 0.168, "nong_trai": 0.2, "nui": 0.16, "dao_dua": 0.19}.get(n, 0.18)
            things.append((y, nho("n/" + q[0][1:], m, kk, "#3c2838"), x, y))
            taken.append((x, y - 6, 13))
    road = cv2.dilate((np.isin(K, list("pwnvsl"))).astype(np.uint8), np.ones((3, 3), np.uint8)) > 0
    spots = []
    for n, (x0, y0, s) in VUNG.items():
        for q in M[n]["vat"]:
            if q[0].startswith("cay_") and f"v/{q[0]}.{m}" in AT:
                w_, h_ = AT[f"v/{q[0]}.{m}"][2:4]
                spots.append((q[0], x0 + (q[1] + w_ / 2) / 16 * s, y0 + (q[2] + h_) / 16 * s, w_ > 40))
    rg = np.random.default_rng(5)
    for _ in range(900):  # and where no map lies
        x, y = rg.uniform(2, W - 2), rg.uniform(46, H - 1)
        if x < 84 and 242 < y < 286 or any(x0 - 2 < x < x0 + M[n]["w"] * s + 2 and y0 - 2 < y < y0 + M[n]["h"] * s + 4 for n, (x0, y0, s) in VUNG.items()):
            continue
        spots.append((("cay_xanh0", "cay_xanh1", "cay_dam0", "cay_non0", "cay_dam2", "cay_thong0")[int(rg.integers(6))], x, y, True))
    for name, x, y, big in spots:
        xi, yi = int(x), int(y)
        if not (0 <= xi < W and 46 < yi < H) or road[max(0, yi - 1) : yi + 1, max(0, xi - 1) : xi + 2].any() or K[yi, xi] in "bc" and not name.startswith("cay_dua"):
            continue
        if any(abs(x - u) < d_ and -9 < y - v < 12 for u, v, d_ in taken[:80] if d_ == 13):
            continue
        if any(np.hypot(x - u, (y - v) * 1.3) < 7.5 for u, v, d_ in taken if d_ == 7):
            continue
        taken.append((x, y, 7))
        things.append((y, nho("v/" + name, m, 0.2 if big else 0.26, "#24483c" if m < 2 else ("#6c3c28" if m == 2 else "#7c90b0")), x, y))
    boats = [("v/thuyen_do", 226, 232), ("v/thuyen_luc", 268, 232), ("v/thuyen_do", 196, 270)]
    for n_, x, y in boats:
        if n_ in AT or n_ + ".0" in AT:
            things.append((y, nho(n_, m, 0.26, "#28304c"), x, y))
    for y, q, x, _ in sorted(things, key=lambda t: t[0]):
        dat(q, x, y)
    o = np.dstack([a.astype(np.uint8), np.full((H, W), 255, np.uint8)])
    return o


if __name__ == "__main__":
    import sys

    for m in range(4):
        o = ve(m)
        if len(sys.argv) > 1:
            Image.fromarray(o).save(f"/tmp/lang_{m}.png")
        else:
            luu_png(o, f"../assets/lang.{m}.png")
    if len(sys.argv) < 2:
        json.dump({"ten": TEN, "vung": VUNG}, open("../assets/lang.json", "w"), ensure_ascii=False)
