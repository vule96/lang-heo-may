"""Walking figures for everybody, 30x42, from the same description as the portrait: two and a half heads tall, each with a build, a face, a
cut of hair and clothes of his own. frame(spec, direction, frame, feeling): directions xuong (down), len (up), trai (left; right is a mirror);
frames 0 stand, 1 and 2 steps, and for the player 3 arms up, 4 push, 5 hands on the knees, 6 kneel, 7 a hand to the brow, 8 sit.
"""

from mat import SKIN, HAIR, tone, C, mix, np, nb
from nho import nho
import dau
from dau import NET

FW, FH = 30, 42
DAT = 40  # the row of the soles
INK = "#40283c"
GHE = 6  # rows from the soles up to the seat of a stool


def ramp(c):
    """Light, base, shade, and the line where something else lies over it."""
    return tone(c, 0.3), c, tone(c, -0.22), mix(tone(c, -0.48), INK, 0.35)


def tron(m):
    """Takes the corners off a mask."""
    q = np.pad(m, 1)
    u, d, l, r = q[:-2, 1:-1], q[2:, 1:-1], q[1:-1, :-2], q[1:-1, 2:]
    return m & ~((~u & ~l) | (~u & ~r) | (~d & ~l) | (~d & ~r))


class Tranh:
    """A small canvas: every part gets light from the upper left and shade at the lower right, and draws a line into what lies beneath."""

    def __init__(s):
        s.a = np.zeros((FH, FW, 3), np.uint8)
        s.z = np.zeros((FH, FW), bool)
        s.d = np.zeros((FH, FW, 3), np.uint8)

    def m(s, rows):
        """{row: (first, last column)} as a mask."""
        o = np.zeros((FH, FW), bool)
        for y, (a, b) in rows.items():
            if 0 <= y < FH and b >= a:
                o[y, max(0, a) : max(0, b + 1)] = True
        return o

    def cho(s, pts, w):
        """A limb: a brush of w pixels drawn through the points."""
        o = np.zeros((FH, FW), bool)
        for (x0, y0), (x1, y1) in zip(pts, pts[1:]):
            n = max(1, int(max(abs(x1 - x0), abs(y1 - y0)) * 2))
            for i in range(n + 1):
                x, y = x0 + (x1 - x0) * i / n, y0 + (y1 - y0) * i / n
                X, Y = int(np.floor(x - w / 2 + 0.5)), int(np.floor(y - w / 2 + 0.5))
                o[max(0, Y) : max(0, Y + w), max(0, X) : max(0, X + w)] = True
        return tron(o) if w > 2 else o

    def mieng(s, m, r, hi=1, sh=1, vien=True):
        if vien:
            e = nb(m) & ~m & s.z
            s.a[e] = s.d[e]
        up, dn = np.zeros_like(m), np.zeros_like(m)
        if hi:
            up[hi:, hi:] = m[:-hi, :-hi]
        if sh:
            dn[:-sh, :-sh] = m[sh:, sh:]
        s.a[m] = C(r[1])
        if sh:
            s.a[m & ~dn] = C(r[2])
        if hi:
            s.a[m & ~up & (dn if sh else m)] = C(r[0])
        s.d[m] = C(r[3])
        s.z |= m

    def cham(s, x, y, c, trong=None):
        """One pixel; trong = only inside this mask."""
        if 0 <= x < FW and 0 <= y < FH and (trong is None or trong[y, x]):
            s.a[y, x] = C(c)
            s.z[y, x] = True
            if trong is None and not s.d[y, x].any():
                s.d[y, x] = C(INK)

    def hinh(s, q, d, trong=()):
        """Pixels drawn elsewhere: {(x, y): colour}, d = the colour of their outline, which spares the places in trong."""
        m = np.zeros((FH, FW), bool)
        for x, y in q:
            if 0 <= x < FW and 0 <= y < FH:
                m[y, x] = True
        e = nb(m) & ~m & s.z
        for x, y in trong:
            if 0 <= x < FW and 0 <= y < FH:
                e[y, x] = False
        s.a[e] = C(d)
        for (x, y), c in q.items():
            if 0 <= x < FW and 0 <= y < FH:
                s.a[y, x] = C(c)
        s.d[m] = C(d)
        s.z |= m

    def xong(s):
        o = np.zeros((FH, FW, 4), np.uint8)
        o[..., :3] = s.a
        o[s.z, 3] = 255
        e = nb(s.z) & ~s.z
        for dy, dx in ((1, 0), (0, 1), (0, -1), (-1, 0)):  # the outline is a dark tone of what it goes round
            q = np.roll(s.z, (dy, dx), (0, 1)) & e
            o[q, :3] = np.roll(s.d, (dy, dx), (0, 1))[q]
        o[e, 3] = 255
        return o


# ---------------------------------------------------------------- builds
# T rows of the trunk with half its width from the front; F, B = what lies before and behind the middle from the side; L rows of leg,
# tay = how thick an arm is, xoe = how far it stands off, co = rows of neck, cui = the head sinks forward
N, V = "nam", "nu"
DANG = {
    ("thuong", N): dict(T=(3, 5, 5, 5, 5, 5, 5, 5, 5), F=(2, 3, 4, 4, 4, 4, 4, 4, 4), B=(2, 3, 4, 4, 4, 3, 3, 4, 4), L=6, tay=3, xoe=2, co=1),
    ("thuong", V): dict(T=(2, 4, 4, 4, 3, 3, 4, 5, 5), F=(1, 3, 4, 4, 3, 3, 3, 3, 3), B=(2, 3, 3, 3, 3, 3, 4, 4, 4), L=6, tay=2, xoe=2, co=1),
    ("cao", N): dict(T=(3, 5, 6, 6, 5, 5, 5, 5, 5, 5), F=(2, 3, 4, 4, 4, 4, 4, 4, 4, 4), B=(2, 3, 4, 4, 4, 4, 3, 3, 4, 4), L=8, tay=3, xoe=2, co=1),
    ("cao", V): dict(T=(2, 4, 4, 4, 3, 3, 3, 4, 5, 5), F=(1, 3, 4, 4, 3, 3, 3, 3, 3, 3), B=(2, 3, 3, 3, 3, 3, 3, 4, 4, 4), L=8, tay=2, xoe=2, co=1),
    ("gay_cao", N): dict(T=(2, 4, 4, 4, 4, 4, 4, 4, 4, 4), F=(1, 2, 3, 3, 3, 3, 3, 3, 3, 3), B=(2, 3, 3, 3, 3, 3, 3, 3, 3, 3), L=9, tay=2, xoe=2, co=2),
    ("gay_cao", V): dict(T=(2, 3, 4, 4, 3, 3, 3, 4, 4, 4), F=(1, 2, 3, 3, 3, 2, 2, 3, 3, 3), B=(2, 3, 3, 3, 3, 3, 3, 3, 4, 4), L=9, tay=2, xoe=2, co=1),
    ("om", N): dict(T=(2, 4, 4, 4, 4, 4, 4, 4, 4), F=(1, 2, 3, 3, 3, 3, 3, 3, 3), B=(2, 3, 3, 3, 3, 3, 3, 3, 3), L=7, tay=2, xoe=2, co=1),
    ("om", V): dict(T=(2, 3, 4, 4, 3, 3, 3, 4, 4), F=(1, 2, 3, 3, 3, 2, 2, 3, 3), B=(2, 3, 3, 3, 3, 3, 3, 4, 4), L=6, tay=2, xoe=2, co=1),
    ("lun", N): dict(T=(3, 5, 5, 5, 5, 5, 5), F=(2, 3, 4, 4, 4, 4, 4), B=(2, 3, 4, 4, 4, 4, 4), L=4, tay=3, xoe=1, co=0),
    ("lun", V): dict(T=(2, 4, 4, 4, 4, 5, 5), F=(1, 3, 4, 4, 3, 3, 3), B=(2, 3, 3, 3, 3, 4, 4), L=4, tay=2, xoe=2, co=0),
    ("map", N): dict(T=(3, 5, 6, 6, 7, 7, 7, 7, 6), F=(2, 4, 5, 6, 6, 7, 7, 6, 5), B=(3, 4, 4, 4, 4, 4, 4, 4, 4), L=5, tay=3, xoe=1, co=0),
    ("map", V): dict(T=(3, 5, 6, 6, 6, 6, 7, 7, 7), F=(2, 4, 5, 5, 5, 5, 5, 5, 4), B=(3, 4, 4, 4, 4, 4, 5, 5, 5), L=5, tay=3, xoe=1, co=0),
    ("beo", N): dict(T=(4, 6, 7, 8, 9, 9, 9, 9, 9, 8), F=(3, 5, 6, 7, 8, 9, 9, 9, 8, 7), B=(3, 5, 5, 5, 5, 5, 5, 5, 5, 5), L=4, tay=4, xoe=0, co=0),
    ("beo", V): dict(T=(3, 5, 7, 7, 7, 8, 9, 9, 9, 8), F=(2, 4, 6, 7, 6, 6, 7, 7, 6, 6), B=(3, 5, 5, 5, 5, 5, 6, 6, 6, 6), L=4, tay=4, xoe=0, co=0),
    ("lun_map", N): dict(T=(4, 6, 7, 8, 8, 8, 8, 7), F=(3, 5, 6, 7, 8, 8, 7, 6), B=(3, 5, 5, 5, 5, 5, 5, 5), L=3, tay=4, xoe=0, co=0),
    ("lun_map", V): dict(T=(3, 5, 6, 7, 7, 8, 8, 8), F=(2, 5, 6, 6, 6, 6, 6, 6), B=(3, 4, 5, 5, 5, 6, 6, 6), L=3, tay=3, xoe=1, co=0),
    ("luc", N): dict(T=(5, 7, 8, 8, 7, 7, 6, 6, 6, 6), F=(3, 5, 6, 6, 5, 5, 4, 4, 4, 4), B=(3, 5, 5, 5, 5, 4, 4, 4, 4, 4), L=6, tay=4, xoe=1, co=0),
    ("luc", V): dict(T=(3, 6, 6, 6, 5, 5, 5, 5, 5), F=(2, 4, 5, 5, 4, 4, 4, 4, 4), B=(3, 4, 4, 4, 4, 4, 4, 4, 4), L=7, tay=3, xoe=2, co=1),
    ("cong", N): dict(T=(4, 5, 5, 5, 5, 5, 5, 5), F=(3, 4, 4, 4, 4, 4, 4, 3), B=(5, 6, 6, 5, 5, 4, 4, 4), L=5, tay=2, xoe=1, co=0, cui=(-4, 2)),
    ("cong", V): dict(T=(4, 5, 5, 5, 5, 5, 5), F=(3, 4, 4, 4, 4, 4, 3), B=(5, 6, 6, 5, 4, 4, 4), L=4, tay=2, xoe=1, co=0, cui=(-4, 2)),
    ("be", N): dict(T=(2, 4, 4, 4, 4, 4), F=(1, 3, 3, 3, 3, 3), B=(2, 3, 3, 3, 3, 3), L=4, tay=2, xoe=1, co=0),
    ("be_gay", N): dict(T=(2, 3, 3, 3, 3, 3), F=(1, 2, 3, 3, 3, 2), B=(2, 2, 2, 2, 2, 3), L=5, tay=2, xoe=1, co=0),
    ("be_bu", N): dict(T=(3, 5, 5, 6, 6, 5), F=(2, 4, 5, 5, 5, 4), B=(3, 3, 4, 4, 4, 4), L=3, tay=3, xoe=0, co=0),
    ("be_lon", N): dict(T=(2, 4, 4, 4, 4, 4, 4, 4), F=(1, 3, 3, 3, 3, 3, 3, 3), B=(2, 3, 3, 3, 3, 3, 3, 3), L=6, tay=2, xoe=2, co=0),
    ("be_ti", N): dict(T=(3, 4, 4, 4), F=(2, 3, 4, 4), B=(2, 3, 3, 3), L=2, tay=2, xoe=1, co=0),
}
NGAN = ("co_tron", "soc", "yem_jean", "tap_de")  # short sleeves
DAI = ("ao_dai", "the", "yem", "blouse")  # what hangs over the legs


def dang(p):
    k = p.get("dang", "be" if p.get("age") == "tre" else "thuong")
    return DANG.get((k, p.get("sex", "nu"))) or DANG[k, N]


def mau(p):
    """Ramps of what he wears."""
    c, c2 = p.get("c", "#7fd084"), p.get("c2", "#ffd870")
    a = p.get("ao", "co_tron")
    q = p.get("quan") or dict(ba_ba="#4a4458", yem=mix(tone(c, -0.3), "#4a2a48", 0.45), ao_dai="#fff4e8", the="#fff4e8", tap_de="#5a6a8a", blouse="#6a7a9a", gi_le="#6a5a4a", soc="#4a5a86", ca_ro="#5a6a8c", so_mi="#6a5a5a").get(a, "#6a5a7a")
    if a == "yem_jean":
        q, c, c2 = c, c2, c
    if a == "blouse":
        c2, c = c, "#f6f8fc"
    if a == "gi_le":
        c, c2 = "#fbf4ea", c
    return dict(ao=ramp(c), hai=ramp(c2), quan=ramp(q), giay=ramp(p.get("giay", "#8a5236")))


# ---------------------------------------------------------------- poses: hands and feet, from the front and from the side


def tay_truoc(g, f):
    """Both arms from the front as points from the shoulder: (left on the picture, right on the picture)."""
    T = g["T"]
    n = len(T)
    l = n - 2 + (n > 6)
    x = g["xoe"]
    be = lambda i: max(0, T[i] - T[1] - 1)  # a belly pushes them aside
    a = [(0, 0), (-x * 0.6 - be(n // 2), l * 0.5), (-x - be(n - 2), l)]
    if f == 1:
        return [(0, 0), (-x - be(n // 2), l * 0.45), (-x + 1 - be(n - 2), l - 2)], [(0, 0), (x + 0.6 + be(n // 2), l * 0.5), (x + 1 + be(n - 2), l - 1)]
    if f == 3:  # up in the air
        return [(0, 0), (-3, -3), (-3, -9)], [(0, 0), (3, -3), (3, -9)]
    if f == 4:  # before the chest
        return [(0, 0), (-1, l * 0.5), (4, l * 0.62)], [(0, 0), (1, l * 0.5), (-4, l * 0.62)]
    if f == 5:
        return [(0, 0), (-2, l * 0.5), (0, l)], [(0, 0), (2, l * 0.5), (0, l)]
    if f in (6, 8):
        return [(0, 0), (-1, l * 0.5), (0, l - 1)], [(0, 0), (1, l * 0.5), (0, l - 1)]
    if f == 9:  # in his lap
        return [(0, 0), (-0.4, l * 0.5), (2.4, l - 0.4)], [(0, 0), (0.4, l * 0.5), (-2.4, l - 0.4)]
    if f == 7:
        return a, [(0, 0), (4, -1), (1, -7)]
    if f == 20:  # sowing: a hand in the bag at his belt, then one arm flung up, then both
        return [(0, 0), (-2, l * 0.5), (1, l - 1)], [(0, 0), (0.5, l * 0.6), (-6, l - 1)]
    if f == 21:
        return [(0, 0), (-2, l * 0.5), (1, l - 1)], [(0, 0), (5, -4), (6, -15)]
    if f == 22:
        return [(0, 0), (-5, -4), (-6, -14)], [(0, 0), (5, -4), (6, -14)]
    return a, [(-u, v) for u, v in a]


def tay_ngang(g, f):
    """(near arm, far arm) from the side."""
    n = len(g["T"])
    l = n - 2 + (n > 6)
    if f == 1:
        return [(0, 0), (-1, l * 0.5), (-4, l - 1)], [(0, 0), (2, l * 0.5), (4, l - 2)]
    if f == 2:
        return [(0, 0), (2, l * 0.5), (4, l - 2)], [(0, 0), (-1, l * 0.5), (-4, l - 1)]
    if f == 3:
        return [(0, 0), (-3, -3), (-4, -9)], [(0, 0), (-1, -4), (-1, -10)]
    if f == 4:
        return [(0, 0), (-3, l * 0.4), (-7, l * 0.4)], [(0, 0), (-3, l * 0.3), (-7, l * 0.25)]
    if f == 5:
        return [(-1, 0), (-2, l * 0.5), (-4, l)], [(-2, 0), (-4, l * 0.5), (-5, l)]
    if f in (6, 8):
        return [(0, 0), (-1, l * 0.5), (-3, l - 1)], [(0, 0), (-2, l * 0.5), (-4, l - 1)]
    if f == 7:
        return [(0, 0), (-4, -2), (-3, -8)], [(0, 0), (1, l * 0.5), (0, l)]
    if f == 20:
        return [(0, 0), (1, l * 0.5), (-4, l - 2)], [(0, 0), (-3, l * 0.4), (-5, l - 1)]
    if f == 21:
        return [(0, 0), (-6, -4), (-9, -15)], [(0, 0), (-3, l * 0.4), (-5, l - 1)]
    if f == 22:
        return [(0, 0), (-7, -3), (-12, -10)], [(0, 0), (-4, -5), (-7, -15)]
    if f == 9:  # on the knee
        return [(0, 0), (-0.6, l * 0.5), (-4, l - 0.6)], None
    return [(0, 0), (0.6, l * 0.5), (-0.6, l)], None


def canh_tay(t, p, g, M, S, x, y, pts, w, toi=False):
    """An arm: skin all the way, the sleeve over it."""
    r = tuple(mix(c, "#4a2a50", 0.18) for c in S) if toi else S
    ao = tuple(mix(c, "#4a2a50", 0.18) for c in M["ao"]) if toi else M["ao"]
    P = [(x + u, y + v) for u, v in pts]
    a = p.get("ao", "co_tron")
    (x0, y0), (x1, y1), (x2, y2) = P
    nho = max(2, w - 1)  # a forearm is thinner than what is above it
    if a in NGAN:
        q = [P[0], (x0 + (x1 - x0) * 0.72, y0 + (y1 - y0) * 0.72)]
        t.mieng(t.cho(P, w) if w < 3 else t.cho(P[:2], w) | t.cho(P[1:], nho), r, 1, 1)
    else:
        q = [P[0], P[1], (x1 + (x2 - x1) * 0.6, y1 + (y2 - y1) * 0.6)]
    ban = 3 if w > 2 else 2
    t.mieng(t.cho([(x2, y2 - 0.5), (x2, y2 + 0.5)], ban) if w > 2 else t.cho([(x2, y2), (x2, y2)], 2), r, 1, 1, a not in NGAN)
    m = t.cho(q, w) if len(q) < 3 or w < 3 else t.cho(q[:2], w) | t.cho(q[1:], max(nho, 3))
    t.mieng(m, ao, 1, 1)
    if a == "soc":
        for Y in range(int(y0) - 1, FH, 2):
            for X in range(FW):
                if m[min(FH - 1, max(0, Y)), X]:
                    t.cham(X, Y, M["hai"][1], m)
    if a == "ca_ro":
        for Y, X in zip(*np.where(m)):
            if X % 3 == 0 or Y % 3 == 0:
                t.cham(X, Y, M["hai"][1], m)
    return m


GIO = (3, 7, 21, 22)  # arms in the air: drawn over the head


def frame(p, d, f, mood=None):
    if p.get("hat") == "nam":
        return nho(p, d, f % 9)
    guong = f == 2 and d != "trai"  # from the front the second step is the mirror of the first
    if guong:
        f = 1
    g, M = dang(p), mau(p)
    T, L = g["T"], g["L"]
    sk = [mix(c, *dau.DA[mood]) if p.get("toi") and mood in ("xanh", "choang") else c for c in SKIN[p.get("skin", "sang")]]
    S = (sk[0], sk[0], sk[1], mix(sk[2], INK, 0.25))
    a = p.get("ao", "co_tron")
    t = Tranh()
    ngang = d == "trai"
    bob = 1 if f in (1, 2, 4) else 0
    ha = {5: 3, 6: L - 1, 8: L, 9: L - GHE}.get(f, 0)  # how far the trunk sinks
    hong = DAT - 1 - L + ha  # first row of the legs
    vai = hong - len(T) - bob * 0  # first row of the trunk
    dy = -bob  # head and trunk rise while a foot is in the air
    than = {}
    for i, h in enumerate(T):
        y = vai + i + (dy if i < len(T) - 2 else 0)
        than[y] = (15 - g["F"][i], 14 + g["B"][i]) if ngang else (15 - h, 14 + h)
        if dy and i == len(T) - 3:
            than[y + 1] = than[y]
    y0 = vai + dy
    vay = a in ("yem",) or p.get("vay")
    hb = T[-1]
    # ---- the head sits on the trunk; what hangs behind it comes first
    cx, cy = g.get("cui", (0, 0))
    hx = (cx if ngang else 0) + (-3 if f == 5 and ngang else 0)
    cam = y0 - g["co"] + cy + (2 if f == 5 else 0)  # the row of the chin
    D = dau.ve(p, d, mood)
    ox, oy = 9 + hx, cam - D["R"]
    at = lambda q: {(x + ox, y + oy): c for (x, y), c in q.items()}
    if D["sau"] and d != "len":
        t.hinh(at(D["sau"]), D["vien_toc"])
    if g["co"] or d == "len":
        w = 2 if g["tay"] < 3 else 3
        t.mieng(t.m({y: (15 - w + hx // 2, 14 + w + hx // 2) for y in range(cam - 1, y0 + 2)}), (S[2], S[2], S[2], S[3]), 0, 0)
    sy = y0 + 2
    w = g["tay"]
    if ngang:
        near, far = tay_ngang(g, f)
        sx = 14.5 + (g["B"][2] - g["F"][2]) * 0.2
        if far:
            canh_tay(t, p, g, M, S, sx, sy, far, w, True)
    chan(t, p, g, M, S, d, f, hong, hb, vay)
    ao_than(t, p, g, M, S, d, f, than, y0, hong, hb, vay)
    if ngang:
        if f not in GIO:
            canh_tay(t, p, g, M, S, sx, sy, near, w)
    else:
        l, r = tay_truoc(g, f)
        k = 15 - T[1] - w / 2 + 0.5 + (w > 3), 14 + T[1] + w / 2 + 0.5 - (w > 3)
        if d == "len" and f in (4, 20):
            l, r = [(u * 0.3, v) for u, v in l], [(u * 0.3, v) for u, v in r]
        if f not in GIO:
            canh_tay(t, p, g, M, S, k[0], sy, l, w)
            canh_tay(t, p, g, M, S, k[1], sy, r, w)
    if f >= 20 and d != "len":  # the seed bag
        x, y = (15 - g["F"][-1] - 1, hong - 2) if ngang else (15 - T[-1] + 1, hong - 2)
        t.mieng(t.m({y - 3: (x - 1, x + 2), y - 2: (x, x + 1), y - 1: (x - 1, x + 2), y: (x - 2, x + 3), y + 1: (x - 2, x + 3), y + 2: (x - 2, x + 3), y + 3: (x - 1, x + 2)}), ramp("#d8a860"), 1, 1)
        t.cham(x, y - 2, "#a34a24"), t.cham(x + 1, y - 2, "#a34a24")
    if D["sau"] and d == "len":
        t.hinh(at(D["sau"]), D["vien_toc"])
    t.hinh(at(D["mat"]), D["vien_da"])
    if D["toc"]:  # no line between a face and the hair over it
        q = {k: c for k, c in at(D["toc"]).items()}
        t.hinh(q, D["vien_toc"], trong=set(at(D["mat"])))
    if D["tren"]:
        t.hinh(at(D["tren"]), D["vien_mu"])
    if ngang and f in GIO:  # a raised arm passes before the head
        canh_tay(t, p, g, M, S, sx, sy, near, w)
    if not ngang and f in GIO:
        l, r = tay_truoc(g, f)
        k = 15 - T[1] - w / 2 + 0.5 + (w > 3), 14 + T[1] + w / 2 + 0.5 - (w > 3)
        canh_tay(t, p, g, M, S, k[0], sy, l, w)
        canh_tay(t, p, g, M, S, k[1], sy, r, w)
    if p.get("dang") == "cong":  # a stick
        x = 8 if ngang else 15 - T[1] - w - g["xoe"] - 1
        for y in range(DAT - 13, DAT + 1):
            t.cham(x, y, "#a8743c" if y % 5 else "#8a5a34")
        t.cham(x + 1, DAT - 13, "#a8743c")
    o = t.xong()
    return o[:, ::-1] if guong else o


def chan(t, p, g, M, S, d, f, hong, hb, vay):
    """Legs and shoes."""
    L, q, gi = g["L"], M["quan"], M["giay"]
    y1 = DAT - 2  # last row of the trousers
    toi = tuple(mix(c, "#3a2048", 0.25) for c in q)
    if d == "trai":
        F, B = g["F"][-1], g["B"][-1]
        w = max(3, min(5, (F + B) // 2 + 1))
        mid = 14.5 + (B - F) / 2
        if f in (1, 2):
            u = 4 if L > 3 else 2
            for s_, r in ((-1 if f == 1 else 1, toi), (1 if f == 1 else -1, q)):
                x = mid + s_ * u
                t.mieng(t.cho([(mid, hong), (mid + s_ * u * 0.45, hong + L * 0.5), (x, y1 - (s_ > 0))], w), r, 1, 1)
                k = int(round(x - w / 2))
                giay(t, k - 2, DAT - 1 - (s_ > 0), w + 1, gi, s_ > 0)
        elif f == 6:
            t.mieng(t.m({y: (15 - F - 1, 14 + B + 4) for y in range(DAT - 3, DAT)}), q)
            giay(t, 14 + B + 3, DAT - 2, 4, gi, False)
        elif f == 8:
            t.mieng(t.m({y: (15 - F - 6, 14 + B) for y in range(DAT - 3, DAT)}), q)
            giay(t, 15 - F - 8, DAT - 4, 3, gi, False)
        elif f == 9:  # the thighs along the seat, the shins down before it
            x, day = 15 - F - 4, min(DAT - 1, hong + L)
            giay(t, x - 2, day, w + 1, gi, False)
            t.mieng(t.m({y: (x, x + w - 2) for y in range(hong, day)}), q)
            t.mieng(t.m({y: (x + (y < hong), 14 + B) for y in range(hong - 1, hong + 3)}), q, 1, 1, False)
        else:
            x = int(round(mid - w / 2))
            t.mieng(t.m({y: (x - 1, x + w - 2) for y in range(hong, y1 + 1)}), toi, 0, 0)
            giay(t, x - 3, DAT - 1, w + 1, gi, False)
            t.mieng(t.m({y: (min(15 - F, x) if y < hong + 2 else x, max(14 + B, x + w) if y < hong + 2 else x + w) for y in range(hong - 1, y1 + 1)}), q)
            giay(t, x - 2, DAT - 1, w + 2, gi, False)
        return
    w = max(3, hb - 1)
    xl, xr = 15 - hb, 14 + hb - w + 1
    if f == 9:
        day = min(DAT - 1, hong + L)
        if d == "len":  # his legs are behind the stool
            t.mieng(t.m({y: (15 - hb, 14 + hb) for y in range(hong - 1, hong + 2)}), q)
            return
        for x, s_ in ((xl, -1), (xr, 1)):
            giay(t, x - (s_ < 0), day, w + 1, gi, False)
            t.mieng(t.m({y: (x, x + w - 1) for y in range(hong + 1, day)}), q)
        t.mieng(t.m({y: (15 - hb, 14 + hb) for y in range(hong - 1, hong + 3)}), q, 2, 0, False)  # the lap catches the light
        return
    if f in (6, 8):
        m = {DAT - 2 + i: (15 - hb - 2 + (i == 0), 14 + hb + 2 - (i == 0)) for i in range(3)}
        t.mieng(t.m(m), q)
        if f == 8:
            giay(t, 15 - hb - 1, DAT - 1, 4, gi, False)
            giay(t, 14 + hb - 2, DAT - 1, 4, gi, False)
        return
    if f == 5:
        for x, s_ in ((xl - 1, -1), (xr + 1, 1)):
            t.mieng(t.m({y: (x, x + w - 1) for y in range(hong, y1 + 1)}), q)
            giay(t, x - (s_ < 0), DAT - 1, w + 1, gi, False)
        t.mieng(t.m({y: (15 - hb, 14 + hb) for y in range(hong - 1, hong + 1)}), q, 1, 1, False)
        return
    len_ = 2 if f == 1 else 0  # the left foot on the picture is in the air
    for x, n, s_ in ((xl, len_, -1), (xr, 0, 1)):
        giay(t, x - (s_ < 0), DAT - 1 - n, w + 1, gi, False)
        t.mieng(t.m({y: (x, x + w - 1) for y in range(hong, y1 + 1 - n)}), q)
    t.mieng(t.m({y: (15 - hb, 14 + hb) for y in range(hong - 1, hong + (2 if L > 3 else 1))}), q, 1, 1, False)


def giay(t, x, y, w, r, got):
    """A shoe two rows high; got = only its toe is on the ground."""
    t.mieng(t.m({y: (x + 1, x + w - 1), y + 1: (x, x + w - 1)}), r, 1, 1)


def ao_than(t, p, g, M, S, d, f, than, y0, hong, hb, vay):
    """What covers the trunk, with the marks that tell one garment from another."""
    a = p.get("ao", "co_tron")
    ngang, truoc = d == "trai", d == "xuong"
    A, H, Q = M["ao"], M["hai"], M["quan"]
    n, L = len(g["T"]), g["L"]
    than = dict(than)
    lac = {1: -1}.get(f, 0)  # a hem swings
    duoi = {}
    if f < 5 and (a in DAI or vay):
        dai_ = {"ao_dai": L - 1, "the": L - 2, "blouse": max(2, L - 3), "yem": L}.get(a, L)
        for i in range(dai_):
            y = hong + i
            k = min(2, (i + 1) // 2) - (i == dai_ - 1) if vay else min(1, (i + 1) // 2)
            duoi[y] = (15 - g["F"][-1] - k + (lac if i > 1 else 0), 14 + g["B"][-1] + k + (lac if i > 1 else 0)) if ngang else (15 - hb - k + (lac if i > 1 else 0), 14 + hb + k + (lac if i > 1 else 0))
    if f == 9 and (a in DAI or vay):  # over the lap, and down before the shins
        for i in range(2 if d == "len" else GHE - 1 - (not vay)):
            duoi[hong + i] = (15 - hb, 14 + hb) if not ngang else (15 - g["F"][-1] - 5, 14 + g["B"][-1]) if i < 3 else (15 - g["F"][-1] - 6, 14 - g["F"][-1] + 1)
    if vay:
        m = t.m({**{y: than[y] for y in sorted(than)[-3:]}, **duoi})
        t.mieng(m, Q, 1, 2)
        for i, x in enumerate(range(10, 21, 3)):  # folds, and a hem of another colour
            for y in sorted(duoi)[1 + i % 2 :]:
                t.cham(x + (y - hong) // 3 * (1 if x > 14 else -1), y, Q[2] if i % 2 else Q[0], m)
        y = max(duoi)
        for x in range(FW):
            t.cham(x, y - 1, H[2] if x % 2 else H[1], m) if m[y - 1, x] else None
        m = t.m({y: v for y, v in than.items() if y < hong - 1})
    else:
        m = t.m({**than, **duoi})
    t.mieng(m, A, 1, 2)
    ys = sorted(than)
    mid = 14.5
    px = lambda x, y, c: t.cham(x, y, c, m)
    if a == "soc":
        for i, y in enumerate(ys):
            if i % 2:
                for x in range(FW):
                    if m[y, x]:
                        px(x, y, H[2] if x > than[y][1] - 2 else H[1])
    if a == "ca_ro":
        for y in ys:
            for x in range(FW):
                if m[y, x] and (x % 3 == 0 or y % 3 == 0):
                    px(x, y, H[2] if x > than[y][1] - 2 else H[1] if (x % 3 or y % 3) else H[3])
    if a in ("co_tron", "soc", "ca_ro", "tap_de") and truoc:  # a round neck
        for x in (13, 14, 15, 16):
            px(x, y0 + 1, S[1])
        for x in (13, 16):
            px(x, y0 + 1, S[2])
    if a == "so_mi":
        if truoc:
            for x, y in ((13, 1), (12, 2), (16, 1), (17, 2)):
                px(x, y0 + y, A[0])
            for x, y in ((14, 1), (15, 1)):
                px(x, y0 + y, S[2])
            for y in range(y0 + 2, hong):
                px(15, y, A[3] if (y - y0) % 3 == 0 else A[2])
        for x in range(FW):  # a belt
            if m[hong - 1, x]:
                px(x, hong - 1, "#5a3a34")
        if truoc:
            px(14, hong - 1, "#ffd870"), px(15, hong - 1, "#ffd870")
    if a == "ba_ba":
        if truoc:
            for x, y in ((14, 1), (15, 1), (14, 2)):
                px(x, y0 + y, S[1] if y == 1 else S[2])
            for y in range(y0 + 3, hong):
                px(14, y, A[2])
                if (y - y0) % 2:
                    px(14, y, H[1])
            for x in (11, 12, 17, 18):  # two pockets
                px(x, hong - 3, A[3])
        elif not ngang:
            pass
        for x in range(FW):
            if hong < DAT and m[hong - 1, x]:
                px(x, hong - 1, A[2])
    if a in ("ao_dai", "the"):
        x = 16 if truoc else None
        if truoc:
            for i, y in enumerate(range(y0 + 2, y0 + 6)):
                px(15 + i, y, A[3] if i % 2 else H[1])
            for x in (13, 14, 15, 16):
                px(x, y0 + 1, A[0])
            px(14, y0 + 1, H[1]), px(15, y0 + 1, H[1])
            for y in sorted(duoi):  # the slits at both sides
                px(duoi[y][0] + 1, y, A[2])
                px(duoi[y][1] - 1, y, A[3])
    if a == "yem":  # an open jacket over a bodice, a sash
        if truoc:
            for i, y in enumerate(ys):
                if y >= hong - 1:
                    break
                for x in range(13 - (i > 2), 17 + (i > 2)):
                    px(x, y, S[1] if i < 2 else H[1] if x < 16 else H[2])
            for y in ys[1 : n - 1]:
                px(12 - (y - y0 > 2), y, A[3]), px(17 + (y - y0 > 2), y, A[3])
        y = hong - 2
        for x in range(FW):
            if m[y, x]:
                px(x, y, H[2] if x > 16 else H[1])
        if truoc:
            for i in range(4):
                t.cham(13, y + 1 + i, H[2] if i % 2 else H[1])
                t.cham(12, y + 2 + i, H[2])
    if a == "blouse":
        if truoc:
            for y in ys[1:] + sorted(duoi):
                w = 1 if y < hong - 2 else 1
                for x in range(15 - w, 15 + w):
                    px(x, y, H[1] if y < hong else Q[1])
                px(14 - w, y, A[3]), px(15 + w, y, A[3])
            px(18, y0 + 4, A[3]), px(17, y0 + 4, A[3])
    if a == "gi_le":
        for i, y in enumerate(ys):
            if i < 1 or y >= hong:
                continue
            l, r = than[y]
            for x in range(l, r + 1):
                if truoc and x in (13, 14, 15, 16) and not (i > 4 and x in (13, 16)):
                    continue
                if ngang and x < l + 2:
                    continue
                px(x, y, H[0] if x == l else H[2] if x > r - 2 else H[1])
            if truoc:
                px(13 if i < 5 else 14, y, H[3]) if i > 4 else px(12, y, H[3])
                px(17 if i < 5 else 15, y, H[3])
        if truoc:
            for x, y in ((14, 1), (15, 1)):
                px(x, y0 + y, S[2])
    if a == "yem_jean":  # bib and braces
        for i, y in enumerate(ys):
            l, r = than[y]
            for x in range(l, r + 1):
                bib = i >= 4 or ((12 <= x <= 17) if truoc else (12 <= x <= 17) if d == "len" else x < 13) and i >= 3
                day = i < 4 and (x in (12, 17) if not ngang else x in (13, 14))
                if bib or day:
                    px(x, y, Q[2] if x > r - 2 and i >= 4 else Q[0] if x == l else Q[1])
        if truoc:
            px(12, y0 + 3, "#ffd870"), px(17, y0 + 3, "#ffd870")
            for x in (13, 14, 15, 16):
                px(x, y0 + 5, Q[3])
            for x in (13, 14, 15, 16):
                px(x, y0 + 1, S[1] if x < 16 else S[2])
    if a == "tap_de" and d != "len":  # an apron to the knees
        rows = {y: (max(than[y][0], 11), min(than[y][1], 18)) if truoc else (than[y][0], 12) for i, y in enumerate(ys) if i >= 2}
        w = min(hb, 5) if truoc else 0
        for i in range(max(1, L - 3) if f < 5 else 0):
            rows[hong + i] = (15 - w, 14 + w) if truoc else (15 - g["F"][-1] - 1, 12)
        q = t.m(rows)
        t.mieng(q, H, 1, 1)
        if truoc:
            t.cham(12, y0 + 1, H[2], m), t.cham(17, y0 + 1, H[2], m)
            for x in (13, 14, 15, 16):
                t.cham(x, hong - 2, H[2], q)
    if a == "tap_de":
        for x in range(FW):
            if m[hong - 3, x] and not (truoc and 11 <= x <= 18):
                px(x, hong - 3, H[2])
        if d == "len":
            for x, y in ((13, 0), (16, 0), (14, 1), (15, 1), (13, 2), (16, 2)):
                px(x, hong - 3 + y, H[1])
    if p.get("khanco") or p.get("khanran"):  # a scarf round the neck
        K = ramp(p.get("khanco") or "#f8f4f0")
        q = t.m({y0 + i: (max(than[y0 + i][0], 11 - (i == 1)), min(than[y0 + i][1], 18 + (i == 1))) for i in range(3)})
        if truoc:  # the knot and its two ends
            q |= t.m({y0 + 3: (11, 13), y0 + 4: (11, 12), y0 + 5: (11, 11)})
        t.mieng(q, K, 1, 1)
        if p.get("khanran"):
            for y, x in zip(*np.where(q)):
                if (x + y) % 2:
                    t.cham(x, y, "#4a3a58" if (x // 2 + y // 2) % 2 else "#8a7a98", q)


def mu_rom():
    """The player's straw hat by itself, for when it rolls away."""
    X = dau.Luoi()
    dau.mu(X, dict(TOI, hat="rom"), "xuong")
    k = dau.key(dict(TOI, hat="rom", _toc="mam"), None)
    t = Tranh()
    t.hinh({(x + 9, y + 11): k[c] for (x, y), c in X.items()}, dau.mu_vien(TOI, k))
    a = t.xong()
    ys, xs = np.where(a[..., 3] > 0)
    return a[ys.min() : ys.max() + 1, xs.min() : xs.max() + 1].copy()


# the player: a sprig of hair that will not lie down and has grown through his straw hat, a checked scarf, brick-red dungarees
TOI = dict(toi=True, sex="nam", toc="mam", hair="nau", ao="yem_jean", c="#c8553a", c2="#fff0cc", khanran=True, dang="thuong", mat="to", may="thuong", net="hien", iris="nau", mui="thuong")
