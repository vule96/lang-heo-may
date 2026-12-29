"""Outdoor ground: grass, paths, fields, water, sand, cliffs, planks. Drawn once in spring colours, then repainted colour by colour for the other seasons."""

from canh_vat import *
from nen import *
import nha_lon
import vuon
import vat_dep
import base64
import json
import zlib

T = 16
RAND_ = rng(3).random(97)
VT.update(vuon.CAY_MOI)
VT.update(vuon.DO_VUON)
VT.update(vat_dep.VAT_DEP)
NHA4 = {}  # name -> four seasons of a building
for n_, f_ in nha_lon.NHA_MOI.items():
    q_ = [f_(m) for m in range(4)]
    NHA4[n_] = [a_ for a_, _ in q_]
    NHA[n_] = (q_[0][0], q_[0][1], None)
NHA4["nha_minh"] = [nha_lon.nha_minh(0, "do", m)[0] for m in range(4)]
NHA["nha_minh"] = (NHA4["nha_minh"][0], nha_lon.CUA_NHA, None)
for m_ in range(4):
    for n_, a_ in nha_lon.do_trai(m_).items():
        if n_.startswith("v/"):
            VT[f"{n_[2:]}.{m_}"] = a_
LUA = [
    {},
    {"#8cdc5c": "#64c448", "#5cb84c": "#48a040", "#3c8c40": "#2c7438", "#9ad8e4": "#8cccd8"},
    {"#8cdc5c": "#ffe070", "#5cb84c": "#e8b440", "#3c8c40": "#a87428", "#9ad8e4": "#d8b878", "#7cc0d0": "#b8925c", "#c8f0f4": "#e8cc90"},
    {"#8cdc5c": "#e8e0d0", "#5cb84c": "#c8bcac", "#3c8c40": "#948878", "#9ad8e4": "#e4ecf6", "#7cc0d0": "#c4d2e6", "#c8f0f4": "#ffffff"},
]  # rice through the year
MUA_DAT = [
    {},
    {},
    {"#7ab04c": "#a89c48", "#a0d060": "#c8b85c", "#467c3c": "#6c6434"},
    {"#7ab04c": "#eef4fc", "#a0d060": "#ffffff", "#467c3c": "#b4c8e4"},
]
for i_ in range(4):
    MUA_DAT[i_].update(LUA[i_])
    MUA_DAT[i_].update(MUA_NEN[i_])


def khac_mua(a, m):
    """Repaint exact palette colours."""
    if not m:
        return a.copy()
    k = (a[..., 0].astype(np.int32) << 16) | (a[..., 1].astype(np.int32) << 8) | a[..., 2]
    o = a.copy()
    u = np.unique(k)
    for u_, v in MUA_DAT[m].items():
        q = int(u_[1:], 16)
        if q in u:
            o[k == q] = C(v)
    return o


class Dat:
    """A map under construction. All coordinates are tiles (fractions allowed)."""

    def __init__(s, id, ten, w, h, seed=1, hoa=1.0):
        s.id, s.ten, s.w, s.h, s.seed = id, ten, w, h, seed
        s.p = Pix(w=w * T, h=h * T)
        s.kind = np.full((h * T, w * T), "g", "U1")
        s.vat, s.cua, s.cho, s.vung, s.extra = [], [], {}, {}, {}
        s.chan = np.zeros((h * 2, w * 2), bool)
        s.busy = np.zeros((h * T, w * T), bool)
        s.r = rng(seed + 100)
        s.phang = []  # sprites laid into the ground picture of each season: (name, x, y of the foot in pixels)
        s.lop_duong = np.zeros((h * T, w * T), bool)
        s.song = np.zeros((h * T, w * T), np.uint8)  # families of waves
        co(s.p, seed, hoa)

    def R(s, q):
        return [tuple(int(round(v * T)) for v in t) for t in q]

    def mask(s, rects, r=6):
        return rmask(s.p.h, s.p.w, s.R(rects), r)

    def net(s, pts, k=9.0, seed=0):
        """Mask of something that winds: pts = (x, y, half width) in tiles."""
        return giot(s.p.h, s.p.w, [(x * T, y * T, r * T) for x, y, r in dong(pts, 14)], seed=s.seed + seed, k=k)

    def duong(s, rects, k="p", kieu="dat", r=9, m=None):
        """A lane: dat = beaten earth, gach = bricks on edge between kerbs, lat = flagstones."""
        m = s.mask(rects, r) if m is None else m
        if kieu == "gach":
            m = duong_gach(s.p, m, s.seed)
        elif kieu == "lat":
            m = lat_da(s.p, ran(m, s.seed, 3, 1.2), s.seed)
        else:
            m = duong_dat(s.p, m, s.seed)
        s.kind[m] = k
        s.busy |= nb(nb(m))
        s.lop_duong |= m
        return m

    def san(s, x, y, w, h, kieu="dat", vong=None, r=7, o=12):
        """The yard before a house or a paved square."""
        m = s.mask([(x, y, w, h)], r)
        if kieu == "gach":
            san_gach(s.p, m, o, vong and tuple(v * T for v in vong), s.seed)
        elif kieu == "nghieng":
            duong_gach(s.p, m, s.seed)
        elif kieu == "lat":
            m = lat_da(s.p, ran(m, s.seed + 1, 3, 1.2), s.seed + int(x))
        else:
            m = san_dat(s.p, m, s.seed + int(x * 3 + y))
        s.kind[m] = "p"
        s.lop_duong |= m
        return m

    def dong_co(s, rects=None, m=None, luong=11, r=12):
        """Tall grass nobody walks through."""
        m = s.mask(rects, r) if m is None else m
        m = co_cao(s.p, m & ~s.busy, s.seed + int(m.sum()) % 97, luong)
        s.kind[m] = "b"
        s.busy |= m
        return m

    def canh_hoa(s, rects, mau="abcd", bang_=3):
        """A field of flowers to look at."""
        m = dong_hoa(s.p, s.mask(rects, 10) & ~s.busy, mau, s.seed + int(rects[0][0]), bang_)
        s.kind[m] = "b"
        s.busy |= nb(nb(m))
        return m

    def loi_mon(s, pts, k=5.0, seed=0, kieu="dat"):
        """A lane that wanders: pts = (x, y, half width)."""
        return s.net(pts, k, seed)

    def ruong(s, rects):
        m = s.mask(rects, 4)
        h, w = m.shape
        v = 0.55 * noise(h, w, 60, s.seed + 3, 2) + 0.45 * noise(h, w, 14, s.seed + 4, 2)
        dai(s.p, m, v, ("da_d", "da_b", "da_l"), (0.26, 0.66), 0.14)
        rai_net(s.p, m, s.seed + 5, 46, [(5, "da_d", ((0, 0), (1, 0))), (4, "da_l", ((0, 0), (1, 0), (2, 0))), (2, "da_s", ((0, 1), (1, 1), (0, 0, "da_l"))), (1, "da_s", ((0, 0), (1, 1), (2, 1)))])
        s.p.fill(m & ~sh(m, 0, 3), MAU["da_s"])
        s.p.fill(m & ~sh(m, 0, 1), MAU["do_d"])
        s.p.fill(m & ~(sh(m, 2, 0) & sh(m, -2, 0)), MAU["da_d"])
        mep_co(s.p, m, s.seed + 6)
        s.kind[m] = "s"
        s.busy |= m
        return m

    def nuoc(s, rects=None, m=None, k="w", r=14, bank=True, sau=26, da=None, hut=0.0, lon=(8, 14), song=False):
        """River, pond, lake. da = kind of boulders along the rim (xam, nau, reu), hut = share of the rim without them."""
        if m is None:
            m = ran(s.mask(rects, r), s.seed, 9 if not song else 4, 0.6)
        nuoc(s.p, m, s.seed + 11, sau, bank, s.song)
        s.kind[m] = k
        s.busy |= nb(nb(nb(m)))
        if da:
            h, w = m.shape
            q = np.pad(m, 6, mode="edge")
            rocks = vien(Pix(w=w + 12, h=h + 12), q, s.seed + 12, da, 11, lon, hut)
            for y, x, z, sd in sorted(rocks):
                s.phang.append((("tang", z + int(sd % 4), max(5, int(z * 0.78)), sd, da, 0.34 if sd % 3 == 0 else 0), x - 6, y - 6 + int(z * 0.78) // 2 + 2))
        return m

    def cat(s, m):
        """Beach sand."""
        h, w = m.shape
        m = ran(m, s.seed + 7, 6, 1.4)
        v = 0.6 * noise(h, w, 70, s.seed + 8, 2) + 0.4 * noise(h, w, 13, s.seed + 9, 2)
        dai(s.p, m, v, ("ct_d", "ct_b", "ct_l"), (0.20, 0.72), 0.12)
        rai_net(s.p, m, s.seed + 10, 70, [(5, "ct_d", ((0, 0), (1, 0), (2, 1))), (4, "ct_l", ((0, 0), (1, 0))), (2, "ct_s", ((0, 0),)), (1, "ct_s", ((0, 1), (1, 1), (0, 0, "ct_l"), (1, 0, "ct_l")))])
        s.p.fill(m & ~sh(m, 0, 2) & (s.kind == "g"), MAU["ct_s"])
        mep_co(s.p, m, s.seed + 11)
        s.kind[m] = "c"
        return m

    def bien(s, m):
        """Sea: wet sand, three lines of foam, bands of deeper and deeper blue, waves."""
        h, w = m.shape
        d = xa(m, 200) + (noise(h, w, 40, s.seed + 1, 2) - 0.5) * 16
        o = xa(~m, 40)
        s.p.fill(~m & (o < 9) & (s.kind == "c"), MAU["ct_d"])
        s.p.fill(~m & (o < 4) & (s.kind == "c"), MAU["ct_s"])
        dai(s.p, m, d / 90, ("bi_1", "bi_2", "bi_3", "bi_4"), (0.12, 0.34, 0.80), 0.06)
        song_nuoc(m, s.song, s.seed + 2, 7, (4, 11), (8, 24), 9.0)
        dd = xa(m, 60)
        wob = 1.6 * np.sin(np.mgrid[0:h, 0:w][1] * 0.21) + 1.2 * np.sin(np.mgrid[0:h, 0:w][1] * 0.09 + 1)
        for a, c in ((0.0, "nu_f"), (1.0, "h_t"), (7.5, "nu_f"), (15.0, "nu_1")):
            z = m & (dd > a + (wob if a else 0)) & (dd <= a + (wob if a else 0) + (2.2 if a < 7 else 1.2)) & ((a < 7) | (noise(h, w, 24, s.seed + int(a), 2) > 0.42))
            s.p.fill(z, MAU[c])
        s.kind[m] = "n"
        s.busy |= m
        return m

    def vach(s, rects, cao=2.0, grey=False, r=10, m=None):
        """Higher ground: its southern side drops as a wall of boulders `cao` tiles high."""
        m = ran(rmask(s.p.h, s.p.w, s.R(rects), r), s.seed + 21, 7, 0.4) if m is None else m
        f = vach_da(s.p, m, int(cao * T), s.seed + 22, "xam" if grey else "nau")
        s.kind[f] = "r"
        s.busy |= nb(nb(f))
        for _ in range(4):
            s.busy |= sh(f, 0, 1, False)
        e = m & ~(sh(m, 2, 0) & sh(m, -2, 0) & sh(m, 0, 2))
        s.busy |= e
        e2 = m & ~(sh(m, 6, 0) & sh(m, -6, 0) & sh(m, 0, 6))
        s.kind[e2 & (s.kind == "g")] = "r"
        # its western and eastern sides: a line of boulders from the wall up
        k = "xam" if grey else "nau"
        for y in range(2, s.p.h - 1, 8):
            u = np.flatnonzero(np.diff((m | f)[y].astype(np.int8)))
            for x in u[(u > 6) & (u < s.p.w - 8)]:
                sd = int(x * 31 + y * 17)
                s.phang.append((("tang", 12 + sd % 5, 10 + sd % 3, sd, k, 0.34 if sd % 3 == 0 else 0), int(x) + sd % 3 - 1, y + 9))
        return m

    def bac(s, x, y, w, h, grey=False):
        """Stone steps up a rock face."""
        X, Y, W_, H_ = [int(v * T) for v in (x, y, w, h)]
        s.p.rect(X - 4, Y - 3, W_ + 8, H_ + 5, "#5c4c50")
        for j in range(0, H_, 6):
            s.p.rect(X, Y + j, W_, 5, MAU["lat_b"])
            s.p.rect(X, Y + j, W_, 1, MAU["lat_l"])
            s.p.rect(X, Y + j + 4, W_, 2, MAU["lat_d"])
            for i in range(X + (j * 5) % 13, X + W_ - 2, 13):
                s.p.rect(i, Y + j + 1, 1, 4, MAU["lat_d"])
        for sx in (X - 7, X + W_):
            for j in range(0, H_ + 4, 9):
                s.phang.append((("tang", 11, 9, 7 + j + sx % 5, "xam" if grey else "nau", 0.3 if j % 2 else 0), sx + 4, Y + j + 6))
        s.kind[Y - 8 : Y + H_ + 6, X : X + W_] = "p"
        s.busy[Y : Y + H_, X - 4 : X + W_ + 4] = True

    def van(s, x, y, w, h, doc=False, rail=True):
        """Planks over water: bridge or pier, with a rim of posts."""
        X, Y, W_, H_ = [int(v * T) for v in (x, y, w, h)]
        x0 = max(0, X)
        q = np.zeros((s.p.h, s.p.w), bool)
        q[Y + H_ : Y + H_ + 6, x0 : X + W_] = True
        s.p.fill(q & np.isin(s.kind, list("wn")), "#2c6c98")
        s.p.rect(X - 1, Y - 1, W_ + 2, H_ + 4, "#4c2c28")
        g = ("#ecbc80", "#cf9458", "#a86c40", "#7c4a30")
        n = H_ if doc else W_
        for k in range(0, n, 7):
            c = RAND_[(k * 13 + X) % 97]
            b_ = g[1] if c > 0.3 else tone_k(g[1], -0.12)
            if doc:
                s.p.rect(X, Y + k, W_, min(6, n - k), b_)
                s.p.rect(X, Y + k, W_, 1, g[0])
                s.p.rect(X, Y + k + 5, W_, 1, g[2])
                s.p.rect(X + 3 + int(c * 20) % max(1, W_ - 12), Y + k + 3, 7, 1, g[2])
                for u in (X + 2, X + W_ - 4):
                    s.p.rect(u, Y + k + 2, 2, 1, g[3])
            else:
                s.p.rect(X + k, Y, min(6, n - k), H_, b_)
                s.p.rect(X + k, Y, 1, H_, g[0])
                s.p.rect(X + k + 5, Y, 1, H_, g[2])
                s.p.rect(X + k + 3, Y + 3 + int(c * 20) % max(1, H_ - 12), 1, 7, g[2])
                for u in (Y + 2, Y + H_ - 4):
                    s.p.rect(X + k + 2, u, 1, 2, g[3])
        if doc:
            for u in (X - 3, X + W_ - 1):
                for j in range(Y + 6, Y + H_, 24):
                    s.p.rect(u, j - 6, 5, 10, "#4c2c28")
                    s.p.rect(u + 1, j - 5, 3, 7, g[1])
                    s.p.rect(u + 1, j - 5, 3, 2, "#fff0d0")
        else:
            s.p.rect(X, Y + H_, W_, 3, g[3])
            for i in range(X + 4, X + W_, 22):
                s.p.rect(i, Y + H_ - 1, 5, 7, "#4c2c28")
                s.p.rect(i + 1, Y + H_, 3, 5, g[2])
        s.kind[Y : Y + H_, x0 : X + W_] = "v"
        s.busy[max(0, Y - 4) : Y + H_ + 4, x0 : X + W_] = True
        s.phang = [q for q in s.phang if not (q[0][0] == "tang" and X - 5 < q[1] < X + W_ + 5 and Y - 3 < q[2] < Y + H_ + 9)]

    def lua(s, x, y, w, h):
        """Flooded rice field: a bund of earth and grass, the sky in the water, tufts in rows."""
        X, Y, W_, H_ = [int(v * T) for v in (x, y, w, h)]
        m = np.zeros((s.p.h, s.p.w), bool)
        m[Y : Y + H_, X : X + W_] = True
        m = ran(m, s.seed + int(x + y), 4, 0.8)
        o = m.copy()
        for _ in range(5):
            o = nb(o)
        s.p.fill(o & ~m, MAU["da_b"])
        s.p.fill(nb(m) & ~m, MAU["da_s"])
        rim = o & ~m & ~nb(m)
        s.p.fill(rim & (noise(s.p.h, s.p.w, 9, s.seed + 5, 2) > 0.5), MAU["co_b"])
        mep_co(s.p, o, s.seed + 4)
        s.p.fill(m, "#9ad8e4")
        s.p.fill(m & ~sh(m, 0, 4), "#7cc0d0")
        yy, xx = np.mgrid[0 : s.p.h, 0 : s.p.w]
        s.p.fill(m & ((xx + yy * 3) % 37 < 3) & (yy % 3 == 0), "#c8f0f4")
        r = rng(int(x * 7 + y))
        inn = m & (xa(m) > 4)
        for j in range(Y + 8, Y + H_ - 1, 8):
            for i in range(X + 3 + (j // 8 % 2) * 4, X + W_ - 5, 8):
                if not (inn[j - 2, i] and inn[j - 2, i + 4]):
                    continue
                k = int(r.integers(0, 2))
                s.p.rect(i, j + 1, 5, 1, "#7cc0d0")
                for dx, n, c in ((0, 5, "#5cb84c"), (1, 7, "#8cdc5c"), (2, 8 - k, "#5cb84c"), (3, 7, "#8cdc5c"), (4, 5, "#3c8c40")):
                    s.p.rect(i + dx, j - n, 1, n, c)
                s.p.rect(i, j - 2, 5, 2, "#3c8c40")
                s.p.rect(i + 1, j - 2, 1, 1, "#5cb84c")
        s.kind[m] = "l"
        s.busy |= nb(nb(o))
        s.khoa(X, Y, W_, H_)

    def hoa(s, k, x, y, co_="", n=1, cach=3.3):
        """Beds of flowers in a row: k = hong, vang, tim, lam, tron, rau, thuoc; co_ = "", _dai, _nho."""
        for i in range(n):
            s.dat(f"luong_{k}{co_}", x + i * cach, y)

    def lat_buoc(s, pts):
        """Stepping stones."""
        for i, (x, y) in enumerate(pts):
            s.phang.append((("tang", 15, 10, 31 + i * 7, "xam", 0), int(x * T), int(y * T)))

    # ------------------------------------------------------------------ things
    def dat(s, n, x, y, box=None, season=None):
        """Put a sprite with its foot centre at tile x,y. box = blocked (w, h) in pixels, None = by kind."""
        a = lay(n)
        h, w = a.shape[:2]
        X, Y = int(round(x * T)), int(round(y * T))
        s.vat.append([n, X - w // 2, Y - h, w, h] + ([season] if season else []))
        b = box if box is not None else HOP(n, w, h)
        if b:
            bw, bh = b
            s.khoa(X - bw / 2, Y - bh, bw, bh)
        s.busy[max(0, Y - 14) : Y + 6, max(0, X - w // 2 + 4) : X + w // 2 - 4] = True

    def khoa(s, x, y, w, h):
        x0, y0, x1, y1 = (
            int(math.floor((x + 2) / 8)),
            int(math.floor((y + 2) / 8)),
            int(math.ceil((x + w - 2) / 8)),
            int(math.ceil((y + h - 2) / 8)),
        )
        s.chan[max(0, y0) : max(0, y1), max(0, x0) : max(0, x1)] = True

    def mo(s, x, y, w, h):
        s.chan[max(0, int(y // 8)) : int(math.ceil((y + h) / 8)), max(0, int(x // 8)) : int(math.ceil((x + w) / 8))] = False

    def nha(s, n, x, y, to=None, at=None):
        """Building with its door column centred at tile x and the bottom of its step at tile y. to = map behind the door."""
        a, cx, sn = NHA[n]
        h, w = a.shape[:2]
        X, Y = int(x * T), int(y * T)
        cx = w // 2 if cx is None else cx
        L = X - cx
        s.vat.append(["@" + n, L, Y - h, w, h])
        s.khoa(L + 5, Y - max(46, min(h - 26, 78)), w - 10, max(46, min(h - 26, 78)) - 5)
        s.busy[max(0, Y - h + 8) : Y + 14, max(0, L - 4) : L + w + 4] = True
        if to:
            s.mo(X - 8, Y - 16, 16, 16)
            s.cua.append([X - 8, Y - 16, 16, 9, to, "cua", 0])
            s.cho[to] = [X, Y + 6, "xuong"]
        else:
            s.cho["truoc_" + n] = [X, Y + 6, "len"]
        return L, Y - h, w, h

    def loi(s, x, y, w, h, to, dich):
        s.cua.append([int(x * T), int(y * T), int(w * T), int(h * T), to, dich, 1])

    def diem(s, **k):
        for n, v in k.items():
            s.cho[n] = [int(v[0] * T), int(v[1] * T), v[2] if len(v) > 2 else "xuong"]

    def rao(s, x0, y0, x1, y1, n="rao", gap=()):
        """Fence along a line. Runs across are things (one walks behind them); runs up and down lie in the ground picture."""
        if y0 == y1:
            k = max(1, round(x1 - x0))
            for i in range(k):
                x = x0 + i
                if not any(a <= x + 0.5 <= b for a, b in gap):
                    s.dat(n, x + 0.5, y0, (18, 7))
        else:
            y = y0
            doc = "doc_" + n if "doc_" + n in VT or "doc_" + n + ".0" in VT else "coc_" + n
            while y < y1 + 0.01:
                if not any(a <= y <= b for a, b in gap):
                    s.phang.append((doc if y + 0.56 < y1 + 0.01 else "coc_" + n, int(x0 * T), int(y * T)))
                    s.khoa(x0 * T - 5, y * T - 11, 10, 11)
                    s.busy[max(0, int(y * T) - 24) : int(y * T) + 2, max(0, int(x0 * T) - 8) : int(x0 * T) + 8] = True
                y += 0.56

    def lo(s, x, y, w, h, n="rao_tre", cua=(), sau=True, trai=True, phai=True, truoc=True, gap_t=(), gap_p=()):
        """A plot fenced on all sides; cua = gaps in its southern fence as (x0, x1)."""
        if sau:
            s.rao(x, y, x + w, y, n)
        if trai:
            s.rao(x, y + 0.5, x, y + h - 0.2, n, gap_t)
        if phai:
            s.rao(x + w, y + 0.5, x + w, y + h - 0.2, n, gap_p)
        if truoc:
            s.rao(x, y + h, x + w, y + h, n, cua)

    def cong(s, n, x, y):
        """A gate one walks through: only its posts are in the way."""
        a = lay(n)
        h, w = a.shape[:2]
        s.dat(n, x, y, (0, 0))
        X, Y = int(x * T), int(y * T)
        k = {"cong_tre": 13, "cong_hoa": 13, "cong_gach": 15, "cong_go": 9}[n]
        s.khoa(X - w // 2, Y - 8, k, 8)
        s.khoa(X + w // 2 - k, Y - 8, k, 8)

    def rung(s, x, y, w, h, n, kinds, gap=2.0, tries=30):
        """Scatter trees where nothing else stands."""
        P_ = []
        for _ in range(n * tries):
            if len(P_) >= n:
                break
            a, b = x + s.r.random() * w, y + s.r.random() * h
            X, Y = int(a * T), int(b * T)
            if not (8 < X < s.p.w - 8 and 14 < Y < s.p.h):
                continue
            if s.busy[max(0, Y - 14) : Y + 7, max(0, X - 13) : X + 13].any() or any(
                abs(a - u) < gap and abs(b - v) < gap * 0.72 for u, v in P_
            ):
                continue
            P_.append((a, b))
        for a, b in P_:
            s.dat(kinds[int(s.r.integers(len(kinds)))], a, b)
        return P_

    def rai(s, n, kinds, x=0, y=0, w=None, h=None, chan=False):
        """Small plants without collision."""
        w, h = w or s.w, h or s.h
        for _ in range(n):
            a, b = x + s.r.random() * w, y + s.r.random() * h
            X, Y = int(a * T), int(b * T)
            if (
                8 < X < s.p.w - 8
                and 10 < Y < s.p.h - 2
                and not s.busy[max(0, Y - 10) : Y + 4, max(0, X - 8) : X + 8].any()
                and (s.kind[Y - 3, X] == "g")
            ):
                s.dat(kinds[int(s.r.integers(len(kinds)))], a, b, (0, 0) if not chan else None)

    def don(s, x, y, w, h):
        """Take the trees out of a rectangle where something will be built later."""
        X, Y, X1, Y1 = x * T, y * T, (x + w) * T, (y + h) * T
        for q in [q for q in s.vat if q[0].startswith(("cay_", "bui", "da", "co")) and q[1] < X1 and q[1] + q[3] > X and q[2] + q[4] > Y and q[2] < Y1]:
            s.vat.remove(q)
            s.mo(q[1] + q[3] / 2 - 6, q[2] + q[4] - 8, 12, 8)

    def che(s, q):
        return any(
            q[1] + 2 < x < q[1] + q[3] - 2 and q[2] < y - 6 and y < q[2] + q[4] - 2 for x, y, _ in s.cho.values()
        )

    def xong(s, out="../assets"):
        """Write one PNG per season and the JSON next to it."""
        for q in [
            q for q in s.vat if q[0].startswith(("cay_x", "cay_n", "cay_dam", "cay_thong", "bui")) and s.che(q)
        ]:  # no crown may hide a place where people stand
            s.vat.remove(q)
            s.mo(q[1] + q[3] / 2 - 6, q[2] + q[4] - 8, 12, 8)
        k = s.kind[7::16, 7::16]
        k8 = s.kind[3::8, 3::8]
        s.chan |= np.isin(k8, list("wnrb"))
        d = os.path.join(out, "ban_do")
        os.makedirs(d, exist_ok=True)
        for m in range(4):
            a = s.nen_mua(m)
            f = s.song * (np.isin(s.kind, list("wn")))
            if m == 3 and "bang" in s.vung:  # no waves under the ice
                x, y, w, h = [int(v * T) for v in s.vung["bang"]]
                f[y : y + h, x : x + w] = 0
            a[f > 0] = (a[f > 0] * 0.86 + 255 * 0.14).astype(np.uint8)
            q = a.astype(np.uint16) >> 3
            a = ((q << 3) | (q >> 2)).astype(np.uint8)
            a[..., 2] ^= f  # a wave tells its family in the last bits of its blue
            luu_png(a, os.path.join(d, f"{s.id}.{m}.png"))
        s.vat.sort(key=lambda v: v[2] + v[4])
        json.dump(
            dict(
                id=s.id,
                ten=s.ten,
                ngoai=True,
                w=s.w,
                h=s.h,
                dat=["".join(r) for r in k],
                chan=["".join("#" if c else "." for c in r) for r in s.chan],
                vat=[v[:3] + v[5:] for v in s.vat],
                cua=s.cua,
                cho=s.cho,
                vung=s.vung,
                **s.extra,
            ),
            open(os.path.join(d, s.id + ".json"), "w"),
            ensure_ascii=False,
            separators=(",", ":"),
            default=int,
        )

    def nen_mua(s, m):
        """The ground picture of a season with everything flat laid on it."""
        a = khac_mua(s.p.a, m)
        f = getattr(s, "them_mua", None)
        a = f(a, m) if f else a
        p = Pix(w=s.p.w, h=s.p.h)
        p.a[:] = a
        if m == 3:  # snow lies on the lanes in patches
            q = s.lop_duong & (0.6 * noise(p.h, p.w, 44, s.seed + 50, 2) + 0.4 * noise(p.h, p.w, 11, s.seed + 51, 2) + (bay(p.h, p.w) - 0.5) * 0.1 > 0.60)
            p.a[q] = C("#f4f8ff")
            p.a[nb(q) & ~q & s.lop_duong] = C("#d0dcee")
        for n, x, y in sorted(s.phang, key=lambda t: t[2]):
            q = lay(n, m)
            h, w = q.shape[:2]
            p.shade(np.ones((2, max(1, w - 3)), bool), x - w // 2 + 2, y - 1, col="#1c3a3c", k=0.35)
            p.blit(q, x - w // 2, y - h)
        return p.a

    def xem(s, f, m=0, k=1, chan=False):
        a = s.nen_mua(m)
        p = Pix(w=s.p.w, h=s.p.h)
        p.a[:] = a
        for v in sorted(s.vat, key=lambda v: v[2] + v[4]):
            n = v[0]
            if len(v) > 5 and m not in v[5]:
                continue
            q = lay(n, m)
            bong_vat(p, n, v[1], v[2], q)
            p.blit(q, v[1], v[2])
        if chan:
            for y, x in zip(*np.nonzero(s.chan | np.isin(s.kind[3::8, 3::8], list("wnr")))):
                p.a[y * 8 : y * 8 + 8, x * 8 : x * 8 + 8, 0] = np.minimum(
                    255, p.a[y * 8 : y * 8 + 8, x * 8 : x * 8 + 8, 0].astype(int) + 70
                )
            for c in s.cua:
                p.frame(c[0], c[1], c[2], c[3], "#ff00ff")
            for n, c in s.cho.items():
                p.rect(c[0] - 2, c[1] - 2, 4, 4, "#0000ff")
        q = (
            p.a
            if k == 1
            else cv2.resize(p.a, None, fx=k, fy=k, interpolation=cv2.INTER_AREA if k < 1 else cv2.INTER_NEAREST)
        )
        cv2.imwrite(f, q[..., ::-1])


GIU = {int(v[1:], 16) for q in DOI.values() for v in q}


def nam_bit(c):
    """A colour as it is after rounding to five bits."""
    r = [(c >> k) & 255 for k in (16, 8, 0)]
    r = [(v >> 3 << 3) | (v >> 5) for v in r]
    return r[0] << 16 | r[1] << 8 | r[2]


GIU5 = {nam_bit(c) for c in GIU}


def luu_png(a, f):
    """Palette PNG. With more than 256 colours the rare ones go to their nearest neighbour; those of nen.py always stay."""
    from PIL import Image

    if a.shape[-1] != 3:
        Image.fromarray(a).save(f)
        return
    k = (a[..., 0].astype(np.int32) << 16) | (a[..., 1].astype(np.int32) << 8) | a[..., 2]
    u, inv, n = np.unique(k, return_inverse=True, return_counts=True)
    inv = inv.reshape(k.shape)
    if len(u) > 256:
        wave = lambda c: (c & 7) != ((c >> 5) & 7)
        w = n + np.array([10**10 if wave(c) and q > 30 else 10**9 if c in GIU5 and q > 40 else 0 for c, q in zip(u, n)])
        keep = np.sort(np.argsort(-w)[:256])
        rgb = np.stack([u >> 16, (u >> 8) & 255, u & 255], 1).astype(int)
        d = ((rgb[:, None] - rgb[keep][None]) ** 2 * np.array([3, 4, 2])).sum(-1)
        fam = np.array([(c & 7) ^ ((c >> 5) & 7) for c in u])
        d = d + 10**6 * (fam[:, None] != fam[keep][None])  # waves stay with their own family
        inv = d.argmin(1)[inv]
        u = u[keep]
    im = Image.fromarray(inv.astype(np.uint8), "P")
    im.putpalette(np.stack([u >> 16, (u >> 8) & 255, u & 255], 1).astype(np.uint8).tobytes())
    im.save(f, optimize=False)


def lay(n, m=0):
    """Sprite by name for a season: name.m, else plain name; @name = building (snowed over in winter)."""
    if not isinstance(n, str):  # a boulder
        _, w, h, sd, k, reu = n
        a = tang(w, h, sd, k, reu if m != 3 else 0)
        return tang_tuyet(a, 2, sd % 7) if m == 3 else a
    if n[0] == "@":
        if n[1:] in NHA4:
            return NHA4[n[1:]][m]
        a, cx, sn = NHA[n[1:]]
        return a if m != 3 or not sn else tuyet_mai(a, *sn)
    return VT.get(f"{n}.{m}", VT.get(n))


CHAN_RIENG = dict(
    cay_chuoi=(40, 12), cay_cau=(8, 7), cay_lieu=(14, 9), gian_hoa=(70, 9), gian_bau=(66, 9), bon_tron=(60, 28), ban_tra=(54, 16), day_phoi=(70, 6), bang_tin=(46, 10),
    cot_den=(8, 8), bien_duong=(8, 6), homthu=(8, 8), thung=(42, 18), gieng=(46, 18), kho_rom=(50, 20), dong_rom=(48, 18), mieu=(36, 16), to_chim=(8, 8), xe_hoa=(36, 9),
    xe_dap=(38, 7), chum_nuoc=(20, 12), coi_da=(22, 11), gio_qua=(38, 10), cui=(32, 12), bon_da=(38, 14), bui_cam=(26, 11), bui_hong=(24, 11), bui_vang=(24, 10), ghe_dai=(32, 9),
    than_go=(56, 11), du_bien=(10, 6), lau_dai_cat=(30, 10), gia_ca=(46, 10), choi=(72, 14), che=(46, 10), thung_chai=(34, 12), chai_luoi=(50, 6), suoi_nong=(92, 50), cay_dau=(20, 8), cay_dua=(12, 8),
)


def HOP(n, w, h):
    if n in CHAN_RIENG:
        return CHAN_RIENG[n]
    if n.startswith("luong_"):
        return (w - 2, h - 16)
    if n == "cay_da":
        return (70, 22)
    if n.startswith("cay_"):
        return (13, 8)
    if n.startswith("tre"):
        return (w - 8, 14)
    if n.startswith("bui"):
        return (w - 6, 8)
    if n in ("co1", "co2", "hoa_dai", "la_rung", "sen", "lasen", "lau", "nam0", "nam1", "duong_xi"):
        return None
    if n.startswith("sap_"):
        return (w - 4, 20)
    if n in ("cot_den", "bien_duong", "cot_co", "to_ong", "bu_nhin", "homthu"):
        return (10, 8)
    if n in ("gieng",):
        return (22, 14)
    return (max(8, w - 4), min(14, max(6, h - 4)))


def bong_vat(p, n, x, y, a):
    """Soft shadow under a thing."""
    h, w = a.shape[:2]
    if n[0] == "@":
        p.shade(np.ones((8, w - 4), bool), x + 4, y + h - 7, col="#2a2048", k=0.22)
        return
    if n == "cay_da":
        p.oval(x + w // 2, y + h - 4, 54, 9, col="#2a2048", k=0.28)
        return
    if n.startswith("cay_"):
        p.oval(x + w // 2, y + h - 3, int(w * 0.36), 5, col="#2a2048", k=0.28)
        return
    if (
        n.startswith("vuon_")
        or n in ("co1", "co2", "hoa_dai", "la_rung", "sen", "lasen", "canh")
        or n.startswith(("suoi", "thuyen", "thung_chai"))
    ):
        return
    p.oval(x + w // 2, y + h - 2, max(4, int(w * 0.46)), 3, col="#2a2048", k=0.26)


for k_, (u_, v_) in CAY.items():
    VT["vuon_" + k_] = np.vstack([v_, v_[:0]])
