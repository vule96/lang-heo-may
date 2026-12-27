"""The painted map of the village that hangs beside the calendar, in four seasons: lang.0.png to lang.3.png, and lang.json with
the place of every name."""

import json

import ve_dat
from ve_dat import *


def x2(a):
    return np.repeat(np.repeat(a, 2, 0), 2, 1)


# place: icon, name, x, y (0..1 on the map)
MAP = [
    ("m_nha", "Nông trại", 0.135, 0.62),
    ("m_rung", "Rừng", 0.10, 0.30),
    ("m_mo", "Mỏ Thác", 0.285, 0.135),
    ("m_nong", "Suối nóng", 0.475, 0.15),
    ("m_ho", "Hồ Gương", 0.685, 0.15),
    ("m_che", "Đồi chè", 0.885, 0.32),
    ("m_cua", "Xưởng mộc", 0.265, 0.41),
    ("m_ren", "Lò rèn", 0.375, 0.60),
    ("ga", "Trại gà", 0.215, 0.83),
    ("m_bo", "Trại bò", 0.40, 0.845),
    ("m_dinh", "Đình làng", 0.565, 0.42),
    ("m_sach", "Thư viện", 0.705, 0.40),
    ("m_quay", "Tạp hóa", 0.70, 0.64),
    ("m_thuoc", "Phòng khám", 0.86, 0.60),
    ("noi", "Quán Ba Nồi", 0.545, 0.70),
    ("m_thuyen", "Bến thuyền", 0.80, 0.86),
]
RIVER = [
    (0.285, 0.16),
    (0.33, 0.27),
    (0.42, 0.37),
    (0.455, 0.50),
    (0.46, 0.62),
    (0.52, 0.83),
    (0.62, 0.92),
    (0.70, 1.02),
]
nhaI = """
...#######...
..#iirrrrR#..
.#iirrrrrrR#.
#irrrrrrrrrR#
#RRRRRRRRRRR#
.###########.
.#wWWWWWWWx#.
.#wq#WWWWWx#.
.#wqqWWWWWx#.
.#wqqWWWWWx#.
.###########.
"""


def ngoi(n, roof, em=None):
    a, b, c = roof
    q = d("n_" + n, nhaI, {"i": a, "r": b, "R": c}).copy()
    if em:
        e = spr(em, PAL)
        z = e[..., 3] > 0
        h, w = e.shape[:2]
        q[6 + (4 - h) // 2 : 6 + (4 - h) // 2 + h, 6 + (4 - w) // 2 : 6 + (4 - w) // 2 + w][z] = e[z]
    S["n_" + n] = q


RD, BR, DK, YL, BL, GN, OR, PK = (
    ("#ffa67c", "#ee5a44", "#b43044"),
    ("#d9985e", "#b0703e", "#7a442f"),
    ("#a8a4b8", "#6e6a84", "#45425c"),
    ("#fff0a0", "#f2c14e", "#c98a34"),
    ("#a8dcff", "#4f9fe0", "#2f66ac"),
    ("#c4f08c", "#58b852", "#2f7a48"),
    ("#ffd08c", "#f28f3c", "#b8582c"),
    ("#ffd0dc", "#f07ca0", "#b04c78"),
)
ngoi("nha", RD)
ngoi("cua", BR, "ab#c\nbc#q")
ngoi("ren", DK, "###.\n.#..\n###.")
ngoi("gatrai", YL, ".r..\n#w.w\n.ww.")
ngoi("botrai", ("#ff9a80", "#c8443e", "#8a2c3a"), "#..#\n#ww#\n.TT.")
ngoi("sach", BL, "VwVw\nVwVw\nVVVV")
ngoi("quay", OR, "YrYr\n.rr.")
ngoi("thuoc", ("#ffffff", "#e4ecf0", "#a8b8c8"), ".GG.\nGGGG\n.GG.")
ngoi("noi", GN, "#..#\ncccc\n.cc.")
d(
    "n_dinh",
    """
#...............#
##..#########..##
#r##iirrrrrrR##R#
.#iirrrrrrrrrRR#.
..#RRRRRRRRRRR#..
.##iirrrrrrrrR##.
#iirrrrrrrrrrrRR#
##RRRRRRRRRRRRR##
..#############..
..#Yq#Yqqq#Yq#Y#.
..#Yq#Yqqq#Yq#Y#.
..#Yq#Yqqq#Yq#Y#.
.################
.#222222222222x#.
.###############.
""",
    {"i": "#ff9a80", "r": "#d0483e", "R": "#8f2f38"},
)
d(
    "n_mo",
    """
.....####.....
...##2223##...
..#12222333#..
.#122####333#.
.#12#vvvv#33#.
#122#vvvv#333#
#22#ab##ab#33#
#22#ab##ab#33#
##############
""",
)
d(
    "n_nong",
    """
...w...w.....
....w...w....
...w...w.....
..#########..
.#2uuuuuuu3#.
#2uUuUuUUuu3#
#2UuUUuUuUU3#
.#3UUUUUUU3#.
..#########..
""",
    {"w": "#ffffff"},
)
d(
    "n_thuyen",
    """
.....#w#.....
.....#ww#....
.....#www#...
.....#wwx#...
.....#wwxx#..
.....#wxxx#..
.....#####...
##...#c#...##
#ab#######bc#
.#abbbbbbbc#.
..#cccccqq#..
...#######...
""",
)
W_, H_ = 340, 286
k = Pix(w=W_, h=H_)
grass(k, 33)
r = rng(2)
XY = lambda u, v: (int(12 + u * (W_ - 26)), int(26 + v * (H_ - 44)))
yy, xx = np.mgrid[0:H_, 0:W_]


def noi_(m, a, b, rad):
    n = int(max(abs(b[0] - a[0]), abs(b[1] - a[1]), 1))
    for i in range(n + 1):
        x, y = a[0] + (b[0] - a[0]) * i / n, a[1] + (b[1] - a[1]) * i / n
        x0, x1, y0, y1 = [int(max(0, v)) for v in (x - rad - 2, x + rad + 3, y - rad - 2, y + rad + 3)]
        m[y0:y1, x0:x1] |= np.hypot(xx[y0:y1, x0:x1] - x, yy[y0:y1, x0:x1] - y) <= rad


pos = {l: XY(u, v) for _, l, u, v in MAP}
road = np.zeros((H_, W_), bool)
hub = {"A": XY(0.265, 0.54), "B": XY(0.60, 0.54), "C": XY(0.70, 0.52)}
for a, b in (
    ("Nông trại", "A"),
    ("Xưởng mộc", "A"),
    ("Lò rèn", "A"),
    ("Trại gà", "A"),
    ("Trại bò", "Lò rèn"),
    ("Lò rèn", "B"),
    ("Đình làng", "B"),
    ("B", "C"),
    ("Thư viện", "C"),
    ("Tạp hóa", "C"),
    ("Phòng khám", "C"),
    ("Quán Ba Nồi", "B"),
    ("Tạp hóa", "Bến thuyền"),
    ("Xưởng mộc", "Mỏ Thác"),
    ("Mỏ Thác", "Suối nóng"),
    ("Đình làng", "Hồ Gương"),
    ("Thư viện", "Đồi chè"),
    ("Xưởng mộc", "Rừng"),
):
    noi_(road, hub.get(a) or pos[a], hub.get(b) or pos[b], 3.2)
k.rect(0, 0, W_, 30, "#aee6fa")
k.rect(0, 18, W_, 12, "#d2f4fc")
for x, hh in ((4, 36), (56, 28), (104, 34), (150, 26), (196, 36), (246, 30), (296, 36), (334, 28)):
    for y in range(hh):
        w = int(y * 0.95) + 1
        k.rect(x + 10 - w, y + 2, 2 * w, 1, "#c2cdec")
for x, hh in ((-14, 48), (34, 40), (78, 52), (126, 40), (168, 50), (218, 42), (264, 52), (308, 40)):
    for y in range(hh):
        w = int(y * 0.80) + 1
        k.rect(x + 28 - w, y - 4, w, 1, "#b4c0e4")
        k.rect(x + 28, y - 4, w, 1, "#7c88b8")
        if y < 14 + (x % 3) * 2:
            k.rect(x + 28 - w, y - 4, w, 1, "#ffffff")
            k.rect(x + 28, y - 4, max(1, w - 2), 1, "#d4dcf4")
        k.px(x + 28 - w - 1, y - 4, "#56608e")
        k.px(x + 28 + w, y - 4, "#56608e")
road = fringe(road)
k.fill(road, "#f6e2ac")
e = nb(road) & ~road
e[:40] = False
k.fill(e, GR["D"])
riv = np.zeros((H_, W_), bool)
q = [XY(u, v) for u, v in RIVER]
for a, b in zip(q, q[1:]):
    noi_(riv, a, b, 6)
sea = ((xx - W_ - 10) / 118.0) ** 2 + ((yy - H_ - 16) / 104.0) ** 2 < 1
sand = ((xx - W_ - 10) / 130.0) ** 2 + ((yy - H_ - 16) / 116.0) ** 2 < 1
k.fill(sand, "#f8e6b0")
k.fill(nb(sand) & ~sand, "#d0ac64")
wt = riv | sea
k.fill(nb(wt) & ~wt & ~sand, "#3f8a4c")
k.fill(wt, "#5cb4ee")
k.fill(sea & ~sh(sea, 0, 2), "#ffffff")
k.fill(sea & ~sh(sea, 2, 0), "#ffffff")
for _ in range(420):
    x, y = int(r.integers(0, W_ - 8)), int(r.integers(30, H_ - 2))
    if wt[y, x] and wt[y, x + 7]:
        k.rect(x, y, 5, 1, "#b0e0ff")
bx, by = XY(0.462, 0.545)
k.rect(bx - 13, by - 6, 27, 13, "#5a352c")
k.rect(bx - 12, by - 5, 25, 11, "#d9985e")
[k.rect(bx - 12 + i, by - 5, 1, 11, "#985532") for i in range(4, 25, 5)]
lx, ly = pos["Hồ Gương"]
lk = ((xx - lx) / 32.0) ** 2 + ((yy - ly - 2) / 18.0) ** 2 <= 1
k.fill(nb(lk) & ~lk, "#3f8a4c")
k.fill(lk, "#5cb4ee")
[k.rect(lx + a, ly + b, 9, 1, "#c8ecff") for a, b in ((-20, -6), (6, 8), (-4, -12), (12, -3), (-22, 6))]
hx, hy = pos["Đồi chè"]
hl = (((xx - hx) / 30.0) ** 2 + ((yy - hy - 12) / 30.0) ** 2 <= 1) & (yy <= hy + 16)
k.fill(nb(hl) & ~hl, "#256f48")
z = np.sqrt(((xx - hx) / 30.0) ** 2 + ((yy - hy - 12) / 30.0) ** 2)
k.fill(hl, "#58b852")
k.fill(hl & ((z * 9).astype(int) % 2 == 0), "#2f8a48")
k.fill(hl & ((z * 9).astype(int) % 2 == 1) & (yy < hy), "#8fd860")
D = []
occ = [pos[l] for l in pos]


def cay2(x, y, t):
    D.append((y, cay(t, int(r.integers(99)), 20, 22), x - 10, y - 21))


for _ in range(150):
    u, v = r.random(), r.random()
    x, y = int(4 + u * (W_ - 10)), int(48 + v * (H_ - 52))
    rung = u < 0.22 and v < 0.42
    if not rung and r.random() < 0.72:
        continue
    if (
        road[max(0, y - 6) : y + 3, max(0, x - 8) : x + 8].any()
        or wt[max(0, y - 8) : y + 4, max(0, x - 9) : x + 9].any()
        or sand[y - 1, min(W_ - 1, x)]
        or hl[max(0, y - 6) : y + 3, max(0, x - 8) : x + 8].any()
        or lk[max(0, y - 6) : y + 3, max(0, x - 8) : x + 8].any()
    ):
        continue
    if any(abs(x - a) < (18 if rung else 28) and -14 < y - b < 26 for a, b in occ):
        continue
    cay2(x, y, "dao" if r.random() < 0.08 else r.choice(["xanh", "non", "dam", "xanh"]))
for i, (a, b, c_) in enumerate(
    ((246, 98, BL), (316, 150, YL), (94, 262, OR), (20, 160, GN), (224, 196, DK), (286, 206, PK), (130, 150, YL))
):
    s = d(
        f"n_ti{i}",
        """
..#####..
.#iirrR#.
#irrrrrR#
#########
.#WWWWx#.
.#Wq#Wx#.
.#######.
""",
        {"i": c_[0], "r": c_[1], "R": c_[2]},
    )
    s = x2(s)
    D.append((b + 7, s, a - 9, b - 7))
fx, fy = pos["Nông trại"]
k.rect(fx - 20, fy + 26, 41, 20, "#5a352c")
[
    (
        k.rect(fx - 19 + 8 * i, fy + 27, 7, 18, "#c98648"),
        k.rect(fx - 19 + 8 * i + 3, fy + 30, 1, 12, "#a86a3c"),
        [k.rect(fx - 19 + 8 * i + 2, fy + 30 + j * 5, 3, 2, "#58b852") for j in range(3)],
    )
    for i in range(5)
]
for a, b in ((112, 226), (132, 226), (112, 240), (132, 240)):
    k.rect(a, b, 18, 12, "#3f8a4c")
    k.rect(a + 1, b + 1, 16, 10, "#a8e0d8")
    [k.rect(a + 1, b + 2 + j * 3, 16, 1, "#7cc85c") for j in range(3)]
for n, l, dy in (
    ("n_mo", "Mỏ Thác", -6),
    ("n_nong", "Suối nóng", -2),
    ("n_nha", "Nông trại", -2),
    ("n_cua", "Xưởng mộc", -2),
    ("n_ren", "Lò rèn", -2),
    ("n_gatrai", "Trại gà", -2),
    ("n_botrai", "Trại bò", -2),
    ("n_sach", "Thư viện", -2),
    ("n_quay", "Tạp hóa", -2),
    ("n_thuoc", "Phòng khám", -2),
    ("n_noi", "Quán Ba Nồi", -2),
    ("n_dinh", "Đình làng", -6),
    ("n_thuyen", "Bến thuyền", -4),
):
    s = x2(S[n])
    x, y = pos[l]
    D.append((y + 12, s, x - s.shape[1] // 2, y - s.shape[0] // 2 + dy))
for y, a, x, yy_ in sorted(D, key=lambda t: t[0]):
    k.blit(a, x, yy_)


def seasons(a):
    """The same picture in spring, summer, autumn and winter."""
    for m in range(4):
        o = ve_dat.khac_mua(a, m)
        k = (o[..., 0].astype(np.int32) << 16) | (o[..., 1].astype(np.int32) << 8) | o[..., 2]
        for kind in ("xanh", "non", "dam", "dao"):
            for u, v in zip(T5[kind][0], T5[kind][m]):
                o[k == int(u[1:], 16)] = C(v)
        yield o


if __name__ == "__main__":
    for m, a in enumerate(seasons(k.a)):
        luu_png(a, f"../assets/lang.{m}.png")
    with open("../assets/lang.json", "w") as f:
        json.dump({n: [int(x), int(y)] for n, (x, y) in pos.items()}, f, ensure_ascii=False)
    print("lang", k.a.shape)
