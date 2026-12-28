"""Animals: cattle, poultry, dogs, cats and horses, put together from a drawn head and a rounded body.

THU["bo.vang.trai0"]: kind, coat, direction (xuong, len, trai; right is a mirror) and frame: 0 stand, 1 and 2 steps, 3 head down, 4 lying down.
A kind with _con at its end is the young one.
"""

from mat import C, mix, nb, np

INK = "#40283c"
THU = {}


def g(s):
    r = s.strip("\n").split("\n")
    w = max(map(len, r))
    return [l.ljust(w, ".") for l in r]


def spr(s, key):
    """Letters -> pixels; a letter without a colour stays clear."""
    r = g(s) if isinstance(s, str) else s
    a = np.zeros((len(r), len(r[0]), 4), np.uint8)
    for y, l in enumerate(r):
        for x, q in enumerate(l):
            if q in key:
                a[y, x] = (*C(key[q]), 255)
    return a


class Ve:
    """A small board: rounded parts with a light rim above and a shaded belly, then one dark outline round it all."""

    def __init__(s, w, h):
        s.a = np.zeros((h, w, 4), np.uint8)
        s.w, s.h = w, h
        s.yy, s.xx = np.mgrid[0:h, 0:w] + 0.5

    def o(s, cx, cy, rx, ry):
        return ((s.xx - cx) / rx) ** 2 + ((s.yy - cy) / ry) ** 2 <= 1

    def r(s, x, y, w, h):
        m = np.zeros((s.h, s.w), bool)
        m[max(0, y) : max(0, y + h), max(0, x) : max(0, x + w)] = True
        return m

    def d(s, *pts):
        """Polygon by crossing number, on pixel centres."""
        m = np.zeros((s.h, s.w), bool)
        n = len(pts)
        for i in range(n):
            (x0, y0), (x1, y1) = pts[i], pts[(i + 1) % n]
            if y0 == y1:
                continue
            up = (s.yy >= min(y0, y1)) & (s.yy < max(y0, y1))
            m ^= up & (s.xx < x0 + (s.yy - y0) * (x1 - x0) / (y1 - y0))
        return m

    def to(s, m, ramp, hi=2, sh=3, sep=None, spots=()):
        """Paints a part with its light rim and shade; spots = (mask, ramp) in other colours; sep outlines it against what is below."""
        if sep:
            e = nb(m) & ~m & (s.a[..., 3] > 0)
            s.a[e, :3] = C(sep)
        up = np.zeros_like(m)
        up[hi:] = m[:-hi] if hi else m
        dn = np.zeros_like(m)
        dn[:-sh, :-1] = m[sh:, 1:]
        for q, (a, b, c) in ((m, ramp), *((m & k, z) for k, z in spots)):
            s.a[q] = (*C(b), 255)
            s.a[q & ~dn] = (*C(c), 255)
            s.a[q & ~up] = (*C(a), 255)

    def put(s, m, c):
        s.a[m] = (*C(c), 255)

    def dan(s, q, x, y):
        h, w = q.shape[:2]
        x0, y0, x1, y1 = max(0, x), max(0, y), min(s.w, x + w), min(s.h, y + h)
        if x1 <= x0 or y1 <= y0:
            return
        r = q[y0 - y : y1 - y, x0 - x : x1 - x]
        z = r[..., 3] > 0
        s.a[y0:y1, x0:x1][z] = r[z]

    def vien(s, col=INK):
        m = s.a[..., 3] > 0
        x = m & (s.a[..., :3] != C(INK)).any(-1)  # what has its own outline already gets no second one
        s.a[nb(x) & ~m] = (*C(col), 255)
        return s.a


# ------------------------------------------------------------------ heads. abc coat, ABC second coat, h H horn, i inner ear, m M n muzzle, K eye, # ink
def guong(nua):
    """Heads from the front are drawn as their left half, the middle column last; the light stays on the left."""
    q = str.maketrans("acAC", "caCA")
    return "\n".join(l + l[-2::-1].translate(q).replace("KKw", "wKK").replace("Kw", "wK") for l in g(nua))


DAU = {
    "bo": (
        """
...........#h#.....
....#h#....#Hh#....
....#hH####HH#.##..
.....#HaabbbH###ic#
....#aaabbbbbb#iic#
...#aabbbbbbbbb#c#.
..#abbbbbbbbbbbc#..
..#bbwKbbbwKKbbc#..
..#bbKKbbbKKKbbc#..
..#bbKKbbbKKKbbc#..
.#mmmmmmbtttbbcc#..
#mmmmmmmmbbbbbc#...
#mnmmmnmmMbbbcc#...
#mmmmmmmmMbbcc#....
.#MmmmmMM#ccc#.....
..#######.###......
""",
        guong("""
.....#h#....
.....#hh#...
......#HH###
.###.#aaabbb
#iib##aabbbb
#iibb#abbbbb
.#bb#abbbbbb
..##abbbbbbb
...#abwKKbbb
...#abKKKbbb
...#abKKKbbb
...#abKKKbbb
...#atttbbbb
...#mmmmmmmm
..#mmmmmmmmm
..#mmmnmmmmm
..#mmmmmmmmm
...#Mmmmmmmm
....########
"""),
    ),
    "trau": (
        """
..####........###...
.#hhH#.......#Hhh#..
#hhH##.......##Hh#..
#hhH#..#####..#Hh#..
#hhhH##aabbb##Hhh#..
.#hhhHaabbbbHhhh##..
..###Haabbbbb#H##.##
....#abbbbbbbb##ic#.
....#abbbbbbbbb#c#..
...#abwKbbwKKbbc#...
...#abKKbbKKKbbc#...
...#abKKbbKKKbbc#...
..#mmmmmbbtttbcc#...
.#mmmmmmmbbbbbcc#...
.#mnmmnmmMbbbcc#....
.#mmmmmmmMbbcc#.....
..#MmmmMM#ccc#......
...#######.##.......
""",
        guong("""
...####......
..#hhH##.....
.#hhH#.......
.#hhH#....###
.#hhhH####aab
..#hhhHHHaabb
...##HHHaabbb
.###.##abbbbb
#iib##abbbbbb
.#ib##abbbbbb
..####abwKKbb
.....#abKKKbb
.....#abKKKbb
.....#atttbbb
.....#mmmmmmm
....#mmmmmmmm
....#mmnmmmmm
....#mmmmmmmm
.....#Mmmmmmm
......#######
"""),
    ),
    "cuu": (
        """
.....######....
...##wwwwww##..
..#wwwwwwwwWW#.
.#wwwwwwwwwwWW#
.#wwwwwwwwwwWW#
.#wffwffwwwWWW#
#ffffffffwW##..
#fwKfffwKKfeE#.
#fKKfffKKKfeeE#
#fKKfffKKKf#EE#
#ffffffttFF###.
.#nnfffffF#....
.#fmmffFF#.....
..#FFFF##......
...####........
""",
        guong("""
.....######
...##wwwwww
..#wwwwwwww
.#wwwwwwwww
.#wwwwwwwww
.#wwwffwwff
###wfffffff
#eefffffffF
#eEfwKKffff
.##fKKKffff
..#fKKKffff
..#ftttffff
...#fffffnn
...#fffffmn
....#FFFFFF
.....######
"""),
    ),
    "de": (
        """
......#h#..#h#...
.....#hh#.#hh#...
.....#hH##hH#....
.....#HH##HH#....
....##aabbbb###..
...#aabbbbbbb#i#.
...#abbbbbbbbbii#
..#bwKbbwKKbbc#i#
..#bKKbbKKKbbc##.
..#bKKbbKKKbbc#..
.#mmbbbbtttbc#...
#mmmmbbbbbbc#....
#nmmnmbbbbc#.....
.#mmmMbbcc#......
..#ww###c#.......
..#wW#.##........
...##............
""",
        guong("""
...#h#.....
...#hh#....
....#hH#...
....#HH####
.###.#Haabb
#ii###abbbb
#iibb#abbbb
.#iib#bbbbb
..###bwKKbb
....#bKKKbb
....#bKKKbb
....#btttbb
.....#bbmmm
.....#mmmmm
.....#mnmmm
......#mmmm
.......#www
.......#wWw
........###
"""),
    ),
    "ngua": (
        """
.........##..##....
........#bi##bc#...
.......##MMbbbc#...
......#MMMMbbbc#...
.....#aMMMMbbbbc#..
.....#abMMbbbbbc#..
....#abbMbbbbbbbc#.
....#abbbbbbbbbbc#.
....#bwKbbbwKKbbc#.
....#bKKbbbKKKbbc#.
....#bKKbbbKKKbbc#.
...#abKKbbbKKKbbc#.
...#abbbbbbtttbcc#.
..#mmmbbbbbbbbcc#..
.#mmmmmbbbbbbcc#...
#mmmmmmmbbbccc#....
#mnmmnmmLbcc##.....
#mmmmmmmLc##.......
.#LmmmLL##.........
..######...........
""",
        guong("""
...##......
..#ib#.....
..#iib#..##
..#iibb#MMM
...#iaMMMMM
...#aabMMMM
...#abbbMMM
...#abbbbMM
...#abbbbbM
..#abbbbbbb
..#abwKKbbb
..#abKKKbbb
..#abKKKbbb
..#abKKKbbb
...#atttbbb
...#abbbbbb
...#mmmmmmm
..#mmmmmmmm
..#mmnmmmmm
..#mmmmmmmm
...#LLmmmmm
....#######
"""),
    ),
    "cho": (
        """
...##......##..
..#ic#....#ic#.
..#iic#..#iicc#
..#aabbbbbbbcc#
.#abbbbbbbbbbc#
.#abbbbbbbbbbc#
.#bwKbbbwKKbbc#
.#bKKbbbKKKbbc#
#ABKKBBBKKKBBc#
#AAABBBBtttBC#.
#KKABBBBBBBBC#.
#AAAABBBBBCC#..
.#AnnBBBCC##...
..#tt#####.....
...##..........
""",
        guong("""
.##.......
#ii#......
#iib##.###
#iibbb#abb
.#abbbbbbb
.#abbbbbbb
.#bbbbbbbb
.#bbwKKbbb
.#bbKKKbbb
.#BBKKKBBA
.#BBtttBAA
..#BBBAAKK
..#BBBAAAK
...#CBBAtt
....#####t
.........#
"""),
    ),
    "cup": (
        """
.....######....
...##aabbbb##..
..#aabbbbbeee#.
..#abbbbbeeeE#.
.#abbbbbbeeeE#.
.#bwKbbwKKeeE#.
.#bKKbbKKKeeE#.
.#bKKbbKKKeEE#.
#aabbbbtttEE#..
#KKabbbbbcc#...
#aaabbbbcc#....
.#bnnbbcc#.....
..#tt####......
...##..........
""",
        guong("""
......####
....##aabb
...#eabbbb
..#eeebbbb
.#eeebbbbb
.#eeebbbbb
#eeEwKKbbb
#eeEbKKbbb
#eeEbKKbbb
#eE#bttbbb
.##.#abbKK
.....#abbK
......#btt
.......##t
.........#
"""),
    ),
    "corgi": (
        """
..##.......##..
.#ic#.....#ic#.
.#iic#...#iicc#
.#iibc###iiccc#
.#abbbAbbbbbcc#
.#abbbAbbbbbbc#
.#bwKbAwKKbbbc#
.#bKKbAKKKbbbc#
#ABKKAAKKKBBBc#
#AAAAAAtttBBC#.
#KKAAABBBBBBC#.
#AAAAABBBBCC#..
.#AnnABBCC##...
..#tt#####.....
...##..........
""",
        guong("""
.##........
#ii#.......
#iib#......
#iibb#.####
#iibbb#abbA
.#abbbbbbbA
.#abbbbbbbA
.#bbbbbbbAA
.#bbwKKbbAA
.#bbKKKbbAA
.#BBKKKBAAA
.#BBtttAAAA
..#BBAAAAKK
..#BBAAAAAK
...#CCAAAtt
....######t
..........#
"""),
    ),
    "xu": (
        """
....#######....
..##aabaabb##..
.#abbabbabbbb#.
.#abbbbbbbbab#.
#abbbabbbbbbbc#
#bbwKbbwKKbabc#
#abKKbbKKKbbbc#
#bbKKbbKKKabcc#
#aabbbbtttbbbc#
#KKaabbbbbabc#.
#aaabbabbbbcc#.
.#abnnbbabcc#..
..#cttcbcc##...
...########....
""",
        guong("""
....#####
..##abbab
.#abbabbb
.#bbbbbab
#abbabbbb
#bbbbbbbb
#abwKKbbb
#bbKKKbbb
#abKKKbbb
#bbtttbaa
#abbbaaKK
.#bbbaaaK
.#cbbbatt
..#cbbcct
...######
"""),
    ),
    "meo": (
        """
..#......#....
.#i#....#ic#..
.#ii#..#iic#..
.#iibbbbiicc#.
.#abbbbbbbbc#.
#abbbbbbbbbbc#
#bwKbbbwKKbbc#
#bKKbbbKKKbbc#
#BKKBBBKKKBbc#
#AAnABBtttBcc#
.#AAABBBBBcc#.
..#BnnBBcc##..
...#######....
""",
        guong("""
.#.......
#i#......
#ii#...##
#iib###bb
#aibbbbbb
#abbbbbbb
#bbbbbbbb
#bwKKbbbb
#bKKKbbbB
#BKKKBBBA
#BtttBBAA
.#BBBBAAn
..#BBBBnA
...#CCBBB
....#####
"""),
    ),
    "be": (
        """
...............##.
.....#####.####ic#
....#aabbb##iiic#.
...#aabbbbbb#cc#..
..#abbbbbbbbbc#...
..#bbbbbbbbbbc#...
..#bwKbbbwKKbc#...
..#bKKbbbKKKbc#...
..#bKKbbbKKKbc#...
.#mmmmmbtttbcc#...
#mmmmmmmbbbbc#....
#mnmmnmmMbbcc#....
.#MmmmMM#ccc#.....
..######.###......
""",
        guong("""
......######
.###.#aaabbb
#iib##aabbbb
#iibb#abbbbb
.###abbbbbbb
...#abwKKbbb
...#abKKKbbb
...#abKKKbbb
...#abKKKbbb
...#atttbbbb
...#mmmmmmmm
..#mmmmmmmmm
..#mmmnmmmmm
...#Mmmmmmmm
....########
"""),
    ),
    "cuu_con": (
        """
....#####...
..##wwwww##.
.#wwwwwwwWW#
.#wwwwwwwWW#
.#ffwfwwwWW#
#ffffffwW##.
#fwKfwKKfeE#
#fKKfKKKfeE#
#fKKfKKKF##.
.#fffttF#...
.#nffffF#...
..#FFFF#....
...####.....
""",
        guong("""
....#####
..##wwwww
.#wwwwwww
.#wwwwwww
.#wwffwff
##wffffff
#effwKKff
#EffKKKff
.##fKKKff
..#ftttff
...#fffnn
....#FFFF
.....####
"""),
    ),
    "de_con": (
        """
.....##.##....
....#hh#hh#...
...##aabbb###.
...#abbbbbb#i#
..#abbbbbbbii#
..#bwKbwKKbci#
..#bKKbKKKbc#.
..#bKKbKKKbc#.
.#mbbbbtttc#..
#mmmbbbbbcc#..
#nmnmbbbcc#...
.#mmMccc##....
..#######.....
""",
        guong("""
...##....
..#hh#...
...#hH###
.##.#aabb
#ii##abbb
#iib#bbbb
.###bwKKb
...#bKKKb
...#bKKKb
...#btttb
....#bbmm
....#mmmm
....#mnmm
.....####
"""),
    ),
    "ngua_con": (
        """
.......##..##...
......#bi##bc#..
.....##MMbbbc#..
....#MMMMbbbbc#.
...#aMMMbbbbbc#.
...#abMbbbbbbc#.
...#bwKbbwKKbc#.
...#bKKbbKKKbc#.
...#bKKbbKKKbc#.
..#mbbbbbtttcc#.
.#mmmmbbbbbcc#..
#mnmnmmbbbcc#...
#mmmmmLbcc##....
.#LmmLL###......
..#####.........
""",
        guong("""
..##.....
.#ib#....
.#iib#.##
..#iib#MM
..#aaMMMM
..#abbMMM
..#abbbMM
..#bbbbbM
..#bwKKbb
..#bKKKbb
..#bKKKbb
..#btttbb
...#mmmmm
..#mmmmmm
..#mmnmmm
...#mmmmm
....#####
"""),
    ),
}
KEY = dict(K="#2c1c34", w="#ffffff", W="#cfc8dc", i="#f0a8a0", m="#ffd8c4", M="#e0a898", L="#e0a898", n="#8c4c50", h="#fff2d0", H="#cdb088", f="#ffe8d0", F="#e0bca8", t="#f48ea0", e="#6c6484", E="#4a4462")
KEY["#"] = INK

SAU = str.maketrans("KwmMnABCt", "bbbbbbbbb")  # the back of a head is its front without a face
LEN_SAU = str.maketrans("KfFmMntw", "wwWwwwww")  # that of a sheep is all wool


def dau(ten, nhin, co, ngu=False):
    """A head: nhin 0 from the side, 1 from the front, 2 from behind; ngu = eyes shut."""
    r = g(DAU[ten][min(nhin, 1)])
    if nhin == 2:  # nothing of the face, and what is below the eyes is behind the shoulders
        n = max(y for y, l in enumerate(r) if "K" in l) + 1
        r = [l.translate(SAU if "f" not in "".join(r) else LEN_SAU) for l in r[:n]]
    if ngu:
        o = []
        for y, l in enumerate(r):
            o.append("".join(("b" if q == "K" and y + 1 < len(r) and r[y + 1][x] == "K" else "b" if q == "w" else q) for x, q in enumerate(l)))
        r = o
    k = dict(KEY)
    k.update(zip("abc", co["long"]))
    k.update(zip("ABC", co.get("long2", co["long"])))
    k.update(co.get("khac", {}))
    return spr(r, k)


def chan(v, x, y, h, w, ramp, mong, nhac=0):
    """One leg with its hoof; nhac = lifted so many pixels."""
    a, b, c = ramp
    h -= nhac
    v.put(v.r(x, y, w, h), b)
    v.put(v.r(x + w - 1, y, 1, h), c)
    m = 2 if mong else 0
    if m:
        v.put(v.r(x, y + h - m, w, m), mong)


def toi(ramp, k=0.28):
    return tuple(mix(c, "#4a2a50", k) for c in ramp)


def ngang(p, co, fr):
    """Side view, looking left."""
    W, H = p["kho"]
    v = Ve(W, H)
    A = co["long"]
    G = co.get("chan", A)
    dat = H - 1  # below the hooves
    leg, lw = p["chan"]
    nam = fr == 4
    ha = leg - 2 if nam else 0  # how far the body sinks
    x0, x1, sau = p["than"]  # left, right, depth of the body
    y1 = dat - leg + 2 + ha
    y0 = y1 - sau
    Fx, Hx = p["buoc"]
    d = {1: (-2, 2, 2, -2), 2: (2, -2, -2, 2)}.get(fr, (0, 0, 0, 0))
    n = {1: (1, 0, 0, 1), 2: (0, 1, 1, 0)}.get(fr, (0, 0, 0, 0))
    B = toi(G)
    yl = y1 - 3
    hl = dat - yl
    if not nam:
        chan(v, Fx + 3 + d[1], yl, hl, lw, B, co.get("mong"), n[1])
        chan(v, Hx - 3 + d[3], yl, hl, lw, B, co.get("mong"), n[3])
    p["duoi"](v, x1, y0, A, co, fr)
    r = sau / 2
    if p.get("long"):
        m = p["long"](v, x0, x1, y0, sau)
    else:
        m = v.o(x0 + r * 0.95, y0 + r, r * 1.02, r) | v.o(x1 - r * 0.95, y0 + r, r, r) | v.r(int(x0 + r), int(y0), int(x1 - x0 - 2 * r), int(sau))
    if not nam:
        near = [(Fx + d[0], n[0]), (Hx + d[2], n[2])]
        for x, k in near:
            v.put(v.r(x - 1, yl, 1, hl - k), B[2])
            chan(v, x, yl, hl, lw, G, co.get("mong"), k)
    if p.get("vu") and not nam:
        v.to(v.o(Hx - 3.5, y1 - 0.5, 3.6, 2.8), ("#ffd4cc", "#f8b0ac", "#e08c90"), 1, 1)
    v.to(m, A, 2, 3, spots=[(f(v, x0, y0, x1, y1), z) for f, z in co.get("dom", ())])
    if p.get("long"):
        v.put(xoan(v, x0, y0, x1, y1) & m, A[2])
    if co.get("yen"):  # a saddle on a red cloth, its girth under the belly
        sx = int((x0 + x1) / 2) - 6
        v.put(v.r(sx + 5, int(y0) + 4, 2, int(sau) - 4), "#8c4c3c")
        v.to(v.r(sx, int(y0), 13, 8), ("#f27860", "#d8483c", "#a02c40"), 1, 2, sep=A[2])
        v.put(v.r(sx, int(y0) + 7, 13, 1), "#fbce50")
        v.to(v.r(sx + 1, int(y0) - 2, 11, 4) | v.r(sx + 10, int(y0) - 4, 2, 3) | v.r(sx + 1, int(y0) - 3, 1, 2), ("#b9764f", "#87503a", "#573138"), 1, 1)
    if nam:
        for x in (Fx - 1, Hx - 3):
            v.to(v.r(x, dat - 3, lw + 3, 3), G, 1, 1, sep=B[2])
    hx, hy = p["dau"][{3: 1, 4: 2}.get(fr, 0)]
    q = dau(p["mat"], 0, co, nam)
    hy = min(hy, H - 1 - q.shape[0])
    nx, ny = p["co"]  # where the neck leaves the body and how thick it is
    cx, cy = hx + q.shape[1] * 0.62, hy + q.shape[0] * 0.55
    if ny:
        bx, by = x0 + nx, y0 + ha * 0 + r * 0.7
        t = ny / 2
        L = max(1.0, ((cx - bx) ** 2 + (cy - by) ** 2) ** 0.5)
        ux, uy = -(cy - by) / L * t, (cx - bx) / L * t
        v.to(v.d((bx + ux, by + uy), (cx + ux, cy + uy), (cx - ux, cy - uy), (bx - ux, by - uy)), A, 1, 1)
    if p.get("bom"):
        p["bom"](v, co, fr, 0, hx, hy)
    v.dan(q, hx, hy)
    return v.vien()


def doc(p, co, fr, sau=False):
    """Front (or back) view."""
    W, H = p["khod"]
    v = Ve(W, H)
    A = co["long"]
    G = co.get("chan", A)
    B = toi(G)
    dat = H - 1
    leg, lw = p["chan"]
    nam = fr == 4
    ha = leg - 2 if nam else 0
    rx, ry = p["mong"]  # half width and half height of the body seen end-on
    cx = W / 2
    cy = dat - leg + 2 + ha - ry
    g_ = p.get("dang", int(rx * 0.55))
    n = {1: (0, 2), 2: (2, 0)}.get(fr, (0, 0))
    yl = int(cy + ry) - 3
    xl = int(round(cx - g_ - lw / 2))
    if not nam:
        for x, k in ((xl - 1, n[1]), (W - lw - xl + 1, n[0])):  # the far pair
            chan(v, x, yl, dat - yl - 1, lw, B, co.get("mong"), k)
    m = p["long"](v, cx - rx, cx + rx, cy - ry, 2 * ry) if p.get("long") else v.o(cx, cy, rx, ry)
    v.to(m, A, 2, 3, spots=[(f(v, cx - rx, cy - ry, cx + rx, cy + ry), z) for f, z in co.get("domd", ())])
    if not nam:
        for x, k in ((xl, n[0]), (W - lw - xl, n[1])):
            chan(v, x, yl, dat - yl, lw, G, co.get("mong"), k)
            v.put(v.r(x + (lw if x == xl else -1), yl + 2, 1, dat - yl - 2 - k), B[2])
        if p.get("long"):  # wool hangs over the tops of the legs
            v.to(m & v.r(0, 0, W, int(cy + ry)), A, 2, 3)
            v.put(xoan(v, cx - rx, cy - ry, cx + rx, cy + ry) & m, A[2])
    elif sau or p["mat"] != "meo":  # the paws of a cat are under its chin
        for x in (xl - 1, W - lw - xl - 1):
            v.to(v.r(x, dat - 3, lw + 2, 3), G, 1, 1, sep=B[2])
    q = dau(p["mat"], 2 if sau else 1, co, nam)
    hy = min(H - 1 - q.shape[0], p["daud"][{3: 1, 4: 2}.get(fr, 0)]) if not sau else int(cy - ry - ha) + 4 - q.shape[0]
    hx = int(round(cx - q.shape[1] / 2))
    if sau:
        w = Ve(W, H)  # the head is beyond the body
        w.dan(q, hx, hy + ha + (2 if fr == 3 else 0))
        z = (w.a[..., 3] > 0) & ~(v.a[..., 3] > 0)
        e = nb(v.a[..., 3] > 0) & z
        v.a[z] = w.a[z]
        v.put(e, mix(A[2], INK, 0.3))
        p["duoid"](v, cx, cy, ry, A, co, fr)
    else:
        if p.get("bomd"):
            p["bomd"](v, co, fr, hx, hy)
        v.dan(q, hx, hy)
    return v.vien()


def day(v, pts, c, w=1):
    """A thin line of pixels through the points."""
    for (x0, y0), (x1, y1) in zip(pts, pts[1:]):
        n = int(max(abs(x1 - x0), abs(y1 - y0), 1))
        for i in range(n + 1):
            v.put(v.r(int(round(x0 + (x1 - x0) * i / n)), int(round(y0 + (y1 - y0) * i / n)), w, w), c)


def lac(fr):
    return {1: 1, 2: -1}.get(fr, 0)


def ngoi(p, co, nhin):
    """Dogs and cats sitting: nhin 0 from the side, 1 from the front, 2 from behind."""
    A = co["long"]
    G = co.get("chan", A)
    lw = p["chan"][1]
    if nhin == 0:
        W, H = p["kho"]
        v = Ve(W, H)
        dat = H - 1
        x0, x1, sau = p["than"]
        Fx, Hx = p["buoc"]
        hx, hy = p["dau"][0]
        q = dau(p["mat"], 0, co)
        y = hy + q.shape[0] - 4  # under the chin
        lech = x1 - 4  # the rump
        p["duoi"](v, lech, dat - 7, A, co, 0)
        chan(v, Fx + 2, dat - 8, 8, lw, toi(G), None)
        m = v.d((x0 + 1, y), (x0 + 7, y - 2), (lech, dat - 6), (lech, dat), (Fx + 4, dat), (Fx, dat - 6)) | v.o(lech - 3.6, dat - 4.2, 5, 4.4)
        v.to(m, A, 2, 3, spots=[(f(v, x0, y, lech + 1, dat), z) for f, z in co.get("dom", ())])
        v.to(v.r(int(lech - 7), dat - 2, 5, 2), G, 1, 1, sep=toi(A)[2])
        chan(v, Fx, dat - 9, 9, lw, G, None)
        v.dan(q, hx, hy)
        return v.vien()
    W, H = p["khod"]
    v = Ve(W, H)
    dat = H - 1
    rx, ry = p["mong"]
    cx = W / 2
    q = dau(p["mat"], nhin, co)
    hy = p["daud"][0] if nhin == 1 else H - 13 - q.shape[0]
    m = v.o(cx, dat - 4.5, rx + 1.4, 5) | v.o(cx, dat - min(8, H - 18), rx, min(7, H - 17))
    v.to(m, A, 2, 3, spots=[(f(v, cx - rx, dat - 14, cx + rx, dat), z) for f, z in co.get("domd", ())])
    xl = int(round(cx - lw - 0.5))
    if nhin == 1:
        for x in (xl, W - lw - xl):
            chan(v, x, dat - 7, 7, lw, G, None)
        v.put(v.r(int(cx), dat - 6, 1, 6) if W % 2 else v.r(int(cx) - 1, dat - 6, 2, 6), toi(G)[2])
        v.dan(q, int(round(cx - q.shape[1] / 2)), hy)
    else:
        w = Ve(W, H)
        w.dan(q, int(round(cx - q.shape[1] / 2)), hy)
        z = (w.a[..., 3] > 0) & ~(v.a[..., 3] > 0)
        v.a[z] = w.a[z]
        p["duoid"](v, cx, dat - 1, 5, A, co, 0)
    return v.vien()


def duoi_bo(v, x1, y0, A, co, fr):
    """Cow: thin, hanging, with a tuft."""
    k = lac(fr)
    day(v, [(x1 - 1, y0 + 2), (x1 + 1, y0 + 5), (x1 + 1 + k, y0 + 11)], A[1])
    v.to(v.r(int(x1 + k), int(y0 + 11), 3, 4), co.get("chom", toi(A)), 1, 1)


def duoi_bod(v, cx, cy, ry, A, co, fr):
    k = lac(fr)
    day(v, [(cx, cy - ry + 3), (cx + k, cy + 2)], A[2])
    v.to(v.r(int(cx - 1 + k), int(cy + 2), 3, 4), co.get("chom", toi(A)), 1, 1)


def duoi_ngan(v, x1, y0, A, co, fr):
    """Sheep: a stub."""
    v.to(v.o(x1 + 0.5, y0 + 7, 2.6, 3.4), A, 1, 1)


def duoi_ngand(v, cx, cy, ry, A, co, fr):
    v.to(v.o(cx, cy - 1, 2.6, 3.6), A, 1, 1, sep=A[2])


def duoi_de(v, x1, y0, A, co, fr):
    """Goat: short and up."""
    v.to(v.d((x1 - 3, y0 + 4), (x1 + 1, y0 - 3), (x1 + 3, y0 - 2), (x1 + 1, y0 + 5)), A, 1, 1)


def duoi_ded(v, cx, cy, ry, A, co, fr):
    v.to(v.o(cx, cy - ry + 1, 2, 4), A, 1, 1, sep=A[2])


def duoi_ngua(v, x1, y0, A, co, fr):
    """Horse: long hair."""
    k = lac(fr)
    M = co["bom"]
    v.to(v.d((x1 - 3, y0 + 1), (x1 + 2, y0 + 2), (x1 + 5 + k, y0 + 10), (x1 + 4 + k, y0 + 19), (x1 + 1 + k, y0 + 20), (x1 + 1, y0 + 9)), M, 1, 2, sep=A[2])


def duoi_nguad(v, cx, cy, ry, A, co, fr):
    k = lac(fr)
    v.to(v.d((cx - 1, cy - ry + 2), (cx + 2, cy - ry + 2), (cx + 4 + k, cy + 3), (cx + 2 + k, cy + 12), (cx - 2 + k, cy + 12), (cx - 3 + k, cy + 3)), co["bom"], 1, 2, sep=A[2])


def duoi_cho(v, x1, y0, A, co, fr):
    """Dog: curled over the back, wagging."""
    k = lac(fr)
    m = v.o(x1 + 0.5 + k, y0 - 1.5, 3.6, 3.6) & ~v.o(x1 - 0.5 + k, y0 - 1, 1.2, 1.4) | v.r(int(x1 - 2), int(y0), 3, 4)
    v.to(m, co.get("duoi", A), 1, 1)


def duoi_chod(v, cx, cy, ry, A, co, fr):
    k = lac(fr)
    v.to(v.o(cx + k, cy - ry + 2, 3.2, 3.2) & ~v.o(cx + k, cy - ry + 2.4, 1.1, 1.1), co.get("duoi", A), 1, 1, sep=A[2])


def duoi_cut(v, x1, y0, A, co, fr):
    """Corgi: hardly any."""
    v.to(v.o(x1, y0 + 2, 2, 2), A, 1, 1)


def duoi_cutd(v, cx, cy, ry, A, co, fr):
    v.to(v.o(cx, cy - ry + 3, 2, 2), TRANG, 1, 1, sep=A[2])


def duoi_xu(v, x1, y0, A, co, fr):
    k = lac(fr)
    v.to(v.o(x1 + 1 + k, y0 + 1, 3.4, 4.6), A, 1, 2)


def duoi_meo(v, x1, y0, A, co, fr):
    """Cat: long, held up, its tip bent."""
    k = lac(fr)
    m = v.d((x1 - 3, y0 + 3), (x1 - 1, y0 + 5), (x1 + 2.5, y0 + 1), (x1 + 2.5 + k, y0 - 6), (x1 + 0.5 + k, y0 - 7), (x1 + 0.3, y0))
    v.to(m | v.o(x1 + 2.2 + k, y0 - 6.4, 1.7, 1.7), co.get("duoi", A), 1, 1)


def duoi_meod(v, cx, cy, ry, A, co, fr):
    k = lac(fr)
    m = v.d((cx - 1, cy), (cx + 1, cy + 1), (cx + 6 + k, cy - ry - 2), (cx + 6 + k, cy - ry - 8), (cx + 4 + k, cy - ry - 8), (cx + 4 + k, cy - ry - 2))
    v.to(m, co.get("duoi", A), 1, 1, sep=A[2])


def bom_ngua(v, co, fr, _, hx, hy):
    """The mane down the neck."""
    bx, by = 26, 17
    if fr == 3:
        bx, by = 24, 19
    if fr == 4:
        by += 14
    cx, cy = hx + 11, hy + 8
    v.to(v.d((cx, cy - 6), (cx + 4, cy - 4), (bx + 2, by), (bx - 1, by + 3), (cx + 1, cy + 3)), co["bom"], 1, 2)


def bong(v, x0, x1, y0, sau):
    """Wool: a cloud of round tufts."""
    m = v.o((x0 + x1) / 2, y0 + sau / 2, (x1 - x0) / 2 - 1, sau / 2 - 0.6)
    n = 11
    for i in range(n):
        t = 2 * np.pi * i / n
        m |= v.o((x0 + x1) / 2 + np.cos(t) * ((x1 - x0) / 2 - 3), y0 + sau / 2 + np.sin(t) * (sau / 2 - 2.6), 3.4, 3.2)
    return m


def xoan(v, x0, y0, x1, y1):
    """Curls drawn inside the wool."""
    m = np.zeros((v.h, v.w), bool)
    for i, (a, b) in enumerate(((0.3, 0.3), (0.62, 0.24), (0.46, 0.52), (0.8, 0.5), (0.2, 0.6), (0.66, 0.74))):
        X, Y = int(x0 + a * (x1 - x0)), int(y0 + b * (y1 - y0))
        m |= v.r(X, Y, 3, 1) | v.r(X + 2, Y - 1, 1, 1)
    return m


LOAI = {
    "bo": dict(
        kho=(42, 33), khod=(28, 36), than=(11, 35, 17), chan=(6, 5), buoc=(13, 28), dau=((0, 1), (0, 15), (0, 14)), co=(7, 0), mat="bo",
        duoi=duoi_bo, duoid=duoi_bod, mong=(10.4, 9.5), daud=(3, 10, 11), daus=0, vu=True,
    ),
    "bo_con": dict(
        kho=(32, 26), khod=(24, 28), than=(9, 25, 11), chan=(5, 4), buoc=(10, 19), dau=((0, 3), (0, 11), (0, 12)), co=(4, 0), mat="be",
        duoi=duoi_bo, duoid=duoi_bod, mong=(7.4, 6.5), daud=(4, 9, 10), daus=3,
    ),
    "trau": dict(
        kho=(46, 36), khod=(32, 40), than=(12, 39, 19), chan=(7, 5), buoc=(14, 32), dau=((0, 0), (0, 16), (0, 15)), co=(8, 0), mat="trau",
        duoi=duoi_bo, duoid=duoi_bod, mong=(12.4, 10.5), daud=(3, 12, 13), daus=0,
    ),
    "trau_con": dict(
        kho=(33, 27), khod=(24, 28), than=(9, 26, 12), chan=(5, 4), buoc=(10, 20), dau=((0, 3), (0, 11), (0, 12)), co=(4, 0), mat="be",
        duoi=duoi_bo, duoid=duoi_bod, mong=(7.4, 6.5), daud=(4, 9, 10), daus=3,
    ),
    "cuu": dict(
        kho=(36, 30), khod=(28, 32), than=(8, 32, 18), chan=(5, 4), buoc=(13, 23), dau=((0, 4), (0, 13), (0, 12)), co=(4, 0), mat="cuu",
        duoi=duoi_ngan, duoid=duoi_ngand, mong=(12, 10), daud=(5, 10, 11), daus=1, long=bong,
    ),
    "cuu_tron": dict(
        kho=(34, 28), khod=(26, 30), than=(8, 28, 13), chan=(6, 4), buoc=(11, 21), dau=((0, 2), (0, 12), (0, 12)), co=(4, 0), mat="cuu",
        duoi=duoi_ngan, duoid=duoi_ngand, mong=(8.4, 8), daud=(3, 9, 10), daus=1,
    ),
    "cuu_con": dict(
        kho=(26, 23), khod=(20, 24), than=(7, 22, 12), chan=(4, 3), buoc=(10, 16), dau=((0, 3), (0, 9), (0, 9)), co=(3, 0), mat="cuu_con",
        duoi=duoi_ngan, duoid=duoi_ngand, mong=(7.6, 6.8), daud=(4, 9, 10), daus=2, long=bong,
    ),
    "de": dict(
        kho=(37, 33), khod=(24, 34), than=(11, 32, 13), chan=(7, 4), buoc=(13, 25), dau=((0, 1), (0, 14), (0, 13)), co=(5, 8), mat="de",
        duoi=duoi_de, duoid=duoi_ded, mong=(8, 8), daud=(1, 9, 10), daus=0,
    ),
    "de_con": dict(
        kho=(27, 24), khod=(19, 26), than=(8, 22, 9), chan=(5, 3), buoc=(9, 17), dau=((0, 2), (0, 10), (0, 10)), co=(4, 0), mat="de_con",
        duoi=duoi_de, duoid=duoi_ded, mong=(6, 6), daud=(4, 10, 11), daus=3,
    ),
    "ngua": dict(
        kho=(54, 46), khod=(28, 48), than=(17, 46, 19), chan=(12, 5), buoc=(19, 38), dau=((2, 1), (1, 24), (2, 18)), co=(8, 13), mat="ngua",
        duoi=duoi_ngua, duoid=duoi_nguad, mong=(10.4, 10.5), daud=(4, 15, 18), daus=1, bom=bom_ngua,
    ),
    "ngua_con": dict(
        kho=(34, 32), khod=(20, 34), than=(10, 28, 12), chan=(9, 4), buoc=(12, 22), dau=((0, 3), (0, 16), (0, 15)), co=(5, 8), mat="ngua_con",
        duoi=duoi_xu, duoid=duoi_chod, mong=(7, 7), daud=(4, 13, 15), daus=4,
    ),
    "cho": dict(
        kho=(33, 27), khod=(22, 30), than=(9, 26, 11), chan=(5, 4), buoc=(10, 20), dau=((0, 4), (0, 11), (0, 13)), co=(4, 0), mat="cho",
        duoi=duoi_cho, duoid=duoi_chod, mong=(6.6, 6.4), daud=(6, 12, 14), daus=5,
    ),
    "cup": dict(
        kho=(33, 27), khod=(22, 30), than=(9, 26, 11), chan=(5, 4), buoc=(10, 20), dau=((0, 5), (0, 12), (0, 14)), co=(4, 0), mat="cup",
        duoi=duoi_xu, duoid=duoi_chod, mong=(6.6, 6.4), daud=(8, 14, 15), daus=6,
    ),
    "corgi": dict(
        kho=(35, 25), khod=(22, 28), than=(9, 30, 12), chan=(3, 4), buoc=(11, 23), dau=((0, 3), (0, 9), (0, 11)), co=(4, 0), mat="corgi",
        duoi=duoi_cut, duoid=duoi_cutd, mong=(7.6, 6.6), daud=(5, 10, 12), daus=3,
    ),
    "xu": dict(
        kho=(33, 26), khod=(24, 28), than=(8, 27, 14), chan=(4, 3), buoc=(11, 20), dau=((0, 4), (0, 11), (0, 12)), co=(3, 0), mat="xu",
        duoi=duoi_xu, duoid=duoi_chod, mong=(8.6, 7.6), daud=(6, 12, 13), daus=3, long=bong,
    ),
    "meo": dict(
        kho=(31, 27), khod=(20, 28), than=(9, 23, 10), chan=(4, 3), buoc=(10, 18), dau=((0, 6), (0, 12), (0, 14)), co=(4, 0), mat="meo",
        duoi=duoi_meo, duoid=duoi_meod, mong=(6, 6), daud=(7, 12, 13), daus=6,
    ),
}
for k, u in (("cho", 0), ("cup", 2), ("corgi", 0), ("xu", 2)):  # a puppy is a big head on a small body
    LOAI[k + "_con"] = dict(LOAI[k], kho=(27, 21), khod=(20, 24), than=(9, 20, 7), chan=(4, 2), buoc=(10, 17), dau=((1, 3 + u), (0, 8 + u), (1, 8 + u)), co=(3, 4), mong=(5, 5), daud=(4 + u // 2, 8 + u // 2, 8 + u // 2), daus=2 + u // 2)
LOAI["meo_con"] = dict(LOAI["meo"], kho=(26, 21), khod=(18, 22), than=(9, 18, 6), chan=(4, 2), buoc=(10, 15), dau=((1, 5), (0, 9), (1, 9)), co=(2, 3), mong=(4, 4.5), daud=(5, 9, 10), daus=2)


def dom(*l):
    """Patches as ellipses in shares of the body box: (x, y, rx, ry)."""

    def f(v, x0, y0, x1, y1):
        m = np.zeros((v.h, v.w), bool)
        for a, b, c, d in l:
            m |= v.o(x0 + a * (x1 - x0), y0 + b * (y1 - y0), c * (x1 - x0), d * (y1 - y0))
        return m

    return f


def soc(*xs):
    """Stripes across the back, for a tabby."""

    def f(v, x0, y0, x1, y1):
        m = np.zeros((v.h, v.w), bool)
        for a in xs:
            m |= v.r(int(x0 + a * (x1 - x0)), int(y0), 1, int((y1 - y0) * 0.6))
        return m

    return f


TRANG = ("#ffffff", "#f4ece4", "#cbbccc")
KEM = ("#fff8e4", "#f4dcb4", "#d0a884")
DEN = ("#6c6484", "#4a4462", "#332e4a")
XAM = ("#b8b8cc", "#8c8ca4", "#64647e")
VANG = ("#f8c878", "#dc9848", "#b06c34")
CAM = ("#ffc070", "#f0903c", "#c06830")
NAU = ("#c88c5c", "#a0643c", "#74442e")
SOCO = ("#a87858", "#7c5040", "#583634")
TRAU = ("#a098a8", "#746c80", "#544c62")
TRAUT = ("#fce0d4", "#e8bcb0", "#c49090")
MONG = "#5c4450"
LEN = ("#ffffff", "#f6f0ec", "#d4c8d8")
bo_ = {
    "vang": dict(long=VANG, mong=MONG),
    "dom": dict(long=TRANG, mong=MONG, dom=[(dom((0.3, 0.2, 0.17, 0.42), (0.72, 0.3, 0.2, 0.5), (0.5, 0.95, 0.08, 0.2)), DEN)], domd=[(dom((0.15, 0.3, 0.3, 0.4), (0.9, 0.6, 0.25, 0.35)), DEN)]),
    "nau": dict(long=NAU, mong=MONG, dom=[(dom((0.55, 1.0, 0.3, 0.3)), TRANG)]),
}
trau_ = {
    "xam": dict(long=TRAU, mong="#3c3448", khac=dict(m="#c0b4bc", M="#988c9c", h="#d8d0c0", H="#a0948c")),
    "trang": dict(long=TRAUT, mong="#8c6468", khac=dict(m="#ffece4", M="#e0b4ac", h="#e8dcc8", H="#b8a08c")),
}
cuu_ = {
    "trang": dict(long=LEN, chan=("#ffe8d0", "#e8c8b0", "#c09c90")),
    "den": dict(long=DEN, chan=("#58506c", "#3c3650", "#2a2540"), khac=dict(w=DEN[0], W=DEN[1], f="#a89cb4", F="#80748f")),
}
cuut_ = {
    "trang": dict(long=("#fff4ec", "#fcdccc", "#dcb0a4"), khac=dict(w="#fff4ec", W="#f0ccbc")),
    "den": dict(long=("#8c84a0", "#6a6280", "#4c4662"), khac=dict(w="#8c84a0", W="#6a6280", f="#a89cb4", F="#80748f")),
}
de_ = {
    "trang": dict(long=TRANG, mong=MONG),
    "nau": dict(long=NAU, mong=MONG, dom=[(dom((0.5, 0.05, 0.6, 0.14)), SOCO)]),
    "khoang": dict(long=TRANG, mong=MONG, dom=[(dom((0.1, 0.4, 0.34, 0.9)), DEN)], domd=[(dom((0.5, 0.0, 0.8, 0.5)), DEN)]),
}
ngua_ = {
    "nau": dict(long=NAU, bom=("#6c4450", "#4a2c3c", "#34202e"), mong="#40303c", khac=dict(M="#4a2c3c")),
    "trang": dict(long=TRANG, bom=("#f0e4e0", "#d0c0cc", "#a494a8"), mong="#706070", khac=dict(M="#d0c0cc")),
    "den": dict(long=DEN, bom=("#4c4462", "#332c46", "#241f34"), mong="#241f34", khac=dict(M="#332c46", m="#a098b0", L="#7c7490")),
    "vang": dict(long=VANG, bom=("#fff6dc", "#f4dfb0", "#cfae84"), mong="#6c4c44", khac=dict(M="#f4dfb0")),
}
cho_ = {
    "vang": dict(long=VANG, long2=KEM, bung=1),
    "muc": dict(long=DEN, long2=("#8c84a0", "#6c6484", "#4a4462")),
    "phu_quoc": dict(long=NAU, long2=("#8c6050", "#6a4440", "#4c3034"), dom=[(dom((0.5, 0.0, 0.42, 0.16)), SOCO)]),
}
cup_ = {"dom": dict(long=TRANG, long2=TRANG, dom=[(dom((0.28, 0.25, 0.14, 0.32), (0.66, 0.5, 0.13, 0.3), (0.9, 0.15, 0.1, 0.25)), DEN)], domd=[(dom((0.2, 0.5, 0.2, 0.25), (0.8, 0.3, 0.2, 0.25)), DEN)], duoi=DEN)}
corgi_ = {"corgi": dict(long=CAM, long2=TRANG, chan=TRANG, dom=[(dom((0.0, 0.8, 0.3, 0.7), (0.5, 1.15, 0.6, 0.32)), TRANG)], domd=[(dom((0.5, 0.75, 0.32, 0.6)), TRANG)])}
xu_ = {"xu": dict(long=TRANG, long2=TRANG, khac=dict(c="#b4b4c8"), dom=[(dom((0.72, 0.4, 0.34, 0.8)), XAM)], domd=[])}
meo_ = {
    "muop": dict(long=XAM, long2=TRANG, dom=[(soc(0.25, 0.42, 0.6, 0.78), DEN)]),
    "mun": dict(long=DEN, long2=("#5c5474", "#4a4462", "#332e4a"), khac=dict(K="#f8d848", n="#c07088")),
    "tam_the": dict(long=TRANG, long2=TRANG, dom=[(dom((0.3, 0.2, 0.2, 0.5)), CAM), (dom((0.72, 0.3, 0.2, 0.6)), DEN)], domd=[(dom((0.2, 0.3, 0.3, 0.4)), CAM), (dom((0.85, 0.5, 0.25, 0.4)), DEN)], duoi=DEN),
    "trang": dict(long=TRANG, long2=TRANG, khac=dict(n="#f08c9c")),
    "xam": dict(long=("#a4acc4", "#7c86a4", "#586280"), long2=("#c4ccdc", "#a4acc4", "#7c86a4")),
    "vang": dict(long=CAM, long2=TRANG, dom=[(soc(0.25, 0.42, 0.6, 0.78), ("#d88038", "#c06830", "#984c28"))]),
}
MAU = {
    "bo": bo_, "bo_con": bo_, "trau": trau_, "trau_con": trau_, "cuu": cuu_, "cuu_tron": cuut_, "cuu_con": cuu_, "de": de_, "de_con": de_, "ngua": ngua_, "ngua_con": ngua_,
    "cho": cho_, "cho_con": cho_, "cup": cup_, "cup_con": cup_, "corgi": corgi_, "corgi_con": corgi_, "xu": xu_, "xu_con": xu_, "meo": meo_, "meo_con": meo_,
}


# ------------------------------------------------------------------ poultry: bodies drawn whole, heads set on them. r R comb, y Y beak and legs
GA = {
    "than": """
..............##.
.............#ab#
............#abc#
.####......#abbc#
#abbb######abbc#.
#abbbbbbbbbbbbc#.
#abbbaaabbbbbbc#.
#bbbabbbbbbbbcc#.
#bbbabbbbbbccc#..
.#bbbacccccbc#...
..#bbbbbbbcc#....
...#ccccccc#.....
....#######......
""",
    "dau": """
...##.##..
..#rr#rr#.
..#rrrrr#.
.#aabbbbb#
.#abbbbbb#
.#bwKbbbb#
Y#bKKbbbb#
YYbKKbbbc#
.#rttbbbc#
.#rrbbbb..
..#rbbbb..
""",
    "xuong": """
.....####.....
....#rrrr#....
...##rrrr##...
..#aabbbbbb#..
..#abbbbbbb#..
..#bwKbbwKb#..
..#bKKbbKKb#..
..#bKKYYKKb#..
..#ttbYYbtt#..
.#abbbrrbbbb#.
#abbbbrrbbbbc#
#abbbbbbbbbbc#
#bcbbbbbbbbcb#
#bccbbbbbbccb#
.#bbccccccbb#.
..##cccccc##..
....######....
""",
    "len": """
.....####.....
....#rrrr#....
...##rrrr##...
..#aabbbbbb#..
..#abbbbbbb#..
..#bbbbbbbb#..
..#bbb##bbb#..
.#abb#ab#bbb#.
#abb#abbc#bbc#
#abb#abbc#bbc#
#bbb#abbc#bbc#
#bbbb####bbcc#
.#bbbbbbbbcc#.
..##cccccc##..
....######....
""",
}
VIT = {
    "than": """
.............##..
............#ab#.
............#abc#
.####.....##abbc#
#abbb#####abbbc#.
#abbbbbbbbbbbbc#.
#abbbaaaabbbbbc#.
#bbbabbbbbbbbcc#.
#bbbabbbbbbccc#..
.#bbbacccccbc#...
..#bbbbbbbcc#....
...#ccccccc#.....
....#######......
""",
    "dau": """
....####..
...#hhhh#.
..#hhhhhH#
..#hhhhhH#
..#wKhhhH#
..#KKhhhH#
YYYKKhhHH#
YYYYtthHH#
.YYhhhhH#.
..#wwwww..
..#bbbbb..
""",
    "xuong": """
.....####.....
....#hhhh#....
...#hhhhhH#...
..#hhhhhhhH#..
..#hwKhhwKH#..
..#hKKhhKKH#..
..#hKKYYKKH#..
..#tYYYYYYt#..
...#YYYYYY#...
...##wwww##...
..#abbbbbbb#..
.#abbbbbbbbc#.
#abcbbbbbbcbc#
#bbccbbbbccbb#
.#bbbccccbbb#.
..##cccccc##..
....######....
""",
    "len": """
.....####.....
....#hhhh#....
...#hhhhhH#...
..#hhhhhhhH#..
..#hhhhhhHH#..
...#hhhhHH#...
....#wwww#....
...#abbbbb#...
..#abb##bbb#..
.#abb#ab#bbb#.
#abb#abbc#bbc#
#bbb#abbc#bbc#
.#bbb####bcc#.
..##cccccc##..
....######....
""",
}
CON = {  # chicks and ducklings
    "trai": """
..#####..
.#abbbb#.
#abbbbbb#
#bwKbbbb#
Y#KKbbbb#
YbKKbabb#
#bttabbc#
.#bbbbc#.
..#####..
""",
    "xuong": """
..#####..
.#abbbb#.
#abbbbbb#
#bwKbwKb#
#bKKYKKb#
#ttbYbtt#
#cbbbbbc#
.#ccccc#.
..#####..
""",
    "len": """
..#####..
.#abbbb#.
#abbbbbb#
#bbbbbbb#
#bbcbcbb#
#bbbcbbb#
#cbbbbbc#
.#ccccc#.
..#####..
""",
}


def gia_cam(H, co, fr, d):
    """Hen or duck: 0 stand, 1 2 steps, 3 pecking, 4 sitting."""
    k = dict(KEY, r="#f2543f", R="#b43044", y="#ffd070", Y="#f0a040")
    k.update(zip("abc", co["long"]))
    k.update(zip("hH", co.get("dau", co["long"][:2])))
    k["w"] = co.get("vong", co["long"][0])
    v = Ve(22, 23) if d == "trai" else Ve(16, 21)
    dat = v.h - 1
    ha = 3 if fr == 4 else 0
    b = spr(H["than"] if d == "trai" else H[d], k)
    y = dat - 3 - b.shape[0] + ha
    if fr != 4:
        for i, x in enumerate((9, 13) if d == "trai" else (5, 10)):
            t = (fr == 1 and i == 0) or (fr == 2 and i == 1)
            v.put(v.r(x + (t and d == "trai"), dat - 4, 1, 4 - t), "#d68830")
            v.put(v.r(x - (1 if d == "trai" else 0) + (t and d == "trai"), dat - 1 - t, 2, 1), "#d68830")
    if d == "trai":
        v.dan(b, 4, y)
        q = spr(H["dau"], k)
        x, yy = {1: (0, y - 5), 2: (1, y - 5), 3: (0, y + 2)}.get(fr, (1, y - 5))
        v.dan(q, x, yy)
        if fr == 3:  # with its head down there is no neck to close the outline
            z = v.a[..., 3] > 0
            e = np.zeros_like(z)
            e[1:, :11] = z[:-1, :11] & ~z[1:, :11] & (v.a[:-1, :11, :3] != C(INK)).any(-1)
            v.put(e & (v.xx < x + 10) & (v.yy > yy + 8), INK)
    else:
        v.dan(b, 1, y - (0 if fr != 3 or d == "len" else -2))
    return v.a


def ga_con(co, fr, d):
    k = dict(KEY, Y="#f0903c")
    k.update(zip("abc", co["long"]))
    b = spr(CON[d], k)
    v = Ve(11, 13)
    dat = v.h - 1
    ha = 2 if fr == 4 else 0
    if fr != 4:
        for i, x in enumerate((4, 7) if d == "trai" else (3, 7)):
            t = (fr == 1 and i == 0) or (fr == 2 and i == 1)
            v.put(v.r(x, dat - 3, 1, 3 - t), "#d68830")
    v.dan(b, 1, dat - 2 - b.shape[0] + ha + (1 if fr == 3 else 0))
    return v.a


ga_ = {
    "ri": dict(long=("#f8c878", "#d88c48", "#a45c34")),
    "trang": dict(long=TRANG),
    "ac": dict(long=DEN),
    "hoa": dict(long=("#e0a880", "#a86848", "#6c4038")),
}
vit_ = {
    "co": dict(long=("#dcc0a0", "#b08c70", "#7c5c50"), dau=("#4cb080", "#2c7c60"), vong="#ffffff"),
    "trang": dict(long=TRANG, dau=("#ffffff", "#dcd0dc")),
}
con_ = {"ri": dict(long=("#fff6b0", "#ffdc60", "#e0a838")), "ac": dict(long=("#8c84a0", "#5c5474", "#3c3650"))}
vcon_ = {"co": dict(long=("#f8e890", "#d8b458", "#a07c40"))}


MAU["ngua_yen"] = {c: dict(q, yen=1) for c, q in ngua_.items()}
LOAI["ngua_yen"] = LOAI["ngua"]


def ve_het():
    for k, l in MAU.items():
        p = LOAI[k]
        for c, co in l.items():
            for f in range(5):
                THU[f"{k}.{c}.trai{f}"] = ngang(p, co, f)
                THU[f"{k}.{c}.xuong{f}"] = doc(p, co, f)
                THU[f"{k}.{c}.len{f}"] = doc(p, co, f, True)
            if k.split("_")[0] in ("cho", "cup", "corgi", "xu", "meo"):
                for i, d in enumerate(("trai", "xuong", "len")):
                    THU[f"{k}.{c}.{d}5"] = ngoi(p, co, i)
    for d in ("trai", "xuong", "len"):
        for f in range(5):
            for c, co in ga_.items():
                THU[f"ga.{c}.{d}{f}"] = gia_cam(GA, co, f, d)
                THU[f"ga_con.{c}.{d}{f}"] = ga_con(con_["ac" if c == "ac" else "ri"], f, d)
            for c, co in vit_.items():
                THU[f"vit.{c}.{d}{f}"] = gia_cam(VIT, co, f, d)
                THU[f"vit_con.{c}.{d}{f}"] = ga_con(vcon_["co"], f, d)


ve_het()


def xuat():
    """Names as the game knows them: every dog is a "cho", whatever body it was drawn on."""
    o = {}
    for n, a in THU.items():
        k, c, f = n.split(".")
        for b in ("cup", "corgi", "xu"):
            k = {b: "cho", b + "_con": "cho_con"}.get(k, k)
        if k == "ngua_yen" and f[-1] in "34":
            continue
        o[f"a/{k}.{c}.{f}"] = a
    return o


if __name__ == "__main__":  # a sheet to look at: thu.py out.png kind...
    import sys
    import cv2

    M = dict(MAU, ga=ga_, ga_con=ga_, vit=vit_, vit_con=vit_)
    rows = [(k, c) for k in sys.argv[2:] or list(M) for c in M[k]]
    cw = max(a.shape[1] for a in THU.values()) + 2
    hs = [max(THU[f"{k}.{c}.{d}0"].shape[0] for d in ("trai", "xuong", "len")) + 4 for k, c in rows]
    o = np.zeros((sum(hs), cw * 15, 3), np.uint8)
    o[:] = C("#98d868")
    y = 0
    for (k, c), h in zip(rows, hs):
        for i, d in enumerate(("trai", "xuong", "len")):
            for f in range(5):
                a = THU[f"{k}.{c}.{d}{f}"]
                x, yy = (i * 5 + f) * cw + (cw - a.shape[1]) // 2, y + h - 2 - a.shape[0]
                z = a[..., 3] > 0
                o[yy : yy + a.shape[0], x : x + a.shape[1]][z] = a[z][:, :3]
        y += h
    S = min(4, 2400 // o.shape[1] + 1)
    cv2.imwrite(sys.argv[1], cv2.resize(o, None, fx=S, fy=S, interpolation=cv2.INTER_NEAREST)[..., ::-1])
    print(o.shape, S)
