"""What comes from far away: the boats at the landing, the shelf by the pass, what stays behind in the village, the things one
can only get from there. VT gets what stands out of doors, ND the furniture, VAT the icons."""

from cho import *
from noi_that import ND

K_ = "#5a2c28"
O_ = "#4e2c2c"


def than(b, x0, x1, y0, y1, c, vien="#f3e2b8", cong_=9, deo=.5):
    """A hull seen from the side: both ends rise, the sides lean in below. Returns the line of the deck at every column."""
    yy, xx = luoi(b)
    cx, hw = (x0 + x1) / 2, (x1 - x0) / 2
    top = y0 + cong_ * (1 - np.abs((xx - cx) / hw) ** 2.2)
    m = (yy >= top) & (yy < y1) & (np.abs(xx - cx) < hw - (yy - y0) * deo)
    b.put(nb(m) & ~m, O_)
    b.put(m, c)
    b.put(m & (yy > y1 - 5), dk(c, .4))
    b.put(m & ((yy - y0) % 5 == 4) & (yy > top + 4), dk(c, .2))
    b.put(m & (yy < top + 3), vien)
    b.put(m & (yy >= top + 3) & (yy < top + 4), dk(c, .35))
    return top[0]


def mat_ghe(b, x, y, r=4):
    """The painted eye that finds the way."""
    bau(b, x, y, r, r - 1, "#ffffff", O_)
    b.R(int(x) - 1, int(y) - 1, 3, 2, "#40283c")
    b.R(int(x), int(y) - 1, 1, 1, "#fff8e8")


def soc_nuoc(b, x0, x1, y):
    """Where the hull meets the water."""
    for x in range(x0, x1, 9):
        b.R(x, y, 6, 1, "#e0faff")
        b.R(x + 3, y + 1, 5, 1, "#8fd4f4")


def ghe_xeo_dua(w=112, h=92):
    """A long low boat with a palm-leaf roof; the bamboo pole at the bow is where the goods hang."""
    b = Be(w, h)
    than(b, 3, 108, 60, 88, "#b8703c", cong_=11, deo=.75)
    b.R(92, 66, 12, 9, "#e8483c")
    b.R(92, 66, 12, 1, "#ff9a7a")
    mat_ghe(b, 97, 71)
    b.B(28, 50, 46, 20, "#8a5236", O_)  # under the roof
    b.R(30, 52, 42, 16, "#5a352c")
    bau(b, 40, 64, 5, 5, "#d8845c", O_)  # jars and a basket
    bau(b, 52, 65, 6, 4, "#e8bc5c", O_)
    b.R(48, 60, 8, 2, "#58b064")
    b.B(62, 58, 8, 10, "#4f8ed0", O_)
    yy, xx = luoi(b)
    r = rng(11)
    m = (((xx - 51) / 29.0) ** 2 + ((yy - 56) / 20.0) ** 2 <= 1) & (yy < 53)
    b.put(nb(m) & ~m & (yy < 54), O_)
    b.put(m, RA[1])
    sd = r.random(w)
    b.put(m & (sd[xx] < .3), RA[0])
    b.put(m & (sd[xx] > .75), RA[2])
    for x in (30, 44, 58, 72):
        b.put(m & (np.abs(xx - x) < 1), RA[3])
    b.R(18, 40, 2, 26, "#8a5236")  # the oar at the stern
    b.R(15, 60, 7, 12, "#c98348")
    b.R(15, 60, 7, 1, "#e8a868")
    for y in range(2, 66):  # the pole
        x = 96 - (66 - y) // 16
        b.R(x, y, 3, 1, "#b8d868" if y % 12 < 10 else "#6a9a48")
        b.R(x + 2, y, 1, 1, "#7aa84c")
        b.R(x - 1, y, 1, 1, O_)
        b.R(x + 3, y, 1, 1, O_)
    b.R(48, 6, 48, 2, "#c89440")
    b.R(48, 8, 48, 1, O_)
    b.R(47, 6, 1, 2, O_)
    soc_nuoc(b, 14, 100, 88)
    return b.a


def ghe_cu_lao(w=88, h=108):
    """A small boat for a windy sea: the sail is cut like a bamboo leaf, little windmills whirl at the stern."""
    b = Be(w, h)
    than(b, 2, 85, 78, 104, "#3aa8b0", "#fff2d0", 10, .62)
    mat_ghe(b, 73, 88)
    b.B(44, 10, 4, 78, "#a8683e", O_)
    b.R(45, 11, 1, 76, "#dca068")
    yy, xx = luoi(b)
    t = np.clip((yy - 6) / 72.0, 0, 1)
    m = (yy >= 6) & (yy < 78) & (xx >= 48) & (xx < 48 + 28 * np.sin(t * 3.0) ** .8)
    b.put(nb(m) & ~m, O_)
    b.put(m, "#fff6dc")
    b.put(m & (xx > 48 + 20 * np.sin(t * 3.0) ** .8), "#e8d4a8")
    for y in range(16, 76, 10):
        b.put(m & (yy == y), "#d8b878")
    b.put(m & (xx > 52) & (xx < 62) & (yy > 48) & (yy < 60), "#7fc4d8")  # a patch
    b.put(m & (xx > 52) & (xx < 62) & (yy > 48) & (yy < 60) & (((xx + yy) % 4) == 0), "#4f9ab8")
    b.B(18, 70, 20, 14, "#dca068", O_)
    b.B(16, 66, 24, 6, "#58a064", O_)
    for x, y, c in ((8, 58, ("#e8483c", "#ffd24d")), (30, 50, ("#f07aa8", "#7fc4d8"))):
        b.R(x + 3, y + 4, 1, 80 - y - 6, "#7a4a2c")
        for i, (dx, dy) in enumerate(((0, 0), (4, 0), (4, 4), (0, 4))):
            b.B(x + dx, y + dy, 4, 4, c[i % 2], O_)
    soc_nuoc(b, 10, 78, 104)
    return b.a


def den_nho(b, x, y, c):
    bau(b, x, y, 4, 4, c, O_)
    b.R(int(x) - 1, int(y) - 5, 3, 1, "#ffd24d")
    b.R(int(x), int(y) + 4, 1, 3, "#ffd24d")


def thuyen_pho_den(w=122, h=104):
    """A merchant's junk: a tiled cabin with lit windows, and lanterns strung from the mast to both ends."""
    b = Be(w, h)
    than(b, 3, 118, 68, 100, "#9a3038", "#ffd870", 12, .6)
    mat_ghe(b, 106, 80)
    b.B(56, 6, 5, 70, "#7a3c2c", O_)
    b.R(57, 7, 1, 68, "#c06a48")
    b.R(61, 6, 14, 8, "#e8483c")
    b.R(61, 6, 14, 1, "#ff9a7a")
    b.R(65, 8, 4, 4, "#ffe9a8")
    b.B(26, 54, 62, 26, "#c8683c", O_)
    for x in (31, 46, 61, 76):
        b.B(x, 60, 9, 12, "#ffe07a", O_)
        b.R(x + 1, 61, 3, 3, "#fff8d0")
        b.R(x + 4, 61, 1, 10, "#b0703a")
    mai_ngoi(b, "do", 18, 96, 40, 56)
    for k, (x0, y0, x1, y1) in enumerate(((56, 10, 8, 58), (61, 10, 114, 58))):
        net(b, [(x0, y0), (x1, y1)], "#5a352c")
        for i, c in enumerate(("#ff6a5a", "#ffd24d", "#7ad0a0", "#f8a0c8")):
            t = .2 + i * .22
            den_nho(b, x0 + (x1 - x0) * t, y0 + (y1 - y0) * t + 7, c)
    soc_nuoc(b, 14, 108, 100)
    return b.a


def tau_la(w=132, h=112):
    """A ship from a very far place: a fish with wings on the bow, a torn sail with a new patch."""
    b = Be(w, h)
    than(b, 4, 122, 72, 108, "#2c6a5c", "#f8ecc8", 12, .55)
    b.R(16, 90, 92, 2, "#f0c860")
    for x in range(26, 100, 14):
        bau(b, x, 97, 3, 3, "#ffe9a8", O_)
    for x, y0 in ((38, 16), (80, 6)):
        b.B(x, y0, 4, 80 - y0, "#8a5236", O_)
        b.R(x + 1, y0 + 1, 1, 78 - y0, "#c98348")
    yy, xx = luoi(b)
    for cx, y0, hh, ww in ((40, 24, 40, 17), (82, 14, 52, 22)):
        m = (yy >= y0) & (yy < y0 + hh) & (np.abs(xx - cx) < ww * (.62 + .38 * np.sin((yy - y0) / hh * 2.6)))
        if cx == 40:
            m &= ~((yy > y0 + hh - 12) & ((xx * 3 + yy) % 13 < 5))  # still torn
        b.put(nb(m) & ~m, O_)
        b.put(m, "#f4e4c4")
        b.put(m & (xx > cx + ww * .5), "#dcc49a")
        b.put(m & ((xx - cx + 40) % 9 < 1), "#e4d0a8")
        b.B(cx - ww + 1, y0 - 2, ww * 2 - 2, 3, "#8a5236", O_)
    b.put((np.abs(xx - 88) < 6) & (np.abs(yy - 46) < 6), "#e8a03c")
    b.put((np.abs(xx - 88) < 6) & (np.abs(yy - 46) < 6) & ((xx + yy) % 5 == 0), "#fff2d0")
    da_giac(b, [(82, 24), (84, 30), (90, 30), (85, 34), (87, 40), (82, 36), (77, 40), (79, 34), (74, 30), (80, 30)], "#e8483c", O_)
    b.R(84, 1, 14, 7, "#2c6a5c")
    b.R(89, 3, 4, 3, "#ffd24d")
    bau(b, 122, 74, 7, 5, "#7fc4d8", O_)  # the flying fish
    da_giac(b, [(120, 72), (110, 62), (116, 74)], "#fff2d0", O_)
    da_giac(b, [(128, 74), (131, 70), (131, 78)], "#7fc4d8", O_)
    b.R(117, 73, 2, 2, "#40283c")
    soc_nuoc(b, 18, 114, 108)
    return b.a


def xuong_con(w=48, h=22):
    b = Be(w, h)
    than(b, 2, 45, 5, 18, "#d8954c", "#ffe4b8", 5, .7)
    mat_ghe(b, 38, 12, 3)
    b.B(16, 9, 8, 3, "#8a5236", O_)
    net(b, [(8, 3), (30, 11)], "#8a5236", 2)
    soc_nuoc(b, 8, 40, 19)
    return b.a


def ke_deo(w=52, h=46):
    """A shelf by the road: goods on two boards, a tube of bamboo for the coins, nobody there."""
    b = Be(w, h)
    for x in (6, w - 14):
        b.B(x, 12, 4, h - 13, "#a8683e", O_)
    for y in (22, 34):
        b.B(4, y, w - 14, 4, "#d9985e", O_)
        b.R(5, y + 1, w - 16, 1, "#ffe4b8")
    for x, y, c in ((10, 18, "#b8d868"), (18, 18, "#f07aa8"), (27, 18, "#8f68b8"), (12, 30, "#d8c080"), (21, 30, "#a86c38"), (30, 30, "#e8c060")):
        bau(b, x + 2, y + 1, 4, 3, c, O_)
    b.B(w - 9, 20, 7, 18, "#9ac054", O_)
    b.R(w - 8, 21, 2, 16, "#cce488")
    b.R(w - 8, 28, 5, 1, "#6a9a48")
    b.R(w - 7, 20, 3, 1, "#40283c")
    mai_ra(b, 1, w - 8, 3, 14, 7)
    return b.a


def dong_cuoi(n, w=18, h=16):
    """White pebbles, one for every customer who has paid what was due."""
    b = Be(w, h)
    for x, y in ((5, 12), (12, 12), (8, 9), (9, 13), (12, 8), (9, 5))[:n]:
        bau(b, x, y, 3, 2, "#f8f4ec", "#8a8498", "#ffffff", "#d0c8d8")
    return b.a


def bai_dua(k, w=96, h=44):
    """A patch of melons in the sand: planted, creeping, ripe."""
    b = Be(w, h)
    yy, xx = luoi(b)
    r = rng(4)
    for j, y0 in enumerate((8, 22, 36)):
        m = (((xx - w / 2) / (w / 2 - 3)) ** 2 + ((yy - y0) / 6.0) ** 2) <= 1
        b.put(m, "#f4d494")
        b.put(m & (yy < y0 - 2), "#fff0c4")
        b.put(m & (yy > y0 + 3), "#d8ac68")
        for i in range(5):
            x = 12 + i * 17 + (j % 2) * 6
            if k == 0:
                b.R(x, y0 - 3, 1, 4, "#58a040")
                b.R(x - 2, y0 - 4, 2, 2, "#8cd060")
                b.R(x + 1, y0 - 4, 2, 2, "#8cd060")
                continue
            for q in range(9):  # leaves
                a, d = r.random() * 6.28, r.random() * 8
                bau(b, x + np.cos(a) * d, y0 + np.sin(a) * d * .5, 3, 2, ("#78c050", "#5ca848", "#9cd868")[q % 3], "#3a7a40")
            if k == 2:
                bau(b, x + 2, y0 + 1, 5, 4, "#f8cc5c", O_, "#fff0b0", "#dc8c34")
                b.R(x + 1, y0 - 2, 1, 6, "#dc8c34")
            elif i % 2:
                b.R(x - 1, y0 - 2, 2, 2, "#ffe07a")
    return b.a


def den_ben(w=22, h=60):
    """A lantern on a post at the head of the landing, a buffalo painted on its side."""
    b = Be(w, h)
    b.B(3, 6, 4, h - 7, "#a8683e", O_)
    b.R(4, 7, 1, h - 9, "#dca068")
    b.B(3, 6, 14, 3, "#a8683e", O_)
    b.R(13, 9, 1, 3, O_)
    bau(b, 13, 20, 7, 8, "#ffe07a", O_, "#fff8d0", "#f0a83c")
    b.B(10, 11, 7, 3, "#c8463c", O_)
    b.B(10, 27, 7, 3, "#c8463c", O_)
    b.R(10, 19, 5, 3, "#7a4a34")
    b.R(15, 18, 2, 2, "#7a4a34")
    b.R(10, 22, 1, 2, "#7a4a34")
    b.R(14, 22, 1, 2, "#7a4a34")
    b.R(13, 30, 1, 4, "#c8463c")
    return b.a


for n in ("ghe_xeo_dua", "ghe_cu_lao", "thuyen_pho_den", "tau_la", "xuong_con", "ke_deo", "den_ben"):
    VT[n] = globals()[n]()
for n in ("ke_deo",):
    VT[n + ".3"] = tuyet_mai(VT[n], 3, 14)
for k in range(1, 7):
    VT[f"dong_cuoi{k}"] = dong_cuoi(k)
for k in range(3):
    VT[f"bai_dua{k}"] = bai_dua(k)


# ---------------------------------------------------------------- furniture


def chieu_lac(w=56, h=34):
    b = Be(w, h)
    b.B(0, 0, w, h, "#d8c06a", "#8a6a2c")
    for y in range(2, h - 2):
        b.R(2, y, w - 4, 1, "#e8d488" if y % 2 else "#d4b860")
    for x, c in ((6, "#c8463c"), (10, "#4a8a5c"), (w - 13, "#4a8a5c"), (w - 9, "#c8463c")):
        b.R(x, 1, 3, h - 2, c)
    for x, y in ((w // 2 - 9, h // 2 - 5), (w // 2 + 1, h // 2 - 5)):
        b.R(x + 1, y + 2, 7, 6, "#c8463c")
        b.R(x + 3, y, 3, 10, "#c8463c")
        b.R(x + 3, y + 3, 3, 3, "#ffe9a8")
    return b.a


def chuong_gio(w=16, h=24):
    b = Be(w, h)
    b.R(7, 0, 2, 3, O_)
    bau(b, 7.5, 5, 6, 3, "#f8c8b0", O_, "#fff0e4", "#d8907c")
    for x, n, c in ((3, 9, "#fff2d0"), (7, 13, "#a8e0e8"), (11, 8, "#f8b8c8")):
        b.R(x + 1, 8, 1, n, "#a89880")
        bau(b, x + 1.5, 8 + n, 2, 2, c, O_)
        bau(b, x + 1.5, 8 + n - 5, 1.6, 1.6, c, O_)
    return b.a


def den_long_lua(w=16, h=26):
    b = Be(w, h)
    b.R(7, 0, 2, 4, O_)
    b.B(4, 3, 8, 3, "#8a2c34", O_)
    bau(b, 7.5, 12, 7, 7, "#ff7a5a", O_, "#ffc890", "#d8483c")
    for x in (4, 7, 11):
        b.R(x, 7, 1, 11, "#ffd890")
    b.B(4, 18, 8, 3, "#8a2c34", O_)
    b.R(7, 21, 2, 5, "#ffd24d")
    return b.a


def den_keo_quan(w=24, h=34):
    """The lantern in which paper people run round and round."""
    b = Be(w, h)
    b.B(8, h - 8, 8, 5, "#a8683e", O_)
    b.B(4, h - 4, 16, 4, "#c98348", O_)
    b.B(2, 6, 20, 21, "#ffe9a0", O_)
    b.R(3, 7, 18, 6, "#fff8d8")
    for x in (2, 11, 21):
        b.R(x, 6, 1, 21, "#8a2c34")
    b.B(0, 3, 24, 5, "#c8463c", O_)
    b.B(0, 25, 24, 4, "#c8463c", O_)
    b.R(9, 0, 6, 3, "#ffd24d")
    for x, c in ((5, "#4a3a5a"), (14, "#8a3a4a")):  # a rider, and one with a flag
        b.R(x, 17, 5, 3, c)
        b.R(x, 20, 1, 3, c)
        b.R(x + 4, 20, 1, 3, c)
        b.R(x + 1, 13, 2, 4, c)
        b.R(x + 4, 15, 2, 2, c)
    return b.a


def hop_nhac(w=20, h=22):
    b = Be(w, h)
    b.B(1, 10, 18, 11, "#6a4a9a", O_)
    b.R(2, 11, 16, 2, "#9a7ad0")
    b.R(4, 15, 12, 1, "#ffd24d")
    b.R(9, 13, 2, 5, "#ffd24d")
    b.B(2, 2, 16, 9, "#8a68c0", O_)
    b.R(3, 3, 14, 6, "#e8d8ff")
    bau(b, 10, 6, 2, 2, "#ff9ab8", O_)
    b.R(9, 8, 3, 2, "#ff9ab8")
    b.R(19, 14, 1, 3, "#ffd24d")
    return b.a


for n in ("chieu_lac", "chuong_gio", "den_long_lua", "den_keo_quan", "hop_nhac"):
    ND[n] = globals()[n]()


# ---------------------------------------------------------------- icons: 16 x 16


def x16(f):
    VAT[f.__name__] = o16(f)
    return f


@x16
def dua_xiem(b):
    bau(b, 7.5, 9, 6.5, 6, "#8cc850", K_, "#c4ec84", "#5a9a3c")
    b.R(4, 3, 8, 4, "#f0fff0")
    b.R(4, 6, 8, 1, "#a8d8a0")
    b.R(3, 3, 1, 4, K_)
    b.R(12, 3, 1, 4, K_)
    b.R(4, 2, 8, 1, K_)
    net(b, [(8, 5), (11, 0)], "#ff7a8a", 2)


@x16
def keo_dua(b):
    b.B(4, 5, 8, 7, "#fff2d0", K_)
    b.R(5, 6, 6, 2, "#ffffff")
    b.R(5, 9, 6, 1, "#8cc850")
    da_giac(b, [(4, 8), (0, 5), (0, 12)], "#8cc850", K_)
    da_giac(b, [(11, 8), (15, 5), (15, 12)], "#8cc850", K_)


@x16
def muc_nang(b):
    da_giac(b, [(8, 0), (13, 5), (11, 10), (5, 10), (3, 5)], "#f0b88c", K_)
    b.R(6, 4, 1, 4, "#ffdcb8")
    b.R(9, 5, 1, 3, "#d88c5c")
    for i, x in enumerate((4, 6, 8, 10)):
        b.R(x, 11, 1, 4 - i % 2, "#d88c5c")
        b.R(x + 1, 11, 1, 3 - i % 2, K_)
    b.R(6, 8, 1, 1, "#40283c")
    b.R(9, 8, 1, 1, "#40283c")


@x16
def chen_men(b):
    yy, xx = luoi(b)
    m = (yy >= 5) & (yy < 13) & (np.abs(xx - 7.5) < 7.4 - (yy - 5) * .55)
    b.put(nb(m) & ~m, K_)
    b.put(m, "#f4faff")
    b.put(m & (xx > 10), "#c8d8ec")
    b.B(5, 13, 6, 2, "#c8d8ec", K_)
    b.R(2, 6, 12, 1, "#3a6ac0")
    net(b, [(4, 9), (7, 8), (10, 10)], "#3a6ac0")
    b.R(10, 9, 2, 2, "#3a6ac0")


@x16
def huong_tram(b):
    for x, y in ((6, 3), (8, 1), (10, 3)):
        b.R(x, y + 1, 1, 9, "#a8683e")
        b.R(x, y, 1, 1, "#ff6a4a")
    b.B(3, 9, 10, 6, "#8a9a5c", K_)
    b.R(4, 10, 8, 1, "#c4d48c")
    b.R(6, 12, 4, 1, "#5a6a3c")
    b.R(8, 0, 1, 1, "#e0dce8")


@x16
def che_may(b):
    b.B(2, 6, 12, 9, "#d8ecd0", K_)
    b.R(3, 7, 10, 2, "#f4fff0")
    b.B(4, 3, 8, 4, "#d8ecd0", K_)
    b.R(5, 1, 6, 2, "#e8bc5c")
    da_giac(b, [(8, 14), (5, 11), (8, 8), (11, 11)], "#58a064", K_)
    b.R(8, 9, 1, 5, "#c4ec84")


@x16
def khan_tho_cam(b):
    b.B(1, 2, 14, 12, "#3a3468", K_)
    for y, c in ((3, "#f0508a"), (6, "#ffd24d"), (9, "#58c0a0"), (12, "#f0508a")):
        for x in range(2, 14, 2):
            b.R(x + (y // 3) % 2, y, 1, 1, c)
        b.R(2, y + 1, 12, 1, c if y != 6 else "#e8483c")
    for x in range(2, 14, 3):
        b.R(x, 14, 1, 2, "#ffd24d")


@x16
def kinh_van_hoa(b):
    net(b, [(3, 13), (12, 4)], K_, 6)
    net(b, [(3, 13), (12, 4)], "#8a68c0", 4)
    net(b, [(5, 9), (8, 6)], "#ffd24d", 2)
    bau(b, 12, 4, 3.6, 3.6, "#ffffff", K_)
    b.R(11, 2, 2, 2, "#ff7a8a")
    b.R(13, 4, 2, 2, "#ffd24d")
    b.R(11, 5, 2, 2, "#58b0e8")
    b.R(10, 4, 1, 2, "#7ad0a0")


@x16
def so_co_la(b):
    b.B(2, 2, 12, 12, "#7a4a34", K_)
    for x in (3, 7, 11):
        for y in (3, 6):
            b.R(x, y, 2, 2, "#a8704c")
    b.B(1, 8, 14, 7, "#e8483c", K_)
    b.R(2, 9, 12, 1, "#ff9a7a")
    b.R(5, 11, 6, 2, "#ffd24d")


@x16
def soi_trang(b):
    bau(b, 7.5, 9, 6.5, 4.6, "#f8f4ec", "#6a6478", "#ffffff", "#ccc4d8")
    b.R(4, 6, 3, 1, "#ffffff")


@x16
def coi_ca(b):
    net(b, [(2, 11), (13, 5)], K_, 5)
    net(b, [(2, 11), (13, 5)], "#fff6e4", 3)
    b.R(5, 8, 1, 2, K_)
    b.R(8, 7, 1, 2, K_)
    b.R(11, 5, 1, 2, K_)
    net(b, [(13, 5), (15, 1)], "#8a5236")
    net(b, [(2, 11), (1, 15)], "#8a5236")


@x16
def den_giay(b):
    b.R(7, 0, 2, 2, K_)
    bau(b, 7.5, 7.5, 6, 6, "#ffe07a", K_, "#fff8d0", "#f0a83c")
    b.B(4, 1, 8, 2, "#c8463c", K_)
    b.B(4, 12, 8, 2, "#c8463c", K_)
    b.R(5, 7, 5, 3, "#7a4a34")
    b.R(10, 6, 2, 2, "#7a4a34")
    b.R(7, 14, 1, 2, "#c8463c")


@x16
def thu_ong_sau(b):
    for y in (6, 4, 2):
        b.B(1 + (y // 2) % 2, y, 13, 8, "#fff6e0", K_)
        net(b, [(2 + (y // 2) % 2, y + 1), (7, y + 4), (12, y + 1)], "#d8c8a0")
    b.R(7, 2, 2, 12, "#c8463c")
    for x, y in ((3, 14), (6, 15), (10, 14), (12, 15)):
        b.R(x, y, 1, 1, "#f4d494")


@x16
def ao_ut(b):
    da_giac(b, [(5, 2), (10, 2), (15, 5), (13, 8), (11, 7), (11, 14), (4, 14), (4, 7), (2, 8), (0, 5)], "#a8c0d0", K_)
    b.R(6, 2, 3, 1, "#fff2d0")
    b.R(7, 4, 1, 9, "#d8e4ec")
    for y in (6, 9, 12):
        b.R(7, y, 1, 1, "#7a5a4a")
    b.R(5, 10, 2, 2, "#e8c890")


@x16
def noi_lung(b):
    b.B(2, 4, 12, 9, "#b8c0d0", K_)
    b.R(3, 5, 3, 7, "#e4ecf8")
    b.B(0, 5, 3, 3, "#8a94a8", K_)
    b.B(13, 5, 3, 3, "#8a94a8", K_)
    b.R(1, 3, 14, 1, K_)
    b.R(7, 8, 4, 3, "#7fd0f4")
    b.R(6, 9, 1, 1, K_)


@x16
def doi_dep(b):
    for x in (2, 9):
        b.B(x, 2, 5, 12, "#d8a860", K_)
        b.R(x + 1, 3, 1, 9, "#f4d49c")
        net(b, [(x + 1, 7), (x + 2, 4), (x + 3, 7)], "#c8463c")
    b.R(4, 15, 1, 1, "#7fd0f4")
    b.R(11, 15, 1, 1, "#7fd0f4")


@x16
def goi_giay(b):
    b.B(4, 6, 8, 7, "#fff6e0", K_)
    b.R(5, 7, 6, 1, "#ffffff")
    b.R(7, 6, 2, 7, "#e8483c")
    b.R(4, 9, 8, 1, "#e8483c")
    b.R(7, 0, 1, 6, "#e8483c")


@x16
def o_chim(b):
    bau(b, 7.5, 11, 7, 4, "#b8844c", K_)
    for x in range(2, 14, 3):
        net(b, [(x, 9), (x + 2, 13)], "#e8c080")
    for x in (4, 8, 11):
        b.B(x - 1, 5, 4, 5, "#ffe07a", K_)
        b.R(x, 6, 1, 1, "#40283c")
        b.R(x + 1, 7, 1, 1, "#f08a3c")


@x16
def la_dua(b):
    net(b, [(1, 2), (6, 4), (11, 9), (14, 15)], "#8a9a3c", 2)
    for i in range(7):
        x, y = 2 + i * 1.7, 2.6 + i * 1.5
        net(b, [(x, y), (x - 1, y + 5)], "#58a048", 1)
        net(b, [(x, y), (x + 4, y - 2 + i * .2)], "#8cc850", 1)


if __name__ == "__main__":
    from PIL import Image

    o = Be(760, 420)
    o.R(0, 0, 760, 230, "#4aace8")
    o.R(0, 230, 760, 190, "#f4d8a0")
    x = 4
    for n in ("ghe_xeo_dua", "ghe_cu_lao", "thuyen_pho_den", "tau_la", "xuong_con"):
        q = VT[n]
        o.dan(q, x, 200 - q.shape[0])
        x += q.shape[1] + 10
    x = 4
    for n in ["ke_deo", "ke_deo.3", "den_ben"] + [f"dong_cuoi{k}" for k in (1, 3, 6)] + [f"bai_dua{k}" for k in range(3)]:
        q = VT[n]
        o.dan(q, x, 296 - q.shape[0])
        x += q.shape[1] + 6
    for n in ("chieu_lac", "chuong_gio", "den_long_lua", "den_keo_quan", "hop_nhac"):
        q = ND[n]
        o.dan(q, x, 296 - q.shape[0])
        x += q.shape[1] + 6
    l = "dua_xiem keo_dua muc_nang chen_men huong_tram che_may khan_tho_cam kinh_van_hoa so_co_la soi_trang coi_ca den_giay thu_ong_sau ao_ut noi_lung doi_dep goi_giay o_chim la_dua dua_cat hoa_chuong".split()
    for i, n in enumerate(l):
        q = np.kron(VAT[n], np.ones((3, 3, 1), np.uint8))
        o.dan(q, 4 + i % 14 * 53, 306 + i // 14 * 52)
    from cay import CAY
    for i, n in enumerate(("dua_cat", "hoa_chuong")):
        for j in range(2):
            q = np.kron(CAY[n][j], np.ones((3, 3, 1), np.uint8))
            o.dan(q, 400 + i * 110 + j * 53, 358)
    Image.fromarray(o.a).resize((1520, 840), 0).save("/tmp/x/ghe.png")
