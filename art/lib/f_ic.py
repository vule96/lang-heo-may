from e_ui import *

IC = {}


def ic(n, s, sw=None):
    IC[n] = d("i_" + n, s, sw)


ic(
    "banhchung",
    """
.########.
#GgGrGgGg#
#gGgrgGgG#
#GgGrGgGg#
#rrrrrrrr#
#GgGrGgGg#
#gGgrgGgG#
#GgGrGgGg#
#gGgrgGgG#
.########.
""",
)
ic(
    "qua",
    """
..##.##...
.#YY#YY#..
..#YYY#...
##########
#iirYYrrR#
#rrrYYrrR#
##########
.#rrYYrR#.
.#rrYYrR#.
.########.
""",
)
ic(
    "ma",
    """
...g..g...
g..gl.g..g
gl.lg.gl.g
.glgg.glg.
..ggGgGg..
..DGgGGD..
...DGGD...
..#aabb#..
..#abbc#..
...####...
""",
)
ic(
    "noi",
    """
..X..X....
...X..X...
..X..X....
.########.
#cWWWWWWc#
##########
#bccccccq#
.#cccccq#.
.#ccccqq#.
..######..
""",
)
ic(
    "ngua",
    """
....##.#..
...#cq#q#.
..#cccqq#.
.#c#cccqq#
#cccccccq#
#c%ccccqq#
.##.#ccqq#
....#cccq#
...#ccccq#
...######.
""",
    {"c": "#b8703e", "q": "#6b3a2c"},
)
ic(
    "ga",
    """
..##......
.#rr#...#.
.#ww#..#w#
##w#w##ww#
Y#www#www#
.r#wwwwwx#
..#wwxwx#.
...#wxx#..
....###...
....Y.Y...
""",
)
nhaI = """
...#######...
..#iirrrrR#..
.#iirrrrrrR#.
#irrrrrrrrrR#
#RRRRRRRRRRR#
.###########.
.#wWWWWWWWx#.
.#wq#WWWWWx#.
.#wqqWWWWWx#.
.#wqqWWWWWx#.
.###########.
"""


def ngoi(n, roof, em=None):
    a, b, c = roof
    q = d("n_" + n, nhaI, {"i": a, "r": b, "R": c}).copy()
    if em:
        e = spr(em, PAL)
        z = e[..., 3] > 0
        h, w = e.shape[:2]
        q[6 + (4 - h) // 2 : 6 + (4 - h) // 2 + h, 6 + (4 - w) // 2 : 6 + (4 - w) // 2 + w][z] = e[z]
    S["n_" + n] = q


RD, BR, DK, YL, BL, GN, OR, PK = (
    ("#ffa67c", "#ee5a44", "#b43044"),
    ("#d9985e", "#b0703e", "#7a442f"),
    ("#a8a4b8", "#6e6a84", "#45425c"),
    ("#fff0a0", "#f2c14e", "#c98a34"),
    ("#a8dcff", "#4f9fe0", "#2f66ac"),
    ("#c4f08c", "#58b852", "#2f7a48"),
    ("#ffd08c", "#f28f3c", "#b8582c"),
    ("#ffd0dc", "#f07ca0", "#b04c78"),
)
ngoi("nha", RD)
ngoi("cua", BR, "ab#c\nbc#q")
ngoi("ren", DK, "###.\n.#..\n###.")
ngoi("gatrai", YL, ".r..\n#w.w\n.ww.")
ngoi("botrai", ("#ff9a80", "#c8443e", "#8a2c3a"), "#..#\n#ww#\n.TT.")
ngoi("sach", BL, "VwVw\nVwVw\nVVVV")
ngoi("quay", OR, "YrYr\n.rr.")
ngoi("thuoc", ("#ffffff", "#e4ecf0", "#a8b8c8"), ".GG.\nGGGG\n.GG.")
ngoi("noi", GN, "#..#\ncccc\n.cc.")
d(
    "n_dinh",
    """
#...............#
##..#########..##
#r##iirrrrrrR##R#
.#iirrrrrrrrrRR#.
..#RRRRRRRRRRR#..
.##iirrrrrrrrR##.
#iirrrrrrrrrrrRR#
##RRRRRRRRRRRRR##
..#############..
..#Yq#Yqqq#Yq#Y#.
..#Yq#Yqqq#Yq#Y#.
..#Yq#Yqqq#Yq#Y#.
.################
.#222222222222x#.
.###############.
""",
    {"i": "#ff9a80", "r": "#d0483e", "R": "#8f2f38"},
)
d(
    "n_mo",
    """
.....####.....
...##2223##...
..#12222333#..
.#122####333#.
.#12#vvvv#33#.
#122#vvvv#333#
#22#ab##ab#33#
#22#ab##ab#33#
##############
""",
)
d(
    "n_nong",
    """
...w...w.....
....w...w....
...w...w.....
..#########..
.#2uuuuuuu3#.
#2uUuUuUUuu3#
#2UuUUuUuUU3#
.#3UUUUUUU3#.
..#########..
""",
    {"w": "#ffffff"},
)
d(
    "n_thuyen",
    """
.....#w#.....
.....#ww#....
.....#www#...
.....#wwx#...
.....#wwxx#..
.....#wxxx#..
.....#####...
##...#c#...##
#ab#######bc#
.#abbbbbbbc#.
..#cccccqq#..
...#######...
""",
)
