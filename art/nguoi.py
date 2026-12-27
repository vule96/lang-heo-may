"""Walking sprites for everybody, 30x42, built from the same description as the portrait.
sheet(spec) -> dict[(direction, frame)] with directions xuong (down), len (up), trai (left); right is a mirror. Frames 0 stand, 1 and 2 steps.
"""

from mat import SKIN, HAIR, tone, C, mix, np, nb

FW, FH = 30, 42
OX, OY = 4, 9  # the 22x33 drawing grid sits here; tall people and hats use the room above


def g(s):
    return [list(l.ljust(22, ".")[:22]) for l in s.strip("\n").split("\n")]


# keys: 123 shirt light/base/shade, 45 second colour, 67 trousers, 89 shoes, sSz skin, # outline
F_TOP = g("""
.....##11222233##.....
....#112222222233#....
...#11#22222222#33#...
...#11#22222222#33#...
...#ss#22222222#sS#...
....###22222233###....
""")
F_TOP1 = g("""
.....##11222233##.....
....#112222222233#....
...#11#22222222#33#...
...#ss#22222222#33#...
....###22222222#33#...
......#22222233#sS#...
""")
F_LEG = g("""
......#66666677#......
......#66666677#......
......#666##677#......
......#666##677#......
......#888##889#......
.......###..###.......
""")
F_LEG1 = g("""
......#66666677#......
......#66666677#......
......#666##677#......
......#666#.#89#......
......#888#..##.......
.......###............
""")
S_TOP = g("""
......##112223##......
.....#1122222233#.....
.....#122#1122#33#....
.....#122#1122#33#....
.....#222#ssS##33#....
......#222####33#.....
""")
S_TOP1 = g("""
......##112223##......
.....#1122222233#.....
.....#1#1122#2233#....
....#ss#122#22233#....
.....###222222233#....
......#222222233#.....
""")
S_TOP2 = g("""
......##112223##......
.....#1122222233#.....
.....#122222#1122#....
.....#122222#2#ss#....
.....#1222222###......
......#222222233#.....
""")
S_LEG = g("""
......#66666677#......
......#66666677#......
.......#666677#.......
.......#666677#.......
......#888889#........
.......######.........
""")
S_LEG1 = g("""
......#66666677#......
.....#666666677#......
.....#666###677#......
....#666#..#677#......
...#888#....#889#.....
....###......###......
""")
F_ROBE = g("""
......#22222233#......
.....#1222222233#.....
.....#1222222233#.....
.....#1222222233#.....
......#888##889#......
.......###..###.......
""")
F_ROBE1 = g("""
......#22222233#......
.....#1222222233#.....
.....#1222222233#.....
.....#122222223##.....
......#888#####.......
.......###............
""")
S_ROBE = g("""
......#12222233#......
.....#1222222233#.....
.....#1222222233#.....
.....#1222222233#.....
......#888889##.......
.......######.........
""")
S_ROBE1 = g("""
......#12222233#......
.....#1222222233#.....
....#12222222233#.....
....#122222222233#....
...#888##.##.#889#....
....###......###......
""")
K_TOP = g("""
......##122223##......
.....#1#222222#3#.....
.....#s#222222#S#.....
......##222222##......
""")
K_TOP1 = g("""
......##122223##......
.....#1#222222#3#.....
.....#s#222222#3#.....
......##222222#S#.....
""")
K_LEG = g("""
.......#666677#.......
.......#66##77#.......
.......#88##89#.......
........##..##........
""")
K_LEG1 = g("""
.......#666677#.......
.......#66#.##........
.......#88#...........
........##............
""")
KS_TOP = g("""
.......##1223##.......
......#12#122#3#......
......#12#sS##3#......
.......#22##33#.......
""")
KS_TOP1 = g("""
.......##1223##.......
......#1#12#223#......
......#s#22#223#......
.......#222233#.......
""")
KS_LEG = g("""
.......#666677#.......
........#6677#........
.......#8889#.........
........####..........
""")
KS_LEG1 = g("""
.......#666677#.......
......#66##77#........
.....#88#..#89#.......
......##....##........
""")
# poses of the player: 3 arms up, 4 blow or push forwards
F_TOP3 = g("\n".join(["......#22222222#......"] * 5 + ["......#22222233#......"]))
F_TOP4 = g("""
.....##11222233##.....
....#112222222233#....
....#112222222233#....
....#11#ssss#2233#....
.....##.sSSs.###......
......#22222233#......
""")
S_TOP3 = g("\n".join(["......##112223##......"] + ["......#122222233#....."] * 5))
S_TOP4 = g("""
......##112223##......
...###1122222233#.....
..#ss112222222333#....
..#sS#122222233##.....
...##.#22222233#......
......#222222233#.....
""")
B_TOP4 = g("""
.....##11222233##.....
....#112222222233#....
....#112222222233#....
....#112222222233#....
.....##22222233##.....
......#22222233#......
""")
TAY = """
.##.
#ss#
#sS#
#12#
#12#
#122
.#22
..##"""
TAY_NGANG = """
.##...
#ss#..
#sS#..
.#12#.
.#122#
..#22#
...##."""
HEADW = {9: (7, 14), 10: (6, 15), 11: (5, 16), 19: (5, 16), 20: (6, 15), 21: (8, 13)}


def hm(y):
    return HEADW.get(y, (4, 17)) if 9 <= y <= 21 else None


class Grid:
    def __init__(s):
        s.p = {}

    def put(s, x, y, c):
        s.p[x, y] = c

    def row(s, y, a, b, c):
        [s.put(x, y, c) for x in range(a, b + 1)]

    def art(s, rows, y0, x0=0, only=None):
        for j, r in enumerate(rows):
            for i, c in enumerate(r):
                if c not in ". ":
                    s.put(x0 + i, y0 + j, c)


def art(gr, txt, y0, x0=0):
    gr.art([list(l) for l in txt.strip("\n").split("\n")], y0, x0)


# ------------------------------------------------------------------ hair
FRINGE = dict(
    ngang=[14] * 14,
    lech=[15, 14, 13, 13, 12, 12, 11, 11, 11, 12, 13, 14, 14, 15],
    giua=[16, 14, 13, 12, 12, 11, 10, 10, 11, 12, 12, 13, 14, 16],
    vuot=[13, 11, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 11, 13],
    re=[13, 12, 11, 10, 11, 12, 12, 12, 12, 12, 12, 12, 13, 14],
    ngo=[15] * 14,
    lua=[14, 13, 14, 12, 13, 14, 12, 13, 14, 12, 13, 13, 12, 14],
    nhon=[13, 14, 12, 13, 12, 14, 12, 13, 14, 12, 13, 12, 14, 13],
    dinh=[12, 11, 10, 10, 10, 10, 10, 10, 10, 10, 10, 10, 11, 12],
)
STY = dict(  # style: (front fringe, side length front, length behind, extras)
    dai=("lech", 24, 25),
    vai=("lech", 22, 23),
    nam_dai=("giua", 21, 22),
    bob=("ngang", 19, 20),
    ngo_nu=("ngo", 19, 20),
    tet1=("lech", 17, 19),
    tet2=("ngang", 17, 19),
    duoi=("lua", 16, 18),
    bui_cao=("vuot", 14, 18),
    bui_doi=("lech", 16, 18),
    bui_thap=("giua", 16, 18),
    tomboy=("lua", 16, 19),
    van=("giua", 15, 18),
    xoan_nu=("lech", 20, 22),
    ngan_nam=("lua", 14, 18),
    re=("re", 14, 18),
    vuot=("vuot", 13, 18),
    ngo=("ngo", 15, 18),
    lua=("lua", 14, 18),
    nhon=("nhon", 13, 17),
    xu=("ngang", 13, 17),
    dinh=("dinh", 11, 16),
    chom=("dinh", 9, 9),
    hoi=("dinh", 9, 9),
)
CAP = {7: (7, 14), 8: (5, 16), 9: (4, 17)}


def cap(y):
    return CAP.get(y, (3, 18))


def curly(s):
    return s in ("xu", "xoan_nu")


def shade(x, y, s, d):
    if y in (9, 10) and (x * 3 + y) % 5:
        return "h"
    return "k" if (x + (d == "trai")) % 4 == 0 and y > 11 else "H"


def hair_front(gr, s, d, m=None):
    fr, sl, bl = STY[s]
    f = FRINGE[m if m in FRINGE else fr]
    if s == "chom":
        if d == "len":
            [gr.row(y, *cap(y + 1), "C") for y in range(9, 12)]
        art(gr, ".#HH#.\n#HhHH#\n#HHHk#\n.#HH#.", 5, 8)
        return
    if s == "hoi":
        for y in range(12, 18 if d != "len" else 19):
            if d == "len" and y > 12:
                gr.row(y, 4, 17, "H" if y < 18 else "k")
            if d != "len":
                gr.row(y, 3, 4, "H")
            if d == "xuong":
                gr.row(y, 17, 18, "H")
            if d == "trai":
                gr.row(y, 13, 17, "H" if y < 17 else "k")
                gr.p.pop((3, y), None)
        if d == "trai":
            for y in range(12, 18):
                gr.put(4, y, "s")
                gr.p.pop((3, y), None)
        return
    if d == "xuong":
        for y in range(7, 26):
            a, b = cap(y)
            for x in range(a, b + 1):
                i = min(13, max(0, x - 4))
                lim = f[i] if 4 <= x <= 17 else sl
                if x in (4, 17):
                    lim = max(lim, sl - 1)
                if y <= lim:
                    gr.put(x, y, shade(x, y, s, d))
    elif d == "len":
        for y in range(7, bl + 1):
            a, b = cap(y) if y < 20 else (4, 17)
            for x in range(a, b + 1):
                if y == bl and (x % 3 == 0) and bl > 19:
                    continue
                gr.put(x, y, shade(x, y, s, d) if y < bl - 1 else "k")
    else:
        for y in range(7, bl + 1):
            a, b = cap(y) if y < 20 else (12, 18)
            for x in range(a, b + 1):
                back = x >= (13 if y > 13 else 12 if y > 12 else 10)
                lim = bl if back else (f[max(0, min(13, int((x - 3) * 1.5)))] - 1 if x > 3 else min(13, sl - 2))
                if y <= lim:
                    gr.put(x, y, shade(x, y, s, d))


def extras_behind(gr, s, d):
    fr, sl, bl = STY[s]
    if d == "xuong" and bl >= 20:
        for y in range(14, bl + 1):
            gr.row(y, 3 if bl > 21 else 3, 18, "k")
    if s == "duoi":
        if d == "trai":
            art(gr, ".##..\n#HH#.\n#HHH#\n#hHH#\n.#HH#\n.#HH#\n.#Hk#\n.#Hk#\n..#k#\n..##.", 10, 17)
        if d == "xuong":
            art(gr, ".##.\n#HH#\n#HH#\n#Hk#\n#Hk#\n.#k#\n..#.", 9, 17)


def extras_over(gr, s, d):
    if s == "bui_cao":
        art(gr, ".####.\n#hHHk#\n#HHkk#\n.####.", 4, 8 if d != "trai" else 9)
    if s == "bui_doi":
        if d == "trai":
            art(gr, ".###.\n#hHk#\n#HHk#\n.###.", 5, 12)
        else:
            art(gr, ".###.\n#hHk#\n#HHk#\n.###.", 5, 3)
            art(gr, ".###.\n#hHk#\n#HHk#\n.###.", 5, 14)
    if s == "bui_thap":
        if d == "trai":
            art(gr, ".###\n#hHk#\n#HHk#\n.###", 15, 16)
        if d == "len":
            art(gr, ".####.\n#hHHk#\n#HHkk#\n.####.", 16, 8)
    if s == "duoi" and d == "len":
        art(gr, ".####.\n.#rr#.\n#hHHk#\n#HHHk#\n#HHkk#\n.#Hk#.\n.#Hk#.\n..##..", 13, 8)
    br = "#Hh#\n#kH#\n#Hh#\n#kH#\n#Hh#\n#rR#\n.##."
    if s == "tet1":
        if d == "xuong":
            art(gr, br, 19, 2)
        if d == "trai":
            art(gr, br, 18, 15)
        if d == "len":
            art(gr, br, 19, 15)
    if s == "tet2":
        if d == "xuong":
            art(gr, br, 18, 1)
            art(gr, br, 18, 17)
        if d == "trai":
            art(gr, br, 18, 14)
        if d == "len":
            art(gr, br, 19, 4)
            art(gr, br, 19, 14)
    if s == "van":
        for x in range(4, 18):
            gr.put(x, 9 if 6 < x < 15 else 10, "v")
            gr.put(x, 10 if 6 < x < 15 else 11, "V")
            gr.put(x, 8, "v") if 6 <= x <= 15 else None


# ------------------------------------------------------------------ hats: a b c = light, base, shade; A B = trim
HATS = dict(
    non="""
..........##..........
.........#ab#.........
........#aabc#........
.......#aaabbc#.......
......#aaaabbbc#......
.....#aaaaabbbbc#.....
....#aaaaaabbbbbc#....
...#aaaaaaabbbbbbc#...
..#aaaaaaaabbbbbbbc#..
.#dddddddddddddddddd#.
..####################""",
    rom="""
.......########.......
.....##aaaaabbb##.....
....#aaaaaabbbbbc#....
....#aaaaabbbbbbc#....
....#AAAAAAAAAABB#....
.####AAAAAAAAAABB####.
#aaaaabbbbbbbbbbbbccc#
.####dddddddddddddd###""",
    taibeo="""
.......########.......
.....##aabbbbbc##.....
....#aabbbbbbbbcc#....
....#aabbbbbbbbcc#....
...##ddddddddddddd##..
..#aabbbbbbbbbbbbbcc#.
..###################.""",
    noi="""
..........##..........
......###bbbb###......
....##aabbbbbbcc##....
...#aabbbbbbbbbbcc#...
...#abbbbbbbbbbbcc#...
....#dddddddddddd#....
""",
    bep="""
......###..###........
.....#aaa##aaa###.....
....#aaaaaaaaaaab#....
....#aaaaaaaaaabb#....
.....#aaaaaaaabb#.....
.....#abaabaabab#.....
.....#aaaaaaaaab#.....
""",
    dong="""
......##########......
....##bbbbbbbbbc##....
...#aaaaaaaaaaabbc#...
...#bbbbbbbbbbbbcc#...
...#aaaaaaaaaaabbc#...
....##dddddddddd##....
""",
    len="""
.........#AA#.........
.........#AB#.........
......##abbbbc##......
....##abbabbabbc##....
...#aabbabbabbabcc#...
...#AABAABAABAABAB#...
...#AABAABAABAABAB#...
""",
)


def hat(gr, h, d):
    if h == "luoitrai":
        art(
            gr,
            ".......########.......\n.....##aabbbbbc##.....\n....#aabbbbbbbbcc#....\n...#aabbbbbbbbbbcc#...\n...#abbbbbbbbbbbcc#...",
            5,
        )
        if d == "xuong":
            art(gr, "....#dddddddddddd#....\n....##############....", 10)
        elif d == "trai":
            art(gr, ".#dddddddd########....\n..########............", 10)
        else:
            art(gr, "....##############....", 10)
    elif h == "tho":
        art(
            gr,
            ".......########.......\n.....##aabbbbbc##.....\n....#aabbbbbbbbcc#....\n...#aabbbbbbbbbbcc#...\n..#dddddddddddddddd#..\n..##################..",
            5,
        )
        if d != "len":
            art(gr, ".##.\n#yy#\n#yy#\n.##.", 6, 9 if d == "xuong" else 4)
    elif h == "bang":
        for x in range(3, 19):
            gr.put(x, 11, "b" if x < 15 else "c")
            gr.put(x, 10, "a" if x < 12 else "b")
        gr.row(10, 2, 2, "#")
        gr.row(11, 2, 2, "#")
        if d == "trai":
            art(gr, "##.\nbb#\n#bb#\n.##", 10, 18)
        if d == "len":
            art(gr, ".####.\n#bccb#\n.#bb#.\n.#cc#.", 11, 8)
        if d == "xuong":
            art(gr, "##\nb#\n##", 11, 19)
    elif h == "moqua":
        for y in range(7, 23):
            a, b = cap(y) if y < 20 else (5, 16) if y < 22 else (7, 14)
            for x in range(a, b + 1):
                inner = (
                    d == "xuong"
                    and 5 <= x <= 16
                    and y >= 12 - (1 if 9 <= x <= 12 else 0) - (1 if 10 <= x <= 11 else 0)
                    and y <= 19
                ) or (d == "trai" and 4 <= x <= 12 and 12 <= y <= 19)
                if not inner:
                    gr.put(x, y, "a" if x < 6 and y < 14 else "c" if x > 15 else "b")
    else:
        t = HATS[h].strip("\n").split("\n")
        y0 = {"non": 1, "rom": 4, "taibeo": 5, "noi": 5, "bep": 3, "dong": 5, "len": 4}[h]
        gr.art([list(l) for l in t], y0)
        if h == "non":
            for y in range(1, 11):
                pass


# ------------------------------------------------------------------ clothes recolour the plain body
def dress(gr, p, d, y0, kid):
    a = p.get("ao", "co_tron")
    q = gr.p
    inn = lambda x, y: q.get((x, y)) in ("1", "2", "3")
    mid = range(8, 14) if not kid else range(9, 13)
    hb = 4 if kid else 6
    for y in range(y0, y0 + hb + (5 if a in ("ao_dai", "the", "yem", "blouse") else 0)):
        k = y - y0
        for x in range(2, 21):
            c = q.get((x, y))
            if c is None:
                continue
            if a == "soc" and c in "123" and k % 2 == 1:
                q[x, y] = "5" if c == "3" else "4"
            if a == "ca_ro" and c in "123" and ((x % 3 == 0) or k == 3):
                q[x, y] = "4"
            if d == "xuong":
                if a == "tap_de" and x in mid and k >= 2 and (inn(x, y) or c in "67"):
                    q[x, y] = "4" if x < max(mid) else "5"
                if a == "tap_de" and x in (min(mid), max(mid)) and k < 2 and inn(x, y):
                    q[x, y] = "4"
                if a == "gi_le" and c in "123" and x in (10, 11):
                    q[x, y] = "w"
                if a == "yem" and c in "123" and x in range(9, 13):
                    q[x, y] = "4" if x < 12 else "5"
                if a == "blouse" and c in "123" and x in (10, 11):
                    q[x, y] = "4"
                if (
                    a in ("ba_ba", "so_mi", "ao_dai", "the")
                    and x == 10 + (k > 2 and a in ("ao_dai", "the"))
                    and k in (1, 3, 5)
                    and inn(x, y)
                ):
                    q[x, y] = "y" if a in ("ba_ba", "ao_dai") else "w"
                if a == "so_mi" and k == 0 and x in (9, 10, 11, 12) and inn(x, y):
                    q[x, y] = "w"
            if a == "yem_jean":
                if c in "123" and k >= 3 and 7 <= x <= 14:
                    q[x, y] = "6" if x < 13 else "7"
                if c in "123" and k < 3 and x in (8, 13):
                    q[x, y] = "6"
            if a == "gi_le" and c in "123" and (x < 7 or x > 14 or (d == "trai" and 9 < x < 14)) and k >= 1:
                q[x, y] = "w"
            if a == "tap_de" and d == "trai" and c in "123" and x <= 8 and k >= 2:
                q[x, y] = "4"
    if p.get("khanco") or p.get("khanran"):
        for x in range(6, 16):
            for k in (0, 1):
                if (x, y0 + k) in q and q[x, y0 + k] != "#":
                    q[x, y0 + k] = ("r" if x < 12 else "R") if p.get("khanco") else ("w" if (x + k) % 2 else "K")
        if d == "xuong":
            for x, y in ((9, 2), (10, 2), (9, 3)):
                q[x, y0 + y] = "r" if p.get("khanco") else "w"


LEGC = dict(ba_ba="#4a4458", yem="#5a3a4a", ao_dai="#fff4e8", the="#fff4e8", yem_jean=None)


def key(p):
    c, c2 = p.get("c", "#7fd084"), p.get("c2", "#ffd870")
    sk = SKIN[p.get("skin", "sang")]
    h = HAIR[p.get("hair", "den")]
    t = p.get("quan") or LEGC.get(p.get("ao")) or "#6a5a7a"
    if p.get("ao") == "yem_jean":
        t, c, c2 = c, c2, c
    if p.get("ao") == "blouse":
        c2, c = c, "#f6f8fc"
    hc = {
        "rom": ("#ffeaa4", "#f7d684", "#d9a050"),
        "non": ("#fff0b4", "#fbdc88", "#e2b058"),
        "bep": ("#ffffff", "#e4e8f4", "#b8c0d4"),
        "dong": ramp3("#46406c"),
        "noi": ramp3("#b0405a"),
        "luoitrai": ramp3("#4f86d8"),
        "taibeo": ramp3("#8a9a54"),
        "nam": ramp3("#e8b83c"),
        "bang": ramp3("#e0463c"),
        "tho": ramp3("#f0b43c"),
        "moqua": ramp3("#3a3048"),
        "len": ramp3("#e05a4c"),
    }.get(p.get("hat"), ("#ffffff", "#ffffff", "#ffffff"))
    ha = [x for x in p.get("hat_args", ()) if isinstance(x, str)]
    if ha and p["hat"] not in ("non", "rom", "bep"):
        hc = ramp3(ha[0])
    band = ha[0] if ha and p.get("hat") == "rom" else "#9a6238"
    trim = ha[1] if len(ha) > 1 and p.get("hat") == "len" else "#fff4e0" if p.get("hat") == "len" else band
    kc = p.get("khanco") or "#e0463c"
    sh = p.get("giay", "#8a5236")
    return {
        "1": tone(c, 0.28),
        "2": c,
        "3": tone(c, -0.24),
        "4": c2,
        "5": tone(c2, -0.22),
        "6": t,
        "7": tone(t, -0.24),
        "8": sh,
        "9": tone(sh, -0.28),
        "s": sk[0],
        "S": sk[1],
        "z": sk[2],
        "h": h[0],
        "H": h[1],
        "k": h[2],
        "#": "#40283c",
        "e": "#2f1c30",
        "t": mix(sk[0], "#f47a80", 0.5),
        "m": "#c84a50",
        "a": hc[0],
        "b": hc[1],
        "c": hc[2],
        "d": tone(hc[2], -0.12),
        "A": trim,
        "B": tone(trim, -0.22),
        "r": kc,
        "R": tone(kc, -0.26),
        "w": "#ffffff",
        "W": "#e8dcd0",
        "K": "#4a4058",
        "y": "#ffe070",
        "v": "#8a62ac",
        "V": "#5a3a78",
        "g": "#c8ecff",
        "q": "#4a3a58",
        "C": mix(h[1], sk[1], 0.5),
        "G": "#8a5a34",
    }


def ramp3(c):
    return tone(c, 0.32), c, tone(c, -0.26)


# build -> columns added to the trunk (front, side), rows added to legs and trunk
THAN = dict(
    thuong=(0, 0, 0, 0),
    map=(2, 2, 0, 0),
    beo=(4, 3, 0, 0),
    om=(-2, 0, 0, 0),
    cao=(0, 0, 2, 1),
    gay_cao=(-2, 0, 2, 1),
    lun=(0, 0, -1, -1),
    lun_map=(3, 2, -1, -1),
    cong=(0, 0, 0, -1),
    luc=(2, 1, 0, 1),
    be=(0, 0, 0, 0),
    be_bu=(2, 2, 0, 0),
    be_gay=(0, 0, 0, 0),
    be_lon=(0, 0, 1, 1),
    be_ti=(0, 0, -1, -1),  # a child of two
)
RONG = dict(map=2, bu=2, be_bu=2, le=2, tron=0)  # heads that are drawn wider
CAO_DAU = ("dai", "hop", "mom", "tran")  # heads that are drawn one row longer


def them_cot(q, at, n):
    """n > 0 repeats column `at`, n < 0 drops columns next to it; the figure stays centred."""
    o = {}
    h = abs(n) // 2
    for (x, y), c in q.items():
        if n >= 0:
            if x <= at:
                o[x - h, y] = c
            if x == at:
                [o.__setitem__((x - h + i, y), c) for i in range(1, n + 1)]
            if x > at:
                o[x - h + n, y] = c
        else:
            if x <= at - h:
                o[x + h, y] = c
            if x > at - h - n:
                o[x + n + h, y] = c
    return o


def them_hang(q, at, n):
    """Rows above stay glued to the rows below: the feet never move."""
    o = {}
    for (x, y), c in q.items():
        if n >= 0:
            if y > at:
                o[x, y] = c
            if y == at:
                [o.__setitem__((x, y - i), c) for i in range(0, n + 1)]
            if y < at:
                o[x, y - n] = c
        elif y > at:
            o[x, y] = c
        elif y <= at + n:
            o[x, y - n] = c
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
    k = dict(key(p), w=p["hat_args"][1])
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


def frame(p, d, f):
    if p.get("hat") == "nam":
        return nho(p, d, f)
    kid = p.get("age") == "tre"
    robe = p.get("ao") in ("ao_dai", "the", "yem") or p.get("vay")
    gr = Grid()
    s = p.get("toc", "dai" if p.get("sex", "nu") == "nu" else "ngan_nam")
    bob = 1 if f in (1, 2, 4) else 0
    hy = 5 if kid else 0
    H_ = Grid()
    if p.get("hat") != "moqua":
        extras_behind(H_, s, d)
    top, leg = {("trai", 0): (S_TOP, S_LEG), ("trai", 1): (S_TOP1, S_LEG1), ("trai", 2): (S_TOP2, S_LEG1)}.get(
        (d, f), ((F_TOP, F_LEG), (F_TOP1, F_LEG1), (F_TOP1, F_LEG1))[min(f, 2)]
    )
    if f == 3:
        top, leg = (S_TOP3 if d == "trai" else F_TOP3), (S_LEG if d == "trai" else F_LEG)
    if f == 4:
        top, leg = {"trai": S_TOP4, "len": B_TOP4}.get(d, F_TOP4), (S_LEG1 if d == "trai" else F_LEG)
    if robe and not kid and f < 3:
        leg = {("trai", 0): S_ROBE, ("trai", 1): S_ROBE1, ("trai", 2): S_ROBE1}.get(
            (d, f), (F_ROBE, F_ROBE1, F_ROBE1)[min(f, 2)]
        )
    if kid:
        top, leg = {
            ("trai", 0): (KS_TOP, KS_LEG),
            ("trai", 1): (KS_TOP1, KS_LEG1),
            ("trai", 2): (KS_TOP1, KS_LEG1),
        }.get((d, f), ((K_TOP, K_LEG), (K_TOP1, K_LEG1), (K_TOP1, K_LEG1))[min(f, 2)])
    n = 4 if kid else 6
    y_leg = 33 - n
    y_top = y_leg - n
    B_ = Grid()
    B_.art(leg, y_leg)
    B_.art(top, y_top)
    dress(B_, p, d, y_top, kid)
    if p.get("ao") == "ba_ba" and not kid:
        for x in range(7, 15):
            if B_.p.get((x, y_leg)) in ("6", "7"):
                B_.p[x, y_leg] = "2" if x < 13 else "3"
    if p.get("ao") in ("blouse", "tap_de") and not kid:
        for y in (y_leg, y_leg + 1, y_leg + 2 if p["ao"] == "blouse" else y_leg):
            for x in range(7, 15):
                if B_.p.get((x, y)) in ("6", "7"):
                    if p["ao"] == "blouse":
                        B_.p[x, y] = ("2" if x < 13 else "3") if x not in (10, 11) or d != "xuong" else B_.p[x, y]
                    elif d == "xuong" and 8 <= x <= 13:
                        B_.p[x, y] = "4" if x < 13 else "5"
    dang = p.get("dang", "be" if kid else "thuong")
    wf, ws, dl, dt = THAN[dang]
    nw = ws if d == "trai" else wf
    if nw:
        B_.p = them_cot(B_.p, 10, nw)
    if dl:
        B_.p = them_hang(B_.p, y_leg + 1, dl)
    if dt:
        B_.p = them_hang(B_.p, y_leg - dl - 2, dt)
    if dang == "cong":  # bent back and a stick
        if d == "trai":
            for y, (a, b) in enumerate(((14, 16), (13, 17), (13, 17), (13, 16))):
                [B_.put(x, y_top + 1 + y, "#" if x == b or y in (0, 3) and x > 13 else "3") for x in range(a, b + 1)]
        sx = {"xuong": 3, "len": 18, "trai": 2}[d]
        for y in range(y_top + 3, 32):
            B_.put(sx, y, "G")
        B_.put(sx + (1 if d != "len" else -1), y_top + 3, "G")
    up = dl + dt - (1 if dang == "cong" else 0)
    # head
    M = Grid()
    if d == "len":
        for y in range(9, 21):
            M.row(y, *hm(y), "s" if s in ("hoi", "chom") else "H")
        if s not in ("dai", "vai", "bob", "ngo_nu", "nam_dai", "xoan_nu"):
            [M.put(x, y, "S") for x in (3, 18) for y in (15, 16)]
        M.row(20, 8, 13, "S")
    else:
        for y in range(9, 22):
            M.row(y, *hm(y), "s")
        L = [(15, "S"), (16, "S"), (17, "S"), (18, "S")]
        for y in range(13, 20):
            M.put(17, y, "S") if d == "xuong" else M.put(12, y, "S")
        for x in range(5, 17):
            M.put(x, 12, "S")
        if d == "xuong":
            M.put(3, 15, "s")
            M.put(3, 16, "s")
            M.put(18, 15, "S")
            M.put(18, 16, "S")
        ex = (7, 13) if d == "xuong" else (5, 10)
        net = p.get("net", "vui")
        ek = (
            "to"
            if p.get("mat", "to") in ("to", "to_xech", "to_cup", "to_tron", "be", "nam", "loi", "tron", "phuong")
            and net not in ("ngu", "kenh", "say", "met")
            else "nho"
        )
        smile = net in ("tuoi", "cuoi_lon", "diu")
        for i, x in enumerate(ex):
            if smile:
                M.put(x, 16, "e")
                M.put(x + 1, 16, "e")
                M.put(x - 1, 17, "e") if i == 0 or True else None
                M.put(x + 2, 17, "e")
            elif ek in ("nho", "cham"):
                M.put(x + (1 if i == 0 else 0), 16, "e")
                M.put(x + (1 if i == 0 else 0), 17, "e")
            else:
                [M.put(x + u, y, "e") for u in (0, 1) for y in (15, 16, 17)]
        bl = (5, 6, 15, 16) if d == "xuong" else (4, 5, 11, 12)
        for x in bl:
            M.put(x, 18, "t")
        mx = 10 if d == "xuong" else 7
        M.put(mx, 19, "m")
        M.put(mx + 1, 19, "m") if p.get("sex", "nu") == "nu" and not kid else None
        if p.get("mieng") in ("toe", "khenh", "sun", "vang", "ho", "mom_cuoi") or net in ("tuoi", "cuoi_lon", "khoe"):
            M.put(mx, 19, "m")
            M.put(mx + 1, 19, "m")
            M.put(mx, 18, "w")
            M.put(mx + 1, 18, "w")
        nz = p.get("mui", "cham")
        if nz in ("to", "cu", "do", "tet", "khoam", "dai"):
            nx = mx if d == "xuong" else 3
            c_ = "r" if nz == "do" else "z"
            M.put(nx, 17, c_)
            M.put(nx + 1, 17, c_) if d == "xuong" else M.put(3, 18, c_) if nz in ("khoam", "dai") else None
        if p.get("may") in ("ram", "noi", "xech", "beo") and not smile:
            for i, x in enumerate(ex):
                M.put(x, 13 if ek == "to" else 14, "k")
                M.put(x + 1, 13 if ek == "to" else 14, "k")
        if p.get("may") == "dai":
            for i, x in enumerate(ex):
                M.put(x, 14, "h")
                M.put(x + 1, 14, "h")
        if p.get("chot") and d != "len":
            M.put(ex[0], 15, "q")
            M.put(ex[0] + 1, 15, "q")
            M.put(ex[0], 16, "q")
            M.put(ex[0] + 1, 16, "q")
            [M.put(x, 14, "q") for x in range(5, 17 if d == "xuong" else 13)]
        if net == "say":
            [M.put(x, 17, "t") for x in range(5, 16)] if d == "xuong" else None
        rk = p.get("rau")
        rc = "H"
        if rk in ("quai",):
            for y in (18, 19, 20, 21):
                for x in range(hm(y)[0], (hm(y)[1] if d == "xuong" else 13) + 1):
                    if y > 18 or x < hm(y)[0] + 2 or x > (hm(y)[1] if d == "xuong" else 13) - 2:
                        M.put(x, y, "H")
            M.put(mx, 19, "m")
            M.put(mx + 1, 19, "m")
        if rk == "dai":
            for y in range(18, 26):
                a, b = (6, 15) if y < 21 else (7, 14) if y < 23 else (8, 13) if y < 25 else (9, 12)
                o_ = 0 if d == "xuong" else -2
                M.row(y, a + o_, b + o_, "H" if y < 24 else "k")
        if rk in ("mep", "ghi_dong", "ca_tre"):
            M.row(18, mx - (2 if rk != "mep" else 1), mx + (3 if rk != "mep" else 2), "H")
        if rk == "ca_tre":
            M.put(mx - 2, 19, "H")
            M.put(mx + 3, 19, "H")
            M.put(mx - 2, 20, "H")
            M.put(mx + 3, 20, "H")
        if rk == "chom_cam":
            M.put(mx, 21, "H")
            M.put(mx + 1, 21, "H")
        if rk == "de":
            M.row(18, mx - 1, mx + 2, "H")
            M.row(21, mx, mx + 1, "H")
            M.row(22, mx, mx + 1, "H")
        if p.get("kinh") == "ram":
            for x in ex:
                [M.put(x + u, y, "q") for u in (-1, 0, 1, 2) for y in (15, 16)]
        elif p.get("kinh") and p["kinh"] != "mot":
            for x in ex:
                [M.put(x + u, y, "w") for u in (-1, 2) for y in (15, 16, 17)]
                [M.put(x + u, 14, "q") for u in (-1, 0, 1, 2)]
                [M.put(x + u, 18, "q") for u in (0, 1)]
            M.put(ex[0] + 3, 15, "q")
            M.put(ex[0] + 4, 15, "q") if d == "xuong" else None
    if p.get("hat") != "moqua":
        hair_front(M, s, d, p.get("mai"))
    if s in ("chom", "dinh"):
        for (x, y), c in list(M.p.items()):
            if s == "chom" and c in "Hhk" and y > 9:
                M.p[x, y] = "C"
    hw = RONG.get(p.get("dau"), 0)
    X = Grid()
    if p.get("hat") != "moqua":
        extras_over(X, s, d)
    if p.get("hat"):
        hat(X, p["hat"], d)
    if p.get("hoa") and d != "len":
        art(X, ".w.\nwyw\n.w.", 10, 15 if d == "xuong" else 12)
    if p.get("cai") == "sen":  # a wreath of water lilies
        for x in range(4, 18, 3):
            y = 9 if 6 < x < 15 else 10
            art(X, "wtw\nwyw", y, x - 1)
    if hw:  # a wide head opens in the middle, hat and buns with it
        for G_ in (M, X, H_):
            G_.p = them_cot(G_.p, 10 if d != "trai" else 13, hw)
    # outline of the head group
    pts = set(M.p)
    O = Grid()
    for x, y in pts:
        for a, b in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
            if (a, b) not in pts:
                O.put(a, b, "#")
    # compose; the head bobs one pixel while stepping
    out = {}
    dyh = hy + bob - up
    dxh = -2 if dang == "cong" and d == "trai" else 0
    bh = {(x + dxh, y + dyh): c for (x, y), c in H_.p.items()}
    pb = set(bh)
    for x, y in pb:
        for a, b in ((x + 1, y), (x - 1, y), (x, y + 1), (x, y - 1)):
            if (a, b) not in pb:
                out[a, b] = "#"
    out.update(bh)
    out.update(B_.p)
    for G_ in (O, M, X):
        out.update({(x + dxh, y + dyh): c for (x, y), c in G_.p.items()})
    if f == 3:
        ar = Grid()
        if d == "trai":
            art(ar, TAY_NGANG, 14, 0)
        else:
            art(ar, TAY, 14, 0)
            art(ar, TAY, 14, 18)
            [ar.put(21 - x, y, c) for (x, y), c in list(ar.p.items()) if x < 4]
        out.update(ar.p) if d != "len" else [out.setdefault(k_, c) for k_, c in ar.p.items()]
    if f == 2 and d != "trai":
        out = {(21 - x, y): c for (x, y), c in out.items()}
    im = np.zeros((FH, FW, 4), np.uint8)
    k = key(p)
    for (x, y), c in out.items():
        X_, Y_ = x + OX, y + OY - 1
        if 0 <= X_ < FW and 0 <= Y_ < FH and c in k:
            im[Y_, X_, :3] = C(k[c])
            im[Y_, X_, 3] = 255
    return im


def sheet(p):
    return {(d, f): frame(p, d, f) for d in ("xuong", "len", "trai") for f in range(3)}
