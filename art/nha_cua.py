"""Buildings and landmarks of the village. nha_lang() assembles an ordinary house from a roof, a wall, a door, windows and a sign."""

from vat import *
from f_env import lum, mai_la, chuong_ga

INK1 = "#5c2433"
ROOF = dict(
    do=("#ffa67c", "#ee6a4a", "#c9483e", "#a93a3c"),
    nau=("#d8a070", "#b4744c", "#8c5038", "#6a3a30"),
    xanh=("#8cc4f0", "#4f8ed0", "#3a68a8", "#2c4c86"),
    luc=("#a0dc8c", "#58ac64", "#3c8450", "#2a6440"),
    tim=("#c8a4e8", "#8f68b8", "#6a4a92", "#4e3472"),
    den=("#a0a0b8", "#6c6c88", "#4e4c68", "#383650"),
    hong=("#ffc4d4", "#ee88a4", "#c45c80", "#984466"),
    vang=("#ffe494", "#f0b84c", "#c88a34", "#9c6428"),
    cam=("#ffc48c", "#f08c40", "#c4622c", "#984428"),
    ngoc=("#a4ecdc", "#4cb8a8", "#348c84", "#246864"),
)
WALL = dict(
    vang=("#fff2d0", "#eed5a6", "#d9b884"),
    trang=("#fffaf2", "#e8dcd4", "#cfc0c0"),
    hong=("#ffe0dc", "#f0bcb8", "#d89a9c"),
    xanh=("#dcf0f4", "#b4d4e0", "#94b4c8"),
    luc=("#e4f2d0", "#c0d8a8", "#9cba88"),
    tim=("#ece0f4", "#cbb8dc", "#ab98c0"),
    go=("#dca068", "#bc7c48", "#8a5236"),
    tre=("#f0dc94", "#d0b464", "#a08442"),
    gach=("#e08c6c", "#c06a50", "#8f4a40"),
    da=("#c8c8d0", "#a4a4b2", "#7c7c90"),
)


class Be:
    """Small RGBA board with plain rectangles, the way the farmhouse was drawn."""

    def __init__(s, w, h):
        s.a = np.zeros((h, w, 4), np.uint8)
        s.w, s.h = w, h

    def R(s, x, y, w, h, c):
        s.a[max(0, y) : max(0, y + h), max(0, x) : max(0, x + w)] = (*C(c), 255)

    def B(s, x, y, w, h, c, k=INK1):
        s.R(x, y, w, h, k)
        s.R(x + 1, y + 1, w - 2, h - 2, c)

    def put(s, m, c):
        s.a[m, :3] = C(c)
        s.a[m, 3] = 255

    def dan(s, q, x, y):
        h, w = q.shape[:2]
        x0, y0, x1, y1 = max(0, x), max(0, y), min(s.w, x + w), min(s.h, y + h)
        r = q[y0 - y : y1 - y, x0 - x : x1 - x]
        z = r[..., 3] > 0
        s.a[y0:y1, x0:x1][z] = r[z]


def dk(c, k=0.25):
    return tone_k(c, -k)


def tone_k(c, k):
    r = C(c).astype(float)
    t = np.array([64, 40, 60] if k < 0 else [255, 248, 224])
    q = r + (t - r) * abs(k)
    return "#%02x%02x%02x" % tuple(int(v) for v in q)


def mai_ngoi(b, pal, x0, x1, y0, y1, ink=INK1, flat=False):
    """Tile roof between x0..x1; the sides flare outwards near the eaves, the ridge ends curl up."""
    hi, ba, sh_, dp = ROOF[pal]
    yy, xx = np.mgrid[0 : b.h, 0 : b.w]
    cx = (x0 + x1) / 2
    t = np.clip((yy - y0) / (y1 - y0), 0, 1)
    hw = (x1 - x0) / 2 - (13 if not flat else 5) * (1 - t**1.5)
    m = (np.abs(xx - cx + 0.5) <= hw) & (yy >= y0) & (yy < y1)
    m &= ~((yy >= y1 - 3) & (np.abs(xx - cx + 0.5) > (x1 - x0) / 2 - 2))
    row, fy = (yy - y0) // 5, (yy - y0) % 5
    fx = (xx + row * 4) % 8
    for c, q in (
        (ba, m),
        (hi, m & (fy == 0) & (fx > 0) & (fx < 6)),
        (hi, m & (fx == 1) & (fy < 3)),
        (sh_, m & (fx == 7) & (fy < 4)),
        (dp, m & (fy == 4)),
        (sh_, m & (fy == 4) & ((fx < 1) | (fx > 6))),
        (sh_, m & (fy == 3) & ((fx == 0) | (fx == 6))),
    ):
        b.put(q, c)
    b.put(nb(m) & ~m, ink)
    w = x1 - x0
    b.B(int(x0) + 2, y1 - 1, int(w) - 4, 4, "#a8683e", ink)
    b.R(int(x0) + 3, y1, int(w) - 6, 1, "#d9985e")
    a, z = int(x0) + (12 if not flat else 4), int(x1) - (12 if not flat else 4)
    b.B(a, y0 - 5, z - a, 8, ba, ink)
    b.R(a + 1, y0 - 4, z - a - 2, 2, hi)
    b.R(a + 1, y0, z - a - 2, 2, dp)
    for x in range(a + 5, z - 4, 8):
        b.R(x, y0 - 4, 1, 6, dp)
    cur = spr(
        "####....\n#ir#....\n#iir#...\n.#irr###\n.#rrrrr#\n..#RRRR#\n...#####", {"#": ink, "i": hi, "r": ba, "R": dp}
    )
    if not flat:
        b.dan(cur, a - 5, y0 - 7)
        b.dan(flip(cur), z - 3, y0 - 7)


def mai_rom(b, x0, x1, y0, y1):
    b.dan(mai_la(int(x1 - x0), y1 - y0 + 2), int(x0), y0 - 1)


def tuong(b, kind, x, y, w, h, base=True):
    hi, ba, sh_ = WALL[kind]
    b.B(x, y, w, h, hi)
    if kind == "go":
        for i in range(x + 1, x + w - 1, 6):
            b.R(i, y + 1, 5, h - 2, hi)
            b.R(i, y + 1, 1, h - 2, tone_k(hi, 0.3))
            b.R(i + 5, y + 1, 1, h - 2, sh_)
    if kind == "tre":
        for i in range(x + 1, x + w - 1, 5):
            b.R(i, y + 1, 4, h - 2, hi)
            b.R(i + 3, y + 1, 1, h - 2, ba)
            b.R(i + 4, y + 1, 1, h - 2, sh_)
        for j in range(y + 8, y + h - 2, 11):
            b.R(x + 1, j, w - 2, 1, sh_)
    if kind == "gach":
        for r_, j in enumerate(range(y + 1, y + h - 1, 4)):
            b.R(x + 1, j + 3, w - 2, 1, sh_) if j + 3 < y + h - 1 else None
            for i in range(x + 1 + (r_ % 2) * 4, x + w - 1, 8):
                b.R(i, j, 1, 3, sh_)
                b.R(i + 2, j, 3, 1, tone_k(hi, 0.3)) if (i * 7 + j) % 5 < 2 else None
    if kind == "da":
        r = rng(w + h)
        for j in range(y + 1, y + h - 1, 6):
            i = x + 1 + int(r.integers(0, 5)) - 5
            while i < x + w - 1:
                n = int(r.integers(6, 12))
                x0, x1 = max(x + 1, i), min(x + w - 1, i + n - 1)
                b.R(x0, j, x1 - x0, min(5, y + h - 1 - j), (hi, tone_k(hi, 0.22), ba)[int(r.integers(3))])
                b.R(x1, j, 1, 6, sh_) if x1 < x + w - 1 else None
                i += n
            b.R(x + 1, j + 5, w - 2, 1, sh_) if j + 5 < y + h - 1 else None
    b.R(x + 1, y + 1, w - 2, 4, tone_k(ba, -0.18))
    b.R(x + 1, y + 5, w - 2, 1, ba)
    if base and kind not in ("go", "tre"):
        b.B(x, y + h - 8, w, 8, "#c9bfc0")
        for i in range(x + 1, x + w - 2, 10):
            b.R(i, y + h - 7, min(9, x + w - 1 - i), 1, "#ece4e2")
            b.R(min(i + 9, x + w - 2), y + h - 7, 1, 6, "#9a8f9c")


def cua(b, kind, x, y, w=16, h=28, c="#d08a4e"):
    """Door with its left top corner at x,y."""
    if kind == "hai":  # two leaves
        b.B(x - 2, y - 2, w + 4, h + 2, "#a35d34")
        n = w // 2
        for s in (0, 1):
            X = x + s * n
            b.B(X, y, n, h, c)
            b.R(X + 1, y + 1, 1, h - 2, tone_k(c, 0.4))
            b.B(X + 2, y + 3, n - 4, 9, "#ffe9a8", "#7a442f")
            b.R(X + n // 2, y + 4, 1, 7, "#a9643a")
            b.B(X + 2, y + 15, n - 4, h - 18, dk(c, 0.14), "#8a5033")
        b.R(x + n - 3, y + 13, 2, 3, "#ffd24d")
        b.R(x + n + 1, y + 13, 2, 3, "#ffd24d")
    if kind == "mot":
        b.B(x - 2, y - 2, w + 4, h + 2, "#a35d34")
        b.B(x, y, w, h, c)
        b.R(x + 1, y + 1, 1, h - 2, tone_k(c, 0.4))
        b.B(x + 3, y + 4, w - 6, 8, "#ffe9a8", "#7a442f")
        b.R(x + w // 2 - 1, y + 5, 1, 6, "#a9643a")
        b.B(x + 3, y + 15, w - 6, h - 18, dk(c, 0.14), "#8a5033")
        b.R(x + w - 4, y + 13, 2, 3, "#ffd24d")
    if kind == "rem":  # doorway with a hanging cloth
        b.B(x - 2, y - 2, w + 4, h + 2, "#a35d34")
        b.R(x, y, w, h, "#40283c")
        n = max(3, w // 5)
        for i in range(0, w, n):
            b.R(x + i, y, n - 1, 13 + (i // n) % 2, c)
            b.R(x + i, y, 1, 13, tone_k(c, 0.35))
            b.R(x + i, y + 12 + (i // n) % 2, n - 1, 1, dk(c))
        b.R(x - 1, y - 1, w + 2, 2, "#6b3a2c")
    if kind == "mo":  # wide open shop front
        b.B(x - 2, y - 2, w + 4, h + 2, "#a35d34")
        b.R(x, y, w, h, "#4a2c42")
        b.R(x, y, w, 3, "#2f1c30")
        b.R(x, y + h - 6, w, 6, "#7a5040")
    if kind == "vom":  # round top
        b.B(x - 2, y + 4, w + 4, h - 4, "#8a7a88", "#4e4058")
        b.R(x, y + 6, w, h - 6, c)
        [
            b.R(x - 2 + abs(6 - i) // 2 if i < 6 else x, y + i, w + 4 - 2 * (abs(6 - i) // 2), 1, "#8a7a88")
            for i in range(0, 6)
        ]
        b.R(x + w // 2, y + 4, 1, h - 4, dk(c))
        b.R(x + w // 2 + 2, y + 16, 2, 3, "#ffd24d")


def so(b, kind, x, y, w=15, h=14, c="#4d9c74"):
    if kind == "chop":  # shutters
        k = dk(c, 0.55)
        b.B(x - 5, y, w + 10, h + 2, c, k)
        b.B(x, y, w, h + 2, "#aee4f8", k)
        b.R(x + w // 2, y + 1, 1, h, "#fff6de")
        b.R(x + 1, y + h // 2, w - 2, 1, "#fff6de")
        b.R(x + 1, y + 1, 3, 2, "#e8faff")
        for j in range(y + 3, y + h, 3):
            b.R(x - 4, j, 3, 1, tone_k(c, 0.35))
            b.R(x + w + 1, j, 3, 1, tone_k(c, 0.35))
    if kind == "song":
        b.B(x, y, w, h, "#ffe9a8", "#7a442f")
        [b.R(i, y + 1, 1, h - 2, "#a9643a") for i in range(x + 3, x + w - 1, 3)]
        b.R(x + 1, y + 1, w - 2, 1, "#fff6d0")
    if kind == "tron":
        yy, xx = np.mgrid[0 : b.h, 0 : b.w]
        q = np.hypot(xx - x - w / 2 + 0.5, yy - y - h / 2 + 0.5)
        r = min(w, h) / 2
        b.put(q <= r, "#7a442f")
        b.put(q <= r - 1.4, "#ffe9a8")
        b.R(x + w // 2, y + 2, 1, h - 4, "#a9643a")
        b.R(x + 2, y + h // 2, w - 4, 1, "#a9643a")
    if kind == "hoa":  # window with a flower box
        so(b, "chop", x, y, w, h, c)
        b.B(x - 5, y + h, w + 10, 5, "#c98348", "#6b3a2c")
        for i, q in enumerate(("#f48eb0", "#ffffff", "#fbce50", "#f48eb0", "#ffffff", "#f2543f", "#fbce50")):
            if i * 4 < w + 6:
                b.R(x - 3 + i * 4, y + h - 3, 3, 3, q)
                b.R(x - 2 + i * 4, y + h - 2, 1, 1, "#fbce50" if q == "#ffffff" else "#fff2a8")
                b.R(x - 3 + i * 4, y + h, 3, 1, "#42a04a")


def mai_hien(b, x, y, w, c1, c2="#ffffff", h=9):
    """Striped awning."""
    for i in range(0, w, 6):
        n = min(6, w - i)
        q = c1 if (i // 6) % 2 == 0 else c2
        b.R(x + i, y, n, h, q)
        b.R(x + i, y + h, n, 2, dk(q))
        b.R(x + i + 1, y + h + 2, max(1, n - 2), 1, dk(q))
        b.R(x + i, y, n, 1, tone_k(q, 0.4))
    b.R(x - 1, y - 1, w + 2, 1, INK1)
    b.R(x - 1, y, 1, h + 2, INK1)
    b.R(x + w, y, 1, h + 2, INK1)


def bien(b, x, y, icon, w=22, h=20, c="#f3e2b8"):
    """Hanging board with a picture of what the house does."""
    b.R(x + 4, y - 3, 1, 4, "#6b3a2c")
    b.R(x + w - 5, y - 3, 1, 4, "#6b3a2c")
    b.B(x, y, w, h, "#a8683e", "#5a352c")
    b.R(x + 2, y + 2, w - 4, h - 4, c)
    q = VAT.get(icon) if icon in VAT else S.get(icon)
    if q is not None:
        b.dan(q, x + (w - q.shape[1]) // 2, y + (h - q.shape[0]) // 2)


def den_long(b, x, y, c="#ee4e40"):
    b.R(x + 3, y - 3, 1, 3, "#5a352c")
    b.B(x, y, 7, 8, c, "#7a1c34")
    b.R(x + 2, y + 1, 1, 6, tone_k(c, 0.45))
    b.R(x + 5, y + 1, 1, 6, dk(c))
    b.R(x + 1, y - 1, 5, 1, "#ffd24d")
    b.R(x + 1, y + 8, 5, 1, "#ffd24d")
    b.R(x + 3, y + 9, 1, 3, "#ffd24d")


def nha_lang(
    w=96,
    roof="do",
    wall="vang",
    door=("mot", 0.5),
    wins=(),
    sign=None,
    awn=None,
    lant=(),
    chim=None,
    straw=False,
    doorc="#d08a4e",
    winc="#4d9c74",
    wink="chop",
    hr=30,
    extra=(),
):
    """-> (sprite, x of the door centre). Wall 34 high, plinth and step below."""
    H = 14 + hr + 42
    b = Be(w, H)
    y1 = 9 + hr
    wy = y1 - 3
    cx = int(w * door[1])
    if chim:
        x = int(w * chim)
        b.B(x, 2, 11, 24, "#c06a50")
        [b.R(x + 1, j, 9, 1, "#8f4a40") for j in range(6, 25, 4)]
        b.B(x - 1, 0, 13, 5, "#8a7a88", "#4e4058")
    tuong(b, wall, 8, wy, w - 16, 36)
    if wall not in ("da", "gach"):
        for x in (8, w - 13):
            b.B(x, wy, 5, 36, "#c98348")
            b.R(x + 1, wy + 1, 1, 34, "#eeb478")
    dw = {"hai": 24, "mot": 15, "rem": 18, "mo": 40, "vom": 18}[door[0]]
    cua(b, door[0], cx - dw // 2, wy + 8, dw, 28, doorc)
    for x in wins:
        so(b, wink, int(w * x) - 7, wy + 10, 15 if wink != "tron" else 14, 13 if wink != "tron" else 14, winc)
    b.B(4, wy + 34, w - 8, 6, "#ddd3cf", "#6d5c6a")
    b.R(5, wy + 35, w - 10, 1, "#fbf5ee")
    b.B(cx - dw // 2 - 5, wy + 37, dw + 10, 7, "#ddd3cf", "#6d5c6a")
    b.R(cx - dw // 2 - 4, wy + 38, dw + 8, 1, "#fbf5ee")
    b.R(cx - dw // 2 - 4, wy + 42, dw + 8, 1, "#b3a6ac")
    (mai_rom if straw else lambda *z: mai_ngoi(z[0], roof, *z[1:]))(b, 0, w, 9, y1)
    if awn:
        ax, aw, ac = awn
        mai_hien(b, int(w * ax), wy + 4, int(w * aw), ac)
    if sign:
        bien(b, int(w * sign[1]) - 11, y1 - 16, sign[0])
    for x in lant:
        den_long(b, int(w * x) - 3, y1 + 5)
    for f in extra:
        f(b, w, wy)
    return b.a, cx


def tang_tuyet(a, d=4, seed=1):
    """Snow on everything that faces the sky: white caps with a wavy lower edge on each upper run of a column."""
    a = a.copy()
    m = a[..., 3] > 0
    h, w = m.shape
    r = rng(seed)
    wob = (np.sin(np.arange(w) * 0.7 + seed) * 1.2 + np.sin(np.arange(w) * 0.23) * 1.4).round().astype(int)
    top = m & ~np.vstack([np.zeros((3, w), bool), m[:-3]])
    for x in range(w):
        for y in np.nonzero(top[:, x] & ~np.concatenate([[False], top[:-1, x]]))[0]:
            if y > h * 0.86:
                continue
            n = max(1, d + wob[x])
            for j in range(n):
                if y + j + 1 < h and m[y + j + 1, x]:
                    a[y + j + 1, x, :3] = C("#ffffff" if j < n - 1 else "#c8d8f0")
    return a


def tuyet_mai(a, y0, y1, d=None):
    """Snow over a whole roof between two rows, thinning towards the eaves."""
    a = a.copy()
    h, w = a.shape[:2]
    yy, xx = np.mgrid[0:h, 0:w]
    m = (a[..., 3] > 0) & (yy >= y0) & (yy < y1)
    ink = a[..., :3].astype(int).sum(2) < 330
    wob = 2.2 * np.sin(xx * 0.35) + 1.6 * np.sin(xx * 0.11 + 1)
    k = m & ~ink & (yy < y0 + (y1 - y0) * 0.80 + wob)
    edge = k & ~np.vstack([k[1:], np.zeros((1, w), bool)])
    a[k, :3] = C("#f4f8ff")
    a[k & ((yy - y0) % 5 == 4) & ((xx + yy) % 3 == 0), :3] = C("#d4e0f4")
    a[edge, :3] = C("#b4c8e8")
    return a
