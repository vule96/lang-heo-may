"""Heads of the walking figures: a skull twelve wide and thirteen high, a face that can be told from any other, hair, beard, glasses, hat.
Columns 0 to 11 from the left, rows from the top of the skull; hair and hats go beyond on every side.
"""

from mat import SKIN, HAIR, tone, mix

INK = "#40283c"
IRIS = dict(nau="#8a5a34", den="#5a4a6a", luc="#3f9a5a", tim="#8a5ac0", hophach="#d08a2c", xam="#7a8698", xanh="#3f88d8", suoi="#2f9ab0")
NET = (None, "nham", "vui", "met", "xanh", "choang", "gian", "buon", "ngac", "ngai", "ret", "nong", "an", "an1", "ngap")
DA = dict(xanh=("#d4e4f0", 0.72), choang=("#d4e4f0", 0.72), ret=("#e4ecf8", 0.3), nong=("#f0583c", 0.2))  # what it does to the skin

# half the width of the skull, row by row: the last row is the chin
SO = dict(
    tron=(3, 5, 6, 6, 6, 6, 6, 6, 6, 6, 6, 5, 3),
    xoan=(3, 5, 6, 6, 6, 6, 6, 6, 6, 6, 5, 4, 2),
    dai=(3, 4, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 4, 2),
    vuong=(4, 5, 6, 6, 6, 6, 6, 6, 6, 6, 6, 6, 5),
    hop=(3, 4, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 4),
    nhon=(3, 5, 6, 6, 6, 6, 6, 6, 6, 5, 4, 3, 1),
    tim=(4, 6, 6, 6, 6, 6, 6, 6, 6, 5, 5, 3, 2),
    nho=(3, 4, 5, 5, 5, 5, 5, 5, 5, 5, 4, 3),
    map=(3, 5, 6, 6, 6, 6, 6, 7, 7, 7, 7, 6, 5),
    bu=(3, 5, 6, 6, 6, 6, 7, 7, 7, 7, 7, 7, 5),
    le=(2, 4, 5, 5, 5, 6, 6, 7, 7, 7, 7, 6, 5),
    mom=(3, 5, 5, 5, 5, 5, 5, 5, 5, 6, 6, 6, 5),
    co=(3, 5, 6, 6, 6, 6, 6, 6, 5, 5, 4, 4, 3),
    tran=(4, 6, 6, 6, 6, 6, 6, 5, 5, 5, 5, 4, 2),
    be=(3, 5, 6, 6, 6, 6, 6, 6, 6, 6, 5, 3),
    be_gay=(3, 5, 6, 6, 6, 6, 6, 6, 5, 5, 4, 2),
    be_bu=(3, 5, 6, 6, 6, 6, 7, 7, 7, 7, 6, 4),
)
# first and last column from the side, looking left; the nose is put before it
NGANG = [(3, 8), (1, 10), (0, 11), (0, 11), (0, 11), (0, 11), (0, 11), (0, 11), (0, 11), (0, 10), (0, 9), (1, 8), (2, 7)]
CAM = dict(mom={9: -1, 10: -1, 11: -1, 12: 0}, nhon={10: 1, 11: 2, 12: 3}, bu={11: 0, 12: 1}, map={11: 0, 12: 1}, tim={11: 2, 12: 3}, co={9: 1, 10: 1})

# fringe: the last row of hair over the brow, for the twelve columns
MAI = dict(
    ngang=(8, 5, 4, 3, 4, 4, 4, 4, 3, 4, 5, 8),
    ngo=(6, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 6),
    lech=(8, 5, 4, 4, 3, 3, 2, 1, 1, 2, 4, 8),
    mam=(6, 4, 2, 3, 4, 3, 1, 2, 4, 3, 3, 6),
    giua=(8, 5, 4, 3, 2, 0, 0, 2, 3, 4, 5, 8),
    vuot=(5, 2, 0, 0, -1, -1, -1, -1, 0, 0, 2, 5),
    re=(6, 3, 2, 1, 0, 1, 2, 3, 3, 3, 4, 6),
    lua=(6, 4, 2, 4, 3, 1, 3, 4, 2, 3, 4, 6),
    nhon=(5, 2, 3, 1, 3, 1, 3, 1, 3, 2, 3, 5),
    dinh=(4, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 4),
)
# style: fringe, last row of the locks beside the face, last row behind, how high it stands
TOC = dict(
    dai=("lech", 17, 20, 1),
    vai=("lech", 14, 15, 1),
    nam_dai=("giua", 13, 15, 1),
    bob=("ngang", 11, 12, 1),
    ngo_nu=("ngo", 11, 12, 1),
    tet1=("lech", 9, 12, 1),
    tet2=("ngang", 9, 12, 1),
    duoi=("lua", 8, 11, 1),
    bui_cao=("vuot", 6, 10, 1),
    bui_doi=("lech", 8, 11, 1),
    bui_thap=("giua", 8, 11, 1),
    tomboy=("lua", 8, 11, 2),
    van=("giua", 7, 11, 1),
    xoan_nu=("lech", 13, 15, 2),
    ngan_nam=("lua", 7, 11, 1),
    mam=("mam", 7, 11, 2),
    re=("re", 6, 11, 1),
    vuot=("vuot", 5, 10, 2),
    ngo=("ngo", 7, 11, 1),
    lua=("lua", 7, 11, 2),
    nhon=("nhon", 6, 10, 3),
    xu=("ngang", 7, 11, 3),
    dinh=("dinh", 5, 9, 1),
    chom=("dinh", 0, 0, 0),
    hoi=("dinh", 8, 11, 0),
)


class Luoi(dict):
    def put(s, x, y, c):
        s[x, y] = c

    def cay(s, txt, y0, x0):
        for j, r in enumerate(txt.strip("\n").split("\n")):
            for i, c in enumerate(r):
                if c not in ". ":
                    s[x0 + i, y0 + j] = c


def so(p):
    """The skull from the front: {row: (first, last column)}."""
    l = SO.get(p.get("dau"), SO["be" if p.get("age") == "tre" else "tron"])
    return {y: (6 - h, 5 + h) for y, h in enumerate(l)}


def canh(p):
    n = len(so(p))
    l = {y: NGANG[y] for y in range(min(n, 13))}
    if n == 12:
        l[10], l[11] = (0, 8), (2, 7)
    if n == 14:
        l[11], l[12], l[13] = (0, 9), (0, 8), (2, 7)
    for y, a in CAM.get(p.get("dau"), {}).items():
        if y in l:
            l[y] = (a, l[y][1])
    if p.get("dau") in ("map", "bu", "le", "be_bu"):
        for y in (8, 9, 10):
            l[y] = (l[y][0], l[y][1] + 1)
    return l


def cao_toc(s, x):
    """How far the hair stands up over the skull in a column: this makes the outline of a head."""
    n = TOC[s][3]
    if s == "nhon":
        return (3, 1, 2, 3, 1, 2, 4, 1, 2, 3, 1, 2)[x % 12]
    if s == "vuot":
        return (0, 1, 2, 2, 3, 3, 3, 3, 2, 2, 1, 0)[x % 12]
    if s in ("lua", "tomboy", "mam"):
        return n - (x * 7 % 3 == 0) - (x * 5 % 4 == 0)
    if s in ("xu", "xoan_nu"):
        return n - (x % 3 == 0)
    return n


def toc(gr, p, d):
    s = p["_toc"]
    tran = MU[p["hat"]][0] + 1 if p.get("hat") in MU else -9  # a hat presses it down
    fr, sl, bl, _ = TOC[s]
    f = MAI[p["mai"] if p.get("mai") in MAI else fr]
    K = canh(p) if d == "trai" else so(p)
    R = len(K) - 1
    if s == "chom":  # shaven but for a tuft
        if d == "len":
            [gr.put(x, y, "C") for y in range(0, 7) for x in range(K[y][0] + 1, K[y][1])]
        return
    if s == "hoi":  # bald on top
        for y in range(6, (sl if d != "len" else bl) + 1):
            a, b = K[min(y, R)]
            if d == "len":
                [gr.put(x, y, "k" if y == bl or x == b else "H") for x in range(a - (6 < y < 10), b + 1 + (6 < y < 10))]
            elif d == "xuong":
                [gr.put(x, y, "H") for x in (a - 1, a)]
                [gr.put(x, y, c) for x, c in ((b, "H"), (b + 1, "k"))]
            else:
                [gr.put(x, y, "H" if y < sl else "k") for x in range(7, b + 1)]
        return
    top = {}
    for y in range(0, 7):
        for x in range(K[y][0], K[y][1] + 1):
            top.setdefault(x, y)
    dinh_ = {x: y - cao_toc(s, x) for x, y in top.items()}
    a0, b0 = min(top), max(top)
    dinh_[a0 - 1], dinh_[b0 + 1] = dinh_[a0] + 2, dinh_[b0] + 2
    for x, y0 in dinh_.items():
        c = x + (6 - K[4][1] + 5 if d != "trai" else 0) * 0
        if d == "len":
            last = bl if bl > 11 else min(bl, R - 1) - max(0, int(abs(x - 5.5)) - 4)
            last -= x % 3 == 1
        elif d == "xuong":
            last = f[c] if 0 <= c <= 11 else sl
            if c <= 0 or c >= 11:
                last = max(last, sl) if sl > 7 else min(max(last, sl), sl)
        else:
            if x > 7:
                last = bl - (max(0, x - 10) if bl < 12 else 0)
            elif x > 5:
                last = max(5, min(sl, 11)) if sl > 7 else 5
            else:
                last = f[min(11, max(0, int(x * 1.8)))] - (x < 1)
        for y in range(max(y0, tran), last + 1):
            if d == "len" and y > R - 2 and bl < 12 and not (K[min(y, R)][0] <= x <= K[min(y, R)][1]):
                continue
            k = "H"
            if y - y0 in (1, 2) and 1 < x < 8 and (x + y) % 5:
                k = "h"
            elif x % 4 == (d == "trai") and y - y0 > 3:
                k = "k"
            elif x >= b0 or y == last and (y > 6 or p.get("hair") in ("bac", "trang", "muoi")):
                k = "k"
            gr.put(x, y, k)


def toc_sau(gr, p, d):
    """What hangs behind the head and the shoulders."""
    s = p["_toc"]
    bl = TOC[s][2]
    if bl > 11:
        for y in range(4, bl + 1):
            to = bl > 15 and y > 8  # it falls wider over the shoulders
            a, b = {"xuong": (-1 - to, 12 + to), "len": (-1, 12), "trai": (6, 12 + to)}[d]
            if y > bl - 2:
                a, b = a + 1, b - 1
            for x in range(a, b + 1):
                if y == bl and x % 3 == 0:
                    continue
                gr.put(x, y, "k" if d == "xuong" or x % 4 == 0 or y > bl - 2 else "H")
    if s == "duoi" and d != "len":
        gr.cay(DUOI, 3, 10 if d == "trai" else 11)


BUI = ".hH.\nhHHk\nHHkk\n.kk."
TET = "Hh\nkH\nHh\nkH\nHh\nrr\nHk\n.k"
DUOI = ".rr..\nhHHk.\nhHHHk\nHHHHk\n.HHHk\n.HHk.\n.HHk.\n..Hk.\n..k.."
MAM = "......HH\n.HH..hHk\nhHHH.HHk\n.kHHHHk.\n...HHk..\n...HH..."  # two locks that stand up like the first leaves of a rice plant


def toc_ngoai(gr, p, d):
    """Knots and braids, over everything."""
    s = p["_toc"]
    if s == "mam":
        gr.cay(MAM, -5, 2 if d != "trai" else 3)
    if s == "chom":
        gr.cay(".HH.\nhHHk\n.Hk.", -2, 4 if d != "trai" else 5)
    if s == "bui_cao":
        gr.cay(BUI, -4, 4 if d != "trai" else 6)
    if s == "bui_doi":
        if d == "trai":
            gr.cay(BUI, -2, 6)
        else:
            gr.cay(BUI, -2, -1)
            gr.cay(BUI, -2, 9)
    if s == "bui_thap" and d != "xuong":
        gr.cay(BUI, 7, 11 if d == "trai" else 4)
    if s == "duoi" and d == "len":
        gr.cay(DUOI, 3, 4)
    if s == "tet1":
        gr.cay(TET, 9, {"xuong": -1, "trai": 8, "len": 11}[d])
    if s == "tet2":
        if d == "trai":
            gr.cay(TET, 9, 8)
        else:
            gr.cay(TET, 9, -2)
            gr.cay(TET, 9, 12)
    if s == "van":  # hair wound into a roll of violet cloth
        K = canh(p) if d == "trai" else so(p)
        for y, c in ((-1, "v"), (0, "V"), (1, "v"), (2, "V")):
            a, b = K[max(0, y)]
            [gr.put(x, y, c) for x in range(a - (y > 0), b + 1 + (y > 0))]


# ---------------------------------------------------------------- hats: first row, half widths from the crown to the brim, rows of the band, rows of the brim
MU = dict(
    rom=(-4, (4, 5, 6, 6, 7, 10, 11, 10), (3, 4), (5, 6, 7)),
    taibeo=(-3, (4, 6, 6, 7, 8, 9, 9), (3,), (4, 5, 6)),
    non=(-6, (1, 2, 4, 5, 6, 8, 9, 10, 11), (), (8,)),
    noi=(-3, (4, 7, 8, 8, 7), (4,), ()),
    bang=(-1, (5, 6, 7, 7), (), ()),
    bep=(-7, (5, 6, 7, 7, 6, 6, 6, 7), (7,), ()),
    dong=(-3, (5, 7, 8, 8, 7), (), ()),
    luoitrai=(-2, (4, 6, 7, 7, 7), (), ()),
    len=(-3, (3, 5, 6, 7, 7, 7), (4, 5), ()),
    tho=(-3, (4, 6, 7, 7, 8), (), (4,)),
)


def mu(gr, p, d):
    h = p.get("hat")
    if h == "moqua":
        return mo_qua(gr, p, d)
    if h not in MU:
        return
    y0, w, dai, vanh = MU[h]
    c = 6 + (0.5 if d == "trai" else 0)
    for i, k in enumerate(w):
        y = y0 + i
        a, b = int(c - k), int(c + k) - 1
        for x in range(a, b + 1):
            q = (x - a) / max(1, b - a)
            m = "a" if q < 0.34 else "b" if q < 0.74 else "c"
            if i in dai:
                m = "A" if q < 0.7 else "B"
            if i in vanh and i == vanh[-1] and len(vanh) > 1:
                m = "c" if q < 0.7 else "d"
            if h == "non" and (i * 2 + x) % 5 == 0 and i > 1:
                m = "c"
            if h in ("dong", "bang") and (i + (x > 7)) % 2:
                m = "c" if m != "a" else "b"
            gr.put(x, y, m)
        if i in vanh and i == vanh[0] and i:  # the shadow of the crown on the brim
            [gr.put(x, y, "c") for x in range(int(c - w[i - 1]), int(c + w[i - 1]))]
    n = y0 + len(w)
    if h == "luoitrai":
        if d == "xuong":
            [gr.put(x, n, "d") for x in range(0, 12)]
            [gr.put(x, n + 1, "d") for x in range(2, 10)]
        elif d == "trai":
            [gr.put(x, y, m) for y, m in ((n - 1, "b"), (n, "d")) for x in range(-4, 2)]
    if h == "bang":  # its knot
        if d == "trai":
            gr.cay("bb.\ncbb\n.c.", n - 2, 11)
        if d == "len":
            gr.cay("b..b\n.bb.\nc..c", n - 1, 4)
    if h == "len":
        gr.cay(".A.\nAAB\n.B.", y0 - 2, 5)
    if h == "tho" and d != "len":  # the lamp
        gr.cay("yy\nyw", y0 + 1, 5 if d == "xuong" else 1)
    if h == "bep":
        [gr.put(x, y, "c") for x in (3, 6, 9) for y in range(y0 + 2, y0 + 6)]


def mo_qua(gr, p, d):
    """The black scarf of the old women of the North: it leaves the face free like the bud of a lotus, with a beak over the brow."""
    K = canh(p) if d == "trai" else so(p)
    ho = {2: 1, 3: 3, 4: 4, 5: 5, 11: 4}
    for y in range(-1, 14):
        a, b = K.get(max(0, y), (3, 8))
        a, b = (a, b + 1) if d == "trai" else (a - 1, b + 1)
        if y > 11:
            a, b = 1, 10
        h = ho.get(y, 5 if 5 < y < 11 else 0)
        for x in range(a, b + 1):
            if d == "xuong" and h and 6 - h <= x <= 5 + h or d == "trai" and h and x <= h + 1:
                continue
            e = d == "xuong" and h and x in (5 - h, 6 + h) or d == "trai" and h and x == h + 2
            gr.put(x, y, "a" if e or (y in (0, 1) and 2 < x < 7) else "c" if x > b - 2 or y > 11 else "b")
    if d == "len":
        for i, y in enumerate(range(13, 18)):
            [gr.put(x, y, "b" if x < 6 else "c") for x in range(2 + i, 10 - i)]


# ---------------------------------------------------------------- faces


def khuon(M, p, d, mood, R):
    """Eyes, brows, nose, cheeks and mouth. mood None = his everyday look."""
    truoc = d == "xuong"
    mat, may, net = p.get("mat", "to"), p.get("may", "thuong"), p.get("net", "vui")
    nu, tre, gia = p.get("sex", "nu") == "nu", p.get("age") == "tre", p.get("age") == "gia"

    def two(l, c="e"):  # u from the outer corner to the nose; from the side there is one eye
        for u, y in l:
            if truoc:
                M.put(1 + u, y, c)
                M.put(10 - u, y, c)
            else:
                M.put(4 - u, y, c)

    mo = R - 2  # the row of the mouth
    mx = 5 if truoc else 1
    mouth = lambda l, c="m": [M.put(mx + u, mo + v, c) for u, v in l if truoc or 0 <= mx + u]
    ma = ((1, 9), (2, 9), (9, 9), (10, 9)) if truoc else ((4, 9), (5, 9))
    cheeks = lambda c="t": [M.put(x, y, c) for x, y in ma]
    glint = lambda y=7: [M.put(x, y, "w") for x in ((2, 8) if truoc else (2,))]
    tall = [(u, y) for u in (1, 2) for y in (6, 7, 8)]
    iris = lambda y=8: two([(1, y), (2, y)], "i")
    low = [(u, y) for u in (1, 2) for y in (7, 8)]
    lid = [(0, 6), (1, 6), (2, 6), (3, 6)]
    if mood in ("nham", "an", "an1", "ngai"):
        two([(0, 7), (1, 8), (2, 8), (3, 7)])
        cheeks("r_" if mood == "ngai" else "t")
        if mood == "ngai" and truoc:
            [M.put(x, 8, "t") for x in (0, 11)]
        mouth([(0, 0), (1, 0)] if mood != "an1" else [(0, 0), (1, 0), (0, 1), (1, 1)])
        return
    if mood == "vui":
        two([(0, 8), (1, 7), (2, 7), (3, 8)])
        cheeks()
        mouth([(-1, 0), (0, 0), (1, 0), (2, 0), (0, 1), (1, 1)])
        mouth([(0, 0), (1, 0)], "w")
        return
    if mood == "met":
        two(low)
        two(lid, "z")
        two([(1, 9), (2, 9)], "S")
        mouth([(0, 0), (1, 0)], "z")
        return
    if mood in ("xanh", "choang"):
        for (x, y), c in list(M.items()):
            if c in ("s", "S") and y < 6:
                M[x, y] = "b1" if y < 5 else "b2"
        if mood == "xanh":
            two(low)
            two(lid, "b3")
            two([(1, 9), (2, 9)], "b2")
            mouth([(-1, 1), (0, 0), (1, 1), (2, 0)], "e")
        else:
            two([(0, 6), (3, 6), (1, 7), (2, 7), (0, 8), (3, 8)])
            mouth([(0, 0), (1, 0), (0, 1), (1, 1)], "e")
            mouth([(0, 1), (1, 1)])
        return
    if mood == "gian":
        two(low)
        two([(0, 5), (1, 5), (2, 6), (3, 6)])
        cheeks("r_")
        mouth([(0, 0), (1, 0), (-1, 1), (2, 1)], "e")
        return
    if mood == "buon":
        two(low)
        glint()
        two([(0, 6), (1, 5), (2, 5)], "k")
        two([(1, 9), (1, 10)], "g_")
        mouth([(0, 0), (1, 0), (-1, 1), (2, 1)], "e")
        return
    if mood == "ngac":
        two([(u, y) for u in (0, 1, 2, 3) for y in (6, 7, 8)], "w")
        two([(1, 5), (2, 5), (1, 9), (2, 9)], "w")
        two([(1, 6), (2, 6), (1, 7), (2, 7)])
        two([(1, 3), (2, 3)], "k")
        mouth([(0, 0), (1, 0), (0, 1), (1, 1)])
        return
    if mood == "ret":
        two([(1, 6), (2, 7), (1, 8)])
        cheeks("r_")
        [M.put(x, 9, "r_") for x in ((5, 6) if truoc else (0,))]
        mouth([(-1, 0), (1, 0)], "w")
        mouth([(0, 0), (2, 0)], "e")
        return
    if mood == "nong":
        two(low)
        two(lid, "z")
        cheeks("r_")
        mouth([(0, 0), (1, 0), (0, 1), (1, 1)])
        return
    if mood == "ngap":
        two([(0, 8), (1, 7), (2, 7), (3, 8)])
        two([(0, 9)], "g_")
        mouth([(u, v) for u in (-1, 0, 1, 2) for v in (-1, 0, 1)], "e")
        mouth([(0, 0), (1, 0), (0, 1), (1, 1)])
        return
    # ------------------------------------------------ everyday
    if tre or nu and not gia or net in ("tuoi", "khoe", "diu", "ngai"):
        cheeks()
    if net == "cuoi_lon":
        two([(0, 8), (1, 7), (2, 7), (3, 8)])
    elif net == "ngu":
        two([(0, 7), (1, 8), (2, 8), (3, 7)])
    elif mat in ("to", "to_xech", "to_cup", "to_tron", "be", "tron"):
        two(tall)
        glint()
        iris()
        if mat in ("to_tron", "be", "tron"):
            two([(1, 9), (2, 9)], "S")
            two([(1, 5), (2, 5)], "e" if mat == "to_tron" else "s")
        two({"to": [(0, 6)], "to_xech": [(0, 5), (0, 6)], "to_cup": [(0, 7)], "to_tron": [(0, 6)]}.get(mat, []) if nu else [])
    elif mat in ("nam", "sau"):
        two(low)
        glint()
        two([(2, 8)], "i")
        if mat == "sau":
            two([(0, 6), (1, 6), (2, 6), (3, 6)], "z")
    elif mat == "loi":  # they stand out
        two([(u, y) for u in (0, 1, 2, 3) for y in (6, 7, 8)] + [(1, 5), (2, 5), (1, 9), (2, 9)], "w")
        two([(2, 6), (2, 7), (1, 7), (1, 6)])
    elif mat == "phuong":
        two([(0, 6), (1, 7), (2, 7), (1, 8), (2, 8), (1, 6)])
        glint()
        iris()
        two([(0, 6), (-1, 5)] if truoc else [(0, 6)])
    elif mat == "xech":
        two([(0, 6), (1, 7), (2, 7), (2, 8), (3, 8)])
        glint()
    elif mat == "ti_xech":
        two([(0, 6), (1, 7), (2, 7)])
    elif mat == "cup":
        two([(0, 8), (1, 7), (2, 7), (1, 8), (2, 8)])
        two([(1, 6), (2, 6), (0, 7)], "z")
        glint()
    elif mat == "gia":  # laughed into slits
        two([(0, 8), (1, 7), (2, 7), (3, 8)])
        two([(1, 9), (2, 9), (0, 6)], "S")
    elif mat == "mot_mi":
        two([(0, 7), (1, 7), (2, 7), (2, 8), (1, 8)])
        two([(1, 8)], "i")
    elif mat == "hat":
        two([(1, 7), (1, 8)])
    else:  # ti
        two([(2, 7), (2, 8)])
    if net in ("met", "say", "kenh", "lanh") and mat in ("to", "to_xech", "to_cup", "to_tron", "tron", "nam"):
        two([(1, 6), (2, 6)], "z")
    # brows
    B = dict(
        thuong=[(1, 4), (2, 4)],
        manh=[(1, 4), (2, 4)],
        cong=[(0, 5), (1, 4), (2, 4)],
        xech=[(0, 3), (1, 4), (2, 4), (3, 5)],
        ngang=[(0, 4), (1, 4), (2, 4), (3, 4)],
        ram=[(0, 4), (1, 4), (2, 4), (3, 4), (0, 5), (1, 5), (2, 5), (3, 5)],
        beo=[(0, 4), (1, 3), (2, 3), (1, 4), (2, 4), (3, 4)],
        noi=[(u, y) for u in range(5) for y in (4, 5)],
        cut=[(2, 4)],
        bat=[(0, 5), (1, 4), (2, 3), (3, 3)],
        dai=[(-1, 6), (-1, 5), (0, 4), (1, 4), (2, 4)],
    )
    b = [(0, 4), (1, 4), (2, 5), (3, 5)] if net in ("gian", "cau") else B.get(may, B["thuong"])
    if not truoc:
        b = [(u, y) for u, y in b if u >= 0]
    two(b, "H" if may == "manh" else "k")
    # nose
    n = p.get("mui", "cham")
    if truoc:
        for x, y, c in dict(
            to=((5, 8, "S"), (6, 8, "S"), (4, 9, "z"), (5, 9, "S"), (6, 9, "S"), (7, 9, "z")),
            tet=((4, 9, "z"), (5, 9, "S"), (6, 9, "S"), (7, 9, "z")),
            cu=((5, 8, "t"), (6, 8, "t"), (5, 9, "t"), (6, 9, "z"), (4, 9, "S"), (7, 9, "z")),
            do=((5, 8, "r_"), (6, 8, "r_"), (5, 9, "r_"), (6, 9, "m"), (4, 9, "r_"), (7, 9, "r_")),
            khoam=((6, 6, "S"), (6, 7, "z"), (6, 8, "z"), (5, 9, "z"), (6, 9, "z")),
            cao=((6, 6, "S"), (6, 7, "S"), (6, 8, "z"), (5, 9, "S"), (6, 9, "z")),
            dai=((6, 7, "S"), (6, 8, "z"), (5, 9, "S"), (6, 9, "z"), (5, 10, "z")),
            nhon=((6, 8, "S"), (5, 9, "z")),
            hech=((5, 8, "S"), (5, 9, "z"), (6, 9, "z")),
            thuong=((5, 9, "z"), (6, 9, "S")),
        ).get(n, ((5, 9, "S"),)):
            M.put(x, min(y, mo - 1) if y > 9 else y, c)
    else:  # it stands out before the face
        for x, y, c in dict(
            to=((-1, 7, "s"), (-1, 8, "s"), (-2, 8, "s"), (-1, 9, "S"), (-2, 9, "S")),
            tet=((-1, 8, "s"), (-1, 9, "S")),
            cu=((-1, 7, "s"), (-1, 8, "t"), (-2, 8, "t"), (-1, 9, "S"), (-2, 9, "z")),
            do=((-1, 7, "s"), (-1, 8, "r_"), (-2, 8, "r_"), (-1, 9, "r_"), (-2, 9, "m")),
            khoam=((-1, 6, "s"), (-1, 7, "s"), (-2, 7, "s"), (-2, 8, "s"), (-1, 8, "s"), (-2, 9, "S"), (-1, 9, "S")),
            cao=((-1, 6, "s"), (-1, 7, "s"), (-1, 8, "s"), (-2, 8, "s"), (-1, 9, "S")),
            dai=((-1, 6, "s"), (-1, 7, "s"), (-1, 8, "s"), (-2, 8, "s"), (-1, 9, "S"), (-2, 9, "S")),
            nhon=((-1, 8, "s"), (-2, 8, "s")),
            hech=((-1, 7, "s"), (-2, 7, "s"), (-1, 8, "S")),
            thuong=((-1, 8, "s"), (-1, 7, "s")),
        ).get(n, ((-1, 8, "s"),)):
            M.put(x, y, c)
    # mouth
    q = p.get("mieng")
    if q in ("toe", "khenh", "sun", "vang", "ho") or net in ("tuoi", "cuoi_lon", "khoe", "nghich"):
        mouth([(-1, 0), (0, 0), (1, 0), (2, 0), (0, 1), (1, 1)])
        mouth([(0, 0), (1, 0)], "w")
        if q == "sun":
            mouth([(1, 0)], "e")
        if q == "vang":
            mouth([(1, 0)], "y")
        if q == "khenh":
            mouth([(1, 1)], "w")
    elif q in ("son", "trau"):
        mouth([(-1, 0), (0, 0), (1, 0), (2, 0), (0, 1), (1, 1)], "r")
    elif q in ("mom", "mom_cuoi"):
        mouth([(-1, 0), (0, 0), (1, 0), (2, 0)], "z")
        mouth([(-1, 1), (2, 1)], "S")
    elif net in ("nghiem", "cau", "gian", "soi", "lanh"):
        mouth([(-1, 0), (0, 0), (1, 0), (2, 0)], "z")
    elif net in ("hien", "diu", "cuoi_nua", "tu_tin", "nhay"):
        mouth([(-1, -1), (0, 0), (1, 0), (2, -1)] if truoc else [(0, 0), (1, 0), (2, -1)])
    elif q == "o" or net == "huyt":
        mouth([(0, 0), (1, 0), (0, 1), (1, 1)])
    else:
        mouth([(0, 0), (1, 0)])
    # what life has written on it
    v = p.get("vet") or ()
    if gia or "nhan2" in v or "nhan3" in v:
        two([(0, 9), (0, 10)], "S")
    if "nhan3" in v and truoc:
        [M.put(x, 3, "S") for x in (3, 4, 7, 8)]
        two([(3, 10)], "S")
    if "tan_nhang" in v:
        [M.put(x, y, "z") for x, y in (((1, 9), (3, 9), (8, 9), (10, 9)) if truoc else ((3, 9), (5, 9)))]
    if "ma_do" in v or "son_ma" in v:
        cheeks("r_")
    if "ruoi_mat" in v:
        M.put(9 if truoc else 5, 9, "e")
    if "ruoi_mieng" in v:
        M.put(mx + 3, mo + 1, "e")
    if "ruoi_to" in v:
        [M.put(x, mo, "e") for x in ((8, 9) if truoc else (4, 5))]
    if "seo" in v or "seo_ma" in v:
        [M.put(x, y, "z") for x, y in (((8, 9), (9, 10), (10, 11)) if truoc else ((4, 9), (5, 10)))]
        if "seo" in v:
            [M.put(x, y, "S") for x, y in (((9, 5), (9, 4)) if truoc else ((4, 5), (4, 4)))]
    if "lem" in v:
        [M.put(x, y, "K") for x, y in (((1, 10), (2, 11)) if truoc else ((4, 10), (5, 11)))]
    if "mun" in v:
        [M.put(x, y, "r_") for x, y in (((3, 10), (8, 10), (4, 5)) if truoc else ((3, 10), (5, 9)))]
    if "quang_tham" in v:
        two([(1, 9), (2, 9)], "v")
    if "bang_ma" in v and truoc:
        M.cay("ww\nwW", 9, 9)
    if "bang_mui" in v:
        M.cay("wWWw", 8, 4) if truoc else M.cay("wW", 8, 0)
    if "ranh_mieng" in v:
        two([(3, 10)], "z")


def do_tren_mat(M, p, d, R):
    """Glasses and beards, over any face he makes."""
    truoc = d == "xuong"
    k, mo = p.get("kinh"), R - 2
    if k == "ram":
        for a, b in (((1, 4), (7, 10)) if truoc else ((1, 4),)):
            [M.put(x, y, "q" if y > 6 else "K") for x in range(a, b + 1) for y in (6, 7, 8)]
            M.put(a + 1, 7, "g")
        [M.put(x, 6, "q") for x in (range(0, 12) if truoc else range(1, 9))]
    elif k and k != "mot":
        for a, b in (((0, 4), (7, 11)) if truoc else ((0, 4),)):
            for x in range(a, b + 1):
                for y in range(5, 10):
                    r, c = x in (a, b), y in (5, 9)
                    if (r or c) and not (r and c) and not (k == "nua" and y < 7):
                        M.put(x, y, "q")
            if k in ("tron", "to", "vuong"):
                [M.put(x, y, "g") for x, y in ((a + 1, 6),) if (x, y) in M and M[x, y] in ("s", "S")]
        [M.put(x, 7, "q") for x in ((5, 6) if truoc else (5, 6, 7))]
    elif k == "mot":
        a = 7 if truoc else 1
        [M.put(x, y, "y") for x in range(a, a + 5) for y in range(5, 10) if (x in (a, a + 4)) != (y in (5, 9))]
        [M.put(a + 4, y, "y") for y in (10, 11)]
    if p.get("chot"):  # a patch over one eye
        [M.put(x, y, "q") for x in ((1, 2, 3, 4) if truoc else (1, 2, 3, 4)) for y in (6, 7, 8)]
        [M.put(x, 5, "q") for x in range(0, 12 if truoc else 9)]
    r = p.get("rau")
    if not r:
        return
    K = so(p) if truoc else {y: (a, 7) for y, (a, b) in canh(p).items()}
    mx = 5 if truoc else 1
    if r == "lun":  # stubble
        for y in range(mo - 1, R + 1):
            a, b = K[y]
            [M.put(x, y, "C") for x in range(a, b + 1) if (x + y) % 2 and not (y < R and mx - 2 < x < mx + 3)]
    if r in ("quai", "dai"):
        cuoi = R + 1 if r == "quai" else R + 6
        for y in range(mo - 3, cuoi + 1):
            a, b = K[min(y, R)]
            if y > R:
                a, b = a + (y - R) // 2 - (y < R + 3), b - (y - R) // 2 + (y < R + 3 and truoc)
            for x in range(a, b + 1):
                if y < mo - 1 and not (x < a + 1 + (y > mo - 3) or x > b - 1 - (y > mo - 3) if truoc else x > 5):
                    continue
                if y == mo and x in (mx, mx + 1):
                    M.put(x, y, "m")
                    continue
                if y == mo - 1 and not truoc and x < 1:
                    continue
                M.put(x, y, "k" if y == cuoi or (x + y) % 4 == 0 else "h" if x < a + 2 and y > mo else "H")
    if r in ("mep", "ghi_dong", "ca_tre", "de"):
        w = {"mep": 1, "ghi_dong": 3, "ca_tre": 2, "de": 1}[r]
        [M.put(mx + u, mo - 1, "H") for u in range(-w if truoc else -1, w + 2)]
        if r == "ghi_dong":
            M.put(mx - w - 1, mo - 2, "H") if truoc else None
            M.put(mx + w + 2, mo - 2, "H")
            [M.put(mx + u, mo, "k") for u in ((-2, -1, 2, 3) if truoc else (2, 3))]
        if r == "ca_tre":
            [M.put(mx + u, y, "H") for u in ((-2, 3) if truoc else (3,)) for y in range(mo, R + 2)]
    if r in ("de", "chom_cam"):
        n = 4 if r == "de" else 2
        for i in range(n):
            y = mo + 1 + i + (r == "de")
            [M.put(mx + u, y, "k" if i == n - 1 else "H") for u in ((-1, 0, 1, 2) if i < n - 2 and truoc else (0, 1))]


def ramp3(c):
    return tone(c, 0.32), c, tone(c, -0.26)


def key(p, mood):
    sk, h = list(SKIN[p.get("skin", "sang")]), HAIR[p.get("hair", "den")]
    cheek = mix(sk[0], "#f47a80", 0.5)
    if mood in DA:
        to, n = DA[mood]
        sk, cheek = [mix(c, to, n) for c in sk], mix(cheek, to, n)
    ht = p.get("hat")
    ha = [x for x in p.get("hat_args", ()) if isinstance(x, str)]
    hc = dict(rom=("#ffeaa4", "#f7d684", "#d9a050"), non=("#fff0b4", "#fbdc88", "#e2b058"), bep=("#ffffff", "#e8ecf6", "#bcc4d8")).get(ht)
    hc = hc or ramp3(ha[0] if ha else dict(dong="#46406c", noi="#b0405a", luoitrai="#4f86d8", taibeo="#8a9a54", bang="#e0463c", tho="#f0b43c", moqua="#3a3048", len="#e05a4c").get(ht, "#f7d684"))
    band = ha[0] if ha and ht == "rom" else "#3f8060" if p.get("_toc") == "mam" else "#9a6238"
    if ht in ("len", "luoitrai", "taibeo", "noi") and len(ha) > 1:
        band = ha[1]
    if ht in ("taibeo", "noi") and len(ha) < 2:
        band = tone(hc[1], -0.35)
    o = dict(zip("sSz", sk), **dict(zip("hHk", h)), **dict(zip("abc", hc)))
    o.update(d=tone(hc[2], -0.2), A=band, B=tone(band, -0.22), e="#33203a", t=cheek, m="#c84a50", r="#d83a44", w="#ffffff", W="#e8dcd0", K="#4a4058", y="#ffd860", v="#9a72bc", V="#6a4a88", g="#c8ecff", q="#4a3a58")
    o["C"] = mix(h[1], sk[1], 0.45)
    o["i"] = mix(IRIS.get(p.get("iris"), "#7a4a30"), "#2f1c30", 0.1)
    o.update(r_=mix("#f08a80", sk[0], 0.15), g_="#7cc4f8", b1="#86b4ec", b2="#b0d0f2", b3="#5a80c0")
    return o


def ve(p, d, mood=None):
    """The head as four layers of pixels: behind the shoulders, the face, the hair, what is over the hair."""
    p = dict(p)
    p["_toc"] = {"gay": "bui_thap"}.get(p.get("toc"), p.get("toc")) or ("dai" if p.get("sex", "nu") == "nu" else "ngan_nam")
    S_, M, H, X = Luoi(), Luoi(), Luoi(), Luoi()
    K = canh(p) if d == "trai" else so(p)
    R = len(K) - 1
    trum = p.get("hat") == "moqua"
    if not trum:
        toc_sau(S_, p, d)
    for y, (a, b) in K.items():
        for x in range(a, b + 1):
            M.put(x, y, "S" if y == R or x == b and d != "trai" or y == R - 1 and x > b - 2 else "s")
    to = p.get("tai")
    if d != "trai":
        for x, i in ((K[7][0] - 1, 0), (K[7][1] + 1, 1)):
            for y in ((5, 6, 7, 8, 9) if to == "dai" else (5, 6, 7, 8) if to else (6, 7, 8)):
                M.put(x, y, "S" if i else "s")
                if to == "to" and y in (6, 7):
                    M.put(x + (1 if i else -1), y, "S")
    if d != "len":
        khuon(M, p, d, mood, R)
    if not trum:
        toc(H, p, d)
    if d == "xuong":  # the hair throws a shadow on the brow
        for x in range(0, 12):
            y = max((y for (u, y) in H if u == x), default=None)
            if y is not None and y < 5 and M.get((x, y + 1)) == "s":
                M.put(x, y + 1, "S")
    if d != "len":
        do_tren_mat(M, p, d, R)
    if d == "trai" and TOC[p["_toc"]][1] < 9 and not trum:  # an ear in front of short hair
        for y in ((5, 6, 7, 8, 9) if to == "dai" else (6, 7, 8)):
            H.put(7, y, "s"), H.put(8, y, "S" if y != 7 else "z")
            H.pop((6, y), None)
        if to == "to":
            H.put(9, 6, "S"), H.put(9, 7, "S")
    if not trum:
        toc_ngoai(X, p, d)
    if p.get("khuyen") and d != "len":
        n = 2 if p["khuyen"] == "to" else 1
        for x in ((K[7][0] - 1, K[7][1] + 1) if d == "xuong" else (7,)):
            [X.put(x, 9 + i, "y") for i in range(n)]
    mu(X, p, d)
    if p.get("hat") == "rom" and p["_toc"] == "mam":  # it has grown through the crown
        X.cay(MAM, -9, 2 if d != "trai" else 3)
    if p.get("hoa") and d != "len":
        X.cay(".w.\nwyw\n.w.", 0, 9 if d == "xuong" else 7)
    c = p.get("cai")
    if c == "hoa" and d != "len":
        X.cay(".t.\ntyt\n.t.", 0, 9 if d == "xuong" else 7)
    if c == "no":
        X.cay("r.r\nrRr\nr.r".replace("R", "m"), -1, {"xuong": 7, "trai": 6, "len": 3}[d])
    if c == "tram" and d != "xuong":
        X.cay("yy", 0, 9), X.cay("y", 1, 11)
    if c == "but" and d != "len":  # a pencil behind the ear
        X.cay("..y\n.y.\nk..", 4, 11 if d == "xuong" else 7)
    if c == "bong_dau":
        X.cay("yty\n.y.", -2, 5)
    if c == "sen":  # a wreath of water lilies
        for x, y in ((-1, 3), (2, 1), (5, 0), (8, 1), (11, 3)):
            X.cay(".t.\nwyw", y, x - 1)
    k = key(p, mood)
    px = lambda g: {q: k[c] for q, c in g.items()}
    toi = lambda c, n=0.5: mix(tone(c, -0.4), INK, n)
    vm = X and p.get("hat") and (mu_vien(p, k))
    return dict(R=R, sau=px(S_), mat=px(M), toc=px(H), tren=px(X), vien_da=toi(k["z"], 0.35), vien_toc=toi(k["k"], 0.4), vien_mu=vm or toi(k["k"], 0.4))


def mu_vien(p, k):
    return mix(tone(k["c"], -0.45), INK, 0.4)
