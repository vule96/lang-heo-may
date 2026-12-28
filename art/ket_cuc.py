"""What the endings show: the watch that can be eaten, a child's drawing, the plaque in the hall, the glass case in the library."""

from bat_ngo import *


def bien_lang(w=66, h=26):
    """Ironwood, three rows of carved letters filled with gold."""
    b = Be(w, h)
    b.B(0, 2, w, h - 4, "#8a4a2c", MUC)
    b.R(2, 4, w - 4, 1, "#c07848")
    b.R(2, h - 5, w - 4, 1, "#6a3420")
    for x in (5, w - 8):
        b.R(x, 0, 3, 3, "#f4d79c")
    r = np.random.default_rng(5)
    for y, l in ((7, 46), (12, 52), (17, 38)):
        x = (w - l) // 2
        while x < (w + l) // 2:
            n = int(r.integers(2, 6))
            b.R(x, y, n, 3, "#ffd878")
            b.R(x + n // 2, y + 1, 1, 1, "#8a4a2c")
            x += n + 1
    return b.a


TRANH_CON = """
##############################
#pppppppppppppppppppppppppppp#
#ppppppppppppppppppppppyyyppp#
#pprrrrrpppppppppppppppyyyppp#
#prrrrrrrppppppppppppppyyyppp#
#prrrrrrrrpppppppppppppppppp#
#ppbppppbppppkkppppppkkppppp#
#ppbpddpbppppkkkkkkkkkkppppp#
#ppbpddpbpppkkwwkkkkkwkpppp#
#ppbpddpbpppkkwwwkkkkkkkppp#
#pppppppppppkkkkkkkwwkkpppp#
#ppopopopoppkkkkkkkkkkpppppp#
#ppgpgpgpgppkpkpppkpkpppppp#
#ppgpgpgpgppkpkpppkpkpppppp#
#pcccccccccccccccccccccccccp#
#pppppppppppppppppppppppppppp#
##############################
"""


def deu(t):
    """Rows of the same length: what is missing before the frame is paper."""
    d = t.strip("\n").split("\n")
    n = max(map(len, d))
    return "\n".join(r[:-1] + "p" * (n - len(r)) + r[-1] for r in d)


VT["bien_lang"] = bien_lang()
VT["tranh_con"] = ve_chu(deu(TRANH_CON), {"#": "#a86a40", "p": "#fffdf2", "y": "#ffc84a", "r": "#e86a5a", "b": "#7a5a8a", "d": "#a8784a", "k": "#4a3a4c", "w": "#ffffff", "o": "#f0a87c", "g": "#5a9ad8", "c": "#7cc05c"})
VT["khung_trong"] = ve_chu(deu("\n".join(["#" * 30] + ["#" + "p" * 28 + "#"] * 15 + ["#" * 30])), {"#": "#a86a40", "p": "#fff4dc"})


def tu_kinh(w=58, h=52):
    """Three shelves behind glass: butterflies, stones, a skull of a fish."""
    b = Be(w, h)
    b.B(0, 0, w, h - 3, "#a8683c", MUC)
    b.R(3, h - 3, 5, 3, MUC)
    b.R(w - 8, h - 3, 5, 3, MUC)
    b.R(4, 4, w - 8, h - 12, "#d8ecf4")
    for y in (16, 29):
        b.R(4, y, w - 8, 2, "#7a4628")
    for x, c in ((8, "#f8b04a"), (19, "#7cb8f0"), (30, "#f48eb0"), (41, "#b088e0")):  # butterflies on pins
        b.R(x, 7, 3, 5, c)
        b.R(x + 4, 7, 3, 5, c)
        b.R(x + 3, 6, 1, 7, MUC)
    for x, c in ((8, "#f0d048"), (18, "#7cd8c8"), (28, "#e8607c"), (38, "#a8a4b4"), (46, "#9c74d8")):  # stones
        b.R(x, 24, 6, 5, c)
        b.R(x + 1, 23, 4, 1, c)
        b.R(x + 1, 24, 2, 1, "#ffffff")
    for x in (8, 24, 40):  # open boxes with things from the woods
        b.R(x, 36, 11, 7, "#c89058")
        b.R(x + 1, 34, 9, 3, {8: "#d8503c", 24: "#8a9a4c", 40: "#f4e6c4"}[x])
    for i in range(9):  # light on the glass
        b.R(48 - i, 5 + i * 3, 2, 3, "#f4fcff")
    return b.a


VT["tu_kinh"] = tu_kinh()
VT["banh_dong_ho"] = ve_chu("""
.....####.....
.....#ll#.....
...########...
..#ggggggggg#.
.#gccccccccgg#
#gccckccccccg#
#gccckccccccg#
#gccckccccccg#
#gccckkkcccgg#
#gcccccccccgb#
.#gccccccccb#.
..#bbggggbb#..
...########...
""", {"#": "#7a4628", "l": "#f4d79c", "g": "#e0a458", "c": "#ffe9b8", "k": "#6b3a2c", "b": "#c07c3c"})
