"""Floors and walls of rooms, with the grain, the wear and the joinery of real ones. phong.py lays rooms out on them."""

from bo_nha import *

T = 16
SAN = dict(  # floors: light, middle, shade, joint
    go=("#eebd80", "#dba364", "#c48a4e", "#8f5a36"),
    go_dam=("#b98258", "#9f6c48", "#87583c", "#56342a"),
    gach=("#ecb890", "#dc9c78", "#c88468", "#9c5c4c"),
    da=("#c4c4d0", "#acacbc", "#9494a8", "#686880"),
    dat=("#dcb888", "#cca474", "#b88e60", "#96704c"),
    bong=("#f6eedc", "#e8dcc4", "#d4c4a8", "#a89880"),
    chieu=("#ece0a4", "#dccc88", "#c4b06c", "#94804c"),
    trang=("#f2f6fa", "#dce6ee", "#c4d2de", "#98aabe"),
    rom=("#ecd088", "#dcb868", "#c49c4c", "#96702f"),
)
HOA = dict(  # cement tiles: two paints on the light ground
    bong=("#6c9ca4", "#d8785c"),
    trang=("#8cb8d8", "#5c8cb8"),
)
TUONG = dict(  # walls: light, middle, shade, and the wood below them
    voi=("#fdf0d2", "#f4e0b4", "#e0c48c", "vua"),
    go=("#dca870", "#c88e58", "#a87044", "dam"),
    tre=("#f0e09c", "#dcc478", "#b89c50", "tre"),
    gach=("#dc9076", "#c87860", "#a45c4c", "dam"),
    da=("#c0c0cc", "#a8a8b8", "#8c8ca0", "dam"),
    xanh=("#d4ecf4", "#bcdce8", "#94bcd0", "trang"),
    hong=("#fde4e0", "#f6ccca", "#dca8ac", "trang"),
    tim=("#e4d4f2", "#d0bce4", "#ac94c8", "dam"),
    luc=("#e2f0cc", "#cce0ac", "#a4c080", "vua"),
    trang=("#fafafc", "#eceef4", "#ccd0de", "trang"),
)
SON = dict(  # woods and paints: light, middle, shade, dark, ink
    sang=("#f6cc90", "#dfa566", "#ba7d4a", "#8c5a36", "#4c2c24"),
    vua=("#dea46c", "#c08250", "#99633c", "#6e4430", "#3e2420"),
    dam=("#ae7a54", "#8c5c42", "#6c4636", "#4c302a", "#2a191a"),
    do=("#f68a74", "#da5040", "#ae3636", "#7e2632", "#421420"),
    trang=("#ffffff", "#f0ece8", "#d0c8d0", "#a49cb0", "#5c546c"),
    tre=("#f8ecb0", "#dec87c", "#b89c50", "#886e38", "#4a3a22"),
    xanh=("#94cef0", "#5c9cd0", "#4078ac", "#2e5684", "#182c4c"),
    luc=("#b0e0a0", "#7cb874", "#589460", "#3e6c48", "#1e3828"),
    hong=("#fcc0cc", "#ee94a8", "#c86c84", "#94485f", "#4c2030"),
    tim=("#d4b0ec", "#a880cc", "#8058a4", "#5a3c7a", "#2e1c44"),
    thep=("#eceef6", "#b8bccc", "#868a9e", "#585c72", "#2a2c3c"),
)


def van_san(p, x, y, w, h, c, seed, cao=9):
    """Boards: no two of one tone, with grain, nails and here and there a knot."""
    r = rng(seed)
    hi, ba, sh_, jo = c
    for j in range(0, h, cao):
        i = -int(r.integers(0, 40))
        hh = min(cao, h - j)
        while i < w:
            n = int(r.integers(34, 62))
            a, z = max(0, i), min(w, i + n)
            if z > a:
                t = r.random()
                k = tone_k(ba, 0.10 * (t - 0.5) * 2) if t > 0.12 else mix(ba, sh_, 0.55)
                p.rect(x + a, y + j, z - a, hh, k)
                p.rect(x + a, y + j, z - a, 1, mix(k, hi, 0.75))
                for _ in range(int((z - a) / 13)):  # grain
                    q, l = a + int(r.integers(2, max(3, z - a - 4))), int(r.integers(4, 13))
                    if q + l < z and hh > 4:
                        p.rect(x + q, y + j + int(r.integers(2, hh - 2)), l, 1, mix(k, sh_, 0.7))
                if hh > 6 and z - a > 20:
                    p.rect(x + a + 2, y + j + 3, 1, 1, jo), p.rect(x + z - 4, y + j + 3, 1, 1, jo)
                    if r.random() < 0.12:
                        q = a + 10 + int(r.integers(0, z - a - 18))
                        p.rect(x + q, y + j + 3, 4, 3, mix(k, sh_, 0.8)), p.rect(x + q + 1, y + j + 4, 2, 1, jo)
                if z == i + n:
                    p.rect(x + z - 1, y + j, 1, hh, jo)
            i += n
        if hh == cao:
            p.rect(x, y + j + cao - 1, w, 1, jo)


def gach_san(p, x, y, w, h, c, seed, cap=16):
    """Fired tiles, every one a little different."""
    r = rng(seed)
    hi, ba, sh_, jo = c
    p.rect(x, y, w, h, jo)
    for j in range(0, h, cap):
        for i in range(0, w, cap):
            a, b = min(cap, w - i) - 1, min(cap, h - j) - 1
            if a < 2 or b < 2:
                continue
            t = r.random()
            k = mix(ba, hi, 0.7) if (i // cap + j // cap) % 2 else mix(ba, sh_, 0.25)
            k = tone_k(k, 0.12 * (t - 0.5))
            p.rect(x + i, y + j, a, b, k)
            p.rect(x + i, y + j, a, 1, mix(k, "#ffffff", 0.28)), p.rect(x + i, y + j, 1, b, mix(k, "#ffffff", 0.18))
            p.rect(x + i, y + j + b - 1, a, 1, mix(k, sh_, 0.6)), p.rect(x + i + a - 1, y + j, 1, b, mix(k, sh_, 0.5))
            for _ in range(3):
                p.rect(x + i + 1 + int(r.integers(0, a - 1)), y + j + 1 + int(r.integers(0, b - 1)), 1, 1, mix(k, sh_, 0.7))


BONG_ = """
A......BB......A
.A....BaaB....A.
..A..BaaaaB..A..
...A.BaaaaB.A...
....AABaaBAA....
.BB.A.ABBA.A.BB.
BaaBAA.AA.AABaaB
aaaaBBA..ABBaaaa
aaaaBBA..ABBaaaa
BaaBAA.AA.AABaaB
.BB.A.ABBA.A.BB.
....AABaaBAA....
...A.BaaaaB.A...
..A..BaaaaB..A..
.A....BaaB....A.
A......BB......A
"""


def gach_bong(p, x, y, w, h, c, hoa, seed):
    """Cement tiles with a flower that closes across four of them, a plain border along the walls."""
    r = rng(seed)
    hi, ba, sh_, jo = c
    A, B = hoa
    L = [l for l in BONG_.strip("\n").split("\n")]
    m = {".": hi, "A": mix(A, hi, 0.52), "B": mix(A, hi, 0.30), "a": mix(B, hi, 0.42)}
    p.rect(x, y, w, h, hi)
    vx, vy = (w % 16) // 2 + 16, 14
    for j in range(h):
        for i in range(w):
            if i < vx or i >= w - vx or j < vy or j >= h - 12:
                d = min(i, w - 1 - i, j, h - 1 - j)
                k = mix(A, hi, 0.55) if d < 9 else A if d == 9 else B if d in (10, 11) else hi
                p.px(x + i, y + j, k)
            else:
                p.px(x + i, y + j, m[L[(j - vy) % 16][(i - vx) % 16]])
    for j in range(vy, h - 12, 16):
        p.rect(x + vx, y + j, w - 2 * vx, 1, mix(sh_, hi, 0.45))
    for i in range(vx, w - vx, 16):
        p.rect(x + i, y + vy, 1, h - vy - 12, mix(sh_, hi, 0.45))
    for _ in range(w * h // 420):  # worn
        p.rect(x + int(r.integers(0, w - 3)), y + int(r.integers(0, h)), int(r.integers(1, 4)), 1, ba)


def da_san(p, x, y, w, h, c, seed):
    """Flagstones of odd sizes."""
    m = np.zeros((p.h, p.w), bool)
    m[y : y + h, x : x + w] = True
    hi, ba, sh_, jo = c
    r = rng(seed)
    p.rect(x, y, w, h, jo)
    j = 0
    while j < h:
        b = int(r.integers(11, 17))
        i = -int(r.integers(0, 12))
        while i < w:
            n = int(r.integers(15, 29))
            a, z, e = max(0, i), min(w, i + n - 1), min(h, j + b - 1)
            if z - a > 1 and e > j:
                k = tone_k(mix(ba, (hi, sh_)[int(r.integers(2))], 0.6 * r.random()), 0)
                p.rect(x + a, y + j, z - a, e - j, k)
                p.rect(x + a, y + j, z - a, 1, mix(k, "#ffffff", 0.35)), p.rect(x + a, y + e - 1, z - a, 1, mix(k, sh_, 0.7))
                for _ in range(4):
                    p.rect(x + a + int(r.integers(0, z - a)), y + j + int(r.integers(0, e - j)), 1, 1, mix(k, jo, 0.4))
                if i >= 0:
                    p.rect(x + a, y + j, 1, 1, jo), p.rect(x + z - 1, y + e - 1, 1, 1, jo)
            i += n
        j += b


def dat_san(p, x, y, w, h, c, seed):
    """Beaten earth, swept many times."""
    hi, ba, sh_, jo = c
    m = np.zeros((p.h, p.w), bool)
    m[y : y + h, x : x + w] = True
    f = noise(p.h, p.w, 30, seed, 2) + (bay(p.h, p.w) - 0.5) * 0.12
    p.fill(m, ba), p.fill(m & (f > 0.60), hi), p.fill(m & (f < 0.36), mix(ba, sh_, 0.7))
    r = rng(seed)
    for _ in range(w * h // 90):
        p.rect(x + int(r.integers(0, w - 3)), y + int(r.integers(0, h)), int(r.integers(1, 4)), 1, (sh_, hi, jo)[int(r.integers(0, 12)) // 5 if r.random() < 0.9 else 2])


def chieu_san(p, x, y, w, h, c, seed):
    """Reed mats side by side, bound with cloth."""
    hi, ba, sh_, jo = c
    r = rng(seed)
    p.rect(x, y, w, h, ba)
    for j in range(0, h, 2):
        p.rect(x, y + j, w, 1, mix(ba, hi, 0.55))
    for _ in range(w * h // 60):
        i, j = int(r.integers(0, w - 6)), int(r.integers(0, h))
        p.rect(x + i, y + j, int(r.integers(2, 6)), 1, (sh_, hi)[int(r.integers(2))])
    W_ = 48
    for i in range(0, w, W_):
        p.rect(x + i, y, 3, h, "#a83c48"), p.rect(x + i, y, 1, h, "#d8606c")
        for j in range(3, h, 7):
            p.rect(x + i + 1, y + j, 1, 2, "#ffd884")


def rom_san(p, x, y, w, h, c, seed):
    """The floor of a stable: boards under loose straw."""
    van_san(p, x, y, w, h, ("#d8a868", "#c49456", "#a87a44", "#7c5432"), seed, 11)
    m = np.zeros((p.h, p.w), bool)
    m[y : y + h, x : x + w] = True
    f = noise(p.h, p.w, 34, seed + 3, 2)
    r = rng(seed + 1)
    for k in range(w * h // 9):
        i, j = x + int(r.integers(0, w - 8)), y + int(r.integers(0, h - 3))
        if f[j, i] < 0.40 or r.random() > (f[j, i] - 0.34) * 2.6:
            continue
        cc = ("#f8e098", "#ecc868", "#d4a848", "#b8883c")[int(r.integers(4))]
        n, d = int(r.integers(3, 8)), int(r.integers(-1, 2))
        for q in range(n):
            u, v = i + q, j + (q * d) // 3
            if y <= v < y + h and u < x + w:
                p.px(u, v, cc)


def san(p, k, x, y, w, h, seed=5):
    c = SAN[k]
    if k in ("go", "go_dam"):
        van_san(p, x, y, w, h, c, seed)
    elif k == "gach":
        gach_san(p, x, y, w, h, c, seed)
    elif k in ("bong", "trang"):
        gach_bong(p, x, y, w, h, c, HOA[k], seed)
    elif k == "da":
        da_san(p, x, y, w, h, c, seed)
    elif k == "dat":
        dat_san(p, x, y, w, h, c, seed)
    elif k == "chieu":
        chieu_san(p, x, y, w, h, c, seed)
    elif k == "rom":
        rom_san(p, x, y, w, h, c, seed)


def tuong(p, k, x, y, w, h, seed=5):
    """The back wall: a beam under the ceiling, the wall itself, panelling below."""
    hi, ba, sh_, go = TUONG[k]
    G = SON[go]
    r = rng(seed + 7)
    p.rect(x, y, w, h, hi)
    m = np.zeros((p.h, p.w), bool)
    m[y : y + h, x : x + w] = True
    if k == "go":  # squared logs laid on one another
        for j in range(0, h, 10):
            q = tone_k(ba, 0.14 * (r.random() - 0.5))
            p.rect(x, y + j, w, 10, q), p.rect(x, y + j, w, 2, mix(q, hi, 0.8)), p.rect(x, y + j + 8, w, 1, mix(q, sh_, 0.8)), p.rect(x, y + j + 9, w, 1, G[3])
            for _ in range(w // 22):
                i, l = int(r.integers(0, w - 14)), int(r.integers(5, 14))
                p.rect(x + i, y + j + int(r.integers(3, 7)), l, 1, mix(q, sh_, 0.6))
            if r.random() < 0.8:
                i = int(r.integers(8, w - 12))
                p.rect(x + i, y + j + 4, 5, 3, sh_), p.rect(x + i + 1, y + j + 5, 3, 1, G[3])
    elif k == "tre":  # split bamboo, tied to three bars
        for i in range(0, w, 6):
            q = tone_k(ba, 0.16 * (r.random() - 0.5))
            p.rect(x + i, y, 6, h, q), p.rect(x + i + 1, y, 1, h, hi), p.rect(x + i + 5, y, 1, h, sh_)
            j = int(r.integers(4, 16))
            while j < h:
                p.rect(x + i, y + j, 6, 1, sh_), p.rect(x + i, y + j + 1, 5, 1, hi)
                j += int(r.integers(15, 24))
        for j in (h // 3, h * 2 // 3):
            p.rect(x, y + j, w, 4, G[2]), p.rect(x, y + j, w, 1, G[0]), p.rect(x, y + j + 4, w, 1, G[3])
            for i in range(9, w, 24):
                p.rect(x + i, y + j - 1, 3, 6, "#8c5a38"), p.rect(x + i, y + j - 1, 1, 6, "#c89060")
    elif k in ("gach", "da"):
        s_ = (12, 6) if k == "gach" else (17, 10)
        p.rect(x, y, w, h, sh_)
        for j in range(0, h, s_[1]):
            i = -(j // s_[1] % 2) * (s_[0] // 2) - (int(r.integers(0, 5)) if k == "da" else 0)
            while i < w:
                n = s_[0] if k == "gach" else int(r.integers(12, 23))
                a, z, b = max(0, i), min(w, i + n - 1), min(h - j, s_[1] - 1)
                if z > a and b > 0:
                    q = mix(ba, (hi, sh_)[int(r.integers(2))], 0.55 * r.random())
                    p.rect(x + a, y + j, z - a, b, q), p.rect(x + a, y + j, z - a, 1, mix(q, hi, 0.8))
                    if b > 3:
                        p.rect(x + a, y + j + b - 1, z - a, 1, mix(q, sh_, 0.6))
                i += n
    else:
        f = noise(p.h, p.w, 26, seed, 2) + (bay(p.h, p.w) - 0.5) * 0.10
        p.fill(m & (f < 0.30), mix(hi, ba, 0.6))
        if k == "voi":  # plaster that has come off in one place
            p.fill(m & (f > 0.72), mix(hi, "#ffffff", 0.45))
        elif k == "trang":
            for i in range(0, w, 14):
                p.rect(x + i, y, 1, h, mix(hi, sh_, 0.35))
        else:  # paper with stripes and small flowers
            for i in range(0, w, 12):
                p.rect(x + i, y, 5, h, mix(hi, ba, 0.75)), p.rect(x + i + 5, y, 1, h, mix(hi, sh_, 0.45))
            for a, i in enumerate(range(8, w - 3, 12)):
                for j in range(6 + a % 2 * 7, h - 18, 14):
                    p.rect(x + i, y + j - 1, 1, 3, sh_), p.rect(x + i - 1, y + j, 3, 1, sh_), p.px(x + i, y + j, "#fffbe8")
    if k not in ("go", "tre"):  # panelling
        d = 17
        Y = y + h - d
        p.rect(x, Y, w, d, G[1])
        p.rect(x, Y, w, 3, G[0]), p.rect(x, Y + 3, w, 1, G[3]), p.rect(x, Y - 1, w, 1, G[3])
        for i in range(0, w, 24):
            a = min(24, w - i)
            p.rect(x + i, Y + 4, 2, d - 4, G[2]), p.rect(x + i + 2, Y + 4, 1, d - 4, G[0])
            if a > 10:
                p.rect(x + i + 5, Y + 6, a - 7, d - 11, G[2]), p.rect(x + i + 6, Y + 7, a - 8, d - 12, mix(G[1], G[0], 0.35)), p.rect(x + i + 6, Y + d - 6, a - 8, 1, G[0])
    p.rect(x, y + h - 4, w, 4, G[2]), p.rect(x, y + h - 4, w, 1, G[0]), p.rect(x, y + h - 1, w, 1, G[4])
    # the beam and the ends of the joists
    B = SON["dam"] if go in ("dam", "vua") else SON["vua"]
    p.rect(x, y, w, 8, B[1]), p.rect(x, y, w, 1, B[3]), p.rect(x, y + 1, w, 2, B[0]), p.rect(x, y + 6, w, 2, B[2]), p.rect(x, y + 8, w, 1, B[4])
    for i in range(int(r.integers(6, 14)), w - 8, 32):
        p.rect(x + i, y + 1, 9, 10, B[4]), p.rect(x + i + 1, y + 2, 7, 8, B[1]), p.rect(x + i + 1, y + 2, 7, 1, B[0]), p.rect(x + i + 3, y + 4, 3, 3, B[2])
    for q, a in ((0, 0.30), (1, 0.24), (2, 0.16), (3, 0.09)):
        p.shade(np.ones((1, w), bool), x, y + 9 + q, col="#3a2040", k=a)


def khung(p, X0, X1, Y0, Y1, c, k):
    """What the other three walls show from above: their tops; then the shade along them and the way out at c."""
    G = SON["dam" if TUONG[k][3] in ("dam", "vua", "sang") else "vua"]
    H = p.h
    for q, a in enumerate((0.34, 0.27, 0.20, 0.14, 0.08, 0.04)):
        p.shade(np.ones((1, X1 - X0), bool), X0, Y0 + q, col="#3a2040", k=a)
    for q, a in enumerate((0.26, 0.17, 0.09)):
        p.shade(np.ones((Y1 - Y0, 1), bool), X0 + q, Y0, col="#3a2040", k=a), p.shade(np.ones((Y1 - Y0, 1), bool), X1 - 1 - q, Y0, col="#3a2040", k=a * 0.7)
    for x in (X0 - 7, X1):
        p.rect(x, 0, 7, Y1 + 7, G[4]), p.rect(x + 1, 1, 5, Y1 + 5, G[1]), p.rect(x + 1, 1, 1, Y1 + 5, G[0]), p.rect(x + 5, 1, 1, Y1 + 5, G[3])
        for j in range(12, Y1, 21):
            p.rect(x + 2, j, 3, 1, G[2])
    p.rect(X0 - 7, 0, X1 - X0 + 14, 5, G[4]), p.rect(X0 - 6, 1, X1 - X0 + 12, 3, G[1]), p.rect(X0 - 6, 1, X1 - X0 + 12, 1, G[0])
    for a, b in ((X0 - 7, c - 17), (c + 17, X1 + 7)):
        p.rect(a, Y1, b - a, 7, G[4]), p.rect(a + 1, Y1 + 1, b - a - 2, 5, G[1]), p.rect(a + 1, Y1 + 1, b - a - 2, 1, G[0]), p.rect(a + 1, Y1 + 5, b - a - 2, 1, G[3])
    for x in (c - 18, c + 14):  # door posts
        p.rect(x, Y1 - 4, 5, H - Y1 + 4, G[4]), p.rect(x + 1, Y1 - 3, 3, H - Y1 + 2, G[0]), p.rect(x + 3, Y1 - 3, 1, H - Y1 + 2, G[2])


def ra_cua(p, c, Y1, mau="#a83c4c"):
    """The mat at the door, and the daylight that lies on the floor before it."""
    H = p.h
    yy, xx = np.mgrid[0 : p.h, 0 : p.w]
    d = Y1 - yy
    z = (d > 0) & (d < 34) & (np.abs(xx - c) < 14 + d * 0.35)
    q = np.where(z, 0.30 * (1 - d / 34), 0)
    q = np.floor(q * 12 + bay(p.h, p.w)) / 12
    p.a[:] = (p.a * (1 - q[..., None]) + C("#fff4cc") * q[..., None]).astype(np.uint8)
    p.rect(c - 13, Y1 - 7, 26, 11, dk(mau, 0.45)), p.rect(c - 12, Y1 - 6, 24, 9, mau)
    p.rect(c - 12, Y1 - 6, 24, 1, tone_k(mau, 0.35))
    p.rect(c - 10, Y1 - 4, 20, 1, "#ffd890"), p.rect(c - 10, Y1 + 1, 20, 1, "#ffd890")
    for i in range(c - 9, c + 9, 5):
        p.rect(i, Y1 - 2, 3, 2, "#ffd890")
    for i in range(c - 13, c + 13, 2):
        p.px(i, Y1 + 4 if Y1 + 4 < H else H - 1, "#ffe8b8")


def tham(p, X, Y, A, B, co):
    """A woven rug with a border and a figure in the middle."""
    lt, dk_, go = tone_k(co, 0.38), dk(co, 0.42), "#ffe6a8"
    p.shade(np.ones((B, A), bool), X + 1, Y + 2, col="#3a2040", k=0.22)
    for i in range(X, X + A, 2):  # fringes
        p.rect(i, Y - 2, 1, 2, "#fff2cc"), p.rect(i, Y + B, 1, 3, "#f0dcac")
    p.rect(X, Y, A, B, dk_), p.rect(X + 1, Y + 1, A - 2, B - 2, co)
    p.rect(X + 1, Y + 1, A - 2, 1, lt)
    p.frame(X + 3, Y + 3, A - 6, B - 6, go), p.frame(X + 5, Y + 5, A - 10, B - 10, dk_)
    for i in range(X + 8, X + A - 9, 6):  # a chain of small lozenges between the lines
        p.rect(i, Y + 4, 2, 1, lt), p.rect(i, Y + B - 5, 2, 1, lt)
    cx, cy = X + A // 2, Y + B // 2
    for q, k in ((min(A, B) // 3, dk_), (min(A, B) // 3 - 2, go), (min(A, B) // 3 - 4, lt), (min(A, B) // 3 - 7, co)):
        for j in range(-q, q + 1):
            w = int((q - abs(j)) * 1.5)
            if q > 0 and w > 0:
                p.rect(cx - w, cy + j, 2 * w, 1, k)
    p.rect(cx - 1, cy - 1, 3, 3, go)
    for a, b in ((X + 10, Y + 10), (X + A - 13, Y + 10), (X + 10, Y + B - 13), (X + A - 13, Y + B - 13)):
        p.rect(a, b + 1, 3, 1, go), p.rect(a + 1, b, 1, 3, go)
    r = rng(A * B)
    for _ in range(A * B // 26):  # the weave
        i, j = X + 2 + int(r.integers(0, max(1, A - 6))), Y + 2 + int(r.integers(0, B - 4))
        p.shade(np.ones((1, 2), bool), i, j, col="#2a1828", k=0.12)


def nen_phong(p, k_san, k_tuong, w, h, cao, c, seed, mau="#a83c4c"):
    """The empty room."""
    X0, X1, Y0, Y1 = 8, w * T - 8, cao * T, h * T - 8
    san(p, k_san, X0, Y0, X1 - X0, h * T - Y0, seed)
    tuong(p, k_tuong, X0, 5, X1 - X0, Y0 - 5, seed)
    khung(p, X0, X1, Y0, Y1, c, k_tuong)
    ra_cua(p, c, Y1, mau)


if __name__ == "__main__":
    o = Pix("#101010", w=1240, h=1060)
    x = y = 0
    for i, (s, t) in enumerate((("go", "voi"), ("go_dam", "xanh"), ("gach", "luc"), ("da", "da"), ("dat", "tre"), ("bong", "hong"), ("chieu", "tre"), ("trang", "trang"), ("rom", "go"), ("rom", "gach"), ("go_dam", "tim"), ("go", "go"))):
        p = Pix("#1c1424", w=15 * T, h=12 * T)
        nen_phong(p, s, t, 15, 12, 4, 120, i + 3)
        tham(p, 70, 100, 96, 52, ("#c8506c", "#4f8ed0", "#7cb870", "#e0a040")[i % 4])
        o.a[y : y + p.h, x : x + p.w] = p.a
        x += p.w + 6
        if x + p.w > 1240:
            x, y = 0, y + p.h + 6
    o.out("/tmp/nt.png", 1)
