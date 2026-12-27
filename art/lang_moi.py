"""What the village gains in the fourth stage: the bridge, the guest house, three lodges, the hamlet across the river,
the island with its lighthouse, a cradle and the babies. Everything registers itself in NHA, VT and ND."""

from noi_that import *
from lang_nha import do_go, do_chum, do_xo, do_luoi, them

them("nha_khach", dict(w=116, roof="do", wall="trang", door=("hai", 0.5), wins=(0.2, 0.8), wink="tron", winc="#c8463c", lant=(0.34, 0.63)))
them("nghi_nui", dict(w=96, roof="nau", wall="go", door=("mot", 0.42), wins=(0.18,), wink="song", chim=0.76, extra=(do_go(0.6),)))
them("nghi_bien", dict(w=96, straw=True, hr=32, wall="tre", door=("rem", 0.5), doorc="#4f8ed0", wins=(0.2, 0.8), winc="#4f8ed0", lant=(0.34, 0.63)))
them("nghi_che", dict(w=96, roof="luc", wall="trang", door=("vom", 0.5), wins=(0.2, 0.8), wink="tron", lant=(0.32, 0.65)))
them("nha_dau", dict(w=100, roof="hong", wall="vang", door=("mot", 0.34), wins=(0.72,), wink="hoa", winc="#b84a6a", extra=(do_chum(0.48, 2),)))
them("nha_phu", dict(w=92, straw=True, hr=32, wall="go", door=("mot", 0.5), wins=(0.2, 0.8), winc="#f0b43c", lant=(0.33,)))
them("nha_muoi", dict(w=92, straw=True, hr=32, wall="da", door=("mot", 0.36), wins=(0.72,), winc="#ff8a6a", extra=(do_xo(0.5, "#ff8a6a"),)))


def hai_dang(w=66, h=150):
    """The lighthouse: a white tower with two red bands, a glass room and a red cap."""
    b = Be(w, h)
    c = w // 2
    for y in range(40, h - 10):
        t = (y - 40) / (h - 50)
        r = int(13 + 8 * t)
        red = 58 <= y < 74 or 96 <= y < 114
        base = ("#f6f2f4", "#d8ccd6", "#b8a8ba") if not red else ("#ee6a5a", "#c8463c", "#942f38")
        b.R(c - r - 1, y, 2 * r + 2, 1, "#6d5c6a")
        b.R(c - r, y, 2 * r, 1, base[0])
        b.R(c + r // 3, y, r - r // 3, 1, base[1])
        b.R(c + r - 4, y, 4, 1, base[2])
    for y in (52, 82, 122):
        b.B(c - 4, y, 7, 9, "#7cc8f0", "#4e4058") if y != 122 else None
    b.B(c - 18, 34, 36, 7, "#8a7a88", "#4e4058")
    [b.R(x, 26, 1, 8, "#4e4058") for x in range(c - 17, c + 18, 5)]
    b.R(c - 17, 26, 35, 1, "#4e4058")
    b.B(c - 10, 16, 20, 19, "#ffe99a", "#4e4058")
    b.R(c - 8, 18, 4, 15, "#fff8d8")
    b.R(c + 2, 18, 1, 16, "#8a7a88")
    for i in range(12):
        b.R(c - 13 + i, 15 - i, 26 - 2 * i, 1, "#c8463c" if i else "#6d1f2c")
        b.R(c - 13 + i, 15 - i, 4, 1, "#ee6a5a")
    b.B(c - 1, 0, 3, 5, "#ffd24d", "#8a5a1c")
    b.B(c - 27, h - 12, 54, 8, "#ddd3cf", "#6d5c6a")
    b.B(c - 14, h - 8, 28, 7, "#ddd3cf", "#6d5c6a")
    cua(b, "vom", c - 9, h - 36, 18, 28, "#4f86d8")
    return b.a, c


NHA["hai_dang"] = (*hai_dang(), None)


def van_cau(b, x0, x1, y, h, r=None):
    """Planks from x0 to x1; r = some of them are missing."""
    for i in range(x0, x1, 6):
        if r is not None and r.random() < 0.35:
            continue
        k = 0 if r is None else int(r.integers(-2, 3))
        b.R(i, y + k - 1, 6, h + 2, "#5a352c")
        b.R(i, y + k, 5, h, "#d9985e")
        b.R(i, y + k, 1, h, "#f0c08a")
        b.R(i + 4, y + k, 1, h, "#b87846")
        b.R(i + 2, y + k + 2, 1, 1, "#7a442f")
        b.R(i + 2, y + k + h - 3, 1, 1, "#7a442f")


def cau(gay):
    b = Be(152, 66)
    r = rng(5)
    if gay:  # two stumps, and posts standing alone in the water
        van_cau(b, 2, 38, 8, 46, r)
        van_cau(b, 120, 150, 8, 46, r)
        for x, y in ((48, 14), (48, 44), (74, 20), (74, 50), (104, 12), (104, 42)):
            b.B(x, y, 6, 13, "#8a5a3c", "#4e2c2c")
            b.R(x + 1, y + 1, 4, 3, "#c89464")
            b.R(x - 2, y + 13, 10, 2, "#c8ecff")
        return b.a
    b.R(2, 56, 148, 5, "#3a6ea8")
    van_cau(b, 1, 151, 6, 50)
    for y in (0, 50):
        for x in range(1, 150, 24):
            b.B(x, y, 5, 14, "#a8683e", "#5a352c")
        b.B(1, y + 3, 150, 4, "#c98348", "#5a352c")
        b.R(2, y + 4, 148, 1, "#eeb478")
    return b.a


VT["cau_gay"], VT["cau_moi"] = cau(True), cau(False)

for m in range(4):  # mulberry bushes: berries in spring and summer
    a = np.repeat(np.repeat(VT[f"bui1.{m}"], 1, 0), 1, 1).copy()
    if m < 2:
        r = rng(9)
        g_ = np.argwhere((a[..., 1] > 120) & (a[..., 3] > 0))
        for y, x in g_[r.choice(len(g_), 9, replace=False)]:
            a[y : y + 2, x : x + 2, :3] = C(("#8a2f6a", "#c84a7a")[int(r.integers(2))])
    VT[f"cay_dau.{m}"] = a


def o_muoi():
    """A salt pan: a clay rim, a finger of water, white heaps."""
    b = Be(58, 34)
    b.B(0, 0, 58, 34, "#c49a6c", "#8a6a48")
    b.R(3, 3, 52, 28, "#8a6a48")
    b.R(4, 4, 50, 26, "#bfe6f4")
    r = rng(3)
    [b.R(int(r.integers(5, 46)), int(r.integers(5, 28)), int(r.integers(3, 8)), 1, "#e8f8ff") for _ in range(16)]
    for x, y in ((14, 20), (30, 14), (43, 23)):
        for i, w in enumerate((3, 7, 11, 13)):
            b.R(x - w // 2, y - 6 + i * 2, w, 2, ("#ffffff", "#f8f4fa", "#e4dcea", "#c8bccf")[i])
    return b.a


VT["o_muoi"] = o_muoi()

ND["noi_em_be"] = spr(
    """
...........................
#####.................#####
#bbbc#...............#bbbc#
#b#c#.................#b#c#
#b#c###################b#c#
#b#cwwwwwwwwwwwwwwwwwwwb#c#
#b#cwWwwwwwwwwwwwwwwwWwb#c#
#b#crrrrrrrrrrrrrrrrrrrb#c#
#b#crRrrRrrRrrRrrRrrRrrb#c#
#b#crrrrrrrrrrrrrrrrrrrb#c#
#b######################c#.
#b#b#b#b#b#b#b#b#b#b#b#bc#.
#b#b#b#b#b#b#b#b#b#b#b#bc#.
#b#b#b#b#b#b#b#b#b#b#b#bc#.
#b#b#b#b#b#b#b#b#b#b#b#bc#.
#b######################c#.
#bbbbbbbbbbbbbbbbbbbbbbbc#.
.#c####################c#..
.##....................##..
""",
    dict(PAL, b="#e8b070", c="#a8683e", r="#9cc8f0", R="#ffffff", **{"#": "#5a352c"}),
)

BE = {}
MAU_BE = dict(nam=("#8cc4f4", "#5a94d4"), nu=("#f8a8c4", "#d8709c"))
NAM_ = """
..#####...
.#hhhhh#..
#hhssshh#.
#hsesesh#.
#ssssmss#.
.#tsssst#.
..######..
"""
BO = dict(
    trai=(
        "..#####.........\n.#hhhhh#........\n#hhhhhhh######..\n#sesshh#12222##.\n#sssshh#1222223#\n#tsssss#1222223#\n.#ssss#22222233#\n..####s#####s33#\n....#ss#...#ss#.\n....###....###..",
        "..#####.........\n.#hhhhh#........\n#hhhhhhh######..\n#sesshh#12222##.\n#sssshh#1222223#\n#tsssss#1222223#\n.#ssss#22222233#\n..####s####3s3#.\n...#ss#...#ss#..\n...###....###...",
    ),
    xuong=(
        "..######..\n.#hhhhhh#.\n#hhhhhhhh#\n#hsssssh##\n#sessses#.\n#ssssmss#.\n#tsssst##.\n.######s#.\n#ss1222ss#\n.##2222##.\n...####...",
        "..######..\n.#hhhhhh#.\n#hhhhhhhh#\n##hsssssh#\n.#sessses#\n.#ssssmss#\n.##tsssst#\n.#s######.\n#ss2221ss#\n.##2222##.\n...####...",
    ),
    len=(
        "..######..\n.#122223#.\n#12222223#\n#12222223#\n.#hhhhhh#.\n#hhhhhhhh#\n#hhhhhhhh#\n#hhhhhhkh#\n.#hhhhkk#.\n#s######s#\n.#......#.",
        "...####...\n..#1223#..\n.#122223#.\n#12222223#\n.#hhhhhh#.\n#hhhhhhhh#\n#hhhhhhhh#\n#hhhhhhkh#\n.#hhhhkk#.\n.#s####s#.\n..#....#..",
    ),
)
for sx, (c1, c2) in MAU_BE.items():
    P_ = dict(PAL, h="#6a4a3a", k="#4a3028", s="#ffe0c0", t="#f8a08c", e="#2f1c30", m="#c84a50", **{"1": mix(c1, "#ffffff", 0.5), "2": c1, "3": c2, "#": "#40283c"})
    BE[f"em_be.{sx}"] = spr(NAM_, P_)  # its head on the pillow of the cradle
    for d, fs in BO.items():
        for i, f in enumerate(fs):
            BE[f"be_bo.{sx}.{d}.{i}"] = spr(f, P_)

for sx in MAU_BE:  # the cradle with somebody in it
    g_ = ND["noi_em_be"].copy()
    q_ = BE[f"em_be.{sx}"]
    h_, w_ = q_.shape[:2]
    m_ = q_[..., 3] > 0
    g_[1 : 1 + h_, 8 : 8 + w_][m_] = q_[m_]
    ND[f"noi_em_be.{sx}"] = g_
