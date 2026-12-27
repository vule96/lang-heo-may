"""Things that stand outdoors: trees by season, boats, stalls, farm buildings, rocks, water works. VT[name] = sprite, foot at the bottom row."""

from lang_nha import *

VT = {}


def bang(n, s, sw=None):
    k = dict(PAL)
    k.update({a: PAL.get(b, b) for a, b in (sw or {}).items()})
    VT[n] = spr(s, k)


for n in (
    "co1",
    "co2",
    "da",
    "danho",
    "gocay",
    "canh",
    "rao",
    "thung",
    "homthu",
    "gieng",
    "chau",
    "sen",
    "lasen",
    "cau_ao",
):
    VT[n] = S[n]
# ------------------------------------------------------------------ trees: five tones per kind and season
T5 = dict(
    xanh=[
        ("#c4ee74", "#7fce54", "#46a24c", "#2b7a48", "#1f5a40"),
        ("#a8e060", "#62b848", "#358c44", "#226a42", "#184c38"),
        ("#ffe08a", "#f4b04a", "#d87c34", "#a8522e", "#6e3428"),
        ("#ffffff", "#e6effa", "#bccde8", "#8ba2c8", "#566a94"),
    ],
    non=[
        ("#ecf79a", "#bde66a", "#84c452", "#549a4a", "#33704a"),
        ("#cdf07c", "#94d450", "#5cac44", "#3a8442", "#285e3c"),
        ("#fff0a0", "#ffd05c", "#e8a03c", "#b87434", "#7a4a2c"),
        ("#ffffff", "#eef4fc", "#ccd9ee", "#9cb2d4", "#667aa4"),
    ],
    dam=[
        ("#9adc68", "#55b452", "#328a4c", "#226648", "#184a3c"),
        ("#84cc58", "#48a04a", "#2a7a44", "#1c5a40", "#143f34"),
        ("#f8b078", "#e07a48", "#b8503a", "#86382f", "#5a2628"),
        ("#ffffff", "#dfe9f7", "#b0c2e0", "#7f96be", "#4e618a"),
    ],
    dao=[
        ("#fff0f4", "#ffc4d6", "#f590b0", "#cf6690", "#8a3f68"),
        ("#c0ec74", "#7cc854", "#469c4a", "#2c7646", "#1f573e"),
        ("#f8d484", "#e8a04c", "#c46c38", "#94482f", "#602e28"),
        ("#ffffff", "#f0f0fa", "#d4d0e8", "#a49cc8", "#6c6494"),
    ],
    thong=[("#7cc86c", "#3f9a58", "#2a764c", "#1d5a44", "#143f36")] * 3
    + [("#ffffff", "#a8d0c4", "#4c8a74", "#2c6656", "#1c463e")],
)


def cay4(name, kind, seeds, w=46, h=52):
    """Trees in four seasons: name.0 .. name.3 ; several seeds give name_a, name_b..."""
    for i, sd in enumerate(seeds):
        for m in range(4):
            TREE["_"] = T5[kind][m]
            VT[f"{name}{i}.{m}"] = cay("_", sd, w + (i % 3) * 2 - 2, h + (i % 2) * 4)


cay4("cay_xanh", "xanh", (1, 12, 15))
cay4("cay_non", "non", (3, 4, 9), 44, 50)
cay4("cay_dam", "dam", (5, 14, 21), 50, 58)
cay4("cay_dao", "dao", (2, 7), 46, 52)


def thong(m, w=40, h=66):
    """Mountain pine in three skirts."""
    c = T5["thong"][m]
    a = np.zeros((h, w, 4), np.uint8)
    yy, xx = np.mgrid[0:h, 0:w]
    cx = w / 2 - 0.5
    a[h - 13 : h - 1, w // 2 - 3 : w // 2 + 3] = (*C("#a8683e"), 255)
    a[h - 13 : h - 1, w // 2 - 3] = (*C("#cf8c55"), 255)
    a[h - 13 : h - 1, w // 2 + 2] = (*C("#7a442f"), 255)
    lab = np.full((h, w), -1)
    for y0, y1, r in ((h * 0.34, h * 0.86, w * 0.48), (h * 0.16, h * 0.62, w * 0.38), (0, h * 0.38, w * 0.27)):
        t = (yy - y0) / (y1 - y0)
        hw = r * np.clip(t, 0, 1) ** 0.85 + 1
        edge = y1 - 2 - np.abs(((xx - cx) % 7) - 3) * 0.9 + np.abs(xx - cx) * -0.10
        q = (np.abs(xx - cx) <= hw) & (yy >= y0) & (yy < edge)
        l = (xx - cx) / np.maximum(hw, 1) * 0.5 + t * 0.9 + (((xx + yy * 2) % 7) < 2) * 0.14
        tt = np.digitize(l, (0.30, 0.72, 1.04))
        lab[q] = tt[q]
        low = q & ~np.vstack([q[2:], np.zeros((2, w), bool)])
        lab[low] = 3
    for t in range(4):
        put(a, lab == t, c[t])
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, c[4])
    return a


for m in range(4):
    VT[f"cay_thong0.{m}"] = thong(m)
    VT[f"cay_thong1.{m}"] = thong(m, 36, 58)


def bui4(name, kind, sd, w, h):
    for m in range(4):
        TREE["_"] = T5[kind][m]
        VT[f"{name}.{m}"] = bui("_", sd, w, h)


bui4("bui0", "xanh", 2, 26, 17)
bui4("bui1", "non", 5, 22, 15)
bui4("bui2", "dam", 8, 30, 20)


def tre4():
    base = lum()
    REC = {}
    for m in range(4):
        a = base.copy()
        if m == 1:
            tb = {}
        if m == 3:
            a = tang_tuyet(a, 6, 2)
        if m == 2:
            t0, t1 = [C(x) for x in T5["xanh"][0]], [
                C(x) for x in ("#f0e888", "#c8c84c", "#98a040", "#6a7a38", "#46582c")
            ]
            for u, v in zip(t0, t1):
                a[(a[..., :3] == u).all(-1)] = (*v, 255)
        VT[f"tre.{m}"] = a
        q = a[:, 20:70].copy()
        VT[f"tre_nho.{m}"] = q
        e = nb(q[..., 3] > 0)


tre4()


def dua(m, w=66, h=78):
    """Coconut palm leaning towards the sea."""
    a = np.zeros((h, w, 4), np.uint8)
    q = np.zeros((h, w), bool)
    for i in range(52):
        t = i / 51
        x = 14 + 22 * t**0.7
        y = h - 2 - i
        q[y, int(x) : int(x) + (6 if t < 0.12 else 5 if t < 0.5 else 4)] = True
    put(a, q, "#b88a58")
    yy, xx = np.mgrid[0:h, 0:w]
    put(a, q & (yy % 5 == 0), "#8a5a3a")
    put(a, q & ~np.hstack([np.zeros((h, 1), bool), q[:, :-1]]), "#dcb480")
    cx, cy = 37, 27
    L = (
        (("#a8e060", "#5cb44c", "#3a8c44", "#1f5a40") if m != 2 else ("#dcd868", "#a8b048", "#7c8a3c", "#4a5a2c"))
        if m != 3
        else ("#ffffff", "#b8dcc0", "#5a9a74", "#2c5a4c")
    )
    for ang, n in ((-165, 30), (-200, 25), (-130, 24), (-95, 20), (-55, 25), (-15, 31), (20, 25)):
        g = np.zeros((h, w), bool)
        for i in range(n * 2):
            t = i / (n * 2 - 1)
            r = math.radians(ang)
            x = cx + math.cos(r) * n * t
            y = cy + math.sin(r) * n * t * 0.75 + (13 * t * t)
            th = 3.6 * math.sin(min(1, t * 1.15 + 0.12) * math.pi) + 0.7
            g |= (np.abs(xx - x) <= 1) & (np.abs(yy - y) <= th)
        put(a, nb(g) & ~g, L[3])
        put(a, g, L[1])
        put(a, g & ((xx + yy) % 4 == 0), L[2])
        put(a, g & ~np.vstack([np.zeros((1, w), bool), g[:-1]]), L[0])
    for x, y in ((33, 30), (39, 31), (36, 34)):
        e = np.hypot(xx - x, yy - y)
        put(a, e <= 3.4, "#5a352c")
        put(a, e <= 2.4, "#c0884c")
        put(a, np.hypot(xx - x + 1, yy - y + 1) <= 0.9, "#ecc088")
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, L[3])
    return a


for m in range(4):
    VT[f"cay_dua.{m}"] = dua(m)


def cay_qua(fr, col, m, big=True, on=True):
    TREE["_"] = T5["xanh"][m] if m != 0 or col != "dao" else T5["dao"][0]
    a = cay("_", 31, 42 if big else 28, 46 if big else 30)
    if fr is not None and on:
        r = rng(5)
        h, w = a.shape[:2]
        for x, y in ((9, 16), (18, 9), (28, 13), (33, 21), (13, 25), (23, 22), (29, 29), (19, 30)):
            x, y = int(x * w / 42), int(y * h / 46)
            b = Be(w, h)
            a[y - 1 : y + 4, x : x + 3] = (*C("#5a2838"), 255)
            a[y : y + 3, x - 1 : x + 4] = (*C("#5a2838"), 255)
            a[y : y + 3, x : x + 3] = (*C(fr), 255)
            a[y, x] = (*C(tone_k(fr, 0.5)), 255)
    return a


QUA = dict(
    trai_dao="#ff9a8c",
    trai_man="#c8406c",
    trai_vai="#f2543f",
    xoai="#ffc040",
    chuoi="#ffd24d",
    trai_hong="#f0703c",
    buoi_da_xanh="#c4dc6c",
    cam="#ff9a3c",
)
for k, c in QUA.items():
    VT["qua_" + k] = cay_qua(c, k, 0)
for m in range(4):
    VT[f"cay_an_qua.{m}"] = cay_qua(None, "", m)
    VT[f"cay_con.{m}"] = cay_qua(None, "", m, False)
bang(
    "mam_cay",
    """
....gg..gg....
...glgDDglg...
...DgGDgGgD...
....DDgGDD....
......Dg......
......DG......
.....qqqqq....
...qqccccqqq..
....qqqqqqq...
""",
)


# ------------------------------------------------------------------ tea, reeds, farm bits
def che(m, w=48):
    a = np.zeros((15, w, 4), np.uint8)
    t = [
        ("#a8e868", "#5cb84c", "#2f8444", "#1c5a3c"),
        ("#8cd458", "#48a044", "#26743e", "#184e38"),
        ("#d8d468", "#98a444", "#66783a", "#3c5030"),
        ("#ffffff", "#b8d4c4", "#5a9474", "#2c5c4a"),
    ][m]
    yy, xx = np.mgrid[0:15, 0:w]
    top = 3 - 1.6 * np.abs(np.sin(xx * math.pi / 8))
    q = (yy >= top) & (yy < 14)
    q[:, 0] = q[:, -1] = False
    put(a, q, t[1])
    put(a, q & (yy < top + 3), t[0])
    put(a, q & (yy > 8) & ((xx + yy) % 3 > 0), t[2])
    put(a, q & (yy > 11), t[2])
    put(a, q & (yy > 3) & (yy < 9) & ((xx * 3 + yy * 5) % 11 == 0), t[0])
    put(a, nb(q) & ~q, t[3])
    return a


for m in range(4):
    VT[f"che.{m}"] = che(m)
bang(
    "lau",
    """
...ii.......ii..
...ii..ii...ii..
...cc..ii...cc..
...cc..cc...cc..
...g...cc...g...
g..g...g..g.g..g
g..g.g.g..g.g.g.
Dg.g.gDg..gDg.g.
.g.gDg.g.gDg.gD.
.gDg.gDg.g.gDg..
..gDgg.gDgDgg...
..DgDgDgDgDgD...
...DDDDDDDDD....
""",
    {"i": "#c89060", "c": "#8a5236"},
)
bang(
    "bu_nhin",
    """
......########........
....##YYYYYYYY##......
..##yYYYYYYYYYYj##....
.#jjjjjjjjjjjjjjjj#...
..####aaaaaaaa####....
.....#a#aaaa#a#.......
.....#aaappaaa#.......
.....#ba####ab#.......
......#bbbbbb#........
#######rrRRrr########.
#ybbrrrrRrRrRrrrrbby#.
#YbbRRRrRrRrRrRRRbbj#.
.####.#rRrRrR#.####...
......#RrRrRr#........
......#rRrRrR#........
......#444444#........
.......##bb##.........
........#bc#..........
........#bc#..........
........#bc#..........
.......#bbcc#.........
.......######.........
""",
    {"a": "#f4dca0", "p": "#c89060", "r": "#e86a5c", "R": "#5a86c8"},
)
bang(
    "dong_rom",
    """
............##..............
..........##yY##............
........##yYYyYj##..........
......##yYyYYYjYYj##........
.....#yYYjYyYYYYjYYj#.......
....#yYyYYYYjYyYYYjYj#......
...#yYYYjYYYYYYjYYYYYj#.....
...#YjYYYYyYjYYYYYjYjj#.....
..#yYYYyYYYYYYyYYYYYYYj#....
..#YYjYYYYjYYYYYjYYYjYj#....
.#yYYYYYjYYYYjYYYYYYYYjj#...
.#YYYjYYYYYYYYYYjYYjYYjj#...
.#YjYYYYYjYYYjYYYYYYYjjj#...
..#jjYjYjYjYjYjYjYjYjjj#....
...####################.....
""",
)
bang(
    "bang_tin",
    """
...####################...
..#rrrrrrrrrrrrrrrrrrrr#..
.#RRRRRRRRRRRRRRRRRRRRRR#.
..######################..
...#aaaaaaaaaaaaaaaaaa#...
...#awwwwabbbbyyyyybbb#...
...#aw##wabWWbyyyyybWW#...
...#awwwwabW#byy##ybWW#...
...#aw##wabWWbyyyyybW##...
...#awwwwabWWbbbbbbbWW#...
...#abbbbbb##bwwwwwbbb#...
...#abuuuubbbbw###wbbb#...
...#abu##ubbbbwwwwwbbb#...
...####################...
....#ab#..........#ab#....
....#ab#..........#ab#....
....#ab#..........#ab#....
....#bc#..........#bc#....
....####..........####....
""",
)
bang(
    "bien_duong",
    """
.....##...........
..###ab########...
.#aaaaaaaaaaaaa#..
.#abbbbbbbbbbbbb#.
.#ab##b###b##bbbb#
.#abbbbbbbbbbbbb#.
.#ccccccccccccc#..
..###ab########...
.....ab...........
....#ab#..........
....#ab#..........
....#ab#..........
....#bc#..........
...######.........
""",
)
bang(
    "ghe_dai",
    """
.############################.
#aaaaaaaaaaaaaaaaaaaaaaaaaaab#
#abbbbbbbbbbbbbbbbbbbbbbbbbbc#
#cccccccccccccccccccccccccccc#
.############################.
..#bc#..................#bc#..
..#bc#..................#bc#..
..#bc#..................#bc#..
..####..................####..
""",
)
bang(
    "cot_den",
    """
.....###......
....#rrr#.....
...#irrRR#....
..#########...
...#yYYYj#....
...#yYYYj#....
...#yYYYj#....
...#jYYjj#....
..#########...
.....#n#......
.....#n#......
.....#no#.....
.....#no#.....
.....#no#.....
.....#no#.....
.....#no#.....
.....#no#.....
.....#no#.....
....#nnoo#....
...#nnnooo#...
...########...
""",
)
bang(
    "rao_da",
    """
................
..####...#####..
.#1122###11122#.
#112223#1122223#
#122223#1222233#
#########3233###
#1122#11112#112#
#12223#122223#2#
#22233#222333#3#
#233###33####33#
################
.##############.
""",
    {"#": "#55536a"},
)
bang(
    "rao_tre",
    """
.#.....#......#.
#l#...#l#....#l#
#g#...#g#....#g#
################
#llllllllllllll#
################
#g#...#g#....#g#
#g#...#g#....#g#
################
#gggggggggggggG#
################
#G#...#G#....#G#
#G#...#G#....#G#
.#.....#......#.
""",
    {"#": "#2b5a3a"},
)
bang(
    "to_ong",
    """
.....########.....
....#yyyyyyYj#....
...############...
...#yYYYYYYYYj#...
..#yYYYYYYYYYYj#..
..##############..
..#yYYYYYYYYYYj#..
.#yYYYY####YYYYj#.
.#YYYY#qqqq#YYYj#.
.#YYYY#qqqq#YYYj#.
.################.
.#jYYYYYYYYYYYjj#.
..##############..
...#ab#....#ab#...
...#bc#....#bc#...
...####....####...
""",
)


def ho_da(m=0, w=96, h=64):
    """Hot spring ringed with stones."""
    a = np.zeros((h, w, 4), np.uint8)
    yy, xx = np.mgrid[0:h, 0:w]
    e = ((xx - w / 2) / (w / 2 - 7)) ** 2 + ((yy - h / 2) / (h / 2 - 7)) ** 2
    put(a, e < 1, "#7cd4e8")
    put(a, (e < 1) & (yy < h / 2 - 10), "#58b8d8")
    put(a, (e < 0.55) & (yy > h / 2 - 6), "#a8ecf4")
    r = rng(3)
    for i in range(24):
        x, y = int(r.integers(16, w - 22)), int(r.integers(16, h - 14))
        (e[y, x] < 0.8 and e[y, min(w - 1, x + 7)] < 0.8) and a.__setitem__(
            (slice(y, y + 1), slice(x, x + int(r.integers(3, 8)))), (*C("#e0faff"), 255)
        )
    for k in np.linspace(0, 2 * math.pi, 21)[:-1]:
        x, y = w / 2 + math.cos(k) * (w / 2 - 7), h / 2 + math.sin(k) * (h / 2 - 6)
        n = "da" if int(k * 10) % 3 else "danho"
        q = S[n]
        q = tang_tuyet(q, 3) if m == 3 else q
        X, Y = int(x - q.shape[1] / 2), int(y - q.shape[0] / 2)
        X, Y = max(0, min(w - q.shape[1], X)), max(0, min(h - q.shape[0], Y))
        z = q[..., 3] > 0
        a[Y : Y + q.shape[0], X : X + q.shape[1]][z] = q[z]
    return a


for m in range(4):
    VT[f"suoi_nong.{m}"] = ho_da(m)


def thuyen(w=78, h=46, c="do", sail=True):
    """Fishing boat seen from the side, painted eyes on the bow."""
    b = Be(w, h)
    hi, ba, sh_, dp = ROOF[c]
    yy, xx = np.mgrid[0:h, 0:w]
    top = h - 20 + 6 * np.cos((xx - w / 2) / (w / 2) * 1.5) ** 2
    hull = (yy >= top) & (yy < h - 4) & (np.abs(xx - w / 2) < (w / 2 - 2) - (yy - (h - 20)) * 0.55)
    b.put(hull, ba)
    b.put(hull & (yy < top + 3), "#f3e2b8")
    b.put(hull & (yy > h - 9), dp)
    b.put(hull & (yy % 5 == 0) & (yy > top + 4), sh_)
    b.put(nb(hull) & ~hull, "#4e2c2c")
    b.B(w - 18, h - 15, 6, 5, "#ffffff", "#4e2c2c")
    b.R(w - 15, h - 14, 2, 3, "#40283c")
    b.B(w // 2 - 14, h - 27, 22, 13, "#dca068", "#5a352c")
    [b.R(w // 2 - 13 + i * 5, h - 26, 1, 11, "#8a5236") for i in range(5)]
    b.B(w // 2 - 17, h - 30, 28, 5, "#e0b85c", "#5a352c")
    if sail:
        b.R(w - 24, 2, 2, h - 20, "#5a352c")
        b.R(w - 22, 2, 12, 7, "#ee4e40")
        b.R(w - 20, 4, 3, 3, "#ffd24d")
    return b.a


VT["thuyen_do"] = thuyen()
VT["thuyen_xanh"] = thuyen(70, 44, "xanh")
VT["thuyen_luc"] = thuyen(74, 44, "luc")
bang(
    "thung_chai",
    """
.......############.......
....###yYyYyYyYyYyY###....
..##yYy############yYy##..
.#yYy##qqqqqqqqqqqq##YyY#.
#yYy#qccbccbccbccbccq#YyY#
#Yy#qcbccbccbccbccbccq#yY#
#yYy##qqbccbccbccbqq##YyY#
#YyYyY##############YyYyj#
#yYjYyYjYyYjYyYjYyYjYyYjj#
.#YyYjYyYjYyYjYyYjYyYjYj#.
..#jYyYjYyYjYyYjYyYjYjj#..
...##jYjYjYjYjYjYjYjj##...
.....################.....
""",
)
bang(
    "chai_luoi",
    """
...#..........................#...
..#a##########################a#..
..#a#x.x#x.x#x.x#x.x#x.x#x.x##a#..
..#a#.x.#.x.#.x.#.x.#.x.#.x.##a#..
..#a#x.x#x.x#x.x#x.x#x.x#x.x##a#..
..#a#.x.#.x.#.x.#.x.#.x.#.x.##a#..
..#a#x.x#x.x#x.x#x.x#x.x#x.x##a#..
..#a#.x.#.x.#.x.#.x.#.x.#.x.##a#..
..#b#P..P...P..P...P..P..P..##b#..
..#b#.......................##b#..
..#b#.......................##b#..
..#c#.......................##c#..
..####......................####..
""",
    {"x": "#7a96a8", "#": "#5a4a5c"},
)


def sap(c1, c2="#ffffff", items=(), w=58, h=54):
    """Market stall with goods on a slanted board."""
    b = Be(w, h)
    [b.B(x, 12, 4, h - 14, "#c98348", "#5a352c") for x in (3, w - 7)]
    b.B(2, h - 24, w - 4, 18, "#d9985e", "#5a352c")
    b.R(3, h - 23, w - 6, 7, "#f0c890")
    b.R(3, h - 14, w - 6, 1, "#985532")
    mai_hien(b, 1, 3, w - 2, c1, c2, 13)
    for i, k in enumerate(items):
        q = VAT[k]
        b.dan(q[:14], 5 + i * 13, h - 33)
    return b.a


VT["sap_rau"] = sap("#58ac64", items=("cai_thao", "ca_rot", "ca_chua", "bap"))
VT["sap_ca"] = sap("#4f8ed0", items=("ca_chep", "ca_loc", "vo_so"))
VT["sap_banh"] = sap("#f08a3c", items=("banh_ran", "com_nam", "ca_nuong"))
VT["sap_vai"] = sap("#8f68b8", items=("len_cuu", "hoa_lam", "ngoc_trai"))
VT["sap_trong"] = sap("#e0463c")


def chuong(w=132, h=104, c="do"):
    """Barn with a gambrel front and two tall doors."""
    b = Be(w, h)
    tuong(b, "go", 8, 46, w - 16, 52, False)
    b.R(9, 47, w - 18, 51, "#c8503c")
    [b.R(x, 47, 1, 51, "#a03a34") for x in range(9, w - 9, 7)]
    [b.R(x + 1, 47, 1, 51, "#e87c60") for x in range(9, w - 9, 7)]
    b.B(w // 2 - 20, 60, 40, 38, "#f3e2b8", "#5c2433")
    b.B(w // 2 - 18, 62, 18, 36, "#a35d34", "#5c2433")
    b.B(w // 2, 62, 18, 36, "#a35d34", "#5c2433")
    for s in (0, 1):
        for i in range(16):
            b.R(w // 2 - 17 + s * 18 + i, 64 + int(i * 2.0), 2, 2, "#f3e2b8")
            b.R(w // 2 - 17 + s * 18 + 15 - i, 64 + int(i * 2.0), 2, 2, "#f3e2b8")
    for x in (20, w - 34):
        so(b, "chop", x, 64, 14, 13, "#f3e2b8")
    mai_ngoi(b, c, 0, w, 10, 48)
    b.B(w // 2 - 9, 22, 18, 16, "#f3e2b8", "#5c2433")
    b.R(w // 2 - 6, 25, 12, 10, "#40283c")
    b.R(w // 2 - 6, 31, 12, 4, "#ffd24d")
    if w > 150:  # the bigger one has a loft window on either side and a vane
        for x in (w // 2 - 46, w // 2 + 32):
            so(b, "tron", x, 26, 14, 12, "#f3e2b8")
        for y in range(46, 58, 1):
            b.R(8, y, w - 16, 1, "#b0443c" if y % 4 else "#8a3a34")
        b.R(8, 57, w - 16, 2, "#f3e2b8")
    return b.a, w // 2


NHA["chuong_bo"] = (*chuong(), (5, 46))
NHA["chuong_bo_lon"] = (*chuong(168, 112), (5, 46))
NHA["chuong_ngua"] = (
    (*nha_lang(w=88, roof="nau", wall="go", door=("mo", 0.5), wins=())[:2], (4, 39))
)
NHA["chuong_ga_lon"] = (
    *nha_lang(w=112, straw=True, hr=34, wall="go", door=("mot", 0.5), wins=(0.2, 0.8), wink="song")[:2],
    (4, 43),
)


def rap_hat(w=136, h=108):
    """Travelling theatre: a raised stage with red curtains."""
    b = Be(w, h)
    b.B(8, 66, w - 16, 38, "#b8603c", "#5a352c")
    [b.R(x, 67, 1, 36, "#8a4232") for x in range(16, w - 12, 9)]
    b.B(6, 60, w - 12, 9, "#e8b87c", "#5a352c")
    b.R(7, 61, w - 14, 2, "#f8d8a0")
    b.R(16, 26, w - 32, 34, "#4a2c62")
    [
        b.dan(spr("..#..\n.###.\n#####\n.###.\n..#..", {"#": "#ffd24d"}), x, y)
        for x, y in ((36, 32), (64, 40), (94, 31), (50, 48), (84, 49))
    ]
    for x0, x1, s in ((14, 40, 1), (w - 40, w - 14, -1)):
        for i, x in enumerate(range(x0, x1, 5)):
            b.R(x, 24, 5, 36 - (abs(x - (x0 if s > 0 else x1 - 5)) // 4), ("#e0463c", "#c23a3c")[i % 2])
            b.R(x, 24, 1, 34 - (abs(x - (x0 if s > 0 else x1 - 5)) // 4), "#ff8a78")
    for i, x in enumerate(range(12, w - 12, 8)):
        b.R(x, 22, 8, 7 + (i % 2) * 3, "#ffd24d" if i % 2 else "#e0463c")
        b.R(x, 22, 8, 1, "#fff2a8")
    for x in (8, w - 15):
        b.B(x, 18, 7, 44, "#c98348", "#5a352c")
        b.R(x + 1, 19, 1, 42, "#eeb478")
    mai_ngoi(b, "tim", 0, w, 9, 25)
    b.B(w // 2 - 12, 98, 24, 9, "#e8b87c", "#5a352c")
    b.R(w // 2 - 11, 102, 22, 1, "#a8683e")
    den_long(b, 24, 28)
    den_long(b, w - 31, 28)
    return b.a, None


NHA["rap_hat"] = (*rap_hat(), (4, 25))


VO = spr(  # a hole in a pane, with cracks running away from it
    """
.k....k....
..k..k...k.
..kddk..k..
kkddddkk...
..dhhddk...
..dhhhdd...
.kddhhhdkkk
k..ddhddk..
...kdddk...
..k..k..k..
.k...k.....
""",
    {"k": "#7c9cb4", "d": "#54748c", "h": "#304858"},
)


def nha_kinh(vo=False, w=112, h=96):
    b = Be(w, h)
    b.B(8, 30, w - 16, 60, "#c8eef8", "#6d7c8a")
    for x in range(8, w - 8, 12):
        b.R(x, 30, 1, 60, "#f4faff")
    for y in range(30, 88, 12):
        b.R(9, y, w - 18, 1, "#f4faff")
    yy, xx = np.mgrid[0:h, 0:w]
    m = (yy >= 4) & (yy < 32) & (np.abs(xx - w / 2 + 0.5) < 14 + (yy - 4) * 1.6)
    b.put(m, "#a8dcf0")
    b.put(m & ((xx - w // 2) % 12 == 0), "#f4faff")
    b.put(m & (yy % 9 == 4), "#f4faff")
    b.put(nb(m) & ~m, "#6d7c8a")
    [
        b.dan(CAY[k][1], x, y - CAY[k][1].shape[0])
        for k, x, y in (("ca_chua", 14, 86), ("huong_duong", 28, 86), ("hong_do", 72, 86), ("bap", 86, 86))
    ]
    for i, (x, y) in enumerate(((22, 32), (34, 56), (70, 32), (82, 44), (45, 14), (63, 20)) if vo else ()):
        a = VO[:, ::-1] if i % 2 else VO
        b.dan(a[::-1] if i % 3 == 1 else a, x, y)
    b.B(w // 2 - 10, 56, 20, 34, "#e8f8ff", "#6d7c8a")
    b.R(w // 2, 57, 1, 32, "#6d7c8a")
    b.R(w // 2 - 3, 72, 2, 4, "#ffd24d")
    b.B(4, 88, w - 8, 6, "#c9bfc0", "#6d5c6a")
    return b.a, w // 2


NHA["nha_kinh"] = (*nha_kinh(), (4, 30))
NHA["nha_kinh_vo"] = (*nha_kinh(True), (4, 30))


def kho_rom(w=44, h=92):
    b = Be(w, h)
    b.B(4, 22, w - 8, 68, "#c9bfc0", "#6d5c6a")
    [b.R(5, y, w - 10, 1, "#9a8f9c") for y in range(30, 88, 8)]
    b.R(6, 23, 4, 66, "#ece4e2")
    b.R(w - 9, 23, 4, 66, "#a89ca8")
    yy, xx = np.mgrid[0:h, 0:w]
    m = ((xx - w / 2 + 0.5) / (w / 2 - 2)) ** 2 + ((yy - 24) / 21) ** 2 < 1
    m &= yy < 26
    b.put(m, "#ee6a4a")
    b.put(m & (xx < w / 2 - 8), "#ffa67c")
    b.put(m & (xx > w / 2 + 8), "#a93a3c")
    b.put(nb(m) & ~m, INK1)
    b.B(w // 2 - 6, 66, 12, 24, "#8a5236", "#5a352c")
    return b.a


VT["kho_rom"] = kho_rom()


def guong(f=0, n=62):
    """Bamboo water wheel, two frames."""
    a = np.zeros((n, n, 4), np.uint8)
    yy, xx = np.mgrid[0:n, 0:n]
    d_ = np.hypot(xx - n / 2 + 0.5, yy - n / 2 + 0.5)
    th = np.arctan2(yy - n / 2 + 0.5, xx - n / 2 + 0.5) + f * math.pi / 16
    k = np.abs(((th / (2 * math.pi) * 16) % 1) - 0.5)
    put(a, (d_ < n / 2 - 3) & (k > 0.5 - 1.4 / np.maximum(d_, 1) / (math.pi / 8) * 0.7), "#d0a44c")
    for r0 in (n / 2 - 5, n / 2 - 14):
        put(a, np.abs(d_ - r0) < 1.6, "#c98348")
        put(a, np.abs(d_ - r0 + 1.2) < 0.6, "#f0c890")
    put(a, (d_ > n / 2 - 7) & (d_ < n / 2 - 1) & (k > 0.36), "#8a5236")
    put(a, d_ < 4, "#8a5236")
    put(a, d_ < 2, "#f0c890")
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, "#5a352c")
    return a


VT["guong0"], VT["guong1"] = guong(0), guong(1)


def da_to(w=44, h=34, seed=1, m=0):
    """Big rock."""
    a = np.zeros((h, w, 4), np.uint8)
    yy, xx = np.mgrid[0:h, 0:w]
    r = rng(seed)
    q = np.zeros((h, w), bool)
    for cx, cy, rx, ry in (
        (w * 0.5, h * 0.62, w * 0.46, h * 0.36),
        (w * 0.36, h * 0.46, w * 0.28, h * 0.40),
        (w * 0.66, h * 0.52, w * 0.26, h * 0.34),
    ):
        q |= ((xx - cx) / rx) ** 2 + ((yy - cy) / ry) ** 2 < 1
    q[h - 2 :] = False
    l = (xx / w) * 0.6 + (yy / h) * 0.9 + (((xx * 2 + yy) % 9) < 2) * 0.08
    put(a, q, "#a4a4b4")
    put(a, q & (l < 0.62), "#c8c8d4")
    put(a, q & (l < 0.40), "#e4e4ec")
    put(a, q & (l > 1.0), "#7c7c94")
    put(a, nb(q) & ~q, "#55536a")
    for _ in range(7):
        x, y = int(r.integers(8, w - 12)), int(r.integers(8, h - 8))
        a[y, x : x + 5] = np.where(q[y, x : x + 5, None], (*C("#7c7c94"), 255), a[y, x : x + 5])
        a[y + 1, x + 3 : x + 7] = np.where(q[y + 1, x + 3 : x + 7, None], (*C("#7c7c94"), 255), a[y + 1, x + 3 : x + 7])
    return a


VT["da_to0"], VT["da_to1"] = da_to(), da_to(34, 28, 5)
bang(
    "cot_co",
    "\n".join(
        [
            "......####......",
            "......#yy#......",
            "......#jj#......",
            "....##########..",
            "....#rrrrrrrr#..",
            "....#rYYYYYYr#..",
            "....#rYggggYr#..",
            "....#rYguugYr#..",
            "....#rYguugYr#..",
            "....#rYggggYr#..",
            "....#rYYYYYYr#..",
            "....#rrrrrrrr#..",
            "....##########..",
        ]
        + ["......#ab#......"] * 30
        + [".....#1223#.....", "....#112233#....", "....########...."]
    ),
)
bang(
    "hoa_dai",
    """
.w..Y..t.
wyw.YgtYt
.w.gYg.t.
.g.gDg.g.
.gDgDgDg.
..DgDgD..
""",
)
bang(
    "la_rung",
    """
..P.....
.PrP..Y.
..P..YjY
......Y.
""",
)
bang(
    "cui",
    """
..............
..####........
.#yYb#######..
.#Yjb#aabbb##.
..####bbccc#y#
.#yYb#######j#
.#Yjb#aabbb##.
..####bbccc#..
......######..
""",
)
bang(
    "xe_keo",
    """
..................####..
.................#ab#...
################ab#.....
#aaaaaaaaaaaaaab##......
#abbbbbbbbbbbbbbc#......
#cccccccccccccccc#......
#abbbbbbbbbbbbbbc#......
##################......
....#####.....#ab#......
...#nnnnn#....#ab#......
..#n#qqq#n#...#ab#......
..#nq#n#qn#...#bc#......
..#n#qqq#n#...####......
...#nnnnn#..............
....#####...............
""",
)


def doi_mau(a, tu, den):
    """Swap exact colours, tone by tone."""
    a = a.copy()
    k = (a[..., 0].astype(np.int32) << 16) | (a[..., 1].astype(np.int32) << 8) | a[..., 2]
    o = a.copy()
    for u, v in zip(tu, den):
        o[(k == int(u[1:], 16)) & (a[..., 3] > 0), :3] = C(v)
    return o


for m in range(4):
    VT[f"cay_da.{m}"] = doi_mau(
        NHA["cay_da"][0],
        TREE["dam"],
        T5["dam"][m] if m != 2 else ("#c8dc78", "#8cb04c", "#5c8a44", "#3c6a3e", "#284c34"),
    )
# snow and per-season copies of everything that wears snow
for n in (
    "gieng",
    "homthu",
    "thung",
    "rao",
    "rao_da",
    "rao_tre",
    "gocay",
    "da",
    "danho",
    "da_to0",
    "da_to1",
    "bang_tin",
    "bien_duong",
    "ghe_dai",
    "cot_den",
    "bu_nhin",
    "dong_rom",
    "to_ong",
    "thung_chai",
    "thuyen_do",
    "thuyen_xanh",
    "thuyen_luc",
    "sap_rau",
    "sap_ca",
    "sap_banh",
    "sap_vai",
    "sap_trong",
    "kho_rom",
    "xe_keo",
    "cui",
):
    VT[n + ".3"] = tang_tuyet(VT[n], 3 if VT[n].shape[0] > 14 else 2)
for n in ("thuyen_do", "thuyen_xanh", "thuyen_luc"):
    VT[n + ".3"][:11, -26:] = VT[n][:11, -26:]  # a flag shakes the snow off
if __name__ == "__main__":
    p = Pix("#9cdc66", w=900, h=620)
    x = y = 5
    hh = 0
    for n, a in VT.items():
        if x + a.shape[1] > 895:
            x = 5
            y += hh + 4
            hh = 0
        p.blit(a, x, y)
        x += a.shape[1] + 4
        hh = max(hh, a.shape[0])
    print(y + hh, len(VT))
    y += hh + 6
    x = 5
    for n in ("chuong_bo", "chuong_ngua", "chuong_ga_lon", "nha_kinh", "cay_da"):
        a = NHA[n][0]
        p.blit(a, x, y)
        x += a.shape[1] + 6
    p.out("/tmp/vt.png", 2)
