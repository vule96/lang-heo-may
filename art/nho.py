"""The little folk of the rice field, 14x18 on the same canvas as everybody else: a mushroom for a hat and not much under it."""

from mat import SKIN, HAIR, tone, C, mix, np

FW, FH = 30, 42


def ramp3(c):
    return tone(c, 0.32), c, tone(c, -0.26)


def key(p):
    c, c2 = p.get("c", "#7fd084"), p.get("c2", "#ffd870")
    a = p.get("ao")
    sk, h = SKIN[p.get("skin", "sang")], HAIR[p.get("hair", "den")]
    t = p.get("quan") or dict(ba_ba="#4a4458", yem="#5a3a4a", the="#fff4e8").get(a, "#6a5a7a")
    if a == "yem_jean":
        t, c, c2 = c, c2, c
    hc, sh = ramp3(p["hat_args"][0]), "#8a5236"
    o = {str(i + 1): v for i, v in enumerate((tone(c, 0.28), c, tone(c, -0.24), c2, tone(c2, -0.22), t, tone(t, -0.24), sh, tone(sh, -0.28)))}
    o.update(zip("sSz", sk))
    o.update(zip("hHk", h))
    o.update(zip("abc", hc))
    o.update({"#": "#40283c", "e": "#2f1c30", "t": mix(sk[0], "#f47a80", 0.5), "m": "#c84a50", "q": "#4a3a58", "w": p["hat_args"][1]})
    return o


NHO = dict(  # the little folk, 14 x 18: from the front, from behind, from the side
    xuong="""
....######....
..##aaabbb##..
.#aawwabbbbc#.
#aaawwabbwwbc#
#aabbbbbbwwbc#
#abwwbbbbbbcc#
.############.
...#ssssss#...
...#sesses#...
...#sesses#...
...#tsssst#...
....#smms#....
...#112223#...
..#s122223s#..
...#122223#...
...#66##77#...
...#88##89#...
....##..##....""",
    len="""
....######....
..##aaabbb##..
.#aabbbwwbbc#.
#aabwwbwwbbbc#
#aabwwbbbbwwc#
#abbbbbbbbwwc#
.############.
...#HHHHHH#...
...#HHHHHk#...
...#HHHHHk#...
...#sHHHks#...
....#ssss#....
...#112223#...
..#s122223s#..
...#122223#...
...#66##77#...
...#88##89#...
....##..##....""",
    trai="""
....######....
..##aaabbb##..
.#aawwabbbbc#.
#aaawwabbwwbc#
#aabbbbbbwwbc#
#abwwbbbbbbcc#
.############.
...#sssHHH#...
...#esesHH#...
...#esesHk#...
..#stssssk#...
...#mssss#....
....#12223#...
....#1ss23#...
....#12223#...
....#6677#....
....#8889#....
.....####.....""",
)


def nho(p, d, f):
    """One of the little folk, on the same canvas as the big ones."""
    r = [list(l) for l in NHO[d].strip("\n").split("\n")]
    if p.get("rau") and d != "len":
        for y, x0, x1 in ((10, 4, 9), (11, 4, 9)) if d == "xuong" else ((10, 3, 7), (11, 4, 7)):
            for x in range(x0, x1 + 1):
                if r[y][x] in "st" or y == 11 and r[y][x] in "s":
                    r[y][x] = "H"
        if p["rau"] in ("dai", "quai") and d == "xuong":
            r[12][5:9] = "HHHH"
            r[13][6:8] = "HH" if p["rau"] == "dai" else r[13][6:8]
    if p.get("kinh") and d == "xuong":
        for x in (4, 6, 7, 9):
            r[8][x] = "q"
    if p.get("net") in ("ngu", "diu", "cuoi_lon") and d != "len":  # eyes shut: asleep, or laughing
        for x in range(14):
            if r[8][x] == "e":
                r[8][x] = "s"
    if p.get("sex") == "nu" and d == "xuong":  # hair on both sides of the face
        for y in (7, 8, 9):
            r[y][4], r[y][9] = ("H", "k") if r[y][4] != "e" else (r[y][4], r[y][9])
    im = np.zeros((FH, FW, 4), np.uint8)
    k = key(p)
    up = 1 if f else 0
    for y, l in enumerate(r):
        for x, c in enumerate(l):
            Y = y + FH - 19 - (up if y < 15 else 0)
            if f and y >= 15 and d != "trai":  # one foot off the ground
                left = x < 7
                if left == (f == 1):
                    Y -= 1
            X = x + 8 + (1 if f and d == "trai" and y >= 16 and (x > 6) == (f == 1) else 0)
            if c in k:
                im[Y, X, :3] = C(k[c])
                im[Y, X, 3] = 255
    return im
