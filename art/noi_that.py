"""Furniture, seen a little from above: every piece has a lit top and a darker front. ND[name] = sprite."""

from canh_vat import *

ND = {}
GO = dict(
    sang=("#f0c890", "#d9985e", "#a8683e", "#5a352c"),
    vua=("#dca068", "#b87846", "#8a5236", "#4e2c2c"),
    dam=("#b07a56", "#8a5640", "#66403a", "#3c2430"),
    do=("#f0806c", "#c8463c", "#942f38", "#5c2433"),
    trang=("#ffffff", "#e8e4ec", "#bcb4c8", "#6d5c7a"),
    xanh=("#a8d8f0", "#6cacd8", "#4680b0", "#2c4c78"),
    luc=("#b8e0a0", "#7cb870", "#548c58", "#2c5a44"),
    tre=("#f4e090", "#d8b45c", "#a8843c", "#6b4e2c"),
)


def nd(f=None, **k):
    ND[f] = k["a"]


def hop(w, top, front, go="sang", keo=0, chan=0):
    """Box: `top` rows of surface, `front` rows of face, optional drawers and feet."""
    hi, ba, sh_, ink = GO[go]
    b = Be(w, top + front + chan + 2)
    b.R(0, 0, w, top + front + 2, ink)
    b.R(1, 1, w - 2, top, ba)
    b.R(1, 1, w - 2, 1, hi)
    b.R(1, 1, 1, top, hi)
    b.R(1, top + 1, w - 2, 1, hi)
    b.R(1, top + 2, w - 2, front - 1, sh_)
    b.R(2, top + 3, w - 4, front - 3, dk(ba, 0.16))
    b.a[0, 0] = b.a[0, -1] = 0
    if keo:
        n = (w - 4) // keo
        for i in range(keo):
            b.B(2 + i * n, top + 3, n - 1, front - 4, ba, sh_)
            b.R(2 + i * n + n // 2 - 2, top + 3 + (front - 4) // 2, 3, 1, "#ffd24d")
    for x in ((1, w - 4) if chan else ()):
        b.R(x, top + front + 2, 3, chan, ink)
    return b


def bay(b, items, y, x0=3, x1=None, step=None):
    """Set item pictures on a surface, feet at row y."""
    x1 = x1 or b.w - 3
    q = [VAT[k] for k in items]
    st = step or (x1 - x0) / max(1, len(q))
    for i, a in enumerate(q):
        b.dan(a, int(x0 + i * st + (st - a.shape[1]) / 2), y - a.shape[0])


def quay(w, go="sang", items=()):
    b = Be(w, 40)
    c = hop(w, 11, 15, go)
    b.dan(c.a, 0, 12)
    bay(b, items, 23)
    return b.a


def tu(w, rows, items, go="sang", h=None):
    """Open shelves against a wall."""
    hi, ba, sh_, ink = GO[go]
    h = h or rows * 17 + 8
    b = Be(w, h)
    b.B(0, 0, w, h, dk(ba, 0.45), ink)
    b.R(1, 1, w - 2, 3, ba)
    b.R(1, 1, w - 2, 1, hi)
    b.R(1, 1, 2, h - 2, ba)
    b.R(w - 3, 1, 2, h - 2, sh_)
    for r in range(rows):
        y = 4 + (r + 1) * 17
        it = items[r % len(items)]
        if callable(it):
            it(b, 3, y - 14, w - 6, 14)
        else:
            bay(b, it, y)
        b.R(1, y, w - 2, 3, ba)
        b.R(1, y, w - 2, 1, hi)
        b.R(1, y + 3, w - 2, 1, ink) if y + 3 < h - 1 else None
    return b.a


def hang_sach(b, x, y, w, h):
    r = rng(x * 7 + y * 3 + w)
    i = x
    while i < x + w - 2:
        n = int(r.integers(2, 5))
        q = int(r.integers(h - 4, h))
        c = ("#ee4e40", "#4f8ed0", "#58ac64", "#f0b84c", "#8f68b8", "#f3e2b8", "#4cb8a8", "#c06a50")[int(r.integers(8))]
        b.R(i, y + h - q, n, q, c)
        b.R(i, y + h - q, 1, q, tone_k(c, 0.4))
        b.R(i + n - 1, y + h - q, 1, q, dk(c)) if n > 2 else None
        i += n


def hang_vai(b, x, y, w, h):
    for k, i in enumerate(range(x, x + w - 6, 8)):
        c = ("#f48eb0", "#5a6ac8", "#8fd07c", "#ffd24d", "#8f68b8", "#f08a3c")[k % 6]
        b.B(i, y + 4, 8, h - 4, c, dk(c, 0.5))
        b.R(i + 1, y + 5, 2, h - 6, tone_k(c, 0.4))
        b.R(i + 3, y + 6, 2, 2, "#ffffff")


def hang_lo(b, x, y, w, h):
    for k, i in enumerate(range(x, x + w - 4, 6)):
        c = ("#8fd07c", "#f0b84c", "#6cc4e8", "#ee7a6a", "#c8a4e8")[(k * 3 + y) % 5]
        b.B(i, y + 5, 6, h - 5, c, dk(c, 0.55))
        b.R(i + 1, y + 3, 4, 3, "#a8683e")
        b.R(i + 1, y + 7, 1, 4, "#ffffff")


def hang_thu(b, x, y, w, h):
    for k, i in enumerate(range(x, x + w - 8, 9)):
        b.R(i, y, 8, h, "#6b4632")
        b.B(i + 1, y + 5 + (k % 3), 6, 7 - (k % 3), "#fffdf2", "#a8906c") if (k * 5 + y) % 4 else None


def ban(w, go="sang", items=(), d=14):
    b = Be(w, d + 20)
    c = hop(w, d, 4, go, 0, 8)
    b.dan(c.a, 0, 6)
    bay(b, items, 6 + d - 2)
    return b.a


def giuong(c="#6cacd8", doi=False, go="vua"):
    w, h = (36 if doi else 22), 40
    hi, ba, sh_, ink = GO[go]
    b = Be(w, h)
    b.B(0, 0, w, 10, ba, ink)
    b.R(1, 1, w - 2, 2, hi)
    b.B(0, 8, w, h - 10, "#fffaf0", ink)
    for x in ((3,) if not doi else (3, 19)):
        b.B(x, 10, 15, 8, "#ffffff", "#b8b0c4")
        b.R(x + 1, 16, 13, 1, "#dcd4e0")
    b.R(1, 20, w - 2, h - 24, c)
    b.R(1, 20, w - 2, 3, tone_k(c, 0.45))
    [b.R(x, 24, 2, 2, tone_k(c, 0.35)) for x in range(4, w - 4, 6)]
    [b.R(x, 29, 2, 2, tone_k(c, 0.35)) for x in range(7, w - 4, 6)]
    b.B(0, h - 6, w, 6, ba, ink)
    b.R(1, h - 5, w - 2, 1, hi)
    return b.a


bang2 = lambda n, s, sw=None: ND.__setitem__(n, spr(s, dict(PAL, **{a: PAL.get(b, b) for a, b in (sw or {}).items()})))
bang2(
    "ghe",
    """
..########..
.#aaaaaaab#.
#abbbbbbbbc#
#abbbbbbbbc#
.#cccccccc#.
..########..
..#b#..#b#..
..#b#..#b#..
..#c#..#c#..
..###..###..
""",
)
bang2(
    "ghe_dua",
    """
.##########.
#aaaaaaaaab#
#ab######bc#
#ab#aaaa#bc#
#ab######bc#
#abaaaaaabc#
#abbbbbbbbc#
#abbbbbbbbc#
#cccccccccc#
.##########.
.#b#....#b#.
.#b#....#b#.
.#c#....#c#.
.###....###.
""",
)
bang2(
    "tivi",
    """
.....#......#...
......#....#....
.......#..#.....
.##############.
#aaaaaaaaaaaaab#
#a##########bbb#
#a#uuuuuuuu#byb#
#a#uwuuuuuu#bbb#
#a#uuuuuuuu#byb#
#a#uuuuuuuu#bbb#
#a#uuuuuuUU#bqb#
#a#uuuuUUUU#bqb#
#a##########bbb#
#bbbbbbbbbbbbbc#
################
.##..........##.
""",
)
bang2(
    "bep",
    """
..####....####......
.#nnnn#..#4444#.....
.#mnno#..#3344#.....
######################
#mmmmmmmmmmmmmmmmmmmn#
#mn####nnn####nnnnnno#
#m#3333#n#3333#nnnnno#
#mn####nnn####nnnnnno#
#nnnnnnnnnnnnnnnnnnno#
######################
#nnnnnnnnnnnnnnnnnnoo#
#nrnnrnnYnnnnnnnnnnoo#
#n################noo#
#n#PPYYPPYYPPYYPP#noo#
#n#rPPYYPPYYPPYPr#noo#
#n#rrPPPPPPPPPPrr#noo#
#n################noo#
#oooooooooooooooooooo#
######################
""",
    {"3": "#5a566e", "4": "#7a4a34"},
)
bang2(
    "tu_lanh",
    """
##################
#wwwwwwwwwwwwwwwx#
#wWWWWWWWWWWWWWxx#
#wW##WWWWWWWWWWxx#
#wW#n#WWrrWWWWWxx#
#wW#n#WWrrWWWWWxx#
#wW##WWWWWWWWWWxx#
#xxxxxxxxxxxxxxxx#
##################
#wwwwwwwwwwwwwwwx#
#wW##WWWWWWWWWWxx#
#wW#n#WWWWWYYWWxx#
#wW#n#WWWWWYYWWxx#
#wW#n#WWWWWWWWWxx#
#wW##WWgWWWWWWWxx#
#wWWWWgggWWWWWWxx#
#wWWWWWgWWWWWWWxx#
#wWWWWWWWWWWWWWxx#
#wWWWWWWWWWWWWWxx#
#wWWWWWWWWWWWWWxx#
#wWWWWWWWWWWWWWxx#
#xxxxxxxxxxxxxxxx#
#xxxxxxxxxxxxxxxx#
##################
.##............##.
""",
    {"#": "#6d5c7a"},
)
bang2(
    "cay_canh",
    """
.....gg..gg.....
..gg.glggGg.gg..
.glgDDlgDgDglgg.
..DgggDgDggggGD.
.ggDgDgggDgDDgg.
glggDDglgGDgglgD
DggDgDDgDDgDggD.
.DD.DgGDgGgD.DD.
.....DgDgDD.....
......DqD.......
......#q#.......
...##########...
...#rRRRRRRR#...
....#rRRRRR#....
....#rRRRRR#....
.....#RRRR#.....
.....######.....
""",
)
bang2(
    "dong_ho",
    """
...####...
..#aabb#..
.#a####b#.
.##wwww##.
.#ww#www#.
.#ww#www#.
.#ww####.#
.#wwwwww#.
.##wwww##.
..######..
..#b##b#..
..#b#Yb#..
..#bY#b#..
..#cccc#..
..######..
""",
)
bang2(
    "lich",
    """
.##########.
.#rrrrrrrr#.
.#rwwrrwwr#.
.#rrrrrrrr#.
.#wwwwwwww#.
.#w#w#w#ww#.
.#wwwwwwww#.
.#w#w#w#ww#.
.#wwwwwwww#.
.#w#w#w#ww#.
.#wwwwwwwW#.
.##########.
""",
)
bang2(
    "cua_so",
    """
######################
#aaaaaaaaaaaaaaaaaaab#
#a##################b#
#a#uuuuuuu#uuuuuuuu#b#
#a#uwwuuuu#uuwuuuuu#b#
#a#uwuuuuu#uuuuuuuu#b#
#a#uuuuuuu#uuuuuuuu#b#
#a##################b#
#a#uuuuuuu#uuuuuuuu#b#
#a#ggguuuu#uuuugggg#b#
#a#ggggggu#ugggggGG#b#
#a#GGGgggg#gggGGGGG#b#
#a##################b#
#cccccccccccccccccccc#
######################
""",
)
bang2(
    "tranh",
    """
####################
#YYYYYYYYYYYYYYYYYj#
#Y################j#
#Y#uuuuuuuuuurruu#j#
#Y#uuuuuuuuurrrru#j#
#Y#uuuUUuuuuurruu#j#
#Y#uuUUUUuuUUuuuu#j#
#Y#gUUUUUUUUUUggg#j#
#Y#gggggGGggggggg#j#
#Y#GGggggggggGGgg#j#
#Y################j#
#jjjjjjjjjjjjjjjjjj#
####################
""",
)
bang2(
    "tranh2",
    """
##############
#aaaaaaaaaaab#
#a##########b#
#a#wwwwwwww#b#
#a#wwwrrwww#b#
#a#wwrrrrww#b#
#a#wwwrrwww#b#
#a#wwwqwgww#b#
#a#wwgqgwww#b#
#a#wwwqwwww#b#
#a##########b#
#bbbbbbbbbbbc#
##############
""",
)
bang2(
    "chum_to",
    """
....########....
...#bccccccq#...
....########....
..##abbbbbcc##..
.#aabbbbbbbbccq#
#aabbbbbbbbbbccq
#abbbb####bbbccq
#abbbb#YY#bbbccq
#abbbb####bbbccq
#abbbbbbbbbbbccq
#abbbbbbbbbbccqq
.#bbbbbbbbbbccq#
.#bbbbbbbbbccqq#
..#bbbbbbbccqq#.
...##ccccccq##..
.....######.....
""",
)
bang2(
    "thung_ruou",
    """
...##########...
..#abbbbbbbbc#..
.################
.#abbabbabbabbcc#
#a#bbabbabbabbc#c
#abbabbabbabbabcc
#################
#abbabbabbabbabcc
#abbabb###bbabbcc
#abbab#jY#bbabbcc
#abbabb###bbabbcc
#################
#a#babbabbabbac#c
.#abbabbabbabbcc#
.################
..#ccccccccccc#..
...##########...
""",
)
bang2(
    "guong",
    """
..############..
.#YYYYYYYYYYYj#.
#Y############j#
#Y#uuuuwuuuuu#j#
#Y#uuuwuuuuuu#j#
#Y#uuwuuuuuwu#j#
#Y#uuuuuuuwuu#j#
#Y#uuuuuuwuuu#j#
#Y#uuuuuuuuuu#j#
#Y#UUuuuuuuuu#j#
#Y#UUUUuuuuuu#j#
#Y############j#
.#jjjjjjjjjjjj#.
..############..
""",
)
bang2(
    "den_dung",
    """
...######...
..#yyyyYY#..
.#yyyyyYYY#.
.#yyyyYYYj#.
.##########.
.....#......
.....#......
.....#......
.....#......
.....#......
.....#......
.....#......
.....#......
...#####....
..#abbbc#...
..#######...
""",
)
bang2(
    "be_ren",
    """
......##########......
.....#1111112223#.....
.....#1122222233#.....
.....#1122222233#.....
....#112222222233#....
...#11222222222233#...
..#1122222222222233#..
.####################.
#11112222222222223333#
#12################33#
#12#PPPPYYYYPPPPPP#33#
#22#PYYYyyyyYYYPPP#33#
#22#YYyyyyyyyyYYPP#23#
#22#PYYyyyyyyYYPPr#33#
#22#rrPPPPPPPPrrrr#33#
#22################33#
#22222222222222223333#
#23333333333333333333#
.####################.
""",
    {"#": "#4a4458"},
)
bang2(
    "de",
    """
..##############....
.#mmmnnnnnnnnnnn##..
#mnnnnnnnnnnnnnnnoo#
.##nnnnnnnnnnnnooo#.
...##nnnnnnnnoo###..
....#nnnnnnoo#......
.....#nnnnoo#.......
....#nnnnnnoo#......
...#nnnnnnnnnoo#....
...##############...
..#aabbbbbbbbbccq#..
..#abbbbbbbbbbccq#..
..#abbbbbbbbbbccq#..
..################..
""",
)
bang2(
    "khung_cui",
    """
##..............................##
#a############################b##.
#a#yYyYyYyYyYyYyYyYyYyYyYyYyY#b#..
#a############################b#..
#a#w.w.w.w.w.w.w.w.w.w.w.w.w#.b#..
#a#w.w.w.w.w.w.w.w.w.w.w.w.w#.b#..
#a############################b#..
#a#w.w.w.w.w.w.w.w.w.w.w.w.w#.b#..
#a#EFEFEFEFEFEFEFEFEFEFEFEFE#.b#..
#a#eEeEeEeEeEeEeEeEeEeEeEeEe#.b#..
#a#YEYEYEYEYEYEYEYEYEYEYEYEY#.b#..
#a#eEeEeEeEeEeEeEeEeEeEeEeEe#.b#..
#a#EFEFEFEFEFEFEFEFEFEFEFEFE#.b#..
#a############################b#..
#abbbbbbbbbbbbbbbbbbbbbbbbbbbbc#..
#a############################c#..
#a#..........................#c#..
#b#..........................#c#..
#b#..........................#c#..
###..........................###..
""",
)
bang2(
    "guong_to",
    """
......######........
....##abbbbc##......
...#a#.#b#.#c#......
..#a#..#b#..#c#.....
..#b####b####c#.....
..#b####b####c#.###.
..#a#..#b#..#c##wW#.
...#a#.#b#.#c#.#wW#.
....##bbbbbb##..###.
......##ab##.....#..
.....#.#ab#.#....#..
..################..
..#abbbbbbbbbbbbc#..
..################..
..#b#..........#c#..
..###..........###..
""",
)
bang2(
    "ban_xoay",
    """
......####......
.....#bccq#.....
....#bbcccq#....
....#bccccq#....
.....#bccq#.....
..############..
.#aabbbbbbbbcc#.
.#abbbbbbbbccc#.
..############..
......#ab#......
......#ab#......
....##abbc##....
..##aabbbbcc##..
.#aabbbbbbbccc#.
..############..
""",
)
bang2(
    "ghe_cat",
    """
...########...
..#rrrrrrrR#..
..#rrrrrrRR#..
..#rrrrrrRR#..
..#rrrrrrRR#..
.############.
#nrrrrrrrrRRo#
#nrrrrrrrrRRo#
#nRRRRRRRRRRo#
.############.
.....#no#.....
.....#no#.....
...##nnoo##...
..#nnnnoooo#..
..##########..
""",
)
bang2(
    "gia_roi",
    """
.####################.
#aaaaaaaaaaaaaaaaaaaab#
.####################.
...#....#.....#....#..
..###..###...###..###.
.#rrr##ggg#.#uuu##YYY#
.#ppp##ppp#.#ppp##ppp#
.#p#p##p#p#.#p#p##p#p#
.#ppp##ppp#.#ppp##ppp#
#RRRR##GGG##UUUU##jjj#
#RRRR##GGG##UUUU##jjj#
.#RR#..#G#...#UU#..#j#
.#RR#..#G#...#UU#..#j#
..##....#.....##....#.
""",
    {"p": "#ffd8ac"},
)
bang2(
    "bat_huong",
    """
...#...#...#...
...r...r...r...
...q...q...q...
...q...q...q...
..###########..
.#yYYYYYYYYYj#.
.#YYrYYrYYrYj#.
..#YYYYYYYYj#..
...#########...
""",
)
bang2(
    "mang_co",
    """
.#..Y...Y..Y....Y..Y...#.
#a#YyYYyYYyYYyYYyYYyYY#b#
#a#yYjYyYjYyYjYyYjYyYj#b#
#a#####################b#
#abbbbbbbbbbbbbbbbbbbbbc#
#abbbbbbbbbbbbbbbbbbbbbc#
#ccccccccccccccccccccccc#
.#######################.
..#bc#.............#bc#..
..####.............####..
""",
)
bang2(
    "mang_khong",
    """
.#.....................#.
#a#####################b#
#a#qqqqqqqqqqqqqqqqqqq#b#
#a#####################b#
#abbbbbbbbbbbbbbbbbbbbbc#
#abbbbbbbbbbbbbbbbbbbbbc#
#ccccccccccccccccccccccc#
.#######################.
..#bc#.............#bc#..
..####.............####..
""",
)
bang2(
    "o_trung",
    """
......####......
...Y.#wwWx#Y.Y..
..#Y#wwwWWx#Yy#.
.#yYyYjYyYjYyYj#
#YyYjqqqqqqjYyYj
#yYjqqqqqqqqjYyj
#YyYjqqqqqqjYyYj
.#yYyYjjjjYyYyj#
.#aabbbbbbbbbcc#
.#abbbbbbbbbccc#
..#############.
""",
)
bang2(
    "o_ga",
    """
...Y..YY..Y..Y..
..#YyYYyYYyYYy#.
.#yYyYjYyYjYyYj#
#YyYjqqqqqqjYyYj
#yYjqqqqqqqqjYyj
#YyYjqqqqqqjYyYj
.#yYyYjjjjYyYyj#
.#aabbbbbbbbbcc#
.#abbbbbbbbbccc#
..#############.
""",
)
bang2(
    "may_xot",
    """
....########......
...#rrrrrrrR#.....
..#rrwrrrrrRR#....
..#rrrrrrrrRR#....
...##########.....
....#wwwwwx#......
...#wwwwwwwx#.....
...#wwyyyywx#.##..
...#wyYYYYyx##nn#.
...#wYYYYYYx#.##..
...#wwYYYYwx#.....
....########......
...#nnnnnnoo#.....
..#nnnnnnnnoo#....
..#nrnnYnnnoo#....
..############....
""",
)
bang2(
    "may_pho_mai",
    """
...##########...
..#wwwwwwwwwx#..
.#wW######WWxx#.
.#wW#YyYY#WWxx#.
.#wW#YYjY#WWxx#.
.#wW######WWxx#.
.#wWWWWWWWWWxx#.
.##############.
.#nnnnnnnnnnoo#.
.#n#r#n#Y#nnoo#.
.#nn#nnn#nnnoo#.
.#nnnnnnnnnnoo#.
.#ooooooooooooo#
.##############.
..#o#......#o#..
..###......###..
""",
)
bang2(
    "may_len",
    """
....#......#....
...#w#....#w#...
...#wW####Ww#...
....#aaaaab#....
.##############.
.#uuuuuuuuuuUU#.
.#u#wwwwwwW#UU#.
.#u#wW#ww#W#UU#.
.#u#wwwwwwW#UU#.
.#u########UUU#.
.#uuYuurrruUUU#.
.#UUUUUUUUUUUU#.
.##############.
..#U#......#U#..
..###......###..
""",
)
bang2(
    "thung_xuat",
    """
.##############.
#aaaaaaaaaaaaab#
#a############b#
#a#qqqqqqqqqq#b#
#a############b#
#abbbbbbbbbbbbc#
#abYbbbYYbbbYbc#
#abbbbYYYYbbbbc#
#abYbbbYYbbbYbc#
#cccccccccccccc#
.##############.
""",
)
bang2(
    "nong_tam",
    """
....############....
..##yYyYyYyYyYyY##..
.#yYggwwgGggwwggYy#.
#yYgwwwgggwwwgGgwYj#
#YyggGgwwwggGgwwwyj#
#yYgwwgggGwwwgggwYj#
.#yYgGwwwgggGwwgYj#.
..##jjjjjjjjjjjj##..
....############....
""",
)
bang2(
    "chuong_nho",
    """
..####..
.#YYYj#.
.#YYYj#.
#YYYYYj#
#YYYYYj#
########
...##...
""",
)
bang2(
    "bang_den",
    """
##############################
#aaaaaaaaaaaaaaaaaaaaaaaaaaab#
#a##########################b#
#a#GGGGGGGGGGGGGGGGGGGGGGGG#b#
#a#GwwGwGGwwGGGGwwwGwGwwGGG#b#
#a#GGGGGGGGGGGGGGGGGGGGGGGG#b#
#a#GwGwwGwGGGGGGwGwwwGwGGGG#b#
#a#GGGGGGGGGGGGGGGGGGGGGGGG#b#
#a#GwwwGGGGGGGyyGGGGGGGGGGG#b#
#a#GGGGGGGGGGGGGGGGGGGGGGGG#b#
#a##########################b#
#bbbbbbbbwwbbbbrrbbbbbbbbbbbc#
##############################
""",
    {"G": "#2f6a4c"},
)
bang2(
    "lo_nung",
    """
.......########.......
.....##PPPPPOOO##.....
....#pPPPPPPPOOOO#....
...#pP#PPP#PPP#OOO#...
..#pPPPPPPPPPPPPOOO#..
..#PP#PPP####PP#OOO#..
.#pPPPP##qqqq##PPOOO#.
.#PP#PP#qrPPrq#P#OOO#.
.#PPPPP#rPYYPr#PPOOO#.
.#P#PPP#PYyyYP#PP#OO#.
.#PPPPP#PYyyYP#PPOOO#.
.######################
""",
    {"p": "#e08c6c", "P": "#c06a50", "O": "#8f4a40"},
)
N = ND
for go in ("sang", "vua", "dam", "do", "trang", "tre"):
    N[f"quay2_{go}"] = quay(32, go)
    N[f"quay3_{go}"] = quay(48, go)
    N[f"ban_{go}"] = ban(32, go)
    N[f"ban3_{go}"] = ban(48, go)
    N[f"ban1_{go}"] = ban(20, go, d=11)
N["quay_tap_hoa"] = quay(64, "sang", ("cu_cai", "trung", "ca_chua"))
N["quay_quan"] = quay(80, "do", ("ruou_nep", "ca_kho", "banh_ran", "ruou_nep"))
N["quay_thuoc"] = quay(56, "trang", ("ngai_cuu", "gung"))
N["quay_thu"] = quay(56, "luc", ("thu",))
N["quay_mat"] = quay(48, "tre", ("mat_ong", "mat_ong"))
N["quay_che"] = quay(48, "tre", ("tra_kho", "hoa_che"))
N["quay_ren"] = quay(48, "dam", ("bua", "cuoc"))
N["quay_sua"] = quay(48, "vua", ("sua_bo", "sua_bo"))
N["quay_trung"] = quay(48, "sang", ("trung", "trung_vit"))
N["quay_moc"] = quay(48, "vua", ("riu",))
N["quay_gom"] = quay(48, "vua", ("chum",))
N["quay_qua"] = quay(48, "luc", ("cam", "trai_man"))
N["quay_ca"] = quay(48, "xanh", ("ca_chep", "ca_loc"))
N["ke_hat"] = (
    tu(48, 2, [("cu_cai", "khoai_tay", "bap_cai"), ("dua_leo", "dau_tay", "su_hao")])
)
N["ke_do"] = tu(48, 2, [("gui_may", "phan_u", "binh_tuoi"), ("go", "chum", "da")])
N["ke_an"] = tu(48, 2, [("com_nam", "banh_ran", "mat_ong"), ("tra_kho", "trung", "sua_bo")])
for i, w in ((2, 32), (3, 48)):
    N[f"ke_sach{i}"] = tu(w, 2, [hang_sach], "vua", 46)
    N[f"ke_vai{i}"] = tu(w, 2, [hang_vai], "sang")
    N[f"ke_lo{i}"] = tu(w, 2, [hang_lo], "trang")
    N[f"ke_thu{i}"] = tu(w, 2, [hang_thu], "luc")
N["ke_ruou"] = tu(48, 2, [("ruou_nep", "ruou_nep", "ruou_nep"), ("mat_ong", "ruou_nep", "mat_ong")], "dam")
N["ke_gom"] = tu(
    48, 2, [("chum", "chum", "chum"), ("tra_kho", "chum", "tra_kho")], "vua"
)
N["ke_dung_cu"] = tu(48, 2, [("cuoc", "riu", "bua"), ("liem", "can_cau", "cuoc")], "dam")
N["ke_ca"] = tu(48, 2, [("ca_chep", "vo_so", "ca_loc"), ("can_cau", "ngoc_trai", "vo_so")], "xanh")
N["ke_qua"] = tu(48, 2, [("cam", "trai_hong", "xoai"), ("trai_man", "trai_vai", "buoi_da_xanh")], "luc")
N["ke_pho_mai"] = tu(32, 2, [("sua_bo", "sua_bo"), ("len_cuu", "sua_bo")], "vua")
N["ke_da"] = tu(48, 2, [("quang_dong", "quang_bac", "quang_vang"), ("hong_ngoc", "lam_ngoc", "thach_anh")], "dam")
N["tu_go"] = hop(26, 6, 30, "vua", 2).a
N["tu_ao"] = hop(32, 6, 32, "do", 2).a
N["ruong"] = hop(22, 8, 10, "vua", 1).a
N["ban_viet"] = ban(36, "vua", ("sach",))
N["ban_an"] = ban(40, "vua", ("com_nam", "ca_kho"))
N["ban_co"] = ban(28, "sang", ())
N["ban_moc"] = ban(48, "sang", ("riu", "go"))
N["ban_boi"] = ban(32, "do", ("cau_xem",))
N["ban_nau"] = ban(40, "sang", ("bap_cai", "ca_rot"))
N["ban_tra"] = ban(30, "dam", ("tra_kho",))
N["ban_ve"] = ban(36, "sang", ("hoa_lam", "thu"))
N["ban_xoi"] = ban(32, "do", ("banh_ran", "ruou_nep"))
N["ban_may"] = ban(36, "vua", ("keo", "len_cuu"))
b_ = N["ban_co"].copy()
[
    b_.__setitem__(
        (slice(9 + j * 2, 11 + j * 2), slice(5 + i * 2, 7 + i * 2)), (*C("#5a352c" if (i + j) % 2 else "#f8e8c0"), 255)
    )
    for i in range(9)
    for j in range(5)
]
N["ban_co"] = b_
for k, c in dict(xanh="#6cacd8", do="#ee6a5a", luc="#7cb870", tim="#a888d0", vang="#f0c050", hong="#f49ab4").items():
    N["giuong_" + k] = giuong(c)
    N["giuong2_" + k] = giuong(c, True)
N["giuong_benh"] = giuong("#e8f4f8", go="trang")
a_ = hop(48, 8, 16, "do").a
t_ = Be(48, 48)
t_.dan(a_, 0, 22)
t_.B(10, 2, 28, 22, "#c8463c", "#5c2433")
t_.B(14, 5, 20, 16, "#ffe9a8", "#8a5a1c")
t_.dan(ND["bat_huong"], 16, 17)
[t_.dan(VAT["hong_do"], x, 12) for x in (0, 33)]
N["ban_tho"] = t_.a
N["tu_thuoc"] = tu(48, 1, [hang_lo], "vua", 48)
q_ = N["tu_thuoc"]
T_ = Be(48, 48)
T_.a[:] = q_
[
    T_.B(3 + i * 7, 25 + j * 7, 7, 7, "#d9985e", "#8a5236") or T_.R(6 + i * 7, 28 + j * 7, 1, 1, "#ffd24d")
    for i in range(6)
    for j in range(3)
]
N["tu_thuoc"] = T_.a
N["cau_thang"] = None
b_ = Be(30, 40)
[
    b_.R(0 + i * 0, 34 - i * 6, 30, 6, ("#d9985e", "#c98348")[i % 2])
    or b_.R(0, 34 - i * 6, 30, 1, "#f0c890")
    or b_.R(0, 39 - i * 6, 30, 1, "#5a352c")
    for i in range(6)
]
b_.R(0, 0, 2, 40, "#5a352c")
b_.R(28, 0, 2, 40, "#5a352c")
N["cau_thang"] = b_.a
b_ = Be(20, 30)
cua(b_, "mot", 2, 2, 16, 28)
N["cua_trong"] = b_.a
for n in ("chau", "cui", "dong_rom", "xe_keo"):
    N[n] = VT[n]
N["can_treo"] = VAT["can_cau"]
N["chum_nho"] = VAT["chum"]
N["bao_hat"] = VAT["hat"]
N["cui_nho"] = VT["cui"]
N["tui_len"] = VAT["len_cuu"]
N["luoi_treo"] = VT["chai_luoi"]
N["den_treo"] = (lambda b: (den_long(b, 1, 4), b.a)[1])(Be(9, 18))
N["ghe_dai"] = VT["ghe_dai"]


def be_nuoc():
    """A stone basin of water: the greenhouse has one."""
    b = Be(34, 22)
    b.B(0, 4, 34, 17, "#a09cb0", "#4e4c68")
    b.B(0, 0, 34, 11, "#c8c4d2", "#4e4c68")
    b.B(3, 2, 28, 7, "#5cb4ee", "#34588c")
    b.R(4, 3, 26, 1, "#a8dcff")
    b.R(8, 5, 6, 1, "#d8f2ff")
    b.R(20, 6, 7, 1, "#d8f2ff")
    b.R(1, 11, 32, 1, "#ece8f4")
    for x in (9, 17, 25):
        b.R(x, 12, 1, 8, "#7c788e")
    b.R(1, 16, 32, 1, "#7c788e")
    return b.a


def bon_tam():
    """The wooden tub of the bathroom, with a stool, a towel and a petal or two."""
    b = Be(42, 28)
    yy, xx = np.mgrid[0:28, 0:42]
    el = lambda cx, cy, rx, ry: ((xx - cx + 0.5) / rx) ** 2 + ((yy - cy + 0.5) / ry) ** 2 <= 1
    body = (el(17, 9, 17, 8) | el(17, 19, 16, 8)) | ((yy >= 9) & (yy < 19) & (np.abs(xx - 17 + 0.5) < 16.6))
    b.put(body, "#c98348")
    for x in range(1, 34, 5):
        b.put(body & (xx == x) & (yy > 10), "#8a5236")
        b.put(body & (xx == x + 1) & (yy > 10), "#e8b074")
    for y in (17, 23):
        b.put(body & (yy == y), "#6c6c88")
        b.put(body & (yy == y - 1), "#b8b4c8")
    b.put(nb(body) & ~body | (body & ~sh(body, 0, -1)), "#5a352c")
    b.put(el(17, 9, 16, 7), "#e8b074")
    b.put(el(17, 9, 14, 5.4), "#5a352c")
    b.put(el(17, 9.6, 13.4, 4.6), "#7cc8f0")
    b.R(9, 8, 8, 1, "#d8f2ff")
    b.R(18, 11, 7, 1, "#d8f2ff")
    for x, y, c in ((12, 10, "#f48eb0"), (20, 8, "#f48eb0"), (24, 10, "#ffc4d4")):
        b.R(x, y, 2, 1, c)
    b.B(33, 17, 9, 4, "#d9985e")  # stool and towel
    b.R(34, 21, 2, 6, "#5a352c")
    b.R(39, 21, 2, 6, "#5a352c")
    b.B(34, 13, 7, 5, "#ffffff", "#8a7a88")
    b.R(35, 15, 5, 1, "#f48eb0")
    return b.a


N["be_nuoc"], N["bon_tam"] = be_nuoc(), bon_tam()
if __name__ == "__main__":
    p = Pix("#e8c898", w=760, h=560)
    x = y = 5
    hh = 0
    for n, a in sorted(N.items(), key=lambda t: t[1].shape[0]):
        if x + a.shape[1] > 755:
            x = 5
            y += hh + 4
            hh = 0
        p.blit(a, x, y)
        x += a.shape[1] + 4
        hh = max(hh, a.shape[0])
    print(len(N), y + hh)
    p.out("/tmp/nd.png", 2)
