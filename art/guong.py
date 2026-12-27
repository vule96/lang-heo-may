"""Faces that differ: head shape, build, eyes, brows, nose, mouth, ears, marks and a resting expression are separate choices.
Every feature is drawn at its standard place; the head warp decides where that place ends up."""

from toc import *

CX = 51.5
# ------------------------------------------------------------------ heads: scale at brow, cheek, jaw, chin; cranium and lower-face height; outline
DAU = dict(
    xoan=(1, 1, 1, 1, 1, 1, "xoan"),
    tron=(1.03, 1.10, 1.10, 1.06, 0.97, 0.97, "tron"),
    map=(0.99, 1.21, 1.30, 1.24, 0.95, 1.06, "tron"),
    bu=(1.06, 1.30, 1.36, 1.24, 0.98, 1.02, "tron"),
    vuong=(1.02, 1.03, 1.09, 1.12, 0.98, 1.04, "vuong"),
    dai=(0.95, 0.94, 0.93, 0.94, 1.04, 1.26, "dai"),
    hop=(0.99, 0.93, 0.80, 0.84, 1.05, 1.18, "dai"),
    nhon=(1.05, 1.0, 0.84, 0.58, 1.0, 1.10, "xoan"),
    le=(0.86, 1.06, 1.24, 1.26, 1.02, 1.06, "tron"),
    tim=(1.08, 1.05, 0.90, 0.74, 1.0, 1.0, "xoan"),
    tran=(1.12, 1.03, 0.92, 0.88, 1.17, 0.98, "xoan"),
    nho=(0.90, 0.88, 0.86, 0.86, 0.93, 0.92, "xoan"),
    be=(1.03, 1.07, 1.05, 0.98, 1.0, 0.98, "tre"),
    be_bu=(1.04, 1.18, 1.20, 1.10, 0.98, 1.0, "tre"),
    be_gay=(1.02, 0.97, 0.88, 0.84, 1.02, 1.06, "tre"),
    mom=(1.0, 1.02, 1.06, 1.16, 1.0, 1.12, "vuong"),
    co=(0.98, 0.97, 0.96, 0.92, 1.02, 1.06, "gia"),
)
# build: body outline, width, height of the shoulders, neck width, head shift, hump
DANG = dict(
    be_ti=("tre", 0.94, 0.86, 1, 0, 12),  # a child of two
    thuong=(None, 1, 1, 1, 0, 0),
    map=("to", 1.10, 1.06, 1.45, 0, 1),
    beo=("to", 1.24, 1.16, 1.7, 0, 0),
    om=(None, 0.80, 0.90, 0.74, 0, 0),
    cao=(None, 0.94, 1.24, 0.92, 0, -8),
    gay_cao=(None, 0.76, 1.18, 0.72, 0, -8),
    lun=(None, 0.94, 0.70, 1.05, 0, 10),
    lun_map=("to", 0.98, 0.82, 1.4, 0, 8),
    cong=(None, 0.92, 0.82, 0.85, 5, 9),
    luc=("to", 1.16, 1.14, 1.65, 0, -2),
    be=("tre", 1, 1, 1, 0, 8),
    be_bu=("tre", 1.26, 1.06, 1.3, 0, 8),
    be_gay=("tre", 0.82, 0.98, 0.8, 0, 6),
    be_lon=("tre", 1.08, 1.22, 0.95, 0, 2),
)
# ------------------------------------------------------------------ eyes: width, upper, lower, slant of the outer corner, iris, lash line, lashes, lid (share covered), highlight
MAT = dict(
    to=(12.8, 7.2, 6.4, -0.4, 5.0, 2.1, 2, 0, 1),
    to_xech=(13.2, 6.4, 5.4, 2.0, 4.7, 2.2, 2, 0.06, 1),
    to_cup=(12.8, 6.2, 6.2, -1.6, 4.8, 2.0, 2, 0.10, 1),
    to_tron=(11.8, 7.8, 7.0, -0.2, 4.4, 1.8, 3, 0, 1),
    be=(12.2, 7.4, 6.6, -0.4, 5.2, 1.9, 0, 0, 1),
    nam=(11.2, 5.4, 4.6, 0.4, 3.9, 1.8, 0, 0.06, 1),
    xech=(11.6, 3.6, 2.6, 2.4, 2.5, 1.9, 0, 0.16, 0),
    phuong=(12.6, 4.6, 3.4, 2.2, 3.4, 2.1, 1, 0.12, 1),
    cup=(11.2, 4.2, 4.2, -2.2, 3.4, 1.7, 0, 0.30, 0),
    ti=(8.6, 1.9, 1.5, 0.4, 1.8, 1.5, 0, 0, 0),
    ti_xech=(9.6, 1.9, 1.4, 1.8, 1.8, 1.7, 0, 0, 0),
    tron=(9.4, 5.2, 5.0, 0, 2.5, 1.5, 0, 0, 0),
    loi=(11.4, 6.8, 6.4, 0, 2.6, 1.6, 0, 0.10, 0),
    sau=(9.6, 3.2, 2.8, 0.6, 2.6, 1.7, 0, 0.20, 0),
    mot_mi=(11.0, 3.6, 3.4, 0.8, 3.0, 1.9, 0, 0.10, 1),
    hat=(0, 0, 0, 0, 0, 0, 0, 0, 0),
    gia=(9.0, 2.8, 2.8, -0.8, 2.5, 1.5, 0, 0.24, 0),
)


def con_mat(v, sd, kind, ir, sk, lid=0, look=(0.2, 0), nu=True, mo=0, dau=0):
    """One eye at its standard place. sd=-1 is the near eye (left on the page), +1 the far one."""
    cx, cy = (41.4, 62.4) if sd < 0 else (63.0, 62.4)
    D = "#33182a"
    q = 0.84 if sd > 0 else 1.0
    if kind == "hat":
        v.F(ell(cx, cy, 2.7, 3.3), D, None)
        v.F(ell(cx - 0.8, cy - 1.2, 0.95, 1.0), "#ffffff", None)
        return
    if kind in ("cuoi", "nham", "het", "bang"):
        w = 10.4 * q
        if kind == "cuoi":
            v.L(f"M{cx-w*.5},{cy+1.6} Q{cx},{cy-5.2} {cx+w*.5},{cy+1.6}", D, 2.5)
        if kind == "nham":
            v.L(f"M{cx-w*.5},{cy-.4} Q{cx},{cy+4.6} {cx+w*.5},{cy-.4}", D, 2.4)
            v.L(f"M{cx+sd*w*.30},{cy+2.} l{sd*2},1.8", D, 1.5) if nu else None
        if kind == "het":
            v.L(f"M{cx+sd*w*.42},{cy-3.6} L{cx-sd*w*.36},{cy} L{cx+sd*w*.42},{cy+3.4}", D, 2.3)
        if kind == "bang":
            v.F(
                f"M{cx-7*q},{cy-6} Q{cx},{cy-7.6} {cx+7*q},{cy-6} Q{cx+7*q},{cy+5} {cx},{cy+7.4} Q{cx-7*q},{cy+5} {cx-7*q},{cy-6} Z",
                "#3a3040",
                "#1c1424",
                2,
            )
        return
    w, u, l, s, i, t, la, ld, hi = MAT[kind]
    w *= q
    i *= 0.94 if sd > 0 else 1.0
    u *= 1 + mo * 0.22
    l *= 1 + mo * 0.16
    ld = max(0, min(0.8, ld + lid))
    xo, xi = cx + sd * w * 0.5, cx - sd * w * 0.5
    yo, yi = cy - s, cy + s * 0.45
    b = 0.10 if u > 5 else 0.24
    up = f"M{xo},{yo} C{xo-sd*w*b},{yo-u*1.26} {xi+sd*w*b},{yi-u*1.30} {xi},{yi}"
    sc = v.m(up + f" C{xi+sd*w*b},{yi+l*1.26} {xo-sd*w*b},{yo+l*1.34} {xo},{yo} Z")
    top = cy - u * 0.97
    yl = top + (u + l) * ld
    v.put(sc, "#fffaf4")
    v.f(f"M{cx-w},{top-3} h{2*w} v{3+(u+l)*(ld+.16)} h{-2*w} Z", "#e4ccd6", sc)
    d, li = IRIS[ir]
    ix, iy = cx + look[0] * w * 0.17, cy + (l - u) * 0.10 + look[1] * (u + l) * 0.14 + (u + l) * ld * 0.18
    big = i > 4.2
    rx, ry = i, i * (1.20 if big else 1.06)
    v.f(ell(ix, iy, rx, ry), "#40202c", sc)
    if i > 2.2:
        j = v.f(ell(ix, iy, rx - 0.75, ry - 0.75), d, sc)
        v.f(f"M{ix-w},{iy+ry*.12} h{2*w} v{2*ry} h{-2*w} Z", li, j)
        v.f(ell(ix, iy, rx * 0.46, ry * 0.48), "#40202c", sc)
    if big:
        v.f(ell(ix, iy + ry * 0.66, rx * 0.62, ry * 0.20), mix(li, "#ffffff", 0.35), j)
        v.f(ell(ix - rx * 0.40, iy - ry * 0.46, rx * 0.38, ry * 0.32), "#ffffff", sc)
        v.f(ell(ix + rx * 0.42, iy + ry * 0.40, rx * 0.20, ry * 0.16), "#ffffff", sc)
    elif hi:
        v.f(ell(ix - rx * 0.36, iy - ry * 0.40, rx * 0.36, ry * 0.32), "#ffffff", sc)
    elif i > 2.2:
        v.f(ell(ix - rx * 0.3, iy - ry * 0.36, 0.75, 0.75), "#ffffff", sc)
    if ld > 0.08:  # upper lid folded over the eye
        m = v.f(f"M{cx-w},{top-4} h{2*w} V{yl+s*sd*-.0} h{-2*w} Z", sk[1], sc)
        v.L(
            f"M{xo-sd*w*.02},{max(yo, yl)-.2} Q{cx},{yl-(.6 if ld < .5 else -.8)} {xi+sd*w*.04},{max(yi, yl)-.2}",
            D,
            t * 1.05,
        )
        v.L(up, tone(sk[2], -0.30), 1.2)
        if la:
            v.L(f"M{xo},{max(yo, yl)-.4} l{sd*2.2},{-1.2-max(s, 0)*.4}", D, 1.7)
    else:
        v.L(up, D, t)
        v.L(f"M{xo+sd*.2},{yo} C{xo-sd*w*b},{yo-u*1.20} {cx+sd*w*.1},{cy-u*1.05} {cx},{cy-u*.98}", D, t * 1.25)
        if la:
            v.L(f"M{xo-sd*.4},{yo-u*.34} l{sd*2.3},{-1.3-max(s, 0)*.3}", D, 1.8)
        if la > 2:
            v.L(f"M{xo-sd*w*.16},{yo-u*.80} l{sd*1.6},-2", D, 1.5)
    v.L(f"M{cx-w*.22},{cy+l+.2} Q{cx},{cy+l+.7} {cx+w*.24},{cy+l+.1}", tone(sk[2], -0.2), 1.0)
    if kind == "loi":
        v.L(f"M{cx-w*.5},{cy+l+1.8} Q{cx},{cy+l+4.2} {cx+w*.5},{cy+l+1.6}", sk[2], 1.4)
        v.L(f"M{cx-w*.46},{cy-u-1.6} Q{cx},{cy-u-3.4} {cx+w*.46},{cy-u-1.6}", sk[2], 1.3)


# ------------------------------------------------------------------ brows: length, thickness at the inner and outer end, arch, tilt (outer end up), lift
MAY = dict(
    manh=(9, 0.8, 0.7, 1.7, 0.4, 0),
    thuong=(9.6, 2.0, 1.3, 1.1, 0.5, 0),
    ram=(11, 3.6, 3.0, 0.9, 0.6, 0.8),
    xech=(10.4, 2.6, 1.3, 0.3, 3.2, 0.6),
    bat=(9.6, 1.4, 1.0, 0.9, -2.8, 0),
    ngang=(10.2, 2.3, 2.1, 0.1, 0.2, 1.0),
    cut=(4.6, 2.4, 2.2, 0.4, 0.2, -0.6),
    dai=(11.6, 2.4, 3.0, 0.6, -2.4, 0.4),
    noi=(11.4, 3.0, 2.0, 0.8, 0.8, 0.8),
    cong=(9.6, 1.3, 0.6, 3.4, 0.4, -1.6),
    beo=(8.4, 2.6, 2.4, 1.6, 0.2, 0),
)


def chan_may(v, sd, kind, c, tilt=0, lift=0, top=0):
    if kind == "khong":
        return
    cx, cy = (41.0, 62.4 - top) if sd < 0 else (63.2, 62.4 - top)
    L, a, b, h, t, dy = MAY[kind]
    L *= 0.84 if sd > 0 else 1.0
    cy += dy - lift
    t += tilt
    xi, xo = cx - sd * L * 0.5, cx + sd * L * 0.5
    yi, yo = cy + t * 0.5, cy - t * 0.5
    ym = cy - h
    v.F(
        f"M{xi},{yi-a*.5} Q{cx},{ym*2-(yi+yo)*.5-(a+b)*.30} {xo},{yo-b*.4} L{xo+sd*.6},{yo+b*.3} Q{cx},{ym*2-(yi+yo)*.5+(a+b)*.42} {xi},{yi+a*.5} Z",
        c,
        None,
    )
    if kind == "ram":
        for f in (0.1, 0.34, 0.6, 0.85):
            x = xi + (xo - xi) * f
            v.L(f"M{x},{yi+(yo-yi)*f-h-.6} l{sd*1.5},-2.2", c, 1.3)
    if kind == "dai":
        v.F(
            f"M{xo-sd*3},{yo-1.4} Q{xo+sd*2.4},{yo-.6} {xo+sd*2.6},{yo+7.6} Q{xo+sd*.2},{yo+3} {xo-sd*3.4},{yo+1.4} Z",
            c,
            None,
        )
    if kind == "noi" and sd < 0:
        v.F(
            f"M{xi-.4},{yi-1.5} Q{52.6},{yi-.2} {58.8},{yi-1.3} L{58.8},{yi+1.2} Q{52.6},{yi+2} {xi-.4},{yi+1.4} Z",
            c,
            None,
        )


# ------------------------------------------------------------------ noses
def mui(v, k, sk, f):
    d, lt = sk[2], mix(sk[0], "#ffffff", 0.65)
    pk = mix(sk[0], "#f08a80", 0.34)
    if k == "cham":
        v.put(v.m("M54.6,69.6 h2 v1.1 h-2 Z"), d)
        v.put(v.m("M55.4,68.2 h1 v1 h-1 Z"), lt)
    if k == "thuong":
        v.L("M56.4,63.6 Q58.6,68 57,69.8 Q55,70.8 53,70", d, 1.6)
    if k == "cao":
        v.L("M56.2,56 Q59.4,63 60.6,67.4 Q60.4,70.8 56.8,70.8 Q54.6,70.8 53,70", d, 1.7)
        v.L("M56,60 L58,66", lt, 1.3)
    if k in ("to", "do"):
        c = pk if k == "to" else mix(sk[0], "#e8483c", 0.62)
        m = v.F(
            "M50.4,69 Q49.4,65.6 52.8,64.8 Q54.6,60.6 58.8,63.8 Q62.8,65.8 61.2,69.6 Q58.8,73.4 55.6,72 Q52,73 50.4,69 Z",
            c,
            None,
            clip=f,
        )
        v.L("M50.6,69.4 Q49.6,65.8 52.6,65.2", d, 1.4)
        v.L("M51,70 Q52.6,72.6 55.6,72 Q58.8,73.4 61.2,69.8 Q62.4,66 59.6,64.4", d, 1.6)
        v.F(ell(55, 65.8, 1.5, 1.0), mix(c, "#ffffff", 0.7), None)
    if k == "khoam":
        m = v.F(
            "M55.2,55 Q63.4,59.4 63,67.4 Q62.6,72.6 58.8,73.2 Q59,70.6 56,70.4 Q53.4,70.2 52.8,71 Q53.6,63 55.2,55 Z",
            mix(sk[0], sk[1], 0.55),
            None,
            clip=f,
        )
        v.L("M56,55 Q63.4,59.4 63,67.4 Q62.6,72.6 58.8,73.2 Q59.2,70.8 56.4,70.6 Q54,70.4 52.4,71.4", d, 1.7)
        v.L("M57.4,59 Q60.4,62 60.6,66", lt, 1.4)
    if k == "tet":
        m = v.F(
            "M48.4,70 Q48.6,66.4 52.4,67.4 Q55.6,64.4 58.8,67.4 Q62.4,66.4 62.6,70 Q60.6,72.6 58.2,71 Q55.6,73 53,71 Q50.4,72.6 48.4,70 Z",
            pk,
            None,
            clip=f,
        )
        v.L("M48.6,70.4 Q48.2,66.6 51.6,67.2", d, 1.4)
        v.L("M62.4,70.4 Q62.8,66.6 59.6,67.2", d, 1.4)
        v.L("M50.6,71.4 Q52,71.8 53.4,70.8 Q55.6,72.8 57.8,70.8 Q59.4,71.8 60.8,71.4", d, 1.5)
        v.put(v.m(ell(52.4, 70.2, 0.9, 0.7)), d)
        v.put(v.m(ell(58.8, 70.2, 0.9, 0.7)), d)
    if k == "hech":
        v.L("M55.8,61.6 Q57.4,65 60.2,65.8", d, 1.5)
        v.L("M52,69.4 Q55.8,72 60.4,68.6", d, 1.5)
        v.put(v.m(ell(54.2, 69.4, 1.0, 1.1)), d)
        v.put(v.m(ell(58.2, 68.8, 1.0, 1.1)), d)
        v.L("M57,64.8 l1.6,.8", lt, 1.3)
    if k == "nhon":
        v.F("M55,59.6 L63,69 L55,70.8 Z", mix(sk[0], sk[1], 0.5), None, clip=f)
        v.L("M55.4,59.6 L63,69 L54.6,70.8", d, 1.6)
    if k == "dai":
        v.F("M55,54 Q59.6,61 62,69 Q61.4,74 56,73.4 Q53,73.2 52.4,71.6 Z", mix(sk[0], sk[1], 0.4), None, clip=f)
        v.L("M56,54 Q59.6,61 62,69 Q61.6,74 56,73.6 Q53.6,73.4 52.2,71.8", d, 1.7)
        v.L("M57.4,62 L59.6,68", lt, 1.4)
    if k == "nho":
        v.L("M54.2,69.6 Q55.8,70.8 57.4,69.4", d, 1.4)
    if k == "cu":
        m = v.F(ell(56, 67.6, 6.2, 5.4), mix(sk[0], "#f08a80", 0.42), None, clip=f)
        v.L("M50.2,69.6 Q50,63 55,62.4 M62,65 Q63,72.4 56.4,73 Q51.8,73 50.4,70", d, 1.6)
        v.F(ell(54, 65, 1.9, 1.3), lt, None)
        v.put(v.m(ell(54.4, 71.4, 0.9, 0.6)), d)
        v.put(v.m(ell(58.8, 71.2, 0.9, 0.6)), d)


# ------------------------------------------------------------------ mouths
def ha(v, w, h, up=1.8, teeth="tren", tongue=True, x=54, y=74.2, gap=None, col="#ffffff", bot=False):
    m = v.F(
        f"M{x-w},{y-up} Q{x},{y+.5} {x+w},{y-up} Q{x+w*.80},{y+h} {x},{y+h} Q{x-w*.80},{y+h} {x-w},{y-up} Z",
        "#8c2c3c",
        "#5a1c30",
        1,
    )
    if teeth:
        t = v.f(f"M{x-w-2},{y-up-1} Q{x},{y+1.3} {x+w+2},{y-up-1} L{x+w},{y+1.6} Q{x},{y+3.0} {x-w},{y+1.6} Z", col, m)
    if bot:
        v.f(f"M{x-w},{y+h-1.7} h{2*w} v3 h{-2*w} Z", col, m)
    if tongue:
        v.f(ell(x, y + h, w * 0.56, h * 0.44), "#f4808a", m)
    for a, b in gap or ():
        v.f(f"M{x+a},{y-3} h{b} v7 h{-b} Z", "#5a1c30", m)
    return m


def mieng_(v, k, sk, nu, f):
    x, y = 54, 74.2
    r = "#b8404e" if nu else "#8c3c3c"
    dk = tone(sk[2], -0.35)
    lip = "#d8606c" if nu else mix(sk[2], "#b84a4a", 0.4)
    ln = lambda d, w=2.0, c=r: v.L(d, c, w)
    if k == "vui":
        ln(f"M{x-4.4},{y-.6} Q{x},{y+2.8} {x+4.4},{y-.6}")
    elif k == "mim_cuoi":
        ln(f"M{x-3.2},{y-.4} Q{x},{y+1.9} {x+3.2},{y-.4}")
        v.L(f"M{x-1.4},{y+3.2} h2.8", sk[2], 1.1)
    elif k == "toe":
        ha(v, 6.6, 5.2)
    elif k == "ha":
        ha(v, 6.4, 8.4, 2.0)
    elif k == "nhe":
        m = ha(v, 6.6, 3.8, 1.6, tongue=False, bot=True)
        v.L(f"M{x-6},{y+1.6} Q{x},{y+3} {x+6},{y+1.6}", "#9a8a98", 1.0, m)
        [v.L(f"M{x+a},{y-1} v5", "#c8bcc8", 0.9, m) for a in (-3.4, 0, 3.4)]
    elif k == "nhech":
        ln(f"M{x-4.4},{y+1.2} Q{x+.6},{y+1.8} {x+5.4},{y-2.2}", 2.2)
        v.L(f"M{x+5.8},{y-3.8} q1.8,1.4 1,3.4", sk[2], 1.3)
    elif k == "thang":
        ln(f"M{x-4.4},{y+.6} L{x+4.4},{y+.6}", 2.2)
    elif k == "mim":
        ln(f"M{x-2.6},{y+.4} Q{x},{y+1.2} {x+2.6},{y+.4}")
    elif k == "bim":
        ln(f"M{x-4.2},{y+1.8} Q{x},{y-.8} {x+4.2},{y+1.8}", 2.2)
        v.L(f"M{x-2.2},{y+4.2} Q{x},{y+3.2} {x+2.2},{y+4.2}", sk[2], 1.3)
    elif k == "meu":
        ln(f"M{x-5.4},{y+2.6} Q{x},{y-2.6} {x+5.4},{y+2.6}", 2.4)
        v.L(f"M{x-2.4},{y+4.6} Q{x},{y+3.4} {x+2.4},{y+4.6}", sk[2], 1.4)
    elif k == "meu_nho":
        ln(f"M{x-3.2},{y+1.6} Q{x},{y-1.4} {x+3.2},{y+1.6}")
    elif k == "run":
        ln(f"M{x-5},{y+.6} q1.7,-2.4 3.3,0 q1.7,2.4 3.4,0 q1.7,-2.4 3.3,0", 1.9)
    elif k == "o":
        v.F(ell(x, y + 1.6, 2.4, 3.2), "#8c2c3c", "#5a1c30", 1)
    elif k == "o_to":
        m = v.F(ell(x, y + 2.6, 3.8, 5.0), "#8c2c3c", "#5a1c30", 1)
        v.f(ell(x, y + 6.6, 2.8, 2.2), "#f4808a", m)
    elif k == "chum":
        v.F(ell(x + 0.6, y + 0.8, 2.2, 1.9), lip, dk, 1)
        v.L(f"M{x-.6},{y+.8} h2.4", dk, 1.2)
    elif k in ("day", "day_cuoi"):
        q = -1.2 if k == "day_cuoi" else 0.6
        v.F(
            f"M{x-5.6},{y+q*.6} Q{x-2.6},{y-2.8} {x},{y-1.4} Q{x+2.6},{y-2.8} {x+5.6},{y+q*.6} Q{x+3},{y+5} {x},{y+5} Q{x-3},{y+5} {x-5.6},{y+q*.6} Z",
            lip,
            dk,
            1,
        )
        v.L(f"M{x-5},{y+q*.6} Q{x},{y+2.4-q} {x+5},{y+q*.6}", dk, 1.5)
        v.F(ell(x - 1.4, y + 3.1, 1.4, 0.7), mix(lip, "#ffffff", 0.5), None)
    elif k == "son":
        v.F(
            f"M{x-4.4},{y-.8} Q{x-2},{y-2.6} {x},{y-1.6} Q{x+2},{y-2.6} {x+4.4},{y-.8} Q{x+2.4},{y+3.4} {x},{y+3.4} Q{x-2.4},{y+3.4} {x-4.4},{y-.8} Z",
            "#d8344c",
            "#7a1c34",
            1,
        )
        v.L(f"M{x-4},{y-.6} Q{x},{y+1.6} {x+4},{y-.6}", "#7a1c34", 1.2)
    elif k == "ho":
        ln(f"M{x-5.4},{y-.8} Q{x},{y+2.6} {x+5.4},{y-.8}", 2.2)
        v.F(f"M{x-2.9},{y+.7} h5.8 v3.6 q-2.9,1 -5.8,0 Z", "#ffffff", dk, 1)
        v.L(f"M{x},{y+.8} v3.6", "#b8a8b4", 1.0)
    elif k == "khenh":
        ha(v, 5.8, 5.2)
        v.F(f"M{x+2.2},{y+.6} l2.7,-.6 l-1.1,3.4 Z", "#ffffff", "#5a1c30", 1)
    elif k == "sun":
        ha(v, 6.0, 5.8, gap=[(-1.6, 2.6)])
    elif k == "vang":
        m = ha(v, 6.6, 4.6, tongue=False)
        v.f(f"M{x+1.2},{y-3} h2.8 v7 h-2.8 Z", "#ffc83c", m)
    elif k == "mom":
        ln(f"M{x-4.4},{y+1.4} Q{x},{y-.6} {x+4.4},{y+1.2}", 2.2, dk)
        [v.L(f"M{x+a},{y-1.6+abs(a)*.12} v1.8", sk[2], 1.1) for a in (-3, -0.6, 1.8)]
        [v.L(f"M{x+a},{y+2.6} v1.6", sk[2], 1.1) for a in (-1.8, 0.6, 3)]
    elif k == "mom_cuoi":
        ha(v, 5.8, 5.4, teeth=None)
        v.F(f"M{x-3.},{y+.3} h2 v2.2 h-2 Z", "#fff4d8", None)
        v.L(f"M{x-8},{y-3} q-1.4,2 .2,4", sk[2], 1.3)
    elif k == "trau":
        m = ha(v, 5.8, 4.8, col="#3a2030")
        v.L(
            f"M{x-6},{y-1.8} Q{x},{y+.8} {x+6},{y-1.8} Q{x+4.6},{y+5.2} {x},{y+5.4} Q{x-4.6},{y+5.2} {x-6},{y-1.8}",
            "#c8283c",
            1.9,
        )
    elif k == "luoi":
        ln(f"M{x-5},{y-.8} Q{x},{y+2.8} {x+5},{y-.8}", 2.2)
        m = v.F(
            f"M{x+.2},{y+1.4} Q{x+3.4},{y+.6} {x+4.2},{y+.2} Q{x+5.4},{y+4.8} {x+2.8},{y+5.2} Q{x+.2},{y+5} {x+.2},{y+1.4} Z",
            "#f4707c",
            "#a83048",
            1,
        )
        v.L(f"M{x+2.2},{y+1.6} l.5,2", "#c84a5c", 1.0)
    elif k == "co_lua":
        ln(f"M{x-4},{y} Q{x},{y+2} {x+4},{y-.6}")
        v.L(f"M{x+3},{y+.4} Q{x+12},{y+3} {x+20},{y-3}", "#3a7a34", 2.4)
        v.L(f"M{x+3},{y+.4} Q{x+12},{y+3} {x+20},{y-3}", "#9cd44c", 1.2)
        v.F(ell(x + 20.6, y - 4.2, 2.6, 1.5, -30), "#d8c84c", "#6a6a24", 1)
    elif k == "tau":
        ln(f"M{x-4},{y+1.2} L{x+4.4},{y+.2}", 2.2)
        v.L(f"M{x+3},{y+.8} L{x+15},{y+4}", "#3c2420", 4.4)
        v.L(f"M{x+3},{y+.8} L{x+15},{y+4}", "#8a5236", 2.4)
        v.F(f"M{x+12.4},{y-3.6} h8 q.6,8.4 -4,9 q-4.6,-.6 -4,-9 Z", "#7a4630", "#3c2420", 2)
        v.F(ell(x + 16.4, y - 3.6, 4, 1.4), "#e8683c", "#3c2420", 1)
        v.L(f"M{x+17},{y-7} q-3,-3 0,-6 q3,-3 0,-7", "#ffffff", 1.8)
    elif k == "ngap":
        m = v.F(ell(x, y + 2.8, 4.6, 5.6), "#8c2c3c", "#5a1c30", 1)
        v.f(ell(x, y + 7, 3.6, 2.8), "#f4808a", m)
        v.f(f"M{x-6},{y-4} h12 v3.4 h-12 Z", "#ffffff", m)
    elif k == "xuyt":
        v.F(ell(x + 1, y + 1, 1.8, 2.1), "#8c2c3c", dk, 1)
        v.L(f"M{x-3.6},{y-1.6} q-1.4,2.4 0,4.6", sk[2], 1.3)
        v.L(f"M{x+5},{y-1.8} q1.4,2.4 0,4.6", sk[2], 1.3)


# ------------------------------------------------------------------ marks
def dau_vet(v, k, sk, A, f):
    d = sk[2]
    if k == "nhan1":
        v.L("M30.8,65.6 l3.4,-1.6", d, 1.2)
        v.L("M30.8,68.8 l3.4,.2", d, 1.2)
        v.L("M43.4,69.4 Q43,73.6 44.6,77", d, 1.4)
        v.L("M64.6,69 Q65.6,73 64.4,76.4", d, 1.4)
    if k == "nhan2":
        dau_vet(v, "nhan1", sk, A, f)
        v.L("M39,40.4 Q52,37.4 65,40", d, 1.3)
        v.L("M41,44 Q52,41.6 63,43.6", d, 1.3)
        v.L("M36,70.6 Q38.4,75 37,79", d, 1.3)
        v.L("M68.6,68 Q68.6,72 66.6,75", d, 1.2)
    if k == "nhan3":
        dau_vet(v, "nhan2", sk, A, f)
        v.L("M43,47.4 Q52,45.6 61,47", d, 1.2)
        v.L("M33,72 Q34,76 36,78", d, 1.2)
        v.L("M50,81.6 Q54,80.2 58,81.4", d, 1.2)
        v.L("M37,68.6 Q41,71 45.6,69.4", d, 1.2)
        v.L("M60,69 Q63.6,70.6 66.6,68.4", d, 1.2)
    if k == "cau_may":
        v.L("M50.6,53.6 l.6,4", d, 1.5)
        v.L("M54.8,53.4 l-.4,4", d, 1.5)
    if k == "hop_ma":
        v.f("M31,64 Q38,68 39.6,79 L33,78 Q29,72 31,64 Z", sk[1], f)
        v.f("M71,62 Q66.4,68 65,77 L70,75 Q73,68 71,62 Z", tone(sk[1], -0.10), f)
        v.L("M35,67.4 Q39.4,71 40,77.4", d, 1.4)
        v.L("M68.6,66.6 Q65.8,70.6 65.6,75.6", d, 1.3)
        v.L("M32.6,65.4 Q35.4,66.6 38,66.2", d, 1.3)
    if k == "seo":
        v.L("M36.4,50.6 L41.6,73.6", tone(d, -0.1), 2.6)
        v.L("M36.6,50.6 L41.8,73.6", mix(sk[0], "#ffd8d0", 0.6), 1.0)
        [v.L(f"M{x-1.8},{y+.5} l4,-1.1", tone(d, -0.1), 1.2) for x, y in ((37.8, 54.4), (40.6, 69.4))]
    if k == "seo_ma":
        v.L("M61.6,71.4 L69.6,67.4", tone(d, -0.15), 2.2)
        [v.L(f"M{x},{y} l1.2,3.2", tone(d, -0.15), 1.2) for x, y in ((63, 69.4), (65.8, 68), (68, 66.8))]
    if k == "ruoi_mat":
        v.put(v.m(ell(38.2, 70.6, 1.0, 1.0)), "#4a2c30")
    if k == "ruoi_mieng":
        v.put(v.m(ell(60.4, 76.2, 1.0, 1.0)), "#4a2c30")
    if k == "ruoi_to":
        v.F(ell(44.6, 78.0, 1.9, 1.8), "#7a4a3c", None)
        v.L("M44.6,78 q-1.6,3.6 .4,5.4", "#3a2430", 1.0)
        v.L("M44.6,78 q1.6,3 2.6,3.6", "#3a2430", 1.0)
    if k == "tan_nhang":
        [
            v.put(v.m(ell(x, y, 0.9, 0.8)), mix(d, sk[1], 0.25))
            for x, y in (
                (34.6, 69),
                (37.6, 71),
                (40.8, 69.4),
                (38.6, 73.2),
                (48.6, 67.4),
                (62.4, 69.2),
                (65.2, 71),
                (68, 69),
                (66.4, 73),
            )
        ]
    if k == "mun":
        [
            (v.put(v.m(ell(x, y, 1.3, 1.2)), "#e8685c"), v.put(v.m(ell(x - 0.3, y - 0.4, 0.5, 0.5)), "#ffd0c0"))
            for x, y in ((36.8, 71.6), (40, 74.6), (66.8, 70.8), (48, 48), (58, 45.4), (49, 79.6))
        ]
    if k == "bung_mat":
        v.L("M36.6,69.4 Q41.6,72.6 46.4,69.6", d, 1.4)
        v.L("M59,69.2 Q63.2,71.8 67,69", d, 1.4)
    if k == "quang_tham":
        v.f(ell(41.4, 67.6, 6.4, 3.6), mix(sk[1], "#8a6aa0", 0.42), f)
        v.f(ell(63, 67.4, 5.4, 3.4), mix(sk[1], "#8a6aa0", 0.42), f)
    if k == "ma_do":
        v.f(ell(36.4, 70.4, 5.6, 4.0), mix(sk[0], "#f0506a", 0.50), f)
        v.f(ell(66.4, 70, 4.8, 3.8), mix(sk[0], "#f0506a", 0.50), f)
    if k == "say":
        v.f(
            "M30,66.6 Q42,63.6 52,66 Q60,63.6 72,65.4 Q72,72 64,73 Q56,70 50,73 Q40,75 31,72 Z",
            mix(sk[0], "#f0483c", 0.46),
            f,
        )
    if k == "lem":
        [
            v.f(ell(x, y, a, b, r), mix(sk[1], "#3a3040", 0.62), f)
            for x, y, a, b, r in ((36, 72, 4.2, 1.9, -20), (65.6, 58, 3.2, 1.7, 30), (58, 45, 4.0, 1.8, 10))
        ]
    if k == "bang_mui":
        v.F("M50.4,64.4 L61.6,62.6 L62.2,66.6 L51,68.4 Z", "#ffe8c8", "#b87c5c", 1)
        v.f("M54.6,63.8 l3,-.5 l.5,4 l-3,.5 Z", "#f4b890", v.m("M50.4,64.4 L61.6,62.6 L62.2,66.6 L51,68.4 Z"))
    if k == "bang_ma":
        v.F("M62.6,70.8 L70,66.8 L71.6,70 L64.2,74 Z", "#ffe8c8", "#b87c5c", 1)
    if k == "mo_hoi":
        v.F("M72.4,45 Q76.6,51.4 73.2,53.6 Q69.4,54 69.8,50.4 Q70.4,48 72.4,45 Z", "#a8e0fc", "#4a86b8", 1)
    if k == "le":
        v.F("M36.6,69 Q38.6,72 36.8,75.6 Q34.4,76.4 34,73.8 Z", "#a8e0fc", "#4a86b8", 1)
    if k == "bot":
        v.f("M61,42 Q70,40 71,50 Q68,56 64.6,52 Q59,50 61,42 Z", mix(sk[1], "#a8405c", 0.5), f)
    if k == "son_ma":
        v.f(ell(36.2, 69.6, 5.0, 3.2, -14), mix(sk[0], "#f0507c", 0.55), f)
        v.f(ell(66.4, 69.2, 4.4, 3.0, 14), mix(sk[0], "#f0507c", 0.55), f)
    if k == "nong_ngu":
        m = v.F(ell(72, 78, 6.4, 6.4), "#d8f0ff", "#7ab0d8", 1)
        v.F(ell(69.6, 75.4, 1.7, 1.5), "#ffffff", None)
    if k == "tuc":
        [v.L(q, "#d8344c", 1.8) for q in ("M72,36 q3,3 6,1", "M72.6,43 q3,-3 6.4,-1.4", "M78.6,33.6 q-1,3.6 1.6,6")]
    if k == "ranh_mieng":
        v.L("M44.4,69.8 Q43.2,74 45.4,78", d, 1.5)
        v.L("M63.6,69.4 Q65.4,73.6 63.6,77.4", d, 1.5)


# ------------------------------------------------------------------ resting expressions: eye, lid, look, brow tilt, brow lift, mouth, marks, head tilt
NET = dict(
    vui=dict(),
    tuoi=dict(eye="cuoi", mouth="toe", lift=1),
    cuoi_lon=dict(eye="het", mouth="ha", lift=2, rot=-4),
    lanh=dict(lid=0.22, tilt=0.6, lift=-1, mouth="thang"),
    cau=dict(lid=0.14, tilt=3.0, lift=-1.6, mouth="meu", dau=["cau_may"]),
    gian=dict(lid=0.22, look=(1.1, 0.1), tilt=1.4, lift=0.4, mouth="nhech", lech=2.6, rot=3),
    ac=dict(lid=0.10, tilt=3.6, lift=-1.8, mouth="nhech", dau=["cau_may"], look=(0.4, 0.2)),
    gam=dict(lid=0.05, tilt=3.8, lift=-1.6, mouth="nhe", dau=["cau_may"]),
    kenh=dict(lid=0.42, look=(0.9, 0.4), tilt=-0.4, lift=2.6, mouth="bim", rot=6),
    lo=dict(tilt=-3.0, lift=1.2, mouth="run", look=(0.9, -0.2), dau=["mo_hoi"]),
    buon=dict(lid=0.24, tilt=-2.8, lift=0.6, mouth="meu_nho", look=(0.1, 0.7), rot=-4),
    ngo=dict(mo=1, tilt=-0.4, lift=3.4, mouth="o", look=(0.3, -0.1)),
    ngai=dict(tilt=-1.6, lift=0.8, look=(-1.0, 0.5), mouth="mim", dau=["ma_do"], rot=-5),
    ngu=dict(lid=0.55, tilt=-1.0, lift=1.8, mouth="mim", look=(0, 0.5), dau=["nong_ngu"], rot=7),
    ngap=dict(eye="nham", tilt=-1.4, lift=2.2, mouth="ngap", dau=["le"]),
    nghich=dict(nhay=True, mouth="luoi", lift=1.4, rot=-6),
    nhay=dict(nhay=True, mouth="khenh", lift=1.2, rot=-4),
    nghiem=dict(lid=0.12, tilt=1.8, lift=-1.0, mouth="thang", dau=["cau_may"]),
    say=dict(lid=0.42, tilt=-1.4, lift=1.6, mouth="toe", dau=["say"], look=(-0.6, -0.2), rot=8),
    mo=dict(look=(0.8, -1.2), tilt=-1.0, lift=1.6, mouth="mim_cuoi", rot=5),
    hien=dict(lid=0.10, tilt=-1.2, lift=0.6, mouth="mim_cuoi"),
    tu_tin=dict(tilt=1.4, lift=0.2, mouth="nhe", rot=-3),
    cuoi_nua=dict(lid=0.14, mouth="nhech", tilt=0.4, lift=0.6, lech=1.8),
    diu=dict(eye="nham", mouth="mim_cuoi", tilt=-0.8, lift=0.8),
    khoe=dict(mouth="ha", lift=2.0, tilt=0.4),
    met=dict(lid=0.38, tilt=-1.8, lift=0.8, mouth="meu_nho", dau=["quang_tham"]),
    soi=dict(lid=0.20, tilt=1.2, lift=-0.6, mouth="chum", look=(1.0, 0.3), rot=4),
    hoang=dict(mo=1, tilt=-2.6, lift=3.0, mouth="o_to", dau=["mo_hoi"]),
    huyt=dict(mouth="xuyt", look=(-1.0, -0.8), lift=2.0, tilt=-0.4, rot=5),
)
# what a scene asks for, laid over the resting face
TAM = dict(
    cuoi=dict(eye="cuoi", mouth="ha", lift=1.6, tilt=-0.4),
    buon=NET["buon"],
    gian=dict(lid=0.10, tilt=3.4, lift=-1.6, mouth="meu", dau=["cau_may", "tuc"]),
    ngac=dict(mo=1, lift=3.4, tilt=-0.4, mouth="o_to"),
    ngai=NET["ngai"],
)
