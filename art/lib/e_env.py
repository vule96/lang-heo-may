"""Version E world: 16x16 ground tiles with fringed edges, round trees, the house, farm furniture."""

from e_chr import *

GR = dict(b="#9cdc66", l="#b8ec88", d="#80c856", D="#58a648", O="#3c8442")
rng = np.random.default_rng


def put(a, m, col):
    a[m, :3] = C(col)
    a[m, 3] = 255


# ---------------------------------------------------------------- ground
GT = [
    spr(s, {"l": GR["l"], "d": GR["d"], "D": GR["D"], "w": "#ffffff", "y": "#fbce50", "t": "#f48eb0"})
    for s in (
        """
................
................
..d...d.........
...d.d..........
................
...........l.l..
............l...
................
................
......l.........
................
.............d..
.d..........d.d.
d.d.............
................
................
""",
        """
................
.........d.d....
..........d.....
................
...l............
..l.l...........
................
................
............l...
................
................
.....d...d......
......d.d.......
................
................
................
""",
        """
................
................
.....DD.........
..D..dD..D......
..dD.dD.Dd......
...dDddDd.......
................
................
.............l..
................
..l.............
.l.l............
................
.........d......
........d.d.....
................
""",
        """
................
...w............
..wyw...........
...w........d...
...d.......d.d..
................
................
.........t......
........tyt.....
..l......t......
.l.l.....d......
................
................
.............l..
................
................
""",
    )
]


def grass(p, seed=3, x0=0, y0=0):
    p.a[:] = C(GR["b"])
    r = rng(seed)
    for y in range(y0 - 16, p.h, 16):
        for x in range(x0 - 16, p.w, 16):
            p.blit(GT[r.choice(4, p=[0.42, 0.36, 0.13, 0.09])], x, y)


FR = [2, 3, 3, 2, 1, 2, 2, 1]
FB = [1, 1, 2, 2, 1, 0, 1, 1]
FS = [1, 2, 2, 1, 0, 1, 1, 0]


def rmask(h, w, rects, r=5):
    """Union of rectangles, rounded at outer and inner corners."""
    m = np.zeros((h + 40, w + 40), np.uint8)
    for x, y, a, b in rects:
        m[max(0, y + 20) : max(0, y + 20 + b), max(0, x + 20) : max(0, x + 20 + a)] = 1
    k = cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (2 * r + 1, 2 * r + 1))
    m = cv2.morphologyEx(m, cv2.MORPH_OPEN, k)
    m = cv2.morphologyEx(m, cv2.MORPH_CLOSE, k)
    return m[20 : 20 + h, 20 : 20 + w] > 0


def sh(m, dx, dy, fill=True):
    o = np.full_like(m, fill)
    h, w = m.shape
    o[max(0, dy) : h + min(0, dy), max(0, dx) : w + min(0, dx)] = m[
        max(0, -dy) : h + min(0, -dy), max(0, -dx) : w + min(0, -dx)
    ]
    return o


def fringe(m):
    """Grass blades hang over every edge, the same eight-pixel rhythm everywhere, like a real tile set."""
    h, w = m.shape
    X = np.arange(w)[None].repeat(h, 0)
    Y = np.arange(h)[:, None].repeat(w, 1)
    o = m.copy()
    for k in range(1, 4):
        o &= ~(m & ~sh(m, 0, k) & (np.array(FR)[X % 8] >= k))
        o &= ~(m & ~sh(m, 0, -k) & (np.array(FB)[X % 8] >= k))
        o &= ~(m & ~sh(m, k, 0) & (np.array(FS)[Y % 8] >= k))
        o &= ~(m & ~sh(m, -k, 0) & (np.array(FS)[(Y + 3) % 8] >= k))
    return o


def patch(p, m, base, edge, deep, spk, seed=1, dep=2):
    """Lower ground cut into the grass: rim of dark grass, then the shaded cut, then the soil itself."""
    m = fringe(m)
    p.fill(m, base)
    r = rng(seed)
    h, w = m.shape
    for y in range(-16, h, 16):
        for x in range(-16, w, 16):
            for c, n in spk:
                for _ in range(n):
                    a, b = int(x + r.integers(0, 15)), int(y + r.integers(0, 16))
                    for q in (0, 1):
                        if 0 <= b < h and 0 <= a + q < w and m[b, a + q]:
                            p.a[b, a + q] = C(c)
    for k in range(dep, 0, -1):
        p.fill(m & ~sh(m, 0, k), deep)
    rim = nb(m) & ~m
    p.fill(rim, edge)
    return m


def soil(p, rects, seed=1):
    return patch(p, rmask(p.h, p.w, rects), "#e2b27a", GR["O"], "#b97f4c", (("#d19c62", 3), ("#f0c894", 2)), seed, 3)


def path(p, rects, seed=2):
    return patch(p, rmask(p.h, p.w, rects), "#f6e2ac", GR["D"], "#dcbc7e", (("#e6cb8e", 3), ("#fff2c8", 2)), seed, 1)


def water(p, rects, seed=5):
    m = fringe(rmask(p.h, p.w, rects, 8))
    p.fill(m, "#5cb4ee")
    r = rng(seed)
    h, w = m.shape
    for k, c in ((6, "#4ba2e2"), (4, "#8a6a48"), (3, "#a98458"), (1, "#6d4c3a")):
        p.fill(m & ~sh(m, 0, k), c)
    q = m & sh(m, 0, 7) & sh(m, 2, 0) & sh(m, -2, 0) & sh(m, 0, -2)
    for y in range(0, h, 8):
        for x in range(0, w, 16):
            a = x + int(r.integers(0, 9))
            b = y + int(r.integers(0, 6))
            for i, dy in enumerate((1, 0, 0, 0, 1)):
                if b + dy < h and a + i < w and q[b + dy, a + i]:
                    p.a[b + dy, a + i] = C("#a8dcff" if (x // 16 + y // 8) % 3 else "#3f8fd4")
    lo = m & ~sh(m, 0, -1)
    p.fill(lo, "#c8ecff")
    p.fill(m & ~sh(m, 1, 0) & sh(m, 0, 6), "#c8ecff")
    p.fill(m & ~sh(m, -1, 0) & sh(m, 0, 6), "#c8ecff")
    p.fill(nb(m) & ~m, GR["O"])
    return m


TILL = """
.dddddddddddddd.
dhhhhhhhhhhhhhhd
dhbbbbbbbbbbbbsd
dbbbbhbbbbbbbbsd
dbssssssssssssdd
dhhhhhhhhhhhhhhd
dhbbbbbbbbbhbbsd
dbbbbbbbbbbbbbsd
dbssssssssssssdd
dhhhhhhhhhhhhhhd
dhbbbbbbbbbbbbsd
dbbbhbbbbbbbbbsd
dbssssssssssssdd
dhhhhhhhhhhhhhsd
.dsssssssssssdd.
..dddddddddddd..
"""
d("dat", TILL, {"d": "#a06a40", "h": "#e8ae72", "b": "#cf8e52", "s": "#b57442"})
d("datuot", TILL, {"d": "#573327", "h": "#a06a48", "b": "#855238", "s": "#6e412f"})
d(
    "hat",
    """
...y..y..
.y......y
....y....
..y...y..
""",
    {"y": "#ffe9b0"},
)
# ---------------------------------------------------------------- things lying on the land
d(
    "da",
    """
.....#####.....
...##11122##...
..#1111222233..
.#111122222223#
.#11222222222##
#112222232223##
#1222222232233#
#2222232222333#
#2232222223333#
.#22222333333#.
..###########..
""",
    {"#": "#55536a"},
)
S["da"][2, 12:14] = S["da"][3, 14]
d(
    "danho",
    """
..####...
.#1122##.
#1122223#
#1222233#
#2222333#
.#######.
""",
    {"#": "#55536a"},
)
d(
    "gocay",
    """
....#######....
..##yYYYYYj##..
.#yYjjjjjjYYj#.
.#YjYYYYYYjYj#.
.#YjYjjjYYjYj#.
.#YYjjjjjjYYj#.
.#cYYYYYYYYjc#.
.#bccYYYYjccc#.
.#bbbccccbbcc#.
.#abbbbbbbccq#.
#abb#bbbb#bccq#
#b##.#bb#.##cq#
.#....##....##.
""",
    {"#": "#5a352c"},
)
d(
    "canh",
    """
.......#...#..
......#a#.#b#.
.#...#ab##bc#.
#a#.#ab#bbc#..
#ab#ab#bcc#...
.#abb#bc##....
..#bbbc#......
...#cc#.......
....##........
""",
    {"#": "#5a352c"},
)
d(
    "co1",
    """
....D...D....
...DgD.DgD...
D..DlD.DlD..D
gD.DgGDGgD.Dg
lgDDlGDGlDDgl
DlgDgGGGgDglD
.DlgGgGgGglD.
.DDgGgGgGgDD.
..DDDDDDDDD..
""",
)
d(
    "co2",
    """
..ww.....tt..
.wyyw...tyyt.
..wwD.DDDttD.
DgDDgDgDgDDgD
.DgGgDlgDgGD.
.DlgGgGgGglD.
..DgGgGgGgD..
...DDDDDDD...
""",
)
d(
    "rao",
    """
.##..........##.
#ab#........#ab#
#ab##########ab#
#abbaaaaaaaaabb#
#ab##########ab#
#ab#........#ab#
#ab##########ab#
#abbaaaaaaaaabb#
#ab##########ab#
#bc#........#bc#
#bc#........#bc#
.##..........##.
""",
    {"#": "#6b3a2c"},
)
d(
    "thung",
    """
..#######################.
.#gg##rr##ww##gG##YY##rr#.
.#lgG#iiR#wwx#lgG#yYj#irR#
.#GGG#RrR#xwx#GGG#YYj#RrR#
###########################
#aaaaaaaaaaaaaaaaaaaaaaaab#
#abbbbbbbbbbbbbbbbbbbbbbbc#
#cccccccccccccccccccccccccc
#aaaaaaaaaaaaaaaaaaaaaaaab#
#abbbbbbb####b#bbbbbbbbbbc#
#abbbbbb#YYYY#bbbbbbbbbbbc#
#ccccccc#YjjY#cccccccccccc#
#aaaaaaa#YYYY#aaaaaaaaaaab#
#abbbbbbb####bbbbbbbbbbbbc#
#ccccccccccccccccccccccccq#
###########################
""",
    {"#": "#5a352c"},
)
d(
    "homthu",
    """
...######...
.##irrrrR##.
#iirrrrrrRR#
#irrrrrrrRR#
#YYYYYYYY#R#
#Y######Y#R#
#YYYYYYYY#R#
#yyyyyyyy#R#
#jjjjjjjj##.
.#########..
....#ab#....
....#ab#....
....#ab#....
....#ab#....
...##bc##...
...######...
""",
    {"#": "#5c2433"},
)
d(
    "gieng",
    """
....###############....
..##iirrrrrrrrrrrRR##..
.#irrrrrrrrrrrrrrrRRR#.
#irrrrrrrrrrrrrrrrrRRR#
#######################
...#ab#....#x#..#ab#...
...#ab#....#x#..#ab#...
...#ab#...##x##.#ab#...
...#ab#...#Pp#..#ab#...
..##ab#####PO####ab##..
.#1111#############223#
#1122#vVVVVVVVVVVv#223#
#112##uVVVVVVVVVVV##33#
#1122##############233#
#111#1122#1122#1223#33#
#122#2223#2223#2233#33#
#####################3#
#22#2223#2223#2233#333#
#23#2233#2333#2333#333#
.#####################.
""",
    {"#": "#55405a", "x": "#c8b088"},
)
# ---------------------------------------------------------------- trees: overlapping round puffs in four flat tones
TREE = {
    "xanh": ("#c4ee74", "#7fce54", "#46a24c", "#2b7a48", "#1f5a40"),
    "non": ("#ecf79a", "#bde66a", "#84c452", "#549a4a", "#33704a"),
    "dao": ("#fff0f4", "#ffc4d6", "#f590b0", "#cf6690", "#8a3f68"),
    "dam": ("#9adc68", "#55b452", "#328a4c", "#226648", "#184a3c"),
}


def cay(kind="xanh", seed=1, w=44, h=50, puffs=None, trunk=True):
    c = TREE[kind]
    a = np.zeros((h, w, 4), np.uint8)
    yy, xx = np.mgrid[0:h, 0:w].astype(float)
    r = rng(seed)
    cx = w / 2 - 0.5
    R = w / 2 - 1
    if trunk:
        t0, t1 = int(h * 0.62), h - 1
        for y in range(t0, t1):
            f = (y - t0) / (t1 - t0)
            hw = 3.2 + (f > 0.78) * (f - 0.78) * 14
            L, Rr = int(round(cx - hw)), int(round(cx + hw))
            a[y, L : Rr + 1] = (*C("#a8683e"), 255)
            a[y, L : L + 2] = (*C("#cf8c55"), 255)
            a[y, Rr - 1 : Rr + 1] = (*C("#7a442f"), 255)
        m = a[..., 3] > 0
        e = nb(m) & ~m
        put(a, e, "#4e2c2c")
    P = puffs or [
        (0, 0.30, 0.36),
        (-0.38, 0.36, 0.30),
        (0.38, 0.36, 0.30),
        (-0.56, 0.56, 0.26),
        (0.56, 0.56, 0.26),
        (-0.2, 0.52, 0.34),
        (0.24, 0.54, 0.34),
        (0, 0.66, 0.30),
    ]
    hh = h * 0.80
    lab = np.full((h, w), -1)
    for i, (dx, dy, pr) in enumerate(P):
        px, py, rr = cx + dx * R, dy * hh + 1, pr * R * 1.16
        q = np.hypot(xx - px, (yy - py) * 1.06)
        sc = 1.1 * np.sin(np.arctan2(yy - py, xx - px) * 6 + i * 1.7)
        m = q <= rr + sc * 0.55
        l = (
            np.hypot(xx - px + rr * 0.34, yy - py + rr * 0.46) / rr
            + 0.10 * (((xx + 2 * yy).astype(int) % 5) < 2)
            + (dy - 0.45) * 0.55
        )
        t = np.digitize(l, (0.42, 0.86, 1.26))
        lab[m] = t[m]
        ed = m & ~(q <= rr + sc * 0.55 - 1.05) & (yy > py + rr * 0.15)
        lab[ed] = np.maximum(lab[ed], np.minimum(3, t[ed] + 1))
    for t in range(4):
        put(a, lab == t, c[t])
    m = lab >= 0
    e = nb(m) & ~m
    put(a, e, c[4])
    return a


def bong(p, cx, cy, rx, ry):
    p.oval(cx, cy, rx, ry, col="#2f7a4a", k=0.45)


def bui(kind="xanh", seed=2, w=24, h=16):
    return cay(
        kind, seed, w, h * 4 // 3, [(0, 0.42, 0.5), (-0.5, 0.62, 0.42), (0.5, 0.62, 0.42), (0, 0.76, 0.46)], False
    )


# ---------------------------------------------------------------- the farmhouse
def nha(w=124, h=80):
    a = np.zeros((h, w, 4), np.uint8)
    cx = w // 2
    ink = "#5c2433"

    def R(x, y, ww, hh, c):
        a[max(0, y) : y + hh, max(0, x) : x + ww, :3] = C(c)
        a[max(0, y) : y + hh, max(0, x) : x + ww, 3] = 255

    def B(x, y, ww, hh, c, k=ink):
        R(x, y, ww, hh, k)
        R(x + 1, y + 1, ww - 2, hh - 2, c)

    B(9, 36, w - 18, 34, "#fff2d0")
    R(10, 37, w - 20, 5, "#d9b884")
    R(10, 42, w - 20, 1, "#eed5a6")
    B(9, 62, w - 18, 9, "#c9bfc0")
    for x in range(10, w - 10, 10):
        R(x, 63, min(9, w - 10 - x), 1, "#ece4e2")
        R(min(x + 9, w - 11), 63, 1, 7, "#9a8f9c")
    for x in (9, w - 15):
        B(x, 36, 6, 35, "#c98348")
        R(x + 1, 37, 1, 33, "#eeb478")
        R(x + 4, 37, 1, 33, "#985532")
    # door with two leaves, red couplets on both posts
    B(cx - 16, 41, 32, 30, "#a35d34")
    for s in (-1, 1):
        x = cx - 14 if s < 0 else cx
        B(x, 43, 14, 28, "#d08a4e")
        R(x + 1, 44, 1, 26, "#f0b878")
        R(x + 12, 44, 1, 26, "#a9643a")
        B(x + 3, 46, 8, 9, "#ffe9a8", "#7a442f")
        R(x + 6, 47, 2, 7, "#a9643a")
        R(x + 4, 50, 6, 1, "#a9643a")
        B(x + 3, 59, 8, 8, "#bd7440", "#8a5033")
    R(cx - 3, 57, 2, 3, "#ffd24d")
    R(cx + 1, 57, 2, 3, "#ffd24d")
    for x in (cx - 23, cx + 17):
        B(x, 43, 6, 22, "#ee4e40", "#8f2f38")
        [R(x + 2, y, 2, 2, "#ffe07a") for y in (46, 50, 54, 58, 61)]
    for x in (16, w - 37):
        B(x - 1, 44, 23, 16, "#4d9c74", "#2c5a4c")
        B(x + 5, 44, 11, 16, "#aee4f8", "#2c5a4c")
        R(x + 10, 45, 1, 14, "#fff6de")
        R(x + 6, 51, 9, 1, "#fff6de")
        R(x + 6, 45, 3, 2, "#e8faff")
        for y in (47, 50, 53, 56):
            R(x + 1, y, 3, 1, "#7cc49a")
            R(x + 17, y, 3, 1, "#7cc49a")
        B(x - 2, 59, 25, 5, "#c98348", "#6b3a2c")
        for i, c in enumerate(("#f48eb0", "#ffffff", "#fbce50", "#f48eb0", "#ffffff", "#f2543f")):
            R(x + i * 4 - 1, 56, 3, 3, c)
            R(x + i * 4, 57, 1, 1, "#fbce50" if c == "#ffffff" else "#fff2a8")
            R(x + i * 4 - 1, 59, 3, 1, "#42a04a")
    B(5, 69, w - 10, 6, "#ddd3cf", "#6d5c6a")
    R(6, 70, w - 12, 1, "#fbf5ee")
    B(cx - 19, 72, 38, 7, "#ddd3cf", "#6d5c6a")
    R(cx - 18, 73, 36, 1, "#fbf5ee")
    R(cx - 18, 77, 36, 1, "#b3a6ac")
    y0, y1 = 9, 39
    yy, xx = np.mgrid[0:h, 0:w]
    t = np.clip((yy - y0) / (y1 - y0), 0, 1)
    hw = (cx - 18) + 17.5 * t**1.5
    m = (np.abs(xx - cx + 0.5) <= hw) & (yy >= y0) & (yy < y1)
    m &= ~((yy >= y1 - 4) & (np.abs(xx - cx + 0.5) > cx - 7))
    row = (yy - y0) // 5
    fy = (yy - y0) % 5
    fx = (xx + row * 4) % 8
    put(a, m, "#ee6a4a")
    put(a, m & (fy == 0) & (fx > 0) & (fx < 6), "#ffa67c")
    put(a, m & (fx == 1) & (fy < 3), "#ffa67c")
    put(a, m & (fx == 7) & (fy < 4), "#c9483e")
    put(a, m & (fy == 4), "#a93a3c")
    put(a, m & (fy == 4) & ((fx < 1) | (fx > 6)), "#c9483e")
    put(a, m & (fy == 3) & ((fx == 0) | (fx == 6)), "#c9483e")
    r = rng(4)
    for k_ in range(8):
        k = int(r.integers(1, 5))
        q = int(r.integers(3, 13)) * 8 - k * 4
        put(a, m & (row == k) & (xx >= q + 1) & (xx < q + 7) & (fy < 3) & (fy > 0), "#e05c48" if k_ % 2 else "#f88a62")
    e = nb(m) & ~m
    put(a, e, ink)
    B(7, y1 - 1, w - 14, 4, "#a8683e")
    R(8, y1, w - 16, 1, "#d9985e")
    B(17, 4, w - 34, 8, "#d8574a")
    R(18, 5, w - 36, 2, "#ffb48c")
    R(18, 9, w - 36, 2, "#a93a3c")
    for x in range(22, w - 22, 8):
        R(x, 5, 1, 6, "#a93a3c")
    for s in (0, 1):
        cur = spr(
            """
####....
#ir#....
#iir#...
.#irr###
.#rrrrr#
..#RRRR#
...#####
""",
            dict(PAL, **{"#": ink, "i": "#ffb48c", "r": "#d8574a", "R": "#a93a3c"}),
        )
        q = flip(cur) if s else cur
        x = w - 20 if s else 12
        z = q[..., 3] > 0
        a[2:9, x : x + 8][z] = q[z]
    return a


if __name__ == "__main__":
    p = Pix(w=320, h=180)
    grass(p)
    path(p, [(0, 78, 320, 18), (150, 60, 20, 30)])
    soil(p, [(64, 104, 170, 90)])
    water(p, [(256, 110, 90, 90)])
    p.blit(nha(), 98, -12)
    bong(p, 34, 66, 18, 5)
    p.blit(cay("xanh", 1), 12, 18)
    bong(p, 282, 66, 18, 5)
    p.blit(cay("dao", 2), 260, 18)
    p.blit(cay("non", 3, 36, 42), 40, 24)
    p.blit(cay("dam", 5, 48, 56), -16, 100)
    for i in range(3):
        for j in range(3):
            p.blit(S["datuot" if j < 2 else "dat"], 80 + 16 * i, 112 + 16 * j)
            p.blit(S["datuot"], 144 + 16 * i, 112 + 16 * j)
            p.blit(S["c_bapcai"], 144 + 16 * i, 112 + 16 * j - 1)
            p.blit(S["c_dau"], 80 + 16 * i, 112 + 16 * j + 1)
    p.blit(S["nd_trai"], 196, 120)
    p.blit(S["da"], 204, 150)
    p.blit(S["gocay"], 216, 112)
    p.blit(S["canh"], 214, 132)
    p.blit(S["co1"], 66, 160)
    p.blit(S["co2"], 234, 96)
    p.blit(S["gieng"], 64, 56)
    p.blit(S["thung"], 224, 66)
    p.blit(S["homthu"], 206, 68)
    p.blit(S["danho"], 222, 164)
    for i in range(4):
        p.blit(S["rao"], 256 + 15 * i, 86)
    p.blit(bui("xanh"), 236, 88)
    p.out("out/t_e.png", 6)
