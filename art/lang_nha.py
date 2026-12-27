"""Every building of the village by name: NHA[name] = (sprite, door x or None, rows of roof for snow)."""

from nha_cua import *

v_(
    "sach",
    """
................
..#####..#####..
.#wwwww##wwwwW#.
.#wbbbww#wbbbW#.
.#wwwww##wwwwW#.
.#wbbbbw#wbbbW#.
.#wwwww##wwwwW#.
.#wbbbww#wbbbW#.
.#wwwww##wwwwW#.
.#wbbbbw#wbbwW#.
.#wwwww##wwwwW#.
.#WWWWWW#WWWWW#.
.#rrrrrr#rrrrR#.
..######.#####..
""",
)
v_(
    "thu",
    """
................
................
.##############.
.#w#wwwwwwww#W#.
.#ww#wwwwww#WW#.
.#www#wwww#wWW#.
.#wwww#ww#wwWW#.
.#www#w##w#wWW#.
.#ww#wwrrww#WW#.
.#w#wwwrrwww#W#.
.##WWWWWWWWWW##.
.##############.
""",
)
v_(
    "keo",
    """
..#..........#..
.#n#........#n#.
.#mn#......#mn#.
..#mn#....#mn#..
...#mn#..#mn#...
....#mn##mn#....
.....#mnmn#.....
......#oo#......
.....#rrrr#.....
...##rR##rR##...
..#rr##..##rr#..
.#r#..#..#..#r#.
.#r#..#..#..#r#.
..#rrr#..#rrr#..
...###....###...
""",
)
v_(
    "roi",
    """
......####......
.....#rrrr#.....
....#rrrrrr#....
....#aaaaaa#....
...#pa#aa#ap#...
...#aaaaaaaa#...
....#aa##aa#....
.....#aaaa#.....
...##YYYYYY##...
..#aYYrYYrYYa#..
...#YYYYYYYY#...
...#YYrYYrYY#...
....#YYYYYY#....
......#qq#......
......#qq#......
.......##.......
""",
    {"a": "#ffd8ac", "p": "#f48eb0"},
)
v_(
    "chum",
    """
.....######.....
....#bccccq#....
.....######.....
...##abbbcc##...
..#aabbbbbccq#..
.#aabbbbbbbccq#.
.#abb####bbccq#.
.#abbbbbb#bccq#.
.#abb####bbccq#.
.#abbbbbbbbccq#.
.#bbbbbbbbcccq#.
..#bbbbbbbccq#..
...#bbbbcccq#...
....########....
""",
)
v_(
    "cau_xem",
    """
................
.....#####......
...##EEEEE##....
..#EeeEEEEEF#...
.#EewwEEEEEEF#..
.#EewEEEEYEEF#..
.#EeEEEEYyYEF#..
.#EEEEEEEYEEF#..
.#EEEEEEEEEFF#..
..#EEEEEEEFF#...
...##FFFFF##....
..###########...
..#YYYYYYYjj#...
.#YYYYYYYYYjj#..
.#############..
""",
)


def khung_go(b, x, y, w, h, c="#a8683e"):
    b.B(x, y, w, h, c, "#5a352c")
    b.R(x + 1, y + 1, w - 2, 1, tone_k(c, 0.4))


NHA = {}


def them(name, spec):
    a, cx = nha_lang(**spec)
    NHA[name] = (a, cx, (4, 9 + spec.get("hr", 30)))


# little additions leaning on a wall ------------------------------------------------
def do_go(x):  # stack of logs
    def f(b, w, wy):
        for j, n in enumerate((4, 3, 2)):
            for i in range(n):
                X, Y = int(w * x) + i * 7 + j * 3, wy + 29 - j * 6
                b.B(X, Y, 8, 7, "#e2a868", "#5a352c")
                b.R(X + 3, Y + 3, 2, 1, "#a8683e")

    return f


def do_xo(x, c="#8fb4e4"):
    def f(b, w, wy):
        X = int(w * x)
        b.B(X, wy + 27, 10, 9, c, "#4e4058")
        b.R(X + 1, wy + 28, 8, 2, tone_k(c, 0.5))
        b.R(X + 2, wy + 25, 6, 1, "#4e4058")

    return f


def do_chau(x):
    return lambda b, w, wy: b.dan(S["chau"], int(w * x), wy + 26)


def do_chum(x, n=2):
    return lambda b, w, wy: [b.dan(VAT["chum"], int(w * x) + i * 13, wy + 23 + i % 2 * 2) for i in range(n)]


def do_luoi(x, n=26):
    def f(b, w, wy):
        X = int(w * x)
        for j in range(0, 18):
            for i in range(0, n):
                if (i + j) % 5 == 0 or (i - j) % 5 == 0:
                    b.R(X + i, wy + 7 + j, 1, 1, "#5a7a8c")
        [b.R(X + i, wy + 24 + (i // 4) % 2, 3, 3, "#f08a3c") for i in range(0, n, 6)]

    return f


def do_lua(x):  # the forge glowing behind the open front
    def f(b, w, wy):
        X = int(w * x)
        b.R(X, wy + 22, 14, 10, "#6c6c88")
        b.R(X + 1, wy + 18, 12, 6, "#f2543f")
        b.R(X + 3, wy + 15, 8, 7, "#ffb050")
        b.R(X + 5, wy + 17, 4, 5, "#fff2a8")

    return f


def do_vai(x):  # dyed cloth drying
    def f(b, w, wy):
        X = int(w * x)
        for i, c in enumerate(("#5a6ac8", "#f48eb0", "#8f68b8")):
            b.R(X + i * 8, wy + 9 + i % 2, 7, 17 - i * 2, c)
            b.R(X + i * 8, wy + 9 + i % 2, 2, 17 - i * 2, tone_k(c, 0.35))
        b.R(X - 2, wy + 8, 28, 1, "#5a352c")

    return f


def do_ong(x):
    return lambda b, w, wy: [
        (b.B(int(w * x), wy + 18 + j * 4, 14 - abs(j - 1) * 2 if j < 3 else 14, 5, "#f0c050", "#8a5a1c"))
        for j in range(4)
    ]


def ong_khoi(b, w, wy):
    pass


them(
    "tap_hoa",
    dict(
        w=124,
        roof="cam",
        wall="vang",
        door=("mo", 0.33),
        wins=(0.72,),
        wink="chop",
        awn=(0.13, 0.42, "#f08a3c"),
        sign=("gui_may", 0.72),
        extra=(do_chum(0.56, 1), do_chau(0.88)),
    ),
)
them(
    "nha_che",
    dict(
        w=100,
        roof="luc",
        wall="tre",
        door=("mot", 0.5),
        wins=(0.24, 0.76),
        wink="song",
        sign=("tra_kho", 0.5),
        extra=(do_chau(0.09),),
    ),
)
them(
    "lo_ren",
    dict(
        w=112,
        roof="den",
        wall="da",
        door=("mo", 0.36),
        wins=(0.76,),
        wink="song",
        chim=0.74,
        sign=("bua", 0.36),
        extra=(do_lua(0.40), do_xo(0.60)),
    ),
)
them(
    "xuong_moc",
    dict(w=120, roof="nau", wall="go", door=("hai", 0.42), wins=(0.18, 0.66), sign=("riu", 0.42), extra=(do_go(0.74),)),
)
them(
    "trai_ga",
    dict(
        w=108,
        straw=True,
        hr=32,
        wall="vang",
        door=("mot", 0.34),
        wins=(0.62, 0.82),
        wink="hoa",
        winc="#e08a3c",
        sign=("trung", 0.34),
    ),
)
them(
    "trai_bo",
    dict(
        w=116,
        roof="nau",
        wall="gach",
        door=("hai", 0.5),
        wins=(0.2, 0.8),
        wink="chop",
        winc="#f0dcb0",
        sign=("sua_bo", 0.5),
        extra=(do_xo(0.30),),
    ),
)
them(
    "quan_ba_noi",
    dict(
        w=144,
        roof="do",
        wall="vang",
        door=("rem", 0.5),
        doorc="#e0463c",
        wins=(0.17, 0.32, 0.70, 0.85),
        wink="song",
        lant=(0.40, 0.60, 0.06, 0.94),
        sign=("ca_kho", 0.5),
        chim=0.80,
        extra=(do_chum(0.22, 1),),
    ),
)
them(
    "nha_truong_lang",
    dict(
        w=120,
        roof="nau",
        wall="trang",
        door=("hai", 0.5),
        wins=(0.2, 0.8),
        wink="hoa",
        winc="#8a5a3c",
        lant=(0.35, 0.65),
    ),
)
them(
    "thu_vien",
    dict(
        w=128,
        roof="xanh",
        wall="gach",
        door=("hai", 0.5),
        wins=(0.15, 0.32, 0.68, 0.85),
        winc="#f0e4d0",
        sign=("sach", 0.5),
        hr=34,
    ),
)
them(
    "phong_kham",
    dict(
        w=112,
        roof="ngoc",
        wall="trang",
        door=("hai", 0.5),
        wins=(0.2, 0.8),
        winc="#4cb8a8",
        sign=("ngai_cuu", 0.5),
        extra=(do_chau(0.07), do_chau(0.84)),
    ),
)
them(
    "nha_chai",
    dict(
        w=100,
        roof="xanh",
        wall="go",
        door=("mot", 0.5),
        wins=(0.24, 0.76),
        wink="tron",
        sign=("ca_chep", 0.5),
        extra=(do_xo(0.80, "#f0b43c"),),
    ),
)
them("nha_luoi", dict(w=96, straw=True, hr=32, wall="tre", door=("mot", 0.34), wins=(), extra=(do_luoi(0.56, 32),)))
them(
    "nha_det",
    dict(
        w=116, roof="tim", wall="hong", door=("hai", 0.36), wins=(0.14,), sign=("len_cuu", 0.36), extra=(do_vai(0.62),)
    ),
)
them(
    "nha_mo",
    dict(w=92, roof="den", wall="da", door=("mot", 0.42), wins=(0.74,), wink="song", chim=0.68, extra=(do_go(0.08),)),
)
them(
    "buu_tram",
    dict(
        w=92,
        roof="luc",
        wall="vang",
        door=("mot", 0.5),
        wins=(0.22, 0.78),
        winc="#58ac64",
        sign=("thu", 0.5),
        awn=(0.32, 0.36, "#58ac64"),
    ),
)
them(
    "lo_gom",
    dict(
        w=112,
        roof="nau",
        wall="gach",
        door=("hai", 0.36),
        wins=(0.70,),
        wink="song",
        chim=0.80,
        sign=("chum", 0.36),
        extra=(do_chum(0.56, 3),),
    ),
)
them(
    "nha_ong",
    dict(
        w=96,
        roof="vang",
        wall="vang",
        door=("vom", 0.5),
        doorc="#d8942c",
        wins=(0.22, 0.78),
        wink="tron",
        sign=("mat_ong", 0.5),
        extra=(do_ong(0.84),),
    ),
)
them(
    "vuon_qua",
    dict(
        w=108,
        roof="hong",
        wall="luc",
        door=("mot", 0.5),
        wins=(0.22, 0.78),
        wink="hoa",
        winc="#ee88a4",
        sign=("cam", 0.5),
    ),
)
them(
    "nha_rung",
    dict(
        w=100,
        roof="luc",
        wall="go",
        door=("mot", 0.5),
        doorc="#8a5a34",
        wins=(0.24, 0.76),
        wink="song",
        chim=0.18,
        extra=(do_go(0.70),),
    ),
)
them(
    "nha_roi",
    dict(
        w=104,
        roof="do",
        wall="vang",
        door=("rem", 0.5),
        doorc="#4f8ed0",
        wins=(0.2, 0.8),
        wink="tron",
        lant=(0.36, 0.64),
        sign=("roi", 0.5),
    ),
)
them("nha_canh", dict(w=88, roof="xanh", wall="trang", door=("mot", 0.36), wins=(0.72,), winc="#4f8ed0", lant=(0.54,)))
them(
    "tiem_toc",
    dict(
        w=92,
        roof="hong",
        wall="xanh",
        door=("mot", 0.34),
        wins=(0.70,),
        winc="#ee88a4",
        awn=(0.52, 0.36, "#ee4e40"),
        sign=("keo", 0.34),
    ),
)
them("nha_ba_voi", dict(w=84, straw=True, hr=32, wall="tre", door=("mot", 0.5), wins=(0.2, 0.8), wink="song"))
them(
    "nha_que",
    dict(
        w=92,
        roof="tim",
        wall="tim",
        door=("rem", 0.5),
        doorc="#5a3a78",
        wins=(0.22, 0.78),
        wink="tron",
        lant=(0.10, 0.90),
        sign=("cau_xem", 0.5),
    ),
)


def nha_hao():
    """Two storeys: the richest house of the village."""
    w, h = 168, 132
    b = Be(w, h)
    tuong(b, "trang", 24, 34, w - 48, 30, False)
    for x in (0.24, 0.38, 0.5, 0.62, 0.76):
        so(b, "chop", int(w * x) - 7, 41, 15, 13, "#4cb8a8")
    b.B(20, 60, w - 40, 5, "#c98348")
    [b.B(x, 52, 3, 9, "#f6efe4", "#8a7a88") for x in range(24, w - 24, 7)]
    b.B(20, 50, w - 40, 3, "#f6efe4", "#8a7a88")
    mai_ngoi(b, "ngoc", 14, w - 14, 9, 36)
    wy = 88
    tuong(b, "trang", 8, wy, w - 16, 36)
    for x in (8, 48, 114, w - 14):
        b.B(x, wy, 6, 36, "#f6efe4", "#8a7a88")
        b.R(x + 1, wy + 1, 1, 34, "#ffffff")
    cua(b, "hai", w // 2 - 13, wy + 8, 26, 28, "#b8503c")
    for x in (0.18, 0.82):
        so(b, "hoa", int(w * x) - 7, wy + 10, 15, 13, "#4cb8a8")
    b.B(4, wy + 34, w - 8, 6, "#ddd3cf", "#6d5c6a")
    b.R(5, wy + 35, w - 10, 1, "#fbf5ee")
    b.B(w // 2 - 20, wy + 37, 40, 7, "#ddd3cf", "#6d5c6a")
    b.R(w // 2 - 19, wy + 38, 38, 1, "#fbf5ee")
    mai_ngoi(b, "ngoc", 0, w, 67, 91)
    den_long(b, w // 2 - 26, wy + 6)
    den_long(b, w // 2 + 19, wy + 6)
    return b.a, w // 2


NHA["nha_hao"] = (*nha_hao(), (4, 92))
NHA["nha_minh"] = (nha(), 62, (4, 39))
NHA["chuong_ga"] = (chuong_ga(), 38, (0, 30))


def dinh_lang():
    """The communal house: five open bays under one great sweeping roof."""
    w, h = 208, 124
    b = Be(w, h)
    wy = 62
    b.R(16, wy, w - 32, 44, "#6b3a30")
    b.R(16, wy, w - 32, 5, "#40283c")
    for i in range(5):
        x = 22 + i * 34
        if i == 2:
            b.B(x, wy + 6, 28, 40, "#40283c", "#5c2433")
            b.R(x + 2, wy + 16, 24, 26, "#8f2f38")
            b.B(x + 7, wy + 20, 14, 12, "#ffd24d", "#8a5a1c")
            b.R(x + 10, wy + 23, 8, 6, "#ee4e40")
            b.R(x + 5, wy + 34, 18, 8, "#c98348")
            [b.R(x + 8 + k * 5, wy + 30, 1, 4, "#ffb050") for k in range(3)]
        else:
            b.B(x, wy + 8, 28, 34, "#b8603c", "#5c2433")
            [b.B(x + 1 + k * 9, wy + 9, 8, 32, "#d08a4e", "#8a5033") for k in range(3)]
            [b.R(x + 3 + k * 9, wy + 12, 4, 9, "#ffe9a8") for k in range(3)]
    for i in range(6):
        x = 15 + i * 34
        b.B(x, wy, 8, 46, "#c8463c", "#5c2433")
        b.R(x + 1, wy + 1, 2, 44, "#f0806c")
        b.B(x - 1, wy + 42, 10, 5, "#c9bfc0", "#6d5c6a")
    b.B(8, wy + 46, w - 16, 6, "#ddd3cf", "#6d5c6a")
    b.R(9, wy + 47, w - 18, 1, "#fbf5ee")
    b.B(4, wy + 51, w - 8, 7, "#c9bfc0", "#6d5c6a")
    b.B(w // 2 - 24, wy + 50, 48, 12, "#ddd3cf", "#6d5c6a")
    b.R(w // 2 - 23, wy + 51, 46, 1, "#fbf5ee")
    b.R(w // 2 - 23, wy + 56, 46, 1, "#b3a6ac")
    hi, ba, sh_, dp = ROOF["do"]
    yy, xx = np.mgrid[0:h, 0:w]
    cx = w / 2
    y0, y1 = 14, 64
    t = np.clip((yy - y0) / (y1 - y0), 0, 1)
    hw = 66 + 38 * t**1.7
    lift = 7 * np.clip((np.abs(xx - cx) - 70) / 34, 0, 1) ** 2
    m = (np.abs(xx - cx + 0.5) <= hw) & (yy >= y0) & (yy < y1 - lift)
    row, fy = (yy - y0) // 5, (yy - y0) % 5
    fx = (xx + row * 4) % 8
    for c, q in (
        (ba, m),
        (hi, m & (fy == 0) & (fx > 0) & (fx < 6)),
        (hi, m & (fx == 1) & (fy < 3)),
        (sh_, m & (fx == 7) & (fy < 4)),
        (dp, m & (fy == 4)),
        (sh_, m & (fy == 4) & ((fx < 1) | (fx > 6))),
    ):
        b.put(q, c)
    low = m & ~np.vstack([m[4:], np.zeros((4, w), bool)])
    b.put(low, "#c98348")
    b.put(m & ~np.vstack([m[1:], np.zeros((1, w), bool)]), "#8a5033")
    b.put(nb(m) & ~m, INK1)
    b.B(34, 8, w - 68, 10, ba)
    b.R(35, 9, w - 70, 3, hi)
    b.R(35, 14, w - 70, 3, dp)
    [b.R(x, 9, 1, 8, dp) for x in range(42, w - 38, 8)]
    for s in (0, 1):  # curled dragons' tails and the sun between them
        q = spr(
            "....###...\n..##iir#..\n.#iirrr#..\n#irr##rr#.\n#ir#..#rr#\n#irr#.#rr#\n.#irr##rr#\n..#irrrr#.\n...#rrrRR#\n....#rRRR#",
            {"#": INK1, "i": hi, "r": ba, "R": dp},
        )
        b.dan(flip(q) if not s else q, 28 if not s else w - 38, 1)
    b.dan(
        spr(
            "...####...\n.##yyyy##.\n.#yYYYYj#.\n#yYYYYYYj#\n#yYYYYYYj#\n.#YYYYYj#.\n.##jjjj##.\n...####...",
            {"#": "#8a5a1c", "y": "#fff2a8", "Y": "#ffd24d", "j": "#d8942c"},
        ),
        w // 2 - 5,
        1,
    )
    for s, x in ((0, 2), (1, w - 14)):
        q = spr(
            "###.........\n#ir##.......\n.#iir###....\n..#irrrr###.\n...##rrRRRR#\n.....#######",
            {"#": INK1, "i": hi, "r": ba, "R": dp},
        )
        b.dan(flip(q) if s else q, x - 1 if not s else x + 2, 48)
    den_long(b, 50, wy + 4)
    den_long(b, w - 57, wy + 4)
    den_long(b, 84, wy + 4)
    den_long(b, w - 91, wy + 4)
    return b.a, w // 2


NHA["dinh_lang"] = (*dinh_lang(), (6, 58))


def den():
    """Small shrine with two stacked roofs."""
    w, h = 112, 112
    b = Be(w, h)
    b.B(30, 26, w - 60, 14, "#c8463c")
    [b.R(x, 28, 4, 9, "#ffe9a8") for x in range(35, w - 34, 8)]
    mai_ngoi(b, "cam", 20, w - 20, 9, 27)
    wy = 58
    tuong(b, "hong", 12, wy, w - 24, 38)
    for x in (12, 34, w - 42, w - 20):
        b.B(x, wy, 8, 38, "#c8463c")
        b.R(x + 1, wy + 1, 2, 36, "#f0806c")
    cua(b, "vom", w // 2 - 11, wy + 6, 22, 32, "#8f2f38")
    so(b, "tron", 21, wy + 10, 14, 14)
    so(b, "tron", w - 35, wy + 10, 14, 14)
    b.B(6, wy + 36, w - 12, 6, "#ddd3cf", "#6d5c6a")
    b.B(w // 2 - 18, wy + 40, 36, 11, "#ddd3cf", "#6d5c6a")
    b.R(w // 2 - 17, wy + 41, 34, 1, "#fbf5ee")
    b.R(w // 2 - 17, wy + 46, 34, 1, "#b3a6ac")
    mai_ngoi(b, "cam", 0, w, 40, 62)
    return b.a, w // 2


NHA["den_lang"] = (*den(), (4, 62))


def thuy_dinh():
    """Water-puppet stage: a pavilion standing in the pond, bamboo blind down to the water."""
    w, h = 128, 100
    b = Be(w, h)
    b.R(18, 42, w - 36, 40, "#8f2f38")
    for i in range(18, w - 18, 4):
        b.R(i, 54, 3, 26, "#e0b85c")
        b.R(i, 54, 1, 26, "#f8dc90")
    for j in (60, 67, 74):
        b.R(18, j, w - 36, 1, "#a07a34")
    b.R(18, 44, w - 36, 9, "#ee4e40")
    [b.dan(spr("#...#\n.#.#.\n..#..", {"#": "#ffd24d"}), i, 47) for i in range(24, w - 24, 10)]
    for x in (14, 44, w - 51, w - 21):
        b.B(x, 40, 7, 48, "#c8463c")
        b.R(x + 1, 41, 2, 46, "#f0806c")
    mai_ngoi(b, "do", 0, w, 21, 45)
    b.B(36, 10, w - 72, 8, "#ffe9a8")
    mai_ngoi(b, "do", 26, w - 26, 7, 14, flat=True) if False else None
    b.dan(VAT["roi"], w // 2 - 8, 0)
    return b.a, None


NHA["thuy_dinh"] = (*thuy_dinh(), (14, 45))


def cong_lang():
    """Village gate: two brick pillars and a small tiled roof across the road."""
    w, h = 128, 104
    b = Be(w, h)
    for x in (4, w - 34):
        tuong(b, "gach", x, 34, 30, 66)
        b.B(x - 2, 92, 34, 9, "#c9bfc0", "#6d5c6a")
        b.B(x + 4, 46, 22, 34, "#fff2d0", "#8a5033")
        [b.R(x + 12, y, 6, 4, "#c8463c") for y in range(51, 76, 7)]
    b.B(30, 40, w - 60, 14, "#c8463c")
    b.R(31, 41, w - 62, 2, "#f0806c")
    b.B(w // 2 - 24, 42, 48, 10, "#ffe9a8", "#8a5a1c")
    [b.R(w // 2 - 19 + i * 8, 45, 5, 4, "#8f2f38") for i in range(5)]
    mai_ngoi(b, "do", 0, w, 13, 38)
    den_long(b, 40, 57)
    den_long(b, w - 47, 57)
    return b.a, None


NHA["cong_lang"] = (*cong_lang(), (6, 38))


def cua_mo(w=84, h=70):
    """Mouth of a mine: timber frame in a dark opening, lantern above."""
    b = Be(w, h)
    yy, xx = np.mgrid[0:h, 0:w]
    m = ((xx - w / 2) / (w / 2 - 1)) ** 2 + ((yy - h) / (h - 3)) ** 2 < 1
    r = rng(4)
    b.put(m, "#8a8698")
    for _ in range(90):
        x, y = int(r.integers(2, w - 10)), int(r.integers(4, h - 3))
        n = int(r.integers(4, 10))
        q = m & (xx >= x) & (xx < x + n) & (yy >= y) & (yy < y + 3)
        b.put(q, ("#a4a0b2", "#6e6a80", "#b8b4c4")[int(r.integers(3))])
    b.put(nb(m) & ~m, "#4e4a60")
    x = w // 2 - 19
    b.R(x, 24, 38, h - 24, "#241a2c")
    b.B(x - 4, 20, 6, h - 20, "#a8683e", "#5a352c")
    b.B(x + 36, 20, 6, h - 20, "#a8683e", "#5a352c")
    b.B(x - 8, 15, 54, 8, "#c98348", "#5a352c")
    b.R(x - 7, 16, 52, 1, "#eeb478")
    for i in range(3):
        b.R(x + 4 + i * 3, h - 12 + i * 4, 30 - i * 6 if False else 30, 1, "#6a5a78")
    b.R(x + 12, h - 8, 2, 8, "#8a8698")
    b.R(x + 24, h - 8, 2, 8, "#8a8698")
    [b.R(x + 9, y, 20, 2, "#7a5040") for y in (h - 7, h - 3)]
    b.B(w // 2 - 4, 25, 8, 9, "#ffe07a", "#8a5a1c")
    return b.a, w // 2


NHA["cua_mo"] = (*cua_mo(), (0, 16))


def cay_da(w=150, h=138, seed=3):
    """The old banyan: broad crown, several trunks, hanging roots."""
    a = np.zeros((h, w, 4), np.uint8)
    cx = w // 2
    ink = "#4e2c2c"
    r = rng(seed)
    yy, xx = np.mgrid[0:h, 0:w].astype(float)
    t = np.clip((yy - h * 0.5) / (h * 0.5), 0, 1)
    m = np.zeros((h, w), bool)
    for dx, q, s in ((0, 11, 1), (-17, 6, -0.5), (16, 7, 0.6), (-31, 3, -0.3), (32, 3.4, 0.3)):
        m |= (
            (np.abs(xx - cx - dx - s * 8 * np.sin(t * 2.2)) < q * (1 + 0.9 * np.clip(t - 0.72, 0, 1) * 2.4))
            & (yy > h * 0.45)
            & (yy < h - 3 - abs(dx) * 0.10)
        )
    put(a, m, "#a8784e")
    put(a, m & (((xx + 3 * np.sin(yy / 7)).astype(int)) % 7 == 0), "#7a5038")
    put(a, m & (((xx + 3 * np.sin(yy / 7)).astype(int)) % 7 == 2), "#caa070")
    put(a, nb(m) & ~m, ink)
    for _ in range(26):
        x = int(r.integers(12, w - 12))
        y = int(h * 0.50)
        n = int(r.integers(8, 30))
        a[y : y + n, x] = (*C("#8a6a48"), 255)
    P_ = [
        (dx * 0.80, dy + 0.12, 0.20)
        for dx, dy in (
            (0, 0.22),
            (-0.3, 0.26),
            (0.3, 0.26),
            (-0.55, 0.36),
            (0.55, 0.36),
            (-0.76, 0.52),
            (0.76, 0.52),
            (-0.15, 0.42),
            (0.18, 0.44),
            (-0.45, 0.56),
            (0.45, 0.56),
            (-0.68, 0.70),
            (0.68, 0.70),
            (0, 0.62),
            (-0.25, 0.74),
            (0.26, 0.74),
        )
    ]
    c = cay("dam", seed, w, int(h * 0.84), [(x, y, 0.27) for x, y, _ in P_], False)
    z = c[..., 3] > 0
    a[: c.shape[0]][z] = c[z]
    return a, None


NHA["cay_da"] = (*cay_da(), None)
if __name__ == "__main__":
    p = Pix("#9cdc66", w=880, h=720)
    x = y = 6
    hh = 0
    for n, (a, cx, sn) in NHA.items():
        if x + a.shape[1] > 874:
            x = 6
            y += hh + 6
            hh = 0
        p.blit(a, x, y)
        x += a.shape[1] + 6
        hh = max(hh, a.shape[0])
    p.out("/tmp/nha.png", 2)
    print(y + hh)
    p = Pix("#eef4fc", w=880, h=560)
    x = y = 6
    hh = 0
    for n in ("tap_hoa", "nha_minh", "dinh_lang", "den_lang", "nha_hao", "trai_ga", "thu_vien"):
        a, cx, sn = NHA[n]
        a = tuyet_mai(a, *sn) if sn else a
        p.blit(a, x, y)
        x += a.shape[1] + 6
        if x > 700:
            x = 6
            y += 140
    p.out("/tmp/nha_t.png", 2)
