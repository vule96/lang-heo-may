"""The inside of the mines: ground, boulders for the walls, rocks with ore in them, what hangs, stands and glitters there.
One set per kind of rock; internal/scene/deep.go builds the picture of a storey from it. Look at all of it: ham.py -> /tmp/ham.png."""

import sys

from vat import *
from bo_nha import *

# six tones of the rock, light to ink; then the ground: light, middle, dark, and the ceiling
LOOK = {
    "dat": (("#f6dcae", "#dcb07c", "#b48456", "#885c40", "#5e4030", "#301e1e"), ("#dcb482", "#cca070", "#b4865a"), "#20141a"),
    "da": (("#eef0f4", "#c6ccd8", "#99a0b2", "#70768c", "#4c5068", "#262a3c"), ("#c0c2cc", "#adb0bc", "#9296a6"), "#171a26"),
    "tim": (("#fae4ff", "#d8b0f0", "#a880cc", "#7a58a4", "#543c7a", "#2a1c42"), ("#c4aed4", "#b098c4", "#947cac"), "#1a1228"),
    "xanh": (("#e4fce0", "#a8e0c0", "#6cb49c", "#448478", "#2e5e5c", "#163436"), ("#a4c8b4", "#8cb4a4", "#70988c"), "#0e2028"),
    "bang": (("#ffffff", "#dcf4ff", "#a8d8f8", "#74aee4", "#4c7ebc", "#26487c"), ("#e4f4fe", "#cce6f8", "#acd0ec"), "#14284a"),
    "den": (("#d4d0e8", "#948eb4", "#666084", "#484264", "#302c48", "#161424"), ("#8a86a0", "#777390", "#625e7a"), "#0f0d17"),
    "lua": (("#ffd4a0", "#ec946c", "#b85c50", "#863e40", "#5c282e", "#2e1018"), ("#8e5a54", "#7a4a48", "#643a3c"), "#1c0a10"),
    "sao": (("#f0f0ff", "#b8b8fc", "#8080e0", "#5858b4", "#3c3c88", "#1c1c48"), ("#7c7cc0", "#6a6ab0", "#585898"), "#0b0b22"),
}
for n_, (k_, g_, t_) in LOOK.items():
    DA["h_" + n_] = k_
    DA["hd_" + n_] = (k_[1], k_[2], k_[3], k_[4], bac(k_[4], -0.35), k_[5])  # the rim, a tone darker
HAM = {}


def on(n, lon, seed):
    """Noise that closes on itself on all sides, evenly spread over 0..1."""
    f = np.fft.fft2(rng(seed).standard_normal((n, n)))
    q = np.fft.fftfreq(n) ** 2
    a = np.real(np.fft.ifft2(f * np.exp(-(q[:, None] + q[None]) * lon * lon * 2)))
    return a.argsort(axis=None).argsort().reshape(n, n) / (n * n - 1)


def dat_nen(n):
    """128 x 128 pixels of ground that can be laid side by side."""
    N = 128
    (hi, ba, da_), rock = LOOK[n][1], LOOK[n][0]
    sd = sum(map(ord, n))
    r = rng(sd)
    a = np.zeros((N, N, 3), np.uint8)
    b = (np.tile(BAYER, (N // BAYER.shape[0] + 1, N // BAYER.shape[1] + 1))[:N, :N] - 0.5) * 0.18
    f = on(N, 17, sd) + b
    a[:] = C(ba)
    a[f > 0.66] = C(hi)
    a[f < 0.30] = C(da_)
    g = on(N, 1.6, sd + 1)
    a[g > 0.965] = C(bac(hi, 0.35))
    a[g < 0.03] = C(bac(da_, -0.22))

    def px(x, y, c):
        a[int(y) % N, int(x) % N] = C(c)

    if n == "xanh":  # moss, with shoots standing up from it
        m = on(N, 7, sd + 5) + b * 0.7 > 0.80
        a[m] = C("#5c9c50")
        a[m & ~np.roll(m, 1, 0)] = C("#8cc868")
        a[m & ~np.roll(m, -1, 0)] = C("#3c7444")
        ys, xs = np.nonzero(m)
        for i in r.integers(0, len(ys), 26):
            px(xs[i], ys[i], "#b4e07c"), px(xs[i] + 1, ys[i] - 1, "#b4e07c")
    if n in ("lua", "bang", "den", "tim", "da"):  # the ground has split along these lines
        k = 15
        pt = r.random((k, 2)) * N
        yy, xx = np.mgrid[0:N, 0:N].astype(float)
        dx, dy = np.abs(xx[..., None] - pt[:, 0]), np.abs(yy[..., None] - pt[:, 1])
        d = np.minimum(dx, N - dx) ** 2 + np.minimum(dy, N - dy) ** 2 + (on(N, 5, sd + 9)[..., None] - 0.5) * 300 * r.random(k)
        who = d.argmin(-1)
        e = (who != np.roll(who, 1, 0)) | (who != np.roll(who, 1, 1))
        e &= on(N, 12, sd + 7) > {"lua": 0.45, "bang": 0.5}.get(n, 0.72)
        if n == "lua":
            glow = e | np.roll(e, 1, 0) | np.roll(e, 1, 1) | np.roll(e, -1, 0) | np.roll(e, -1, 1)
            a[glow] = C("#c83c28")
            a[e] = C("#ffb03c")
        else:
            a[e] = C({"bang": "#88b8e0"}.get(n, bac(da_, -0.3)))
            a[np.roll(e, 1, 0) & ~e] = C("#ffffff" if n == "bang" else bac(hi, 0.25))
    for _ in range({"bang": 7, "sao": 8}.get(n, 20)):  # pebbles
        x, y, w = r.integers(0, N), r.integers(0, N), int(r.integers(2, 5))
        for i in range(w):
            px(x + i, y, rock[1]), px(x + i, y + 1, rock[2] if w > 2 else rock[3])
            px(x + i + 1, y + 2, bac(da_, -0.25))
        if w > 3:
            px(x + 1, y - 1, rock[0]), px(x + 2, y - 1, rock[1])
    if n == "sao":  # fallen stars, too small to pick up
        for _ in range(26):
            x, y, c = r.integers(0, N), r.integers(0, N), ("#fff8c8", "#ffffff", "#ffc8f0", "#a8f0ff")[int(r.integers(4))]
            px(x, y, c)
            if r.random() < 0.4:
                [px(x + i, y + j, bac(c, -0.3)) for i, j in ((1, 0), (-1, 0), (0, 1), (0, -1))]
    if n in ("tim", "bang"):  # chips of crystal
        for _ in range(12):
            x, y = r.integers(0, N), r.integers(0, N)
            px(x, y, "#ffffff"), px(x + 1, y, LOOK[n][0][1]), px(x, y + 1, LOOK[n][0][1]), px(x + 1, y + 1, LOOK[n][0][3])
    return np.dstack([a, np.full((N, N), 255, np.uint8)])


def tran(n):
    """The rock overhead, 64 x 64: lumps one can hardly see."""
    N, c = 64, LOOK[n][2]
    a = np.zeros((N, N, 4), np.uint8)
    a[:] = (*C(c), 255)
    r = rng(sum(map(ord, n)) + 3)
    DA["tr"] = tuple(tron(c, LOOK[n][0][4], k) for k in (0.34, 0.24, 0.15, 0.08, 0.0)) + (bac(c, -0.3),)
    for _ in range(26):
        q = tang(int(r.integers(12, 24)), int(r.integers(9, 15)), int(r.integers(1 << 20)), "tr")
        x, y = int(r.integers(N)), int(r.integers(N))
        for j in range(q.shape[0]):
            for i in range(q.shape[1]):
                if q[j, i, 3]:
                    a[(y + j) % N, (x + i) % N] = q[j, i]
    return a


def tron(a, b, k):
    p, q = C(a).astype(float) if hasattr(C(a), "astype") else np.array(C(a), float), np.array(C(b), float)
    return "#%02x%02x%02x" % tuple(int(v) for v in p + (q - p) * k)


def gai(w, h, n, seed, xuong=True):
    """A spike of dripstone, hanging (xuong) or standing."""
    c = LOOK[n][0]
    a = np.zeros((h + 2, w + 2, 4), np.uint8)
    r = rng(seed)
    m = np.zeros((h + 2, w + 2), bool)
    lean = r.uniform(-0.12, 0.12)
    for j in range(h):
        t = j / h
        hw = (w / 2) * (1 - t) ** 0.72 * (1 + 0.10 * math.sin(j * 0.9 + seed))
        mid = w / 2 + 0.5 + lean * j
        for i in range(w + 2):
            u = (i - mid) / max(0.5, hw)
            if abs(u) <= 1 and 0 < i < w + 1:
                m[j + 1, i] = True
                k = 0 if u < -0.45 and u > -0.85 and t < 0.8 else 1 if u < -0.1 else 2 if u < 0.42 else 3
                if (j + int(i * 0.5) + seed) % 6 == 0:
                    k = min(4, k + 1)
                a[j + 1, i] = (*C(c[k]), 255)
    if not xuong:
        a, m = a[::-1].copy(), m[::-1].copy()
    put(a, nb(m) & ~m, c[5])
    return a


TINH = dict(  # what crystals are made of: light, middle, dark, ink
    dat=("#ffe8a8", "#f4b04c", "#b8702c", "#5c3018"),
    da=("#ffffff", "#d4e0f4", "#94a4c8", "#48547c"),
    tim=("#ffd8ff", "#e088f4", "#9448c8", "#4c1c74"),
    xanh=("#e0ffe0", "#74e8a8", "#30a078", "#145048"),
    bang=("#ffffff", "#a8e8ff", "#58b0f0", "#2860a8"),
    den=("#f0c8ff", "#a06cd8", "#5c3498", "#281450"),
    lua=("#fff4a8", "#ff9c3c", "#e04830", "#701820"),
    sao=("#fffff0", "#ffe878", "#f0a848", "#80501c"),
)


def tinh_the(n, l, seed=0):
    """A cluster of crystals; l = (x of the foot, lean, width, height) of each, back to front."""
    c = TINH[n]
    W_ = 26
    H_ = max(q[3] for q in l) + 5
    b = Nha(W_, H_)
    for x, lean, w, h in l:
        y1, y0 = H_ - 2, H_ - 2 - h
        dx = lean * h
        L, R, M = x - w / 2, x + w / 2, x - w * 0.12
        s_ = y0 + w * 0.8
        tip = (x + dx, y0)
        a = b.da_giac((L, y1), (L + dx * 0.8, s_), tip, (R + dx * 0.8, s_ + 1), (R, y1))
        m = b.da_giac((L, y1), (L + dx * 0.8, s_), tip, (M + dx * 0.8, s_ + 1), (M, y1))
        b.put(nb(a) & ~a, c[3])
        b.put(a, c[2])
        b.put(m, c[1])
        b.put(m & (b.xx <= np.round(L + 1 + dx * 0.8 * (y1 - b.yy) / max(1, h))), c[0])
        b.a[int(y0) + 1, min(W_ - 1, max(0, int(round(x + dx))))] = (*C("#ffffff"), 255)
    a = b.a
    xs = np.nonzero(a[..., 3].any(0))[0]
    return a[:, xs[0] : xs[-1] + 1]


def bo_da(n):
    k, kd, sd = "h_" + n, "hd_" + n, sum(map(ord, n))
    HAM[f"{n}.mau"] = np.array([[(*C(c), 255) for c in LOOK[n][0] + (LOOK[n][2],)]], np.uint8)  # its colours, for the painter
    moss = {"xanh": 0.42, "dat": 0.12, "da": 0.16}.get(n, 0)
    HAM[f"{n}.san"], HAM[f"{n}.tran"] = dat_nen(n), tran(n)
    for i, (w, h) in enumerate(((23, 16), (18, 14), (26, 17), (16, 13), (21, 17), (24, 15), (15, 14), (20, 15))):
        HAM[f"{n}.tang{i}"] = tang(w, h, sd * 7 + i, k, moss * (i % 3 > 0), 2.9)
    for i, (w, h) in enumerate(((13, 10), (16, 11), (11, 9), (14, 12), (18, 12), (10, 8))):
        HAM[f"{n}.nho{i}"] = tang(w, h, sd * 9 + i, kd, moss * (i % 2), 2.8)
    for i, (w, h) in enumerate(((6, 13), (9, 19), (5, 9), (8, 14))):
        HAM[f"{n}.nhu{i}"] = gai(w, h, n, sd + i)
    for i, (w, h) in enumerate(((8, 11), (11, 16), (7, 8))):
        HAM[f"{n}.mam{i}"] = gai(w, h, n, sd + 9 + i, False)
    HAM[f"{n}.tinh0"] = tinh_the(n, ((13, 0.05, 6, 17), (8, -0.35, 5, 11), (18, 0.4, 5, 12), (12, -0.1, 5, 8)))
    HAM[f"{n}.tinh1"] = tinh_the(n, ((9, -0.12, 5, 11), (14, 0.3, 4, 8), (6, -0.5, 4, 6)))
    # what the hammer meets: loose stone, hard stone with bands of iron, great stone
    a = tang(15, 12, sd + 40, k, 0, 2.5)
    HAM[f"{n}.da1"] = a
    a = tang(16, 15, sd + 41, k, 0, 5.0)
    m = a[..., 3] > 0
    yy, xx = np.mgrid[0 : a.shape[0], 0 : a.shape[1]]
    v = m & ~nb(~m) & ((yy == 5) | (yy == 11))
    a[v] = (*C(LOOK[n][0][4]), 255)
    a[sh(v, 0, 1) & m & ~nb(~m)] = (*C(LOOK[n][0][0]), 255)
    for x, y in ((4, 5), (12, 5), (8, 11), (14, 11)):
        a[y - 1 : y + 1, x : x + 2] = (*C("#f4f0e4"), 255)
        a[y, x : x + 2] = (*C(LOOK[n][0][5]), 255)
    HAM[f"{n}.da2"] = a
    a = tang(21, 19, sd + 42, k, max(moss, 0.12) if n not in ("lua", "bang", "sao", "den") else 0, 3.2)
    HAM[f"{n}.da3"] = a


# what glitters in a rock: light, middle, dark
QUANG = dict(
    than_da=("#a89cc0", "#544a64", "#241e30"),
    quang_dong=("#ffd8ac", "#f09050", "#a04c2c"),
    quang_bac=("#ffffff", "#c4d4ec", "#7488ac"),
    quang_vang=("#fff8b8", "#ffc83c", "#b87818"),
    huyen_thiet=("#c0e4ff", "#5488f0", "#243c98"),
    thach_anh=("#ffffff", "#dcc4f8", "#9c78c8"),
    ma_nao=("#ffd0b0", "#dc5c44", "#842c28"),
    ho_phach=("#ffe4a8", "#f09830", "#9c5418"),
    hoang_ngoc=("#fff8c8", "#ffd444", "#b08018"),
    ngoc_bich=("#d8ffdc", "#48c880", "#1c7448"),
    lam_ngoc=("#c8e4ff", "#4888ff", "#2040a8"),
    hong_ngoc=("#ffc8d0", "#f84468", "#98183c"),
    luc_bao=("#c8fff4", "#1cd0a4", "#0c7460"),
    mat_meo=("#fffbd0", "#d0b030", "#6c5414"),
    da_trang=("#ffffff", "#b4ccfc", "#6c84c8"),
    kim_cuong=("#ffffff", "#98e4ff", "#4898d8"),
    kim_cuong_hong=("#ffffff", "#ffa0cc", "#d0508c"),
    da_sao=("#ffffff", "#ffec80", "#e09c3c"),
)
KIM = ("than_da", "quang_dong", "quang_bac", "quang_vang", "huyen_thiet")
CUC = """
...##....
..#ab#...
.#abbc#..
.#bbcc#.#
..#cc##ab
.#.##.#bc
#ab#...##
#bc##....
.##ab#...
..#bc#...
...##....
"""
NGOC = """
....#....
...#a#...
..#aab#..
..#abb#.#
.#aabbc#a
.#abbcc#b
.#abbc##c
#a#bc#..#
#b##c#...
#bc##....
.##......
"""
for n_, (a_, b_, c_) in QUANG.items():
    HAM["q." + n_] = spr(CUC if n_ in KIM else NGOC, dict(PAL, a=a_, b=b_, c=c_, **{"#": bac(c_, -0.45)}))


# ---------------------------------------------------------------- the ways up and down, chests
def lo_thang():
    """The way down: a hole with a rim of broken rock, the ends of a ladder standing out of it."""
    b = Nha(22, 24)
    q = np.hypot((b.xx - 10.5) / 10, (b.yy - 16.5) / 6.6)
    b.put(q <= 1.04, "#1c1218")
    b.put(q <= 0.90, "#5c4438")
    b.put((q <= 0.90) & (b.yy < 15), "#7c6050")
    b.put(q <= 0.72, "#120c14")
    for x in (6, 14):
        b.B(x, 1, 3, 18, GO[1])
        b.R(x + 1, 2, 1, 15, GO[0])
    for y in (5, 9, 13):
        b.B(5, y, 13, 3, GO[2])
        b.R(6, y + 1, 11, 1, GO[1])
    b.put((q <= 0.72) & (b.yy >= 16), "#120c14")
    b.put((q > 0.72) & (q <= 0.90) & (b.yy >= 16), "#8c705c")
    return b.a


def bieu_thang():
    b = Nha(16, 16)
    b.B(0, 0, 16, 16, "#241826", "#6b4a38")
    for x in (3, 10):
        b.R(x, 2, 3, 13, GO[1])
        b.R(x, 2, 1, 13, GO[0])
    for y in (3, 7, 11):
        b.R(3, y, 10, 2, GO[0])
        b.R(3, y + 2, 10, 1, GO[3])
    return b.a


def ruong(mo):
    b = Nha(22, 20)
    y = 8 if mo else 5
    if mo:  # the lid leans back, something shines inside
        b.B(1, 0, 20, 7, GO[3])
        b.R(2, 1, 18, 5, "#3c241c")
        for x in (4, 16):
            b.R(x, 0, 3, 7, "#c8902c")
        b.B(1, 6, 20, 5, "#2c1a1c")
        b.R(4, 7, 14, 2, "#ffd84c"), b.R(7, 6, 3, 1, "#fff4a8"), b.R(13, 7, 2, 1, "#fff4a8")
    else:
        m = (b.yy >= 0) & (np.hypot((b.xx - 10.5) / 10.5, (b.yy - 9) / 8.6) <= 1) & (b.yy < 9)
        b.put(m, INK1)
        m2 = m & ~nb(~m)
        b.put(m2, GO[1])
        b.put(m2 & (b.yy < 4), GO[0])
        b.put(m2 & (b.yy == 6), GO[2])
        for x in (4, 16):
            b.put(m2 & (b.xx >= x - 1) & (b.xx < x + 2), "#ffd24c")
            b.put(m2 & (b.xx == x + 1), "#c8902c")
        y = 8
    b.B(0, y, 22, 12, GO[1])
    b.R(1, y + 1, 20, 1, GO[0])
    b.R(1, y + 5, 20, 1, GO[2]), b.R(1, y + 9, 20, 2, GO[2])
    for x in (3, 15):
        b.R(x, y + 1, 4, 10, "#f0b838"), b.R(x, y + 1, 1, 10, "#fff0a0"), b.R(x + 3, y + 1, 1, 10, "#b07820")
    b.B(8, y - 1, 6, 6, "#ffe07c"), b.R(10, y + 1, 2, 2, INK1)
    return b.a


def thang_may():
    """A stop of the lift: wheel, ropes, a cage with a lamp."""
    b = Nha(30, 46)
    for x in (3, 23):
        b.B(x, 6, 4, 39, GO[1])
        b.R(x + 1, 7, 1, 37, GO[0])
    b.B(0, 4, 30, 5, GO[1])
    b.R(1, 5, 28, 1, GO[0])
    q = np.hypot(b.xx - 14.5, b.yy - 6)
    b.put(q <= 6.2, INK1), b.put(q <= 5.2, "#a8acbc"), b.put((q <= 5.2) & (b.xx + b.yy < 19), "#dce0ec"), b.put(q <= 3, INK1), b.put(q <= 1.8, "#f0c040")
    for x in (10, 19):
        b.R(x, 9, 1, 9, "#e8d0a0")
    b.B(6, 17, 18, 27, "#6c5060")
    b.R(7, 18, 16, 24, "#2a1e2c")
    b.R(7, 38, 16, 5, "#8a6248"), b.R(7, 38, 16, 1, "#b88460")
    for x in range(8, 23, 4):
        b.R(x, 18, 1, 22, "#9c98a8")
    for y in (22, 30):
        b.R(7, y, 16, 1, "#c4c0cc")
    b.B(5, 15, 20, 4, "#f0b838"), b.R(6, 16, 18, 1, "#fff0a0")
    b.B(12, 20, 6, 7, "#ffd84c"), b.R(13, 21, 2, 3, "#fffbe0")
    return b.a


def nut():
    """Ground that will not bear much longer."""
    b = Nha(20, 16)
    r = rng(8)
    for k in range(7):
        an = k * 0.9 + 0.3
        x, y = 9.5, 7.5
        for i in range(int(6 + r.integers(0, 4))):
            b.a[int(y), int(x)] = (*C("#2a1a20" if i < 5 else "#4a343a"), 255)
            if i < 4:
                b.a[min(15, int(y) + 1), int(x)] = (*C("#2a1a20"), 255)
            an += r.uniform(-0.5, 0.5)
            x, y = min(19, max(0, x + math.cos(an))), min(15, max(0, y + math.sin(an) * 0.72))
    b.put(np.hypot((b.xx - 9.5) / 3.4, (b.yy - 7.5) / 2.2) <= 1, "#140c12")
    return b.a


def dao():
    """Where somebody has dug."""
    b = Nha(16, 14)
    q = np.hypot((b.xx - 7.5) / 7.6, (b.yy - 7) / 5.6) + (noise(14, 16, 5, 3, 2) - 0.5) * 0.3
    b.put(q <= 1, "#0c0810")
    b.a[..., 3] = np.where(q <= 1, 70, 0)
    b.a[(q <= 0.8), 3] = 105
    for x, y in ((3, 4), (10, 3), (6, 8), (12, 8), (8, 5)):
        b.a[y, x : x + 2] = (*C("#1c1418"), 150)
    return b.a


def cot_chong():
    """Timber that holds up the roof, with a lamp on it."""
    b = Nha(58, 46)
    for x in (4, 47):
        b.B(x, 6, 7, 39, GO[1])
        b.R(x + 1, 7, 2, 37, GO[0]), b.R(x + 5, 7, 1, 37, GO[2])
        for y in (17, 31):
            b.R(x + 2, y, 3, 1, GO[2]), b.R(x + 2, y + 2, 2, 1, GO[3])
        b.R(x - 1, 42, 9, 4, INK1), b.R(x, 43, 7, 2, "#8c8898")
    b.B(0, 1, 58, 8, GO[1])
    b.R(1, 2, 56, 2, GO[0]), b.R(1, 6, 56, 2, GO[2])
    for x in (12, 30, 40):
        b.R(x, 4, 7, 1, GO[2])
    for s_, x in ((1, 11), (-1, 46)):
        for i in range(9):
            b.R(x + s_ * i - 1, 17 - i, 4, 4, INK1)
        for i in range(9):
            b.R(x + s_ * i, 18 - i, 2, 2, GO[1])
    b.R(28, 9, 1, 3, "#c8c4d0")
    b.B(25, 12, 8, 10, "#ffcc48"), b.R(26, 13, 3, 6, "#fff8d0"), b.R(24, 11, 10, 2, "#54404c"), b.R(24, 21, 10, 2, "#54404c")
    return b.a


def ray():
    """A length of rail, 16 pixels, closing on itself."""
    b = Nha(16, 15)
    for x in (1, 9):
        b.B(x, 0, 6, 15, GO[2])
        b.R(x + 1, 1, 4, 1, GO[1])
    for y in (2, 10):
        b.R(0, y, 16, 3, INK1)
        b.R(0, y, 16, 1, "#dce0ec"), b.R(0, y + 1, 16, 1, "#8c90a4")
    return b.a


def xe():
    """A cart of ore on its rails."""
    b = Nha(34, 28)
    r = rng(4)
    for i, (x, y) in enumerate(((5, 9), (12, 5), (19, 7), (25, 9), (15, 9), (9, 8))):
        b.dan(tang(8, 7, 60 + i, "h_da"), x - 2, y - 2)
        k = QUANG[("quang_vang", "quang_dong", "quang_bac", "lam_ngoc", "quang_vang", "hong_ngoc")[i]]
        b.R(x + 1, y + 1, 2, 2, k[1]), b.R(x + 1, y + 1, 1, 1, k[0])
    m = b.da_giac((2, 12), (31, 12), (28, 23), (5, 23))
    b.put(nb(m), INK1), b.put(m, "#7c8098")
    b.put(m & (b.yy < 14), "#c8ccdc"), b.put(m & (b.yy > 20), "#565a70")
    for x in (9, 24):
        b.put(m & (b.xx >= x) & (b.xx < x + 2), "#4c5064")
        q = np.hypot(b.xx - x - 0.5, b.yy - 24)
        b.put(q <= 3.6, INK1), b.put(q <= 2.4, "#a8acbc"), b.put(q <= 0.9, INK1)
    return b.a


def vung(w, h, sd, k=("#3c86b4", "#5cb0d8", "#a4e0f4")):
    """A puddle: the lamp glints in it."""
    b = Nha(w, h)
    q = np.hypot((b.xx - w / 2 + 0.5) / (w / 2 - 1), (b.yy - h / 2 + 0.5) / (h / 2 - 1)) + (noise(h, w, 8, sd, 2) - 0.5) * 0.42
    m = q <= 1
    b.put(m, k[0]), b.put(q <= 0.72, k[1])
    b.a[(m & ~sh(m, 0, 1))] = (*C("#24405c"), 255)
    for x, y, l in ((w // 3, h // 3, 5), (w // 2, h // 2 + 1, 7), (w // 3 + 2, h * 2 // 3, 3)):
        b.put(m & (b.yy == y) & (b.xx >= x) & (b.xx < x + l), k[2])
    return b.a


def nam_sang(l, k):
    """Toadstools that give light of their own."""
    b = Nha(20, 17)
    for x, y, w, h in l:
        b.R(x - 1, y - h, 3, h, INK1), b.R(x, y - h, 1, h, "#f4f0dc")
        q = np.hypot((b.xx - x) / (w / 2), (b.yy - y + h) / (w * 0.42))
        m = (q <= 1) & (b.yy <= y - h)
        b.put(nb(m) & ~m, k[3]), b.put(m, k[1]), b.put(m & (b.xx + b.yy < x + y - h - 1), k[0])
        b.R(x + 1, y - h - 1, 1, 1, "#ffffff")
    return b.a


def mang_nhen():
    b = Nha(18, 16)
    for k in range(5):
        an = k * math.pi / 8
        for i in range(17):
            x, y = int(i * math.cos(an)), int(i * math.sin(an))
            if x < 18 and y < 16:
                b.a[y, x] = (235, 240, 255, 150)
    for d in (5, 9, 13):
        for k in range(40):
            an = k * math.pi / 80
            e = d - 1.4 * abs(math.sin(an * 8))
            x, y = int(e * math.cos(an)), int(e * math.sin(an))
            if x < 18 and y < 16:
                b.a[y, x] = (235, 240, 255, 130)
    return b.a


def oc_da():
    """A shell turned to stone, in the wall."""
    b = Nha(15, 14)
    q = np.hypot(b.xx - 7, b.yy - 6.5)
    an = np.arctan2(b.yy - 6.5, b.xx - 7)
    b.put(q <= 6.6, "#5c4438"), b.put(q <= 5.7, "#ecd8b0")
    b.put((q <= 5.7) & (((q - an / 6.283 * 2.4) % 2.4) < 0.9), "#a88860")
    b.put((q <= 5.7) & (q > 4.4) & ((an * 7).astype(int) % 2 == 0), "#d0b488")
    return b.a


def re_cay():
    """Roots of the trees above, come through the roof."""
    b = Nha(20, 24)
    r = rng(12)
    for x0, n in ((4, 20), (9, 14), (14, 22), (17, 10)):
        x = float(x0)
        for y in range(n):
            w = 2 if y < n * 0.5 else 1
            b.R(int(x), y, w, 1, "#8c6448"), b.R(int(x) + w, y, 1, 1, "#4c3428")
            x += r.uniform(-0.55, 0.55)
            x = min(17, max(1, x))
    return b.a


def ngu():
    """A bat asleep, wrapped in its wings, head down."""
    return spr(
        """
..#.#..
..###..
.#bbb#.
#bbabb#
#babab#
#babab#
#bbabb#
.#bbb#.
.#wbw#.
.#bbb#.
.##.##.
""",
        dict(PAL, a="#7c6498", b="#54406c", w="#ffffff"),
    )


for n_ in LOOK:
    bo_da(n_)
HAM["thang"], HAM["bac"], HAM["nut"], HAM["dao"] = lo_thang(), bieu_thang(), nut(), dao()
HAM["ruong0"], HAM["ruong1"], HAM["thang_may"] = ruong(False), ruong(True), thang_may()
HAM["cot"], HAM["ray"], HAM["xe"], HAM["mang"], HAM["oc"], HAM["re"], HAM["ngu"] = cot_chong(), ray(), xe(), mang_nhen(), oc_da(), re_cay(), ngu()
HAM["vung0"], HAM["vung1"] = vung(30, 14, 3), vung(20, 10, 5)
HAM["vung0.lua"], HAM["vung1.lua"] = [vung(w_, h_, s_, ("#e04a24", "#ff9a34", "#fff0a0")) for w_, h_, s_ in ((30, 14, 3), (20, 10, 5))]
HAM["vung0.bang"], HAM["vung1.bang"] = [vung(w_, h_, s_, ("#a8d4f4", "#d4f0ff", "#ffffff")) for w_, h_, s_ in ((30, 14, 3), (20, 10, 5))]
for i_, l_ in enumerate((((6, 15, 9, 6), (13, 15, 11, 9), (17, 15, 5, 3)), ((5, 15, 7, 4), (11, 15, 9, 6)))):
    HAM[f"nam{i_}"] = nam_sang(l_, ("#d8fff4", "#5ce0d0", "#2c9cac", "#14485c"))
    HAM[f"nam{i_}.lua"] = nam_sang(l_, ("#fff4b8", "#ffb03c", "#e0602c", "#702018"))
HAM["day"] = spr(
    "\n".join("#" + "".join("ab"[(i + k) % 5 > 2] for i in range(3)) + "#" for k in range(56)) + "\n#aab#\n#a#b#\n#abb#\n.###.",
    dict(PAL, a="#f4dca8", b="#b88a50", **{"#": "#5c3c2c"}),
)
BAT = """
#...#.......#...#
##.##.#...#.##.##
#b##b##.#.##b##b#
#bbbbb#b#b#bbbbb#
.#bbbbabbbabbbb#.
..#bcbawbwabcb#..
...##cbbbbbc##...
.....#cbbbc#.....
......#w#w#......
.......#.#.......
|
................#
......#...#......
...####.#.####...
..#bbb#b#b#bbb#..
.#bbbbabbbabbbb#.
#bbbcbawbwabcbbb#
#bb##cbbbbbc##bb#
#b#..#cbbbc#..#b#
##....#w#w#....##
#......#.#......#
"""
for n_, (a_, b_, c_) in dict(doi=("#ff8c6c", "#6c5488", "#48345c"), doi_bang=("#fff2a8", "#7cb0dc", "#4c78ac"), doi_lua=("#fff2a8", "#d85c44", "#8c2c38")).items():
    for i_, s_ in enumerate(BAT.strip("\n").split("|\n")):
        HAM[f"{n_}.{i_}"] = spr(s_.strip("\n"), dict(PAL, a=a_, b=b_, c=c_, w="#ffffff"))

if __name__ == "__main__":
    W_ = 700
    o = np.zeros((2400, W_, 4), np.uint8)
    o[:] = (90, 84, 100, 255)
    x = y = hh = 0
    for n, a in HAM.items():
        h, w = a.shape[:2]
        if x + w + 4 > W_:
            x, y, hh = 0, y + hh + 4, 0
        z = a[..., 3] > 0
        q = o[y : y + h, x : x + w]
        al = a[..., 3:4].astype(float) / 255
        q[..., :3] = (q[..., :3] * (1 - al) + a[..., :3] * al).astype(np.uint8)
        x, hh = x + w + 4, max(hh, h)
    from PIL import Image

    im = Image.fromarray(o[: y + hh + 4, :, :3])
    im.resize((im.width * 2, im.height * 2), 0).save("/tmp/ham.png")
    print(im.size, sum(a.shape[0] * a.shape[1] for a in HAM.values()))
