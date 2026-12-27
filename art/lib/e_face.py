"""Version E portrait of Sương, drawn straight on a 104x108 pixel grid: hard-edged fills, one-pixel lines, hand-placed eyes."""

from e_ui import *


class Ve:
    def __init__(s, w, h):
        s.w, s.h = w, h
        s.a = np.zeros((h, w, 4), np.uint8)

    def m(s, d, ss=8):
        q = P(d) if isinstance(d, str) else skia.Path(d)
        q.transform(skia.Matrix.Scale(ss, ss))
        return cv2.resize(mask(q, s.w * ss, s.h * ss), (s.w, s.h), interpolation=cv2.INTER_AREA) > 127

    def put(s, m, c):
        s.a[m, :3] = C(c)
        s.a[m, 3] = 255

    def F(s, d, c, ol=None, clip=None):
        m = s.m(d)
        m = m if clip is None else m & clip
        if ol:
            e = nb(m) & ~m
            s.put(e, ol)
        s.put(m, c)
        return m

    def f(s, d, c, clip):
        s.put(s.m(d) & clip, c)

    def L(s, d, c, clip=None):
        """Pixel-perfect line: sample the curve, drop the elbows."""
        q = P(d)
        ms = skia.PathMeasure(q, False)
        while True:
            n = ms.getLength()
            pts = []
            for i in range(int(n * 5) + 1):
                r = ms.getPosTan(min(n, i / 5))
                r = r[0] if isinstance(r, tuple) else r
                x, y = int(math.floor(r.x() if callable(getattr(r, "x", None)) else r[0])), int(
                    math.floor(r.y() if callable(getattr(r, "y", None)) else r[1])
                )
                if not pts or pts[-1] != (x, y):
                    pts.append((x, y))
            i = 1
            while i < len(pts) - 1:
                a, b, c_ = pts[i - 1], pts[i], pts[i + 1]
                if (
                    abs(a[0] - c_[0]) == 1
                    and abs(a[1] - c_[1]) == 1
                    and (a[0] == b[0] or a[1] == b[1])
                    and (c_[0] == b[0] or c_[1] == b[1])
                ):
                    pts.pop(i)
                else:
                    i += 1
            for x, y in pts:
                if 0 <= x < s.w and 0 <= y < s.h and (clip is None or clip[y, x]):
                    s.a[y, x] = (*C(c), 255)
            if not ms.nextContour():
                break

    def B(s, q, x, y):
        h, w = q.shape[:2]
        x0, y0 = max(0, x), max(0, y)
        x1, y1 = min(s.w, x + w), min(s.h, y + h)
        r = q[y0 - y : y1 - y, x0 - x : x1 - x]
        z = r[..., 3] > 0
        s.a[y0:y1, x0:x1][z] = r[z]


EK = {
    "#": "#2c1a2c",
    "%": "#7a3f48",
    "k": "#4a2430",
    "h": "#8c4a34",
    "b": "#e0944e",
    "W": "#ffffff",
    "w": "#fff8f2",
    "v": "#e8d0d0",
    "y": "#ffcf86",
}
MAT_T = spr(
    """
....#####....
..#########..
.####%%%####.
##%kkkkkkk%##
#.kkhhhhhkk.#
..kWWhhhhhk..
..kWWWkkhhk..
.wkWWkkkkhkw.
.wkhhkkkkhkw.
.wkhbkkkbhkw.
..kbbbbbWbk..
..kbyyybbbk..
...kyyybbk...
....kkkkk....
""",
    EK,
)
MAT_P = spr(
    """
...#####..
.########.
###%%%####
#%kkkkkk%#
..khhhhkk.
.kWWhhhhk.
.kWWWkhhk.
wkWWkkkhkw
wkhkkkkhkw
wkhbkkbhkw
.kbbbbWbk.
.kbyybbbk.
..kyybbk..
...kkkk...
""",
    EK,
)


def suong_e():
    v = Ve(104, 108)
    ink = "#4a2436"
    hr, hr1, hr2 = "#4c3246", "#7c566c", "#34203a"
    sk, sk1, sk2 = "#ffe2c0", "#f7b994", "#d98a6c"
    # hair behind the neck
    v.F("M24,40 L76,38 Q79,54 75,66 Q70,79 61,82 L36,86 Q22,80 22,62 Z", hr2, "#241428")
    # neck and body
    b = v.F("M8,109 Q9,95 24,90 L43,84 L62,84 L78,88 Q95,93 98,109 Z", "#7fd084", "#1f5a48")
    v.f("M8,109 Q9,95 24,90 L36,87 Q22,96 21,109 Z", "#b2eca2", b)
    v.f("M80,109 Q82,96 76,88 L78,88 Q95,93 98,109 Z", "#4aa468", b)
    v.f("M30,109 Q32,99 40,94 Q36,102 38,109 Z", "#4aa468", b)
    v.f("M52,94 L60,109 L48,109 Z", "#5cb874", b)
    n = v.F("M44,74 L61,73 L61,84 Q58,92 53,94 Q46,91 43,84 Z", sk1, ink)
    v.f("M43,74 L62,73 L61,80 Q54,85 45,81 Z", sk2, n)
    v.f("M44,84 L50,88 L52,93 Q46,91 43,84 Z", sk, n)
    v.L("M43,84 Q46,92 53,95 Q59,92 62,84", "#1f5a48")
    v.L("M41,85 Q45,94 53,97 Q60,94 64,84", "#f4fbd8")
    v.L("M39,86 Q44,96 53,99 Q61,96 66,85", "#1f5a48")
    v.L("M53,99 L54,109", "#1f5a48")
    for y in (102, 107):
        v.put(v.m(f"M52,{y} h4 v3 h-4 Z"), "#fbce50")
    v.L("M23,96 Q27,101 27,109", "#1f5a48")
    v.L("M82,94 Q79,101 80,109", "#1f5a48")
    # face
    fc = v.F("M30,44 L30,57 Q31,67 40,74 Q48,79.5 53,79.5 Q59,79 65,72 Q71,65 71.5,56 L71,44 Z", sk, ink)
    v.f("M30,42 L72,42 L72,51 Q50,47 30,52 Z", sk1, fc)
    v.f("M71.5,56 Q71,65 65,72 Q59,79 53,79.5 L56,77 Q64,71 67.5,60 Z", sk1, fc)
    # blush
    for x, y in ((34, 68), (63, 68)):
        v.put(v.m(f"M{x},{y+1} h1 v-1 h5 v1 h1 v2 h-1 v1 h-5 v-1 h-1 Z") & fc, "#ffb8a2")
        [v.L(f"M{x+1.5+2*i},{y+2.5} l1,-2", "#f38f86", fc) for i in range(3)]
    v.B(MAT_T, 35, 55)
    v.B(MAT_P, 58, 55)
    v.put(v.m("M54,70 h2 v1 h-2 Z"), "#ea9c7c")
    v.put(v.m("M55,69 h1 v1 h-1 Z"), "#ffffff")
    # smile
    v.L("M50,73.5 Q54,76.5 58,73.5", "#b0404e")
    v.put(v.m("M52,75 h4 v1 h-4 Z"), "#e87a78")
    v.put(v.m("M53,76 h2 v1 h-2 Z"), "#ffc2a8")
    # bangs in tapered locks, brows showing through
    H = [
        "M27,39 L40,39 Q41,48 36,53 Q32,57 31.5,66 L29,75 Q24,66 25,54 Z",
        "M36,39 L50,39 Q51,49 44,55.5 Q45,49 41,45 Z",
        "M47,39 L58,39 Q61,48 56,54.5 Q55,48 50,44 Z",
        "M55,39 L75,39 L76,56 Q75,66 72,72 Q72,61 69,55 Q62,51 57,43 Z",
    ]
    for q in ("M36,53 Q40,50 45,51.5", "M60,51.5 Q64,50 68,52"):
        v.L(q, "#5a3444")
    for q in H:
        v.F(q, hr, "#2a1830")
    hm = v.m(H[0]) | v.m(H[1]) | v.m(H[2]) | v.m(H[3])
    v.f("M26,48 Q50,43.5 76,47 L76,49.5 Q50,46 26,51 Z", hr1, hm)
    for q in (
        "M29,45 Q27,56 30,68",
        "M35,44 Q35,51 31,57",
        "M43,43 Q47,48 46,52",
        "M53,43 Q57,48 57,52",
        "M62,43 Q65,49 71,54",
        "M73,46 Q74,56 73,66",
    ):
        v.L(q, hr2, hm)
    # braid over the near shoulder
    pts = [(25, 73), (22, 80), (20, 87), (20, 94), (21, 101), (22, 108)]
    for i, (x, y) in enumerate(pts):
        r = 6.2 - 0.25 * i
        m = v.F(
            f"M{x-r},{y-3} Q{x-r-.6},{y+4} {x},{y+5.5} Q{x+r+.6},{y+4} {x+r},{y-3} Q{x},{y-6} {x-r},{y-3} Z",
            hr,
            "#2a1830",
        )
        v.f(f"M{x-r},{y-3} Q{x-2},{y-5} {x-1},{y+1} L{x-r+.5},{y+2} Z", hr1, m)
        v.L(f"M{x+r-1},{y-3} Q{x},{y-1} {x-1},{y+4}", hr2, m)
    # hat strap: a ribbon over the hair, tied small under the chin
    for q in ("M27.5,45 Q27,66 35,75 L49,84", "M74,43 Q75.5,62 69,73 L57,84"):
        v.L(q, "#a83058")
    v.L("M28.5,45 Q28,65 36,74 L50,83", "#ff8ea8")
    v.L("M73,43 Q74.5,62 68,72 L56,83", "#ff8ea8")
    for q, c in (
        ("M52,85.5 Q47,81 45,84 Q45,88.5 52,87 Z", "#ff8ea8"),
        ("M54,85.5 Q59,81 61,84 Q61,88.5 54,87 Z", "#ff8ea8"),
        ("M52.5,87 L48.5,93 L51.5,92.6 L53,88 Z", "#e85c80"),
        ("M53.5,87 L57.5,93 L54.8,92.6 L53,88 Z", "#e85c80"),
    ):
        v.F(q, c, "#a83058")
    v.F("M52,84.5 h2.6 v3 h-2.6 Z", "#ffc0cc", "#a83058")
    # the hat
    ht = v.F("M2,36 Q24,21 48,1.6 Q50,.6 52,2 Q76,17 101,30 Q78,43 52,44.6 Q24,45.4 2,36 Z", "#ffeeb0", "#7a4a34")
    v.f("M52,2 Q76,17 101,30 Q86,38.5 70,42 Q66,22 50,1 Z", "#f9d68c", ht)
    v.f("M52,2 Q76,17 101,30 Q94,34.5 87,37.5 Q74,20 52,2 Z", "#eab868", ht)
    v.f("M48,2 Q24,21 2,36 L12,39.7 Q32,23 48,2 Z", "#fffbe0", ht)
    for k in (0.24, 0.42, 0.60, 0.78):
        f = lambda x, y: (50 + (x - 50) * k, 1 + (y - 1) * k)
        q = [f(2, 36), f(24, 45.4), f(52, 44.6), f(78, 43), f(101, 30)]
        v.L(
            f"M{q[0][0]},{q[0][1]} Q{q[1][0]},{q[1][1]} {q[2][0]},{q[2][1]} Q{q[3][0]},{q[3][1]} {q[4][0]},{q[4][1]}",
            "#e6bc72",
            ht,
        )
    for x, y in ((26, 43), (52, 45), (78, 41)):
        v.L(f"M50,3 L{x},{y}", "#f4d08a", ht)
    v.L("M3,35.6 Q24,44.4 52,43.6 Q78,42 100,29.8", "#c98a48", ht)
    v.L("M3,34.6 Q24,43.4 52,42.6 Q78,41 99,29", "#fff6cc", ht)
    # tea flower tucked by the ear
    v.B(S["hoache"], 69, 43)
    # the cup she holds out
    for x, y in ((79, 84), (86, 82)):
        v.L(f"M{x},{y+4} q-3,-3 0,-6 q3,-3 0,-6", "#ffffff")
    c = v.F("M59,92 L80,92 Q80,103 75,107 L64,107 Q59,103 59,92 Z", "#6cc4e8", "#2a4a7a")
    v.f("M74,92 L80,92 Q80,103 75,107 L70,107 Q74,102 74,92 Z", "#4490c8", c)
    v.f("M61,95 L64,95 L65,104 L63,102 Z", "#c4f0ff", c)
    v.F("M59,90.5 Q69.5,87.5 80,90.5 Q80,94 69.5,94.5 Q59,94 59,90.5 Z", "#c4f0ff", "#2a4a7a")
    v.put(v.m("M61.5,91 Q69.5,89 77.5,91 Q77,93 69.5,93.4 Q62,93 61.5,91 Z"), "#b8d24a")
    for s_, x in ((1, 53), (-1, 86)):
        X = lambda t: x + s_ * t
        g = v.F(
            f"M{X(-7)},109 Q{X(-6)},99 {X(1)},96 Q{X(9)},95 {X(11)},98 Q{X(12)},101 {X(9)},102 Q{X(12)},104 {X(9)},106 L{X(9)},109 Z",
            sk,
            ink,
        )
        v.f(f"M{X(-7)},109 Q{X(-5)},103 {X(1)},101 L{X(3)},109 Z", sk1, g)
        v.L(f"M{X(9)},101.6 L{X(2)},101.6", sk2)
        v.L(f"M{X(9)},105.6 L{X(2)},105.6", sk2)
    for q in ("M36,109 Q38,101 46,99 L50,109 Z", "M103,109 Q101,101 93,99 L89,109 Z"):
        w_ = v.F(q, "#7fd084", "#1f5a48")
        v.L(
            q.replace(" Z", "")
            .replace("M36,109 Q38,101 46,99 L50,109", "M45,100 L49,109")
            .replace("M103,109 Q101,101 93,99 L89,109", "M94,100 L90,109"),
            "#e4f8cc",
            w_,
        )
    return v.a


if __name__ == "__main__":
    a = suong_e()
    p = Pix("#f2b46a", w=230, h=112)
    p.blit(a, 4, 4)
    p.out("out/t_e.png", 8)
