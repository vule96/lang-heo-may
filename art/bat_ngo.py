"""What unexpected things look like: the torrent over the bridge, giants of the field, the stone from the sky, the white fox,
the ships of the dead, and small keepsakes."""

from hoi import *

MUC = "#40283c"


def lu(w=164, h=64):
    """The river where the bridge was: it covers the middle of the planks painted on the ground, the stumps stay (flat)."""
    b = Be(w, h)
    yy, xx = luoi(b)
    r = np.random.default_rng(4)
    trai = 33 + np.repeat(r.integers(-4, 5, h // 4 + 1), 4)[:h]
    phai = 131 + np.repeat(r.integers(-4, 5, h // 4 + 1), 4)[:h]
    m = (xx > trai[:, None]) & (xx < phai[:, None])
    b.put(m, "#5ab5ef")
    dong = np.sin(xx / 6.0 + np.sin(yy / 9.0) * 2.4) + 0.5 * np.sin(xx / 2.7 + yy / 17.0)  # it runs down
    b.put(m & (dong > 0.9), "#8cd0f8")
    b.put(m & (dong > 1.28), "#e8f8ff")
    b.put(m & (dong < -1.1), "#4a9cd8")
    b.put(m & ((xx == trai[:, None] + 1) | (xx == phai[:, None] - 1)), TOI)
    b.put(m & ((xx == trai[:, None] + 2) | (xx == phai[:, None] - 2)) & (yy % 3 > 0), "#e8f8ff")
    for x, y, l, d in ((46, 10, 24, 5), (84, 36, 28, -6), (106, 14, 18, 7), (58, 50, 20, 3)):  # planks adrift, foam behind them
        for i in range(l):
            q = y + i * d // l
            b.R(x + i, q - 2, 1, 1, "#e8f8ff")
            b.R(x + i, q, 1, 7, TOI)
            b.R(x + i, q + 1, 1, 4, "#dca068")
            b.R(x + i, q + 5, 1, 1, "#a86a40")
        b.R(x - 3, y - 1, 3, 7, "#e8f8ff")
    return b.a


VT["lu"] = lu()


def bi_khong_lo(w=92, h=74):
    b = Be(w, h)
    for dx in (0, 1, -1, 2, -2, 3, -3)[::-1]:  # ribs from the outside in
        rx = 19 - abs(dx) * 1.6
        bau(b, w / 2 + dx * 9.5, 44 + abs(dx) * 1.2, rx, 27 - abs(dx) * 1.5, ("#f0a03c", "#e88c30")[abs(dx) % 2], MUC, "#ffc868", "#b85c24")
    b.B(w // 2 - 5, 8, 11, 14, "#7ab04a", MUC)
    b.R(w // 2 - 3, 9, 3, 11, "#a8d468")
    for x, y in ((10, 60), (66, 62)):
        bau(b, x + 8, y, 10, 6, "#58a04a", MUC)
        b.R(x + 2, y, 12, 1, "#a8d468")
    return b.a


def cai_khong_lo(w=92, h=72):
    b = Be(w, h)
    yy, xx = luoi(b)
    for cx, cy, rx, ry, c in ((19, 48, 18, 20, "#4f9446"), (73, 48, 18, 20, "#4f9446"), (30, 55, 24, 15, "#64ac54"), (62, 55, 24, 15, "#64ac54")):
        bau(b, cx, cy, rx, ry, c, MUC, tone_k(c, 0.3), dk(c, 0.18))
    m = bau(b, 46, 36, 32, 31, "#b4e084", MUC, "#d8f4a8", "#88c462")
    for k in (-1, 1):  # two leaves folded over the heart
        q = m & (((xx - 46 - k * 21) / 27.0) ** 2 + ((yy - 40) / 34.0) ** 2 <= 1)
        r = q & ~(((xx - 46 - k * 21.8) / 26.0) ** 2 + ((yy - 40) / 33.0) ** 2 <= 1)
        b.put(r, "#5ca44e")
        b.put(np.roll(r, k, 1) & m & ~r, "#ecfcc8")
    for i in range(30):  # veins rise from the stalk
        b.R(46, 64 - i, 1 + (i < 12), 1, "#ecfcc8")
        for k in (-1, 1):
            if i < 24:
                b.R(46 + k * (i * 9 // 10 + i * i // 90), 60 - i, 1, 1, "#ecfcc8")
            if i < 15:
                b.R(46 + k * (12 + i), 47 - i // 3, 1, 1, "#ecfcc8")
    return b.a


VT["bi_khong_lo"], VT["cai_khong_lo"] = bi_khong_lo(), cai_khong_lo()


def da_troi(w=48, h=40):
    b = Be(w, h)
    m = bau(b, 24, 23, 21, 16, "#5a5470", "#241c34", "#8a84a8", "#3c3650")
    r = np.random.default_rng(9)
    for x, y in ((14, 14), (30, 28), (34, 14), (20, 30), (10, 24)):  # pits
        bau(b, x, y, 3.4, 2.6, "#3c3650", "#2c2640", "#3c3650")
    x, y = 8, 24
    for i in range(34):  # a crack that still glows
        x += 1
        y += int(r.integers(-1, 2))
        if 0 <= y < h and m[y, x]:
            b.R(x, y, 1, 2, "#7ce8f0")
            b.R(x, y, 1, 1, "#e8ffff")
    return b.a


def ho_da(w=104, h=64):
    """The pit it has torn (flat)."""
    b = Be(w, h)
    yy, xx = luoi(b)
    a = np.arctan2(yy - 32, (xx - 52) * 0.62)
    k = 1 + 0.07 * np.sin(a * 9) + 0.05 * np.sin(a * 17 + 1)
    d = np.hypot((xx - 52) / 50, (yy - 32) / 30) / k
    for q, c in ((1, "#8a5a3a"), (0.9, "#c08a5c"), (0.74, "#7a4c34"), (0.6, "#5a3628"), (0.36, "#42261e")):
        b.put(d < q, c)
    r = np.random.default_rng(2)
    for _ in range(26):
        t, q = r.random() * 6.28, 0.8 + r.random() * 0.24
        b.R(int(52 + 50 * q * np.cos(t)) - 1, int(32 + 30 * q * np.sin(t)) - 1, 3, 2, "#a0705044"[:7])
    return b.a


VT["da_troi"], VT["ho_da"] = da_troi(), ho_da()


CAO = """
......#.......#...........
.....#w#.....#w#..........
.....#wp#...#pw#..........
....#wpp#####ppw#.........
....#wpwwwowwwpw#.........
....#wwwwwowwwww#....##...
....#wwwwwwwwwww#...#oo#..
....#w#rwwwwwr#w#..#owwo#.
....#ww#wwwww#ww#..#wwww#.
...#wwwwwwwwwwwww##wwwwws#
....##wwww#wwww##.#wwwwws#
......#wwwwwww#...#wwwwws#
.......##www##...#wwwwwss#
.......#wwwww#..#wwwwwwss#
......#wwwwwww##wwwwwwwss#
......#wwwwwwwsswwwwwwwss#
.....#wwwwwwwwwswwwwwwsss#
.....#wwwwwwwwwwswwwwwss#.
.....#wwswwwswwwwswwwsss#.
.....#wwswwwswwwwsswsss#..
.....#wwswwwswwwwss####...
.....#wwswwwswwwss#.......
.....#wwswwwswwsss#.......
......####.#######........
"""
CAO_BAY = """
..#.......#...................
.#w#.....#w#..................
.#wp#...#pw#..................
#wpp#####ppw#.................
#wpwwwowwwpw#...........###...
#wwwwwowwwww#..........#oww#..
#wwwwwwwwwww#.########.#wwwws#
#w##wwwww##w##wwwwwwww##wwwws#
#wwwwwwwwwwwwwwwwwwwwwwwwwwws#
wwwwwwwwwwwwwwwwwwwwwwwwwwwss#
.##wwww#wwww##wwwwwwwwwswwwss#
...#wwwwwww#wwwwwwwwwwwsswss#.
....##www##wwwwwwwwwwwssssss#.
......###wwwwswwwwwwswwwss##..
.....#wwwwwswwwww#mmmmmmmm#...
.....#wwww##wwww#mkmkmkmkmk#..
......####..####.##########...
"""


def ve_chu(t, k):
    """A picture from letters."""
    d = t.strip("\n").split("\n")
    b = Be(max(map(len, d)), len(d))
    for y, r in enumerate(d):
        for x, c in enumerate(r):
            if c in k:
                b.R(x, y, 1, 1, k[c])
    return b.a


MAU_CAO = {"#": "#4c4470", "w": "#ffffff", "s": "#ccc8e4", "p": "#ff9aa4", "o": "#ff9a5a", "r": "#c8483c", "m": "#a8a4b4", "k": "#5a5468"}
VT["cao_trang"], VT["cao_bay"] = ve_chu(CAO, MAU_CAO), ve_chu(CAO_BAY, MAU_CAO)


def thuyen_ma(w=128, h=104):
    b = Be(w, h)
    yy, xx = luoi(b)
    go, sang, bu = "#6a8ab0", "#a8d0e8", "#d8f0f8"
    day = 100 - ((xx - 62) / 56.0) ** 4 * 26
    m = (yy > 72 - ((xx - 62) / 60.0) ** 2 * -14 * -1) & (yy < day) & (abs(xx - 62) < 57)
    b.put(nb(m) & ~m, "#2c4468")
    b.put(m, go)
    b.put(m & (yy % 7 == 0), "#4c6a90")
    b.put(m & (yy < 76), sang)
    for x, y, bw, bh in ((58, 8, 4, 66), (28, 26, 3, 46), (90, 28, 3, 44)):
        b.B(x, y, bw, bh, go, "#2c4468")
    for cx, y0, hh, ww in ((60, 12, 50, 24), (29, 30, 32, 15), (91, 32, 32, 15)):  # torn sails
        p = (yy >= y0) & (yy < y0 + hh) & (abs(xx - cx) < ww * (0.55 + 0.45 * (yy - y0) / hh)) & ~((yy + xx * 3) % 23 < 3)
        p &= ~((yy > y0 + hh - 7) & ((xx // 5) % 2 == 0))
        b.put(nb(p) & ~p & (yy < 74), "#4c6a90")
        b.put(p, sang)
        b.put(p & ((yy - y0) % 9 < 1), go)
        b.put(p & (xx < cx - ww * 0.25), bu)
    for x in (14, 108):
        b.B(x, 58, 7, 10, "#fff0b0", "#2c4468")
        b.R(x + 2, 55, 3, 3, "#2c4468")
    return b.a


VT["thuyen_ma"] = thuyen_ma()


def thung_roi(w=52, h=34):
    """A crate that has burst open, and what fell out of it."""
    b = Be(w, h)
    b.B(4, 4, 30, 24, "#dca068", TOI)
    for y in (10, 16, 22):
        b.R(5, y, 28, 1, "#a86a40")
    b.R(5, 5, 28, 2, "#f0c088")
    for i in range(12):
        b.R(8 + i * 2, 6 + i * 2 - 1, 3, 2, "#a86a40")
    b.B(30, 20, 18, 5, "#dca068", TOI)
    for x, y, c in ((36, 27, "#d8584a"), (43, 25, "#4f8ed0"), (26, 28, "#58ac64")):
        b.B(x, y, 8, 5, c, TOI)
        b.R(x + 2, y + 1, 1, 3, "#ffffff")
    return b.a


VT["thung_roi"] = thung_roi()


def dau_x(w=18, h=13):
    b = Be(w, h)
    for i in range(16):
        y = 1 + i * 10 // 15
        for q in (y, 11 - y):
            b.R(1 + i, q - 1, 2, 3, TOI)
    for i in range(15):
        y = 1 + i * 10 // 15
        b.R(1 + i, y, 2, 1, "#e8b878")
        b.R(1 + i, 11 - y, 2, 1, "#f8d8a0")
    return b.a


VT["dau_x"] = dau_x()


def giay_roi(w=46, h=24):
    b = Be(w, h)
    for x, y in ((2, 9), (17, 2), (30, 12)):
        b.B(x, y, 13, 10, "#fffdf0", "#8a7c98")
        [b.R(x + 2, y + 2 + i * 2, 9 - i % 2 * 3, 1, "#8a7c98") for i in range(3)]
    return b.a


VT["giay_roi"] = giay_roi()


def chai_cat(w=20, h=12):
    b = Be(w, h)
    b.B(6, 2, 13, 9, "#a8e0d0", "#2c6a64")
    b.B(1, 4, 6, 5, "#a8e0d0", "#2c6a64")
    b.R(0, 5, 2, 3, "#b8804c")
    b.B(9, 4, 8, 5, "#fff8e0", "#c8a878")
    b.R(8, 3, 9, 1, "#e8fff8")
    return b.a


VT["chai_cat"] = chai_cat()


def chuot(w=16, h=10):
    b = Be(w, h)
    bau(b, 6, 6, 5, 3.2, "#a89cb4", MUC)
    b.R(2, 1, 3, 3, MUC)
    b.R(3, 2, 1, 1, "#f4a8b4")
    b.R(3, 5, 1, 1, MUC)
    [b.R(10 + i, 6 + (i // 2) % 2, 1, 1, "#e08c9c") for i in range(6)]
    return b.a


def nhim(w=22, h=16):
    b = Be(w, h)
    bau(b, 12, 8, 9, 7, "#8a6248", MUC, "#b88a62")
    for i in range(16):
        b.R(5 + (i * 5) % 15, 2 + (i * 7) % 9, 1, 2, "#e8c8a0")
    bau(b, 4, 11, 3.6, 3, "#f0d0a8", MUC)
    b.R(0, 11, 2, 2, MUC)
    b.R(4, 10, 1, 1, MUC)
    return b.a


VT["chuot"], VT["nhim"] = chuot(), nhim()


def hinh_do(f, w=16, h=16):
    b = Be(w, h)
    f(b)
    return b.a


def _ban_do(b):
    b.B(1, 2, 14, 12, "#ecd2a0", MUC)
    b.R(2, 3, 12, 1, "#fff0c8")
    for x, y in ((3, 11), (5, 10), (6, 8), (8, 7), (10, 7)):
        b.R(x, y, 1, 1, "#a8683e")
    for i in range(4):
        b.R(10 + i, 4 + i, 1, 1, "#d8342f")
        b.R(13 - i, 4 + i, 1, 1, "#d8342f")
    b.R(4, 4, 3, 2, "#58ac64")


def _ga_gom(b):
    bau(b, 8, 10, 6, 4.6, "#e8a878", MUC)
    bau(b, 4, 5, 3, 3, "#e8a878", MUC)
    b.R(3, 0, 3, 2, "#d8342f")
    b.R(0, 5, 2, 2, "#ffd24d")
    b.R(4, 4, 1, 1, MUC)
    b.B(12, 3, 4, 7, "#5ab0c8", MUC)
    b.R(6, 9, 4, 1, "#5ab0c8")


def _chuong_bac(b):
    yy, xx = luoi(b)
    m = (yy >= 4) & (yy < 13) & (abs(xx - 7.5) < 2.6 + (yy - 4) * 0.42)
    b.put(nb(m) & ~m, MUC)
    b.put(m, "#c8d4e8")
    b.put(m & (xx < 6), "#ffffff")
    b.R(2, 12, 12, 1, "#8c9cc0")
    b.R(6, 13, 4, 2, MUC)
    b.R(7, 0, 2, 4, "#d8342f")
    b.R(5, 1, 6, 1, "#d8342f")


def _vong_oc(b):
    for i in range(12):
        t = i * 6.283 / 12
        x, y = int(round(7.5 + 6 * np.cos(t))), int(round(7.5 + 6 * np.sin(t)))
        b.B(x - 1, y - 1, 3, 3, ("#ffe0c8", "#f8b0a0", "#ffffff")[i % 3], "#a8685c")


def _den_bao(b):
    b.B(4, 4, 8, 9, "#fff0b0", MUC)
    b.R(6, 6, 4, 5, "#a8ecff")
    b.R(7, 7, 2, 3, "#ffffff")
    b.R(3, 13, 10, 2, "#6a8ab0")
    b.R(4, 2, 8, 2, "#6a8ab0")
    b.R(7, 0, 2, 2, MUC)


for n, f in dict(ban_do_cu=_ban_do, ga_gom=_ga_gom, chuong_bac=_chuong_bac, vong_oc=_vong_oc, den_bao=_den_bao).items():
    VAT[n] = hinh_do(f)


if __name__ == "__main__":
    b = Be(420, 330)
    b.R(0, 0, 420, 330, "#9ade6c")
    for n, x, y in (("lu", 4, 4), ("bi_khong_lo", 180, 4), ("cai_khong_lo", 280, 4), ("ho_da", 4, 80), ("da_troi", 32, 84), ("cao_trang", 120, 80), ("cao_bay", 160, 84), ("thuyen_ma", 200, 84), ("thung_roi", 4, 150), ("dau_x", 70, 150), ("giay_roi", 100, 150), ("chai_cat", 160, 150), ("chuot", 160, 170), ("nhim", 160, 186)):
        b.dan(VT[n], x, y)
    for i, n in enumerate(("ban_do_cu", "ga_gom", "chuong_bac", "vong_oc", "den_bao")):
        b.dan(VAT[n], 8 + i * 22, 200)
    from PIL import Image

    Image.fromarray(b.a[:240]).resize((1260, 720), 0).save("/tmp/bn.png")
