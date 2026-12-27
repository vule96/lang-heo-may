"""Final look: version E art laid out with version A's wide view. New props that the wide farm needs."""

from e_ui import *
import e_face


def lum(kind="tre", w=112, h=86, seed=3):
    """Bamboo grove: straight canes with joints under a scalloped crown."""
    a = np.zeros((h, w, 4), np.uint8)
    r = rng(seed)
    yy, xx = np.mgrid[0:h, 0:w]
    xs = sorted(set(int(v) for v in np.linspace(6, w - 9, int(w / 6.2)) + r.integers(-1, 2, int(w / 6.2))))
    for i, x in enumerate(xs):
        b = h - 3 - int(r.integers(0, 7))
        t = int(h * 0.30)
        a[t:b, x : x + 5] = (*C("#1f5a40"), 255)
        a[t:b, x + 1] = (*C("#c8ee7c"), 255)
        a[t:b, x + 2] = (*C("#8ed058"), 255)
        a[t:b, x + 3] = (*C("#55a24a"), 255)
        for y in range(t + int(r.integers(2, 9)), b - 2, 10):
            a[y, x + 1 : x + 4] = (*C("#2f7a48"), 255)
            a[y + 1, x + 1 : x + 3] = (*C("#e6fbaa"), 255)
        a[b - 1, x : x + 5] = (*C("#1f5a40"), 255)
    crown = cay(
        "xanh",
        seed + 4,
        w,
        int(h * 0.72),
        [(dx, dy, 0.17) for dx in np.linspace(-0.86, 0.86, 9) for dy in (0.30,)]
        + [(dx, 0.52, 0.19) for dx in np.linspace(-0.8, 0.8, 8)]
        + [(dx, 0.72, 0.17) for dx in np.linspace(-0.86, 0.86, 9)],
        False,
    )
    z = crown[..., 3] > 0
    q = a[: crown.shape[0]]
    q[z] = crown[z]
    # hanging leaf tips so the crown reads as bamboo, not as a bush
    for _ in range(w // 3):
        x = int(r.integers(4, w - 6))
        y = int(r.integers(int(h * 0.44), int(h * 0.62)))
        for k in range(4):
            if y + k < h:
                a[y + k, x + k // 2] = (*C("#2b7a48" if k > 1 else "#7fce54"), 255)
    return a


def mai_la(w, h, ink="#6b4632", seed=5):
    """Straw roof seen from the front: a flared trapezoid in combed layers."""
    yy, xx = np.mgrid[0:h, 0:w]
    a = np.zeros((h, w, 4), np.uint8)
    cx = (w - 1) / 2
    t = np.clip((yy - 1) / (h - 2.0), 0, 1)
    hw = cx - 1 - (cx * 0.30) * (1 - t**1.25)
    m = (np.abs(xx - cx) <= hw) & (yy >= 1) & (yy < h - 1 - ((xx % 4 == 1) | (xx % 4 == 2)) * 1 - (xx % 8 == 5) * 1)
    put(a, m, "#f2c868")
    put(a, m & ((yy - 1) % 7 >= 5), "#cf9640")
    put(a, m & ((xx + yy // 7 * 3) % 5 == 0), "#dcab50")
    put(a, m & ((yy - 1) % 7 == 0) & ((xx + yy) % 5 < 3), "#ffe8a0")
    put(a, m & (yy < 4), "#cf9640")
    put(a, m & (yy == 2), "#f2c868")
    put(a, nb(m) & ~m, ink)
    return a


def chuong_ga(w=76, h=62):
    a = np.zeros((h, w, 4), np.uint8)
    ink = "#5a352c"

    def R(x, y, ww, hh, c):
        a[max(0, y) : y + hh, max(0, x) : x + ww] = (*C(c), 255)

    def B(x, y, ww, hh, c, k=ink):
        R(x, y, ww, hh, k)
        R(x + 1, y + 1, ww - 2, hh - 2, c)

    B(9, 26, w - 18, 32, "#c98648")
    for x in range(10, w - 10, 5):
        R(x, 27, 1, 30, "#e6a868")
        R(x + 4, 27, 1, 30, "#985532")
    R(10, 27, w - 20, 3, "#7a442f")
    B(w // 2 - 8, 36, 17, 22, "#40283c")
    R(w // 2 - 7, 54, 15, 1, "#985532")
    R(w // 2 - 7, 50, 15, 1, "#985532")
    for x in (16, w - 26):
        B(x, 36, 10, 10, "#ffe9a8", "#7a442f")
        R(x + 4, 37, 2, 8, "#a9643a")
        R(x + 1, 40, 8, 1, "#a9643a")
    B(w // 2 - 12, 57, 25, 4, "#d9985e")
    r = mai_la(w, 30)
    z = r[..., 3] > 0
    a[0:30][z] = r[z]
    return a


SEN = d(
    "sen",
    """
......#......
..#..#t#..#..
.#t##ttt##t#.
.#tt#twt#tt#.
#t#ttwwwtt#t#
#TtTtwwwtTtT#
.#TTttwttTT#.
..#TTTtTTT#..
...##QQQ##...
.....###.....
""",
    {"#": "#a8487a"},
)
LAS = d(
    "lasen",
    """
...DDDDDD.....
.DDgggggGDD...
DgglggDgggGDD.
DglgggDggggGGD
DggggDDgggGGGD
.DGggggggGGGD.
..DDGGGGGGDD..
....DDDDDD....
""",
)
CAU = d(
    "cau_ao",
    """
##########################
#aaaa#aaaa#aaaa#aaaa#aaab#
#abbb#abbb#abbb#abbb#abbc#
#abbb#abbb#abbb#abbb#abbc#
#abbb#abbb#abbb#abbb#abbc#
#abbb#abbb#abbb#abbb#abbc#
#abbb#abbb#abbb#abbb#abbc#
#bccc#bccc#bccc#bccc#bccq#
##########################
.#bc#................#bc#.
.#bc#................#bc#.
.####................####.
""",
    {"#": "#5a352c"},
)
CHAU = d(
    "chau",
    """
..t..w..y..
.tYtwYwyYy.
..tD.wD.yD.
.DgDgDgDgD.
..DGgGgGD..
.#########.
.#pPPPPPO#.
.##PPPPO##.
..#PPPPO#..
..#PPPOO#..
...#####...
""",
    {"#": "#7a3a30"},
)
