"""Pixel-art toolkit: 640x360 native, scaled x3 on output."""

from kit import *
from icons import I
import pixfont as pf

W, H = 640, 360
INK = "#2b2140"
# role -> light, base, shade
RAMP = dict(
    wood=("#e3a869", "#b9753f", "#7f4a37"),
    metal=("#dfeef0", "#9bb3c4", "#5f7096"),
    copper=("#ffc089", "#dc7f45", "#9c4a3a"),
    bamboo=("#f4d98a", "#d2a44c", "#93683a"),
    leaf=("#b9e070", "#74b84c", "#3f8447"),
    lime=("#eef7b0", "#c4e07a", "#86b957"),
    green=("#8fd069", "#4a9a4a", "#276447"),
    red=("#ff9d7e", "#e0463c", "#9c2748"),
    yellow=("#fff2a8", "#ffd24d", "#d9963a"),
    gold=("#fff0a0", "#f7bf43", "#b87333"),
    white=("#ffffff", "#fbf5e6", "#c3bfd6"),
    tan=("#f6d49a", "#d9a45f", "#9b6a45"),
    cloth=("#f7e4bb", "#dfc08a", "#a98261"),
    brown=("#b9764f", "#87503a", "#573138"),
    cream=("#fffaf0", "#f8e6bd", "#cfa98a"),
    paper=("#fffdf2", "#f9ecd0", "#cdb79c"),
    amber=("#ffd27a", "#eb9a35", "#a95f35"),
    blue=("#9fd8ea", "#4f9ac6", "#2f5d94"),
    orange=("#ffc27a", "#f2873f", "#b24a38"),
    stone=("#d8d8d6", "#a2a3ac", "#666a86"),
    cloud=("#ffffff", "#eef3fa", "#b7c3e0"),
    pink=("#ffd9e2", "#f79fb6", "#c45f8c"),
    dark=("#5a4a6a", "#2b2140", "#1b1530"),
    blank=("#e6dac6", "#cdbda9", "#a8968f"),
    skin=("#ffe6c4", "#f7c79a", "#d08f72"),
    navy=("#6f8fd6", "#3f5aa8", "#2b3872"),
    khaki=("#fff0bd", "#e8cd86", "#b08a55"),
    olive=("#c5c06a", "#8f9149", "#5c643b"),
    hair=("#6a4a52", "#3b2a3c", "#241a2c"),
    plum=("#c98ab8", "#8f4f88", "#5c2f62"),
    sage=("#d7efc0", "#a3cf9c", "#6b9f86"),
)


def rcol(r):
    t = RAMP[r.rstrip("+-")]
    return t[0] if r.endswith("+") else t[2] if r.endswith("-") else t[1]


def C(h):
    return np.array([int(h[i : i + 2], 16) for i in (1, 3, 5)], np.uint8)


def spr(s, key):
    """ASCII art -> RGBA sprite. '.' or ' ' = clear."""
    r = [l for l in s.strip("\n").split("\n")]
    w = max(map(len, r))
    a = np.zeros((len(r), w, 4), np.uint8)
    for y, l in enumerate(r):
        for x, q in enumerate(l):
            if q not in ". ":
                a[y, x, :3] = C(key[q])
                a[y, x, 3] = 255
    return a


def flip(a):
    return a[:, ::-1]


def nb(m):
    """4-neighbour dilation"""
    o = m.copy()
    o[1:] |= m[:-1]
    o[:-1] |= m[1:]
    o[:, 1:] |= m[:, :-1]
    o[:, :-1] |= m[:, 1:]
    return o


def outline(a, col=INK, pad=1):
    a = np.pad(a, ((pad, pad), (pad, pad), (0, 0)))
    m = a[..., 3] > 0
    e = nb(m) & ~m
    a[e, :3] = C(col)
    a[e, 3] = 255
    return a


@functools.lru_cache(None)
def pic(name, n=18, ink=INK, ol=True, sel=0.55, ss=8, asp=1.0):
    """Vector icon -> pixel sprite: majority vote per pixel, soft inner lines, one-pixel outline. asp = box height/width."""
    nh = int(round(n * asp))
    a = np.zeros((nh, n, 4), np.uint8)
    S = n * ss
    k = S / 100.0
    last = None
    for kd, r, p, w in I[name]:
        q = skia.Path(p)
        q.transform(skia.Matrix.Scale(k, k))
        m = mask(q, S, nh * ss) if kd in "FfN" else mask(q, S, nh * ss, stroke=max(w * k, ss * 0.95))
        cov = cv2.resize(m, (n, nh), interpolation=cv2.INTER_AREA) / 255.0
        b = cov > (0.5 if kd in "FfN" else 0.42)
        if kd in "fl" and last is not None:
            b &= last
        if kd == "F":
            prev = a[..., 3] > 0
            e = nb(b) & prev & ~b
            if e.any():
                a[e, :3] = (a[e, :3] * (1 - sel) + C(ink) * sel).astype(np.uint8)
            last = b
        a[b, :3] = C(rcol(r))
        a[b, 3] = 255
    return outline(a, ink) if ol else a


class Pix:
    def __init__(s, bg="#86c15a", w=W, h=H):
        s.a = np.zeros((h, w, 3), np.uint8)
        s.a[:] = C(bg)
        s.h, s.w = h, w

    def rect(s, x, y, w, h, col):
        s.a[max(0, y) : max(0, y + h), max(0, x) : max(0, x + w)] = C(col)

    def px(s, x, y, col):
        if 0 <= x < s.w and 0 <= y < s.h:
            s.a[y, x] = C(col)

    def fill(s, m, col):
        s.a[m] = C(col)

    def frame(s, x, y, w, h, col):
        s.rect(x, y, w, 1, col)
        s.rect(x, y + h - 1, w, 1, col)
        s.rect(x, y, 1, h, col)
        s.rect(x + w - 1, y, 1, h, col)

    def blit(s, a, x, y, alpha=1.0):
        x, y = int(x), int(y)
        h, w = a.shape[:2]
        x0, y0 = max(0, x), max(0, y)
        x1, y1 = min(s.w, x + w), min(s.h, y + h)
        if x1 <= x0 or y1 <= y0:
            return
        q = a[y0 - y : y1 - y, x0 - x : x1 - x]
        m = q[..., 3] > 0
        d = s.a[y0:y1, x0:x1]
        if alpha >= 1:
            d[m] = q[m][:, :3]
        else:
            d[m] = (d[m] * (1 - alpha) + q[m][:, :3] * alpha).astype(np.uint8)

    def shade(s, m, x=0, y=0, col="#27406a", k=0.38):
        """Tinted shadow through a boolean mask placed at x,y"""
        x, y = int(x), int(y)
        h, w = m.shape
        x0, y0 = max(0, x), max(0, y)
        x1, y1 = min(s.w, x + w), min(s.h, y + h)
        if x1 <= x0 or y1 <= y0:
            return
        q = m[y0 - y : y1 - y, x0 - x : x1 - x]
        d = s.a[y0:y1, x0:x1]
        d[q] = (d[q] * (1 - k) + C(col) * k).astype(np.uint8)

    def oval(s, cx, cy, rx, ry, **k):
        yy, xx = np.mgrid[-int(ry) - 1 : int(ry) + 2, -int(rx) - 1 : int(rx) + 2]
        s.shade((xx / rx) ** 2 + (yy / ry) ** 2 <= 1, cx - int(rx) - 1, cy - int(ry) - 1, **k)

    def text(s, t, x, y, col="#3a2a3f", big=False, align="l", shadow=None, ol=None, bold=False):
        """y = cap top."""
        m = pf.bitmap(t, big, bold)
        k = 2 if big else 1
        w = pf.width(t) * k
        x = int(x - (w if align == "r" else w // 2 if align == "c" else 0))
        y = int(y) - 6 * k
        a = np.zeros(m.shape + (4,), np.uint8)
        a[m, :3] = C(col)
        a[m, 3] = 255
        if ol:
            b = np.pad(m, 1)
            e = nb(b)
            e |= np.pad(m, 1)
            o = np.zeros(e.shape + (4,), np.uint8)
            o[e, :3] = C(ol)
            o[e, 3] = 255
            s.blit(o, x - 1, y - 1)
        if shadow:
            b = a.copy()
            b[m, :3] = C(shadow)
            s.blit(b, x + (1 if not big else 1), y + 1)
        s.blit(a, x, y)
        return w

    def out(s, f, k=3):
        cv2.imwrite(f, cv2.resize(s.a, None, fx=k, fy=k, interpolation=cv2.INTER_NEAREST)[..., ::-1])
