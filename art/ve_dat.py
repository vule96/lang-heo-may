"""Outdoor ground: grass, paths, fields, water, sand, cliffs, planks. Drawn once in spring colours, then repainted colour by colour for the other seasons."""

from canh_vat import *
import base64
import json
import zlib

T = 16
XUAN = dict(b=GR["b"], l=GR["l"], d=GR["d"], D=GR["D"], O=GR["O"])
LUA = [
    {},
    {"#76d052": "#5cc046", "#4eae44": "#3c983c", "#9ad8e4": "#8cccd8"},
    {"#76d052": "#f4d050", "#4eae44": "#cc9c30", "#9ad8e4": "#dcbc74", "#7cc0d0": "#c49c58"},
    {"#76d052": "#d8d0c0", "#4eae44": "#b4a898", "#9ad8e4": "#f0f3fa", "#7cc0d0": "#d4deee"},
]  # rice through the year
MUA_DAT = [
    {},
    {
        "#9cdc66": "#86d04e",
        "#b8ec88": "#a6e46c",
        "#80c856": "#68b844",
        "#58a648": "#48a03e",
        "#3c8442": "#2f7a3c",
        "#f48eb0": "#ffd24d",
    },
    {
        "#9cdc66": "#d8cc68",
        "#b8ec88": "#ece28c",
        "#80c856": "#bcae50",
        "#58a648": "#94903e",
        "#3c8442": "#6c6c34",
        "#f48eb0": "#f08a3c",
        "#ffffff": "#fff2c0",
    },
    {
        "#9cdc66": "#f0f5fe",
        "#b8ec88": "#ffffff",
        "#80c856": "#dce6f4",
        "#58a648": "#bccce6",
        "#3c8442": "#8fa6ca",
        "#f48eb0": "#f0f5fe",
        "#fbce50": "#f0f5fe",
        "#ffffff": "#ffffff",
        "#f6e2ac": "#e6e2ea",
        "#dcbc7e": "#c2c4d6",
        "#e6cb8e": "#d4d4e2",
        "#fff2c8": "#f6f4fa",
        "#e2b27a": "#dccfc8",
        "#b97f4c": "#a4948e",
        "#d19c62": "#c8b8b2",
        "#f0c894": "#ece2dc",
        "#5cb4ee": "#6cb0e0",
        "#4ba2e2": "#5a9ed2",
        "#f8e6b0": "#f4f2f0",
        "#d0ac64": "#c4c4cc",
        "#ead09a": "#e2e0e4",
        "#fff6d4": "#ffffff",
    },
]
for i_ in range(4):
    MUA_DAT[i_].update(LUA[i_])


def khac_mua(a, m):
    """Repaint exact palette colours."""
    if not m:
        return a.copy()
    k = (a[..., 0].astype(np.int32) << 16) | (a[..., 1].astype(np.int32) << 8) | a[..., 2]
    o = a.copy()
    for u, v in MUA_DAT[m].items():
        o[k == int(u[1:], 16)] = C(v)
    return o


class Dat:
    """A map under construction. All coordinates are tiles (fractions allowed)."""

    def __init__(s, id, ten, w, h, seed=1, nen="co"):
        s.id, s.ten, s.w, s.h, s.seed = id, ten, w, h, seed
        s.p = Pix(w=w * T, h=h * T)
        s.kind = np.full((h * T, w * T), "g", "U1")
        s.vat, s.cua, s.cho, s.vung, s.extra = [], [], {}, {}, {}
        s.chan = np.zeros((h * 2, w * 2), bool)
        s.busy = np.zeros((h * T, w * T), bool)
        s.r = rng(seed + 100)
        s.season_only = []
        grass(s.p, seed, int(rng(seed).integers(0, 16)), int(rng(seed + 1).integers(0, 16)))

    def R(s, q):
        return [tuple(int(round(v * T)) for v in t) for t in q]

    def mask(s, rects, r=6):
        return rmask(s.p.h, s.p.w, s.R(rects), r)

    def duong(s, rects, k="p"):
        m = path(s.p, s.R(rects), s.seed)
        s.kind[m] = k
        s.busy |= m
        return m

    def ruong(s, rects):
        m = soil(s.p, s.R(rects), s.seed)
        s.kind[m] = "s"
        s.busy |= m
        return m

    def nuoc(s, rects=None, m=None, k="w", r=10, bank=True):
        """River, pond, lake."""
        m = fringe(rmask(s.p.h, s.p.w, s.R(rects), r) if m is None else m)
        s.p.fill(m, "#5cb4ee")
        if bank:
            for n, c in ((7, "#4ba2e2"), (4, "#8a6a48"), (3, "#a98458"), (1, "#6d4c3a")):
                s.p.fill(m & ~sh(m, 0, n), c)
            lo = m & ~sh(m, 0, -1)
            s.p.fill(lo, "#c8ecff")
            s.p.fill(m & ~sh(m, 1, 0) & sh(m, 0, 6), "#c8ecff")
            s.p.fill(m & ~sh(m, -1, 0) & sh(m, 0, 6), "#c8ecff")
            s.p.fill(nb(m) & ~m, GR["O"])
        s.kind[m] = k
        s.busy |= m
        return m

    def cat(s, m):
        """Beach sand."""
        m = fringe(m)
        s.p.fill(m, "#f8e6b0")
        r = rng(s.seed + 5)
        h, w = m.shape
        for _ in range(int(m.sum() / 70)):
            x, y = int(r.integers(0, w - 3)), int(r.integers(0, h - 1))
            if m[y, x] and m[y, x + 2]:
                s.p.a[y, x : x + int(r.integers(1, 4))] = C(("#ead09a", "#fff6d4")[int(r.integers(2))])
        s.p.fill(nb(m) & ~m & (s.kind == "g"), "#d0ac64")
        s.kind[m] = "c"
        return m

    def bien(s, m):
        """Sea, with a foam line and a wet rim."""
        rim = m.copy()
        for _ in range(5):
            rim = nb(rim)
        s.p.fill(rim & ~m & (s.kind == "c"), "#e8cc8c")
        s.p.fill(m, "#4ea8e4")
        q = m.copy()
        for i, c in ((0, "#ffffff"), (3, "#bfe8fc"), (6, "#8fd4f8"), (14, "#6cc0f0")):
            e = m.copy()
            for _ in range(i):
                e = e & sh(e, 0, 1) & sh(e, 1, 0) & sh(e, -1, 0) & sh(e, 0, -1)
            z = e & ~(sh(e, 0, 2) & sh(e, 2, 0) & sh(e, -2, 0))
            s.p.fill(z, c)
        s.kind[m] = "n"
        s.busy |= m
        return m

    def vach(s, rects, cao=2.0, grey=False, r=8):
        """Higher ground: its southern edge drops as a rock face `cao` tiles high."""
        H_ = int(cao * T)
        m = rmask(s.p.h, s.p.w, s.R(rects), r)
        f = np.zeros_like(m)
        for k in range(1, H_ + 1):
            f |= sh(m, 0, k, False)
        f &= ~m
        hi, ba, sh_, dp = (
            ("#c8c4d0", "#a09cb0", "#7c788e", "#55516a") if grey else ("#d8b48c", "#b88c68", "#8e6650", "#5e4038")
        )
        yy, xx = np.mgrid[0 : s.p.h, 0 : s.p.w]
        wob = (3 * np.sin(xx * 0.21) + 2 * np.sin(xx * 0.53 + 1)).astype(int)
        s.p.fill(f, ba)
        q = (xx + wob // 2) % 23
        s.p.fill(f & (q < 3), sh_)
        s.p.fill(f & (q > 3) & (q < 8), hi)
        s.p.fill(f & ((yy + wob) % 13 < 2), sh_)
        s.p.fill(f & ((yy + wob) % 13 == 2), hi)
        s.p.fill(f & ~sh(m | f, 0, -3), dp)
        s.p.fill(f & ~sh(m | f, 0, -1), "#3c2a30")
        s.p.fill(f & sh(m, 0, 3, False), dp)
        s.p.fill(f & ~sh(m | f, 1, 0), dp)
        s.p.fill(f & ~sh(m | f, -1, 0), dp)
        ov = (
            f
            & sh(m, 0, 4, False)
            & (
                sh(m, 0, 2, False) | (sh(m, 0, 4, False) & (xx % 5 < 2))
            )
        )
        s.p.fill(ov, GR["D"])
        s.p.fill(f & sh(m, 0, 1, False), GR["d"])
        edge = m & ~(sh(m, 2, 0) & sh(m, -2, 0) & sh(m, 0, 2))
        s.p.fill(edge, GR["D"])
        s.p.fill(m & ~(sh(m, 1, 0) & sh(m, -1, 0) & sh(m, 0, 1)), GR["O"])
        s.kind[f] = "r"
        s.busy |= f
        s.busy |= edge
        e2 = m & ~(sh(m, 6, 0) & sh(m, -6, 0) & sh(m, 0, 6))
        s.kind[e2 & (s.kind == "g")] = "r"
        return m

    def bac(s, x, y, w, h, grey=False):
        """Stone steps up a rock face."""
        X, Y, W_, H_ = [int(v * T) for v in (x, y, w, h)]
        s.p.rect(X - 3, Y, W_ + 6, H_, "#6d5c6a")
        for j in range(0, H_, 5):
            s.p.rect(X, Y + j, W_, 4, "#d8d0cc")
            s.p.rect(X, Y + j, W_, 1, "#f6f0ea")
            s.p.rect(X, Y + j + 4, W_, 1, "#8a7c86")
        s.kind[Y - 8 : Y + H_ + 6, X : X + W_] = "p"
        s.busy[Y : Y + H_, X - 4 : X + W_ + 4] = True

    def van(s, x, y, w, h, doc=False, rail=True):
        """Planks over water: bridge or pier."""
        X, Y, W_, H_ = [int(v * T) for v in (x, y, w, h)]
        s.p.rect(X, Y + H_, W_, 4, "#3a6ea8")
        s.p.rect(X - 1, Y - 1, W_ + 2, H_ + 2, "#5a352c")
        if doc:
            for j in range(0, H_, 6):
                s.p.rect(X, Y + j, W_, 5, "#d9985e")
                s.p.rect(X, Y + j, W_, 1, "#f0c08a")
                s.p.rect(X, Y + j + 4, W_, 1, "#b87846")
                s.p.rect(X + 2, Y + j + 2, 1, 1, "#7a442f")
                s.p.rect(X + W_ - 3, Y + j + 2, 1, 1, "#7a442f")
        else:
            for i in range(0, W_, 6):
                s.p.rect(X + i, Y, 5, H_, "#d9985e")
                s.p.rect(X + i, Y, 1, H_, "#f0c08a")
                s.p.rect(X + i + 4, Y, 1, H_, "#b87846")
                s.p.rect(X + i + 2, Y + 2, 1, 1, "#7a442f")
                s.p.rect(X + i + 2, Y + H_ - 3, 1, 1, "#7a442f")
        x0 = max(0, X)  # a bridge may come in over the edge of the map
        s.kind[Y : Y + H_, x0 : X + W_] = "v"
        s.busy[Y - 4 : Y + H_ + 4, x0 : X + W_] = True

    def lua(s, x, y, w, h):
        """Flooded rice field with rows of seedlings."""
        X, Y, W_, H_ = [int(v * T) for v in (x, y, w, h)]
        s.p.rect(X - 3, Y - 3, W_ + 6, H_ + 6, GR["O"])
        s.p.rect(X - 2, Y - 2, W_ + 4, H_ + 4, "#a98458")
        s.p.rect(X, Y, W_, H_, "#9ad8e4")
        s.p.rect(X, Y, W_, 3, "#7cc0d0")
        for j in range(Y + 5, Y + H_ - 3, 7):
            for i in range(X + 3 + (j // 7 % 2) * 3, X + W_ - 5, 7):
                s.p.rect(i, j - 2, 1, 4, "#76d052")
                s.p.rect(i + 2, j - 3, 1, 5, "#76d052")
                s.p.rect(i + 4, j - 2, 1, 4, "#76d052")
                s.p.rect(i + 1, j, 1, 2, "#4eae44")
                s.p.rect(i + 3, j, 1, 2, "#4eae44")
        s.kind[Y : Y + H_, X : X + W_] = "l"
        s.busy[Y - 4 : Y + H_ + 4, X - 4 : X + W_ + 4] = True
        s.khoa(X, Y, W_, H_)

    def vuon(s, x, y, w, h, cay_):
        """Kitchen garden: a soil bed with a few rows, only to look at."""
        m = soil(s.p, s.R([(x, y, w, h)]), s.seed)
        s.kind[m] = "s"
        s.busy |= m
        for j in range(int(h - 0.4)):
            for i in range(int(w - 0.4)):
                s.dat("vuon_" + cay_[j % len(cay_)], x + 0.8 + i, y + 1.2 + j, (12, 10))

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
        s.khoa(L + 5, Y - 46, w - 10, 41)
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
        """Fence along a horizontal or vertical line."""
        w = lay(n).shape[1] / T - 1 / T
        if y0 == y1:
            x = x0
            while x < x1 - 0.01:
                if not any(a <= x + w / 2 <= b for a, b in gap):
                    s.dat(n, x + w / 2, y0, (w * T + 2, 7))
                x += w
        else:
            y = y0
            while y < y1 + 0.01:
                if not any(a <= y <= b for a, b in gap):
                    s.dat("coc_" + n, x0, y, (6, 14))
                y += 0.8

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
        s.chan |= np.isin(k8, list("wnr"))
        d = os.path.join(out, "ban_do")
        os.makedirs(d, exist_ok=True)
        for m in range(4):
            a = khac_mua(s.p.a, m)
            f = getattr(s, "them_mua", None)
            a = f(a, m) if f else a
            q = a.astype(np.uint16) >> 3
            a = ((q << 3) | (q >> 2)).astype(np.uint8)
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
        )

    def xem(s, f, m=0, k=1, chan=False):
        a = khac_mua(s.p.a, m)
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


def luu_png(a, f):
    """Palette PNG when it fits in 256 colours."""
    from PIL import Image

    u = np.unique(a.reshape(-1, a.shape[-1]), axis=0)
    im = Image.fromarray(a)
    if a.shape[-1] == 3 and len(u) <= 256:
        im = im.convert("P", palette=Image.ADAPTIVE, colors=min(256, len(u)))
    im.save(f)


def lay(n, m=0):
    """Sprite by name for a season: name.m, else plain name; @name = building (snowed over in winter)."""
    if n[0] == "@":
        a, cx, sn = NHA[n[1:]]
        return a if m != 3 or not sn else tuyet_mai(a, *sn)
    return VT.get(f"{n}.{m}", VT.get(n))


def HOP(n, w, h):
    if n == "cay_da":
        return (70, 22)
    if n.startswith("cay_"):
        return (13, 8)
    if n.startswith("tre"):
        return (w - 8, 14)
    if n.startswith("bui"):
        return (w - 6, 8)
    if n in ("co1", "co2", "hoa_dai", "la_rung", "sen", "lasen", "lau"):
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
# fence posts for vertical runs
VT["coc_rao"] = spr(
    """
..##..
.#aa#.
#abbc#
#abbc#
#abbc#
#abbc#
#abbc#
#abbc#
#abbc#
#abbc#
#abbc#
#abbc#
#bccc#
.####.
""",
    dict(PAL, **{"#": "#6b3a2c"}),
)
VT["coc_rao_tre"] = spr(
    """
..##..
.#ll#.
#lggG#
#lggG#
#GGGG#
#lggG#
#lggG#
#lggG#
#GGGG#
#lggG#
#lggG#
#lggG#
#GGGG#
.####.
""",
    dict(PAL, **{"#": "#2b5a3a"}),
)
VT["coc_rao_da"] = da_to(22, 20, 3)
VT["coc_rao.3"] = tang_tuyet(VT["coc_rao"], 2)
VT["coc_rao_tre.3"] = tang_tuyet(VT["coc_rao_tre"], 2)
