"""What the village's customs put in front of the houses (data/nam/le.txt): a lantern, a broom, a sapling with its stake, the
bamboo tube for the school, the board with the prices, the mats of the full moon, the rope before the resting wood."""

from cay_dep import *
from vuon import _bong

LE = {}


def le_(ten):
    def g(f):
        for m in range(4):
            LE[f"v/{ten}.{m}"] = f(m)
        return f

    return g


@le_("den_ngo")
def den_ngo(m):
    """A low post with a paper lantern on a hook."""
    b = Nha(18, 32, m)
    b.B(11, 7, 4, 24, GO[2], "#4c2c28")
    b.R(12, 8, 1, 22, GO[0])
    b.B(9, 28, 8, 4, "#c0b4b0", "#5c5064")
    b.R(3, 5, 12, 3, "#4c2c28")
    b.R(4, 6, 10, 1, GO[1])
    b.B(1, 9, 9, 10, "#fff0b0", "#8a5a1c")
    b.R(2, 10, 2, 8, "#ffd878")
    b.R(5, 10, 2, 8, "#fffbe0")
    b.R(8, 10, 1, 8, "#f0b850")
    b.R(2, 8, 7, 1, "#c8604a")
    b.R(2, 19, 7, 1, "#c8604a")
    b.R(5, 20, 1, 3, "#c8604a")
    if m == 3:
        b.R(3, 4, 12, 2, "#ffffff")
        b.R(2, 7, 7, 1, "#ffffff")
    return b.a


@le_("choi_ngo")
def choi_ngo(m):
    """A straw broom stuck upside down into a stone, as they stand before the doors."""
    b = Nha(16, 30, m)
    b.B(5, 25, 7, 5, "#c0b4b0", "#5c5064")
    b.R(6, 26, 5, 1, "#ece4de")
    b.R(7, 11, 3, 15, "#5a3422")
    b.R(8, 11, 1, 15, "#d8a060")
    p = b.da_giac((5, 11), (11, 11), (15, 1), (12, 0), (8, 2), (4, 0), (1, 1))
    b.muc(p, "#6c4420")
    b.put(p, "#f0c860")
    b.put(p & ((b.xx + b.yy // 3) % 3 == 0), "#c89038")
    b.R(5, 9, 7, 2, "#c8504a")
    if m == 3:
        b.R(3, 0, 9, 1, "#ffffff")
    return b.a


@le_("ong_tre")
def ong_tre(m):
    """A bamboo tube with a slit, hung with a red ribbon; a little book is painted on it."""
    b = Nha(18, 34, m)
    b.B(7, 20, 4, 13, GO[2], "#4c2c28")
    b.R(8, 21, 1, 11, GO[0])
    b.B(4, 3, 10, 20, "#8cc850", "#2c5c30")
    b.R(5, 4, 2, 18, "#c4ec84")
    b.R(11, 4, 2, 18, "#64a03c")
    for y in (9, 16):
        b.R(4, y, 10, 1, "#3c7434")
    b.R(5, 1, 8, 3, "#e8f4c0")
    b.R(6, 2, 6, 1, "#2c3c24")
    b.B(6, 11, 6, 4, "#ffffff", "#5c5064")
    b.R(9, 11, 1, 4, "#5c5064")
    b.R(4, 17, 10, 2, "#e84c50")
    b.R(13, 18, 2, 5, "#e84c50")
    if m == 3:
        b.R(4, 0, 10, 2, "#ffffff")
    return b.a


@le_("bang_gia")
def bang_gia(m):
    """A slate on two legs: every price once."""
    b = Nha(30, 32, m)
    for x in (4, 23):
        b.B(x, 6, 4, 26, GO[1], "#4c2c28")
        b.R(x + 1, 7, 1, 24, GO[0])
    b.B(1, 3, 28, 19, GO[1], "#4c2c28")
    b.B(3, 5, 24, 15, "#2c5448", "#1c3430")
    for i, (w, c) in enumerate(((7, "#f8f4e0"), (9, "#ffe08c"), (6, "#f8f4e0"))):
        b.R(5, 7 + i * 4, w, 1, c)
        b.R(18, 7 + i * 4, 6, 1, "#f8f4e0")
    if m == 3:
        b.R(1, 1, 28, 2, "#ffffff")
    return b.a


@le_("chieu_com")
def chieu_com(m):
    """Two mats side by side with a low tray on each: bowls, a fish, greens."""
    b = Nha(74, 34, m)
    for x0, c, d in ((0, "#f0b87c", "#d0885c"), (38, "#e8d088", "#c0a45c")):
        b.B(x0, 2, 36, 31, c, "#6c4630")
        for y in range(4, 31, 4):
            b.R(x0 + 1, y, 34, 1, d)
        b.R(x0 + 2, 3, 1, 29, "#d8504c")
        b.R(x0 + 33, 3, 1, 29, "#d8504c")
        q = np.hypot((b.xx - x0 - 17.5) / 12, (b.yy - 16.5) / 8.5) <= 1
        b.put(q, "#c8784c")
        b.muc(q, "#5a2c20")
        b.put(np.hypot((b.xx - x0 - 17.5) / 10.5, (b.yy - 16) / 7) <= 1, "#e8a46c")
        for x, y, k in ((-7, -2, "#ffffff"), (6, -3, "#7cc050"), (-2, 2, "#e8704c"), (7, 3, "#ffffff"), (-8, 3, "#ffd24d"), (0, -4, "#ffffff")):
            b.B(x0 + 16 + x, 15 + y, 5, 4, k, "#4c3040")
            b.R(x0 + 17 + x, 16 + y, 2, 1, "#fffbe8")
    return b.a


@le_("bien_nghi")
def bien_nghi(m):
    """A rope between two posts and a board with a sleeping tree on it."""
    b = Nha(54, 34, m)
    for x in (2, 47):
        b.B(x, 8, 5, 26, GO[1], "#4c2c28")
        b.R(x + 1, 9, 1, 24, GO[0])
    for x in range(7, 47):
        y = 14 + int(5 * np.sin((x - 7) / 40 * np.pi))
        b.R(x, y, 1, 2, "#e8c070" if x % 4 < 2 else "#a8783c")
        b.R(x, y + 2, 1, 1, "#6c4420")
    b.B(15, 9, 25, 19, GO[0], "#4c2c28")
    b.R(16, 10, 23, 1, "#fff0c8")
    q = np.hypot(b.xx - 25, b.yy - 16) <= 4.5
    b.put(q, "#58b04c")
    b.muc(q, "#2c5c30")
    b.R(24, 21, 3, 5, "#8c5838")
    b.R(23, 16, 2, 1, "#1c3c24")
    b.R(26, 16, 2, 1, "#1c3c24")
    for x, y in ((31, 14), (34, 12)):
        b.R(x, y, 3, 1, "#4c2c28")
        b.R(x + 1, y + 1, 1, 1, "#4c2c28")
        b.R(x, y + 2, 3, 1, "#4c2c28")
    if m == 3:
        b.R(15, 7, 25, 2, "#ffffff")
    return b.a


def cay_tet(n):
    """The tree of a New Year, n years later: a rod with five leaves, a sapling, a young tree."""

    def f(m):
        if n == 0:
            b = Nha(18, 28, m)
            b.R(12, 8, 2, 19, "#c89058")
            b.R(8, 9, 2, 18, "#6c4428")
            b.R(8, 9, 1, 18, "#a87448")
            b.R(9, 15, 4, 2, "#d8504c")
            if m != 3:
                c = [("#a8e868", "#58b04c"), ("#7cd050", "#3c9040"), ("#f4b84c", "#d07830"), ("#fff", "#fff")][m]
                for x, y in ((5, 9), (10, 6), (7, 3), (12, 10), (4, 13)):
                    q = np.hypot((b.xx - x - 0.5) / 3, (b.yy - y - 0.5) / 2) <= 1
                    b.put(q, c[1])
                    b.R(x - 1, y - 1, 3, 1, c[0])
            b.R(4, 25, 11, 3, "#8c5638" if m != 3 else "#ffffff")
            b.R(5, 25, 9, 1, "#b87c50" if m != 3 else "#ffffff")
            return b.a
        return cay_tron(["non", "xanh", "dam"][n - 1] if ["non", "xanh", "dam"][n - 1] in LA5 else "xanh", m, 40 + n, (30, 42, 54)[n - 1], (38, 52, 64)[n - 1], tw=(4, 6, 8)[n - 1])

    return f


for n_ in range(4):
    le_(f"cay_tet{n_}")(cay_tet(n_))
if __name__ == "__main__":
    p = Pix(w=640, h=330)
    co(p, 5)
    x = y = 8
    hh = 0
    for m in (0, 2, 3):
        for n, a in LE.items():
            if not n.endswith(f".{m}"):
                continue
            h, w = a.shape[:2]
            if x + w > 630:
                x, y, hh = 8, y + hh + 6, 0
            p.blit(a, x, y)
            x += w + 8
            hh = max(hh, h)
    cv2.imwrite("/tmp/le_lang.png", cv2.resize(p.a, None, fx=2, fy=2, interpolation=cv2.INTER_NEAREST)[..., ::-1])
