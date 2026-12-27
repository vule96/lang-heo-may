"""Shared drawing kit: SVG paths -> skia, splines, variable-width strokes, fonts, numpy bridge."""

import math
import os
import re
import functools
import numpy as np
import skia
import cv2

FD = os.path.join(os.path.dirname(os.path.abspath(__file__)), "fonts/")
_tok = re.compile(r"([MmLlHhVvCcSsQqTtAaZz])|(-?\d*\.?\d+(?:e-?\d+)?)")


def P(d):
    """Parse an SVG path string (M L H V C S Q Z, abs+rel)."""
    p = skia.Path()
    t = [(m.group(1), m.group(2)) for m in _tok.finditer(d)]
    i = 0
    x = y = sx = sy = 0.0
    lcx = lcy = 0.0
    cmd = None
    prev = None

    def n():
        nonlocal i
        v = float(t[i][1])
        i += 1
        return v

    while i < len(t):
        if t[i][0]:
            cmd = t[i][0]
            i += 1
        r = cmd.islower()
        c = cmd.upper()
        ox, oy = (x, y) if r else (0, 0)
        if c == "M":
            x, y = n() + ox, n() + oy
            p.moveTo(x, y)
            sx, sy = x, y
            cmd = "l" if r else "L"
        elif c == "L":
            x, y = n() + ox, n() + oy
            p.lineTo(x, y)
        elif c == "H":
            x = n() + ox
            p.lineTo(x, y)
        elif c == "V":
            y = n() + oy
            p.lineTo(x, y)
        elif c == "C":
            a, b, cx, cy, x2, y2 = n() + ox, n() + oy, n() + ox, n() + oy, n() + ox, n() + oy
            p.cubicTo(a, b, cx, cy, x2, y2)
            lcx, lcy = cx, cy
            x, y = x2, y2
        elif c == "S":
            a, b = (2 * x - lcx, 2 * y - lcy) if prev in "CS" else (x, y)
            cx, cy, x2, y2 = n() + ox, n() + oy, n() + ox, n() + oy
            p.cubicTo(a, b, cx, cy, x2, y2)
            lcx, lcy = cx, cy
            x, y = x2, y2
        elif c == "Q":
            a, b, x2, y2 = n() + ox, n() + oy, n() + ox, n() + oy
            p.quadTo(a, b, x2, y2)
            x, y = x2, y2
        elif c == "Z":
            p.close()
            x, y = sx, sy
        prev = c
    return p


def ell(cx, cy, rx, ry=None, rot=0):
    """Ellipse from four cubics (no conics, so every control point can be bent)."""
    ry = rx if ry is None else ry
    k = 0.5523
    p = skia.Path()
    p.moveTo(cx + rx, cy)
    for a, b, c, d, e, f in ((1, k, k, 1, 0, 1), (-k, 1, -1, k, -1, 0), (-1, -k, -k, -1, 0, -1), (k, -1, 1, -k, 1, 0)):
        p.cubicTo(cx + a * rx, cy + b * ry, cx + c * rx, cy + d * ry, cx + e * rx, cy + f * ry)
    p.close()
    if rot:
        p.transform(skia.Matrix.RotateDeg(rot, skia.Point(cx, cy)))
    return p


def rect(x, y, w, h, r=0):
    p = skia.Path()
    if r:
        p.addRoundRect(skia.Rect.MakeXYWH(x, y, w, h), r, r)
    else:
        p.addRect(skia.Rect.MakeXYWH(x, y, w, h))
    return p


def poly(pts, closed=True):
    p = skia.Path()
    p.moveTo(*pts[0])
    for q in pts[1:]:
        p.lineTo(*q)
    if closed:
        p.close()
    return p


def spline(pts, closed=False, k=0.5):
    """Catmull-Rom through points."""
    n = len(pts)
    p = skia.Path()
    p.moveTo(*pts[0])
    g = (lambda i: pts[i % n]) if closed else (lambda i: pts[max(0, min(n - 1, i))])
    for i in range(n if closed else n - 1):
        a, b, c, d = g(i - 1), g(i), g(i + 1), g(i + 2)
        p.cubicTo(
            b[0] + (c[0] - a[0]) * k / 3,
            b[1] + (c[1] - a[1]) * k / 3,
            c[0] - (d[0] - b[0]) * k / 3,
            c[1] - (d[1] - b[1]) * k / 3,
            c[0],
            c[1],
        )
    if closed:
        p.close()
    return p


def tf(p, sx=1, sy=None, rot=0, dx=0, dy=0):
    q = skia.Path(p)
    sy = sx if sy is None else sy
    m = skia.Matrix()
    m.setTranslate(dx, dy)
    m.preRotate(rot)
    m.preScale(sx, sy)
    q.transform(m)
    return q


def union(*ps):
    r = ps[0]
    for q in ps[1:]:
        o = skia.Op(r, q, skia.kUnion_PathOp)
        r = o if o is not None else r
    return r


def inter(a, b):
    return skia.Op(a, b, skia.kIntersect_PathOp)


def diff(a, b):
    return skia.Op(a, b, skia.kDifference_PathOp)


def sample(p, step=3.0):
    """Resample every contour of a path to polylines."""
    out = []
    m = skia.PathMeasure(p, False)
    while True:
        L = m.getLength()
        if L > 0:
            k = max(2, int(L / step))
            pts = []
            for i in range(k + 1):
                pos, tan = m.getPosTan(L * i / k)
                pts.append((pos.x(), pos.y()))
            out.append((pts, m.isClosed()))
        if not m.nextContour():
            break
    return out


def brush(pts, w, taper=(1, 1), jit=0, seed=0, minw=0.15):
    """Variable-width stroke polygon along a polyline. taper: fraction-of-length ramps at each end."""
    pts = np.asarray(pts, float)
    if len(pts) < 2:
        return skia.Path()
    d = np.gradient(pts, axis=0)
    L = np.hypot(*d.T) + 1e-6
    nrm = np.stack([-d[:, 1] / L, d[:, 0] / L], 1)
    s = np.r_[0, np.cumsum(np.hypot(*np.diff(pts, axis=0).T))]
    s /= max(s[-1], 1e-6)
    W = np.full(len(pts), w / 2.0) if np.isscalar(w) else np.interp(s, np.linspace(0, 1, len(w)), w) / 2.0
    a, b = taper
    if a:
        W = W * np.clip(minw + (1 - minw) * np.sin(np.clip(s / a, 0, 1) * math.pi / 2), 0, 1)
    if b:
        W = W * np.clip(minw + (1 - minw) * np.sin(np.clip((1 - s) / b, 0, 1) * math.pi / 2), 0, 1)
    if jit:
        r = np.random.default_rng(seed)
        q = np.interp(
            np.linspace(0, 1, len(pts)), np.linspace(0, 1, max(3, len(pts) // 6)), r.normal(0, 1, max(3, len(pts) // 6))
        )
        W = W * (1 + jit * q)
    l = pts + nrm * W[:, None]
    r_ = pts - nrm * W[:, None]
    return poly([tuple(q) for q in np.r_[l, r_[::-1]]])


def hexc(h, a=1.0):
    h = h.lstrip("#")
    return skia.Color(int(h[0:2], 16), int(h[2:4], 16), int(h[4:6], 16), int(round(a * 255)))


def rgb(h):
    h = h.lstrip("#")
    return np.array([int(h[i : i + 2], 16) for i in (0, 2, 4)], float)


def mix(a, b, t):
    r = rgb(a) * (1 - t) + rgb(b) * t
    return "#%02x%02x%02x" % tuple(int(round(v)) for v in r)


def paint(col, a=1.0, aa=True, w=None, cap="round", shader=None, blur=0):
    p = skia.Paint(Color=hexc(col, a), AntiAlias=aa)
    if w is not None:
        p.setStyle(skia.Paint.kStroke_Style)
        p.setStrokeWidth(w)
        p.setStrokeCap(dict(round=skia.Paint.kRound_Cap, butt=skia.Paint.kButt_Cap, square=skia.Paint.kSquare_Cap)[cap])
        p.setStrokeJoin(skia.Paint.kRound_Join)
    if shader:
        p.setShader(shader)
    if blur:
        p.setMaskFilter(skia.MaskFilter.MakeBlur(skia.kNormal_BlurStyle, blur))
    return p


def lin(p0, p1, cols, pos=None):
    return skia.GradientShader.MakeLinear(
        [skia.Point(*p0), skia.Point(*p1)], [hexc(c) if isinstance(c, str) else hexc(*c) for c in cols], pos
    )


def rad(c, r, cols, pos=None):
    return skia.GradientShader.MakeRadial(
        skia.Point(*c), r, [hexc(q) if isinstance(q, str) else hexc(*q) for q in cols], pos
    )


def surf(w, h):
    return skia.Surface.MakeRaster(skia.ImageInfo.Make(w, h, skia.kRGBA_8888_ColorType, skia.kPremul_AlphaType))


def arr(s):
    """Surface -> straight-alpha RGBA uint8."""
    im = s.makeImageSnapshot()
    return im.toarray(colorType=skia.kRGBA_8888_ColorType)


def img(a):
    a = np.ascontiguousarray(a)
    if a.shape[2] == 3:
        a = np.dstack([a, np.full(a.shape[:2], 255, np.uint8)])
    return skia.Image.fromarray(a, colorType=skia.kRGBA_8888_ColorType)


def mask(p, w, h, aa=True, dx=0, dy=0, stroke=None):
    """Path -> uint8 coverage mask."""
    m = np.zeros((h, w), np.uint8)
    s = skia.Surface.MakeRasterDirect(skia.ImageInfo.MakeA8(w, h), m, w)
    c = s.getCanvas()
    c.translate(dx, dy)
    c.drawPath(p, paint("#ffffff", aa=aa) if stroke is None else paint("#ffffff", aa=aa, w=stroke))
    s.flushAndSubmit() if hasattr(s, "flushAndSubmit") else None
    return m


@functools.lru_cache(None)
def face(name, wght=None):
    f = FD + name + ".ttf"
    if wght:
        g = f"{FD}{name}-{wght}.static.ttf"
        if not os.path.exists(g):
            from fontTools.ttLib import TTFont
            from fontTools.varLib.instancer import instantiateVariableFont

            t = TTFont(f)
            ax = {a.axisTag: a.defaultValue for a in t["fvar"].axes}
            ax["wght"] = wght
            instantiateVariableFont(t, ax, inplace=True)
            t.save(g)
        f = g
    return skia.Typeface.MakeFromFile(f)


def font(name, size, wght=None, sx=1.0):
    f = skia.Font(face(name, wght), size)
    f.setSubpixel(True)
    f.setEdging(skia.Font.Edging.kAntiAlias)
    f.setHinting(skia.FontHinting.kNone)
    f.setScaleX(sx)
    return f


def tw(s, f, ls=0):
    return f.measureText(s) + ls * max(0, len(s) - 1)


def text(c, s, x, y, f, col, align="l", ls=0, a=1.0, outline=None, ow=0, p=None, shadow=None):
    """y = baseline. outline colour + width optional."""
    w = tw(s, f, ls)
    x -= w if align == "r" else w / 2 if align == "c" else 0

    def put(pt, dx=0, dy=0):
        if not ls:
            c.drawString(s, x + dx, y + dy, f, pt)
            return
        q = x
        for ch in s:
            c.drawString(ch, q + dx, y + dy, f, pt)
            q += f.measureText(ch) + ls

    if shadow:
        put(paint(shadow[0], shadow[3] if len(shadow) > 3 else 1), shadow[1], shadow[2])
    if outline:
        q = paint(outline, a, w=ow * 2)
        put(q)
    put(p or paint(col, a))
    return w


def wrap(s, f, width):
    out = []
    cur = ""
    for w in s.split(" "):
        t = (cur + " " + w).strip()
        if f.measureText(t) > width and cur:
            out.append(cur)
            cur = w
        else:
            cur = t
    return out + [cur]


def noise(h, w, scale, seed=0, octaves=4, persist=0.5):
    """Smooth value noise in [0,1], cheap: upsampled random grids."""
    r = np.random.default_rng(seed)
    o = np.zeros((h, w), np.float32)
    a = 1.0
    t = 0
    for k in range(octaves):
        s = max(2.0, scale / 2**k)
        g = r.random((int(h / s) + 3, int(w / s) + 3)).astype(np.float32)
        o += a * cv2.resize(g, None, fx=s, fy=s, interpolation=cv2.INTER_CUBIC)[:h, :w]
        t += a
        a *= persist
    o /= t
    lo, hi = np.percentile(o, [0.5, 99.5])
    return np.clip((o - lo) / (hi - lo), 0, 1).astype(np.float32)


def save(a, f, q=None):
    a = a[..., :3] if a.shape[2] == 4 else a
    cv2.imwrite(f, a[..., ::-1], [] if q is None else [cv2.IMWRITE_JPEG_QUALITY, q])
