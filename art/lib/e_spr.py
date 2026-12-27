"""Version E sprites: hand-placed pixels on a 16x16 grid, handheld-console style. One shared palette, soft outlines."""

from pix import *

PAL = {
    "#": "#40283c",
    "%": "#7a4a50",
    "a": "#f4bf80",
    "b": "#cd8649",
    "c": "#985532",
    "q": "#6b3a2c",
    "m": "#f2f8fa",
    "n": "#b8cad8",
    "o": "#7f94b0",
    "p": "#ffcf98",
    "P": "#f0924e",
    "O": "#b96036",
    "l": "#d2f27c",
    "g": "#80d052",
    "G": "#42a04a",
    "D": "#256f48",
    "r": "#f2543f",
    "R": "#b43044",
    "i": "#ff9a80",
    "y": "#fff2a8",
    "Y": "#fbce50",
    "j": "#d6943c",
    "w": "#ffffff",
    "W": "#f8ecd2",
    "x": "#dcc6b2",
    "X": "#b8a2aa",
    "u": "#b0e8ff",
    "U": "#5ab2ec",
    "V": "#3278c4",
    "v": "#234f90",
    "s": "#ffe0ba",
    "S": "#f4b58e",
    "z": "#cf8266",
    "t": "#ffcade",
    "T": "#f48eb0",
    "Q": "#bc5a82",
    "e": "#d2a8ea",
    "E": "#9264ba",
    "F": "#623e88",
    "1": "#ece8e8",
    "2": "#b8b4c0",
    "3": "#807e94",
    "4": "#58566e",
    "h": "#7a5666",
    "H": "#4e3448",
    "B": "#6f97e8",
}
S = {}


def d(name, s, swap=None):
    k = dict(PAL)
    if swap:
        k.update({a: PAL[b] if b in PAL else b for a, b in swap.items()})
    S[name] = spr(s, k)
    return S[name]


# ---------------------------------------------------------------- tools
d(
    "cuoc",
    """
.......#####....
......#mmnnn##..
......#nnnnnno#.
.......##ab#nno#
........#ab##no#
.......#ab#..#o#
......#ab#....#.
.....#ab#.......
....#ab#........
...#ab#.........
..#ab#..........
.#ab#...........
#bb#............
#c#.............
.#..............
""",
)
d(
    "liem",
    """
....#####.......
..##mmnnn##.....
.#mnn###nno#....
.#n##...##no#...
.##.......#no#..
..........#no#..
..........#no#..
.........#nno#..
........#nno#...
.......##no#....
......#ab##.....
.....#ab#.......
....#ab#........
...#ab#.........
...#b#..........
....#...........
""",
)
d(
    "riu",
    """
.............##.
......####..#ab#
.....#mmnn##ab#.
....#mnnnnoab#..
....#mnnnoab#...
....#mnnoabo#...
....#mnoabno#...
.....##ab#oo#...
......#ab###....
.....#ab#.......
....#ab#........
...#ab#.........
..#ab#..........
.#ab#...........
.#b#............
..#.............
""",
)
d(
    "bua",
    """
......###.......
.....#mnn##.....
....#mnnnno##...
....#nnnnnnno#..
.....#onnnnnno#.
......##onnnno#.
.......#b#ono#..
......#ab###....
.....#ab#.......
....#ab#........
...#ab#.........
..#ab#..........
.#ab#...........
.#b#............
..#.............
""",
)
d(
    "tuoi",
    """
........####....
.......#PPPP#...
......#P####P#..
......#P#..#P#..
.##..########P#.
#pp#.#ppPPPO#P#.
#PPO##pPPPPO#P#.
.#PPO#pPPPPO#P#.
..#PPOpPPPPOP#..
...#PPpPPPPO#...
....##pPPPPO#...
.....#pPPPPO#...
.....#PPPOOO#...
......######....
""",
)
d(
    "can",
    """
...........##...
..........#ab#..
.........#ab#X..
........#ab#..X.
.......#ab#...X.
......#ab#....X.
.....#ab#.....X.
....#ab#.....###
...#ab#.....#ir#
..#abn#.....#rR#
.#abno#.....#wx#
.#bc##.......##.
#bc#..........4.
#c#.........4.4.
.#...........4..
""",
)
# ---------------------------------------------------------------- produce and goods
d(
    "cucai",
    """
....##...##.....
...#lg#.#gG#....
...#lgG#lgG#....
....#gGlgG###...
..###GgGG#lg#...
.#lg##gG#gG#....
..#GG####G#.....
...##wwwx##.....
....#wwwWx#.....
....#wwwWx#.....
....#wwWWx#.....
.....#wWWx#.....
.....#wWx#......
......#Wx#......
.......#x#......
........#.......
""",
)
d(
    "khoai",
    """
.....######.....
...##aaaabb#....
..#aaaaabbbb#...
.#aaacaabbbbb#..
.#aaaaabbbcbb#..
.#aabbbbbbbbc#..
.#abbbcbbbbcc#..
..#bbbbbbbcc#...
...#cbbccccc#...
....########....
""",
)
d(
    "trung",
    """
......####......
.....#wwWW#.....
....#wwwWWW#....
....#wwWWWW#....
...#wwWWWWWx#...
...#wwWWWWWx#...
...#wWWWWWWx#...
...#WWWWWWxx#...
...#WWWWWWxx#...
....#WWWWxx#....
.....#xxxx#.....
......####......
""",
)
d(
    "sua",
    """
......####......
.....#uUUV#.....
.....#UUVV#.....
.....######.....
......#wW#......
.....#wwWx#.....
....#wwwWWx#....
...#wwwwWWWx#...
...#wwwwWWWx#...
...#UUUUUUUV#...
...#UwUwUwUV#...
...#UUUUUUUV#...
...#wwwwWWWx#...
...#wwwwWWxx#...
....########....
""",
)
d(
    "mang",
    """
.......##.......
......#lg#......
......#gG#......
.....#agGc#.....
.....#aabc#.....
....#aabbc#.....
....#a%abbc#....
...#a%aabbc#....
...#a%aabbbc#...
..#a%aaab%bc#...
..#b%aabbb%c#...
.#bb%aabbb%cc#..
.#b%aaabbbb%c#..
.#c%cbbbbcc%c#..
..############..
""",
)
d(
    "nam",
    """
.....######.....
...##bbbbbb##...
..#bbWWbbbbbb#..
.#bbbWWbbbWbbc#.
.#bbbbbbbbbbbc#.
.#bWbbbbWWbbcc#.
.#cbbbbbWWbccc#.
..#ccccccccccc#.
...###wWWx###...
.....#wWWx#.....
.....#wWWx#.....
....#wwWWxx#....
....#wWWWxx#....
.....######.....
""",
)
d(
    "cachep",
    """
.....##.........
....#OP###......
...##PPPPP#...##
..#pPPPPPPO##.#P#
.#ppPPPPPPPPO#PO#
#pw#PpPpPpPPPOO#.
#p##PPpPpPpPPOO#.
#pppPpPpPpPPO#PO#
.#WppPPPPPOO##.#P#
..#WWWWppO#...##
...###WW##......
.....#O#........
......#.........
""",
)
d(
    "quang",
    """
.....#####......
...##11222##....
..#111222223#...
.#11pP2222233#..
.#1pPPO22pP33#..
#112PO222PPO33#.
#122222222O333#.
#1222pP2222333#.
#2222PPO222333#.
.#2222O222333#..
..#333333333#...
...#########....
""",
)
d(
    "go",
    """
...#########....
..#aa#bbbbbb#...
.#aYYa#bbcbbb#..
.#aYca#bbbbbc#..
.#aYYa#cbbccc#..
..#aa#cccccc#...
.#############..
#aa#bbbbbbb#aa#.
#aYYa#bbcbb#aYY#
#aYca#bbbbb#aYc#
#aYYa#cbbcc#aYY#
.#aa#cccccc##aa#
..############..
""",
)
S["go"] = S["go"]
d(
    "go",
    """
................
..############..
.#aa#bbbbbbbbb#.
#aYYa#bbbbcbbbc#
#aYca#bbbbbbbcc#
#aYYa#cbbbbcccc#
.#aa#cccccccc#..
..############..
.#aa#bbbbbbbbb#.
#aYYa#bbcbbbbbc#
#aYca#bbbbbbbcc#
#aYYa#cbbbbcccc#
.#aa#cccccccc#..
..##########....
""",
)
d(
    "hoache",
    """
.....###........
....#www#.###...
..###wwwx#www#..
.#ww#wwx#wwwx#..
#wwww#YY#wwx#...
#wwwxYyyY#x###..
.#xx#YyyY#wwww#.
..##w#YY#wwwwx#.
..#www#w#xwwx#..
.#wwwx#ww##xx#..
.#wwx#wwwx####..
..##.#wwx#lgG#..
......###lgGD#..
........#####...
""",
)
d(
    "tra",
    """
.......##.......
......#UV#......
.....######.....
.##.#uUUUUV#.##.
#UU#uUUUUUUV#VV#
#UU#uUwwUUUV##V#
.#UUUwggwUUV##V#
..#UUwgGwUUV#V#.
...#UUwwUUVVV#..
...#UUUUUVVV#...
....#VVVVVV#....
.....######.....
""",
)
BAGS = """
....#.##.#......
...#W#WW#W#.....
...#WWWWWx#.....
....#rrrR#......
....#rrrR#......
..##WWWWWx##....
.#WWWWWWWWxx#...
.#WWWWWWWWWx#...
#WWWWWWWWWWxx#..
#WWWWWWWWWWxx#..
#WWWWWWWWWWxx#..
#WWWWWWWWWWxx#..
.#WWWWWWWWxx#...
.#xWWWWWWxxx#...
..##########....
"""
EMB = dict(
    dau=(
        """
..gG..
rrgGrr
ryrrrR
rrryrR
.rrrR.
..rR..
""",
        "r",
        "R",
    ),
    bapcai=(
        """
.ggGG.
gllgGG
glwlgG
gllggG
gggGGG
.GGGG.
""",
        "g",
        "G",
    ),
    cucai=(
        """
.g..G.
..gG..
.wwwx.
.wwxx.
..wx..
..x...
""",
        "U",
        "V",
    ),
    dualeo=(
        """
....gG
...ggG
..lgG.
.lgG..
lgG...
gG....
""",
        "G",
        "D",
    ),
    khoai=(
        """
......
.aaab.
aaabbb
abbbbc
.bbcc.
......
""",
        "P",
        "O",
    ),
    co=(
        """
g..l..
g.lg.G
.glgG.
.GlgG.
..gG..
..GG..
""",
        "Y",
        "j",
    ),
)
for n, (e, a_, b_) in EMB.items():
    q = d("h_" + n, BAGS, {"r": a_, "R": b_}).copy()
    em = spr(e, PAL)
    w = em[..., 3] > 0
    q[7:13, 3:9][w] = em[w]
    S["h_" + n] = q
d(
    "phan",
    """
....#######.....
...#qqcqqqq#....
..#qcqqgqqcq#...
.#qqqqlg#qqqq#..
.##q#lgG#q###...
#WW###G###WWx#..
#WWWWWWWWWWxx#..
#WWWWggWWWWxx#..
.#WWgllgWWxx#...
.#WWgllgWWxx#...
.#WWWggWWWxx#...
.#WWWWWWWxxx#...
.#xWWWWWxxx#....
..##########....
""",
)
d(
    "gui",
    """
..############..
.#YyYyYyYyYyYj#.
.#jqqqqqqqqqqj#.
.#Yjjjjjjjjjjj#.
r#yYjyYjyYjyYj#r
r#YjyYjyYjyYjj#r
r#jyYjyYjyYjyj#r
r.#YjyYjyYjyj#.r
r.#jyYjyYjyYj#.r
.r#yYjyYjyYjj#r.
.r.#jyYjyYjj#.r.
..r#YjyYjyYj#r..
...#jyYjyYjj#...
...#cccccccc#...
....########....
""",
    {"r": "#c0483c"},
)
d(
    "xu",
    """
...####...
.##YYYY##.
#YyyyyyYj#
#Yy####Yj#
#Yy#..#Yj#
#Yy#..#Yj#
#Yy####Yj#
#YYYYYYjj#
.##jjjj##.
...####...
""",
)
S["xu"][4:6, 4:6] = 0
S["xu"][4:6, 4:6, 3] = 0
d(
    "nang",
    """
......Y......
..Y...Y...Y..
...Y.....Y...
.....YYY.....
....YyyyY....
...YyyyyyY...
YY.YyyyyYY.YY
...YyyyyYY...
....YyYYY....
.....YYY.....
...Y.....Y...
..Y...Y...Y..
......Y......
""",
)
d(
    "mua",
    """
.....####....
...##wwww#...
..#wwwwwwn##.
.#wwwwwwwwnn#
#wwwwwwwwnnn#
#nwwwwwnnnnn#
.###########.
..U..U..U....
.U..U..U..U..
...U..U..U...
""",
    {"#": "#6f86b4"},
)
d(
    "tim",
    """
.##.##.
#rr#rr#
#rirrR#
#rrrrR#
.#rrR#.
..#R#..
...#...
""",
    {"i": "w"},
)
d(
    "timtrong",
    """
.##.##.
#xx#xx#
#xxxxx#
#xxxxx#
.#xxx#.
..#x#..
...#...
""",
    {"x": "#e6d6bc", "#": "#a08a86"},
)
d(
    "chuon",
    """
.##......##..
#uu##..##uu#.
#wwuu##uuww#.
.##wuRRuw##..
...##RR##....
.##uwrRwu##..
#uuww##wwuu#.
#wu##rR##uw#.
.##.#rR#.##..
....#rR#.....
....#rR#.....
.....##......
""",
    {"u": "#7cc4ec", "w": "#e8faff", "#": "#2f3e74"},
)
# ---------------------------------------------------------------- crops on the field (bottom sits on the tile)
d(
    "c_dau",
    """
....gg....gg....
...glggD.glgg...
..glgGgDglgGgD..
..DgGGDlgGGggD..
.gDDDDglgGDDDgg.
glgG.glgGgD.glgD
gGgDDgGwwGDDgGgD
DDDrrDwYYwDrrDDD
.DriiDDwwDriirD.
..rirrDDDDrrirR.
..rrrR.DD.RrrrR.
...rR......RrR..
""",
)
d(
    "c_dauhoa",
    """
....gg....gg....
...glggD.glgg...
..glgGgDglgGgD..
..DgwwDlgGGggD..
.gDwYYwlgGDDDgg.
glgDwwglgGgwwlgD
gGgDDgGgDDwYYwgD
DDgGDDDgGDDwwDDD
.DDgGgDDDgGgDDD.
...DDDD..DDDD...
""",
)
d(
    "c_bapcai",
    """
....GG....GG....
..DGggGDDGggGD..
.DGgGglllgGgGGD.
.GgGglllwllGgGG.
DGgGlwllllllGgGD
GgGgllllGllwgGgG
GgGlllGgllglgGgG
DGggllgllGgllgGD
.DGgGgllllggGgGD
DGgGgGGggGGgGgGD
DGGgGGgggggGGgGD
.DDGGgGGGGgGGDD.
...DDDGGGGDDD...
""",
)
d(
    "c_cucai",
    """
...gg......gg...
..glgD.gg.glgD..
..DglgDlgDglgD..
g..DglgllglgD.gg
glg.DgllglgD.glD
DglgDGlglgGDglgD
.DDglGlglGglgDD.
...DDGGlGGDDD...
....DwwwwwxD....
....#wwwWWx#....
.....######.....
""",
)
d(
    "c_khoai",
    """
....gg...gg.....
..ggllg.gllgg...
.gllgGDgllgGlgD.
.DggGDgllgGDgGD.
gglD.glwwgD.Dggg
gllggDwYYwDggllD
DggGllDwwDllgGGD
.DDgllgDDgllgDD.
..DDggGDDGggDD..
....DDDDDDDD....
""",
)
d(
    "c_dualeo",
    """
c......cc......c
cgg...gccgg...gc
glgD.glgclgDgglc
DglgDlggDgllglgD
cDggglYYlgDDggDc
cglgDDYjDDglggDc
cDglG.lgDglgGllg
glgGDDlGDDgGDglD
DggD.clGc.DDglgD
cDDlgcDDcglgDDDc
cglgDDccglgGDglc
cDglD.cc.DglDglc
c.DD..cc..DD.DDc
c......cc......c
""",
)
d(
    "c_mam",
    """
.gg..gg.
glgDglgD
DglDlgDD
.DDlgD..
...GD...
...GD...
""",
)
d(
    "c_non",
    """
...gg...gg..
..glgDDglgD.
..DglgDlgD..
gg.DglglD.gg
glgDDlgDDglD
DglgGlgGglD.
.DDgGlGGDD..
...DDGDD....
""",
)
if __name__ == "__main__":
    n = [k for k in S]
    p = Pix("#e8d2a0", w=16 * 20, h=20 * ((len(n) + 15) // 16))
    for i, k in enumerate(n):
        a = S[k]
        p.blit(a, (i % 16) * 20 + (20 - a.shape[1]) // 2, (i // 16) * 20 + (20 - a.shape[0]) // 2)
    p.out("out/t_e.png", 6)
