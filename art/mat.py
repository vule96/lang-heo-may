"""Portrait maker: every villager's bust is assembled from vector parts and rasterised to hard pixels (168x184).
Drawing units ("u") are a 104x114 grid; K turns them into pixels. Order: back hair, body, neck, face, features, front hair, hat, prop.
"""

import sys
import os

sys.path.insert(0, os.path.join(os.path.dirname(os.path.abspath(__file__)), "lib"))
from kit import *

W, H, K = 168, 184, 1.615
INK = "#40283c"


def C(h):
    return np.array([int(h[i : i + 2], 16) for i in (1, 3, 5)], np.uint8)


def nb(m):
    o = m.copy()
    o[1:] |= m[:-1]
    o[:-1] |= m[1:]
    o[:, 1:] |= m[:, :-1]
    o[:, :-1] |= m[:, 1:]
    return o


def tone(c, k):
    """k<0 darker and slightly cooler, k>0 lighter and slightly warmer."""
    return mix(c, "#2a1648", -k) if k < 0 else mix(c, "#fff6d8", k)


def ramp(c):
    k = float(rgb(c).mean()) / 255
    return tone(c, 0.12 + 0.30 * k), c, tone(c, -0.26), tone(c, -0.5)  # dark cloth gets a quieter highlight


def bend(q, f):
    """Move every control point of a path through f(x, y): this is how one drawing gives round, long, square and hollow heads."""
    o = skia.Path()
    for verb, pts in q:
        t = [f(p.x(), p.y()) for p in pts]
        if verb == skia.Path.kMove_Verb:
            o.moveTo(*t[0])
        elif verb == skia.Path.kLine_Verb:
            o.lineTo(*t[1])
        elif verb in (skia.Path.kQuad_Verb, skia.Path.kConic_Verb):
            o.quadTo(*t[1], *t[2])
        elif verb == skia.Path.kCubic_Verb:
            o.cubicTo(*t[1], *t[2], *t[3])
        elif verb == skia.Path.kClose_Verb:
            o.close()
    return o


class Ve:
    def __init__(s, w=W, h=H, k=K, dy=0, dx=0):
        s.w, s.h, s.k, s.dx, s.dy = w, h, k, dx, dy
        s.a = np.zeros((h, w, 4), np.uint8)
        s.wp = None

    def path(s, d, ss=1):
        q = P(d) if isinstance(d, str) else skia.Path(d)
        q = bend(q, s.wp) if s.wp else q
        m = skia.Matrix()
        m.setScale(s.k * ss, s.k * ss)
        m.preTranslate(s.dx, s.dy)
        q.transform(m)
        return q

    def m(s, d, ss=6, sw=None):
        return (
            cv2.resize(
                mask(s.path(d, ss), s.w * ss, s.h * ss, stroke=None if sw is None else sw * ss),
                (s.w, s.h),
                interpolation=cv2.INTER_AREA,
            )
            > 127
        )

    def put(s, m, c):
        s.a[m, :3] = C(c)
        s.a[m, 3] = 255

    def ring(s, m, c=INK, n=2):
        e = m
        for _ in range(n):
            e = nb(e)
        s.put(e & ~m, c)

    def F(s, d, c, ol=INK, n=2, clip=None):
        m = d if isinstance(d, np.ndarray) else s.m(d)
        m = m if clip is None else m & clip
        if ol:
            s.ring(m, ol, n)
        s.put(m, c)
        return m

    def f(s, d, c, clip):
        m = (d if isinstance(d, np.ndarray) else s.m(d)) & clip
        s.put(m, c)
        return m

    def L(s, d, c=INK, w=1.6, clip=None):
        m = s.m(d, sw=w)
        m = m if clip is None else m & clip
        s.put(m, c)
        return m

    def B(s, q, x, y):
        h, w = q.shape[:2]
        x0, y0 = max(0, x), max(0, y)
        x1, y1 = min(s.w, x + w), min(s.h, y + h)
        r = q[y0 - y : y1 - y, x0 - x : x1 - x]
        z = r[..., 3] > 0
        s.a[y0:y1, x0:x1][z] = r[z]


SKIN = dict(
    sang=("#ffe4c6", "#f8bd9a", "#dc8f72"),
    thuong=("#ffd8ac", "#efaa7e", "#cc7f5c"),
    ngam=("#eeb484", "#d08c5e", "#a8643f"),
    rang=("#dc9a66", "#b87446", "#8c5030"),
    nhot=("#fff0dc", "#f4cdb4", "#d89c86"),
    suoi=("#f4fff6", "#c8ecdc", "#8cc4bc"),
)
HAIR = dict(
    den=("#7a5a72", "#46304a", "#2c1c34"),
    nau=("#b07a52", "#7a4a34", "#502c26"),
    hat=("#d09a60", "#9a6238", "#6a3c28"),
    bac=("#ffffff", "#cfcad6", "#968fa6"),
    muoi=("#c8c0cc", "#8a8296", "#5c5468"),
    hung=("#f0a060", "#c8683a", "#8c3e2a"),
    cham=("#8a90c8", "#4c4a80", "#2e2a56"),
    suoi=("#c8f6f0", "#66c4d4", "#347c9c"),
    trang=("#ffffff", "#ece8f4", "#b4b0d0"),
)
FACE = dict(
    xoan="M31,40 L30.5,57 Q31,67 40,74.5 Q48,80 53,80 Q59,79.5 65,72 Q71,65 71.5,56 L71,40 Q70,22 51,21 Q32,22 31,40 Z",
    tron="M31,40 L29.8,58 Q30,70 40,76.5 Q48,80.5 53,80.5 Q61,80 67,73.5 Q72.5,67 72.5,57 L71,40 Q70,22 51,21 Q32,22 31,40 Z",
    vuong="M31,40 L30.5,60 Q31,70 37,76 L46,82.5 Q53,85 59.5,82 L67,75 Q71.5,68 71.8,58 L71,40 Q70,22 51,21 Q32,22 31,40 Z",
    dai="M31.5,40 L31,60 Q32,70 40,78 Q48,85.5 53,85.5 Q59,85 64.5,77 Q70.5,68 71,58 L70.5,40 Q70,22 51,21 Q32,22 31.5,40 Z",
    tre="M30.5,42 L29,60 Q29.5,71 41,76.5 Q48,79.5 53,79.5 Q61.5,79 67.5,73 Q73.5,67 73.2,59 L72,42 Q70,24 51,23 Q32,24 30.5,42 Z",
    gia="M31,40 L31,58 Q30.5,66 34,72 Q40,81 53,82 Q64,81 68.5,72 Q72,66 71.5,57 L71,40 Q70,22 51,21 Q32,22 31,40 Z",
)
BODY = dict(
    nu="M8,116 Q9,99 24,92 L43,86 L62,86 L78,90 Q95,96 98,116 Z",
    nam="M1,116 Q3,99 20,91.5 L41,85 L64,85 L85,90.5 Q102,97 105,116 Z",
    tre="M19,116 Q20,101 32,95 L45,89 L61,89 L72,93 Q84,99 87,116 Z",
    to="M-6,116 Q-5,98 14,90 L40,84 L66,84 L90,89 Q110,96 112,116 Z",
)
IRIS = dict(
    nau=("#8c4a34", "#e0944e"),
    den=("#4a3040", "#8a5a5c"),
    xanh=("#2f6a9c", "#7cc8f0"),
    luc=("#3a7a4a", "#9cd868"),
    tim=("#6a4a9c", "#b894e8"),
    hophach=("#b8702c", "#ffc858"),
    xam=("#5c6478", "#a8b4c8"),
    suoi=("#1f7c8c", "#8cf4dc"),
)


# ------------------------------------------------------------------ eyes
def mat(v, cx, cy, w, h, iris, kind="to", far=False, look=0.0, mood="vui"):
    """One eye centred at (cx,cy) u, w x h u."""
    d, l = IRIS[iris]
    sgn = -1 if not far else 1
    if mood == "cuoi" or kind == "cuoi":  # closed, smiling
        v.L(f"M{cx-w*.5},{cy+h*.12} Q{cx},{cy-h*.42} {cx+w*.5},{cy+h*.12}", "#3a2030", 3.2 if kind != "nho" else 2.6)
        return
    if mood == "nham":
        v.L(f"M{cx-w*.5},{cy-h*.02} Q{cx},{cy+h*.34} {cx+w*.5},{cy-h*.02}", "#3a2030", 3.0)
        return
    if kind == "cham":  # bead eyes
        v.F(ell(cx, cy, w * 0.30, h * 0.40), "#3a2030", None)
        v.F(ell(cx - w * 0.08, cy - h * 0.16, w * 0.11, h * 0.12), "#ffffff", None)
        return
    op = dict(buon=0.80, gian=0.78, ngac=1.12, thuong=0.92).get(mood, 1.0)
    hh = h * op
    top, bot = cy - hh * 0.5, cy + hh * 0.5
    sc = v.m(
        f"M{cx-w*.5},{cy-hh*.02} Q{cx-w*.42},{top+hh*.06} {cx},{top} Q{cx+w*.42},{top+hh*.06} {cx+w*.5},{cy-hh*.02} Q{cx+w*.40},{bot-hh*.06} {cx},{bot} Q{cx-w*.40},{bot-hh*.06} {cx-w*.5},{cy-hh*.02} Z"
    )
    v.put(sc, "#fffaf4")
    v.f(f"M{cx-w},{top-2} h{2*w} v{2+hh*.22} h{-2*w} Z", "#e8d0d8", sc)
    ix = cx + look * w * 0.12 + (0.02 * w if far else -0.02 * w)
    rx, ry = w * (0.36 if kind == "to" else 0.30), hh * (0.50 if kind == "to" else 0.44)
    v.f(ell(ix, cy + hh * 0.03, rx, ry), "#40202c", sc)
    i = v.f(ell(ix, cy + hh * 0.03, rx - 0.75, ry - 0.75), d, sc)
    v.f(f"M{ix-w},{cy+hh*.10} h{2*w} v{hh} h{-2*w} Z", l, i)
    v.f(ell(ix, cy + hh * 0.0, rx * 0.46, ry * 0.50), "#40202c", sc)
    v.f(ell(ix, cy + hh * 0.34, rx * 0.62, ry * 0.20), mix(l, "#ffffff", 0.35), i)
    v.f(ell(ix - rx * 0.38, cy - hh * 0.20, rx * 0.40, ry * 0.32), "#ffffff", sc)
    v.f(ell(ix + rx * 0.42, cy + hh * 0.22, rx * 0.20, ry * 0.16), "#ffffff", sc)
    # lash line: thick on top, tapering, with a wing on the outer side
    t = {"to": 1.9, "nam": 1.5, "nho": 1.3}[kind]
    slope = dict(gian=1.6, buon=-1.4).get(mood, 0) * (1 if not far else -1)
    v.F(
        f"M{cx-w*.56},{cy+.2-slope*.3} Q{cx-w*.48},{top-.8-slope*.2} {cx},{top-t*.75} Q{cx+w*.48},{top-.8+slope*.2} {cx+w*.56},{cy+.2+slope*.3} Q{cx+w*.40},{top+t*.55} {cx},{top+t*.62} Q{cx-w*.40},{top+t*.55} {cx-w*.56},{cy+.2-slope*.3} Z",
        "#33182a",
        None,
    )
    if kind == "to":
        if far:
            v.L(f"M{cx+w*.46},{cy-hh*.20} l1.9,-1.5", "#33182a", 1.8)
        else:
            v.L(f"M{cx-w*.46},{cy-hh*.20} l-2.1,-1.5", "#33182a", 2.0)
        v.L(f"M{cx-w*.20},{bot+.1} Q{cx},{bot+.6} {cx+w*.22},{bot}", "#9a5a5c", 1.0)


def may(v, cx, cy, w, th, c, mood="vui", far=False):
    s = dict(gian=(1.8, -1.6), buon=(-1.9, 0.8), ngac=(0, -2.6), ngai=(-1.2, -0.4)).get(mood, (0, 0))
    k = -1 if far else 1
    v.L(f"M{cx-w*.5},{cy+.9-s[0]*k*.5+s[1]} Q{cx},{cy-1.1+s[1]} {cx+w*.5},{cy+.9+s[0]*k*.5+s[1]}", c, th * 1.6)


def mieng(v, mood, sk, big=False, nu=True):
    x, y = 54, 74.2
    r = "#b0404e" if nu else "#8c3c3c"
    if mood == "cuoi_to" or mood == "cuoi":
        m = v.F(
            f"M{x-5.4},{y-1.8} Q{x},{y+.4} {x+5.4},{y-1.8} Q{x+4.2},{y+4.4} {x},{y+4.6} Q{x-4.2},{y+4.4} {x-5.4},{y-1.8} Z",
            "#8c2c3c",
            "#5a1c30",
            1,
        )
        v.f(f"M{x-7},{y-2.4} h14 v2.6 h-14 Z", "#ffffff", m)
        v.f(ell(x, y + 4.4, 3.0, 1.9), "#f4808a", m)
    elif mood == "buon":
        v.L(f"M{x-3.6},{y+1.4} Q{x},{y-1.2} {x+3.6},{y+1.4}", r, 2.0)
    elif mood == "gian":
        v.L(f"M{x-4},{y+1.2} Q{x-1},{y-1} {x+4},{y+.4}", r, 2.4)
    elif mood == "ngac":
        v.F(ell(x, y + 0.8, 2.0, 2.7), "#8c2c3c", "#5a1c30", 1)
    elif mood == "ngai":
        v.L(f"M{x-3},{y} q1.5,1.4 3,0 q1.5,-1.4 3,0", r, 1.8)
    elif mood == "thuong":
        v.L(f"M{x-3.6},{y} Q{x},{y+1.3} {x+3.6},{y}", r, 2.0)
    else:
        v.L(f"M{x-4.4},{y-.6} Q{x},{y+2.8} {x+4.4},{y-.6}", r, 2.0)
        if nu:
            v.L(f"M{x-1.6},{y+3.4} h3.2", sk[2], 1.2)


# ------------------------------------------------------------------ clothes: draw on the body mask b
def lo(v, b, c):  # body shading common to every garment
    hi, ba, sh, dk = ramp(c)
    v.put(b, ba)
    v.f("M-8,118 Q0,96 22,90 L36,87 Q20,97 18,118 Z", hi, b)
    v.f("M84,118 Q86,99 77,89 L112,88 L114,118 Z", sh, b)
    v.f("M31,118 Q33,102 41,95 Q37,106 39,118 Z", sh, b)
    return hi, ba, sh, dk


def nep(v, c):
    v.L("M22,99 Q27,106 27,118", c, 1.4)
    v.L("M84,98 Q80,106 81,118", c, 1.4)


CLOTH = {}


def ao(f):
    CLOTH[f.__name__] = f
    return f


@ao
def ba_ba(v, b, c, c2, sk, n):  # collarless blouse, round neck, front buttons
    hi, ba, sh, dk = lo(v, b, c)
    nep(v, dk)
    v.L("M42,86 Q46,96 53,99 Q60,96 63,86", dk, 4.4)
    v.L("M42.5,86 Q46.4,95 53,98 Q59.6,95 62.5,86", mix(c, "#fff8dc", 0.72), 2.4)
    v.L("M53,99 L54,118", dk, 1.6)
    for y in (103, 109):
        v.F(ell(53.6, y, 1.3, 1.3), c2, dk, 1)


@ao
def so_mi(v, b, c, c2, sk, n):  # shirt with a collar
    hi, ba, sh, dk = lo(v, b, c)
    nep(v, dk)
    v.L("M53,97 L54,118", dk, 1.6)
    q = mix(c, "#ffffff", 0.35)
    v.F("M42,84 L39,90 L46,101 L53,96 Z", q, dk, 1)
    v.F("M63,84 L67,90 L60,101 L53,96 Z", mix(q, dk, 0.18), dk, 1)
    for y in (104, 111):
        v.F(ell(54, y, 1.2, 1.2), c2, dk, 1)


@ao
def co_tron(v, b, c, c2, sk, n):  # plain round-neck shirt with a coloured rim
    hi, ba, sh, dk = lo(v, b, c)
    nep(v, dk)
    v.L("M42,86 Q46,95 53,96 Q60,95 63,86", dk, 5.4)
    v.L("M42,86 Q46,94.6 53,95.6 Q60,94.6 63,86", c2, 3.2)


@ao
def ao_dai(v, b, c, c2, sk, n):  # high collar, slanted opening
    hi, ba, sh, dk = lo(v, b, c)
    nep(v, dk)
    v.F("M42.5,79 Q53,84.5 62.5,78.5 L64,88 Q53,94.5 41.5,88 Z", c, dk, 1)
    v.L("M43,80.6 Q53,86 62,80", c2, 1.6)
    v.L("M54,92 Q66,96 76,108", dk, 1.6)
    for x, y in ((57, 93.6), (65, 98), (72, 104)):
        v.F(ell(x, y, 1.3, 1.3), c2, dk, 1)


@ao
def yem(v, b, c, c2, sk, n):  # open four-panel tunic over a yếm
    hi, ba, sh, dk = lo(v, b, c)
    y = v.F("M41,87 Q53,93 65,87 L72,118 L34,118 Z", c2, dk, 1, clip=b)
    v.f("M58,88 L72,87 L76,118 L63,118 Z", tone(c2, -0.2), y)
    v.F("M43,85 Q48,95 53,95.6 Q59,95 63,85 L61,84 L45,84 Z", sk[0], None)
    v.L("M42.6,86 Q47.6,96 53,96.6 Q59,96 64,86", tone(c2, -0.45), 1.6)
    nep(v, dk)
    v.F(ell(53.4, 103, 2.1, 2.1), "#ffd870", tone(c2, -0.45), 1)
    v.L("M53.4,105.4 v4", "#ffd870", 1.4)


@ao
def gi_le(v, b, c, c2, sk, n):  # vest over a light shirt
    lo(v, b, "#f8ecd6")
    hi, ba, sh, dk = ramp(c)
    nep(v, "#a8907c")
    l = v.F("M26,91 L42,86 Q46,100 50,118 L20,118 Q20,100 26,91 Z", ba, dk, 1, clip=b)
    v.f("M26,91 L33,88 Q28,102 29,118 L20,118 Z", hi, l)
    r = v.F("M80,90 L64,86 Q60,100 58,118 L88,118 Q87,100 80,90 Z", sh, dk, 1, clip=b)
    v.F("M42,84 L40,90 L47,99 L53,95 Z", "#ffffff", "#a8907c", 1)
    v.F("M63,84 L66,90 L60,99 L53,95 Z", "#eee0d0", "#a8907c", 1)
    for y in (104, 111):
        v.F(ell(47.4, y, 1.2, 1.2), c2, dk, 1)


@ao
def yem_jean(v, b, c, c2, sk, n):  # dungarees over a striped or plain shirt
    lo(v, b, c2)
    hi, ba, sh, dk = ramp(c)
    nep(v, tone(c2, -0.4))
    v.L("M42,86 Q46,95 53,96 Q60,95 63,86", tone(c2, -0.4), 3.0)
    q = v.F("M34,104 L72,104 L76,118 L30,118 Z", ba, dk, 1, clip=b)
    v.f("M62,104 L72,104 L76,118 L66,118 Z", sh, q)
    for x0, x1 in ((30, 37), (76, 69)):
        v.L(f"M{x0},90 L{x1},106", dk, 8.0)
        v.L(f"M{x0},90 L{x1},106", ba, 5.2)
        v.F(ell(x1, 106, 1.8, 1.8), "#ffd870", dk, 1)


@ao
def blouse(v, b, c, c2, sk, n):  # doctor's coat over a shirt
    lo(v, b, "#f6f8fc")
    v.F("M43,86 L63,86 L56,118 L50,118 Z", c, "#5c6a88", 1, clip=b)
    v.F("M43,84 L34,90 L40,104 L51,116 Z", "#ffffff", "#5c6a88", 1)
    v.F("M63,84 L73,90 L67,104 L55,116 Z", "#dce4f0", "#5c6a88", 1)
    v.L("M53,92 L53,118", c2, 5.0)
    nep(v, "#93a0bc")


@ao
def the(v, b, c, c2, sk, n):  # scholar's dark gauze tunic, white lining at the collar
    hi, ba, sh, dk = lo(v, b, c)
    nep(v, tone(c, -0.62))
    v.F("M42,79 Q53,85 63,78 L64.5,88 Q53,95 41,88 Z", "#fff8ec", dk, 1)
    v.L("M53,86 L54,92 Q68,96 80,112", dk, 2.0)
    v.L("M54,93.4 Q67,97.6 78.4,112", "#fff8ec", 1.4)
    for x, y in ((59, 95), (68, 100.4)):
        v.F(ell(x, y, 1.3, 1.3), c2, dk, 1)


@ao
def tap_de(v, b, c, c2, sk, n):  # apron over a plain blouse
    CLOTH["co_tron"](v, b, c, tone(c, 0.5), sk, n)
    a = v.F("M37,102 Q53,106 70,102 L77,118 L29,118 Z", c2, tone(c2, -0.5), 1, clip=b)
    v.f("M60,104 L70,102 L77,118 L66,118 Z", tone(c2, -0.18), a)
    for x0, x1 in ((40, 38), (66, 69)):
        v.L(f"M{x0},86 L{x1},103", tone(c2, -0.5), 6.0)
        v.L(f"M{x0},86 L{x1},103", c2, 3.6)


@ao
def soc(v, b, c, c2, sk, n):  # striped seaman's shirt
    hi, ba, sh, dk = lo(v, b, c)
    for y in range(90, 120, 7):
        v.f(f"M-10,{y} Q53,{y+9} 114,{y} v3.2 Q53,{y+12.2} -10,{y+3.2} Z", c2, b)
    nep(v, dk)
    v.L("M42,86 Q46,95 53,96 Q60,95 63,86", tone(c2, -0.4), 3.6)


@ao
def ca_ro(v, b, c, c2, sk, n):  # checked shirt
    hi, ba, sh, dk = lo(v, b, c)
    for x in range(-6, 112, 10):
        v.f(f"M{x},80 h3 v40 h-3 Z", mix(c, c2, 0.6), b)
    for y in range(92, 120, 9):
        v.f(f"M-10,{y} h124 v3 h-124 Z", mix(c, c2, 0.6), b)
    v.L("M53,97 L54,118", dk, 1.6)
    v.F("M42,84 L39,90 L46,101 L53,96 Z", hi, dk, 1)
    v.F("M63,84 L67,90 L60,101 L53,96 Z", ba, dk, 1)
    nep(v, dk)


def khan_ran(v, c1="#3c3448", c2="#fff8ec"):  # checked scarf round the neck
    m = v.F("M37,83 Q53,93 68,82 Q71,88 67,93 Q53,102 39,94 Q34,89 37,83 Z", c2, INK, 2)
    g = v.F("M44,95 L38,113 L48,115 L53,98 Z", c2, INK, 2)
    m |= g
    yy, xx = np.mgrid[0 : v.h, 0 : v.w]
    v.put(m & (((xx // 4) + (yy // 4)) % 2 == 0), c1)


def khan_co(v, c):  # kerchief
    hi, ba, sh, dk = ramp(c)
    m = v.F("M38,84 Q53,92 67,83 Q69,88 65,92 Q53,99 41,93 Q36,89 38,84 Z", ba, dk, 2)
    v.f("M38,84 Q53,92 67,83 L68,86 Q53,95 38,87 Z", hi, m)
    v.F("M50,94 L44,107 L51,104 L54,96 Z", ba, dk, 2)
    v.F("M55,94 L63,105 L56,104 L53,96 Z", sh, dk, 2)
