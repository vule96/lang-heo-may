"""Things of labour: ores and gems, what grows wild, old things, jewels, tools of better metal, signs for the kitchen."""

from nha_cua import *

ngoc("ngoc_bich", "#c8f8d0", "#48b878", "#1f7a58")
ngoc("luc_bao", "#b0fff0", "#18c8a0", "#0c7a78")
ngoc("mat_meo", "#fff0a0", "#c8a030", "#7c5c20")
ngoc("da_trang", "#ffffff", "#c8dcf8", "#8c9cd8")
ngoc("kim_cuong", "#ffffff", "#b8f0ff", "#68b8e8")
ngoc("kim_cuong_hong", "#ffffff", "#ffb8dc", "#f070a8")
VAT["mat_meo"][3:12, 7] = (*C("#fffbe0"), 255)
v_(
    "da_sao",
    """
.......##.......
......#yy#......
......#yY#......
.....#yyYY#.....
######yyYY######
#yyyyyyyYYYYYYj#
.#yyyywyYwYYYj#.
..##yyyyYYYYj#..
...#yyyyYYYjj#..
...#yyyyYYYYj#..
..#yyyYYYYYYjj#.
..#yyYYjjjYYYj#.
.#yYYjj###jjYjj#
.#YYj##...##jjj#
.###........###.
""",
)
v_(
    "huyen_thiet",
    """
.....#####......
...##11222##....
..#111222223#...
.#11vV2222233#..
.#1vVUv22vV33#..
#112Vv222VUv33#.
#122222222v333#.
#1222vV2222333#.
#2222VUv222333#.
.#2222v222333#..
..#333333333#...
...#########....
""",
    {"1": "#8c8ca8", "2": "#4c4c68", "3": "#2c2c44", "V": "#4c8cf0", "v": "#2c4cb0", "U": "#a8d8ff"},
)
v_(
    "tien_co",
    """
................
.....#####......
...##aaabb##....
..#aabqbbqbb#...
.#aabbqqqqbbb#..
.#abbbbqqbbbb#..
#aabq######bbc#.
#abbq#fdew#qbc#.
#abbq#    #qbc#.
#abbq######qbc#.
.#bbbbqqbbbbc#..
.#bbbqqqqbbcc#..
..#bbqbbqbcc#...
...##bbbccc#....
.....######.....
""".replace("fdew", "    "),
    {"a": "#d8c078", "b": "#a88c4c", "c": "#74603c", "q": "#74603c"},
)
v_(
    "manh_gom",
    """
................
.........###....
......###wwW#...
....##wwVVww#...
...#wwVVwwVw#...
..#wwVwwwwwV#...
..#wVVwVVwww#...
.#wwwwVwwVww#...
.#VwwVwwwwVW#...
#wwVVwwwVVwx#...
#WwwwwwVwwx#....
.##Wwwwwxx#.....
...##xxx##......
.....###........
""",
)
v_(
    "hoa_thach",
    """
................
....#######.....
..##22222223#...
.#222#####223#..
.#22#WWWWx#23#..
#22#WxxxWWx#33#.
#22#Wx##xWx#33#.
#22#WxWx#Wx#33#.
#222#WWx#xx#33#.
.#222####xx#33#.
.#32222#xx#333#.
..#332222##33#..
...##333333##...
.....######.....
""",
)
v_(
    "trong_dong",
    """
................
...##########...
.##aabbbbbbbc##.
#aabbyybbyybbcc#
#abbbbyYYybbbbc#
#aabbyybbyybbcc#
.##aabbbbbbbc##.
.#c##########c#.
..#abyabyabyc#..
..#abbbbbbbbc#..
...#abbbbbbc#...
..#abyabyabyc#..
.#aabbbbbbbbcc#.
.#cccccccccccc#.
..############..
""",
    {"a": "#e8b878", "b": "#b07c44", "c": "#74502c", "y": "#ffe8a8", "Y": "#fff8d8"},
)
v_(
    "bup_che",
    """
.......##.......
......#lg#......
......#lG#......
..###.#lg#.###..
.#llg##lG##lgG#.
.#lgGg#lg#lgGD#.
..#lgGglGlgGD#..
...#lgGggGgD#...
....#lgGGgD#....
.....#gGGD#.....
......#GD#......
......#cq#......
......#cq#......
.......##.......
""",
)
v_(
    "la_sen",
    """
................
.....######.....
...##llgggg##...
..#llgGggGggG#..
.#llggGgGggGGG#.
.#lgGgglgGgGgG#.
#lggGGgyyggGGGD#
#gGgggyyyygggGD#
#ggGGggyyggGGGD#
.#gGgGgggGgGGD#.
.#GggGgGgGgGDD#.
..#GGgGgGgGDD#..
...##GGGGDD##...
.....######.....
""",
)
v_(
    "nam_rom",
    """
................
....####........
..##WWxX##......
.#WWWxxXXX#.....
.#WWxxxXXh#.##..
#WWxxxXXXhh#Wx#.
#xxxxXXXhhh#xX#.
.##########xXXh#
...#WWWx#.#XXhh#
...#WWWx#..####.
...#WWWx#..#Wx#.
...#WWxx#..#Wx#.
..#WWWxxx#.#Wx#.
...######...##..
""",
)
v_(
    "sa",
    """
.#......#.......
.##....#g#...#..
..#g#..#g#..#g#.
..#gg#.#G#.#gG#.
...#gG#gG##gG#..
....#gGgGgGG#...
.....#gGgGG#....
.....#lgggG#....
.....#llggG#....
.....#WlllG#....
.....#WWllg#....
.....#WWWll#....
.....#tWWWl#....
.....#ttWWx#....
......#####.....
""",
)
v_(
    "nho_rung",
    """
........##......
.......#c#.##...
..##.##c###gG#..
.#eE#EF##gggGG#.
.#EE#FF#eE#GG#..
..##eE##EF###...
...#EF#eE#eE#...
....##eEF#EF#...
...#eE##eE##....
...#EF#eEF#.....
....##.#EF#.....
......#eE#......
......#EF#......
.......##.......
""",
)
v_(
    "linh_chi",
    """
................
.....#######....
...##iirrrrR##..
..#iirRrrRrrRR#.
.#irrRRRRRRrRRR#
.#rRRrrrrrRRRRW#
.#RRRRRRRRRWWx#.
..##WWWWWWxx##..
....###qc###....
......#cq#......
......#cq#......
.....#cqq#......
....#cqq#.......
....####........
""",
    {"i": "#ffb070", "r": "#c8482c", "R": "#7c2824"},
)
v_(
    "cu_mai",
    """
.............##.
...........##ab#
..........#aabb#
........##abbc#.
.......#aabbc#..
.....##abqbc#...
....#aabbbc#....
...#abqbbc#.....
..#aabbbc#......
.#aabbqc#.......
.#abbbc#........
#aabbc#.........
#abbc#..........
#bcc#...........
.###............
""",
    {"a": "#e8c89c", "b": "#b88c5c", "c": "#7c5838", "q": "#7c5838"},
)
v_(
    "nam_tuyet",
    """
................
.....######.....
...##wwwwwu##...
..#wwwuwwwwuu#..
.#wwuwwwwuwwuu#.
.#wwwwwuwwwwuU#.
#wuwwwwwwwuwuuU#
#wwwwuuwwwwwuUU#
.#uuuuuuuuuuUU#.
..############..
.....#wwwu#.....
.....#wwwu#.....
....#wwwwuu#....
.....######.....
""",
)
v_(
    "la_dong",
    """
.........###....
.......##lgG#...
......#lglgG#...
.....#lgglgGG#..
....#lgglggGG#..
....#lglggGGD#..
...#lglgggGGD#..
...#gllggGGD#...
..#lglgggGGD#...
..#glggGGGD#....
..#lggGGGD#.....
..#gGGGDD#......
...#GDD##.......
...#c##.........
..#c#...........
...#............
""",
)
v_(
    "san_ho",
    """
..##........##..
.#ir#......#ir#.
.#rr#.##...#rR#.
..#rr#ir#.#rR#..
...#rrrR#.#rR#..
.##.#rR#.#irR##.
#ir##rR###rRrir#
#rrr#rrR#rRR#rR#
.#rrrrrRrrR#rR#.
..##rrrRrRRrR#..
....#rrrrRRR#...
.....#rrrRR#....
......#rRR#.....
.....#rrRRR#....
.....#######....
""",
    {"i": "#ffc8c0", "r": "#ff7c84", "R": "#c84468"},
)
v_(
    "rong_bien",
    """
....#......#....
...#g#....#g#...
..#gG#.##.#gG#..
..#gGG#gG##GG#..
...#GG#gGG#GD#..
..#gGD##GG#GD#..
.#gGD#.#gG##GG#.
.#gGG#.#GGD#gG#.
..#GGD##GGD#GD#.
...#GGD#gGD#GD#.
...#gGD##GG#GD#.
..#gGD##gGD#D#..
...#GGD#GDD#D#..
....#########...
""",
    {"g": "#7ca85c", "G": "#44744c", "D": "#2c5044"},
)
v_(
    "rong_reu",
    """
................
.......##.......
..##..#gG#..##..
.#gG##gGG#.#gG#.
.#GgGGG#GG#gGD#.
..#GD##.#GGGD#..
.##GG####gGD##..
#gGgGGGGGGDDgG#.
#GDD#gGD##GGGD#.
.##.#GD#.#GD#D#.
...#gG#.#gD#.#..
..#GD#..#D#.....
...##....#......
""",
    {"g": "#8c9c5c", "G": "#5c6c44", "D": "#3c4834"},
)
v_(
    "giay_cu",
    """
................
..#######.......
.#aabbbbb#......
.#qqqqqqq#......
.#abWbbbc#......
.#abbWbbc#......
.#abWbbbc#......
.#abbWbbcc##....
.#abWbbbbbbb##..
.#abbbbbbbbbbb#.
.#aabbbqbbbbbcc#
#qqqqqqqqqqqqqq#
#333333333333#..
.###############
""",
)
v_(
    "chai_thu",
    """
..........##....
.........#ab#...
........#abc#...
.......##bc#....
......#uU##.....
.....#uuUV#.....
....#uuWUUV#....
...#uWWWxUUV#...
..#uWWWxWxUV#...
.#uWWrWWxUUV#...
.#uWWWWxUUV#....
.#uuWWxUUV#.....
.#UuuUUUV#......
..#UUUVV#.......
...#####........
""",
)
v_(
    "ruong_nho",
    """
................
....########....
..##aabbbbbb##..
.#abbbgbbbbbbc#.
#YYYYgGgYYYYYYj#
#abbbbGbbbbbbcc#
###YY######YY###
#abb##Yyyj##bcc#
#bbbb#Y##j#bbcc#
#gbbb#Y##j#bbcc#
#GgbbbYYYjbbccw#
#YGYYYYYYYYYYwuw
#ccGcccccccccGw#
.##############.
""",
    {"g": "#8cb85c", "G": "#4c7a4c", "a": "#a08c6c", "b": "#7c6450", "c": "#54403c", "w": "#e8e4d8", "u": "#b8b0a4"},
)
v_(
    "sao_mai",
    """
.......G........
......#gG.##....
.....##G##gG#...
......#a#GG#....
.....#aab#......
.....#aab#......
######aabb######
#aaaWaaaabbbbcc#
.#aWWaaabbbbcc#.
..#aaaaabbbcc#..
...#aaabbbbc#...
...#aabbbbbc#...
..#aabbb#bbbc#..
..#abbc#.#bcc#..
.#bbc##...##cc#.
.####.......###.
""",
    {"a": "#ffd8e0", "b": "#f890a8", "c": "#d0587c", "W": "#ffffff", "g": "#9cd860", "G": "#4c9a4c", "#": "#702c50"},
)
v_(
    "sua_de",
    """
......####......
......#uu#......
.....######.....
.....#wwx#......
....#wwwwx#.....
...#wwwwwwx#....
...#wgwwgwx#....
...#wggggwx#....
...#wwggwwx#....
...#wwgwwwx#....
...#wwwwwwx#....
...#wwwwwwx#....
...#xxxxxxX#....
....########....
""",
)
for n_, (a_, b_, c_) in dict(xot_trung=("#fff6b8", "#ffe07a", "#e0b048"), xot_vit=("#ffe0a0", "#ffb850", "#d8863a")).items():
    v_(
        n_,
        """
................
....########....
...#rrrrrrrR#...
...#RRRRRRRR#...
....########....
...#uwbbbbbu#...
..#uwabbbbbcu#..
..#uabbbbbbcu#..
..#uaWWWWWbcu#..
..#uaWyYYWbcu#..
..#uaWWWWWbcu#..
..#uabbbbbbcu#..
..#ubbbbbbccu#..
...#ucccccuu#...
....########....
""",
        dict(a=a_, b=b_, c=c_),
    )
v_(
    "pho_mai",
    """
................
.........####...
......###yyY#...
....##yyyYYY#...
..##yyyYYYYY#...
.#yyyYYYYYYY#...
#############...
#aYYYYjYYYYYj#..
#aYYjjjYYYYYj#..
#aYYYjYYYjYYj#..
#aYYYYYYjjjYj#..
#aYjYYYYYjYYj#..
#aYYYYYYYYYjj#..
.############...
""",
    dict(a="#fff2a8"),
)
v_(
    "pho_mai_de",
    """
................
................
....#######.....
..##wwwwwww##...
.#wwwwwwwwwwx#..
#wwwwwwwwwwwwx#.
#wwwwwwwwwwwxx#.
#xwwwwwwwwwxxX#.
#gxxwwwwwxxXXG#.
#ggxxxxxxxXXGG#.
#xgggxxxXGGGXX#.
.#xxgggGGGXXX#..
..##xxxXXXX##...
....#######.....
""",
)
v_(
    "len_cuon",
    """
................
.....######.....
...##tttTTT##...
..#ttTttTTQTT#..
.#ttTttTTQTTQT#.
.#tTttTTQTTQTT#.
#tTttTTQTTQTTQT#
#TttTTQTTQTTQTT#
#ttTTQTTQTTQTTQ#
#tTTQTTQTTQTTQQ#
.#TQTTQTTQTTQQ#.
.#QTTQTTQTTQQQ#.
..#TQTTQTTQQQ#..
...##TTQTQQ##.##
.....######.#TT#
...........#TT#.
""",
)
v_(
    "ken_tam",
    """
................
.....####.......
...##wwwy##.....
..#wwwwwyyY#....
.#wwywwyyYY#....
.#wwwyyyYYj###..
..#yyyYYYj#wwy#.
...##YYj##wwyyY#
.####.##.#wywyY#
#wwwy##..#wwyyY#
#wywyyY#.#yyYYj#
#wwyyyYY#.#YYj#.
.#yyYYYj#..###..
..##YYj#........
....###.........
""",
    dict(y="#fff6d0", Y="#ecdca4", j="#c4a878"),
)
v_(
    "lua",
    """
................
..###########...
.#iirrrrrrrrR#..
#iirYrrrYrrrrR#.
#irYyYrYyYrrrR#.
#irrYrrrYrrrRR#.
.#############..
.#iirrrrrrrrR#..
#iirrYrrrYrrrR#.
#irrYyYrYyYrrR#.
#irrrYrrrYrrRR#.
#RRRRRRRRRRRRR#.
.#############..
""",
)
for n_, c_ in dict(
    mat_cuc=("#fff8c8", "#ffe880", "#dcb850"),
    mat_hong=("#ffd0c0", "#f48870", "#c05060"),
    mat_huong_duong=("#ffe078", "#f8b030", "#c07828"),
    mat_van_tho=("#ffc888", "#f09038", "#b86030"),
    mat_thuy_tien=("#fcfcec", "#e8ecb0", "#b0b878"),
    mat_hoa_lam=("#d8e0ff", "#90a8f0", "#5868b8"),
    mat_chuong=("#ffe4d8", "#f0a0a8", "#a85a80"),
).items():
    v_(
        n_,
        """
................
....########....
...#aaaaaaab#...
...#bbbbbbbc#...
....########....
...#hhhhhhhH#...
..#hhHHHHHHHJ#..
..#hHHHHHHHHJ#..
..#hHWWWWWHHJ#..
..#hHWqYqWHHJ#..
..#hHWYqYWHHJ#..
..#hHWWWWWHHJ#..
..#HHHHHHHHJJ#..
...#JJJJJJJJ#...
....########....
""",
        dict(h=c_[0], H=c_[1], J=c_[2]),
    )
v_(
    "cam_ga",
    """
......####......
.....#abbc#.....
......#bc#......
....##abbc##....
...#aabbbbbc#...
..#aabbbbbbbc#..
..#abWWWWWWbc#..
.#aabWYWWYWbcc#.
.#abbWWYYWWbbc#.
.#abbWYWWYWbbc#.
.#abbWWWWWWbbc#.
.#abbbbbbbbbcc#.
.#bbbbbbbbbbcc#.
..#ccccccccccc#.
...###########..
""",
    dict(a="#f6dca8", b="#e0b878", c="#b08850"),
)
v_(
    "ban_chai",
    """
................
...........###..
..........#pPO#.
.........#pPPO#.
........#pPPO#..
....###pPPPO#...
...#pppPPPO#....
..#pPPPPPO##....
.#pPPPPPO#jj#...
.#PPPPPO#jYj#...
..#POOO#jYjY#...
...####jYjYj#...
....#jYjYjY#....
.....#jYjY#.....
......####......
""",
)
v_(
    "binh_sua",
    """
.....######.....
....#mmnnno#....
....########....
.....#mnno#.....
..##.#mnno#.##..
.#oo##mnno##oo#.
.#o#mmnnnnoo#o#.
..##mnnnnnno##..
...#mnnnnnno#...
...#mwwwwnno#...
...#mwuuwnno#...
...#mwwwwnno#...
...#mnnnnnoo#...
...#oooooooo#...
....########....
""",
)
v_(
    "keo_xen",
    """
..##........##..
.#mn#......#no#.
.#mnn#....#nno#.
..#mnn#..#nno#..
...#mnn##nno#...
....#mnnnno#....
.....#mnoo#.....
......#Yj#......
.....#o##o#.....
....#rr##rR#....
...#rR#..#rR#...
..#r#rR##r#rR#..
..#r#.#R#r.#R#..
..#rR##R#rR#R#..
...#RRR##RRR#...
....###..###....
""",
)
v_(
    "coi",
    """
................
.......##.......
......#rr#......
.....#r##r#.....
.....#r##r#.....
......####......
...###aabb#####.
..#aaaabbbbbbbc#
.#aabbbbb####bc#
.#abbb##b#qq#cc#
.#abb#qq#b##ccc#
.#abb#qq#bb####.
.#abbb##bbc#....
..#bbbbbbc#.....
...##cccc#......
.....####.......
""",
)
v_(
    "dia",
    """
................
................
....########....
..##aaaaaaab##..
.#aabbbbbbbbbc#.
#aabbbrrrrbbbbc#
#abbbrwwwwrbbbc#
#abbbrwYYwrbbbc#
#abbbrwwwwrbbcc#
#bbbbbrrrrbbbcc#
.#bbbbbbbbbbcc#.
..##ccccccccc#..
....########....
""",
    dict(a="#f8e0a0", b="#e4bc68", c="#b08840"),
)
v_(
    "thuoc_thu_y",
    """
......####......
......#qq#......
.....######.....
.....#GggG#.....
....#GgggDD#....
...#GggggggD#...
...#GwwwwwwD#...
...#GwqwqwwD#...
...#GwqqqwqD#...
...#GwwqqqwD#...
...#GwqqqwwD#...
...#GwwwwwwD#...
...#GgggggDD#...
...#DDDDDDDD#...
....########....
""",
    dict(q="#6b3a2c"),
)
v_(
    "thuoc_giong",
    """
......####......
......#bc#......
.....######.....
.....#uttu#.....
....#uttTTu#....
...#uttTTTTu#...
..#utTrrTrrTu#..
..#uTrrrrrrRu#..
..#uTrrrrrrRu#..
..#uTTrrrrRQu#..
..#uTTTrrRQQu#..
...#uTTTRQQu#...
....#uQQQQu#....
.....######.....
""",
)
v_(
    "trung_tam",
    """
................
..############..
.#wwwwwwwwwwwx#.
.#wqwwqwwqwwwx#.
.#wwwqwwqwwqwx#.
.#wqwwwqwwqwwx#.
.#wwqwwwwqwwwx#.
.#wqwwqwqwwqwx#.
.#wwwqwwwwqwwx#.
.#wwqwwqwqwwwx#.
.#wqwwqwwwwqwx#.
.#wwwwwwwwwwwx#.
.#xxxxxxxxxxxX#.
..############..
""",
    dict(q="#7a5a4a"),
)
v_(
    "banh_thuong",
    """
................
..##............
.#ab##..........
#aabbc#.........
#abbbc#.........
.#bbbbc#........
..#cbbbc#.......
...#cbbbc#......
....#cbbbc#.....
.....#cbbbc##...
......#cbbbbb#..
.......#cbbbbc#.
........#bbbbc#.
........#bbcc#..
.........####...
""",
    dict(a="#ffe0a8", b="#eab870", c="#b8804c"),
)
VAT["go_vot"] = VAT["go"]
v_(
    "vot",
    """
......#####.....
....##aabbb##...
...#ab#####bc#..
..#ab#wuwuw#bc#.
..#b#wuwuwuw#c#.
..#b#uwuwuwu#c#.
..#b#wuwuwuw#c#.
..#bb#wuwuw#cc#.
...#bb#####cc#..
...#ab#bbcc##...
..#ab#.####.....
.#ab#...........
#ab#............
#b#.............
.#..............
""",
)


def ts(n, plan, a, b, c, m="#fbce50", M="#d6943c", W="#fff2a8"):
    VAT[n] = spr(GEM[plan], dict(PAL, a=a, b=b, c=c, m=m, M=M, W=W))


GEM = {
    "nhan": """
......####......
.....#aabb#.....
....#awabbc#....
.....#abbc#.....
...####bc####...
..#WmmM##mmMM#..
.#Wmm######mMM#.
.#Wm#......#mM#.
#Wmm#......#mMM#
#Wmm#......#mMM#
.#Wm#......#mM#.
.#mmm######mMM#.
..#mmMmmmmMMM#..
...##MMMMMM##...
.....######.....
""",
    "vong": """
................
.....######.....
...##abmab##....
..#bc####bcm#...
.#ab#....#ab#...
.#mc#.....#bc#..
#ab#......#am#..
#bc#......#ab#..
#mb#......#bc#..
#ab#......#mb#..
.#bc#....#abc#..
.#mab####ab#....
..#bcmabcbc#....
...##mab###.....
.....###........
""",
    "co": """
.##..........##.
#Wm#........#mM#
#Wm#........#mM#
.#m#........#M#.
.#Wm#......#mM#.
..#m#......#M#..
..#Wm#....#mM#..
...#Wm####mM#...
....#mM##mM#....
.....#aabb#.....
....#awabbc#....
....#aabbcc#....
.....#abbc#.....
......#bc#......
.......##.......
""",
    "tram": """
............###.
..........##ab#.
.....##..#awbbc#
....#ab#.#abbc#.
....#bc##mMbc#..
.....#m#mM###...
......#mM#ab#...
.....#WmM#bc#...
....#WmM#.##....
...#WmM#........
..#WmM#.........
.#WmM#..........
.#mM#...........
#mM#............
#M#.............
.#..............
""",
    "tai": """
................
..###......###..
.#WmM#....#WmM#.
.#m#M#....#m#M#.
.#mM#.....#mM#..
..##.......##...
..#ab#....#ab#..
.#awbc#..#awbc#.
.#abbc#..#abbc#.
#aabbcc##aabbcc#
#aabbcc##aabbcc#
.#abbc#..#abbc#.
..#bc#....#bc#..
...##......##...
""",
    "sac": """
................
.....######.....
...##iirrYY##...
..#ir####yYj#...
.#eE#....#Yj#...
.#EF#.....#gG#..
#eE#......#lG#..
#EF#......#gG#..
#wu#......#uU#..
#uU#......#UV#..
.#wu#....#uUV#..
.#uUV####uUV#...
..#YyjuUVwu#....
...##jYuU##.....
.....####.......
""",
}
ts("vong_thach_anh", "vong", "#ffffff", "#e4d8f8", "#a898d0", "#d8ecf8")
ts("nhan_ma_nao", "nhan", "#ffd0b0", "#d86848", "#7a3040", "#d8e0ec", "#98a8c0", "#ffffff")
ts("tram_ho_phach", "tram", "#ffd8a0", "#f09a3c", "#a85c28", "#e8a878", "#a86848", "#ffd8b8")
ts("vong_hoang_ngoc", "co", "#fff4b0", "#ffc83c", "#c88424")
ts("hoa_tai_ngoc_bich", "tai", "#c8f8d0", "#48b878", "#1f7a58", "#d8e0ec", "#98a8c0", "#ffffff")
ts("tram_lam_ngoc", "tram", "#b8dcff", "#4a8cf0", "#2a4aa8", "#d8e0ec", "#98a8c0", "#ffffff")
ts("nhan_hong_ngoc", "nhan", "#ffb0b8", "#f04a68", "#a82848")
ts("vong_luc_bao", "vong", "#b0fff0", "#18c8a0", "#0c7a78")
ts("day_mat_meo", "co", "#fff0a0", "#c8a030", "#5c4020")
ts("tram_trang", "tram", "#ffffff", "#c8dcf8", "#8c9cd8", "#e4ecf8", "#a4b0d0", "#ffffff")
ts("nhan_kim_cuong", "nhan", "#ffffff", "#b8f0ff", "#68b8e8", "#e4ecf8", "#a4b0d0", "#ffffff")
ts("nhan_kim_cuong_hong", "nhan", "#ffffff", "#ffb8dc", "#f070a8")
ts("vong_ngu_sac", "sac", "#ffffff", "#ffffff", "#ffffff")
ts("vong_da_sao", "vong", "#ffffff", "#fff2a8", "#6c88e8", "#fbce50")

# the metal of a tool, tier by tier: light, middle, dark
METAL = [
    ("#ffd8a8", "#e08c4c", "#985032"),
    ("#ffffff", "#c8d8ec", "#7c90b8"),
    ("#fff8b8", "#fbce50", "#c8842c"),
    ("#a8c4f0", "#4c5c94", "#282c54"),
    ("#e08cd8", "#7c3478", "#3c1444"),
    ("#ffffff", "#b8f8f0", "#58c8d8"),
]
WOOD = {5: (("#f4bf80", "#8c7088"), ("#cd8649", "#5c4464"), ("#985532", "#3c2848")), 6: (("#f4bf80", "#fff8e8"), ("#cd8649", "#f0dcb0"), ("#985532", "#c8a468"))}
TOOLS = ("cuoc", "liem", "riu", "bua", "binh_tuoi", "can_cau")


def bac(im, tier, tool):
    """The same tool in better metal."""
    o = im.copy()
    a, b, c = METAL[tier - 1]
    old = {"binh_tuoi": ("#ffcf98", "#f0924e", "#b96036"), "can_cau": ("#ff9a80", "#f2543f", "#b43044")}.get(tool, ("#f2f8fa", "#b8cad8", "#7f94b0"))
    for u, v in zip(old, (a, b, c)):
        o[np.all(im[..., :3] == C(u), -1) & (im[..., 3] > 0), :3] = C(v)
    if tool != "binh_tuoi":
        wood = zip(("#f4bf80", "#cd8649", "#985532"), (a, b, c)) if tool == "can_cau" else WOOD.get(tier, ())
        for u, v in wood:
            o[np.all(im[..., :3] == C(u), -1) & (im[..., 3] > 0), :3] = C(v)
    return o


for t_ in TOOLS:
    for k_ in range(1, 7):
        VAT[f"{t_}.{k_}"] = bac(VAT[t_], k_, t_)

BEP = {
    "bep_dao": """
................
............##..
..........##mn#.
........##mmn#..
......##mmnn#...
....##mmnnn#....
...#mmnnno#.....
..#mmnnoo#......
..#oooo##.......
.#c###..........
#cb#############
#b#aabbbbbbbbbc#
.##abcbbbbcbbbc#
..#abbbbbbbbbbc#
..##############
""",
    "bep_noi": """
................
.......##.......
......#YY#......
...##########...
..#mmnnnnnnoo#..
.##############.
##mnnnnnnnnnoo##
#o#mnnnnnnnoo#o#
.##mnnnnnnnoo##.
..#mnnnnnnnoo#..
..#mnnnnnnooo#..
..#nnnnnnoooo#..
...##########...
""",
    "bep_chao": """
................
................
...........##...
..........#cb#..
.........#cb#...
.######.#cb#....
#444444##b#.....
#4333334##......
#433333334#.....
#433333334#.....
.#4333334#......
..#44444#.......
...#####........
""",
    "bep_lo": """
................
.##############.
#mmnnnnnnnnnnoo#
#mn##n##n##nnoo#
#mnnnnnnnnnnnoo#
#o############o#
#mn##########oo#
#mn#YrYrrYrY#oo#
#mn#rYrYrYrr#oo#
#mn##########oo#
#mnnnnnnnnnnnoo#
#ooooooooooooooo
.##############.
""",
    "bep_xay": """
.....######.....
....#rrrrRR#....
....########....
....#wuuuuU#....
....#wuuuuU#....
....#wtTTtU#....
....#wTTTTU#....
....#wTtTTU#....
.....######.....
....#mnnnoo#....
...#mnn##noo#...
...#mn#rR#oo#...
...#mnn##noo#...
...##########...
""",
}
SIGN = {n: spr(s, PAL) for n, s in BEP.items()}


def tham(a, b, c, W=64, H=40):
    """A woven rug: border, a chain of small lozenges, a big one in the middle, fringes at both ends."""
    m = np.zeros((H + 3, W, 4), np.uint8)

    def R(x, y, w, h, col):
        m[y : y + h, x : x + w] = (*C(col), 255)

    def F(x, y, w, h, col):
        R(x, y, w, 1, col), R(x, y + h - 1, w, 1, col), R(x, y, 1, h, col), R(x + w - 1, y, 1, h, col)

    go = "#ffe6a8"
    R(0, 0, W, H, c), R(1, 1, W - 2, H - 2, b), R(1, 1, W - 2, 1, a)
    F(3, 3, W - 6, H - 6, go), F(6, 6, W - 12, H - 12, c)
    for x in range(8, W - 9, 6):
        R(x, 4, 2, 1, a), R(x, H - 5, 2, 1, a)
    for y in range(9, H - 9, 6):
        R(4, y, 1, 2, a), R(W - 5, y, 1, 2, a)
    for q, k in ((12, c), (10, go), (8, a), (5, b), (2, go)):
        for j in range(-q, q + 1):
            w = int((q - abs(j)) * 1.7)
            if w > 0:
                R(W // 2 - w, H // 2 + j, 2 * w, 1, k)
    for x, y in ((11, 11), (W - 14, 11), (11, H - 14), (W - 14, H - 14)):
        R(x, y + 1, 3, 1, go), R(x + 1, y, 1, 3, go)
    r = np.random.default_rng(7)
    for _ in range(90):  # the weave
        x, y = int(r.integers(2, W - 4)), int(r.integers(2, H - 2))
        m[y, x : x + 2, :3] = m[y, x : x + 2, :3] * 0.93
    m[H : H + 2, 1 : W - 1 : 2] = (*C("#fff0d0"), 255)
    return m


THAM = {
    "tham_do": tham("#f4a498", "#e4746c", "#a84450"),
    "tham_xanh": tham("#9cc8f0", "#68a0dc", "#3c64a8"),
    "tham_luc": tham("#a8dca0", "#74bc78", "#3c8458"),
    "tham_vang": tham("#ffe8a0", "#f0c058", "#b8843c"),
}


# ------------------------------------------------------------------ a building site
def dong_go():
    """Logs and planks piled up for the carpenters."""
    b = Be(44, 26)
    for j, n in enumerate((4, 3, 2)):
        for i in range(n):
            x, y = 1 + i * 8 + j * 4, 17 - j * 6
            b.B(x, y, 9, 8, "#e2a868", "#5a352c")
            b.R(x + 1, y + 1, 7, 1, "#f4cc98")
            b.R(x + 3, y + 3, 3, 2, "#a8683e")
    for i in range(4):
        b.B(31 - i % 2, 21 - i * 3, 13, 4, ("#d9985e", "#eebc80")[i % 2], "#5a352c")
    return b.a


def ngua_go():
    """A sawhorse with a plank half sawn through."""
    b = Be(32, 22)
    for x in (4, 24):
        b.R(x, 8, 2, 13, "#5a352c")
        b.R(x + 1, 9, 1, 11, "#c98348")
        b.R(x + 3, 10, 2, 11, "#5a352c")
    b.B(0, 4, 32, 5, "#eebc80", "#5a352c")
    b.R(1, 5, 30, 1, "#fbdcae")
    b.R(18, 3, 1, 5, "#5a352c")
    for i in range(6):
        b.R(17 + i * 2, 1 - i % 2 + 1, 2, 2, "#c8c8dc")
    b.B(26, 0, 5, 4, "#c8463c", "#5a352c")
    b.R(12, 20, 12, 1, "#f4e0b0")
    b.R(15, 19, 6, 1, "#f4e0b0")
    return b.a


def gian_giao():
    """Bamboo scaffolding to lean against a wall."""
    b = Be(60, 74)
    for y in (18, 42):
        b.B(0, y, 60, 5, "#d9985e", "#5a352c")
        b.R(1, y + 1, 58, 1, "#f4cc98")
    for x in (4, 27, 51):
        b.B(x, 0, 5, 73, "#d8c060", "#6b5424")
        b.R(x + 1, 1, 1, 71, "#f8ecac")
        for y in range(9, 70, 13):
            b.R(x, y, 5, 1, "#8a7030")
        for y in (18, 42):
            b.R(x - 1, y - 1, 7, 2, "#f4e6c0")
    for i in range(20):
        b.R(9 + i, 66 - i, 2, 2, "#a8904c")
        b.R(50 - i, 66 - i, 2, 2, "#a8904c")
    return b.a


def nen_mong(w=96, h=60):
    """Ground staked out with string, bricks waiting."""
    b = Be(w, h)
    yy, xx = np.mgrid[0:h, 0:w]
    m = (yy > 8) & (yy < h - 3) & (xx > 3) & (xx < w - 4)
    b.put(m, "#d8b488")
    r = rng(3)
    for _ in range(w * h // 40):
        x, y = int(r.integers(5, w - 8)), int(r.integers(10, h - 5))
        b.R(x, y, int(r.integers(1, 4)), 1, ("#c09868", "#e8ccA0", "#a88054")[int(r.integers(3))])
    b.put(nb(m) & ~m, "#a88054")
    for y in (9, h - 6):
        b.R(4, y, w - 8, 1, "#fff6de")
    for x in (4, w - 5):
        b.R(x, 9, 1, h - 14, "#fff6de")
    for x in (2, w // 2 - 1, w - 6):
        for y in (2, h - 13):
            b.B(x, y, 4, 11, "#c98348", "#5a352c")
            b.R(x + 1, y + 1, 2, 2, "#ee4e40")
    for j in range(3):
        for i in range(5 - j):
            b.B(w // 2 - 20 + i * 8 + j * 4, h - 16 - j * 5, 9, 6, "#d07858", "#7a3c38")
    return b.a


def cau_ca(w=32, h=66):
    """A jetty of planks, seen from above, reaching up into the pond."""
    b = Be(w, h)
    b.R(1, 4, w - 2, h - 4, "#5a352c")
    for y in range(5, h - 6, 6):
        c = ("#d9985e", "#c98348", "#e0a868")[y // 6 % 3]
        b.R(2, y, w - 4, 5, c)
        b.R(2, y, w - 4, 1, "#f4cc98")
        b.R(2, y + 4, w - 4, 1, "#a8683e")
        for x in (5, w - 7):
            b.R(x, y + 2, 1, 1, "#5a352c")
        b.R(9 + y * 5 % 11, y + 2, 4, 1, "#a8683e")
    for y in (0, 28, h - 14):
        for x in (0, w - 5):
            b.B(x, y, 5, 9, "#a8683e", "#5a352c")
            b.R(x + 1, y + 1, 3, 2, "#eebc80")
    return b.a


def chuong_treo():
    """A bronze bell on a post, to call the animals."""
    return spr(
        """
.##############.
#abbbbbbbbbbbbc#
.#############c#
......#n#....#b#
.....#YYj#...#b#
....#yYYYj#..#b#
....#yYYYj#..#b#
....#yYYYj#..#b#
...#yYYYYYj#.#b#
...#########.#b#
.....#rR#....#b#
......#r#....#b#
......#r#....#b#
......#r#....#b#
......#R#....#b#
.......#.....#b#
.............#b#
.............#b#
.............#b#
............#bbc
............####
""",
        PAL,
    )


def chuong_cho():
    """The dog's house."""
    b = Be(30, 26)
    b.B(3, 10, 24, 15, "#cd8649", "#40283c")
    for x in (8, 13, 18, 23):
        b.R(x, 11, 1, 13, "#985532")
    b.B(9, 13, 12, 12, "#3a2234", "#40283c")
    for i in range(10):  # red roof
        w = 8 + i * 2 + 2
        b.R(15 - w // 2 - 1, 1 + i, w + 2, 1, "#40283c")
        b.R(15 - w // 2, 1 + i, w, 1, "#f2543f" if i % 3 else "#ff9a80")
    b.R(2, 11, 26, 1, "#40283c")
    b.B(12, 6, 6, 4, "#f8ecd2", "#40283c")
    return b.a


def cay_trau():
    """A wooden plough, handle to the right."""
    return spr(
        """
.............##.
............#bb#
...........#bb#.
..........#bb#..
.........#bb#...
########.#bb#...
#aabbbbc##bb#...
.######bbbbb#...
......#cbbb#....
.....#nn#bb#....
....#mnn#.##....
...#mnn#........
...#nn#.........
...###..........
""",
        PAL,
    )


def banh(r, dam):
    """A cart wheel of radius r seen from the side; dam turns the spokes."""
    n = 2 * r + 1
    y, x = np.mgrid[0:n, 0:n] - r
    d = np.hypot(x, y)
    o = np.zeros((n, n, 4), np.uint8)
    o[d <= r + 0.3] = (*C("#40283c"), 255)
    o[d <= r - 0.7] = (*C("#cd8649"), 255)
    o[(d <= r - 0.7) & (y + x < 0)] = (*C("#eeb478"), 255)
    o[d <= r - 2.4] = (*C("#40283c"), 255)
    o[d <= r - 3.2] = 0
    for k in range(4):
        t = (k + dam) * np.pi / 4
        o[(abs(x * np.sin(t) - y * np.cos(t)) < 0.75) & (d < r - 2)] = (*C("#985532"), 255)
    o[d <= 2.2] = (*C("#40283c"), 255)
    o[d <= 1.1] = (*C("#eeb478"), 255)
    return o


def dan(b, q, x, y):
    z = q[..., 3] > 0
    b.a[y : y + q.shape[0], x : x + q.shape[1]][z] = q[z]


def xe_trau(huong, k=0):
    """The buffalo's cart: two wheels, high sides, shafts towards the animal. huong: trai (from the side), len (from behind), xuong (from ahead)."""
    D, W, H, S_ = "#40283c", "#cd8649", "#eeb478", "#985532"
    if huong == "trai":
        b = Be(46, 27)
        b.R(0, 13, 20, 1, D), b.R(0, 14, 20, 2, W), b.R(0, 14, 20, 1, H), b.R(0, 16, 20, 1, D)  # shaft
        b.B(15, 6, 30, 11, W, D)
        for y in (7, 10, 13):
            b.R(16, y, 28, 1, H)
            b.R(16, y + 2, 28, 1, S_)
        for x in (17, 25, 33, 41):
            b.R(x, 3, 3, 13, D)
            b.R(x + 1, 4, 1, 12, H)
        b.R(16, 3, 28, 1, D), b.R(16, 4, 28, 1, W)
        dan(b, banh(9, k * 0.5), 21, 8)
        return b.a
    b = Be(34, 28)
    for x in (2, 27):  # wheels edge on
        b.B(x, 8, 5, 19, S_, D)
        b.R(x + 1, 9, 1, 17, H)
        for y in range(10 + k * 2, 26, 4):
            b.R(x + 1, y, 3, 1, D)
    b.B(6, 5, 22, 16, W, D)
    for y in (6, 10, 14, 18):
        b.R(7, y, 20, 1, H)
        b.R(7, y + 2, 20, 1, S_)
    for x in (6, 26):
        b.B(x - 1, 2, 4, 20, W, D)
        b.R(x, 3, 1, 18, H)
    b.R(4, 21, 26, 1, D), b.R(4, 22, 26, 2, S_), b.R(4, 24, 26, 1, D)
    if huong == "xuong":
        for x in (10, 21):
            b.B(x, 19, 3, 9, W, D)
    return b.a


def cay_doc(xuong):
    """The plough along its furrow: seen from behind, or coming on."""
    q = spr(
        """
...##...
..#ab#..
..#ab#..
..#ab#..
..#ab#..
..#ab#..
.#abbc#.
.#abbc#.
..#mn#..
.#mnnn#.
.#mnnn#.
..#nn#..
.##ab##.
#ab##bc#
#b#..#b#
##....##
""",
        PAL,
    )
    return q[::-1].copy() if xuong else q


def trung(a, b, c):
    return spr(
        """
..##..
.#aa#.
#aabb#
#abbb#
#abbc#
.#cc#.
..##..
""",
        {"#": "#40283c", "a": a, "b": b, "c": c},
    )


NONG = """
....############....
..##yYyYyYyYyYyY##..
.#yY____________Yy#.
#yY______________Yj#
#Yy______________yj#
#yY______________Yj#
.#yY____________Yj#.
..##jjjjjjjjjjjj##..
....############....
"""


def nong(ke):
    """A round silkworm tray; ke = what lies in it, row by row."""
    o, k = [], 0
    for r in NONG.strip("\n").split("\n"):
        q = ""
        for x, c in enumerate(r):
            q += ke(x, k) if c == "_" else c
        o.append(q)
        k += 1
    return spr("\n".join(o), PAL)


def vien_bi(ds):
    """A disc of split bamboo in flight."""
    return spr(ds, PAL)


# What stands in the barns and at home and changes its look: goes to p/.
CHUONG = {
    "trung": trung("#fffdf2", "#fbe8cf", "#e2b890"),
    "trung_vit": trung("#ffffff", "#dcf0f8", "#a8c8dc"),
    "nong_tam": nong(lambda x, y: "Yyjy"[(x + y * 2) % 4]),
    "nong_tam1": nong(lambda x, y: "q" if (x * 3 + y * 5) % 7 < 2 else "W"),
    "nong_tam2": nong(lambda x, y: "w" if (x + y * 3) % 7 < 3 else "gG"[(x * y) % 2]),
    "nong_tam3": nong(lambda x, y: ["Y", "w", "W", "y", "j"][(x + (y % 2) * 2) % 5]),
    "dia_bay": vien_bi("..#####..\n.#yYYYy#.\n#YyrRryY#\n.#jjjjj#.\n..#####.."),
}
XE = {f"xe_trau.{h}{k}": xe_trau(h, k) for h in ("trai", "len", "xuong") for k in (0, 1)}
CAY = {"cay_trau.trai": cay_trau(), "cay_trau.len": cay_doc(False), "cay_trau.xuong": cay_doc(True)}

CONG = {**XE, **CAY, "chuong_treo": chuong_treo(), "chuong_cho": chuong_cho(), "cay_trau": cay_trau(), "cau_ca": cau_ca(), "dong_go": dong_go(), "ngua_go": ngua_go(), "gian_giao": gian_giao(), "nen_mong": nen_mong()}


# ---- keepsakes of the fourth stage: the betel tray, a parcel, and what the six girls give away once
v_(
    "coi_trau",
    """
................
.......##.......
.....##GG##.....
...##gGGgGG##...
..#gGgG#GgGgG#..
.#GgG#oYo#GgGG#.
.#gGG#YoY#GGgG#.
#rrrrrrrrrrrrrr#
#RrrrYrrrrYrrrR#
.#RRrrrYYrrrRR#.
..############..
...#RrrrrrrR#...
..#RrrrrrrrrR#..
..############..
""",
    {"G": "#3f9a48", "g": "#7ed060", "o": "#ffe8b0", "Y": "#ffc040", "r": "#e8483c", "R": "#a82c34"},
)
v_(
    "goi_do",
    """
................
......#..#......
.....#a##a#.....
.....#a##a#.....
..####b##b####..
.#cccc#bb#cccd#.
.#cccccbbccccd#.
.#cccccbbccccd#.
.#bbbbbbbbbbbb#.
.#cccccbbccccd#.
.#cccccbbccccd#.
.#cccccbbccccd#.
.#ddddddddddde#.
..############..
""",
    {"a": "#f0785c", "b": "#d8483c", "c": "#e0b078", "d": "#c08a52", "e": "#9c6a3c"},
)
v_(
    "hop_go_sua",
    """
................
................
..############..
.#aaaaaaaaaaab#.
.#abbbbbbbbbbc#.
.##############.
.#a#a#a#a#a#ac#.
.#b#b#b#b#b#bc#.
.##############.
.#a#a#gGa#a#ac#.
.#b#b#Ggb#b#bc#.
.##############.
.#bbbbbbbbbbbc#.
..############..
""",
    {"a": "#f0b070", "b": "#c8743c", "c": "#8a4a28", "g": "#7ed060", "G": "#3f9a48"},
)
v_(
    "dao_hai_thep",
    """
..............#.
.............#s#
............#sS#
...........#sSa#
..........#sSa#.
.........#sSa#..
........#sSa#...
.......#sSa#....
......#sSa#.....
.....#sSa#......
..##.#Sa#.......
..#Y##a#........
...#YY#.........
..#bb#Y#........
.#bb#.##........
.###............
""",
    {"s": "#f4f8ff", "S": "#b8c4d8", "a": "#7c88a8", "Y": "#ffc040", "b": "#a8583c"},
)
v_(
    "sach_thu",
    """
................
...##########...
..#aaaaaaaaab#..
..#aYYYYYYYab#..
..#aYaaaaaYab#..
..#aYaWWaaYab#..
..#aYaWaaaYab#..
..#aYaaaaaYab#..
..#aYYYYYYYab#..
..#aaaaaaaaab#..
..#wwwwwwwwwb#..
..#wwwwwwwwwb#..
..#bbbbbbbbbb#..
...##########...
""",
    {"a": "#7c68c8", "b": "#4c3c90", "Y": "#ffd25c", "W": "#ffffff", "w": "#f4ecd8"},
)
v_(
    "khan_cham",
    """
................
....########....
..##aaaaaaaa##..
.#aabbbbbbbbaa#.
.#ab########ba#.
.#ab#......#ba#.
.#aab#....#baa#.
..#aab####baa#..
...#aabbbbaa#...
....#ccccaa#....
....#aab#aab#...
...#aab#.#aab#..
...#wab#.#awb#..
...#w#w#.#w#w#..
....#.#...#.#...
""",
    {"a": "#3c5cb0", "b": "#26387c", "c": "#5c84dc", "w": "#e8f0ff"},
)
v_(
    "tranh_hoa",
    """
................
.##############.
.#YyyyyyyyyyyY#.
.#yssssssssssy#.
.#ysss####sssy#.
.#yss#hhhh#ssy#.
.#yss#hff##ssy#.
.#yss#f#f#sssy#.
.#ysss#ff#sssy#.
.#yss#pppp#ssy#.
.#yg#pppppp#gy#.
.#ygggggggggGy#.
.#YyyyyyyyyyyY#.
.##############.
""",
    {"Y": "#ffd25c", "y": "#d89a3c", "s": "#a8e0f8", "h": "#5a3a2c", "f": "#ffdcb8", "p": "#5c8cd8", "g": "#8fd860", "G": "#58b04c"},
)
