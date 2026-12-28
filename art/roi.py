"""The puppets of the water theatre, one for every play of data/hoi/roi.txt: lacquered wood on a float, looking to the left,
where they swim. HOI["roi_..."]; the bottom row is the water. The dragon and the clown are in hoi.py."""

import cv2
from hoi import *

K = "#5a2c28"  # outline of the lacquer
VANG, DO, XANH, LAM, TRANG, NAU = "#ffd24d", "#e8483c", "#58b064", "#4f8ed0", "#fff8e8", "#b87840"


def da_giac(b, p, c, k=K):
    """A filled polygon with an outline."""
    m = np.zeros((b.h, b.w), np.uint8)
    cv2.fillPoly(m, [np.array(p, np.int32)], 1)
    m = m > 0
    if k:
        b.put(nb(m) & ~m, k)
    b.put(m, c)
    return m


def net(b, p, c, d=1):
    """A line."""
    m = np.zeros((b.h, b.w), np.uint8)
    cv2.polylines(m, [np.array(p, np.int32)], False, 1, d)
    b.put(m > 0, c)


def be(b, x0, x1, c=DO):
    """The float: a red board with golden waves, half under water."""
    y = b.h - 7
    b.B(x0, y, x1 - x0, 8, c, K)
    b.R(x0 + 1, y + 1, x1 - x0 - 2, 1, tone_k(c, 0.4))
    for x in range(x0 + 3, x1 - 5, 7):
        b.R(x, y + 4, 4, 1, VANG)
        b.R(x + 1, y + 3, 2, 1, VANG)


def mat(b, x, y, r=1, ngu=False):
    """An eye; asleep it is a line."""
    if ngu:
        b.R(x - r, y, 2 * r + 1, 1, "#40283c")
        return
    bau(b, x, y, r + 1.4, r + 1.4, "#ffffff", "#40283c", "#ffffff", "#ffffff")
    b.R(x - 1, y, 2, 2, "#40283c")


def ma(b, x, y, c="#ff9a84"):
    b.R(x, y, 3, 2, c)


def vit(b, x, y, s=1.0):
    """A duck with its beak open."""
    bau(b, x + 9 * s, y, 10 * s, 6 * s, TRANG, K)
    da_giac(b, [(x + 17 * s, y - 3 * s), (x + 23 * s, y - 7 * s), (x + 18 * s, y + 2 * s)], TRANG)
    bau(b, x, y - 9 * s, 5 * s, 5 * s, TRANG, K)
    b.R(int(x - 2 * s), int(y - 5 * s), int(6 * s), int(4 * s), TRANG)
    da_giac(b, [(x - 5 * s, y - 11 * s), (x - 11 * s, y - 13 * s), (x - 5 * s, y - 9 * s)], "#f0a83c")
    da_giac(b, [(x - 5 * s, y - 8 * s), (x - 10 * s, y - 6 * s), (x - 5 * s, y - 6 * s)], "#f0a83c")
    b.R(int(x - 2 * s), int(y - 11 * s), 2, 2, "#40283c")
    net(b, [(x + 5 * s, y), (x + 10 * s, y + 3 * s), (x + 15 * s, y)], "#c8b8a0")


def cao(b, x, y, c="#f08a3c", bung=TRANG, dau=TRANG):
    """A fox on the run: x, y = the middle of its body."""
    m = [(x + 15, y - 1), (x + 24, y - 12), (x + 34, y - 15), (x + 37, y - 8), (x + 28, y + 1), (x + 17, y + 5)]
    da_giac(b, m, c)
    da_giac(b, [(x + 30, y - 14), (x + 34, y - 15), (x + 37, y - 8), (x + 32, y - 4)], dau, None)
    bau(b, x + 2, y, 16, 7.5, c, K)
    bau(b, x - 1, y + 4, 11, 3, bung, bung, bung, bung)
    for i in (-9, -4, 9, 14):
        b.B(x + i, y + 5, 4, 7, c, K)
    da_giac(b, [(x - 20, y - 16), (x - 18, y - 24), (x - 13, y - 17)], c)  # ears
    da_giac(b, [(x - 11, y - 17), (x - 7, y - 24), (x - 4, y - 15)], c)
    bau(b, x - 12, y - 10, 9.5, 8, c, K)
    da_giac(b, [(x - 19, y - 9), (x - 31, y - 5), (x - 18, y - 3)], bung)  # muzzle
    b.R(x - 32, y - 7, 3, 3, "#40283c")
    net(b, [(x - 27, y - 4), (x - 20, y - 3), (x - 17, y - 5)], "#8a1c34")
    mat(b, x - 15, y - 12)
    ma(b, x - 10, y - 7)


def p_cao():
    b = Be(98, 48)
    be(b, 2, 96)
    vit(b, 15, 34)
    cao(b, 62, 30)
    return b.a


def p_cao_trang():
    b = Be(78, 62)
    bau(b, 54, 17, 15, 15, "#fff2b0", "#e8c860", "#fffbe0", "#fff2b0")  # the moon behind her
    be(b, 4, 74, "#4a5a9a")
    cao(b, 40, 44, "#f4f4fc", "#ffffff", "#ffb070")
    da_giac(b, [(4, 44), (10, 38), (12, 45), (8, 49)], DO)  # a red leaf
    return b.a


def p_ech():
    b = Be(64, 58)
    be(b, 2, 62, "#3f8a4c")
    da_giac(b, [(4, 50), (14, 44), (52, 44), (60, 50), (48, 53), (14, 53)], "#58b064", "#1f5a3c")
    c, k = "#7cc84e", "#2c5c34"
    for x in (12, 52):
        bau(b, x, 42, 9, 7, c, k)
    bau(b, 32, 36, 18, 13, c, k)
    bau(b, 32, 40, 12, 8, "#e8f4a8", "#e8f4a8", "#f8ffd0", "#d4e48c")
    bau(b, 32, 26, 17, 10, c, k)
    for x in (22, 42):
        bau(b, x, 18, 5.5, 5.5, c, k)
        mat(b, x, 18, 2)
    net(b, [(19, 29), (26, 33), (38, 33), (45, 29)], "#8a1c34", 2)
    ma(b, 17, 26, "#f4a04c"), ma(b, 45, 26, "#f4a04c")
    da_giac(b, [(32, 1), (11, 13), (53, 13)], "#ffe0a0", "#8a5a1c")  # somebody's hat
    net(b, [(32, 2), (22, 12)], "#e0b060"), net(b, [(32, 2), (42, 12)], "#e0b060")
    for x in (20, 44):
        b.B(x - 3, 46, 7, 4, c, k)
    return b.a


def nguoi_go(b, x, y, ao, toc="#40283c", non=None, da="#f2c49c", vay=None):
    """A wooden person, y = the hem. non: what covers the head."""
    da_giac(b, [(x - 5, y - 13), (x + 5, y - 13), (x + 8, y), (x - 8, y)], ao)
    b.R(x - 1, y - 12, 2, 12, tone_k(ao, 0.35))
    if vay:
        b.R(x - 7, y - 3, 14, 2, vay)
    bau(b, x, y - 19, 6.2, 6.4, da, K)
    b.R(x - 4, y - 19, 2, 2, "#40283c")
    b.R(x + 1, y - 19, 2, 2, "#40283c")
    b.R(x - 2, y - 15, 3, 1, "#c03040")
    if non == "non":
        da_giac(b, [(x, y - 32), (x - 11, y - 22), (x + 11, y - 22)], "#ffe0a0", "#8a5a1c")
    elif non == "dong":
        bau(b, x, y - 24, 8, 3.6, ao, K)
        b.R(x - 6, y - 25, 12, 1, VANG)
    else:
        bau(b, x, y - 24, 6, 3.4, toc, K)


def p_thuyen_hoa():
    b = Be(94, 62)
    da_giac(b, [(2, 42), (92, 42), (80, 58), (14, 58)], DO)
    for x in range(12, 84, 9):
        b.R(x, 47, 5, 5, VANG)
        b.R(x + 1, 48, 3, 3, DO)
    b.R(8, 43, 78, 2, "#ff8a6a")
    nguoi_go(b, 36, 43, "#3a66b8", non="dong")
    nguoi_go(b, 57, 43, "#e0507a", non="dong", vay=VANG)
    yy, xx = luoi(b)
    r = np.hypot((xx - 47) / 40, (yy - 44) / 40)  # an arch of flowers
    b.put((np.abs(r - 1) < 0.045) & (yy < 43), "#3f8a4c")
    for i, a in enumerate(np.linspace(np.pi * 1.03, np.pi * 1.97, 15)):
        x, y = 47 + 40 * np.cos(a), 44 + 40 * np.sin(a)
        bau(b, x, y, 2.6, 2.6, (TRANG, "#f48eb0", VANG)[i % 3], K)
    return b.a


def p_chep():
    b = Be(84, 58)
    be(b, 8, 76, "#3a7ab8")
    for x, h in ((14, 10), (24, 15), (58, 15), (68, 9)):  # the water it leaps from
        da_giac(b, [(x - 5, 52), (x, 52 - h), (x + 5, 52)], "#9cd8f4", "#4f8ed0")
    c = "#f0583c"
    da_giac(b, [(60, 34), (74, 44), (80, 36), (72, 32), (80, 24), (66, 26)], "#ffb04c")  # tail
    m = da_giac(b, [(10, 14), (18, 6), (32, 5), (48, 12), (62, 26), (64, 34), (54, 36), (36, 30), (18, 24)], c)
    yy, xx = luoi(b)
    b.put(m & ((xx + yy) % 6 == 0) & (xx > 26), VANG)
    b.put(m & ((xx - yy) % 6 == 0) & (xx > 26), "#ff8a5c")
    da_giac(b, [(34, 6), (44, 0), (52, 12), (46, 12)], "#ffb04c")
    da_giac(b, [(30, 27), (30, 38), (40, 31)], "#ffb04c")
    b.put(m & (yy > 17 + (xx - 10) * 0.42) & (xx < 60), "#fff0c8")
    mat(b, 20, 12, 1)
    net(b, [(10, 15), (5, 20)], K), net(b, [(12, 18), (9, 25)], K)  # whiskers
    return b.a


def p_ao_gam():
    b = Be(56, 66)
    be(b, 4, 52)
    da_giac(b, [(18, 30), (38, 30), (46, 59), (10, 59)], "#7a3a86")
    for x, y in ((18, 40), (30, 38), (24, 48), (37, 49), (15, 54), (31, 55)):
        bau(b, x, y, 2.4, 2.4, VANG, "#a8842c")
    b.R(27, 31, 2, 28, "#a864b4")
    da_giac(b, [(17, 32), (7, 42), (11, 46), (20, 40)], "#7a3a86")  # an arm holds out the purse
    bau(b, 7, 48, 6, 6.4, "#e8b04c", K)
    b.R(5, 41, 5, 2, "#8a5a1c")
    b.R(6, 47, 3, 1, K), b.R(7, 46, 1, 4, K)
    bau(b, 28, 20, 10, 10.5, "#f2c49c", K)
    bau(b, 28, 10, 12, 5, "#46285a", K)
    b.R(18, 9, 20, 1, VANG)
    b.R(21, 19, 3, 2, "#40283c")
    bau(b, 33, 20, 3.6, 3.6, "#e4f4fc", "#a8842c")  # one glass
    b.R(33, 20, 1, 2, "#40283c")
    net(b, [(24, 26), (19, 30)], "#8a8494", 2), net(b, [(30, 26), (35, 30)], "#8a8494", 2)
    b.R(25, 28, 4, 1, "#a03040")
    return b.a


def p_mai_nha():
    b = Be(88, 60)
    be(b, 14, 74, "#5a6a8a")
    for y, x0, x1 in ((14, 50, 84), (24, 62, 86), (40, 2, 24), (48, 6, 40)):  # the wind
        net(b, [(x0, y), ((x0 + x1) // 2, y - 2), (x1, y)], "#dff0fa", 2)
        bau(b, x1 - 2, y - 3, 3, 3, "#dff0fa", None or "#dff0fa", "#dff0fa", "#dff0fa")
    b.B(42, 42, 5, 13, "#8a5a34", K)
    da_giac(b, [(12, 38), (30, 16), (64, 22), (78, 44), (44, 44)], "#d8564a")
    for i in range(5):
        net(b, [(18 + i * 12, 38 + i), (34 + i * 7, 18 + i)], "#a83c38")
    net(b, [(12, 38), (44, 44), (78, 44)], "#ffb08a")
    net(b, [(30, 16), (64, 22)], VANG, 2)
    bau(b, 44, 12, 7, 5.6, "#c8723c", K)  # a hen that has been taken along
    bau(b, 37, 7, 3.6, 3.6, "#c8723c", K)
    b.R(35, 2, 4, 2, DO)
    da_giac(b, [(33, 7), (29, 8), (33, 9)], "#f0a83c")
    b.R(36, 6, 2, 2, "#40283c")
    da_giac(b, [(50, 10), (57, 5), (52, 14)], "#8a4a2c")
    return b.a


def p_nhim():
    b = Be(66, 50)
    be(b, 4, 62, "#3f8a4c")
    c = "#8a6248"
    pts = []
    for i in range(23):  # the spines
        a = np.pi * (1.02 + 0.98 * i / 22)
        r = 22 if i % 2 else 16
        pts.append((36 + r * 1.1 * np.cos(a), 40 + r * 1.35 * np.sin(a)))
    da_giac(b, pts + [(58, 42), (16, 42)], c)
    for i in range(16):
        a = np.pi * (1.08 + 0.86 * i / 15)
        net(b, [(36 + 9 * np.cos(a), 40 + 11 * np.sin(a)), (36 + 16 * np.cos(a), 40 + 19 * np.sin(a))], "#c8a078")
    da_giac(b, [(26, 26), (14, 34), (8, 37), (14, 41), (30, 42)], "#f4d8b0")
    b.R(6, 34, 4, 4, "#40283c")
    mat(b, 20, 33)
    ma(b, 22, 37)
    for x in (22, 46):
        b.B(x, 40, 6, 4, "#f4d8b0", K)
    da_giac(b, [(2, 40), (12, 44), (22, 40), (22, 45), (12, 49), (2, 45)], TRANG)  # the book it tells from
    net(b, [(12, 44), (12, 48)], K)
    for x, y in ((10, 10), (48, 4), (60, 16)):
        bau(b, x, y, 2.4, 2.4, "#fff0a0", "#d8f46c")
    return b.a


def p_bo():
    b = Be(86, 58)
    be(b, 4, 82)
    c = "#f0a850"
    net(b, [(74, 28), (81, 34), (80, 44)], K, 3), net(b, [(74, 28), (81, 34), (80, 44)], c)
    b.B(77, 43, 6, 6, "#8a4a2c", K)
    for x in (30, 38, 60, 68):
        b.B(x, 40, 6, 12, c, K)
        b.R(x + 1, 49, 4, 2, "#5a3a2c")
    bau(b, 52, 33, 24, 13, c, K)
    bau(b, 58, 28, 8, 5, TRANG, TRANG, TRANG, TRANG)
    for x, s in ((16, -1), (32, 1)):
        da_giac(b, [(x, 14), (x + s * 5, 5), (x + s * 2, 14)], "#f4ead0")
        da_giac(b, [(x - s, 18), (x + s * 9, 16), (x + s * 7, 22)], c)
    bau(b, 24, 24, 13, 12, c, K)
    bau(b, 22, 31, 11, 6.5, "#ffc8b4", K)
    b.R(17, 30, 2, 2, "#a85a50"), b.R(25, 30, 2, 2, "#a85a50")
    for x in (18, 30):
        net(b, [(x - 3, 22), (x, 19), (x + 3, 22)], "#40283c")  # it closes its eyes for the kiss
    da_giac(b, [(14, 34), (22, 35), (20, 42), (14, 41)], "#f4788c")
    for x, y, s in ((5, 18, 1), (8, 6, 2)):  # hearts
        for dx in (-1, 1):
            bau(b, x + dx * s, y, 1.2 * s, 1.2 * s, "#f4506c", "#f4506c", "#ffb0bc", "#f4506c")
        da_giac(b, [(x - 2 * s, y), (x + 2 * s, y), (x, y + 3 * s)], "#f4506c", None)
    return b.a


def p_den():
    b = Be(72, 66)
    be(b, 4, 68, "#4a4a6a")
    da_giac(b, [(6, 59), (16, 30), (28, 18), (44, 14), (58, 28), (66, 59)], "#6a6a88", "#3a3a56")
    da_giac(b, [(16, 59), (22, 40), (36, 32), (50, 40), (56, 59)], "#2a2438", "#3a3a56")
    for r, a in ((15, "#6a4a3c"), (11, "#a8703c"), (7.5, "#ffb84c")):
        bau(b, 36, 48, r, min(r, 11), a, a, a, a)
    b.B(30, 42, 12, 14, "#ffe48a", K)  # the lamp
    b.B(28, 39, 16, 4, "#c8463c", K)
    b.B(28, 55, 16, 4, "#c8463c", K)
    da_giac(b, [(36, 44), (33, 51), (39, 51)], "#f0803c", None)
    net(b, [(31, 38), (36, 33), (41, 38)], K)
    for x, y in ((22, 26), (50, 24), (40, 20)):
        b.R(x, y, 4, 2, "#8c8cae")
    return b.a


def p_thuyen():
    b = Be(96, 60)
    for x in range(6, 92, 11):
        net(b, [(x, 58), (x + 5, 55), (x + 10, 58)], "#dff0fa", 2)
    da_giac(b, [(4, 38), (90, 38), (78, 54), (18, 54)], "#a8683c")
    b.R(10, 40, 74, 2, "#d8985c")
    net(b, [(12, 46), (82, 46)], "#7a4a2c")
    b.B(2, 34, 6, 6, "#ee4e40", K)
    nguoi_go(b, 44, 39, "#4a6a5a", non="non")
    net(b, [(30, 20), (24, 56)], K, 3), net(b, [(30, 20), (24, 56)], "#dca068")
    net(b, [(39, 28), (31, 26)], K, 3), net(b, [(39, 28), (31, 26)], "#f2c49c")
    for i in range(5):  # the net in a heap
        bau(b, 60 + i * 4, 36 - i % 2 * 3, 4.6, 4, "#c8d4b0", "#7a8a6a")
    for x in range(56, 82, 4):
        net(b, [(x, 40), (x + 5, 30)], "#8a9a78")
    for x, y in ((8, 6), (22, 12), (70, 8), (84, 16), (56, 14)):  # rain
        net(b, [(x, y), (x - 2, y + 6)], "#9cc8e8")
    return b.a


def p_lua():
    b = Be(58, 70)
    be(b, 6, 52, "#7a4a3c")
    for k, c in ((1.0, "#e0463c"), (0.78, "#f08a3c"), (0.54, "#ffd24d")):
        w, h = 21 * k, 56 * k
        p = [(29 - w, 50), (29 - w * 0.95, 50 - h * 0.35), (29 - w * 1.1, 50 - h * 0.62), (29 - w * 0.45, 50 - h * 0.5), (29 - w * 0.3, 50 - h), (29 + w * 0.2, 50 - h * 0.66), (29 + w * 0.7, 50 - h * 0.82), (29 + w * 0.85, 50 - h * 0.4), (29 + w, 50), (29 + w * 0.5, 50 + h * 0.12), (29 - w * 0.5, 50 + h * 0.12)]
        da_giac(b, p, c, K if k == 1 else None)
    for x in (22, 34):
        mat(b, x, 40, 1)
    ma(b, 16, 45, "#ff7a5c"), ma(b, 37, 45, "#ff7a5c")
    net(b, [(24, 47), (28, 49), (32, 47)], "#8a1c34", 2)
    for x, s in ((21, -1), (37, 1)):  # it walks
        b.B(x - 3, 54, 7, 9, "#e0463c", K)
    net(b, [(10, 34), (4, 28)], K, 3), net(b, [(10, 34), (4, 28)], "#f08a3c")
    return b.a


def p_cay():
    b = Be(74, 88)
    be(b, 10, 62, "#7a5a3c")
    da_giac(b, [(30, 81), (33, 40), (41, 40), (46, 81)], "#a8703c")
    for y in range(46, 80, 7):
        net(b, [(34, y), (38, y + 3)], "#7a4a2c")
    for x, y, r in ((22, 34, 12), (52, 32, 13), (37, 22, 15), (28, 18, 9), (48, 16, 9)):
        bau(b, x, y, r, r * 0.8, "#4aa45a", "#1f5a3c", "#8ad070", "#3a8a4c")
    for x, y in ((16, 34), (32, 26), (46, 34), (56, 28), (40, 14)):
        bau(b, x, y, 2.4, 2.4, "#f0583c", "#8a1c34")
    for x, y, r in ((10, 12, 7), (18, 10, 6), (62, 8, 7), (69, 11, 5)):  # clouds it tickles
        bau(b, x, y, r, r * 0.66, "#f4faff", "#b8d4ec", "#ffffff", "#dcecf8")
    da_giac(b, [(37, 0), (39, 4), (43, 4), (40, 7), (41, 11), (37, 9), (33, 11), (34, 7), (31, 4), (35, 4)], VANG, "#a8842c")
    net(b, [(52, 40), (52, 60)], "#dca068"), b.B(47, 60, 11, 3, "#dca068", K)  # a swing
    return b.a


def p_cau():
    b = Be(104, 62)
    for x in range(4, 100, 12):
        net(b, [(x, 60), (x + 5, 57), (x + 11, 60)], "#dff0fa", 2)
    yy, xx = luoi(b)
    y = 46 - 12 * np.cos((xx - 52) / 52 * np.pi / 2)
    b.put((yy >= y - 1) & (yy <= y + 6) & (xx > 2) & (xx < 102), K)
    b.put((yy >= y) & (yy <= y + 5) & (xx > 3) & (xx < 101), "#c8884c")
    b.put((yy >= y) & (yy <= y + 1) & (xx > 3) & (xx < 101), "#f0c080")
    b.put((yy >= y) & (yy <= y + 5) & (xx % 8 == 0) & (xx > 3) & (xx < 101), "#8a5a34")
    for x in (14, 34, 70, 90):
        t = int(46 - 12 * np.cos((x - 52) / 52 * np.pi / 2))
        b.B(x - 2, t + 5, 5, 62 - t, "#a8683c", K)
        b.B(x - 1, t - 13, 3, 14, "#a8683c", K)
    net(b, [(x, int(46 - 12 * np.cos((x - 52) / 52 * np.pi / 2)) - 11) for x in range(4, 101, 4)], "#e0a860", 2)
    c = "#f0a850"  # the cow goes first
    for x in (42, 48, 60, 66):
        b.B(x, 24, 4, 11, c, K)
    bau(b, 56, 20, 15, 8, c, K)
    bau(b, 38, 15, 7.5, 7, c, K)
    bau(b, 34, 19, 5.5, 3.8, "#ffc8b4", K)
    da_giac(b, [(34, 8), (31, 2), (37, 8)], "#f4ead0"), da_giac(b, [(41, 8), (44, 2), (44, 9)], "#f4ead0")
    b.R(35, 13, 2, 2, "#40283c")
    b.R(43, 20, 3, 5, VANG)
    return b.a


for n_, f_ in dict(cao=p_cao, ech=p_ech, thuyen_hoa=p_thuyen_hoa, chep=p_chep, ao_gam=p_ao_gam, mai_nha=p_mai_nha, nhim=p_nhim, bo=p_bo, den=p_den, thuyen=p_thuyen, lua=p_lua, cay=p_cay, cau=p_cau, cao_trang=p_cao_trang).items():
    HOI["roi_" + n_] = f_()


def ruong_cu(w=40, h=32):
    """A fisherman's chest that has lain at the bottom of the harbour for twenty years."""
    b = Be(w, h)
    b.B(2, 12, 36, 19, "#7a6a4c", "#40382c")
    bau(b, 19.5, 12, 17.5, 9, "#8a7a56", "#40382c", "#a89868", "#6a5c40")
    b.R(2, 12, 36, 2, "#40382c")
    for x in (7, 30):
        b.R(x, 4, 3, 26, "#5a7a72")
        b.R(x, 4, 1, 26, "#8ab0a4")
    b.B(16, 11, 8, 8, "#c8a04a", "#40382c")
    b.R(19, 14, 2, 3, "#40382c")
    r = np.random.default_rng(3)
    for _ in range(16):  # barnacles and weed
        x, y = int(r.integers(4, 36)), int(r.integers(8, 28))
        bau(b, x, y, 1.6, 1.4, "#e4e4d4", "#8a8a7a")
    for x in (4, 13, 26, 35):
        net(b, [(x, 14), (x + 1, 20), (x - 1, 26)], "#4a8a5a", 2)
    return b.a


VT["ruong_cu"] = ruong_cu()
VT["cay_neu_nam"] = np.rot90(VT["cay_neu"], 1).copy()


def ky_vat_khach():
    """What the visitors of the feasts leave behind, 16x16."""
    o = {}
    b = Be(16, 16)  # a photograph in a frame
    b.B(1, 2, 14, 12, "#a8683c", K)
    b.R(2, 3, 12, 1, "#d8985c")
    b.B(3, 4, 10, 8, "#bfe4f8", K)
    b.R(4, 9, 8, 2, "#7cc060")
    for x, c in ((5, DO), (8, LAM), (10, VANG)):
        b.R(x, 7, 2, 3, c)
        b.R(x, 5, 2, 2, "#f2c49c")
    o["anh_hoi"] = b.a
    b = Be(16, 16)  # a certificate with a seal
    b.B(2, 1, 12, 13, "#fff6dc", "#8a5a1c")
    b.R(3, 2, 10, 1, VANG), b.R(3, 12, 10, 1, VANG)
    for y, w in ((4, 6), (6, 8), (8, 7)):
        b.R(8 - w // 2, y, w, 1, "#6a5a7a")
    bau(b, 11, 11, 2.6, 2.6, DO, "#8a1c34")
    b.R(10, 13, 1, 3, DO), b.R(12, 13, 1, 3, DO)
    o["giay_khen"] = b.a
    b = Be(16, 16)  # a red scarf in the wind
    da_giac(b, [(1, 4), (6, 2), (12, 5), (14, 4), (13, 9), (8, 8), (3, 10)], DO, "#7a1c34")
    da_giac(b, [(3, 9), (7, 8), (6, 14), (3, 13)], "#c03038", "#7a1c34")
    net(b, [(3, 5), (7, 4), (12, 7)], "#ff8a7a")
    b.R(2, 6, 1, 2, VANG), b.R(4, 12, 2, 1, VANG)
    o["khan_do"] = b.a
    b = Be(16, 16)  # a ball of six patches
    m = bau(b, 7.5, 7.5, 6.4, 6.4, TRANG, K)
    yy, xx = luoi(b)
    a = np.arctan2(yy - 7.5, xx - 7.5)
    for i, c in enumerate((DO, VANG, LAM, XANH, "#f48eb0", "#f0a83c")):
        b.put(m & (a >= -np.pi + i * np.pi / 3) & (a < -np.pi + (i + 1) * np.pi / 3), c)
    bau(b, 7.5, 7.5, 1.4, 1.4, TRANG, K)
    b.R(4, 3, 2, 1, "#ffffff")
    o["bong_vai"] = b.a
    return o


VAT.update(ky_vat_khach())


if __name__ == "__main__":
    a = [HOI[n] for n in HOI if n.startswith("roi_")] + [VT["ruong_cu"], VT["cay_neu_nam"], VT["dong_cui"]] + [VAT[n] for n in ("anh_hoi", "giay_khen", "khan_do", "bong_vai")]
    W, x, y, hh = 460, 0, 0, 0
    im = np.zeros((420, W, 3), np.uint8)
    im[:] = C("#2c5c8c")
    for q in a:
        if x + q.shape[1] > W:
            x, y, hh = 0, y + hh + 6, 0
        z = q[..., 3] > 0
        im[y : y + q.shape[0], x : x + q.shape[1]][z] = q[z][:, :3]
        x, hh = x + q.shape[1] + 6, max(hh, q.shape[0])
    cv2.imwrite("/tmp/x/roi.png", cv2.resize(im[: y + hh], None, fx=3, fy=3, interpolation=0)[..., ::-1])
