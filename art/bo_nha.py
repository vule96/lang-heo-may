"""The carpenter's tools: roofs of six kinds, walls, doors, windows, porches, everything a house of the village is put together from.
Nha is the board a house is drawn on; it remembers which pixels are roof, so that snow knows where to lie."""

import sys

from canh_vat import *
from nen import *

RAND = np.random.default_rng(77).random(4099)
ROM = ("#ffeeb4", "#eccb70", "#cf9f4c", "#9c7030")  # straw
LA = ("#e8d894", "#c4ac64", "#988048", "#6a5834")  # palm leaves
ROOF.update(rom=ROM, la=LA, da=("#c4c4d0", "#9a9aac", "#747488", "#525266"), go=("#d8a06c", "#b07848", "#885636", "#603a2c"), reu=("#c4d890", "#94ac64", "#6c8450", "#4a5c3c"))
GO = ("#eab67c", "#c98a50", "#a0643a", "#74442c")
GOT = ("#c8885c", "#9c6040", "#744430", "#4c2c26")  # dark wood


def bac(c, k):
    """A step lighter (k > 0) or darker (k < 0)."""
    return tone_k(c, k)


class Nha(Be):
    def __init__(s, w, h, mua=0, seed=1):
        super().__init__(w, h)
        s.mua, s.seed, s.r = mua, seed, rng(seed)
        s.mai, s.lop = np.zeros((h, w), bool), False  # what is roof; whether one is being laid just now
        s.che = np.zeros((h, w), bool)  # roof behind signs, chimneys, gables
        s.yy, s.xx = np.mgrid[0:h, 0:w]

    def tren(s, m):
        """Whatever is put up on a roof afterwards is no roof."""
        if not s.lop:
            s.che |= s.mai & m
            s.mai &= ~m

    def dan(s, q, x, y):
        h, w = q.shape[:2]
        if x < s.w and y < s.h and x + w > 0 and y + h > 0:
            super().dan(q, x, y)
            if s.mua == 3:
                m = np.zeros((s.h + 2 * h, s.w + 2 * w), bool)
                m[y + h : y + 2 * h, x + w : x + 2 * w] = q[..., 3] > 0
                s.tren(m[h : h + s.h, w : w + s.w])

    def put(s, m, c):
        super().put(m, c)
        s.tren(m)

    def R(s, x, y, w, h, c):
        super().R(x, y, w, h, c)
        s.tren(s.o(int(x), int(y), int(w), int(h)))

    def B(s, x, y, w, h, *a, **k):
        super().B(x, y, w, h, *a, **k)
        s.tren(s.o(int(x), int(y), int(w), int(h)))

    def da_giac(s, *pts):
        q = np.zeros((s.h, s.w), np.uint8)
        cv2.fillPoly(q, [np.array(pts, np.int32)], 1)
        return q > 0

    def o(s, x, y, w, h):
        m = np.zeros((s.h, s.w), bool)
        m[max(0, y) : max(0, y + h), max(0, x) : max(0, x + w)] = True
        return m

    def toi(s, m, k=0.3, c="#3a2038"):
        """A shadow over what is there."""
        m = m & (s.a[..., 3] > 0)
        s.a[m, :3] = (s.a[m, :3] * (1 - k) + C(c) * k).astype(np.uint8)

    def sang(s, m, k=0.3):
        m = m & (s.a[..., 3] > 0)
        s.a[m, :3] = (s.a[m, :3] * (1 - k) + C("#fff6dc") * k).astype(np.uint8)

    def muc(s, m, c=INK1):
        s.put(nb(m) & ~m, c)

    def xong(s, cx):
        """Snow in winter, then the finished picture and its door."""
        if s.a[0, :, 3].any() or s.a[:, 0, 3].any() or s.a[:, -1, 3].any():
            print("cut off:", sys._getframe(1).f_code.co_name, *[k for k, v in (("top", s.a[0, :, 3]), ("left", s.a[:, 0, 3]), ("right", s.a[:, -1, 3])) if v.any()])
        if s.mua == 3:
            s.tuyet()
        z = s.a[..., 3] > 0
        xs, y0 = np.nonzero(z.any(0))[0], np.nonzero(z.any(1))[0][0]
        x0, x1 = xs[0], xs[-1] + 1
        return s.a[y0:, x0:x1].copy(), int(cx - x0)

    def tuyet(s):
        k = s.mai & (s.a[..., 3] > 0)
        lum = s.a[..., :3].astype(float) @ np.array([0.3, 0.59, 0.11])
        soft = cv2.blur(lum, (9, 9))
        ton = [C(c) for c in ("#a9bfe4", "#c6d6f2", "#e2ebfb", "#fbfdff")]
        cover = np.zeros_like(k)
        for x in range(s.w):
            ys = np.nonzero(k[:, x])[0]
            if not len(ys):
                continue
            for run in np.split(ys, np.nonzero(np.diff(ys) > 5)[0] + 1):
                n = len(run)
                e = run[0] + n - 4 - 2.4 * math.sin(x * 0.42) - 1.8 * math.sin(x * 0.13 + 1) if n > 9 else run[-1]
                if s.che[min(s.h - 1, run[-1] + 1), x]:
                    e = run[-1] + 3
                for y in run:
                    if y < e:  # the rows of tiles still show under the snow
                        r = lum[y, x] - soft[y, x]
                        t = 0 if y + 1.2 >= e else 1 if y + 2.4 >= e else 1 if r < -26 else 3 if r > 4 or y < run[0] + 3 else 2
                        s.a[y, x, :3] = ton[t]
                        cover[y, x] = True
        s.a[cover & ~nb(~(s.a[..., 3] > 0)) & nb(~cover) & ~sh(cover, 0, 1), :3] = ton[1]
        s.a[sh(cover, 0, 1) & ~k & (s.a[..., 3] > 0), :3] = ton[3]  # a cap on every board and sill
        s.a[cover & nb(~(s.a[..., 3] > 0)), :3] = C("#6f88b8")  # or a white roof is lost before white ground
        a = s.a
        m = a[..., 3] > 0
        top = m & ~np.vstack([np.zeros((1, s.w), bool), m[:-1]])  # and on every ledge under the open sky
        for y, x in zip(*np.nonzero(top & ~k)):
            if y < s.h - 12:
                a[y, x, :3] = C("#ffffff")
                if y + 1 < s.h and m[y + 1, x]:
                    a[y + 1, x, :3] = C("#e4edf9")


def tho_lop(f):
    """Marks the work of a roofer: what he draws stays roof."""

    def g(b, *a, **k):
        old, b.lop = b.lop, True
        try:
            return f(b, *a, **k)
        finally:
            b.lop = old

    return g


# ---------------------------------------------------------------- what roofs are laid with
@tho_lop
def lop(b, m, pal, fx, fy, kieu="ong", toi=0):
    """Cover a mask with roofing. fx runs along the ridge, fy down the slope; toi = one tone darker."""
    hi, ba, sh_, dp = ROOF[pal]
    ul = bac(hi, 0.4)
    T5_ = [C(c) for c in (ul, hi, ba, sh_, dp, bac(dp, -0.45))]
    fx, fy = fx.astype(int), fy.astype(int)
    if kieu == "ong":  # rows of half-round tiles
        cx, ry, cy = fx % 6, fy // 7, fy % 7
        t = np.choose(cx, (4, 2, 1, 1, 2, 3))
        t = t + (cy == 0) - ((cy == 5) & (cx > 0) & (cx < 5))
        t = np.where(cy == 6, np.where((cx > 0) & (cx < 5), 3, 4), t)
        k = RAND[(fx // 6 * 37 + ry * 101) % 4099]
        t = t + (k > 0.90) - ((k < 0.10) & (t > 0))
    elif kieu == "vay":  # fish scales
        ry = fy // 6
        u, v = (fx + (ry % 2) * 4) % 8 - 3.5, fy % 6
        e = v - (5.4 - u * u / 5.2)
        t = np.where(e > 0, 4, np.where(e > -1.1, 3, 2))
        t = np.where((e <= -1.1) & (v == 0), 3, t)
        t = np.where((e <= -1.1) & (v > 0) & (v < 4) & (u < 1) & (u > -3), 1, t)
        k = RAND[((fx + (ry % 2) * 4) // 8 * 53 + ry * 97) % 4099]
        t = t + ((k > 0.86) & (t < 4)) - ((k < 0.12) & (t > 0) & (t < 3))
    elif kieu in ("rom", "la"):  # bundles, each layer over the next
        L = 9 if kieu == "rom" else 8
        ry = fy // L
        j = (RAND[(fx * 7 + ry * 131) % 4099] * 3).astype(int)
        v = fy % L + j
        k = RAND[((fx + (v // 3 if kieu == "la" else 0)) * 3 + ry * 211) % 4099]
        t = np.where(k > 0.66, 1, np.where(k > 0.24, 2, 3))
        t = np.where(v >= L + 1, 5, np.where(v >= L, 4, np.where(v >= L - 2, np.maximum(0, t - 1), t)))
        t = np.where(fy % L == 0, np.maximum(t, 3), t)
    else:  # shingles of slate or wood
        W_ = 9 if kieu == "da" else 7
        ry = fy // 6
        q = fx + (ry % 2) * (W_ // 2) + (RAND[(ry * 17) % 4099] * 4).astype(int)
        u, v = q % W_, fy % 6
        k = RAND[(q // W_ * 71 + ry * 113) % 4099]
        t = np.where(k > 0.7, 3, np.where(k > 0.28, 2, 1))
        t = np.where(v == 0, np.maximum(0, t - 1), t)
        t = np.where((v == 5) | (u == 0), 4, t)
        if kieu == "go":
            t = np.where((v < 5) & (u > 0) & ((q * 5 + ry) % 11 == 0), np.minimum(3, t + 1), t)
    t = np.clip(t + toi, 0, 5)
    for i in range(6):
        z = m & (t == i)
        b.a[z, :3] = T5_[i]
    b.a[m, 3] = 255
    b.mai |= m


@tho_lop
def reu_mai(b, k=0.16):
    """Moss that has settled on old roofs."""
    if b.mua == 3:
        return
    f = noise(b.h, b.w, 11, b.seed + 31, 2)
    m = b.mai & (f > 1 - k) & ((b.xx + b.yy) % 3 > 0)
    b.put(m, "#7c9c4c")
    b.put(m & (f > 1 - k * 0.5), "#9cc05c")


@tho_lop
def dau_ngoi(b, x0, x1, y, pal):
    """The row of round tile ends along the eaves, over a fascia board."""
    hi, ba, sh_, dp = ROOF[pal]
    b.R(x0, y, x1 - x0, 3, INK1)
    for x in range(x0 + 1, x1 - 4, 6):
        b.R(x, y - 1, 5, 3, ba)
        b.R(x + 1, y - 1, 2, 1, hi)
        b.R(x + 1, y + 2, 3, 1, dp)
        b.R(x + 2, y, 1, 1, dp)
    b.R(x0 + 2, y + 3, x1 - x0 - 4, 2, GO[2])
    b.R(x0 + 2, y + 5, x1 - x0 - 4, 1, INK1)


@tho_lop
def mai_truoc(b, x0, x1, y0, y1, pal="do", kieu="ong", loe=12, noc=True, cong=True, toi=0):
    """A roof seen from its long side: ridge at y0, eaves at y1, ends flaring out."""
    x0, x1, y0, y1 = int(x0), int(x1), int(y0), int(y1)
    hi, ba, sh_, dp = ROOF[pal]
    cx = (x0 + x1 - 1) / 2
    t = np.clip((b.yy - y0) / max(1, y1 - y0), 0, 1)
    hw = (x1 - x0) / 2 - loe * (1 - t ** (1.5 if cong else 1))
    m = (np.abs(b.xx - cx) <= hw) & (b.yy >= y0) & (b.yy < y1)
    straw = kieu in ("rom", "la")
    if straw:  # thick soft corners
        m &= ~((b.yy >= y1 - 4) & (np.abs(b.xx - cx) > (x1 - x0) / 2 - (b.yy - y1 + 5)))
    lop(b, m, pal, b.xx - x0, b.yy - y0, kieu, toi)
    b.toi(m & (b.xx - cx > hw - 7), 0.16)
    if not straw:
        for s_ in (-1, 1):  # hips
            e = np.abs((b.xx - cx) * s_ - hw + 1.5) <= 1.6
            b.put(m & e, hi if s_ < 0 else sh_)
            b.put(m & (np.abs((b.xx - cx) * s_ - hw + 3.6) <= 0.6), dp)
    b.muc(m)
    if straw:
        jag = (b.yy >= y1) & (b.yy < y1 + 1 + (RAND[(b.xx * 11) % 4099] * 3).astype(int)) & (np.abs(b.xx - cx) < (x1 - x0) / 2 - 3)
        b.put(jag, dp)
        b.muc(m | jag)
        b.put(m & (b.yy >= y1 - 2) & (RAND[(b.xx * 5 + b.yy) % 4099] > 0.4), sh_)
        if noc:  # the ridge is bound with bamboo
            a, z = x0 + loe - 1, x1 - loe + 1
            q = b.o(a, y0 - 4, z - a, 8)
            lop(b, q, pal, b.yy, (b.xx - a) + 40, kieu, 0)
            b.put(q & (b.yy == y0 - 4), hi)
            b.muc(q)
            for x in range(a + 5, z - 4, 13):
                b.B(x, y0 - 5, 3, 10, GO[1])
            b.R(a, y0 + 4, z - a, 1, dp)
        return m
    dau_ngoi(b, x0 + 1, x1 - 1, y1 - 1, pal)
    if noc:
        a, z = x0 + loe - 1, x1 - loe + 1
        b.B(a, y0 - 5, z - a, 8, ba)
        b.mai |= b.o(a, y0 - 5, z - a, 8)
        b.R(a + 1, y0 - 4, z - a - 2, 1, bac(hi, 0.4))
        b.R(a + 1, y0 - 3, z - a - 2, 1, hi)
        b.R(a + 1, y0 + 1, z - a - 2, 1, dp)
        for x in range(a + 6, z - 4, 9):
            b.R(x, y0 - 4, 1, 6, dp)
        if cong:
            cur = spr("####....\n#ir#....\n#iir#...\n.#irr###\n.#rrrrr#\n..#RRRR#\n...#####", {"#": INK1, "i": hi, "r": ba, "R": dp})
            b.dan(cur, a - 5, y0 - 7)
            b.dan(flip(cur), z - 3, y0 - 7)
    return m


@tho_lop
def mai_hoi(b, x0, x1, ye, ya, sau, pal="do", kieu="ong", go="#c98a50", tuong_=None, tron=True):
    """A roof seen from its gable: the front edge climbs from ye to ya and the slopes run `sau` pixels back."""
    x0, x1 = int(x0), int(x1)
    cx = (x0 + x1 - 1) / 2
    k = (ye - ya) / ((x1 - x0) / 2)
    yf = ya + np.abs(b.xx - cx) * k
    inn = (b.xx >= x0) & (b.xx < x1)
    if tuong_:
        w = inn & (np.abs(b.xx - cx) < (x1 - x0) / 2 - 6) & (b.yy >= yf) & (b.yy < ye + 2)
        tuong_(w)
    m = inn & (b.yy < yf) & (b.yy >= yf - sau)
    d = b.yy - yf + sau
    lop(b, m & (b.xx <= cx), pal, d, np.abs(b.xx - cx) + 2, kieu, 0)
    lop(b, m & (b.xx > cx), pal, d, np.abs(b.xx - cx) + 2, kieu, 1)
    b.muc(m)
    hi, ba, sh_, dp = ROOF[pal]
    r = (np.abs(b.xx - cx) <= 2.6) & (b.yy < ya + 1) & (b.yy >= ya - sau - 2)  # ridge
    b.put(r, ba)
    b.mai |= r
    b.put(r & (b.xx < cx - 1), hi)
    b.put(r & (b.xx > cx + 1), sh_)
    b.put(r & ((b.yy - int(ya)) % 7 == 0), dp)
    b.put(nb(r) & ~r & (b.yy < ya), INK1)
    e = inn & (b.yy >= yf) & (b.yy < yf + 5)  # barge boards
    b.put(e, go)
    b.put(e & (b.yy < yf + 1.2), bac(go, 0.45))
    b.put(e & (b.yy >= yf + 4), bac(go, -0.4))
    b.put(inn & (b.yy >= yf + 5) & (b.yy < yf + 6), INK1)
    b.put(inn & (b.yy >= yf - 1) & (b.yy < yf), INK1)
    b.toi(inn & (b.yy >= yf + 6) & (b.yy < yf + 10) & (b.yy < ye + 2), 0.26)
    if tron:  # a finial where the boards meet
        x = int(cx)
        b.B(x - 3, int(ya) - 1, 8, 8, go)
        b.R(x - 1, int(ya) + 1, 3, 3, bac(go, 0.5))
    return m


# ---------------------------------------------------------------- walls
def phu(b, m, kind, x=0, y=0, h=40, mau=None):
    """Face a mask with a wall. mau = (light, base, shade) or a name of WALL."""
    hi, ba, sh_ = WALL.get(mau or kind, mau if isinstance(mau, tuple) else WALL["vang"])
    xx, yy = b.xx - x, b.yy - y
    f = noise(b.h, b.w, 14, b.seed + 5, 2) + (bay(b.h, b.w) - 0.5) * 0.25
    if kind == "go":  # upright planks
        c = xx // 7
        t = RAND[(c * 31 + 5) % 4099]
        b.put(m, ba)
        b.put(m & (t > 0.6), bac(ba, 0.16))
        b.put(m & (t < 0.25), bac(ba, -0.12))
        b.put(m & ((xx * 3 + (yy // 9) * 5) % 13 == 0) & (yy % 9 < 6), sh_)
        b.put(m & (xx % 7 == 1), hi)
        b.put(m & (xx % 7 == 0), bac(sh_, -0.3))
        b.put(m & (xx % 7 == 4) & ((yy + c * 11) % 23 == 0), bac(sh_, -0.3))
    elif kind == "go_ngang":  # logs or lying boards
        r = yy % 7
        c = yy // 7
        b.put(m, ba)
        b.put(m & (r <= 1), hi)
        b.put(m & (r == 5), sh_)
        b.put(m & (r == 6), bac(sh_, -0.4))
        b.put(m & (r > 1) & (r < 5) & (((xx + c * 17) // 9 + c) % 4 == 0) & (r == 3), sh_)
        b.put(m & (r < 6) & ((xx + c * 29) % 47 == 0), bac(sh_, -0.3))
    elif kind == "phen":  # woven bamboo
        q = ((xx // 4) + (yy // 4)) % 2 == 0
        b.put(m & q, hi)
        b.put(m & ~q, ba)
        b.put(m & q & (yy % 4 == 3), sh_)
        b.put(m & ~q & (xx % 4 == 3), sh_)
        b.put(m & q & (yy % 4 == 1) & (xx % 4 < 3), bac(hi, 0.3))
        b.put(m & (f < 0.2), ba)
    elif kind == "tre":  # poles
        t = RAND[(xx // 5 * 19 + 3) % 4099]
        b.put(m, np.array(ba) if False else ba)
        b.put(m & (xx % 5 == 1), bac(hi, 0.3))
        b.put(m & (xx % 5 == 2), hi)
        b.put(m & (xx % 5 == 0), bac(sh_, -0.35))
        b.put(m & (xx % 5 == 4), sh_)
        n = (yy + (t * 13).astype(int)) % 15
        b.put(m & (n == 0) & (xx % 5 > 0), sh_)
        b.put(m & (n == 1) & (xx % 5 > 0) & (xx % 5 < 4), bac(hi, 0.35))
    elif kind in ("gach", "da_ong"):
        W_, H_ = (9, 4) if kind == "gach" else (13, 8)
        c = yy // H_
        q = xx + (c % 2) * (W_ // 2)
        t = RAND[(q // W_ * 43 + c * 89) % 4099]
        b.put(m, ba)
        b.put(m & (t > 0.62), bac(ba, 0.2))
        b.put(m & (t < 0.24), bac(ba, -0.16))
        b.put(m & (yy % H_ == 0) & (q % W_ > 0), hi)
        b.put(m & ((yy % H_ == H_ - 1) | (q % W_ == 0)), sh_)
        if kind == "da_ong":
            b.put(m & (RAND[(xx * 7 + yy * 61) % 4099] > 0.90) & (yy % H_ < H_ - 1), bac(sh_, -0.25))
            b.put(m & (RAND[(xx * 13 + yy * 37) % 4099] > 0.93) & (yy % H_ < H_ - 1), hi)
    elif kind == "da":  # field stones
        p = Pix(w=b.w, h=b.h)
        lat_da(p, m, b.seed + 3, 10, False)
        for u, v in ((MAU["lat_l"], hi), (MAU["lat_b"], ba), (MAU["lat_d"], sh_), (MAU["lat_m"], bac(sh_, -0.45))):
            b.put(m & (p.a == C(u)).all(-1), v)
    else:  # lime plaster: blotched, damp at the foot, bricks showing where it has come off
        b.put(m, hi)
        b.put(m & (f < 0.34), bac(ba, 0.35))
        b.put(m & (f > 0.80), bac(hi, 0.5))
        low = (yy - (h - 9)) / 9.0 + (bay(b.h, b.w) - 0.5) * 1.3
        b.put(m & (low > 0.15), ba)
        b.put(m & (low > 0.95), bac(ba, -0.1))
        g = noise(b.h, b.w, 17, b.seed + 77, 1)
        q = m & (g > 0.93) & (yy > 6) & (yy < h - 5)
        if q.any():
            c = yy // 4
            v = xx + (c % 2) * 4
            b.put(q, "#dc8c68")
            b.put(q & ((yy % 4 == 3) | (v % 8 == 0)), "#a85c48")
            b.put(nb(q) & ~q & m, ba)


def tuong2(b, kind, x, y, w, h, mau=None, cot_=None, chan=True, bong_=6):
    """A wall with its outline, the shadow of the eaves, corner posts and a plinth of stone."""
    m = b.o(x + 1, y + 1, w - 2, h - 2)
    b.R(x, y, w, h, INK1)
    phu(b, m, kind, x, y, h, mau)
    if bong_:
        b.toi(b.o(x + 1, y + 1, w - 2, bong_ - 2), 0.34)
        b.toi(b.o(x + 1, y + bong_ - 1, w - 2, 2) & ((b.xx + b.yy) % 2 == 0), 0.3)
    b.toi(b.o(x + w - 4, y + 1, 3, h - 2), 0.14)
    if cot_:
        for q in (x, x + w - 6):
            cot(b, q, y, h, cot_)
    if chan:
        nen_nha(b, x - 2, y + h - 7, w + 4)


def nen_nha(b, x, y, w, h=8):
    """The plinth: dressed stones, light on top."""
    b.R(x, y, w, h, INK1)
    b.R(x + 1, y + 1, w - 2, 2, "#f4ece2")
    b.R(x + 1, y + 3, w - 2, h - 4, "#cdc0bc")
    for i in range(x + 1 + (y % 5), x + w - 2, 11):
        b.R(i, y + 3, 1, h - 4, "#a08f94")
        b.R(i + 1, y + 3, 3, 1, "#e2d8d2")
    b.R(x + 1, y + h - 2, w - 2, 1, "#a89aa0")


def cot(b, x, y, h, c="#b8703c", w=6):
    b.B(x, y, w, h, c)
    b.R(x + 1, y + 1, 1, h - 2, bac(c, 0.45))
    b.R(x + w - 2, y + 1, 1, h - 2, bac(c, -0.3))
    b.B(x - 1, y + h - 5, w + 2, 5, "#d8cec8")
    b.R(x, y + h - 4, w, 1, "#f6f0ea")


def bac_them(b, x, y, w, n=2, c="#ddd2ca"):
    """Steps up to a door, the lowest widest."""
    for i in range(n):
        q = i * 4
        b.B(x - q, y + i * 4, w + 2 * q, 5, c, "#6d5c6a")
        b.R(x - q + 1, y + i * 4 + 1, w + 2 * q - 2, 1, bac(c, 0.6))


# ---------------------------------------------------------------- doors and windows
def cua2(b, kind, x, y, w=18, h=30, c="#c07a44", k="#8a5033"):
    """Door with its top left corner at x,y; everything has a frame and a dark gap at the foot."""
    d = bac(c, -0.28)
    l = bac(c, 0.38)
    if kind != "vom":
        b.B(x - 3, y - 3, w + 6, h + 3, k)
        b.R(x - 2, y - 2, w + 4, 1, bac(k, 0.4))
    if kind == "ban":  # four or more leaves, lattice above, panel below
        n = max(2, w // 9)
        for i in range(n):
            X0, X1 = x + i * w // n, x + (i + 1) * w // n
            b.B(X0, y, X1 - X0, h, c)
            b.R(X0 + 1, y + 1, 1, h - 2, l)
            b.R(X0 + 2, y + 3, X1 - X0 - 4, h // 2 - 3, "#5c3038")
            for j in range(y + 3, y + h // 2, 3):
                b.R(X0 + 2, j, X1 - X0 - 4, 1, c)
            b.R((X0 + X1) // 2, y + 3, 1, h // 2 - 3, c)
            b.R(X0 + 2, y + h // 2 + 2, X1 - X0 - 4, h // 2 - 5, d)
            b.R(X0 + 3, y + h // 2 + 3, max(1, X1 - X0 - 6), h // 2 - 7, c)
        b.R(x + w // 2 - 3, y + h // 2, 2, 2, "#ffd24d")
        b.R(x + w // 2 + 1, y + h // 2, 2, 2, "#ffd24d")
    if kind == "mot":  # one leaf with a little window
        b.B(x, y, w, h, c)
        for i in range(x + 1, x + w - 1, 4):
            b.R(i, y + 1, 1, h - 2, l)
            b.R(i + 3, y + 1, 1, h - 2, d)
        b.B(x + w // 2 - 4, y + 4, 8, 8, "#ffe9a8", "#6b3a2c")
        b.R(x + w // 2, y + 5, 1, 6, "#a9643a")
        b.R(x + w // 2 - 3, y + 8, 6, 1, "#a9643a")
        b.R(x + 1, y + 15, w - 2, 2, d)
        b.R(x + w - 5, y + 17, 2, 3, "#ffd24d")
        b.R(x + w - 5, y + 20, 2, 1, "#a8703c")
    if kind == "vom":  # round top in a frame of stones
        r = w / 2
        m = ((np.hypot(b.xx - x - r + 0.5, b.yy - y - r + 0.5) <= r) & (b.yy < y + r)) | b.o(x, y + int(r), w, h - int(r))
        o_ = ((np.hypot(b.xx - x - r + 0.5, b.yy - y - r + 0.5) <= r + 4) & (b.yy < y + r)) | b.o(x - 4, y + int(r), w + 8, h - int(r))
        b.put(o_, "#c9bdb4")
        an = np.arctan2(b.yy - y - r, b.xx - x - r + 0.5)
        b.put(o_ & ~m & (((an * 5).astype(int) % 2 == 0) & (b.yy < y + r) | (b.yy >= y + r) & ((b.yy // 5) % 2 == 0)), "#aa9c98")
        b.muc(o_)
        b.put(m, c)
        b.put(m & ((b.xx - x) % 4 == 0), d)
        b.put(m & ((b.xx - x) % 4 == 1), l)
        b.put(m & nb(~m), INK1)
        b.R(x + w // 2, y + 1, 1, h - 1, INK1)
        for j in (y + int(r) + 2, y + h - 6):
            b.R(x + 1, j, w - 2, 2, "#5c4048")
        b.R(x + w // 2 + 2, y + int(r) + 6, 2, 3, "#ffd24d")
        b.R(x + w // 2 - 3, y + int(r) + 6, 2, 3, "#ffd24d")
    if kind == "rem":  # a curtain of cloth strips
        b.R(x, y, w, h, "#3c2434")
        b.R(x, y + h - 7, w, 7, "#6a4440")
        n = 4
        for i in range(0, w, n):
            q = c if (i // n) % 2 == 0 else l
            L_ = 15 + (i // n * 7) % 3
            b.R(x + i, y, min(n, w - i), L_, q)
            b.R(x + i, y, 1, L_, bac(q, 0.3))
            b.R(x + i, y + L_ - 1, min(n, w - i), 1, d)
    if kind == "manh":  # a bamboo blind half rolled up
        b.R(x, y, w, h, "#3c2434")
        b.R(x, y + h - 7, w, 7, "#6a4440")
        for j in range(0, 13, 2):
            b.R(x, y + j, w, 1, "#f0dc94")
            b.R(x, y + j + 1, w, 1, "#c4a458")
        b.B(x - 1, y + 13, w + 2, 4, "#e0c070")
    if kind == "mo":  # an open front: dark inside, goods on boards
        b.R(x, y, w, h, "#4a2c3c")
        b.R(x, y, w, 4, "#2f1c2c")
        for j in (y + 8, y + 17):
            b.R(x + 2, j + 5, w - 4, 2, "#a0643a")
            b.R(x + 2, j + 5, w - 4, 1, "#d0945c")
            for i in range(x + 3, x + w - 4, 5):
                q = ("#e8604a", "#f0c050", "#8cc85c", "#f0f0e8", "#c878a8", "#e89048", "#70a8d8")[int(RAND[(i * 7 + j * 3) % 4099] * 7)]
                b.R(i, j + 1, 4, 4, q)
                b.R(i, j + 1, 2, 1, bac(q, 0.5))
                b.R(i + 3, j + 2, 1, 3, bac(q, -0.3))
        b.R(x, y + h - 6, w, 6, "#8a5a44")
        b.R(x, y + h - 6, w, 1, "#b88058")


def hoa_cua(b, x, y, w, seed=0):
    """A flower box under a window."""
    b.B(x, y, w, 6, GO[1], "#6b3a2c")
    b.R(x + 1, y + 1, w - 2, 1, GO[0])
    if b.mua == 3:
        b.R(x + 1, y - 1, w - 2, 2, "#ffffff")
        return
    cs = (("#f47ca4", "#ffffff", "#ffd24d"), ("#ff6a54", "#ffd24d", "#ffffff"), ("#f0963c", "#ffd24d", "#e8604a"))[b.mua]
    for i in range(0, w - 2, 3):
        b.R(x + 1 + i, y - 2 + i % 2, 3, 3, ("#4f9e3c", "#6cbc4c")[i % 2])
    for i in range(1, w - 3, 4):
        c = cs[(i // 4 + seed) % 3]
        b.R(x + i, y - 3 - (i // 4) % 2, 3, 3, c)
        b.R(x + i + 1, y - 2 - (i // 4) % 2, 1, 1, "#ffe48c" if c != "#ffd24d" else "#c87830")


def so2(b, kind, x, y, w=16, h=15, c="#4d9c74", hoa=False):
    """Window with its frame's top left corner at x,y."""
    k = bac(c, -0.45)
    if kind == "chop":  # open shutters, curtains behind the glass
        for X in (x - 7, x + w):
            b.B(X, y - 1, 7, h + 2, c, k)
            for j in range(y + 1, y + h - 1, 3):
                b.R(X + 1, j, 5, 1, bac(c, 0.4))
                b.R(X + 1, j + 1, 5, 1, bac(c, -0.18))
    if kind in ("chop", "vuong"):
        b.B(x, y - 1, w, h + 2, "#fff4dc", k if kind == "chop" else "#6b3a2c")
        b.R(x + 2, y + 1, w - 4, h - 2, "#8ed4f0")
        b.R(x + 2, y + 1, w - 4, 3, "#5cacd8")
        for i in range(3):
            b.R(x + 2, y + 1 + i, 4 - i, 1, "#fffaf0")
            b.R(x + w - 6 + i, y + 1 + i, 4 - i, 1, "#fffaf0")
        b.R(x + 3, y + h - 6, 2, 3, "#d8f4ff")
        b.R(x + w // 2 - 1, y + 1, 2, h - 2, "#fff4dc")
        b.R(x + 2, y + h // 2, w - 4, 1, "#fff4dc")
        b.B(x - 2, y + h, w + 4, 3, "#f2e2c4", "#6b3a2c")
    if kind == "song":  # wooden bars, lamplight
        b.B(x, y, w, h, "#ffe298", "#6b3a2c")
        b.R(x + 1, y + 1, w - 2, 3, "#e0a850")
        for i in range(x + 2, x + w - 1, 3):
            b.R(i, y + 1, 1, h - 2, "#8f5434")
        b.B(x - 2, y + h - 1, w + 4, 3, GO[1], "#6b3a2c")
    if kind == "tron":  # moon window
        r = min(w, h) / 2
        q = np.hypot(b.xx - x - w / 2 + 0.5, b.yy - y - h / 2 + 0.5)
        b.put(q <= r + 1.8, INK1)
        b.put(q <= r + 0.9, c)
        b.put((q <= r + 0.9) & (b.yy + b.xx < x + y + w / 2 + h / 2 - 3), bac(c, 0.4))
        b.put(q <= r - 1.2, "#6b3a2c")
        b.put(q <= r - 2, "#ffe9a8")
        z = q <= r - 2
        u, v = b.xx - x - w // 2, b.yy - y - h // 2
        b.put(z & ((np.abs(u) + np.abs(v)) % 5 == 0), "#b07040")
        b.put(z & ((u == 0) | (v == 0)), "#a05c38")
    if kind == "luc":  # six-sided, like a honeycomb
        u, v = np.abs(b.xx - x - w / 2 + 0.5), np.abs(b.yy - y - h / 2 + 0.5)
        e = np.maximum(v, v * 0.5 + u * 0.88)
        r = h / 2
        b.put(e <= r + 1.6, INK1)
        b.put(e <= r + 0.6, "#c98a50")
        b.put(e <= r - 1.4, "#ffc84c")
        b.put((e <= r - 1.4) & (b.xx + b.yy < x + y + w / 2 + h / 2 - 2), "#ffe48c")
        b.put((e <= r - 1.4) & ((b.xx - x - w // 2 == 0) | (b.yy - y - h // 2 == 0)), "#a9643a")
    if kind == "kinh":  # shop window
        b.B(x, y, w, h, "#a4dcf0", "#6b3a2c")
        b.R(x + 1, y + 1, w - 2, 3, "#74bcdc")
        for i in range(3):
            b.R(x + 4 + i, y + 3 + i, 2, 1, "#f0fcff")
            b.R(x + w - 9 + i, y + 5 + i, 2, 1, "#f0fcff")
        for i in range(x + 3, x + w - 4, 6):
            q = ("#e8604a", "#f0c050", "#8cc85c", "#c878a8", "#70a8d8")[(i * 3 + y) % 5]
            b.R(i, y + h - 6, 4, 5, q)
            b.R(i, y + h - 6, 4, 1, bac(q, 0.5))
        b.R(x + w // 2, y, 1, h, "#6b3a2c")
        b.B(x - 2, y + h - 1, w + 4, 3, GO[1], "#6b3a2c")
    if hoa:
        hoa_cua(b, x - 5, y + h + 3, w + 10, x % 3)


def mu_cua(b, x, y, w, pal="do"):
    """A little hood of tiles over a door or a window."""
    m = b.da_giac((x + 3, y), (x + w - 4, y), (x + w - 1, y + 7), (x, y + 7))
    lop(b, m, pal, b.xx - x, b.yy - y, "ong")
    b.muc(m)
    b.R(x, y + 7, w, 2, GO[2])
    b.R(x, y + 9, w, 1, INK1)
    b.toi(b.o(x + 1, y + 10, w - 2, 2), 0.25)


# ---------------------------------------------------------------- what is hung on and leant against a house
def hien(b, x0, x1, y0, y1, day, pal="do", kieu="ong", cots=3, c="#b8703c", lan=False):
    """A porch: a strip of roof on posts that stand on the line `day`."""
    m = b.da_giac((x0 + 6, y0), (x1 - 7, y0), (x1 - 1, y1 - 1), (x0, y1 - 1))
    b.toi(b.o(x0 + 4, y1, x1 - x0 - 8, 7), 0.3)
    for i in range(cots):
        x = x0 + 5 + i * (x1 - x0 - 16) // max(1, cots - 1)
        cot(b, x, y1 - 1, day - y1 + 2, c, 5)
        if lan and i < cots - 1:
            X = x0 + 5 + (i + 1) * (x1 - x0 - 16) // max(1, cots - 1)
            if lan is True or i in lan:
                lan_can(b, x + 5, day - 10, X - x - 5)
    lop(b, m, pal, b.xx - x0, b.yy - y0, kieu)
    b.muc(m)
    if kieu in ("rom", "la"):
        for x in range(x0 + 2, x1 - 2):
            b.R(x, y1 - 1, 1, 1 + int(RAND[(x * 13) % 4099] * 3), ROOF[pal][3])
    else:
        dau_ngoi(b, x0, x1, y1 - 2, pal)


def lan_can(b, x, y, w, c="#e2ae74"):
    b.B(x, y, w, 3, c, "#6b3a2c")
    for i in range(x + 2, x + w - 2, 5):
        b.B(i, y + 2, 3, 7, bac(c, 0.2), "#6b3a2c")
    b.B(x, y + 8, w, 3, c, "#6b3a2c")


def ong_khoi2(b, x, y, h, kieu="gach"):
    b.B(x, y, 13, h, "#c87458")
    m = b.o(x + 1, y + 1, 11, h - 2)
    phu(b, m, "gach" if kieu == "gach" else "da", x, y, h, "gach" if kieu == "gach" else "da")
    b.B(x - 2, y - 3, 17, 6, "#b8a8a4", "#4e4058")
    b.R(x - 1, y - 2, 15, 1, "#e4dad4")
    b.R(x + 2, y - 4, 9, 2, "#4a3440")


def day_treo(b, x, y, loai="ngo", n=4):
    """Strings of maize, chillies, garlic, herbs or fish drying under the eaves."""
    cs = dict(ngo=("#ffd860", "#e0a030"), ot=("#f0503c", "#a82c30"), toi=("#fff8ec", "#d0c0c0"), la=("#8cc85c", "#4c8840"), ca=("#c8d8e4", "#7c94ac"))[loai]
    b.R(x + 1, y - 2, 1, 3, "#6b3a2c")
    for i in range(n):
        q = i % 2
        b.B(x - 1 + q, y + i * 3, 4, 4, cs[0], bac(cs[1], -0.35))
        b.R(x + 1 + q, y + i * 3 + 2, 1, 1, cs[1])


def tan(b, m, bo="xanh", hoa=(), day=0.3, seed=1):
    """Leaves over a mask, flowers among them: climbers, hedges, trellises. Follows the season."""
    c = T5_LA[bo][b.mua]
    f = noise(b.h, b.w, 6, seed + 3, 2) + (bay(b.h, b.w) - 0.5) * 0.3
    top = m & ~sh(m, 0, 2, False)
    d = xa(m, 30)
    put(b.a, m, c[1])
    put(b.a, m & (f < 0.36), c[2])
    put(b.a, m & ((f > 0.70) | top & (f > 0.3)), c[0])
    put(b.a, m & ((d < 1.6) & ~top), c[3])
    put(b.a, nb(m) & ~m, c[4])
    if hoa and b.mua != 3:
        r = rng(seed + 9)
        ys, xs = np.nonzero(m & (d > 1.2))
        n = int(len(ys) * day / 9)
        for i in r.integers(0, max(1, len(ys)), n):
            y, x = ys[i], xs[i]
            h_ = hoa[int(r.integers(len(hoa)))]
            if 1 < x < b.w - 2 and 1 < y < b.h - 2:
                for dx, dy in ((0, -1), (-1, 0), (1, 0), (0, 1)):
                    b.a[y + dy, x + dx] = (*C(h_), 255)
                b.a[y, x] = (*C(bac(h_, 0.6) if h_ != "#ffffff" else "#ffd24d"), 255)


T5_LA = dict(
    xanh=[("#a8e060", "#6cc04c", "#46a044", "#2c7c40", "#1c5634"), ("#94d454", "#58b044", "#38903e", "#24703c", "#184c30"), ("#e8d060", "#c0a848", "#968a3c", "#6c6c34", "#444c2c"), ("#ffffff", "#e0eaf6", "#a8c0b8", "#6c9080", "#3c5c50")],
    dam=[("#84c858", "#4ca448", "#308444", "#20643c", "#144830"), ("#74bc50", "#409842", "#28783e", "#1a5a38", "#10402c"), ("#d8a050", "#b87840", "#8c5838", "#643e30", "#402828"), ("#ffffff", "#d8e4f2", "#8cacA0", "#54786c", "#2c4c44")],
    do=[("#fff0f4", "#ffb8cc", "#f080a4", "#c85884", "#803458"), ("#94d454", "#58b044", "#38903e", "#24703c", "#184c30"), ("#ffb060", "#ee7c40", "#c45434", "#8c3830", "#582428"), ("#ffffff", "#ecece8", "#c8c0cc", "#9088a0", "#584c68")],
)


def leo(b, pts, hoa=("#f47ca4", "#ff9cc0"), r=5, bo="xanh", day=0.4, seed=1):
    """A climber along a line of points (x, y)."""
    m = np.zeros((b.h, b.w), bool)
    q = rng(seed)
    for x, y, *_ in dong([(x, y, 0) for x, y in pts], 10):
        k = r * (0.7 + 0.6 * q.random())
        m |= np.hypot(b.xx - x - q.integers(-2, 3), (b.yy - y - q.integers(-2, 3)) * 1.15) <= k
    tan(b, m, bo, hoa, day, seed)


def co_chan(b, x0, x1, y, seed=1):
    """Grass and a few flowers at the foot of a wall."""
    r = rng(seed)
    if b.mua == 3:
        return
    for x in range(x0, x1, 3):
        if r.random() < 0.55:
            n = int(r.integers(2, 6))
            b.R(x, y - n, 1, n, MUA_CO[b.mua][0])
            b.R(x + 1, y - n + 1, 1, n - 1, MUA_CO[b.mua][1])
            if r.random() < 0.18:
                b.R(x - 1, y - n - 1, 3, 2, ("#ffffff", "#ffd24d", "#f47ca4")[int(r.integers(3))])


MUA_CO = [(DOI["ca_b"][i], DOI["ca_d"][i]) for i in range(4)]


def bang(b, x, y, icon, w=24, h=21, c="#f8ead0"):
    """Signboard with a picture of the trade, on two short chains."""
    for q in (x + 4, x + w - 5):
        b.R(q, y - 4, 1, 5, "#5a4048")
    b.B(x, y, w, h, GO[1], "#5a352c")
    b.R(x + 1, y + 1, w - 2, 1, GO[0])
    b.R(x + 1, y + h - 2, w - 2, 1, GO[2])
    b.R(x + 3, y + 3, w - 6, h - 6, c)
    q = VAT.get(icon) if icon in VAT else S.get(icon)
    if q is not None:
        b.dan(q, x + (w - q.shape[1]) // 2, y + (h - q.shape[0]) // 2)
