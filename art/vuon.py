"""What surrounds a house: fences of ten kinds, gates, flower beds, trellises, jars, benches, lamps. DO_VUON[name] or
DO_VUON[name.season] = sprite standing on its bottom row. A fence `f` is made of f (one tile along) and coc_f (a post or a piece seen from its end)."""

from cay_dep import *

DO_VUON = {}
MO = {}  # name -> builder(season), registered below for all four


def do_(*names):
    def g(f):
        for n in names:
            MO[n] = f
        return f

    return g


def nhin(b):
    return b.a


# ================================================================== fences: one tile (16 pixels) along
def _rao_go(m, c=GO, doc=False):
    b = Nha(8 if doc else 16, 26 if doc else 20, m)
    x = 1 if doc else 5
    h = b.h
    if not doc:
        for y in (h - 14, h - 7):
            b.R(0, y, 16, 4, INK1)
            b.R(0, y + 1, 16, 2, c[1])
            b.R(0, y + 1, 16, 1, c[0])
    b.B(x, h - 18, 6, 18, c[1], INK1)
    b.R(x + 1, h - 17, 1, 16, c[0])
    b.R(x + 4, h - 17, 1, 16, c[2])
    b.R(x + 1, h - 18, 4, 1, c[0])
    b.R(x + 2, h - 19, 2, 1, INK1)
    if doc:
        b.R(x + 2, h - 26, 2, 8, INK1)
        b.R(x + 2, h - 26, 1, 8, c[1])
    if m == 3:
        b.R(x + 1, h - 18, 4, 2, "#ffffff")
        if not doc:
            b.R(0, h - 14, 16, 1, "#ffffff")
    return b.a


do_("rao")(lambda m: _rao_go(m))
do_("coc_rao")(lambda m: _rao_go(m, doc=True))
TRANG = ("#ffffff", "#f4ece4", "#c8bcc4", "#8c7c90")


def _rao_nhon(m, c=TRANG, doc=False):
    """Pickets with pointed tops."""
    b = Nha(8 if doc else 16, 26 if doc else 20, m)
    h = b.h
    k = c[3]
    if doc:
        b.B(1, h - 18, 6, 18, c[1], k)
        b.R(2, h - 17, 1, 16, c[0])
        b.R(3, h - 26, 3, 9, k)
        b.R(4, h - 26, 1, 9, c[1])
        b.R(2, h - 19, 4, 1, k)
    else:
        for y in (h - 13, h - 6):
            b.R(0, y, 16, 4, k)
            b.R(0, y + 1, 16, 2, c[2])
        for x in (0, 5, 11):
            b.R(x, h - 16, 5, 16, k)
            b.R(x + 1, h - 17, 3, 17, k)
            b.R(x + 2, h - 18, 1, 1, k)
            b.R(x + 1, h - 15, 3, 14, c[1])
            b.R(x + 2, h - 17, 1, 2, c[1])
            b.R(x + 1, h - 15, 1, 14, c[0])
    if m == 3:
        b.toi(b.o(0, 0, 0, 0))
    return b.a


do_("rao_trang")(lambda m: _rao_nhon(m))
do_("coc_rao_trang")(lambda m: _rao_nhon(m, doc=True))
XANH_SON = ("#a8dce8", "#6cb4cc", "#448ca8", "#2c5870")
do_("rao_xanh")(lambda m: _rao_nhon(m, XANH_SON))
do_("coc_rao_xanh")(lambda m: _rao_nhon(m, XANH_SON, True))


def _rao_tre(m, doc=False):
    """Split bamboo tied with rattan."""
    b = Nha(8 if doc else 16, 26 if doc else 21, m)
    h = b.h
    c = ("#ecdc8c", "#c8b45c", "#94803c", "#54482c")
    if doc:
        for x in (1, 4):
            b.R(x, h - 20, 4, 20, c[3])
            b.R(x + 1, h - 19, 2, 19, c[1])
            b.R(x + 1, h - 19, 1, 19, c[0])
        b.R(3, h - 26, 3, 7, c[3])
        b.R(4, h - 26, 1, 7, c[1])
    else:
        for i, x in enumerate((0, 4, 8, 12)):
            t = (3, 0, 2, 1)[i]
            b.R(x, t + 1, 4, h - t - 1, c[3])
            b.R(x + 1, t + 2, 2, h - t - 2, c[1])
            b.R(x + 1, t + 2, 1, h - t - 2, c[0])
            b.R(x + 1, t + 1, 2, 1, "#fff4bc")
            b.R(x + 1, t + 8, 2, 1, c[2])
        for y in (h - 14, h - 6):
            b.R(0, y, 16, 3, c[3])
            b.R(0, y, 16, 2, c[1])
            b.R(0, y, 16, 1, c[0])
            for x in (3, 11):
                b.R(x, y - 1, 2, 4, "#8c5838")
    return b.a


do_("rao_tre")(lambda m: _rao_tre(m))
do_("coc_rao_tre")(lambda m: _rao_tre(m, True))


def _hang(m, bo, hoa, h=20, day=1.0, doc=False, seed=3):
    """Clipped hedge; the pieces join because the noise is laid out for the full tile."""
    w = 12 if doc else 16
    H = h + 8 if doc else h
    a = np.zeros((H, w * 3, 4), np.uint8)
    pal = LA5[bo][m]
    r = rng(seed)
    pts = []
    if doc:
        for y in range(5, H - 3, 4):
            for x in (4, 8):
                pts.append((x + r.integers(-1, 2), y + r.integers(-1, 2)))
        for i, (x, y) in enumerate(pts):
            chum_la(a, pal, x, y, 4.2, seed + i * 3, 0.32 - 0.1 * (x - 6))
        a = a[:, :w]
    else:
        base = [(x, y) for y in range(6, H - 3, 4) for x in range(2, 16, 5)]
        jit = [(int(r.integers(-1, 2)), int(r.integers(-1, 2))) for _ in base]
        for i, (x, y) in enumerate(base):
            for k in range(-1, 4):
                chum_la(a, pal, x + jit[i][0] + k * 16, y + jit[i][1], 4.6, seed + i * 3, 0.42 - 0.95 * y / H)
        a = a[:, 16:32]
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, pal[4])
    if not doc:
        a[H - 1, :] = (*C(pal[4]), 255)
    if hoa:
        for i in range(int((2.4 if not doc else 1.6) * day)):
            hoa_nho(a, int(r.integers(2, w - 2)), int(r.integers(4, H - 6)), hoa[int(r.integers(len(hoa)))])
    return a


DAM_BUT = [("#ff5a5a", "#ff8c8c"), ("#ff4c54", "#ff7c9c"), ("#f0783c",), ()]
do_("rao_hoa")(lambda m: _hang(m, "xanh", DAM_BUT[m], 21, 1.3))
do_("coc_rao_hoa")(lambda m: _hang(m, "xanh", DAM_BUT[m], 21, 1.0, True))
do_("rao_cay")(lambda m: _hang(m, "dam", (), 18, seed=5))
do_("coc_rao_cay")(lambda m: _hang(m, "dam", (), 18, 1, True, 5))
TIGON = [("#ffb4d0", "#ff8cb8", "#ffffff"), ("#ff8cb8", "#ffffff"), ("#f0a0b8",), ()]
do_("rao_tigon")(lambda m: _hang(m, "non", TIGON[m], 20, 2.4, seed=9))
do_("coc_rao_tigon")(lambda m: _hang(m, "non", TIGON[m], 20, 1.6, True, 9))


def _rao_da(m, mau=("#e8e4dc", "#c0bab4", "#8c8688"), doc=False, cao=17):
    """Dry-stone wall."""
    w, h = (12, cao + 9) if doc else (16, cao)
    b = Nha(48, h, m, 6)
    ms = b.o(0, 3, 48, h - 3)
    p = Pix(w=48, h=h)
    r = rng(8)
    b.put(ms, "#4c4450")
    rocks = []
    for j, y in enumerate(range(h - 1, 6 if not doc else 3, -6)):
        for i in range(-1, 5):
            s = 9 + (i * 5 + j * 3) % 4
            rocks.append((j, i * 16 + (j % 2) * 7 + (0 if s % 2 else 8) - 6, y, s))
            rocks.append((j, i * 16 + (j % 2) * 7 + 2, y, 18 - s))
    k = dict(DA)["xam"]
    DA["_"] = (bac(mau[0], 0.4), mau[0], mau[1], mau[2], bac(mau[2], -0.3), "#4c4450")
    for j, x, y, s in sorted(rocks, reverse=False):
        a = tang(max(6, s), 7, 40 + (s * 7 + j * 5) % 11, "_", 0.25 if (s + j) % 5 == 0 and m != 3 else 0, 3.2)
        b.dan(a, x - a.shape[1] // 2, y - a.shape[0] + 1)
    a = b.a[:, 16 : 16 + w]
    if doc:
        b2 = Nha(12, h, m)
        b2.a[:] = 0
        for i, y in enumerate(range(6, h + 1, 5)):
            q = tang(10, 7, 60 + i, "_", 0.3 if i == 1 and m != 3 else 0, 3)
            b2.dan(q, 0, y - 6)
        a = b2.a
    if m == 3:
        z = a[..., 3] > 0
        t = z & ~np.vstack([np.zeros((3, a.shape[1]), bool), z[:-3]])
        a = a.copy()
        a[t, :3] = C("#ffffff")
    return a


do_("rao_da")(lambda m: _rao_da(m))
do_("coc_rao_da")(lambda m: _rao_da(m, doc=True))
ONG = ("#e8b080", "#c88450", "#8c5438")
do_("rao_ong")(lambda m: _rao_da(m, ONG))
do_("coc_rao_ong")(lambda m: _rao_da(m, ONG, True))


def _rao_gach(m, doc=False):
    """Low garden wall: bricks, a band of pierced tiles, a coping of roof tiles."""
    b = Nha(12 if doc else 16, 32 if doc else 25, m, 4)
    h, w = b.h, b.w
    if doc:
        b.R(1, 4, 10, h - 4, INK1)
        phu(b, b.o(2, 5, 8, h - 6), "voi", 0, 0, h, "vang")
        b.R(0, 0, 12, 6, INK1)
        b.R(1, 1, 10, 4, ROOF["do"][1])
        b.R(1, 1, 10, 1, ROOF["do"][0])
        b.R(2, h - 9, 8, 8, "#c87458")
        b.R(2, h - 5, 8, 1, "#94503c")
        return b.a if m != 3 else tang_tuyet(b.a, 2, 1)
    b.R(0, 6, 16, h - 6, "#f4dcb8")
    b.R(0, h - 9, 16, 9, "#d0805c")
    for j in range(3):
        b.R(0, h - 9 + j * 3 + 2, 16, 1, "#94503c")
        b.R((j % 2) * 4 + 1, h - 9 + j * 3, 1, 2, "#94503c")
        b.R((j % 2) * 4 + 9, h - 9 + j * 3, 1, 2, "#94503c")
    b.R(0, h - 1, 16, 1, INK1)
    b.B(3, 8, 10, 8, "#6cb8a8", "#2c6458")  # a pierced tile
    b.R(5, 9, 2, 2, "#1c4840")
    b.R(9, 9, 2, 2, "#1c4840")
    b.R(5, 13, 2, 2, "#1c4840")
    b.R(9, 13, 2, 2, "#1c4840")
    b.R(7, 11, 2, 2, "#a8e8dc")
    lop(b, b.o(0, 1, 16, 5), "do", b.xx * 6 // 5 + 1, b.yy + 1, "ong")
    b.R(0, 0, 16, 1, INK1)
    b.R(0, 6, 16, 1, INK1)
    if m == 3:
        b.R(0, 1, 16, 3, "#ffffff")
        b.R(0, 4, 16, 1, "#c8d8f0")
    return b.a


do_("rao_gach")(lambda m: _rao_gach(m))
do_("coc_rao_gach")(lambda m: _rao_gach(m, True))


@do_("doc_rao_gach")
def _doc_gach(m):
    """The coping of a wall that runs away from us."""
    b = Nha(12, 9, m)
    hi, ba, sh_, dp = ROOF["do"]
    b.R(0, 0, 12, 9, INK1)
    b.R(1, 0, 10, 9, ba)
    b.R(1, 0, 3, 9, hi)
    b.R(8, 0, 3, 9, sh_)
    b.R(5, 0, 2, 9, bac(hi, 0.4))
    for y in (2, 6):
        b.R(1, y, 10, 1, dp)
    if m == 3:
        b.R(1, 0, 10, 9, "#ffffff")
        b.R(9, 0, 2, 9, "#c8d8f0")
    return b.a


def _rao_luoi(m, doc=False):
    """Driftwood posts, a net slung between them, floats."""
    if doc:
        b = Nha(8, 26, m)
        b.B(1, 6, 6, 20, "#c8b8a0", "#5c4c48")
        b.R(2, 7, 1, 18, "#ece0cc")
        b.R(3, 0, 1, 8, "#d8c8a0")
        return b.a
    b = Nha(16, 21, m)
    for x in range(16):
        y = 5 + int(3 * math.sin(x / 15 * math.pi))
        for y2 in range(y, 18):
            if (x + y2) % 4 == 0 or (x - y2) % 4 == 0:
                b.R(x, y2, 1, 1, "#e8dcb8")
        b.R(x, y - 1, 1, 1, "#a88c5c")
    for x, c in ((6, "#ff8c4c"), (11, "#5cb0d0")):
        b.B(x, 5, 4, 4, c, bac(c, -0.45))
    b.B(0, 1, 5, 20, "#c8b8a0", "#5c4c48")
    b.R(1, 2, 1, 18, "#ece0cc")
    return b.a


do_("rao_luoi")(lambda m: _rao_luoi(m))
do_("coc_rao_luoi")(lambda m: _rao_luoi(m, True))


# ================================================================== gates: the way through is in the middle
@do_("cong_tre")
def _cong_tre(m):
    b = Nha(60, 58, m)
    G = 58
    c = ("#ecdc8c", "#c8b45c", "#94803c", "#54482c")
    for x in (3, 9, 45, 51):
        b.R(x, G - 46, 6, 46, c[3])
        b.R(x + 1, G - 45, 4, 45, c[1])
        b.R(x + 1, G - 45, 1, 45, c[0])
        b.R(x + 4, G - 45, 1, 45, c[2])
        for y in (G - 34, G - 18):
            b.R(x + 1, y, 4, 1, c[2])
            b.R(x + 1, y + 1, 4, 1, "#fff4bc")
    for y in (G - 50, G - 43):
        b.R(0, y, 60, 5, c[3])
        b.R(1, y + 1, 58, 3, c[1])
        b.R(1, y + 1, 58, 1, c[0])
    lop(b, b.da_giac((6, G - 57), (53, G - 57), (59, G - 48), (0, G - 48)), "rom", b.xx, b.yy + 4, "rom")
    b.muc(b.mai)
    for x in (8, 48):
        b.R(x, G - 43, 4, 6, "#8c5838")
    if m == 3:
        b.tuyet()
    return b.a


@do_("cong_hoa")
def _cong_hoa(m):
    """An arch of bougainvillea."""
    b = Nha(64, 62, m)
    G = 62
    for x in (6, 53):
        b.B(x, G - 40, 5, 40, "#f0e4d4", "#7c6c70")
    pts = [(8, G - 12), (7, G - 32), (13, G - 48), (32, G - 55), (50, G - 48), (57, G - 32), (56, G - 12)]
    leo(b, pts, [("#f06cb0", "#ff9ccc", "#ffc4e0"), ("#ec4c9c", "#ff84c0"), ("#f0843c", "#f06cb0"), ()][m], 7, "xanh", 1.3, 5)
    if m == 3:
        return tang_tuyet(b.a, 3, 2)
    return b.a


@do_("cong_gach")
def _cong_gach(m):
    b = Nha(68, 64, m, 9)
    G = 64
    for x in (2, 52):
        b.R(x, G - 42, 14, 42, INK1)
        phu(b, b.o(x + 1, G - 41, 12, 40), "voi", x, G - 41, 40, "vang")
        phu(b, b.o(x + 1, G - 12, 12, 11), "gach", x, 0, 20, "gach")
        b.B(x + 3, G - 34, 8, 16, "#c8463c", "#ffd24d")
    b.B(14, G - 42, 40, 8, "#d0805c", INK1)
    b.B(24, G - 41, 20, 6, "#5a1c24", "#ffd24d")
    mai_truoc(b, 0, 68, G - 57, G - 40, "do", "ong", 9, True, False)
    if m == 3:
        b.tuyet()
    return b.a


@do_("cong_go")
def _cong_go(m):
    b = Nha(56, 50, m)
    G = 50
    for x in (3, 46):
        cot(b, x, G - 42, 42, "#b8703c", 7)
    b.B(0, G - 47, 56, 8, GO[1])
    b.R(1, G - 46, 54, 2, GO[0])
    b.R(28, G - 39, 1, 3, "#5a4048")
    b.B(18, G - 37, 21, 9, GO[0], "#5a352c")
    b.R(21, G - 34, 15, 1, "#8c5838")
    b.R(23, G - 32, 10, 1, "#8c5838")
    if m == 3:
        b.R(1, G - 48, 54, 2, "#ffffff")
    return b.a


# ================================================================== beds of flowers
def _bong(b, x, y, kieu, c, c2="#ffe27a"):
    """One plant with its foot at x,y."""
    l, d = "#5cb04c", "#2c7440"
    if kieu == "cuc":  # daisies
        b.R(x, y - 6, 1, 6, d)
        b.R(x - 2, y - 3, 2, 1, l)
        b.R(x + 1, y - 2, 2, 1, l)
        b.R(x - 1, y - 10, 3, 5, c)
        b.R(x - 2, y - 9, 5, 3, c)
        b.R(x - 1, y - 6, 3, 1, bac(c, -0.25))
        b.R(x, y - 8, 1, 1, c2)
    if kieu == "tulip":
        b.R(x, y - 7, 1, 7, d)
        b.R(x - 2, y - 5, 1, 4, l)
        b.R(x + 2, y - 5, 1, 4, l)
        b.R(x - 1, y - 2, 3, 2, l)
        b.R(x - 2, y - 11, 5, 4, c)
        b.R(x - 1, y - 7, 3, 1, bac(c, -0.3))
        b.R(x - 2, y - 12, 1, 1, c)
        b.R(x, y - 12, 1, 1, bac(c, 0.3))
        b.R(x + 2, y - 12, 1, 1, c)
        b.R(x - 1, y - 10, 1, 2, bac(c, 0.45))
    if kieu == "duong":  # sunflower
        b.R(x, y - 13, 1, 13, d)
        b.R(x - 3, y - 6, 3, 2, l)
        b.R(x + 1, y - 9, 3, 2, l)
        q = np.hypot(b.xx - x, b.yy - y + 16)
        b.put(q <= 4.6, "#a86420")
        b.put(q <= 4.0, c)
        b.put(q <= 2.2, "#7c4824")
        b.R(x - 1, y - 17, 1, 1, "#b87c40")
    if kieu == "van_tho":  # marigold pompons
        b.R(x - 2, y - 4, 5, 4, l)
        b.R(x - 2, y - 1, 5, 1, d)
        q = np.hypot(b.xx - x, b.yy - y + 6)
        b.put(q <= 3.0, bac(c, -0.35))
        b.put(q <= 2.3, c)
        b.R(x - 1, y - 8, 2, 1, bac(c, 0.5))
    if kieu == "lavender":
        for dx in (-2, 0, 2):
            b.R(x + dx, y - 5 - abs(dx) // 2, 1, 5, l)
            b.R(x + dx, y - 10 + abs(dx) // 2, 1, 5, c)
            b.R(x + dx + (1 if dx < 2 else -1), y - 9 + abs(dx) // 2, 1, 3, bac(c, -0.2))
    if kieu == "rau":
        q = np.hypot((b.xx - x) * 0.9, b.yy - y + 3)
        b.put(q <= 4.2, d)
        b.put(q <= 3.4, c)
        b.put(q <= 1.6, bac(c, 0.45))
    if kieu == "ca":
        b.R(x, y - 8, 1, 8, "#a87c4c")
        b.R(x - 2, y - 7, 5, 6, l)
        b.R(x - 2, y - 2, 5, 1, d)
        b.R(x - 2, y - 5, 2, 2, c)
        b.R(x + 1, y - 7, 2, 2, c)


def luong(w, h, trong, m, vien_="gach", seed=1):
    """A bed w by h pixels, edged with slanting bricks or stones; trong = rows of (kind, colours)."""
    H = h + 14
    b = Nha(w, H, m, seed)
    y0 = 14
    b.R(0, y0, w, h, INK1)
    phu_dat = b.o(1, y0 + 1, w - 2, h - 2)
    b.put(phu_dat, "#8c5638" if m != 3 else "#f0f4fc")
    b.put(phu_dat & ((b.xx * 3 + b.yy * 5) % 11 < 3), "#a86c48" if m != 3 else "#ffffff")
    r = rng(seed + 3)
    n = len(trong)
    if m != 3:
        for j, (kieu, cs) in enumerate(trong):
            y = y0 + 7 + (j + 0.55) * (h - 9) / n
            step = 7 if kieu != "duong" else 9
            for i, x in enumerate(range(6 + (j % 2) * 3, w - 4, step)):
                _bong(b, x + int(r.integers(0, 2)), int(y) + int(r.integers(0, 2)), kieu, cs[(i + j) % len(cs)])
    c = dict(gach=("#e89878", "#cc7456", "#8c4838"), da=("#ecebe4", "#bcb8b4", "#787480"), go=(GO[0], GO[1], GO[3]))[vien_]
    if vien_ == "gach":  # bricks on their corners
        for x in range(0, w, 5):
            for y in (y0 + h - 5,):
                b.R(x, y, 5, 5, c[2])
                b.R(x + 1, y, 3, 4, c[1])
                b.R(x + 1, y, 2, 1, c[0])
                b.R(x + 2, y - 1, 1, 1, c[1])
        for x in range(0, w, 5):
            b.R(x, y0 - 1, 4, 3, c[2])
            b.R(x, y0 - 1, 3, 2, c[1])
        for y in range(y0 + 1, y0 + h - 5, 5):
            for x in (0, w - 4):
                b.R(x, y, 4, 5, c[2])
                b.R(x, y, 3, 4, c[1])
                b.R(x, y, 2, 1, c[0])
    else:
        for x in range(0, w, 7):
            b.B(x, y0 + h - 5, 8 if x + 8 <= w else w - x, 5, c[1], c[2])
            b.R(x + 1, y0 + h - 4, 4, 1, c[0])
            b.B(x, y0 - 1, 8 if x + 8 <= w else w - x, 4, c[1], c[2])
        for y in range(y0 + 2, y0 + h - 5, 6):
            for x in (0, w - 5):
                b.B(x, y, 5, 7, c[1], c[2])
                b.R(x + 1, y + 1, 2, 1, c[0])
    if m == 3:  # winter: camellias only
        for i, x in enumerate(range(9, w - 6, 12)):
            q = np.hypot(b.xx - x, (b.yy - y0 - h / 2 + 2)) <= 5
            b.put(q, "#3c8048")
            b.muc(q, "#1c4830")
            b.R(x - 2, y0 + h // 2 - 5, 3, 3, "#f04858")
            b.R(x + 1, y0 + h // 2 - 2, 2, 2, "#ffffff")
    return b.a


HOA4 = dict(  # what stands in a bed through the year
    hong=[(("tulip", ("#ff7ca4", "#ffb4cc")), ("cuc", ("#ffffff", "#ffc4d8"))), (("cuc", ("#ff6a7c", "#ffffff")), ("van_tho", ("#ff8cac",))), (("van_tho", ("#f0784c", "#e84c5c")), ("cuc", ("#ffd0a0",)))],
    vang=[(("tulip", ("#ffd24d", "#fff0a0")), ("van_tho", ("#ffb83c",))), (("duong", ("#ffd24d",)), ("van_tho", ("#ff9c34", "#ffd24d"))), (("cuc", ("#ffc83c", "#ffe48c")), ("van_tho", ("#f08c30",)))],
    tim=[(("lavender", ("#a47ce0",)), ("cuc", ("#d8b8ff", "#ffffff"))), (("lavender", ("#8c64d0",)), ("cuc", ("#b48cf0",))), (("cuc", ("#c8a0e0", "#a47cc8")), ("lavender", ("#a47cc8",)))],
    lam=[(("cuc", ("#8cb4f8", "#ffffff")), ("tulip", ("#6c94f0",))), (("cuc", ("#6c94f0", "#a8c8ff")), ("lavender", ("#6c8ce0",))), (("cuc", ("#8ca4d8", "#ffffff")), ("cuc", ("#a8b8e0",)))],
    tron=[(("tulip", ("#ff6a54", "#ffd24d", "#ff9cc4")), ("cuc", ("#ffffff", "#a8c8ff", "#ffd24d"))), (("cuc", ("#ff6a54", "#ffd24d", "#ffffff")), ("van_tho", ("#ff9c34", "#ff6a7c"))), (("van_tho", ("#f0783c", "#ffc83c", "#c84c4c")), ("cuc", ("#ffd24d", "#f0a0b8")))],
    rau=[(("rau", ("#9cd860", "#7cc050")), ("rau", ("#c4e88c", "#9cd860"))), (("ca", ("#f0503c", "#ff8c5c")), ("rau", ("#7cc050",))), (("rau", ("#b8c860", "#8cb050")), ("ca", ("#8c4ca0", "#a868bc")))],
    thuoc=[(("lavender", ("#8cc85c",)), ("cuc", ("#fff8d0",))), (("lavender", ("#74b450",)), ("van_tho", ("#ffd24d",))), (("lavender", ("#a4a850",)), ("cuc", ("#fff0c0",)))],
)
for k_, v3 in HOA4.items():
    for (w_, h_, ten_) in ((48, 24, ""), (80, 26, "_dai"), (32, 22, "_nho")):
        MO[f"luong_{k_}{ten_}"] = lambda m, k=k_, w=w_, h=h_: luong(w, h, HOA4[k][min(m, 2)], m, "da" if k in ("lam", "thuoc", "tim") else "gach", w + h)


@do_("bon_tron")
def _bon_tron(m):
    """A round bed with a clipped tree in the middle."""
    b = Nha(64, 62, m, 3)
    G = 62
    e = ((b.xx - 31.5) / 31) ** 2 + ((b.yy - G + 17) / 16) ** 2
    e2 = ((b.xx - 31.5) / 27) ** 2 + ((b.yy - G + 19) / 13) ** 2
    b.put(e <= 1, INK1)
    b.put(e <= 0.93, "#cdc0bc")
    b.put((e <= 0.93) & (((np.arctan2(b.yy - G + 17, b.xx - 31.5) * 9 / math.pi) % 1) < 0.1), "#a08f94")
    b.put((e <= 0.93) & (b.yy < G - 14), "#f4ece2")
    b.put(e2 <= 1, "#8c5638" if m != 3 else "#f4f8ff")
    cs = [("#ff7ca4", "#ffffff", "#ffd24d"), ("#ff6a54", "#ffd24d", "#ffffff"), ("#f0783c", "#ffc83c", "#c84c4c"), ()][m]
    if cs:
        for i in range(17):
            an = i / 17 * 2 * math.pi
            _bong(b, int(31.5 + 22 * math.cos(an)), int(G - 16 + 9 * math.sin(an)), "cuc" if i % 2 else "van_tho", cs[i % 3])
    t = bui_tron("dam", m if m != 3 else 3, 6, 28, 36)
    b.dan(t, 18, G - 55)
    return b.a


@do_("gian_hoa")
def _gian_hoa(m):
    """A pergola one can sit under."""
    b = Nha(76, 60, m, 4)
    G = 60
    for x in (5, 66):
        cot(b, x, G - 46, 46, "#f0e4d4", 6)
    b.R(11, G - 44, 55, 10, "#00000000"[:7]) if False else None
    for y in (G - 50,):
        b.B(0, y, 76, 6, "#f0e4d4", "#7c6c70")
    q = b.o(3, G - 60, 70, 20) & (noise(b.h, b.w, 9, 4, 2) + (0.5 - np.abs(b.yy - G + 51) / 22) > 0.55)
    tan(b, q, "xanh", [("#d8a0f0", "#f4dcff", "#b47ce0"), ("#c88cec", "#f0d0ff"), ("#d0a0d8",), ()][m], 1.1, 6)
    if m in (0, 1):
        for x in range(9, 70, 8):  # wisteria
            n = 5 + (x * 7) % 5
            for j in range(n):
                w_ = max(1, 4 - j * 4 // n)
                b.R(x - w_ // 2, G - 42 + j * 2, w_, 2, ("#c890f0", "#a86cdc")[j % 2])
    return tang_tuyet(b.a, 3, 2) if m == 3 else b.a


@do_("gian_bau")
def _gian_bau(m):
    """A bamboo trellis with gourds hanging through."""
    b = Nha(72, 56, m, 5)
    G = 56
    for x in (4, 34, 64):
        b.R(x, G - 40, 5, 40, "#54482c")
        b.R(x + 1, G - 39, 3, 39, "#c8b45c")
        b.R(x + 1, G - 39, 1, 39, "#ecdc8c")
    q = b.o(1, G - 53, 70, 18) & (noise(b.h, b.w, 8, 9, 2) > 0.18)
    tan(b, q, "xanh" if m != 1 else "dam", [("#ffffff",), ("#ffe04c", "#ffffff"), ("#ffe04c",), ()][m], 0.7, 7)
    if m in (1, 2):
        for x, n in ((14, 15), (26, 11), (45, 14), (56, 10)):
            c = "#a4d468" if m == 1 else "#d8c060"
            b.R(x + 2, G - 36, 1, 3, "#4c7c3c")
            z = ((np.hypot(b.xx - x - 2.5, b.yy - G + 36 - n + 4) <= 4) | (np.hypot((b.xx - x - 2.5) * 1.5, b.yy - G + 36 - 5) <= 4)) | b.o(x + 1, G - 33, 4, max(1, n - 6))
            b.muc(z, "#3c5c2c")
            b.put(z, c)
            b.put(z & (b.xx < x + 2), bac(c, 0.45))
    return tang_tuyet(b.a, 2, 2) if m == 3 else b.a


# ================================================================== things that stand about
def _chau(m, i):
    """Glazed pots, four sorts."""
    b = Nha(20, 26, m, i)
    c = ("#5c9cc0", "#c87850", "#58ac84", "#f0e4d4")[i]
    b.B(4, 14, 12, 11, c, bac(c, -0.55))
    b.R(5, 15, 2, 9, bac(c, 0.5))
    b.R(13, 15, 2, 9, bac(c, -0.25))
    b.B(3, 12, 14, 4, bac(c, 0.15), bac(c, -0.55))
    b.R(4, 13, 12, 1, bac(c, 0.6))
    cs = [("#ff7ca4", "#ffffff"), ("#ffd24d", "#ff8c4c"), ("#ffffff", "#d8b8ff"), ("#ff6a54", "#ffd24d")][i]
    if m == 3 and i != 3:
        b.R(4, 11, 12, 2, "#ffffff")
        return b.a
    t = bui_tron("xanh" if i % 2 else "dam", m if m != 3 else 0, i + 2, 16, 14, cs, 1.6)
    b.dan(t, 2, 0)
    return b.a


for i_ in range(4):
    MO[f"chau{i_}"] = lambda m, i=i_: _chau(m, i)
MO["chau"] = MO["chau1"]


@do_("chum_nuoc")
def _chum_nuoc(m):
    b = Nha(26, 26, m)
    e = ((b.xx - 12.5) / 11.5) ** 2 + ((b.yy - 15) / 10.5) ** 2 <= 1
    b.put(nb(e) | e, "#5a2c2c")
    b.put(e, "#b06840")
    b.put(e & (b.xx < 8), "#d89468")
    b.put(e & (b.xx > 18), "#80442f")
    o_ = ((b.xx - 12.5) / 9.5) ** 2 + ((b.yy - 7) / 4) ** 2 <= 1
    b.put(nb(o_) | o_, "#5a2c2c")
    b.put(o_, "#d89468")
    o_ = ((b.xx - 12.5) / 8) ** 2 + ((b.yy - 7) / 3) ** 2 <= 1
    b.put(o_, "#3c88b0" if m != 3 else "#d8ecfa")
    b.put(o_ & (b.yy > 7), "#6cc8e4" if m != 3 else "#f4fbff")
    if m != 3:
        b.R(9, 6, 4, 2, "#5cb04c")
        b.R(14, 5, 3, 3, "#ffb4cc")
        b.R(15, 4, 1, 1, "#ffffff")
    b.R(18, 0, 2, 8, GO[1])
    b.R(17, 14, 5, 1, "#80442f")
    return b.a


@do_("ban_tra")
def _ban_tra(m):
    """A stone table with a teapot, two drums to sit on."""
    b = Nha(56, 32, m)
    for x in (1, 43):
        b.B(x, 18, 12, 13, "#d4ccc8", "#5c5064")
        b.R(x + 1, 19, 10, 3, "#f4eee8")
        b.R(x + 1, 27, 10, 1, "#a89ca4")
    b.B(24, 16, 8, 14, "#b8acb0", "#5c5064")
    b.B(20, 28, 16, 4, "#d4ccc8", "#5c5064")
    e = ((b.xx - 27.5) / 16) ** 2 + ((b.yy - 13) / 7) ** 2
    b.put(e <= 1.18, "#5c5064")
    b.put(e <= 1, "#e8e0da")
    b.put((e <= 1) & (b.yy > 16), "#b8acb0")
    b.put((e <= 0.7) & ((b.xx * 2 + b.yy) % 13 == 0), "#ccc2be")
    b.B(23, 5, 9, 7, "#5c9cc0", "#2c4c68")
    b.R(24, 6, 2, 2, "#a8dcf0")
    b.R(26, 3, 3, 2, "#2c4c68")
    b.R(32, 7, 2, 2, "#2c4c68")
    for x in (17, 35):
        b.B(x, 10, 4, 4, "#ffffff", "#2c4c68")
    if m == 3:
        return tang_tuyet(b.a, 1, 2)
    return b.a


@do_("day_phoi")
def _day_phoi(m):
    """Washing on a line."""
    b = Nha(76, 44, m, 6)
    G = 44
    for x in (2, 70):
        b.B(x, 2, 4, 42, GO[1], "#6b3a2c")
        b.R(x + 1, 3, 1, 40, GO[0])
    for x in range(5, 71):
        b.R(x, 7 + int(3 * math.sin((x - 4) / 67 * math.pi)), 1, 1, "#f4ecd8")
    for x, w, h, c, k in ((9, 14, 17, "#5cb0d0", 0), (26, 12, 14, "#fff4e4", 1), (41, 10, 20, "#ee88a4", 0), (54, 14, 15, "#ffd24d", 1)):
        y = 8 + int(3 * math.sin((x + w / 2 - 4) / 67 * math.pi))
        q = b.o(x, y, w, h)
        if k == 0 and w > 12:  # a shirt
            q = b.o(x + 2, y, w - 4, h) | b.o(x - 1, y, w + 2, 6)
        b.muc(q, bac(c, -0.55))
        b.put(q, c)
        b.put(q & ((b.xx - x) % 5 == 4), bac(c, -0.16))
        b.put(q & (b.yy == y), bac(c, 0.4))
        b.put(q & (b.yy >= y + h - 3) & (b.yy < y + h - 2), bac(c, 0.6 if k else -0.2))
        b.R(x + 1, y - 1, 2, 3, "#c98a50")
        b.R(x + w - 3, y - 1, 2, 3, "#c98a50")
    return b.a


@do_("cot_den")
def _cot_den(m):
    """Village lamp: a carved post, a bracket, a paper lantern. The light sits at (6, 8), where the game expects it."""
    b = Nha(20, 46, m)
    b.B(12, 6, 5, 38, GO[2], "#4c2c28")
    b.R(13, 7, 1, 36, GO[0])
    b.B(10, 40, 9, 6, "#c0b4b0", "#5c5064")
    b.R(11, 41, 7, 1, "#ece4de")
    b.R(3, 2, 14, 3, "#4c2c28")
    b.R(4, 3, 12, 1, GO[1])
    b.R(13, 0, 3, 3, "#4c2c28")
    b.R(6, 4, 1, 2, "#4c2c28")
    b.B(2, 6, 10, 11, "#ff6c50", "#8a2430")
    b.R(4, 7, 2, 9, "#ffb478")
    b.R(6, 7, 2, 9, "#ffe08c")
    b.R(9, 7, 2, 9, "#d8403c")
    b.R(3, 5, 8, 2, "#ffd24d")
    b.R(3, 16, 8, 2, "#ffd24d")
    b.R(6, 18, 1, 4, "#ffd24d")
    if m == 3:
        b.R(3, 1, 14, 2, "#ffffff")
        b.R(3, 4, 8, 2, "#ffffff")
    return b.a


@do_("ghe_dai")
def _ghe_dai(m):
    b = Nha(34, 20, m)
    b.B(1, 1, 32, 6, GO[1], "#4c2c28")
    b.R(2, 2, 30, 1, GO[0])
    b.R(2, 4, 30, 1, GO[2])
    b.B(0, 9, 34, 5, GO[1], "#4c2c28")
    b.R(1, 10, 32, 2, GO[0])
    for x in (3, 27):
        b.B(x, 7, 4, 3, GO[2], "#4c2c28")
        b.B(x, 13, 4, 7, "#8c8494", "#3c3444")
    if m == 3:
        b.R(1, 1, 32, 2, "#ffffff")
        b.R(1, 9, 32, 2, "#ffffff")
    return b.a


@do_("bang_tin")
def _bang_tin(m):
    """Notice board under its own little roof."""
    b = Nha(54, 52, m, 8)
    G = 52
    for x in (8, 41):
        b.B(x, G - 40, 5, 40, GO[1], "#4c2c28")
        b.R(x + 1, G - 39, 1, 38, GO[0])
    b.B(5, G - 36, 44, 25, GO[2], "#4c2c28")
    b.R(7, G - 34, 40, 21, "#e8d0a0")
    for x, y, w, h, c in ((9, -32, 11, 9, "#fffaf0"), (22, -33, 9, 12, "#ffe8a8"), (33, -31, 12, 8, "#fffaf0"), (11, -21, 12, 7, "#d8f0f8"), (27, -19, 9, 5, "#ffd8d0"), (37, -21, 8, 7, "#fffaf0")):
        b.R(x, G + y, w, h, bac(c, -0.3))
        b.R(x, G + y, w - 1, h - 1, c)
        for j in range(2, h - 2, 2):
            b.R(x + 2, G + y + j, w - 5, 1, "#a8948c")
        b.R(x + w // 2 - 1, G + y, 2, 2, "#e0463c")
    mai_truoc(b, 0, 54, G - 50, G - 36, "do", "vay", 7, True, False)
    if m == 3:
        b.tuyet()
    return b.a


@do_("bien_duong")
def _bien_duong(m):
    b = Nha(28, 32, m)
    b.B(12, 4, 5, 28, GO[1], "#4c2c28")
    b.R(13, 5, 1, 26, GO[0])
    p = b.da_giac((2, 6), (21, 6), (26, 11), (21, 16), (2, 16))
    b.muc(p, "#4c2c28")
    b.put(p, GO[0])
    b.put(p & (b.yy > 14), GO[1])
    b.R(5, 9, 12, 1, "#8c5838")
    b.R(5, 12, 9, 1, "#8c5838")
    if m == 3:
        b.R(2, 5, 20, 2, "#ffffff")
    else:
        b.R(9, 29, 2, 3, MUA_CO[m][0])
        b.R(18, 28, 2, 4, MUA_CO[m][0])
    return b.a


@do_("mieu")
def _mieu(m):
    """A wayside shrine with a bowl of incense."""
    b = Nha(44, 54, m, 3)
    G = 54
    b.B(6, G - 12, 32, 12, "#c0b4b0", "#5c5064")
    b.R(7, G - 11, 30, 2, "#ece4de")
    b.B(9, G - 33, 26, 22, "#f8d8b0", "#7c3c34")
    b.B(14, G - 29, 16, 17, "#5a1c24", "#d0503f")
    b.R(18, G - 24, 8, 8, "#ffd24d")
    b.R(20, G - 22, 4, 5, "#c8463c")
    b.R(16, G - 15, 12, 3, "#c98a50")
    for x in (19, 22, 25):
        b.R(x, G - 19, 1, 4, "#ffb050")
    mai_truoc(b, 2, 42, G - 46, G - 31, "cam", "vay", 9)
    if m == 3:
        b.tuyet()
    return b.a


@do_("xe_hoa")
def _xe_hoa(m):
    """An old barrow, now full of flowers."""
    b = Nha(46, 32, m, 3)
    q = b.da_giac((8, 13), (38, 13), (34, 24), (12, 24))
    b.muc(q, "#4c2c28")
    b.put(q, GO[1])
    b.put(q & (b.yy < 16), GO[0])
    b.put(q & ((b.yy - 13) % 5 == 4), GO[2])
    b.R(36, 12, 10, 3, "#4c2c28")
    b.R(36, 13, 9, 1, GO[1])
    r = np.hypot(b.xx - 11, b.yy - 25)
    b.put(r <= 6.4, "#4c2c28")
    b.put(r <= 5.2, GO[1])
    b.put(r <= 3.4, "#6b4a3c")
    b.put((r <= 5.2) & ((b.xx == 11) | (b.yy == 25)), GO[0])
    b.B(31, 23, 3, 8, GO[2], "#4c2c28")
    if m == 3:
        b.R(9, 11, 28, 3, "#ffffff")
        return b.a
    t = b.o(9, 5, 28, 10) & (noise(b.h, b.w, 6, 5, 1) > 0.2)
    tan(b, t, "xanh", [("#ff7ca4", "#ffffff", "#ffd24d"), ("#ff6a54", "#ffd24d", "#b48cf0"), ("#f0783c", "#ffc83c"), ()][m], 1.8, 7)
    return b.a


@do_("xe_dap")
def _xe_dap(m):
    b = Nha(44, 32, m)
    for x in (9, 33):
        r = np.hypot(b.xx - x, b.yy - 22)
        b.put((r <= 8.6) & (r > 6.2), "#3c3444")
        b.put((r <= 6.2) & (r > 5.2), "#a8a4b4")
        b.put((r <= 5.4) & (((b.xx - x) == 0) | (b.yy == 22)), "#c8c4d0")

    def l(x0, y0, x1, y1, c):
        for t in np.linspace(0, 1, 40):
            b.R(int(x0 + (x1 - x0) * t), int(y0 + (y1 - y0) * t), 2, 2, c)

    for q in ((9, 21, 16, 9), (16, 11, 28, 12), (9, 21, 21, 22), (21, 22, 17, 11), (21, 22, 29, 11), (33, 22, 29, 8)):
        l(*q, "#4c94c0")
    b.R(13, 7, 7, 2, "#5c3428")
    b.R(26, 6, 7, 2, "#3c3444")
    b.B(31, 9, 10, 8, "#d8b070", "#6b4a2c")
    b.R(32, 12, 8, 1, "#a87c3c")
    if m != 3:
        b.R(33, 6, 3, 3, "#ff7ca4")
        b.R(37, 6, 3, 3, "#ffd24d")
    return b.a


@do_("to_chim")
def _to_chim(m):
    """A dovecote on a pole."""
    b = Nha(40, 72, m, 5)
    G = 72
    b.B(17, G - 44, 6, 44, "#f4ece4", "#7c6c70")
    b.R(18, G - 43, 1, 42, "#ffffff")
    b.B(6, G - 60, 28, 20, "#fff8ee", "#7c6c70")
    for x in (10, 18, 26):
        q = np.hypot(b.xx - x - 2, b.yy - G + 51) <= 3
        b.put(q, "#4c3444")
    b.B(4, G - 44, 32, 4, "#c98a50")
    mai_truoc(b, 1, 39, G - 71, G - 56, "luc", "vay", 11, noc=False)
    b.R(9, G - 47, 5, 3, "#ffffff")
    b.R(13, G - 49, 3, 3, "#ffffff")
    b.R(16, G - 48, 1, 1, "#f0a040")
    if m == 3:
        b.tuyet()
    return b.a


@do_("coi_da")
def _coi_da(m):
    b = Nha(28, 26, m)
    e = ((b.xx - 13) / 12) ** 2 + ((b.yy - 17) / 9) ** 2 <= 1
    b.put(nb(e) | e, "#4c4450")
    b.put(e, "#b4acb0")
    b.put(e & (b.xx < 9), "#dcd6d4")
    b.put(e & (b.xx > 19), "#8c8490")
    o_ = ((b.xx - 13) / 9) ** 2 + ((b.yy - 12) / 4) ** 2 <= 1
    b.put(o_, "#6c6474")
    b.put(o_ & (b.yy > 11), "#fff0c8")
    b.R(15, 0, 3, 13, "#4c2c28")
    b.R(16, 0, 1, 13, GO[0])
    return b.a


@do_("gio_qua")
def _gio_qua(m):
    b = Nha(40, 20, m)
    for x, c in ((1, ("#ff8a3c", "#ffb03c")), (21, ("#e84c5c", "#ff7c7c"))):
        b.B(x, 8, 17, 12, "#d8a458", "#6b4a2c")
        for i in range(x + 1, x + 16, 3):
            b.R(i, 10, 1, 9, "#b07c3c")
        b.R(x + 1, 13, 15, 1, "#f0c880")
        for i in range(4):
            b.B(x + 1 + i * 4, 5 - i % 2, 5, 5, c[i % 2], bac(c[i % 2], -0.45))
            b.R(x + 2 + i * 4, 6 - i % 2, 1, 1, "#ffffff")
    return b.a


@do_("cui")
def _cui(m):
    b = Nha(34, 24, m)
    for j, n in enumerate((4, 3, 2)):
        for i in range(n):
            x, y = 1 + i * 8 + j * 4, 16 - j * 7
            q = np.hypot(b.xx - x - 3.5, b.yy - y - 3.5)
            b.put(q <= 4.7, "#4c2c28")
            b.put(q <= 3.8, "#eab67c")
            b.put((q <= 2.6) & (q > 1.7), "#c08a54")
            b.put(q <= 0.8, "#a06c40")
    if m == 3:
        return tang_tuyet(b.a, 1, 1)
    return b.a


@do_("bon_da")
def _bon_da(m):
    """Bamboo spout trickling into a stone basin."""
    b = Nha(44, 36, m, 2)
    b.dan(tang(34, 20, 9, "xam", 0.4 if m != 3 else 0), 5, 14)
    o_ = ((b.xx - 22) / 12) ** 2 + ((b.yy - 20) / 4.5) ** 2
    b.put(o_ <= 1.2, "#5c5864")
    b.put(o_ <= 1, "#3c88b0")
    b.put((o_ <= 1) & (b.yy > 20), "#7cd0e8")
    b.B(2, 6, 5, 28, "#a4c468", "#38502c")
    b.R(3, 7, 1, 26, "#d4e898")
    for i in range(20):
        b.R(4 + i, 7 + i // 5, 1, 4, ("#38502c", "#a4c468", "#d4e898", "#38502c")[0])
        b.R(4 + i, 8 + i // 5, 1, 2, "#b8d47c")
    b.R(23, 12, 2, 7, "#c8f0fc")
    b.R(21, 19, 6, 1, "#ffffff")
    return b.a


def _nam(c, n):
    def f(m):
        b = Nha(22, 18, m)
        for x, y, r in ((7, 9, 5.4), (15, 12, 4.0), (3, 14, 2.6))[:n]:
            b.B(x - 2, y, 5, 18 - y, "#fff4e4", "#6b4a3c")
            q = (np.hypot(b.xx - x, (b.yy - y) * 1.25) <= r) & (b.yy <= y + 1)
            b.muc(q, "#5a2430")
            b.put(q, c)
            b.put(q & (b.xx + b.yy < x + y - r * 0.7), bac(c, 0.45))
            for dx, dy in ((-2, -2), (2, -3), (3, 0), (0, 0)):
                if abs(dx) < r - 1:
                    b.R(x + dx, y + dy, 1, 1, "#ffffff")
        return tang_tuyet(b.a, 1, 1) if m == 3 else b.a

    return f


do_("nam0")(_nam("#f05848", 3))
do_("nam1")(_nam("#d8a060", 2))


@do_("duong_xi")
def _duong_xi(m):
    """Fern."""
    b = Nha(30, 20, m)
    c = [("#8cd458", "#4ca048", "#245c38"), ("#78c450", "#3c9044", "#1c5034"), ("#d8b450", "#a8803c", "#5c4828"), ("#ffffff", "#c8dce8", "#7c9cb8")][m]
    for ang, n in ((-160, 14), (-130, 15), (-100, 13), (-70, 14), (-40, 15), (-15, 13)):
        for i in range(n):
            t = i / n
            r = math.radians(ang)
            x, y = 14 + math.cos(r) * i, 18 + math.sin(r) * i * 0.95 + 6 * t * t
            k = int(3 * (1 - t)) + 1
            b.R(int(x) - k // 2, int(y), k + 1, 1, c[1] if i % 2 else c[0])
            b.R(int(x), int(y) + 1, 1, 1, c[2])
    return b.a


@do_("than_go")
def _than_go(m):
    """A fallen trunk with moss and toadstools."""
    b = Nha(62, 26, m, 4)
    q = b.da_giac((8, 8), (54, 8), (56, 22), (8, 22))
    b.muc(q, "#4c2c28")
    phu(b, q, "go_ngang", 8, 8, 14, ("#c89468", "#9c6844", "#6c4430"))
    e = ((b.xx - 8) / 6.0) ** 2 + ((b.yy - 15) / 7.6) ** 2
    b.put(e <= 1.2, "#4c2c28")
    b.put(e <= 1, "#f0c890")
    b.put((e < 0.6) & (e > 0.36), "#c89060")
    b.put(e < 0.12, "#c89060")
    if m != 3:
        z = q & (b.yy < 14) & (noise(b.h, b.w, 9, 6, 2) > 0.45)
        b.put(z, "#7ab04c")
        b.put(z & (b.yy < 11), "#a0d060")
        for x in (30, 38):
            b.R(x, 3, 8, 3, "#f05848")
            b.R(x + 1, 2, 5, 1, "#ff9484")
            b.R(x + 2, 6, 3, 3, "#fff4e4")
    return tang_tuyet(b.a, 2, 1) if m == 3 else b.a


@do_("du_bien")
def _du_bien(m):
    """Beach umbrella over a mat."""
    b = Nha(56, 54, m)
    b.B(4, 42, 40, 11, "#5cb0d0", "#2c5c7c")
    for x in range(8, 42, 8):
        b.R(x, 43, 4, 9, "#fff4e4")
    b.R(33, 14, 2, 32, "#4c2c28")
    b.R(33, 14, 1, 32, GO[0])
    q = (((b.xx - 33) / 21.0) ** 2 + ((b.yy - 20) / 17.0) ** 2 <= 1) & (b.yy <= 20 - 2 * np.abs(np.sin((b.xx - 12) / 7.0 * math.pi)) + 2)
    b.muc(q)
    k = np.floor((b.xx - 33) / np.maximum(1.2, (np.clip(b.yy, 3, 20) - 2) * 0.42)).astype(int)
    b.put(q, "#ff6c5c")
    b.put(q & (k % 2 == 0), "#fff6ea")
    b.put(q & (b.xx > 46), "#d84c48")
    b.R(32, 1, 3, 3, "#ffd24d")
    return b.a


@do_("lau_dai_cat")
def _lau_dai(m):
    """Somebody's sand castle."""
    b = Nha(34, 26, m)
    for x, y, w in ((2, 12, 9), (12, 6, 10), (23, 12, 9)):
        b.B(x, y, w, 26 - y, "#f0d090", "#a8803c")
        b.R(x + 1, y + 1, 2, 24 - y, "#fff0c0")
        for i in range(x, x + w - 1, 3):
            b.R(i, y - 2, 2, 3, "#a8803c")
            b.R(i, y - 2, 1, 2, "#f0d090")
    b.R(15, 18, 4, 8, "#8c6430")
    b.R(17, 0, 1, 6, "#6b4a2c")
    b.R(18, 0, 5, 3, "#ff6c5c")
    return b.a


@do_("gia_ca")
def _gia_ca(m):
    """A rack of drying fish."""
    b = Nha(50, 36, m)
    for x in (3, 42):
        for i in range(30):
            b.R(x + i // 8, 35 - i, 2, 1, "#6b4a2c")
            b.R(x + 5 - i // 8, 35 - i, 2, 1, GO[1])
    for y in (8, 20):
        b.R(3, y, 44, 2, "#4c2c28")
        b.R(3, y, 44, 1, GO[0])
        for i, x in enumerate(range(8, 44, 7)):
            c = ("#c8dce8", "#f0b8a0", "#a8c4d8")[i % 3]
            b.B(x, y + 2, 4, 8, c, bac(c, -0.5))
            b.R(x + 1, y + 3, 1, 5, bac(c, 0.6))
            b.R(x, y + 9, 4, 2, bac(c, -0.5))
    return b.a


@do_("choi")
def _choi(m):
    """A little open pavilion to sit in."""
    b = Nha(80, 74, m, 7)
    G = 74
    b.B(6, G - 8, 68, 8, "#c8bcb8", "#5c5064")
    b.R(7, G - 7, 66, 2, "#f0e8e2")
    b.R(16, G - 20, 48, 5, "#4c2c28")
    b.R(17, G - 19, 46, 3, GO[1])
    b.R(17, G - 19, 46, 1, GO[0])
    for x in (12, 32, 44, 62):
        b.B(x, G - 40, 5, 34, "#c8604a", "#5a2430")
        b.R(x + 1, G - 39, 1, 32, "#ec9478")
    mai_truoc(b, 0, 80, G - 62, G - 36, "luc", "ong", 22, noc=False)
    b.B(37, G - 72, 7, 12, "#ffd24d", "#8a5a1c")
    if m == 3:
        b.tuyet()
    return b.a


def lap_vuon():
    for n, f in MO.items():
        q = [f(m) for m in range(4)]
        if all(x.shape == q[0].shape and np.array_equal(x, q[0]) for x in q[1:]):
            DO_VUON[n] = q[0]
        else:
            for m in range(4):
                DO_VUON[f"{n}.{m}"] = q[m]


lap_vuon()

if __name__ == "__main__":
    m = int(sys.argv[1]) if len(sys.argv) > 1 else 0
    p = Pix(w=900, h=560)
    co(p, 5)
    x = y = 8
    hh = 0
    for n in MO:
        a = DO_VUON.get(f"{n}.{m}", DO_VUON.get(n))
        if n.startswith("rao"):
            c = DO_VUON.get(f"coc_{n}.{m}", DO_VUON.get(f"coc_{n}"))
            k = 5
            w, h = 16 * k + 24, 50
            if x + w > 890:
                x, y, hh = 8, y + hh + 8, 0
            ch, cw = c.shape[:2]
            for X in (x, x + 16 * k):
                for i in range(4):
                    p.blit(c, X, y + 8 + i * 9)
            for i in range(k):
                p.blit(a, x + 4 + i * 16, y + 26 - a.shape[0] + 6)
                p.blit(a, x + 4 + i * 16, y + 62 - a.shape[0])
            x += w
            hh = max(hh, 66)
            continue
        if n.startswith(("coc_", "doc_")):
            continue
        h, w = a.shape[:2]
        if x + w > 890:
            x, y, hh = 8, y + hh + 8, 0
        p.shade(np.ones((4, max(2, w - 6)), bool), x + 3, y + h - 3, col="#1c3a3c", k=0.3)
        p.blit(a, x, y)
        x += w + 8
        hh = max(hh, h)
    cv2.imwrite("/tmp/vuon.png", cv2.resize(p.a[: y + hh + 8], None, fx=2, fy=2, interpolation=cv2.INTER_NEAREST)[..., ::-1])
