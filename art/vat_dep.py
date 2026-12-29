"""Rocks, reeds, lotus, tea, fruit trees, palms, bamboo, boats: what grows and lies about outdoors, in the manner of cay_dep.py.
VAT_DEP[name] or VAT_DEP[name.season] = sprite standing on its bottom row; these replace the older ones of canh_vat.py."""

from vuon import *

VAT_DEP = {}


def bon(n, f):
    for m in range(4):
        VAT_DEP[f"{n}.{m}"] = f(m)


def da_lon(seed, w, h, k="xam"):
    def f(m):
        b = Nha(w + 8, h + 8, m, seed)
        b.dan(tang(w * 2 // 3, h * 2 // 3, seed + 3, k, 0.3 if m != 3 else 0), 1, h * 2 // 3 - h // 2 + 2)
        b.dan(tang(int(w * 0.72), int(h * 0.92), seed, k, 0.42 if m != 3 else 0), w // 4, 2)
        b.dan(tang(w // 3, h // 3, seed + 5, k, 0.2 if m != 3 else 0), w // 8, h - h // 3 + 2)
        a = b.a
        z = np.nonzero((a[..., 3] > 0).any(1))[0]
        a = a[z[0] : z[-1] + 1]
        return tang_tuyet(a, 3, seed) if m == 3 else a

    return f


bon("da_to0", da_lon(4, 46, 34))
bon("da_to1", da_lon(8, 36, 28))
bon("da", lambda m: tang(18, 14, 5, "xam", 0.3 if m != 3 else 0))
bon("danho", lambda m: tang(11, 8, 6, "xam", 0))


def goc(m):
    b = Nha(34, 28, m)
    q = b.da_giac((6, 9), (27, 9), (30, 22), (33, 27), (24, 25), (17, 27), (10, 25), (0, 27), (4, 21))
    b.put(nb(q) | q, "#4c2c28")
    b.put(q, "#a86c44")
    b.put(q & (b.xx < 10), "#d09868")
    b.put(q & (b.xx > 23), "#7c4c34")
    b.put(q & (b.xx % 5 == 2) & (b.yy > 13), "#7c4c34")
    e = ((b.xx - 16.5) / 11.5) ** 2 + ((b.yy - 8.5) / 6.5) ** 2
    b.put(e <= 1.2, "#4c2c28")
    b.put(e <= 1, "#f0c890")
    b.put((e <= 0.62) & (e > 0.42), "#c89060")
    b.put((e <= 0.22) & (e > 0.08), "#c89060")
    b.put((e <= 1) & (e > 0.86), "#dca870")
    if m != 3:
        g = q & (noise(b.h, b.w, 6, 3, 1) > 0.72) & (b.yy > 12)
        b.put(g, "#7ab04c")
        b.R(26, 14, 6, 3, "#ff8a5c")
        b.R(27, 13, 4, 1, "#ffc09c")
        b.R(28, 17, 2, 3, "#fff0dc")
    return tang_tuyet(b.a, 2, 1) if m == 3 else b.a


bon("gocay", goc)


def sen(m):
    """Lotus: two leaves held over the water, a flower, a bud."""
    b = Nha(38, 32, m)
    if m == 3:  # dry stalks
        for x, y in ((12, 10), (20, 7), (26, 13)):
            b.R(x, y, 1, 30 - y, "#8c7458")
            b.R(x - 2, y, 5, 3, "#a88c68")
        return b.a
    l = (("#b4e47c", "#6cbc58", "#3c8c50"), ("#9cdc6c", "#54a850", "#2c7848"), ("#d8d878", "#a8a850", "#74783c"))[m]
    for x, y, rx, ry in ((10, 22, 10, 5), (27, 25, 10, 5)):
        b.R(x, y, 2, 31 - y, l[2])
        e = ((b.xx - x) / rx) ** 2 + ((b.yy - y) / ry) ** 2 <= 1
        b.put(nb(e) | e, "#1c5038")
        b.put(e, l[1])
        b.put(e & (b.yy < y - 1), l[0])
        b.put(e & ((np.abs((b.xx - x) - (b.yy - y) * 2) < 1) | (np.abs((b.xx - x) + (b.yy - y) * 2) < 1)), l[2])
        b.R(x, y - 1, 2, 2, l[0])
    b.R(19, 14, 1, 16, "#3c8c50")
    q = b.da_giac((12, 9), (15, 5), (19, 1), (23, 5), (26, 9), (24, 14), (14, 14))
    b.put(nb(q) | q, "#b03c74")
    b.put(q, "#ffa8c8")
    for x0, x1, c in ((16, 22, "#ffd4e4"), (18, 20, "#fff0f6")):
        b.put(q & (b.xx >= x0) & (b.xx <= x1) & (b.yy > 2), c)
    b.put(q & ((b.xx == 15) | (b.xx == 23)) & (b.yy > 6), "#f07ca8")
    b.R(17, 9, 5, 3, "#ffd24d")
    b.R(31, 9, 1, 14, "#3c8c50")
    b.B(29, 4, 5, 7, "#ff8cb4", "#b03c74")
    b.R(30, 5, 1, 4, "#ffd0e0")
    return b.a


bon("sen", sen)


def lasen(m):
    b = Nha(40, 20, m)
    l = (("#b4e47c", "#6cbc58", "#3c8c50"), ("#9cdc6c", "#54a850", "#2c7848"), ("#d8d878", "#a8a850", "#74783c"), ("#ffffff", "#d8e8f4", "#a8c4dc"))[m]
    for x, y, rx, ry, sd in ((10, 7, 9, 5, 0.4), (28, 12, 10, 6, 2.4), (13, 16, 6, 3, 1.2)):
        an = np.arctan2((b.yy - y) * rx / ry, b.xx - x)
        e = ((b.xx - x) / rx) ** 2 + ((b.yy - y) / ry) ** 2 <= 1
        e &= ~((np.abs(an - sd) < 0.28) & (((b.xx - x) / rx) ** 2 + ((b.yy - y) / ry) ** 2 > 0.05))
        b.put(sh(e, 0, 1, False) & ~e, "#2c6c98")
        b.put(e, l[1])
        b.put(e & ~sh(e, 1, 1), l[0])
        b.put(e & (np.abs(((an * 4 / math.pi) % 1) - 0.5) < 0.08), l[2])
        b.put(e & ~sh(e, 0, -1), l[2])
    if m in (0, 1):
        for dx, dy in ((0, -2), (-2, 0), (2, 0), (0, 2), (-1, -1), (1, -1), (-1, 1), (1, 1)):
            b.R(27 + dx, 9 + dy, 2, 2, "#fff4fa" if m == 0 else "#ffe8a0")
        b.R(27, 9, 2, 2, "#ffc83c")
    return b.a


bon("lasen", lasen)


def lau(m):
    """Cat-tails."""
    b = Nha(30, 38, m, 2)
    c = (("#a4d860", "#5ca848", "#2c6c3c"), ("#8ccc54", "#4c9844", "#245c34"), ("#e0cc70", "#b09848", "#74602c"), ("#f4f0e0", "#d0c4a8", "#988c74"))[m]
    r = rng(4)
    for i in range(17):
        x = 5 + i * 20 / 16
        n = int(r.integers(14, 29))
        lean = (x - 15) * 0.42 + r.random() * 2 - 1
        for j in range(n):
            t = j / n
            X, Y = int(x + lean * t * t), 37 - j
            b.R(X, Y, 2 if t < 0.5 else 1, 1, c[1] if (i + j // 6) % 3 else c[0])
            if t < 0.5:
                b.R(X + 1, Y, 1, 1, c[2])
    for x, y in ((9, 4), (16, 0), (23, 6)):
        b.R(x + 1, y + 8, 1, 28 - y, c[2])
        b.B(x, y + 2, 4, 10, "#a8683c", "#5c3428")
        b.R(x + 1, y + 3, 1, 8, "#d49868")
        b.R(x + 1, y, 1, 3, "#d8b880")
    return b.a


bon("lau", lau)


def che_moi(m):
    """Three bushes of a clipped tea row; pickers' new shoots on top."""
    w, h = 48, 22
    a = np.zeros((h, w * 3, 4), np.uint8)
    pal = LA5["dam"][m if m != 2 else 0]
    for x in range(-6, w * 3 + 8, 4):
        for y in (8, 13):
            chum_la(a, pal, x + (y % 3), y, 6.6, (x % w) * 7 + y, 0.30 if y == 8 else -0.30)
    a = a[:, w : 2 * w].copy()
    r = rng(5)
    l = ("#d4f488", "#b8ec68", "#f0e07c", "#ffffff")[m]
    for x in range(1, w - 1, 3):
        y = int(np.nonzero(a[:, x, 3])[0][0]) + int(r.integers(1, 5))
        a[y, x] = (*C(l), 255)
        a[y - 1, x + 1] = (*C(l), 255)
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, pal[4])
    a[h - 2, :] = np.where(z[h - 2][:, None], a[h - 2], 0)
    if m in (2, 3):  # tea flowers
        for i in range(7):
            hoa_nho(a, int(r.integers(3, w - 3)), int(r.integers(5, 14)), "#ffffff", "#ffd24d")
    return a


bon("che", che_moi)


def che_doc(k):
    """The same three bushes on a slope of k pixels to their other end, so that rows bend with the hill."""

    def f(m):
        a = che_moi(m)
        h, w = a.shape[:2]
        o = np.zeros((h + abs(k), w, 4), np.uint8)
        for x in range(w):
            y = round(k * x / w) - min(0, k)
            o[y : y + h, x] = a[:, x]
        return o

    return f


for k_, n_ in ((4, "x1"), (8, "x2"), (-4, "l1"), (-8, "l2")):
    bon("che_" + n_, che_doc(k_))


def che_dau(trai):
    """The round end of a row."""

    def f(m):
        a = che_moi(m)[:, 16:30].copy()
        h, w = a.shape[:2]
        x = np.arange(w) if trai else w - 1 - np.arange(w)
        z = a[..., 3] > 0
        z &= ((x[None, :] - w) / (w - 0.5)) ** 2 + ((np.arange(h)[:, None] - h * 0.54) / (h * 0.56)) ** 2 < 1
        a[~z] = 0
        put(a, z & nb(~z & (np.arange(h)[:, None] >= 0)) & (x[None, :] < w - 1), LA5["dam"][m if m != 2 else 0][4])
        return a

    return f


bon("che_dau", che_dau(True))
bon("che_cuoi", che_dau(False))

QUA_ = dict(trai_dao="#ff9a8c", trai_man="#e0507c", trai_vai="#f2543f", xoai="#ffc040", trai_hong="#ff7a34", buoi_da_xanh="#d0e878", cam="#ffa034")


def qua_cay(c, kind="xanh"):
    def f(m):
        a = cay_tron(kind, m, 31, 46, 52, 0.34, 7)
        if c is None:
            return a
        r = rng(5)
        for x, y in ((10, 17), (19, 9), (30, 13), (36, 22), (14, 27), (24, 21), (31, 29), (20, 32), (8, 24)):
            if a[y, x, 3]:
                a[y - 1 : y + 4, x : x + 3] = (*C("#5a2838"), 255)
                a[y : y + 3, x - 1 : x + 4] = (*C("#5a2838"), 255)
                a[y : y + 3, x : x + 3] = (*C(c), 255)
                a[y + 2, x : x + 3] = (*C(tone_k(c, -0.25)), 255)
                a[y, x] = (*C(tone_k(c, 0.6)), 255)
        return a

    return f


for k_, c_ in QUA_.items():
    VAT_DEP["qua_" + k_] = qua_cay(c_)(1)
VAT_DEP["qua_chuoi"] = bui_chuoi(1)
bon("cay_an_qua", qua_cay(None))
bon("cay_con", lambda m: cay_tron("xanh", m, 33, 30, 34, 0.34, 4))


def dau(m):
    """Mulberry: many stems from one root, berries in summer."""
    b = Nha(38, 40, m)
    for i, dx in enumerate((-9, -4, 0, 5, 10)):
        for j in range(20):
            b.R(18 + int(dx * j / 20), 38 - j, 2, 1, VO_CAY[1])
            b.R(19 + int(dx * j / 20), 38 - j, 1, 1, VO_CAY[2])
    t = bui_tron("non" if m == 0 else "xanh", m, 19, 36, 28, [(), ("#8c3c6c", "#5c2848", "#d86c94"), (), ()][m], 1.0)
    b.dan(t, 1, 0)
    z = b.a[..., 3] > 0
    b.put(nb(z) & ~z & (b.yy > 26), VO_CAY[3])
    return b.a


bon("cay_dau", dau)


def dua_moi(m, w=84, h=96):
    """Coconut palm leaning towards the sea."""
    a = np.zeros((h, w, 4), np.uint8)
    yy, xx = np.mgrid[0:h, 0:w]
    q = np.zeros((h, w), bool)
    L_ = np.zeros((h, w))
    for i in range(66):
        t = i / 65
        x, y = 35 + 8 * t**0.8 + 3 * math.sin(t * 5), h - 2 - i
        n = 8 if t < 0.10 else 6 if t < 0.55 else 5
        q[y, int(x) : int(x) + n] = True
        L_[y, int(x) : int(x) + n] = np.arange(n) / n
    put(a, q, "#b48c60")
    put(a, q & (L_ < 0.3), "#dcb888")
    put(a, q & (L_ > 0.7), "#805c40")
    put(a, q & (yy % 6 == 0), "#805c40")
    put(a, nb(q) & ~q, "#42302c")
    cx, cy = 42, 32
    pal = LA5["xanh"][m] if m != 2 else LA5["non"][0]
    for ang, n in ((-172, 36), (-205, 30), (-142, 32), (-108, 26), (-72, 27), (-38, 33), (-6, 37), (24, 30)):
        g = np.zeros((h, w), bool)
        rib = np.zeros((h, w), bool)
        for i in range(n * 3):
            t = i / (n * 3 - 1)
            r_ = math.radians(ang)
            x, y = cx + math.cos(r_) * n * t, cy + math.sin(r_) * n * t * 0.78 + 17 * t * t
            th = 5.4 * math.sin(min(1, t * 1.08 + 0.12) * math.pi) + 0.6
            c = (np.abs(xx - x) <= 0.8) & (yy >= y - th * 0.55) & (yy <= y + th)
            g |= c & (((xx * 2 + yy).astype(int) % 7) < 5 if t > 0.3 else True)
            rib |= (np.abs(xx - x) <= 0.6) & (np.abs(yy - y) <= 0.6)
        put(a, nb(g) & ~g, pal[4])
        put(a, g, pal[1])
        put(a, g & ((xx - yy + ang) % 4 == 0), pal[2])
        put(a, g & sh(~g, 0, -1, False), pal[2])
        put(a, g & sh(~g, 0, 1, False), pal[0])
        put(a, rib & g, pal[0])
    for x, y in ((36, 36), (43, 38), (39, 42), (47, 35)):
        e = np.hypot(xx - x, yy - y)
        put(a, e <= 4.3, "#42302c")
        put(a, e <= 3.3, "#c08850" if m != 0 else "#94b84c")
        put(a, np.hypot(xx - x + 1, yy - y + 1) <= 1.2, "#f0c890" if m != 0 else "#d0e890")
    return tang_tuyet(a, 2, 4) if m == 3 else a


bon("cay_dua", dua_moi)


def tre_moi(m, w=112, h=100, seed=3):
    """A grove of bamboo: canes crossing, tops bowing out."""
    a = np.zeros((h, w, 4), np.uint8)
    r = rng(seed)
    c = (("#d4ec84", "#98cc54", "#5c9440", "#2c5430"), ("#bce470", "#7cbc4c", "#48843c", "#20482c"), ("#f0dc7c", "#ccb04c", "#94803c", "#544828"), ("#ecf4d8", "#b8d08c", "#7c9c5c", "#3c5834"))[m]
    n = max(5, w // 6)
    for i in sorted(range(n), key=lambda i: r.random()):
        x0 = 10 + i * (w - 24) / (n - 1)
        lean = (x0 - w / 2) * 0.22 + r.integers(-4, 5)
        top = int(r.integers(12, 34))
        for y in range(h - 2, top, -1):
            t = (h - 2 - y) / (h - 2 - top)
            x = int(x0 + lean * t**2.2)
            if 1 <= x < w - 5:
                a[y, x - 1] = (*C(c[3]), 255)
                a[y, x] = (*C(c[0]), 255)
                a[y, x + 1 : x + 3] = (*C(c[1]), 255)
                a[y, x + 3] = (*C(c[2]), 255)
                a[y, x + 4] = (*C(c[3]), 255)
                if (y + i * 5) % 13 == 0:
                    a[y, x : x + 4] = (*C(c[2]), 255)
                    a[y - 1, x : x + 4] = (*C(c[0]), 255)
    pal = LA5["non" if m == 0 else "xanh"][m]
    P_ = []
    for i in range(w * 3 // 7):
        P_.append((r.integers(8, w - 8), r.integers(8, 40)))
    for i, (x, y) in enumerate(sorted(P_, key=lambda p: p[1])):  # leaves in fans
        for k in range(6):
            an = math.radians(200 + k * 28 + int(r.integers(-10, 10))) * -1
            for j in range(9):
                X, Y = int(x + math.cos(an) * j), int(y + abs(math.sin(an)) * j * 0.7 + j * j * 0.05)
                if 0 <= X < w - 1 and 0 <= Y < h:
                    c_ = pal[0] if j < 3 else pal[1] if (k + i) % 3 else pal[2]
                    a[Y, X] = (*C(c_), 255)
                    a[Y, X + 1] = (*C(pal[2] if j > 5 else c_), 255)
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, pal[4])
    return tang_tuyet(a, 3, 2) if m == 3 else a


bon("tre", tre_moi)
bon("tre_nho", lambda m: tre_moi(m, 56, 92, 5))


def suoi(m, w=104, h=72):
    """The hot spring: pale water in a ring of boulders, towels on a rock."""
    b = Nha(w, h, m, 7)
    cx, cy = w / 2 - 0.5, h * 0.56
    e = ((b.xx - cx) / (w / 2 - 13)) ** 2 + ((b.yy - cy) / (h / 2 - 15)) ** 2
    b.put(e <= 1.15, "#4c8c94")
    b.put(e <= 1, "#7cd4d0")
    b.put((e <= 0.80) & (bay(b.h, b.w) < 0.75), "#a0e8dc")
    b.put(e <= 0.62, "#a0e8dc")
    b.put((e <= 0.44) & (bay(b.h, b.w) < 0.6), "#ccf6ea")
    r = rng(3)
    for _ in range(16):
        x, y = int(r.integers(20, w - 26)), int(r.integers(22, h - 14))
        if e[y, x] < 0.8 and e[y, x + 6] < 0.8:
            b.R(x, y, int(r.integers(3, 7)), 1, "#f0fffa")
    P_ = []
    n = 19
    for i in range(n):
        an = i / n * 2 * math.pi
        P_.append((cx + (w / 2 - 10) * math.cos(an), cy + (h / 2 - 11) * math.sin(an), int(r.integers(14, 21)), int(r.integers(1 << 20))))
    for x, y, s, sd in sorted(P_, key=lambda p: p[1]):
        q = tang(s, int(s * 0.78), sd, "xam", 0.4 if sd % 3 == 0 and m != 3 else 0)
        b.dan(q, int(x - q.shape[1] / 2), int(y - q.shape[0] / 2))
    b.B(w - 30, 9, 13, 5, "#ffffff", "#8a9cb4")
    b.R(w - 29, 12, 11, 1, "#ff9cb4")
    b.B(18, h - 22, 10, 8, GO[1], "#4c2c28")
    b.R(19, h - 21, 8, 2, "#7cd4d0")
    return tang_tuyet(b.a, 2, 3) if m == 3 else b.a


bon("suoi_nong", suoi)


def thuyen(c, c2):
    """A fishing boat with eyes on its bow."""

    def f(m):
        b = Nha(78, 62, m, 3)
        q = b.da_giac((1, 33), (8, 37), (62, 37), (76, 28), (70, 50), (60, 56), (14, 56), (6, 48))
        b.muc(q)
        b.put(q, c)
        b.put(q & (b.yy > 47), bac(c, -0.3))
        b.put(q & (b.yy < 41), c2)
        b.put(q & (b.yy == 41), "#fff4e0")
        b.put(q & (b.yy == 42), bac(c, -0.45))
        b.put(q & ((b.yy - 37) % 5 == 4) & (b.yy > 43), bac(c, -0.18))
        z = np.hypot((b.xx - 64) * 0.9, b.yy - 45)
        b.put(z <= 4.4, INK1)
        b.put(z <= 3.4, "#ffffff")
        b.put(np.hypot(b.xx - 65, b.yy - 45) <= 1.6, INK1)
        b.B(16, 20, 26, 18, GO[1], "#4c2c28")
        phu(b, b.o(17, 21, 24, 16), "go", 17, 21, 16, "go")
        b.B(21, 24, 7, 7, "#a4dcf0", "#4c2c28")
        b.B(31, 24, 7, 7, "#a4dcf0", "#4c2c28")
        b.B(13, 15, 32, 7, "#d8c080", "#4c2c28")
        for x in range(15, 44, 4):
            b.R(x, 16, 2, 5, "#f0dca0")
        b.R(50, 4, 3, 34, "#4c2c28")
        b.R(51, 4, 1, 34, GO[0])
        w_ = b.da_giac((53, 5), (68, 9), (53, 15))
        b.put(w_, "#e8463c")
        b.put(w_ & (b.yy < 8), "#ff8470")
        b.R(57, 9, 3, 2, "#ffd24d")
        for x in (20, 30):
            b.dan(spr(".###.\n#ooo#\n#o#o#\n#ooo#\n.###.", {"#": "#4c2c28", "o": "#ff9c4c"}), x + 2, 39)
        a = b.a
        z = a[..., 3] > 0  # a broken line of foam along the water
        for x in range(8, 68, 3):
            b.R(x, 57 + (x // 3) % 2, 2, 1, "#d8f4ff")
        return a

    return f


bon("thuyen_do", thuyen("#e8604c", "#ff9c84"))
bon("thuyen_xanh", thuyen("#4c84c8", "#8cc0f0"))
bon("thuyen_luc", thuyen("#58a868", "#a0dca0"))


def thung_chai(m):
    b = Nha(40, 24, m)
    e = ((b.xx - 19.5) / 19) ** 2 + ((b.yy - 12) / 11) ** 2
    b.put(e <= 1, INK1)
    b.put(e <= 0.9, "#d8a860")
    b.put((e <= 0.9) & (((b.xx + b.yy * 2) // 3) % 2 == 0), "#b48440")
    e = ((b.xx - 19.5) / 14.5) ** 2 + ((b.yy - 9) / 6.5) ** 2
    b.put(e <= 1.15, INK1)
    b.put(e <= 1, "#7c5434")
    b.put((e <= 1) & (b.yy > 9), "#a4744c")
    b.R(9, 9, 22, 2, GO[1])
    b.R(9, 9, 22, 1, GO[0])
    for i in range(18):
        b.R(24 + i // 2, 15 - i, 2, 2, "#4c2c28")
        b.R(24 + i // 2, 15 - i, 1, 1, GO[0])
    return b.a


bon("thung_chai", thung_chai)


def chai_luoi(m):
    """Nets hung on poles to dry."""
    b = Nha(54, 38, m)
    for x in (1, 24, 48):
        b.B(x, 2, 5, 36, "#c8b8a0", "#5c4c48")
        b.R(x + 1, 3, 1, 34, "#ece0cc")
    for x in range(4, 50):
        k = (x - 4) % 23
        y = 4 + int(5 * math.sin(k / 23 * math.pi))
        for j in range(y, 29 - int(4 * math.sin(k / 23 * math.pi))):
            if (x + j) % 5 == 0 or (x - j) % 5 == 0:
                b.R(x, j, 1, 1, "#7cb8c8")
        b.R(x, y, 1, 1, "#4c8094")
        if k % 6 == 3:
            b.B(x - 1, y - 1, 4, 4, ("#ff8c4c", "#ffd24d")[k // 6 % 2], "#6b3a2c")
    return b.a


bon("chai_luoi", chai_luoi)

if __name__ == "__main__":
    m = int(sys.argv[1]) if len(sys.argv) > 1 else 0
    p = Pix(w=900, h=420)
    co(p, 5)
    x = y = 8
    hh = 0
    for n, a in VAT_DEP.items():
        if "." in n and not n.endswith(f".{m}"):
            continue
        h, w = a.shape[:2]
        if x + w > 890:
            x, y, hh = 8, y + hh + 8, 0
        p.shade(np.ones((4, max(2, w - 6)), bool), x + 3, y + h - 3, col="#1c3a3c", k=0.3)
        p.blit(a, x, y)
        x += w + 8
        hh = max(hh, h)
    cv2.imwrite("/tmp/vat_dep.png", cv2.resize(p.a[: y + hh + 8], None, fx=2, fy=2, interpolation=cv2.INTER_NEAREST)[..., ::-1])
