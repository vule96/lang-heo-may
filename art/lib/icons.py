"""One vector icon set (100x100 box), drawn once and rendered in each art style.
Layer = (kind, role, path, width)  kind: F fill+outline, f fill only (clipped to last F), L line, l thin inner line (clipped)
"""

from kit import *

I = {}


def icon(name):
    def d(fn):
        I[name] = fn()
        return fn

    return d


F = lambda role, p: ("F", role, P(p) if isinstance(p, str) else p, 1)
f = lambda role, p: ("f", role, P(p) if isinstance(p, str) else p, 0)
N = lambda role, p: ("N", role, P(p) if isinstance(p, str) else p, 0)  # fill, no outline, no clip
L = lambda role, p, w=5: ("L", role, P(p) if isinstance(p, str) else p, w)
l = lambda role, p, w=3: ("l", role, P(p) if isinstance(p, str) else p, w)


def place(name, s, dx, dy, rot=0, fx=1):
    """Reuse an icon inside another one (fx=-1 mirrors)."""
    m = skia.Matrix()
    m.setTranslate(dx, dy)
    m.preRotate(rot)
    m.preScale(s * fx, s)
    o = []
    for k, r, p, w in (I[name] if isinstance(name, str) else name):
        q = skia.Path(p)
        q.transform(m)
        o.append((k, r, q, w * s))
    return o


@icon("cuoc")
def _():
    return [
        F("wood", "M12 88 L20 96 L82 30 L74 22 Z"),
        f("wood+", "M12 88 L15 91 L77 25 L74 22 Z"),
        F("metal", "M64 8 L92 34 L84 42 C66 40 52 50 42 66 L28 52 C36 34 46 20 64 8 Z"),
        f("metal+", "M64 8 L70 14 C54 24 44 38 36 60 L28 52 C36 34 46 20 64 8 Z"),
        l("metal-", "M42 66 L28 52", 7),
    ]


@icon("liem")
def _():
    return [
        F("metal", "M36 60 C16 38 28 8 62 6 C80 6 92 16 96 30 C82 20 66 22 58 32 C50 42 50 52 52 60 Z"),
        f("metal+", "M36 60 C16 38 28 8 62 6 C70 6 76 8 80 10 C52 10 36 30 42 60 Z"),
        F("wood", "M34 58 L54 60 L46 94 C42 99 30 97 28 91 Z"),
        f("wood+", "M34 58 L41 59 L34 95 L28 91 Z"),
        L("metal-", "M35 64 L52 66", 5),
    ]


@icon("riu")
def _():
    return [
        F("wood", "M18 88 L27 96 L74 30 L64 23 Z"),
        f("wood+", "M18 88 L22 92 L69 26 L64 23 Z"),
        F("metal", "M44 28 L58 10 C68 12 76 18 80 26 L94 44 C94 58 86 68 74 74 C74 60 66 50 56 44 Z"),
        f("metal+", "M94 44 C94 58 86 68 74 74 L72 68 C82 62 87 54 87 42 Z"),
        f("metal-", "M44 28 L58 10 L64 13 L50 34 Z"),
    ]


@icon("bua")
def _():
    return [
        F("wood", "M14 86 L24 96 L64 56 L54 46 Z"),
        f("wood+", "M14 86 L18 90 L58 50 L54 46 Z"),
        F("metal", "M34 30 L58 6 L94 42 L72 66 Z"),
        f("metal+", "M34 30 L58 6 L65 13 L41 37 Z"),
        f("metal-", "M61 55 L83 31 L94 42 L72 66 Z"),
    ]


@icon("tuoi")
def _():
    return [
        L("copper-", "M34 46 C32 12 70 12 68 46", 7),
        L("copper-", "M74 52 C100 46 98 88 74 84", 7),
        F("copper", "M30 74 L4 44 L14 36 L40 58 Z"),
        F("copper+", ell(9, 40, 11, 6, -42)),
        F("copper", "M28 46 L74 46 L78 86 C76 94 28 94 24 86 Z"),
        f("copper+", "M34 46 L46 46 L44 92 L32 92 Z"),
        f("copper-", "M66 46 L74 46 L78 86 C76 90 72 92 66 92 Z"),
        F("copper-", ell(51, 46, 23, 7)),
        l("copper+", "M25 78 L77 78", 4),
    ]


@icon("can")
def _():
    return [
        L("bamboo", "M8 94 L50 48 L88 8", 7),
        l("bamboo-", "M20 80 L24 84 M36 62 L40 66 M54 42 L58 46 M70 26 L74 30", 4),
        L("dark", "M88 8 C94 26 90 40 90 54", 2.5),
        F("red", ell(90, 62, 7, 9)),
        f("white", rect(80, 62, 20, 12)),
        L("dark", "M90 71 L90 82 C90 94 76 94 76 82", 3),
    ]


@icon("bapcai")
def _():
    return [
        F("leaf", "M50 94 C22 98 2 78 8 54 C2 36 18 18 34 20 C42 6 62 6 70 20 C88 18 98 38 92 54 C98 78 78 98 50 94 Z"),
        f("leaf-", "M50 94 C22 98 2 78 8 54 C16 76 36 86 60 84 C78 82 88 70 92 54 C98 78 78 98 50 94 Z"),
        F("lime", "M50 82 C28 84 20 64 24 48 C28 30 40 24 52 24 C68 24 78 34 78 52 C80 70 68 82 50 82 Z"),
        f("lime+", "M30 60 C28 40 40 30 54 30 C46 38 44 50 48 66 C40 70 34 68 30 60 Z"),
        l("leaf-", "M50 82 C48 62 52 44 64 32 M50 74 C42 62 34 56 26 54 M52 66 C60 56 68 54 77 54", 3.5),
        l("lime+", "M20 70 C14 60 14 46 20 38 M80 72 C88 62 88 48 82 38", 3.5),
    ]


@icon("cucai")
def _():
    return [
        F("leaf", "M50 40 C34 34 18 26 12 6 C32 8 46 20 50 40 Z"),
        F("leaf", "M50 40 C66 34 82 26 88 6 C68 8 54 20 50 40 Z"),
        F("leaf+", "M50 42 C38 28 40 12 50 2 C60 12 62 28 50 42 Z"),
        F("white", "M30 46 C28 64 38 82 54 98 C66 82 74 64 70 46 C62 36 38 36 30 46 Z"),
        f("white-", "M54 98 C66 82 74 64 70 46 C66 42 62 40 58 39 C64 58 60 78 47 90 Z"),
        f("lime", "M30 46 C28 52 29 54 29 56 C42 48 58 48 71 56 C72 52 72 48 70 46 C62 36 38 36 30 46 Z"),
        l("white-", "M34 62 L46 62 M40 74 L50 74", 3),
    ]


@icon("khoai")
def _():
    return [
        F("tan", "M12 60 C6 38 28 20 52 22 C78 20 96 40 90 62 C86 86 58 92 36 86 C22 82 14 74 12 60 Z"),
        f(
            "tan-",
            "M36 86 C22 82 14 74 12 60 C22 76 44 80 64 74 C80 68 88 54 88 48 C92 54 91 58 90 62 C86 86 58 92 36 86 Z",
        ),
        f("tan+", ell(40, 38, 18, 8, -14)),
        l("tan-", "M34 54 C38 58 42 58 46 54 M62 42 C66 46 70 46 74 42 M56 66 C60 69 64 69 67 66 M24 46 L28 49", 3.5),
    ]


@icon("dualeo")
def _():
    return [
        F(
            "green",
            "M10 82 C2 68 16 58 30 48 C46 36 56 20 72 10 C88 2 98 16 90 32 C78 54 56 74 38 86 C26 94 16 92 10 82 Z",
        ),
        f(
            "green+",
            "M14 76 C10 66 22 60 34 50 C48 38 60 22 74 14 C80 10 86 12 88 16 C74 20 64 36 50 50 C38 62 24 68 14 76 Z",
        ),
        f(
            "green-",
            "M38 86 C26 94 16 92 10 82 C24 86 40 74 56 60 C72 46 84 32 92 22 C93 26 92 29 90 32 C78 54 56 74 38 86 Z",
        ),
        l("green-", "M30 62 L34 66 M44 52 L48 56 M58 38 L62 42 M70 26 L74 30", 4),
        F("yellow", "M8 84 L0 80 L4 90 L2 98 L12 94 L20 98 L18 88 Z"),
    ]


@icon("dau")
def _():
    return [
        F("red", "M50 96 C24 84 10 58 14 38 C20 22 38 24 50 32 C62 24 80 22 86 38 C90 58 76 84 50 96 Z"),
        f("red-", "M50 96 C76 84 90 58 86 38 C84 32 80 29 75 28 C80 52 66 78 40 90 Z"),
        f("red+", ell(31, 46, 7, 12, 14)),
        N(
            "yellow",
            union(
                ell(34, 62, 2.6, 4),
                ell(50, 50, 2.6, 4),
                ell(66, 60, 2.6, 4),
                ell(44, 76, 2.6, 4),
                ell(58, 76, 2.6, 4),
                ell(70, 44, 2.6, 4),
            ),
        ),
        F(
            "leaf",
            "M50 34 C40 44 26 42 18 34 C28 32 32 28 34 22 C40 24 44 24 47 20 L46 6 L55 4 L55 20 C58 24 62 24 68 22 C70 28 74 32 84 34 C74 42 60 44 50 34 Z",
        ),
        f("leaf+", "M50 34 C40 40 28 38 18 34 C28 32 32 28 34 22 C40 26 46 28 50 34 Z"),
    ]


@icon("co")
def _():
    return [
        F("leaf-", "M46 94 C40 64 28 44 8 34 C32 36 48 54 54 94 Z"),
        F("leaf-", "M50 94 C56 60 72 42 94 36 C74 50 64 66 60 94 Z"),
        F("leaf", "M44 94 C46 58 38 30 24 10 C48 24 58 54 56 94 Z"),
        F("leaf", "M48 94 C48 58 58 28 78 12 C66 34 60 60 60 94 Z"),
        F("leaf+", "M46 94 C42 62 46 30 52 4 C60 30 62 62 56 94 Z"),
    ]


def sack(top, body="cloth", band=None):
    o = [
        F(body, "M22 32 C8 54 10 80 20 94 L80 94 C90 80 92 54 78 32 Z"),
        f(body + "-", "M80 94 C90 80 92 54 78 32 L66 32 C76 54 74 78 62 94 Z"),
        F(body + "+", ell(50, 31, 32, 12)),
    ]
    return o + top


@icon("phan")
def _():
    return sack([N("brown", ell(50, 31, 26, 8)), N("brown-", union(ell(40, 33, 6, 3), ell(58, 30, 7, 3)))]) + place(
        "co", 0.34, 33, 46
    )


@icon("gao")
def _():
    return sack(
        [
            N("white", "M24 31 C28 14 72 14 76 31 C70 41 30 41 24 31 Z"),
            N(
                "white-",
                union(ell(40, 30, 3, 1.6, 20), ell(52, 24, 3, 1.6, -30), ell(60, 33, 3, 1.6, 10), ell(48, 35, 3, 1.6)),
            ),
        ]
    ) + [F("red", "M50 50 L66 66 L50 82 L34 66 Z")]


@icon("botmi")
def _():
    return [
        F("paper", "M20 22 L80 22 L84 94 L16 94 Z"),
        f("paper-", "M66 22 L80 22 L84 94 L68 94 Z"),
        F("paper+", "M18 10 L82 10 L80 24 L20 24 Z"),
        L("gold", "M50 84 L50 46", 4),
        F("gold", ell(50, 42, 5, 9)),
        F("gold", ell(40, 54, 5, 9, -32)),
        F("gold", ell(60, 54, 5, 9, 32)),
        F("gold", ell(40, 68, 5, 9, -32)),
        F("gold", ell(60, 68, 5, 9, 32)),
    ]


@icon("dauan")
def _():
    return [
        F(
            "amber",
            "M40 18 L60 18 L60 30 C74 38 76 46 76 56 L76 88 C76 94 72 96 66 96 L34 96 C28 96 24 94 24 88 L24 56 C24 46 26 38 40 30 Z",
        ),
        f("amber+", "M30 52 C32 44 36 40 42 36 L42 92 L32 92 Z"),
        f("amber-", "M66 34 C74 40 76 46 76 56 L76 88 C76 94 72 96 66 96 Z"),
        F("wood", rect(38, 4, 24, 16, 3)),
        F("paper", rect(24, 58, 52, 24)),
        F("leaf", ell(50, 70, 13, 6, -24)),
    ]


@icon("gui")
def _():
    return [
        L("red", "M30 30 C8 34 8 70 26 78", 7),
        L("red", "M70 30 C92 34 92 70 74 78", 7),
        F("bamboo", "M20 26 L80 26 L72 92 C62 98 38 98 28 92 Z"),
        f("bamboo-", "M66 26 L80 26 L72 92 C68 95 64 96 60 96 Z"),
        l("bamboo-", "M22 42 L78 42 M24 58 L76 58 M26 74 L74 74 M36 26 L40 96 M50 26 L50 97 M64 26 L60 96", 3.5),
        F("bamboo+", ell(50, 26, 33, 9)),
        N("bamboo-", ell(50, 27, 25, 5)),
    ]


@icon("trung")
def _():
    return [
        F("cream", "M50 6 C72 6 88 44 88 64 C88 86 70 96 50 96 C30 96 12 86 12 64 C12 44 28 6 50 6 Z"),
        f("cream-", "M50 96 C70 96 88 86 88 64 C88 50 80 30 70 18 C78 48 68 78 30 90 C36 94 42 96 50 96 Z"),
        f("white", ell(38, 36, 9, 15, 18)),
    ]


@icon("sua")
def _():
    return [
        F(
            "white",
            "M38 18 L62 18 L62 32 C76 40 78 48 78 58 L78 88 C78 94 74 96 68 96 L32 96 C26 96 22 94 22 88 L22 58 C22 48 24 40 38 32 Z",
        ),
        f("white-", "M68 38 C76 44 78 48 78 58 L78 88 C78 94 74 96 68 96 L60 96 C70 80 70 56 62 34 Z"),
        F("blue", rect(34, 4, 32, 16, 4)),
        f("blue+", rect(34, 4, 12, 16)),
        F("blue", "M22 60 C36 52 46 68 60 60 C68 56 74 58 78 60 L78 80 L22 80 Z"),
    ]


@icon("mang")
def _():
    return [
        F("tan", "M50 4 C68 26 86 62 86 94 L14 94 C14 62 32 26 50 4 Z"),
        f("tan-", "M50 4 C68 26 86 62 86 94 L64 94 C70 60 62 28 50 4 Z"),
        F("brown", "M14 94 C16 76 22 62 30 52 C42 62 48 78 48 94 Z"),
        F("brown+", "M86 94 C84 74 78 58 70 48 C56 58 46 76 44 94 Z"),
        F("leaf", "M50 4 C42 12 38 22 38 34 C46 30 54 30 62 34 C62 22 58 12 50 4 Z"),
        l("tan-", "M28 54 C40 44 58 42 70 50", 3.5),
    ]


@icon("nam")
def _():
    return [
        F("cream", "M38 50 L62 50 C62 68 66 82 70 94 L30 94 C34 82 38 68 38 50 Z"),
        f("cream-", "M54 50 L62 50 C62 68 66 82 70 94 L56 94 Z"),
        F("brown", "M4 56 C2 26 28 8 50 8 C72 8 98 26 96 56 C78 68 22 68 4 56 Z"),
        f("brown-", "M4 56 C22 60 78 60 96 52 L96 56 C78 68 22 68 4 56 Z"),
        f("brown+", ell(36, 26, 18, 8, -18)),
        l("cream", "M30 36 L40 42 L36 50 M58 22 L62 34 L74 32 M70 44 L78 50", 4),
    ]


@icon("cachep")
def _():
    return [
        F("orange-", "M66 48 L96 18 C90 38 90 60 98 80 L66 56 Z"),
        F("orange-", "M34 32 C44 14 60 14 70 30 Z"),
        F("orange", "M4 54 C16 30 48 22 74 48 C78 50 78 54 74 58 C48 84 16 78 4 54 Z"),
        f("cream", "M4 54 C16 78 48 84 74 58 C50 66 24 66 4 54 Z"),
        N("white", ell(20, 48, 6)),
        N("dark", ell(19, 48, 3)),
        l("orange-", "M34 34 C40 44 40 58 34 72 M44 40 C48 46 48 56 44 62 M54 40 C58 46 58 56 54 62", 3.5),
        F("orange-", "M40 66 L36 84 L52 70 Z"),
    ]


@icon("quang")
def _():
    return [
        F("stone", "M10 70 L22 34 L50 12 L82 28 L94 64 L72 92 L30 92 Z"),
        f("stone+", "M22 34 L50 12 L82 28 L56 40 Z"),
        f("stone-", "M94 64 L72 92 L30 92 L54 74 Z"),
        F("copper", "M30 54 L44 46 L52 58 L42 70 L30 66 Z"),
        F("copper", "M62 48 L76 46 L80 60 L68 66 Z"),
        F("copper+", "M54 78 L66 76 L68 86 L58 88 Z"),
        f("copper+", "M54 78 L66 76 L62 81 Z"),
    ]


@icon("go")
def _():
    o = []
    for x, y in ((28, 70), (72, 70), (50, 32)):
        o += [
            F("wood", ell(x, y, 23)),
            N("wood+", ell(x, y, 16)),
            l("wood-", ell(x, y, 10), 3),
            l("wood-", ell(x, y, 4), 3),
        ]
    return o


def petals(cx, cy, r, n, role, rx=0.42):
    o = []
    for i in range(n):
        a = i * 360 / n
        p = ell(0, -r * 0.6, r * rx, r * 0.52)
        m = skia.Matrix()
        m.setTranslate(cx, cy)
        m.preRotate(a)
        p.transform(m)
        o.append(F(role, p))
    return o


@icon("hoache")
def _():
    return (
        [
            F("leaf", "M50 60 C30 90 14 92 4 88 C6 72 22 56 50 60 Z"),
            F("leaf-", "M54 60 C70 90 88 92 96 84 C92 70 78 56 54 60 Z"),
        ]
        + petals(50, 44, 44, 6, "white")
        + [
            F("gold", ell(50, 44, 13)),
            N("amber", union(ell(45, 41, 2.5), ell(54, 40, 2.5), ell(50, 48, 2.5), ell(57, 47, 2.5), ell(43, 48, 2.5))),
        ]
    )


@icon("hoadao")
def _():
    return petals(50, 50, 48, 5, "pink") + [
        N("pink-", ell(50, 50, 12)),
        N("gold", union(ell(50, 40, 3), ell(60, 47, 3), ell(56, 59, 3), ell(44, 59, 3), ell(40, 47, 3))),
    ]


@icon("tra")
def _():
    return [
        L("blue-", "M72 44 C100 36 100 80 72 74", 7),
        F("blue", "M22 52 L2 34 L12 28 L32 44 Z"),
        F("blue", "M50 92 C22 92 14 74 18 58 C22 42 36 38 50 38 C64 38 78 42 82 58 C86 74 78 92 50 92 Z"),
        f("blue-", "M50 92 C78 92 86 74 82 58 C80 50 76 45 70 42 C74 64 62 82 34 88 C38 91 44 92 50 92 Z"),
        F("white", "M28 60 C40 54 60 54 72 60 C70 72 60 78 50 78 C40 78 30 72 28 60 Z"),
        F("leaf", ell(50, 66, 11, 5, -20)),
        F("blue+", "M32 38 C34 28 66 28 68 38 Z"),
        F("blue-", ell(50, 24, 6)),
    ]


@icon("xu")
def _():
    return [
        F("gold", ell(50, 50, 45)),
        f("gold-", "M50 95 C75 95 95 75 95 50 C95 36 88 22 78 14 C88 44 72 80 24 87 C32 92 40 95 50 95 Z"),
        l("gold+", ell(50, 50, 36), 4),
        F("dark", rect(37, 37, 26, 26)),
        L("gold-", "M50 14 L50 28 M50 72 L50 86 M14 50 L28 50 M72 50 L86 50", 6),
    ]


@icon("tim")
def _():
    return [
        F(
            "red",
            "M50 92 C18 68 4 50 4 32 C4 14 18 6 30 6 C42 6 48 14 50 22 C52 14 58 6 70 6 C82 6 96 14 96 32 C96 50 82 68 50 92 Z",
        ),
        f("red-", "M50 92 C82 68 96 50 96 32 C96 20 90 12 82 9 C88 34 72 64 38 82 Z"),
        f("red+", ell(26, 28, 9, 12, 30)),
    ]


@icon("timtrong")
def _():
    return [
        F(
            "blank",
            "M50 92 C18 68 4 50 4 32 C4 14 18 6 30 6 C42 6 48 14 50 22 C52 14 58 6 70 6 C82 6 96 14 96 32 C96 50 82 68 50 92 Z",
        )
    ]


@icon("trau")
def _():
    return [
        F(
            "leaf",
            "M50 98 C44 82 6 66 6 36 C6 16 22 8 34 12 C42 14 48 20 50 28 C52 20 58 14 66 12 C78 8 94 16 94 36 C94 66 56 82 50 98 Z",
        ),
        f("leaf+", "M50 98 C44 82 6 66 6 36 C6 16 22 8 34 12 C42 14 48 20 50 28 Z"),
        l(
            "leaf-",
            "M50 28 L50 96 M50 34 C36 34 22 32 14 28 M50 34 C64 34 78 32 86 28 M50 50 C36 54 24 52 14 46 M50 50 C64 54 76 52 86 46 M50 68 C42 72 34 70 28 66 M50 68 C58 72 66 70 72 66",
            3.5,
        ),
        L("leaf-", "M50 28 C50 18 46 8 40 2", 5),
    ]


@icon("com")
def _():
    return [
        F("white", "M12 50 C12 26 32 10 50 10 C68 10 88 26 88 50 Z"),
        f("white-", "M88 50 C88 34 78 20 66 14 C74 28 74 40 70 50 Z"),
        l("white-", "M34 30 L40 32 M52 22 L56 26 M44 42 L50 40 M60 38 L64 42", 4),
        F("blue", "M4 48 L96 48 C94 74 78 88 64 92 L36 92 C22 88 6 74 4 48 Z"),
        f("blue-", "M96 48 C94 74 78 88 64 92 L52 92 C70 82 80 66 82 48 Z"),
        l("white", "M8 58 C30 64 70 64 92 58", 5),
        l("blue+", "M16 70 C24 78 30 82 36 84", 5),
    ]


@icon("nang")
def _():
    r = []
    for i in range(8):
        p = P("M50 2 L58 18 L42 18 Z")
        p.transform(skia.Matrix.RotateDeg(i * 45, skia.Point(50, 50)))
        r.append(F("gold", p))
    return r + [F("gold", ell(50, 50, 27)), f("gold+", ell(42, 42, 13))]


CLOUD = "M22 60 C4 60 2 38 18 34 C16 14 44 6 54 22 C66 10 88 20 84 38 C100 42 96 62 80 60 Z"


@icon("mua")
def _():
    return [
        F("cloud", CLOUD),
        f("cloud-", "M22 60 C4 60 2 38 18 34 C20 48 60 54 90 44 C96 54 88 61 80 60 Z"),
        L("blue", "M28 70 L22 84 M46 72 L38 92 M64 70 L58 84 M82 70 L74 90", 7),
    ]


@icon("may")
def _():
    return [
        F("gold", ell(64, 34, 24)),
        F("cloud", tf(P(CLOUD), 0.92, dx=2, dy=30)),
        f("cloud-", tf(P("M22 60 C4 60 2 38 18 34 C20 48 60 54 90 44 C96 54 88 61 80 60 Z"), 0.92, dx=2, dy=30)),
    ]


@icon("banhchung")
def _():
    return [
        F("green", rect(10, 10, 80, 80, 6)),
        f("green+", "M10 10 L90 10 L78 22 L22 22 L22 78 L10 90 Z"),
        L("red", "M36 10 L36 90 M64 10 L64 90 M10 36 L90 36 M10 64 L90 64", 6),
    ]


@icon("ma")
def _():
    return place("co", 0.98, 1, -2) + [F("bamboo", rect(38, 66, 28, 10, 4))]


@icon("noi")
def _():
    return [
        L("cloud-", "M36 20 C30 12 42 8 36 0 M52 20 C46 12 58 8 52 0 M68 20 C62 12 74 8 68 0", 5),
        F("brown", "M12 42 L88 42 C94 66 84 90 66 94 L34 94 C16 90 6 66 12 42 Z"),
        f("brown-", "M88 42 C94 66 84 90 66 94 L54 94 C74 84 80 62 74 42 Z"),
        F("brown+", "M8 42 C8 26 92 26 92 42 Z"),
        F("brown-", ell(50, 27, 8, 5)),
        L("brown-", "M10 54 L2 54 M90 54 L98 54", 7),
    ]


@icon("ngua")
def _():
    return [
        F("brown-", "M46 4 C70 8 92 30 92 96 L70 96 C72 60 62 30 46 4 Z"),
        F(
            "brown",
            "M24 96 C32 78 34 68 30 60 C18 66 8 62 6 54 C6 46 14 38 22 30 C28 18 36 12 44 10 L46 2 L54 12 C74 24 84 56 80 96 Z",
        ),
        f("brown+", "M6 54 C6 46 14 38 22 30 C28 18 36 12 44 10 C40 24 26 40 14 60 C9 60 6 58 6 54 Z"),
        N("dark", ell(37, 32, 4)),
        N("dark", ell(12, 51, 2.4)),
        L("red", "M22 30 L34 58 M30 60 L52 46", 4),
    ]


@icon("ga")
def _():
    return [
        F("red", "M34 24 C28 10 38 6 42 14 C44 2 56 4 54 14 C62 8 68 18 60 26 Z"),
        F("green-", "M64 60 C66 34 84 18 98 24 C88 32 92 48 86 66 Z"),
        F(
            "orange",
            "M34 22 C46 14 60 20 60 36 C64 48 78 52 88 50 C90 74 76 90 56 90 C34 90 26 72 30 54 C28 46 28 30 34 22 Z",
        ),
        f("orange-", "M88 50 C90 74 76 90 56 90 C48 90 42 87 37 83 C60 84 76 70 78 52 Z"),
        F("gold", "M31 30 L16 36 L31 42 Z"),
        F("red", ell(31, 48, 5, 8)),
        N("dark", ell(42, 31, 3.6)),
        L("gold-", "M50 90 L50 99 M64 89 L64 99", 5),
        F("orange-", "M46 56 C58 50 70 56 74 66 C64 76 50 72 46 56 Z"),
    ]


@icon("qua")
def _():
    return [
        F("red", rect(12, 40, 76, 54, 3)),
        f("red-", rect(66, 40, 22, 54)),
        F("red+", rect(6, 28, 88, 18, 3)),
        F("gold", rect(42, 28, 16, 66)),
        F("gold", "M50 28 C30 26 24 6 36 6 C46 6 50 18 50 28 Z"),
        F("gold", "M50 28 C70 26 76 6 64 6 C54 6 50 18 50 28 Z"),
    ]


# map pictograms
@icon("m_nha")
def _():
    return [
        F("cream", rect(18, 46, 64, 46)),
        F("red", "M4 50 L50 10 L96 50 Z"),
        f("red+", "M4 50 L50 10 L56 15 L20 50 Z"),
        F("brown", rect(41, 62, 18, 30)),
    ]


@icon("m_quay")
def _():
    return [
        F("cream", rect(16, 42, 68, 50)),
        F("red", "M8 16 L92 16 L98 44 L2 44 Z"),
        f("white", "M26 16 L42 16 L40 44 L21 44 Z M58 16 L74 16 L79 44 L60 44 Z"),
        F("wood", rect(24, 60, 52, 14)),
    ]


@icon("m_ren")
def _():
    return [
        F(
            "stone-",
            "M4 30 L74 30 C76 36 84 38 96 36 L96 44 C82 54 70 56 64 62 L64 74 L78 88 L78 94 L22 94 L22 88 L36 74 L36 58 C20 56 6 46 4 30 Z",
        ),
        f("stone", "M4 30 L74 30 L76 36 L6 38 Z"),
    ]


@icon("m_cua")
def _():
    return [
        F("metal", "M4 40 L74 20 L82 46 L78 58 L70 50 L62 62 L54 54 L46 66 L38 58 L30 70 L22 62 L14 72 Z"),
        F("wood", "M72 16 C90 10 100 24 96 42 C92 54 80 52 80 44 Z"),
        N("dark", ell(86, 30, 5, 8, -10)),
    ]


@icon("m_sach")
def _():
    return [
        F("blue", "M4 24 C20 16 38 18 50 28 C62 18 80 16 96 24 L96 84 C80 76 62 78 50 88 C38 78 20 76 4 84 Z"),
        F("paper", "M12 28 C24 22 40 24 50 34 L50 80 C40 72 24 70 12 74 Z"),
        F("paper", "M88 28 C76 22 60 24 50 34 L50 80 C60 72 76 70 88 74 Z"),
        l("paper-", "M20 40 L42 46 M20 52 L42 58 M58 46 L80 40 M58 58 L80 52", 4),
    ]


@icon("m_bo")
def _():
    return [
        F("cream-", "M24 30 C10 28 4 16 8 6 C16 18 24 18 32 20 Z"),
        F("cream-", "M76 30 C90 28 96 16 92 6 C84 18 76 18 68 20 Z"),
        F("brown", "M22 24 C36 12 64 12 78 24 C84 44 76 60 72 78 C68 96 32 96 28 78 C24 60 16 44 22 24 Z"),
        f("white", "M44 14 L56 14 L62 60 L38 60 Z"),
        F("pink", "M28 72 C36 62 64 62 72 72 C74 96 26 96 28 72 Z"),
        N("dark", union(ell(33, 42, 4), ell(67, 42, 4), ell(42, 80, 3), ell(58, 80, 3))),
        F("brown-", "M20 32 C8 32 2 40 4 48 C14 48 22 44 24 38 Z"),
        F("brown-", "M80 32 C92 32 98 40 96 48 C86 48 78 44 76 38 Z"),
    ]


@icon("m_thuoc")
def _():
    return [
        F("white", ell(50, 50, 45)),
        f("white-", "M50 95 C75 95 95 75 95 50 C95 36 88 22 78 14 C88 44 72 80 24 87 C32 92 40 95 50 95 Z"),
        F("green", "M38 18 L62 18 L62 38 L82 38 L82 62 L62 62 L62 82 L38 82 L38 62 L18 62 L18 38 L38 38 Z"),
    ]


@icon("m_dinh")
def _():
    return [
        F("wood", rect(18, 56, 64, 34)),
        F("dark", rect(42, 62, 16, 28)),
        L("red", "M26 56 L26 90 M74 56 L74 90", 7),
        F("red", "M0 40 C10 48 20 46 28 32 L72 32 C80 46 90 48 100 40 C98 54 90 62 78 62 L22 62 C10 62 2 54 0 40 Z"),
        F("red-", "M20 20 C26 26 30 24 34 14 L66 14 C70 24 74 26 80 20 C78 32 74 36 68 36 L32 36 C26 36 22 32 20 20 Z"),
        F("stone+", rect(10, 88, 80, 8)),
    ]


@icon("m_che")
def _():
    return [
        F("leaf", "M50 92 C44 60 40 30 50 4 C62 30 58 60 50 92 Z"),
        F("leaf+", "M48 88 C22 84 8 60 8 36 C30 42 46 62 48 88 Z"),
        F("leaf+", "M52 88 C78 84 92 60 92 36 C70 42 54 62 52 88 Z"),
        l("leaf-", "M50 88 L50 20 M46 84 C38 66 26 52 16 46 M54 84 C62 66 74 52 84 46", 3.5),
    ]


@icon("m_nong")
def _():
    return [
        L("red", "M30 58 C18 44 42 34 30 14 M50 54 C38 40 62 30 50 6 M70 58 C58 44 82 34 70 14", 8),
        F("blue", "M4 62 C20 54 34 70 50 62 C66 54 80 70 96 62 C94 84 74 94 50 94 C26 94 6 84 4 62 Z"),
        l("white", "M18 76 C30 70 38 82 50 76 C62 70 70 82 82 76", 5),
    ]


@icon("m_mo")
def _():
    return [
        F("stone", "M2 92 L26 34 L44 46 L60 8 L98 92 Z"),
        f("stone+", "M26 34 L44 46 L60 8 L66 22 L40 70 L20 92 L2 92 Z"),
        F("dark", "M34 92 C34 62 66 62 66 92 Z"),
        L("wood", "M34 92 L34 66 M66 92 L66 66 M28 64 L72 64", 7),
    ]


@icon("m_ho")
def _():
    return [
        F("blue", ell(50, 56, 46, 32)),
        f("blue+", "M10 48 C24 28 70 24 88 42 C64 36 32 38 10 48 Z"),
        l("white", "M22 62 C32 56 40 68 50 62 C60 56 68 68 78 62 M34 76 C42 72 50 80 60 74", 4.5),
    ]


@icon("m_rung")
def _():
    return [
        L("brown", "M28 94 L28 70 M72 94 L72 66 M50 98 L50 80", 8),
        F("leaf-", "M28 16 L48 74 L8 74 Z"),
        F("leaf-", "M72 12 L94 72 L50 72 Z"),
        F("leaf", "M50 26 L74 86 L26 86 Z"),
    ]


@icon("m_thuyen")
def _():
    return [
        L("wood-", "M52 66 L52 6", 6),
        F("red", "M56 10 C82 20 90 40 88 58 L56 58 Z"),
        F("cream", "M48 16 C30 26 20 42 18 58 L48 58 Z"),
        F("brown", "M4 64 L96 64 C90 82 78 90 66 90 L32 90 C18 90 8 80 4 64 Z"),
        f("brown+", "M4 64 L96 64 L94 71 L6 71 Z"),
    ]


def seed(crop):
    return [
        F("cloth", "M30 28 C8 46 6 74 16 90 C24 99 76 99 84 90 C94 74 92 46 70 28 Z"),
        f("cloth-", "M84 90 C94 74 92 46 70 28 L62 30 C82 50 82 78 66 97 C74 96 80 95 84 90 Z"),
        F("cloth+", "M24 6 L38 14 L50 4 L62 14 L76 6 L68 28 L32 28 Z"),
        F("red", rect(28, 23, 44, 10, 4)),
        F("paper", ell(50, 63, 25)),
    ] + place(crop, 0.38, 31, 44)


for k in ("bapcai", "cucai", "khoai", "dualeo", "dau", "co"):
    I["h_" + k] = seed(k)


# field plants (same box; ground line at y=92)
@icon("p_bapcai")
def _():
    return [
        F(
            "green",
            "M50 94 C22 98 2 78 8 54 C2 36 18 18 34 20 C42 6 62 6 70 20 C88 18 98 38 92 54 C98 78 78 98 50 94 Z",
        ),
        F("leaf", "M50 88 C26 90 12 72 16 52 C16 34 30 22 48 22 C70 20 84 34 84 52 C88 72 74 90 50 88 Z"),
        F("lime", "M50 78 C32 78 24 64 28 48 C32 34 44 30 54 32 C68 34 74 46 72 58 C70 72 62 78 50 78 Z"),
        F("lime+", "M46 66 C36 58 36 42 50 38 C62 40 66 54 58 64 C54 68 50 68 46 66 Z"),
    ]


@icon("p_mam")
def _():
    return [
        F("leaf", "M48 90 C40 60 22 54 10 58 C16 78 32 84 48 90 Z"),
        F("leaf+", "M52 90 C58 56 76 46 92 50 C88 74 70 84 52 90 Z"),
    ]


@icon("p_bapnon")
def _():
    return [
        F("leaf-", "M50 92 C20 92 4 74 8 56 C26 58 42 68 50 92 Z"),
        F("leaf-", "M50 92 C80 92 96 74 92 56 C74 58 58 68 50 92 Z"),
        F("leaf", "M50 90 C28 82 20 58 32 40 C46 50 54 66 50 90 Z"),
        F("leaf", "M50 90 C72 82 80 58 68 40 C54 50 46 66 50 90 Z"),
        F("lime", "M50 84 C36 74 38 52 50 42 C62 52 64 74 50 84 Z"),
    ]


@icon("p_dau")
def _():
    return [
        F(
            "leaf-",
            "M8 78 C0 58 14 44 30 48 C26 28 44 14 58 24 C74 16 90 32 82 48 C98 50 100 72 88 82 C76 94 20 94 8 78 Z",
        ),
        F("leaf", "M14 62 C16 48 32 46 40 56 C38 70 22 74 14 62 Z"),
        F("leaf", "M34 42 C34 26 52 20 62 32 C62 46 46 52 34 42 Z"),
        F("leaf", "M60 58 C62 44 80 42 88 54 C86 68 70 72 60 58 Z"),
        F("leaf+", "M40 66 C42 54 56 52 64 62 C62 74 48 76 40 66 Z"),
        F("red", "M26 94 C16 86 16 72 26 72 C36 72 36 86 26 94 Z"),
        F("red", "M58 96 C48 88 48 76 58 76 C68 76 68 88 58 96 Z"),
        F("red", "M80 90 C71 82 71 70 80 70 C89 70 89 82 80 90 Z"),
        N("red+", union(ell(23, 78, 2.5, 4), ell(55, 81, 2.5, 4), ell(77, 75, 2.5, 4))),
    ]


@icon("p_dauhoa")
def _():
    return (
        I["p_dau"][:5]
        + petals(28, 70, 10, 5, "white")
        + [N("gold", ell(28, 70, 3.5))]
        + petals(66, 44, 9, 5, "white")
        + [N("gold", ell(66, 44, 3.2))]
        + petals(74, 76, 9, 5, "white")
        + [N("gold", ell(74, 76, 3.2))]
    )


@icon("p_cucai")
def _():
    return [
        F("white", ell(50, 86, 20, 11)),
        F("leaf-", "M46 82 C26 78 10 60 6 36 C28 40 44 58 50 82 Z"),
        F("leaf-", "M54 82 C74 78 90 60 94 36 C72 40 56 58 50 82 Z"),
        F("leaf", "M48 82 C32 62 24 38 30 14 C46 28 54 54 52 82 Z"),
        F("leaf", "M52 82 C68 62 76 38 70 14 C54 28 46 54 48 82 Z"),
        F("leaf+", "M50 82 C42 58 42 30 50 4 C58 30 58 58 50 82 Z"),
    ]


@icon("p_khoai")
def _():
    return (
        [
            F(
                "green",
                "M6 84 C0 66 10 54 24 56 C18 36 36 24 48 34 C58 20 80 28 78 46 C94 46 100 66 92 84 C80 96 18 96 6 84 Z",
            ),
            F("green+", ell(28, 66, 14, 9, -24)),
            F("green+", ell(50, 48, 15, 10, 10)),
            F("green+", ell(72, 64, 14, 9, 24)),
            F("green+", ell(50, 78, 15, 9)),
        ]
        + petals(36, 40, 9, 5, "white")
        + [N("gold", ell(36, 40, 3))]
        + petals(66, 38, 9, 5, "white")
        + [N("gold", ell(66, 38, 3))]
    )


@icon("gieng")  # well, asp 1.2
def _():
    return [
        F("wood", "M14 24 L22 24 L22 78 L14 78 Z"),
        F("wood", "M78 24 L86 24 L86 78 L78 78 Z"),
        F("stone", "M8 70 L92 70 L92 104 C80 116 20 116 8 104 Z"),
        f("stone-", "M70 70 L92 70 L92 104 C86 110 78 112 70 113 Z"),
        l(
            "stone-",
            "M8 84 L92 84 M8 98 L92 98 M28 70 L28 84 M52 70 L52 84 M74 70 L74 84 M18 84 L18 98 M40 84 L40 98 M64 84 L64 98 M84 84 L84 98",
            3,
        ),
        F("stone+", ell(50, 70, 42, 11)),
        N("blue-", ell(50, 71, 33, 7)),
        F("red", "M0 30 L22 4 L78 4 L100 30 Z"),
        f("red+", "M0 30 L22 4 L40 4 L22 30 Z"),
        l("red-", "M14 17 L88 17", 3),
        L("cloth", "M50 30 L50 52", 3),
        F("bamboo", "M42 50 L58 50 L56 66 L44 66 Z"),
    ]


@icon("sen")  # lotus bloom
def _():
    return [
        F("pink-", "M50 84 C20 84 6 66 4 46 C18 48 30 56 50 84 Z"),
        F("pink-", "M50 84 C80 84 94 66 96 46 C82 48 70 56 50 84 Z"),
        F("pink", "M50 86 C28 78 18 50 26 26 C42 38 50 58 50 86 Z"),
        F("pink", "M50 86 C72 78 82 50 74 26 C58 38 50 58 50 86 Z"),
        F("pink+", "M50 86 C36 66 36 34 50 10 C64 34 64 66 50 86 Z"),
    ]


@icon("lasen")
def _():
    return [
        F("green", "M50 50 L96 38 C100 66 78 82 50 82 C22 82 0 68 2 48 C4 28 26 18 50 18 C70 18 86 24 92 32 Z"),
        f("green+", "M50 50 L2 48 C4 28 26 18 50 18 Z"),
        l("green-", "M50 50 L14 34 M50 50 L46 20 M50 50 L78 26 M50 50 L10 62 M50 50 L40 80 M50 50 L74 78", 3),
    ]


@icon("chuoi")  # banana plant, asp 1.2
def _():
    return [
        F("bamboo", "M44 118 C46 90 46 74 46 60 L58 60 C58 78 60 96 62 118 Z"),
        f("bamboo-", "M54 60 L58 60 C58 78 60 96 62 118 L54 118 Z"),
        F("green-", "M50 62 C34 40 16 34 0 44 C2 58 6 66 4 76 C24 74 40 70 50 62 Z"),
        F("green-", "M54 62 C70 40 88 34 100 46 C98 58 94 66 96 76 C76 74 62 70 54 62 Z"),
        F("green", "M50 62 C38 46 22 20 28 2 C46 10 54 34 54 62 Z"),
        F("green", "M52 62 C54 40 66 16 86 10 C88 30 70 52 54 62 Z"),
        L(
            "leaf",
            "M48 58 C34 50 20 48 8 54 M56 58 C70 52 84 50 94 56 M50 54 C42 38 36 22 33 10 M54 54 C62 38 72 24 80 17",
            4,
        ),
    ]


@icon("chum")  # water jar
def _():
    return [
        F("brown", "M30 14 L70 14 L70 24 C92 34 96 60 82 84 L74 94 L26 94 L18 84 C4 60 8 34 30 24 Z"),
        f("brown-", "M62 14 L70 14 L70 24 C92 34 96 60 82 84 L74 94 L56 94 C84 74 84 40 62 24 Z"),
        f("brown+", ell(28, 48, 6, 14, 10)),
        l("brown-", "M14 44 C40 52 60 52 86 44", 3),
        F("brown-", ell(50, 14, 21, 6)),
    ]


@icon("chau")  # potted flowers
def _():
    return (
        [
            F("leaf", ell(30, 46, 20, 16)),
            F("leaf", ell(70, 46, 20, 16)),
            F("leaf", ell(50, 38, 24, 20)),
            F("copper", "M24 56 L76 56 L68 94 L32 94 Z"),
            F("copper+", rect(20, 52, 60, 11)),
        ]
        + petals(34, 34, 12, 5, "pink")
        + petals(64, 28, 12, 5, "yellow")
        + petals(58, 48, 11, 5, "white")
    )


@icon("nong")  # drying tray, asp .5
def _():
    return [
        F("bamboo-", ell(50, 27, 48, 22)),
        F("bamboo", ell(50, 23, 48, 21)),
        N("bamboo-", ell(50, 24, 41, 16)),
        N("green", ell(50, 24, 38, 14)),
        N("leaf", union(ell(30, 20, 8, 4), ell(48, 28, 9, 4), ell(66, 20, 8, 4), ell(40, 16, 6, 3), ell(60, 31, 7, 3))),
        N("leaf+", union(ell(34, 26, 4, 2), ell(55, 18, 5, 2), ell(70, 27, 4, 2))),
    ]


@icon("bien")  # wooden sign
def _():
    return [
        F("wood-", "M44 50 L56 50 L56 98 L44 98 Z"),
        F("wood", "M6 18 L88 14 L98 32 L88 52 L6 50 Z"),
        f("wood+", "M6 18 L88 14 L91 20 L6 25 Z"),
        l("wood-", "M18 34 L78 32 M18 42 L60 41", 4),
    ]
