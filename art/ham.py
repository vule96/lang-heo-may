"""The inside of the mines: rock walls, ground, boulders with ore in them, ladder, rope, lift, chests, bats. One set per kind of rock."""

from vat import *

# ceiling, its edge, wall light / middle / dark, ground, ground light, ground dark, turned earth, its dark
LOOK = {
    "dat": ("#2a1c24", "#5c4038", "#b8845c", "#94644a", "#6c4638", "#c89868", "#d8ac7c", "#a87c54", "#84583c", "#643e2c"),
    "da": ("#1c2030", "#444c64", "#a4acc0", "#7c849c", "#565e78", "#a8a8b4", "#bcbcc8", "#888898", "#6c6878", "#524e60"),
    "tim": ("#1e1630", "#4c3868", "#a888c8", "#7c5ca0", "#573e78", "#a08cb8", "#b8a4cc", "#80709c", "#64507c", "#4a3a60"),
    "xanh": ("#0f2430", "#285868", "#74b8b4", "#4c9094", "#306870", "#84b0a8", "#9cc8bc", "#64908c", "#4a7470", "#345854"),
    "bang": ("#18304c", "#3c6c98", "#d8f0fc", "#a4d0ec", "#74a4d0", "#c8e4f4", "#e4f6ff", "#a4c8e4", "#8cacd0", "#6c8cb8"),
    "den": ("#14121c", "#34304c", "#686484", "#4c4864", "#343048", "#7c788c", "#90909c", "#605c74", "#4a465c", "#383448"),
    "lua": ("#240c14", "#64242c", "#c86c50", "#983c3c", "#682830", "#8c544c", "#a4685c", "#6c3c3c", "#542c30", "#3e2024"),
    "sao": ("#0c0c28", "#2c2c6c", "#7478d8", "#4c4ca4", "#343478", "#5c5c9c", "#7070b4", "#444484", "#38386c", "#2a2a54"),
}
HAM = {}


def rgb(h):
    return (*C(h), 255)


def nen(n):
    """Everything that is painted once per look."""
    top, rim, w1, w2, w3, g, g1, g2, d1, d2 = [rgb(h) for h in LOOK[n]]
    r = np.random.default_rng(sum(map(ord, n)))
    for v in range(4):  # ground, four ways
        a = np.zeros((16, 16, 4), np.uint8)
        a[:] = g
        for _ in range(3 + v * 2):
            x, y, w = r.integers(0, 13), r.integers(0, 15), r.integers(2, 5)
            a[y, x : x + w] = g1 if r.random() < 0.5 else g2
        if v == 3:
            x, y = r.integers(3, 10), r.integers(3, 10)
            a[y : y + 2, x : x + 4] = g2
            a[y, x + 1 : x + 3] = g1
        HAM[f"{n}.nen{v}"] = a
    a = np.zeros((16, 16, 4), np.uint8)  # turned earth
    a[:] = g
    a[2:14, 1:15] = d2
    a[3:13, 2:14] = d1
    for y in range(4, 13, 3):
        a[y, 2:14] = d2
    HAM[f"{n}.dao"] = a
    # the face of the wall: a strip three tiles long that closes on itself, cut from lumps of rock
    W, H = 48, 24
    pt = np.stack([r.uniform(0, W, 17), r.uniform(1, H, 17)], 1)
    yy, xx = np.mgrid[0:H, 0:W].astype(float)
    dx = np.abs(xx[..., None] - pt[:, 0])
    d = np.minimum(dx, W - dx) ** 2 + ((yy[..., None] - pt[:, 1]) * 1.25) ** 2
    who = d.argmin(-1)
    face = np.zeros((H, W, 4), np.uint8)
    face[:] = w2
    up, left = np.roll(who, 1, 0), np.roll(who, 1, 1)
    face[(who != up)] = w1
    face[(who != np.roll(who, -1, 0)) | (who != np.roll(who, -1, 1))] = w3
    face[(who != left) & (who == np.roll(who, -1, 0))] = w1
    face[0:2], face[2:4], face[21:23], face[23] = rim, w1, w3, rgb("#1c1424")
    for v in range(3):
        HAM[f"{n}.vach{v}"] = face[:, v * 16 : v * 16 + 16].copy()
    a = np.zeros((16, 16, 4), np.uint8)  # ceiling
    a[:] = top
    for _ in range(3):
        x, y = r.integers(1, 12), r.integers(1, 14)
        a[y, x : x + 3] = tuple(int(c * 0.5 + d * 0.5) for c, d in zip(top, rim))
    HAM[f"{n}.tran"] = a
    e = np.zeros((1, 1, 4), np.uint8)
    e[:] = rim
    HAM[f"{n}.vien"] = np.repeat(np.repeat(e, 16, 0), 16, 1)
    k = dict(PAL, a=LOOK[n][2], b=LOOK[n][3], c=LOOK[n][4], g=LOOK[n][5], d=LOOK[n][7])
    # rocks: loose, hard with bands, great
    HAM[f"{n}.da1"] = spr(
        """
................
.....#####......
...##aaabb###...
..#aaaabbbbbc#..
.#aaabbbbbbbbc#.
.#aabbbbcbbbbcc#
#aabbbbbbbbbbbc#
#abbbcbbbbbbbbc#
#bbbbbbbbbcbbcc#
.#bbbbbbbbbbccc#
.#ccbbbbbbccccc#
..#cccccccccc##.
...##########...
""",
        k,
    )
    HAM[f"{n}.da2"] = spr(
        """
....########....
..##aaaaabbb##..
.#aaaaabbbbbbc#.
#aaaa######bbcc#
#aab#aabbbb#bbc#
#aab#abbbbc#bbc#
#abb#bbbbcc#bcc#
#ab##bbbbcc##bc#
#abbb#bccc#bbcc#
#bbbbb####bbbbc#
#bbbcbbbbbbcbcc#
#bbbbbbbbbbbccc#
#cbbbbbcbbbcccc#
.#ccccccccccccc#
..############..
""",
        k,
    )
    HAM[f"{n}.da3"] = spr(
        """
.......#######......
.....##aaaabbb##....
....#aaaaabbbbbc##..
...#aaaabbbbbbbbcc#.
..#aaaabb#bbbbbbbcc#
.#aaaabb#cbbbbb##bc#
.#aaabbb#bbbbb#bbcc#
#aaabbbbb#bbbbbbbbc#
#aabbbbbbb##bbbbbbc#
#aabb#bbbbbb#bbbbcc#
#abbb#bbbbbbbbb#bcc#
#abbbb#bbbbbbb#bbcc#
#bbbbbb#bbbbb#bbccc#
#bbbbbbbbbbbbbbbccc#
#cbbbbbb#bbbbbbcccc#
.#ccbbbb#bbbccccccc#
..##ccccccccccccc##.
....#############...
""",
        k,
    )


for n_ in LOOK:
    nen(n_)

# what glitters in a rock
ORE = dict(
    than_da=("#8c84a0", "#2c2438"),
    quang_dong=("#ffc08c", "#d8743c"),
    quang_bac=("#ffffff", "#a8c0dc"),
    quang_vang=("#fff8b8", "#f4b83c"),
    huyen_thiet=("#a8d8ff", "#3c68d8"),
    thach_anh=("#ffffff", "#c8b0f0"),
    ma_nao=("#ffd0b0", "#c84c3c"),
    ho_phach=("#ffd8a0", "#e08428"),
    hoang_ngoc=("#fff8c8", "#ffcc3c"),
    ngoc_bich=("#d8ffdc", "#3cb070"),
    lam_ngoc=("#c8e4ff", "#3c7cf0"),
    hong_ngoc=("#ffc8d0", "#f03c60"),
    luc_bao=("#c8fff4", "#14c49c"),
    mat_meo=("#fffbd0", "#b89424"),
    da_trang=("#ffffff", "#a8c0f8"),
    kim_cuong=("#ffffff", "#7cd8ff"),
    kim_cuong_hong=("#ffffff", "#ff8cc0"),
    da_sao=("#ffffff", "#ffe46c"),
)
for n_, (a_, b_) in ORE.items():
    HAM["q." + n_] = spr(
        """
..#.....
.#a#.##.
#abb#ab#
.#b#.##.
..#.....
.....##.
.##.#ab#
#ab##bb#
.##..##.
""",
        dict(PAL, a=a_, b=b_),
    )
HAM["thang"] = spr(
    """
################
#vvvvvvvvvvvvvv#
#v#a#vvvvvv#a#v#
#v#a########b#v#
#v#aabbbbbbbb#v#
#v#a########b#v#
#v#b#vvvvvv#b#v#
#v#b########c#v#
#v#bbbbbbccc#v##
#v#b########c#v#
#v#c#vvvvvv#c#v#
#v#c########c#v#
#v#cccccccccc#v#
#v############v#
#vvvvvvvvvvvvvv#
################
""",
    dict(PAL, v="#140e1c"),
)
HAM["day"] = spr(
    "\n".join([".#ab#.", "#ab#..", "#ba#..", ".#ab#.", "..#ab#", "..#ba#"] * 5 + [".#ab#.", "#abba#", "#a##b#", "#b##a#", ".#ab#."]),
    dict(PAL, a="#f4dca8", b="#c89c5c"),
)
HAM["nut"] = spr(
    """
................
......#.........
.......#...#....
..#....##.#.....
...#.##..#......
....#....#..##..
.....#...###....
..###.#.#...#...
......##.....#..
.....#..#.......
....#....##.....
..##.......#....
...#............
................
""",
    {"#": "#3c2830"},
)
HAM["ruong0"] = spr(
    """
...############...
..#aabbbbbbbbbc#..
.#aabbbbbbbbbbcc#.
#YYYYYYYYYYYYYYYj#
#aabbbbbbbbbbbbcc#
#abbbbb####bbbbcc#
###yYYY#yj#YYYj###
#abbbbb#Yj#bbbbcc#
#abbbbb####bbbbcc#
#bbbbbbbbbbbbbccc#
#bbccbbbbbbccbccc#
#YYYYYYYYYYYYYYYj#
#cccccccccccccccc#
.################.
""",
    dict(PAL, a="#e8a468", b="#b8703c", c="#7c4830"),
)
HAM["ruong1"] = spr(
    """
...############...
..#cbbbbbbbbbbc#..
.#cbbbbbbbbbbbbc#.
.#YYYYYYYYYYYYYj#.
.#cccccccccccccc#.
.#vvvvvvvvvvvvvv#.
#yvvvvvvvvvvvvvvj#
###yYYYYYYYYYYYj##
#aabbbbbbbbbbbbcc#
#abbbbb####bbbbcc#
#bbbbbb#Yj#bbbccc#
#YYYYYY####YYYYYj#
#cccccccccccccccc#
.################.
""",
    dict(PAL, a="#e8a468", b="#b8703c", c="#7c4830", v="#2c1c28"),
)
HAM["thang_may"] = spr(
    """
.....#nn#nn#.....
.....#nn#nn#.....
.###############.
#YYYYYYYYYYYYYYj#
#################
.#ab#vvvvvvv#bc#.
.#ab#vuvvvuv#bc#.
.#ab#vvvvvvv#bc#.
.#ab#vvvvvvv#bc#.
.#ab#vvuvuvv#bc#.
.#ab#vvvvvvv#bc#.
.#ab#vvvvvvv#bc#.
.#ab#uvvvvvu#bc#.
.#ab#vvvvvvv#bc#.
.#ab#vvvvvvv#bc#.
.#ab#vvuvuvv#bc#.
.#ab#vvvvvvv#bc#.
.#ab#########bc#.
.#abbbbbbbbbbbc#.
#################
#mnnnnnnnnnnnnno#
#################
""",
    dict(PAL, v="#3c3450", u="#fbce50"),
)
BAT = """
#...#.......#...#
##.##.#...#.##.##
#b##b##.#.##b##b#
#bbbbb#b#b#bbbbb#
.#bbbbabbbabbbb#.
..#bcbawbwabcb#..
...##cbbbbbc##...
.....#cbbbc#.....
......#w#w#......
.......#.#.......
|
................#
......#...#......
...####.#.####...
..#bbb#b#b#bbb#..
.#bbbbabbbabbbb#.
#bbbcbawbwabcbbb#
#bb##cbbbbbc##bb#
#b#..#cbbbc#..#b#
##....#w#w#....##
#......#.#......#
"""
for n_, (a_, b_, c_) in dict(doi=("#ff8c6c", "#6c5488", "#48345c"), doi_bang=("#fff2a8", "#7cb0dc", "#4c78ac"), doi_lua=("#fff2a8", "#d85c44", "#8c2c38")).items():
    for i_, s_ in enumerate(BAT.strip("\n").split("|\n")):
        HAM[f"{n_}.{i_}"] = spr(s_.strip("\n"), dict(PAL, a=a_, b=b_, c=c_, w="#ffffff"))
