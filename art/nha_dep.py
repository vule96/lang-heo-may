"""The buildings of the valley, each with a shape of its own. NHA_MOI[name] = f(season) -> (sprite, x of the door).
Run: nha_dep.py [season] ; writes /tmp/nha_dep.png with all of them."""

import sys

from bo_nha import *

NHA_MOI = {}


def nha_(f):
    NHA_MOI[f.__name__] = f
    return f


def khoi(b, x, w, G, h, rh, wall, pal, kieu="ong", mau=None, cot_="#b8703c", loe=12, du=8, mo=None, cong=True, noc=True, chan=True):
    """A plain block on the ground line G: wall h high, then whatever mo() adds to the wall, then the roof rh high over it."""
    tuong2(b, wall, x, G - h, w, h, mau, cot_, chan, 9)
    if mo:
        mo()
    mai_truoc(b, x - du, x + w + du, G - h - rh + 5, G - h + 5, pal, kieu, loe, noc, cong)


# ================================================================== làng Giữa
@nha_
def tap_hoa(m):
    """Bà Đong's shop: wide open front under a striped awning, a gable with a round window, crates and jars."""
    b = Nha(153, 132, m, 3)
    G = 122

    def mo():
        cua2(b, "rem", 92, G - 36, 20, 30, "#e8604a")
        cua2(b, "mo", 22, G - 38, 52, 26)
        b.B(18, G - 14, 60, 8, GO[1], "#6b3a2c")
        b.R(19, G - 13, 58, 1, GO[0])
        so2(b, "chop", 124, G - 32, 13, 13, "#e08a3c")

    khoi(b, 12, 130, G, 46, 40, "voi", "cam", mo=mo, mau="vang")
    tuong2(b, "voi", 30, G - 82, 42, 40, "vang", None, False, 0)
    so2(b, "tron", 42, G - 78, 18, 18, "#c98a50")
    mai_hoi(b, 22, 82, G - 58, G - 88, 14, "cam", "ong")
    mai_hien(b, 16, G - 42, 62, "#ee5a48", "#fff6e4", 11)
    bang(b, 90, G - 62, "chum")
    for i, k in enumerate(("ngo", "ot", "toi")):
        day_treo(b, 80 + i * 0, G - 34 + i * 0, k) if i == 0 else None
    day_treo(b, 116, G - 34, "ot")
    for x, c in ((14, "#e8604a"), (28, "#ffd24d"), (42, "#8cc85c"), (56, "#f0963c")):
        b.B(x, G - 8, 14, 9, GO[1], "#6b3a2c")
        for i in range(x + 1, x + 12, 4):
            b.B(i, G - 11, 4, 4, c, bac(c, -0.4))
            b.R(i + 1, G - 10, 1, 1, bac(c, 0.6))
    bac_them(b, 89, G - 2, 26)
    leo(b, [(140, G - 4), (143, G - 26), (138, G - 46)], ("#ff9c4c", "#ffd24d"), 5, seed=4)
    co_chan(b, 118, 140, G + 1, 5)
    return b.xong(102)


@nha_
def quan_ba_noi(m):
    """The tavern: two storeys, red lanterns, three pots smoking on the side stove."""
    b = Nha(171, 162, m, 5)
    G = 152
    ong_khoi2(b, 140, 48, 40)
    tuong2(b, "voi", 34, G - 96, 104, 44, "trang", "#a84c38", False, 8)  # upper floor
    for x in (48, 78, 108):
        so2(b, "song", x, G - 86, 18, 16)
    lan_can(b, 30, G - 62, 112, "#d8604a")

    def mo():
        cua2(b, "rem", 76, G - 38, 28, 32, "#d84838")
        so2(b, "vuong", 34, G - 34, 20, 15)
        so2(b, "vuong", 124, G - 34, 20, 15)

    khoi(b, 14, 146, G, 48, 22, "voi", "do", mau="trang", cot_="#a84c38", mo=mo, noc=False)
    mai_truoc(b, 24, 148, G - 130, G - 92, "do", "ong", 14)
    den_long(b, 62, G - 40)
    den_long(b, 112, G - 40)
    den_long(b, 26, G - 40, "#ffb03c")
    den_long(b, 150, G - 40, "#ffb03c")
    bang(b, 78, G - 66, "chum", 26, 22)
    for x, r in ((16, 0), (30, 1)):  # wine jars
        q = S.get("chum")
        b.B(x, G - 14, 13, 15, "#a85c3c", "#5a2c2c")
        b.R(x + 2, G - 12, 2, 10, "#d88c5c")
        b.B(x + 2, G - 17, 9, 4, "#e84c40" if r else "#f0e0c0", "#5a2c2c")
    bac_them(b, 73, G - 2, 34)
    day_treo(b, 116, G - 82, "ngo")
    return b.xong(90)


@nha_
def nha_truong_lang(m):
    """The mayor's house: long and low in the old way, five bays of lattice doors behind a porch, tiles gone mossy."""
    b = Nha(168, 116, m, 8)
    G = 106

    def mo():
        for x in (26, 54, 82, 110):
            cua2(b, "ban", x, G - 38, 24, 32, "#b86c40")

    khoi(b, 12, 144, G, 46, 46, "voi", "nau", mau="vang", cot_="#8c4c34", mo=mo, loe=16)
    reu_mai(b, 0.24)
    hien(b, 6, 162, G - 50, G - 38, G, "nau", "ong", 6, "#8c4c34")
    bang(b, 71, G - 56, "i_loa" if "i_loa" in S else "sach", 26, 20, "#ffe8a8")
    den_long(b, 32, G - 34)
    den_long(b, 128, G - 34)
    bac_them(b, 68, G - 2, 32, 2)
    for x in (18, 140):  # clipped shrubs in glazed pots
        b.B(x, G - 8, 12, 9, "#5c9cc0", "#2c4c68")
        b.R(x + 1, G - 7, 10, 1, "#a8dcf0")
        q = np.hypot(b.xx - x - 5.5, (b.yy - G + 14) * 1.05) <= 7
        tan(b, q, "dam", ("#ffd24d",), 0.3, x)
    return b.xong(84)


@nha_
def thu_vien(m):
    """The library: blue roof, a reading tower with a clock, tall windows, climbing roses round the door."""
    b = Nha(150, 158, m, 9)
    G = 148

    def mo():
        for x in (22, 48):
            so2(b, "vuong", x, G - 38, 18, 24)
        cua2(b, "vom", 82, G - 36, 20, 34, "#4c78b8")
        so2(b, "vuong", 118, G - 38, 18, 24)

    khoi(b, 12, 128, G, 48, 40, "voi", "xanh", mau="trang", cot_="#c98a50", mo=mo)
    tuong2(b, "voi", 70, G - 104, 44, 60, "trang", None, False, 0)
    q = np.hypot(b.xx - 91.5, b.yy - (G - 76)) <= 11  # the clock
    b.put(nb(nb(q)) | q, INK1)
    b.put(np.hypot(b.xx - 91.5, b.yy - (G - 76)) <= 11, "#c98a50")
    b.put(np.hypot(b.xx - 91.5, b.yy - (G - 76)) <= 9, "#fff8e4")
    for a_ in range(12):
        b.R(int(91.5 + 7 * math.cos(a_ * math.pi / 6)), int(G - 76 + 7 * math.sin(a_ * math.pi / 6)), 1, 1, "#6b3a2c")
    b.R(91, G - 82, 1, 7, INK1)
    b.R(91, G - 76, 5, 1, INK1)
    mai_hoi(b, 62, 122, G - 92, G - 120, 14, "xanh", "vay")
    b.R(91, G - 141, 2, 9, "#c98a50")  # a quill for a weather vane
    long_ = spr("......##\n....##w#\n..##ww#.\n.#wwb#..\n#wbb#...\n##b#....\n.##.....", {"#": INK1, "w": "#fffaf0", "b": "#8cc4f0"})
    b.dan(long_, 88, G - 146)
    bang(b, 80, G - 60, "sach", 24, 21)
    leo(b, [(76, G - 2), (74, G - 22), (80, G - 40), (92, G - 44), (106, G - 38), (110, G - 18)], ("#ff8cac", "#ffc4d4", "#ffffff"), 4.4, day=0.5, seed=3)
    bac_them(b, 78, G - 2, 28)
    co_chan(b, 14, 74, G + 1, 7)
    return b.xong(92)


@nha_
def phong_kham(m):
    """The clinic: white and jade, a round-headed door, glass jars in the window, drying herbs, a glass lean-to."""
    b = Nha(146, 118, m, 11)
    G = 108
    tuong2(b, "voi", 100, G - 34, 38, 34, "luc", None, True, 0)  # the herb room, all windows
    for x in (104, 116, 127):
        so2(b, "kinh", x, G - 28, 9, 18)
    m2 = b.da_giac((98, G - 48), (134, G - 48), (143, G - 32), (96, G - 32))
    b.put(m2, "#a8e0ec")
    b.put(m2 & ((b.xx + b.yy) % 17 < 3), "#e4fafc")
    b.put(m2 & ((b.xx - 98) % 11 == 0), "#f4fbf4")
    b.muc(m2)

    def mo():
        so2(b, "chop", 22, G - 34, 16, 15, "#4cb8a8", True)
        cua2(b, "vom", 52, G - 35, 18, 33, "#6cc4b4")
        so2(b, "tron", 80, G - 34, 16, 16, "#4cb8a8")

    khoi(b, 10, 96, G, 46, 38, "voi", "ngoc", mau="trang", cot_="#d8c8b8", mo=mo)
    q = np.hypot(b.xx - 60.5, b.yy - (G - 60)) <= 9
    b.put(nb(q) | q, INK1)
    b.put(q, "#ffffff")
    b.R(59, G - 66, 4, 13, "#3cac74")
    b.R(54, G - 61, 14, 4, "#3cac74")
    for x in (104, 114, 124):
        day_treo(b, x, G - 31, "la", 3)
    bac_them(b, 48, G - 2, 26)
    leo(b, [(12, G - 2), (10, G - 20), (14, G - 38)], ("#ffffff", "#fff0a0"), 4.6, seed=6)
    co_chan(b, 14, 48, G + 1, 7)
    return b.xong(61)


@nha_
def buu_tram(m):
    """The post office: green, a dovecote on the roof for the letter pigeons, a great red letter box."""
    b = Nha(122, 146, m, 13)
    G = 136

    def mo():
        cua2(b, "mot", 32, G - 36, 18, 31, "#5aa468")
        so2(b, "vuong", 68, G - 34, 30, 16, hoa=True)

    khoi(b, 12, 98, G, 46, 38, "voi", "luc", mau="luc", cot_="#a86c40", mo=mo)
    b.B(74, G - 112, 26, 34, "#fff2d0")  # dovecote
    phu(b, b.o(75, G - 111, 24, 32), "go", 75, G - 111, 32)
    for i in range(2):
        for j in range(2):
            x, y = 79 + i * 10, G - 104 + j * 12
            b.put(np.hypot(b.xx - x - 3, b.yy - y - 3) <= 3.6, INK1)
            b.R(x - 1, y + 6, 9, 2, GO[1])
    b.R(80, G - 105, 4, 3, "#ffffff")
    b.R(84, G - 104, 2, 1, "#f0a040")
    mai_hoi(b, 68, 106, G - 104, G - 122, 4, "luc", "vay")
    bang(b, 29, G - 60, "thu", 24, 20)
    b.B(100, G - 26, 16, 26, "#e0463c")  # letter box
    b.R(101, G - 25, 2, 22, "#ff8a74")
    b.R(113, G - 25, 2, 24, "#a82c38")
    b.B(98, G - 30, 20, 6, "#e0463c")
    b.R(99, G - 29, 18, 1, "#ff9c84")
    b.R(103, G - 20, 10, 2, "#5a1c28")
    b.B(104, G - 15, 8, 6, "#fff4dc")
    bac_them(b, 28, G - 2, 26)
    co_chan(b, 56, 98, G + 1, 8)
    return b.xong(41)


@nha_
def tiem_toc(m):
    """Chú Kéo's barber shop: pink, a mirror window, the turning striped pole, a scalloped awning."""
    b = Nha(120, 128, m, 15)
    G = 118

    def mo():
        cua2(b, "mot", 26, G - 36, 18, 31, "#ee88a4", "#a84c6c")
        so2(b, "kinh", 60, G - 36, 40, 22)

    khoi(b, 12, 96, G, 46, 26, "voi", "hong", mau="xanh", cot_="#fff0e8", mo=mo, noc=False)
    tuong2(b, "voi", 22, G - 84, 74, 26, "xanh", None, False, 0)
    for x in (32, 72):
        so2(b, "chop", x, G - 80, 13, 11, "#ee88a4")
    mai_hoi(b, 14, 104, G - 62, G - 98, 12, "hong", "vay")
    q = np.hypot(b.xx - 58.5, (b.yy - (G - 80)) * 1.0) <= 7
    b.put(nb(q) | q, INK1)
    b.put(q, "#fff8e8")
    b.dan(VAT["keo"] if "keo" in VAT else S["keo"], 51, G - 88) if ("keo" in VAT or "keo" in S) else None
    mai_hien(b, 56, G - 42, 48, "#ee88a4", "#ffffff", 9)
    b.B(8, G - 38, 9, 26, "#ffffff")  # the pole
    for i in range(0, 24, 8):
        z = b.o(9, G - 37, 7, 24) & (((b.yy + b.xx + i * 0) // 4) % 3 == 0)
        b.put(z, "#e0463c")
        z = b.o(9, G - 37, 7, 24) & (((b.yy + b.xx) // 4) % 3 == 1)
        b.put(z, "#4f8ed0")
    b.B(7, G - 42, 11, 5, "#ffd24d")
    b.B(7, G - 13, 11, 5, "#ffd24d")
    bac_them(b, 22, G - 2, 26)
    co_chan(b, 50, 106, G + 1, 9)
    return b.xong(35)


@nha_
def nha_det(m):
    """The weavers' house: a loft of looms with long windows, dyed cloth hung out over the side yard."""
    b = Nha(166, 136, m, 17)
    G = 126

    def mo():
        so2(b, "vuong", 24, G - 36, 22, 17)
        cua2(b, "rem", 62, G - 37, 22, 31, "#8f68b8")

    tuong2(b, "voi", 20, G - 84, 76, 42, "tim", "#8a5a9c", False, 8)
    for x in (30, 51, 72):
        so2(b, "song", x, G - 74, 16, 17)
    khoi(b, 12, 92, G, 46, 16, "voi", "tim", mau="tim", cot_="#8a5a9c", mo=mo, noc=False)
    mai_truoc(b, 10, 106, G - 114, G - 80, "tim", "vay", 13)
    b.R(104, G - 60, 58, 2, GO[2])  # drying poles
    b.B(106, G - 64, 4, 64, GO[1], "#6b3a2c")
    b.B(156, G - 64, 4, 64, GO[1], "#6b3a2c")
    b.R(104, G - 38, 58, 2, GO[2])
    for i, (x, c, n) in enumerate(((112, "#4f7ec8", 40), (122, "#e85c7c", 34), (132, "#ffc84c", 42), (142, "#58ac84", 36), (150, "#9c68c0", 40))):
        y0 = G - 58
        for q in range(9):
            w_ = int(1.2 * math.sin((q + i * 3) * 0.9))
            b.R(x + q - 1, y0, 1, n + w_, (bac(c, 0.35), c, c, bac(c, 0.2), c, bac(c, -0.18), c, c, bac(c, -0.3))[q])
        b.R(x - 1, y0 + n - 7, 9, 2, bac(c, 0.6))
        b.R(x - 1, y0 + n - 4, 9, 1, bac(c, 0.6))
        z = b.o(x - 1, y0, 9, n + 1) & (b.a[..., 3] > 0)
        b.put(nb(z) & ~z & (b.a[..., 3] == 0), INK1)
    b.B(112, G - 12, 16, 13, "#6b4c3c", "#3c2828")  # dye vats
    b.R(114, G - 10, 12, 4, "#4f7ec8")
    b.B(134, G - 12, 16, 13, "#6b4c3c", "#3c2828")
    b.R(136, G - 10, 12, 4, "#e85c7c")
    bang(b, 60, G - 64, "len_cuu", 26, 21)
    bac_them(b, 59, G - 2, 28)
    return b.xong(73)


@nha_
def nha_que(m):
    """The fortune teller's: narrow and tall under a crooked violet roof, a crescent on top, star lanterns."""
    b = Nha(108, 142, m, 19)
    G = 132

    def mo():
        so2(b, "tron", 18, G - 36, 17, 17, "#6a4a92")
        cua2(b, "rem", 45, G - 38, 20, 32, "#6a4a92")
        so2(b, "tron", 74, G - 36, 17, 17, "#6a4a92")

    khoi(b, 12, 84, G, 48, 26, "voi", "tim", mau="tim", cot_="#6a4a92", mo=mo, noc=False)
    tuong2(b, "voi", 30, G - 90, 48, 30, "tim", None, False, 0)
    so2(b, "tron", 45, G - 88, 18, 18, "#ffd24d")
    mai_hoi(b, 22, 86, G - 66, G - 112, 12, "tim", "vay")
    q = (np.hypot(b.xx - 54, b.yy - 9) <= 7) & (np.hypot(b.xx - 57, b.yy - 7.5) > 5.4)
    b.put(nb(q), INK1)
    b.put(q, "#ffd24d")
    for x, c in ((37, "#ffd24d"), (71, "#ffd24d")):
        b.R(x + 3, G - 42, 1, 4, "#5a352c")
        st = b.da_giac((x + 3, G - 39), (x + 5, G - 34), (x + 9, G - 33), (x + 6, G - 30), (x + 7, G - 26), (x + 3, G - 28), (x, G - 26), (x + 1, G - 30), (x - 2, G - 33), (x + 2, G - 34))
        b.put(nb(st) & ~st, INK1)
        b.put(st, c)
    bang(b, 43, G - 60, "cau_xem", 24, 21)
    bac_them(b, 42, G - 2, 26)
    leo(b, [(14, G - 2), (11, G - 18), (15, G - 34)], ("#b48cf0", "#ffffff"), 4.4, "dam", seed=8)
    return b.xong(55)


@nha_
def nha_ba_voi(m):
    """Bà Vối's tea stall: a thatched hut open on one side, bamboo walls, a stove with kettles, low stools."""
    b = Nha(116, 104, m, 21)
    G = 96

    def mo():
        cua2(b, "manh", 48, G - 37, 20, 31, "#e0c070")
        so2(b, "song", 22, G - 32, 16, 13)
        cua2(b, "mo", 78, G - 32, 22, 20)
        b.B(74, G - 14, 30, 7, "#e0c070", "#6b4a2c")
        b.R(75, G - 13, 28, 1, "#fff0b0")

    khoi(b, 12, 92, G, 42, 46, "phen", "rom", "rom", mau="tre", cot_="#a0783c", mo=mo, loe=15, du=9, chan=False)
    nen_nha(b, 10, G - 6, 96, 7)
    for x in (78, 88, 97):  # kettles and cups on the counter
        b.B(x, G - 19, 6, 6, "#7c5c4c", "#3c2828")
        b.R(x + 1, G - 18, 2, 1, "#c09c84")
    day_treo(b, 42, G - 35, "la", 4)
    day_treo(b, 72, G - 35, "toi", 4)
    leo(b, [(20, G - 70), (34, G - 76), (50, G - 74)], ("#ffe04c",), 5, seed=12, day=0.3)  # a gourd creeping over the thatch
    if m != 3:
        for x, y in ((28, G - 70), (44, G - 71)):
            b.B(x, y, 6, 8, "#a8d068", "#4c7038")
            b.R(x + 1, y + 1, 1, 4, "#dcf0a0")
    bac_them(b, 45, G - 2, 26, 1)
    return b.xong(58)


@nha_
def nha_khach(m):
    """The guest house by the communal hall: a gallery all along, a moon door, musicians' lanterns."""
    b = Nha(150, 116, m, 23)
    G = 106

    def mo():
        so2(b, "song", 22, G - 36, 20, 17)
        so2(b, "song", 104, G - 36, 20, 17)
        cua2(b, "ban", 60, G - 38, 28, 32, "#b05c3c")

    khoi(b, 12, 126, G, 46, 42, "voi", "do", "vay", mau="hong", cot_="#a84c38", mo=mo, loe=15)
    hien(b, 6, 144, G - 48, G - 37, G, "do", "vay", 5, "#a84c38", lan=(0, 3))
    den_long(b, 48, G - 33)
    den_long(b, 94, G - 33)
    bac_them(b, 58, G - 2, 32)
    return b.xong(74)


# ================================================================== xóm Nghề
@nha_
def nha_canh(m):
    """The watchman's: a small blue house against a lookout of timber with the village gong."""
    b = Nha(126, 148, m, 25)
    G = 138
    for x in (80, 108):  # the tower
        b.B(x, G - 92, 5, 92, GO[1], "#6b3a2c")
        b.R(x + 1, G - 91, 1, 90, GO[0])
    for y in (G - 24, G - 52):
        b.R(84, y, 24, 3, GO[2])
        b.R(84, y, 24, 1, GO[1])
    for i in range(26):
        b.R(84 + i * 24 // 26, G - 50 + i, 2, 1, GO[2])
        b.R(107 - i * 24 // 26, G - 50 + i, 2, 1, GO[2])
    tuong2(b, "go", 74, G - 106, 45, 18, "go", None, False, 0)
    b.R(76, G - 104, 41, 8, "#5c3038")
    b.put(np.hypot(b.xx - 96, b.yy - (G - 99)) <= 5.4, INK1)  # the gong
    b.put(np.hypot(b.xx - 96, b.yy - (G - 99)) <= 4.4, "#f0b840")
    b.put(np.hypot(b.xx - 95, b.yy - (G - 100)) <= 1.6, "#fff0a0")
    mai_hoi(b, 68, 120, G - 104, G - 126, 5, "xanh", "vay")

    def mo():
        cua2(b, "mot", 24, G - 36, 18, 31, "#4f8ed0", "#34588c")
        so2(b, "chop", 56, G - 33, 14, 14, "#4f8ed0", True)

    khoi(b, 10, 72, G, 44, 38, "voi", "xanh", mau="trang", cot_="#b8703c", mo=mo)
    bac_them(b, 20, G - 2, 26)
    co_chan(b, 82, 112, G + 1, 4)
    return b.xong(33)


@nha_
def lo_ren(m):
    """The forge: rough stone, a great chimney, the fire glowing behind an open front, horseshoes over the door."""
    b = Nha(152, 134, m, 27)
    G = 124
    b.B(16, 6, 24, 64, "#8a8a9c")
    phu(b, b.o(17, 7, 22, 62), "da", 17, 7, 62, "da")
    b.B(13, 3, 30, 7, "#6c6c80")
    b.R(14, 4, 28, 1, "#b0b0c0")
    b.R(19, 0, 18, 3, "#3a2c38")

    def mo():
        b.R(22, G - 40, 56, 36, "#3a2430")  # the open side
        b.R(22, G - 40, 56, 4, "#241420")
        q = np.hypot((b.xx - 42) * 0.8, b.yy - (G - 14)) <= 11
        q &= b.yy <= G - 10
        b.put(q, "#e8502c")
        b.put(np.hypot((b.xx - 42) * 0.9, b.yy - (G - 13)) <= 7, "#ffa03c")
        b.put((np.hypot((b.xx - 42), b.yy - (G - 12)) <= 4), "#fff0a0")
        b.B(28, G - 12, 28, 9, "#7c7c90", "#3c3444")
        b.R(29, G - 11, 26, 1, "#b4b4c4")
        b.B(62, G - 16, 12, 5, "#6c6c80", "#2c2434")  # anvil
        b.R(63, G - 15, 10, 1, "#c4c4d4")
        b.B(65, G - 11, 6, 8, "#5c4038", "#2c2028")
        b.B(19, G - 43, 62, 5, GO[2], "#4c2c28")
        cua2(b, "mot", 94, G - 37, 19, 32, "#8c5c48", "#4e4058")
        so2(b, "song", 122, G - 32, 14, 13)

    khoi(b, 12, 130, G, 48, 40, "da", "da", "da", mau="da", cot_=None, mo=mo)
    bang(b, 91, G - 62, "bua" if "bua" in VAT else "quat", 25, 20)
    for i in range(3):  # tools on the wall
        x = 84 + i * 0
    b.R(116, G - 35, 1, 12, "#8a8a9c")
    b.R(86, G - 34, 1, 14, "#8a8a9c")
    b.R(85, G - 34, 3, 3, "#c4c4d4")
    bac_them(b, 90, G - 2, 27)
    return b.xong(103)


@nha_
def trai_ga(m):
    """Cô Mơ's poultry farm: thatch over warm walls, a great egg for a sign, nest boxes up the side with a ramp."""
    b = Nha(140, 112, m, 29)
    G = 102
    tuong2(b, "go", 96, G - 44, 36, 44, "go", None, True, 0)
    for j in range(3):
        for i in range(2):
            x, y = 101 + i * 15, G - 40 + j * 12
            b.B(x, y, 12, 9, "#5c3038", "#3c2028")
            b.R(x + 1, y + 6, 10, 2, ROM[1])
            if (i + j) % 2 == 0:
                b.R(x + 3, y + 3, 5, 4, "#ffffff")
                b.R(x + 7, y + 2, 2, 2, "#ffffff")
                b.R(x + 7, y + 1, 2, 1, "#e0463c")
                b.R(x + 9, y + 3, 1, 1, "#f0a040")
    mai_truoc(b, 88, 140, G - 62, G - 40, "rom", "rom", 7)

    def mo():
        cua2(b, "mot", 26, G - 36, 18, 31, "#e0963c")
        so2(b, "chop", 62, G - 33, 18, 15, "#e0963c", True)

    khoi(b, 10, 88, G, 44, 50, "voi", "rom", "rom", mau="vang", mo=mo, loe=15, du=9)
    q = (np.abs((b.xx - 52.5) / 8.5) ** 2 + np.abs((b.yy - (G - 58)) / (9.5 + 1.5 * np.sign(G - 58 - b.yy))) ** 2) <= 1
    b.put(nb(nb(q)) | nb(q), "#6b3a2c")
    b.put(q, "#fff4dc")
    b.put(q & (b.xx - 52 + (b.yy - G + 58) > 4), "#ecd4b4")
    b.R(48, G - 63, 3, 4, "#ffffff")
    bac_them(b, 22, G - 2, 26)
    co_chan(b, 50, 96, G + 1, 12)
    return b.xong(35)


@nha_
def trai_bo(m):
    """Ông Nghé's dairy: a gambrel barn of brick and boards, cow over the door, churns waiting."""
    b = Nha(158, 134, m, 31)
    G = 124

    def mo():
        so2(b, "chop", 104, G - 34, 16, 15, "#7c9c5c", True)
        cua2(b, "mot", 130, G - 36, 16, 31, "#a8683e")

    khoi(b, 82, 68, G, 44, 34, "gach", "nau", "vay", mau="gach", mo=mo, du=7)
    w = b.da_giac((14, G), (14, G - 58), (24, G - 82), (49, G - 98), (74, G - 82), (84, G - 58), (84, G))  # the barn's face
    b.put(nb(w) | w, INK1)
    phu(b, w, "go", 14, G - 98, 98, ("#e08468", "#c45c4c", "#8c3c3c"))
    # its roof, bent once on each side
    up = [(8, G - 58), (20, G - 86), (49, G - 104), (78, G - 86), (90, G - 58)]
    for i in range(4):
        (x0, y0), (x1, y1) = up[i], up[i + 1]
        q = b.da_giac((x0, y0), (x1, y1), (x1, y1 - 16), (x0, y0 - 16))
        lop(b, q, "nau", b.yy + (b.xx * 0), np.abs(b.xx - 49) + 2, "vay", int(i > 1))
        b.muc(q)
        for t in np.linspace(0, 1, 60):
            X, Y = int(x0 + (x1 - x0) * t), int(y0 + (y1 - y0) * t)
            b.R(X - 1, Y, 3, 4, "#fff0dc")
            b.R(X, Y + 4, 1, 1, INK1)
    b.B(33, G - 40, 32, 40, "#a84c40")  # big doors
    for s_ in (0, 16):
        b.R(33 + s_ + 1, G - 39, 1, 38, "#fff0dc")
        b.R(33 + s_ + 14, G - 39, 1, 38, "#fff0dc")
        for i in range(36):
            b.R(33 + s_ + 2 + i * 12 // 36, G - 38 + i, 2, 1, "#fff0dc")
    b.R(33, G - 40, 32, 2, "#fff0dc")
    b.R(33, G - 21, 32, 2, "#fff0dc")
    b.R(48, G - 40, 2, 40, INK1)
    b.B(40, G - 74, 18, 16, "#4c2c34")  # hayloft
    b.R(41, G - 65, 16, 6, ROM[1])
    b.R(41, G - 65, 16, 1, ROM[0])
    for i in range(41, 57, 3):
        b.R(i, G - 59, 1, 3, ROM[1])
    for x in (92, 101):  # churns
        b.B(x, G - 13, 8, 14, "#c4d0dc", "#4c5c74")
        b.R(x + 1, G - 11, 2, 10, "#f4faff")
        b.B(x + 1, G - 16, 6, 4, "#a8b8c8", "#4c5c74")
    bang(b, 126, G - 58, "sua_bo", 24, 20)
    bac_them(b, 127, G - 2, 24)
    return b.xong(138)


@nha_
def vuon_qua(m):
    """Bác Nho's orchard house: a vine-covered porch, wine casks, baskets of fruit."""
    b = Nha(152, 120, m, 33)
    G = 110

    def mo():
        so2(b, "chop", 26, G - 33, 16, 14, "#c45c80")
        cua2(b, "vom", 60, G - 35, 20, 33, "#b86c50")
        so2(b, "chop", 100, G - 33, 16, 14, "#c45c80")

    khoi(b, 12, 122, G, 46, 40, "voi", "hong", mau="vang", cot_="#b8703c", mo=mo, loe=14)
    for x in (10, 48, 92, 130):
        b.B(x, G - 44, 4, 45, GO[1], "#6b3a2c")
    leo(b, [(6, G - 45), (30, G - 49), (56, G - 45), (84, G - 50), (112, G - 45), (138, G - 48)], (), 6.4, "dam", seed=14)
    if m in (0, 1, 2):
        c = ("#b8e070", "#9c5cc0", "#7c3c94")[m]
        for x, y in ((18, -38), (34, -39), (52, -37), (90, -38), (108, -39), (126, -37)):
            for i, n in enumerate((3, 2, 1)):
                for k in range(n):
                    b.B(x - n * 2 + k * 4, G + y + i * 3, 4, 4, c, bac(c, -0.45))
                    b.R(x - n * 2 + k * 4 + 1, G + y + i * 3 + 1, 1, 1, bac(c, 0.6))
    bang(b, 58, G - 68, "cam", 24, 20)
    for x in (18, 34):  # casks on their sides
        q = np.hypot(b.xx - x - 6.5, b.yy - (G - 7)) <= 7.6
        b.put(nb(q) | q, "#4c2c28")
        b.put(q, "#b87444")
        b.put(np.hypot(b.xx - x - 6.5, b.yy - (G - 7)) <= 5.4, "#d8985c")
        b.put((np.hypot(b.xx - x - 6.5, b.yy - (G - 7)) <= 5.4) & ((b.xx - x) % 3 == 0), "#a8643c")
        b.R(x + 6, G - 5, 2, 2, "#5a352c")
    for x, c in ((98, "#ff7c4c"), (112, "#ffb03c")):
        b.B(x, G - 8, 12, 9, "#d8a458", "#6b4a2c")
        b.R(x + 1, G - 5, 10, 1, "#a87c3c")
        for i in range(3):
            b.B(x + i * 4, G - 11, 4, 4, c, bac(c, -0.45))
    bac_them(b, 56, G - 2, 28)
    return b.xong(70)


# ================================================================== xóm Trên
@nha_
def xuong_moc(m):
    """The carpenters' yard: logs outside and in, a saw as tall as a man, planks stacked under the lean-to."""
    b = Nha(172, 122, m, 35)
    G = 112
    for x in (112, 134, 156):  # open shed
        b.B(x, G - 42, 5, 42, GO[1], "#6b3a2c")
    for j in range(5):
        for i in range(2):
            c = (GO[0], GO[1], "#e4b078")[(i + j) % 3]
            b.B(116 + i * 20, G - 6 - j * 5, 21, 6, c, "#6b3a2c")
            b.R(117 + i * 20, G - 5 - j * 5, 19, 1, bac(c, 0.4))
    mai_truoc(b, 104, 166, G - 62, G - 38, "go", "go", 7)

    def mo():
        so2(b, "vuong", 24, G - 34, 18, 16)
        cua2(b, "hai" if False else "mot", 56, G - 38, 24, 33, "#c98a50")
        so2(b, "vuong", 88, G - 34, 14, 16)

    khoi(b, 10, 100, G, 48, 42, "go_ngang", "go", "go", mau="go", cot_="#8c5638", mo=mo, loe=8, cong=False)
    b.R(28, G - 78, 60, 1, "#8a8a9c")  # the long saw on the roof beam
    q = b.o(26, G - 62, 64, 7)
    b.put(q, "#c4ccd8")
    b.put(q & (b.yy == G - 62), "#f0f4fa")
    b.put(q & (b.yy == G - 56) & (b.xx % 4 < 2), "#8088a0")
    b.put(b.o(26, G - 55, 64, 1) & (b.xx % 4 == 0), "#8088a0")
    b.B(20, G - 64, 7, 11, GO[1])
    b.B(89, G - 64, 7, 11, GO[1])
    for x, y in ((14, G - 9), (22, G - 9), (18, G - 16)):  # log ends
        r_ = np.hypot(b.xx - x - 4, b.yy - y - 4)
        b.put(r_ <= 5, "#6b3a2c")
        b.put(r_ <= 4, "#eab67c")
        b.put((r_ <= 2.6) & (r_ > 1.6), "#c08a54")
    bac_them(b, 53, G - 2, 30)
    return b.xong(68)


@nha_
def nha_mo(m):
    """The miners' house: laterite and slate, a lamp over the door, a tub of ore for a flower bed."""
    b = Nha(112, 118, m, 37)
    G = 108
    ong_khoi2(b, 82, 14, 34, "da")

    def mo():
        so2(b, "song", 22, G - 33, 16, 14)
        cua2(b, "vom", 48, G - 35, 18, 33, "#7c6c80")
        so2(b, "song", 76, G - 33, 14, 14)

    khoi(b, 10, 90, G, 46, 38, "da_ong", "da", "da", mau=("#eab078", "#cc8450", "#94563c"), cot_=None, mo=mo)
    den_long(b, 53, G - 47, "#ffc84c")
    b.B(76, G - 14, 26, 12, "#7c7c90", "#3c3444")  # the tub
    b.R(77, G - 13, 24, 1, "#b8b8c8")
    b.put(np.hypot(b.xx - 82, b.yy - G + 1) <= 3.4, "#3c3444")
    b.put(np.hypot(b.xx - 96, b.yy - G + 1) <= 3.4, "#3c3444")
    q = b.o(77, G - 21, 24, 8) & (noise(b.h, b.w, 5, 4, 1) > 0.25)
    tan(b, q, "xanh", ("#ffd24d", "#ff7c5c", "#ffffff"), 0.8, 5)
    bac_them(b, 44, G - 2, 26)
    return b.xong(57)


@nha_
def lo_gom(m):
    """The pottery: a brick house beside a beehive kiln with its mouth aglow; pots along the roof and the wall."""
    b = Nha(166, 122, m, 39)
    G = 112
    kx, ky, r = 134, G - 6, 27
    q = (np.hypot((b.xx - kx) / 1.0, (b.yy - ky) * 0.86) <= r) & (b.yy <= G)
    b.put(nb(q) | q, INK1)
    phu(b, q, "gach", 100, 0, 100, "gach")
    l = ((b.xx - kx) + (b.yy - ky) * 0.8 + 20) / 40
    b.sang(q & (l < -0.35), 0.22)
    b.toi(q & (l > 0.55), 0.26)
    b.B(kx - 7, G - 50, 15, 24, "#a85c48")
    phu(b, b.o(kx - 6, G - 49, 13, 22), "gach", kx - 6, G - 49, 22, "gach")
    b.B(kx - 9, G - 53, 19, 5, "#8c5040")
    o_ = (np.hypot(b.xx - kx, (b.yy - G + 8)) <= 11) & (b.yy <= G)
    b.put(nb(o_), "#5a2c2c")
    b.put(o_, "#3c1c20")
    b.put((np.hypot(b.xx - kx, b.yy - G + 5) <= 8) & (b.yy <= G), "#e8502c")
    b.put((np.hypot(b.xx - kx, b.yy - G + 3) <= 5) & (b.yy <= G), "#ffb03c")
    b.put((np.hypot(b.xx - kx, b.yy - G + 1) <= 3) & (b.yy <= G), "#fff0a0")

    def mo():
        cua2(b, "mot", 28, G - 36, 19, 31, "#a86c48")
        so2(b, "kinh", 62, G - 34, 34, 18)

    khoi(b, 12, 92, G, 46, 40, "gach", "nau", mau="gach", cot_=None, mo=mo)
    for i, (x, c) in enumerate(((22, "#c87850"), (34, "#5c9cc0"), (46, "#d8b070"), (58, "#7ca86c"), (70, "#c87850"), (82, "#5c9cc0"))):
        y = G - 82 - 5
        b.B(x, y - 6, 9, 8, c, "#4c2c28")
        b.B(x + 2, y - 9, 5, 4, c, "#4c2c28")
        b.R(x + 1, y - 5, 2, 4, bac(c, 0.55))
    for x, c, h in ((8, "#5c9cc0", 15), (56, "#c87850", 12), (96, "#7ca86c", 14)):
        b.B(x, G - h, 12, h + 1, c, "#3c2c38")
        b.R(x + 2, G - h + 2, 2, h - 4, bac(c, 0.55))
        b.B(x + 2, G - h - 3, 8, 4, c, "#3c2c38")
        b.R(x + 1, G - h // 2 - 1, 10, 2, "#fff4e0")
    bac_them(b, 25, G - 2, 25)
    return b.xong(37)


@nha_
def nha_ong(m):
    """The beekeeper's: honey-coloured, windows cut like cells, skeps on a shelf under the eaves."""
    b = Nha(126, 118, m, 41)
    G = 108

    def mo():
        so2(b, "luc", 20, G - 36, 18, 18)
        cua2(b, "vom", 52, G - 35, 19, 33, "#e0a040")
        so2(b, "luc", 86, G - 36, 18, 18)

    khoi(b, 10, 104, G, 46, 40, "voi", "vang", "vay", mau="vang", cot_="#c98a50", mo=mo, loe=14)
    for x in (30, 50, 70, 90):  # skeps on the ridge board
        for i, w in enumerate((5, 9, 11, 11)):
            b.R(x - w // 2, G - 92 + i * 3, w, 3, ("#fce08c", "#f0c050")[i % 2])
            b.R(x - w // 2, G - 90 + i * 3, w, 1, "#b8803c")
        b.R(x - 1, G - 83, 3, 3, "#6b3a2c")
    q = np.hypot(b.xx - 61.5, b.yy - (G - 58)) <= 9
    b.put(nb(q) | q, "#6b3a2c")
    b.put(q, "#ffd24d")
    b.put(q & (np.hypot(b.xx - 61.5, b.yy - (G - 58)) > 7.4), "#fff0b0")
    ong = spr("..ww..ww.\n.wwww.ww.\n..wwwww..\n.#y#y#yy.\n##y#y#yk#\n.#y#y#yy.\n..#.#.#..", {"#": "#4c3038", "y": "#ffae34", "w": "#ffffff", "k": "#4c3038"})
    b.dan(ong, 57, G - 62)
    bac_them(b, 48, G - 2, 27)
    leo(b, [(110, G - 2), (113, G - 20), (108, G - 40)], ("#ffe04c", "#ffffff"), 4.6, seed=17)
    co_chan(b, 14, 48, G + 1, 17)
    return b.xong(61)


@nha_
def nha_roi(m):
    """The puppeteers': red lacquer, a little stage in the gable where two puppets look out."""
    b = Nha(136, 128, m, 43)
    G = 118

    def mo():
        so2(b, "tron", 22, G - 36, 18, 18, "#d8604a")
        cua2(b, "ban", 54, G - 38, 28, 33, "#c84c3c")
        so2(b, "tron", 94, G - 36, 18, 18, "#d8604a")

    khoi(b, 10, 114, G, 48, 34, "voi", "do", mau="vang", cot_="#a8342c", mo=mo, noc=False)
    tuong2(b, "voi", 40, G - 92, 56, 34, "vang", None, False, 0)
    b.B(46, G - 86, 44, 22, "#5c2438")  # the window stage
    for i in range(5):
        b.R(47 + i, G - 85, 1, 20 - i * 3, "#e84c40")
        b.R(88 - i, G - 85, 1, 20 - i * 3, "#e84c40")
    for x, c in ((58, "#58ac84"), (73, "#4f8ed0")):
        b.B(x, G - 80, 8, 8, "#ffd8ac", "#5a2c2c")
        b.R(x + 1, G - 80, 6, 2, "#3c2434")
        b.R(x + 2, G - 76, 1, 1, INK1)
        b.R(x + 5, G - 76, 1, 1, INK1)
        b.B(x - 1, G - 73, 10, 9, c, "#5a2c2c")
    mai_hoi(b, 30, 106, G - 62, G - 100, 14, "do", "vay")
    bang(b, 56, G - 62, "roi", 25, 20)
    den_long(b, 45, G - 38)
    den_long(b, 86, G - 38)
    bac_them(b, 51, G - 2, 34)
    return b.xong(68)


# ================================================================== đồi chè, rừng, bến, bãi, đảo
@nha_
def nha_che(m):
    """The tea house on the hill: bamboo, green tiles, trays of leaves drying on the lean-to."""
    b = Nha(146, 112, m, 45)
    G = 102
    for x in (106, 136):
        b.B(x, G - 36, 4, 36, GO[1], "#6b3a2c")
    for j in range(3):  # drying trays
        y = G - 12 - j * 9
        b.B(104, y, 38, 4, "#e0c070", "#6b4a2c")
        for i in range(106, 140, 3):
            b.R(i, y - 2, 3, 2, ("#7cb848", "#5c9c40", "#94c85c")[(i + j) % 3])
    mai_truoc(b, 98, 146, G - 52, G - 34, "la", "la", 6)

    def mo():
        so2(b, "song", 22, G - 34, 20, 16)
        cua2(b, "manh", 54, G - 37, 20, 31)
        so2(b, "song", 84, G - 34, 14, 16)

    khoi(b, 10, 94, G, 46, 40, "tre", "luc", mau="tre", cot_="#a0783c", mo=mo)
    bang(b, 52, G - 62, "tra_kho", 24, 20)
    b.B(14, G - 10, 14, 11, "#8c5c44", "#3c2828")
    q = np.hypot((b.xx - 20.5) * 0.9, b.yy - G + 15) <= 7
    tan(b, q, "do", ("#ffffff",) if m == 0 else (), 0.4, 6)
    bac_them(b, 51, G - 2, 26)
    return b.xong(64)


@nha_
def nha_rung(m):
    """The ranger's cabin: whole logs, a roof the moss has taken, antlers of driftwood, firewood to the eaves."""
    b = Nha(139, 122, m, 47)
    G = 112
    ong_khoi2(b, 96, 12, 40, "da")

    def mo():
        so2(b, "vuong", 22, G - 33, 17, 15)
        cua2(b, "mot", 52, G - 36, 19, 31, "#8c5c3c", "#4c2c28")
        so2(b, "vuong", 84, G - 33, 17, 15, hoa=True)

    khoi(b, 12, 98, G, 46, 42, "go_ngang", "reu", "go", mau=("#cc9464", "#a06c44", "#6c4430"), cot_="#74442c", mo=mo, loe=8, cong=False)
    reu_mai(b, 0.42)
    b.B(114, G - 40, 20, 41, "#5c3a2c", "#3c2424")  # firewood
    for j in range(7):
        for i in range(3):
            x, y = 115 + i * 6 + (j % 2) * 1, G - 38 + j * 5
            b.B(x, y, 6, 6, "#e0ac70", "#6b3a2c")
            b.R(x + 2, y + 2, 2, 2, "#b87c48")
    mai_truoc(b, 108, 136, G - 52, G - 38, "go", "go", 3, noc=False, cong=False)
    for s_ in (-1, 1):  # driftwood antlers
        for i in range(9):
            b.R(62 + s_ * (3 + i), G - 56 - i // 2, 2, 2, "#f0dcb8")
        b.R(62 + s_ * 8, G - 63, 2, 5, "#f0dcb8")
        b.R(62 + s_ * 11, G - 66, 2, 6, "#f0dcb8")
    b.B(58, G - 58, 9, 8, GO[1])
    bac_them(b, 48, G - 2, 27)
    co_chan(b, 14, 48, G + 1, 21)
    return b.xong(62)


@nha_
def nha_chai(m):
    """The ferryman's: blue boards, a boat turned over for a porch roof, fish and nets out to dry."""
    b = Nha(140, 112, m, 49)
    G = 102

    def mo():
        so2(b, "tron", 24, G - 35, 18, 18, "#e8eef4")
        cua2(b, "mot", 58, G - 36, 19, 31, "#e8b060", "#6b4a3c")
        so2(b, "tron", 96, G - 35, 18, 18, "#e8eef4")

    khoi(b, 12, 112, G, 46, 38, "go", "xanh", "vay", mau=("#a8d0ec", "#78aad0", "#4f7ea8"), cot_="#f0ece4", mo=mo)
    q = b.da_giac((42, G - 40), (48, G - 52), (86, G - 52), (94, G - 40))  # the hull over the door
    b.put(q, "#d8604a")
    b.put(q & (b.yy < G - 48), "#ff9474")
    b.put(q & ((b.yy - G) % 4 == 0), "#a83c38")
    b.muc(q)
    b.R(42, G - 40, 53, 2, "#fff4e0")
    bang(b, 57, G - 74, "ca_chep", 24, 19)
    for i in range(3):
        day_treo(b, 14 + i * 5, G - 36, "ca", 3 + i % 2)
    net = b.o(104, G - 40, 26, 34) & (((b.xx + b.yy) % 5 == 0) | ((b.xx - b.yy) % 5 == 0))
    b.put(net & (b.yy < G - 14 + 3 * np.sin(b.xx * 0.5)), "#c8b88c")
    for x in range(105, 130, 6):
        b.R(x, G - 42, 3, 3, "#ff8c4c")
    b.B(124, G - 14, 13, 15, "#a8683e", "#4c2c28")
    b.R(125, G - 11, 11, 1, "#5c4038")
    b.R(125, G - 5, 11, 1, "#5c4038")
    bac_them(b, 55, G - 2, 25)
    return b.xong(67)


@nha_
def nha_luoi(m):
    """The net mender's: on stilts at the edge of the sand, palm thatch, a ladder of three steps."""
    b = Nha(126, 118, m, 51)
    G = 108
    for x in (16, 44, 78, 104):
        b.B(x, G - 14, 5, 15, GO[2], "#4c2c28")
    b.R(16, G - 10, 92, 3, GOT[2])
    b.toi(b.o(16, G - 12, 92, 5), 0.2)

    def mo():
        so2(b, "song", 22, G - 46, 18, 14)
        cua2(b, "manh", 52, G - 47, 19, 31)
        so2(b, "song", 84, G - 46, 18, 14)

    khoi(b, 12, 100, G - 12, 42, 44, "phen", "la", "la", mau="tre", cot_="#a0783c", mo=mo, loe=14, du=9, chan=False)
    b.B(8, G - 17, 108, 6, GO[1], "#4c2c28")
    b.R(9, G - 16, 106, 1, GO[0])
    lan_can(b, 8, G - 26, 42, "#d8a868")
    lan_can(b, 74, G - 26, 42, "#d8a868")
    for i in range(3):
        b.B(50 - i * 1, G - 12 + i * 4, 24 + i * 2, 5, GO[1], "#4c2c28")
        b.R(51 - i, G - 11 + i * 4, 22 + i * 2, 1, GO[0])
    net = b.o(78, G - 34, 34, 22) & (((b.xx + b.yy) % 5 == 0) | ((b.xx - b.yy) % 5 == 0))
    b.put(net & (b.yy < G - 14 + 2 * np.sin(b.xx * 0.4)), "#e8dcb8")
    for x in range(79, 110, 6):
        b.R(x, G - 36, 3, 3, "#ff8c4c")
    return b.xong(62)


@nha_
def nha_dau(m):
    """Bà Dâu's: rose tiles, jars of malt syrup in the sun, a mulberry trained along the wall."""
    b = Nha(128, 114, m, 53)
    G = 104

    def mo():
        cua2(b, "mot", 32, G - 36, 18, 31, "#d87c94", "#8c4458")
        so2(b, "chop", 72, G - 34, 20, 15, "#d87c94", True)

    khoi(b, 12, 100, G, 46, 40, "voi", "hong", mau="vang", cot_="#b8703c", mo=mo)
    mu_cua(b, 25, G - 46, 32, "hong")
    leo(b, [(106, G - 2), (110, G - 24), (104, G - 42), (88, G - 44)], ("#8c3c6c", "#b84c84"), 5, "dam", 0.5, 22)
    for x, h in ((56, 13), (68, 11), (92, 12)):
        b.B(x, G - h, 11, h + 1, "#a8583c", "#4c2828")
        b.R(x + 2, G - h + 2, 2, h - 4, "#e09468")
        b.B(x + 1, G - h - 3, 9, 4, "#e0c070", "#4c2828")
    bac_them(b, 28, G - 2, 26)
    return b.xong(41)


@nha_
def nha_phu(m):
    """The dyke keeper's: thatch down to the shoulders, wattle walls, a kite on the roof for the little girl."""
    b = Nha(128, 116, m, 55)
    G = 106

    def mo():
        so2(b, "chop", 24, G - 32, 15, 13, "#58ac84")
        cua2(b, "mot", 50, G - 36, 18, 31, "#c98a50")
        so2(b, "chop", 86, G - 32, 15, 13, "#58ac84", True)

    khoi(b, 12, 104, G, 42, 52, "voi", "rom", "rom", mau="vang", mo=mo, loe=17, du=11)
    q = b.da_giac((88, 12), (100, 24), (88, 40), (78, 24))
    b.muc(q)
    b.put(q, "#ff7c6c")
    b.put(q & (b.xx > 88), "#ffd24d")
    b.put(q & (np.abs(b.xx - 88) < 1), "#6b3a2c")
    b.put(q & (np.abs(b.yy - 24) < 1), "#6b3a2c")
    for i in range(18):
        b.R(88 + int(3 * math.sin(i * 0.7)), 40 + i, 1, 1, "#ff7c6c")
        if i % 6 == 3:
            b.R(86 + int(3 * math.sin(i * 0.7)), 40 + i, 5, 2, "#58ac84")
    b.B(100, G - 26, 3, 27, GO[1], "#6b3a2c")  # spade and basket
    b.B(97, G - 8, 9, 9, "#8a8a9c", "#3c3444")
    b.B(12, G - 11, 15, 12, "#d8a458", "#6b4a2c")
    b.R(13, G - 8, 13, 1, "#a87c3c")
    b.R(13, G - 4, 13, 1, "#a87c3c")
    bac_them(b, 46, G - 2, 26)
    return b.xong(59)


@nha_
def nha_muoi(m):
    """The salt maker's: whitewashed coral stone, palm thatch, sea-blue shutters, shells along the sill."""
    b = Nha(120, 110, m, 57)
    G = 100

    def mo():
        cua2(b, "mot", 28, G - 36, 18, 31, "#5cb0d0", "#2c5c7c")
        so2(b, "chop", 68, G - 33, 18, 15, "#5cb0d0", True)

    khoi(b, 12, 94, G, 44, 44, "da", "la", "la", mau=("#fffaf0", "#e8dcd4", "#b8a8a8"), cot_=None, mo=mo, loe=14, du=9)
    for x in (14, 24, 90, 100):
        h = 9 if x % 4 else 12
        q = b.da_giac((x, G), (x + 6, G - h), (x + 12, G))
        b.muc(q)
        b.put(q, "#ffffff")
        b.put(q & (b.xx > x + 6), "#c8dcec")
    bac_them(b, 24, G - 2, 26)
    return b.xong(37)


@nha_
def nghi_nui(m):
    """The mountain lodge: an A of dark timber with a balcony under its peak."""
    b = Nha(120, 124, m, 59)
    G = 114
    tuong2(b, "go", 22, G - 46, 76, 46, "go", "#74442c", True, 0)
    cua2(b, "mot", 50, G - 36, 19, 31, "#a86c48")
    so2(b, "chop", 30, G - 32, 11, 13, "#58ac64")
    so2(b, "chop", 80, G - 32, 11, 13, "#58ac64")

    def t(w):
        phu(b, w, "go", 0, 0, 80, "go")

    mai_hoi(b, 6, 114, G - 32, G - 88, 18, "nau", "go", "#f0dcb0", t)
    so2(b, "tron", 51, G - 72, 18, 18, "#f0dcb0")
    lan_can(b, 34, G - 50, 52, "#f0dcb0")
    cua2(b, "mot", 50, G - 36, 19, 31, "#a86c48")
    bac_them(b, 46, G - 2, 27)
    co_chan(b, 24, 46, G + 1, 25)
    return b.xong(60)


@nha_
def nghi_bien(m):
    """The seaside hut: palm thatch on stilts, a hammock under the porch."""
    b = Nha(126, 116, m, 61)
    G = 106
    for x in (14, 40, 82, 108):
        b.B(x, G - 14, 5, 15, GO[2], "#4c2c28")

    def mo():
        cua2(b, "manh", 52, G - 47, 19, 31)
        so2(b, "chop", 84, G - 46, 16, 14, "#5cb0d0")

    khoi(b, 12, 100, G - 12, 42, 44, "tre", "la", "la", mau="tre", cot_="#a0783c", mo=mo, loe=15, du=10, chan=False)
    b.B(6, G - 17, 112, 6, GO[1], "#4c2c28")
    b.R(7, G - 16, 110, 1, GO[0])
    for i in range(30):  # hammock
        y = G - 38 + int(9 * math.sin(i / 29 * math.pi))
        b.R(16 + i, y, 1, 5, ("#ff8c6c", "#fff4e0", "#5cb0d0")[i // 3 % 3])
        b.R(16 + i, y + 5, 1, 1, INK1)
    for i in range(3):
        b.B(50 - i, G - 12 + i * 4, 24 + i * 2, 5, GO[1], "#4c2c28")
        b.R(51 - i, G - 11 + i * 4, 22 + i * 2, 1, GO[0])
    return b.xong(62)


@nha_
def nghi_che(m):
    """The lodge among the tea: a square pavilion with a turned-up roof and sliding lattice."""
    b = Nha(118, 128, m, 63)
    G = 118

    def mo():
        cua2(b, "ban", 40, G - 38, 38, 33, "#c98a50")
        so2(b, "tron", 18, G - 34, 15, 15, "#58ac64")
        so2(b, "tron", 86, G - 34, 15, 15, "#58ac64")

    khoi(b, 12, 94, G, 48, 26, "voi", "luc", mau="luc", cot_="#a0643a", mo=mo, noc=False, loe=16)
    mai_truoc(b, 28, 90, G - 100, G - 70, "luc", "ong", 24)
    b.B(55, G - 112, 8, 10, "#ffd24d")
    b.B(57, G - 115, 4, 4, "#ffd24d")
    bac_them(b, 42, G - 2, 34)
    return b.xong(59)


def ve(names=None, mua=0, f="/tmp/nha_dep.png", k=2, W=1000):
    P_ = []
    for n in names or NHA_MOI:
        P_.append((n, *NHA_MOI[n](mua)))
    x = y = hh = 0
    pos = []
    for n, a, cx in P_:
        h, w = a.shape[:2]
        if x + w + 6 > W:
            x, y, hh = 0, y + hh + 8, 0
        pos.append((x, y, a, cx))
        x += w + 6
        hh = max(hh, h)
    p = Pix(w=W, h=y + hh + 8)
    co(p, 3)
    if mua:
        from ve_dat import khac_mua

        p.a[:] = khac_mua(p.a, mua)
    for x, y, a, cx in pos:
        h, w = a.shape[:2]
        p.shade(np.ones((8, w - 12), bool), x + 6, y + h - 7, col="#2a2048", k=0.22)
        p.blit(a, x, y)
        p.px(x + (cx or 0), y + h - 1, "#ff00ff")
    cv2.imwrite(f, cv2.resize(p.a, None, fx=k, fy=k, interpolation=cv2.INTER_NEAREST)[..., ::-1])


if __name__ == "__main__":
    ve([n for n in sys.argv[2:]] or None, int(sys.argv[1]) if len(sys.argv) > 1 else 0)
