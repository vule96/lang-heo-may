"""Fish and insects: icons 16x16 from a few body plans, and the tiny insects that move about in the open."""

from vat import *

# a light, b middle, c dark, w belly, f fin, e eye
BODY = {
    "day": """
......####......
....##ffff#.....
..##aaaaaa##..#.
.#aaabbbbbbb##f#
#aeabbbbbbbbbff#
#aaabbbbbbbbbff#
#wwbbbbbbbbcc#f#
.#wwwwbbbccc#.#.
..##wwwwcc##....
....##ff##......
......##........
""",
    "thon": """
.........##.....
....####f#....#.
..##aaaaa###.#f#
.#aeabbbbbb##ff#
#aaabbbbbbbbbf#.
.#wwwwbbbbcc#ff#
..##wwwwcc##.#f#
....####f#....#.
.........#......
""",
    "dai": """
....#########...
..##aafffffff#..
.#aeabbbbbbbb###
#aaabbbbbbbbbbf#
.#wwwbbbbbbcc#f#
..##wwwwwccc####
....###f##f#....
.......#..#.....
""",
    "rau": """
....#########...
..##aafffffff#..
.#aeabbbbbbbb###
#aaabbbbbbbbbbf#
##wwwbbbbbbcc#f#
#.##wwwwccc#####
#.#.##f##f#.....
.#..#..#..#.....
....#...........
""",
    "luon": """
..####..........
.#aea##.........
#aaabb#.....##..
.##bbbb#...#bb#.
...#bbbb###abbb#
....#cbbbbbbbc#.
.....##cccccc#..
.......#####....
""",
    "ngu": """
.......##.....#.
....###f###..#f#
..##aaaaaaa##ff#
.#aeabbbbbbbbf#.
#aaabbbbbbbbbf#.
.#wwwwwbbbbccf#.
..##wwwwwcc##ff#
....###f###..#f#
.......##.....#.
""",
    "kiem": """
...........##...
......####ff#.#.
....##aaaaa###f#
####aeabbbbbbff#
#aaaabbbbbbbbf#.
####wwwbbbbccff#
....##wwwcc##.f#
......##f##...#.
........##......
""",
    "duoi": """
.......##.......
.....##aa##.....
...##aeaaea##...
..#aabbbbbbaa#..
.#abbbbbbbbbba#.
#abbbbbbbbbbbbc#
.##bbbbbbbbcc##.
...##bbbbcc##...
.....##cc##.....
.......#c#......
........#c#.....
.........##.....
""",
    "noc": """
....#.####.#....
...##aaaaaa##...
.#.#abbbbbba#.#.
..#aebbbbbbbb##.
.#aabbbbbbbbb#f#
##wabbbbbbbbbff#
.#wwwbbbbbbcc#f#
..#wwwwwbbcc##..
.#.#wwwwwcc#.#..
...########.....
....#....#......
""",
    "tom": """
..#...#.........
...#...#..###...
....####aaabb#..
.###aaaabbcbbb#.
#e#aabbbbbbcbbb#
.#aabbbcbb#bcbb#
..###bbb##.#bbb#
.#c#c#c#...#bcb#
.#.#.#....#bbb#.
.........#fbb#..
........#fff#...
........####....
""",
    "hum": """
.##..........##.
#aa#........#aa#
#a#a#......#a#a#
#aa##.#..#.##aa#
.#aa#.#..#.#aa#.
..#a##aaaa##a#..
...##aeaaea##...
....#abbbbc#....
..#.#cccccc#.#..
.#.##abbbbc##.#.
....#cccccc#....
..#.#abbbbc#.#..
.#...#cccc#...#.
....#ffffff#....
....########....
""",
    "cua": """
.###........###.
#aa#........#aa#
#a##.#....#.##a#
.#aa##e##e##aa#.
..##aaaaaaaa##..
.#aaabbbbbbbbb#.
#.#abbbbbbbbb#.#
.##bbbbbbbbcc##.
#..#bbbbbbcc#..#
.##.########.##.
#..#........#..#
""",
    "muc": """
......##........
.....#aa#.......
....#aabb#......
...#faabbf#.....
..#ffaabbff#....
...###aabb##....
.....#aabb#.....
.....#aabc#.....
.....#wwbc#.....
....#ewwwwe#....
.....######.....
....#b#bb#b#....
....#b#bc#b#....
...#b#.#b#.#b#..
...##..##...##..
""",
    "bach": """
.....#####......
...##aaaaa##....
..#aaabbbbbb#...
..#aabbbbbbb#...
.#aabbbbbbbbc#..
.#abwwbbwwbbc#..
.#abwebbwebbc#..
..#bbbbbbbbc#...
..#bbbccbbbc#...
.#bb#bb#bb#cb#..
#bb#.#b##b#.#b#.
#b#.#bb#.#bb##b#
.#..#b#...#b#.#.
.....#.....#....
""",
    "ech": """
..##......##....
.#we#....#we#...
.#aa######aa#...
#aaabbbbbbaaa#..
#abbbbbbbbbbb#..
#a##########b#..
.#wwwwwwwwwwc#..
..#wwwwwwwwc#...
.##bwwwwwwbb##..
#bb#b####b#bb#..
#bbb#....#bbb#..
.####....####...
""",
    "sua": """
.....######.....
...##aaaaaa##...
..#aaabbbbbbb#..
.#aabbbbbbbbbb#.
.#abbwbbbbwbbc#.
#abbbbbbbbbbbbc#
#bcbbcbbcbbcbbc#
.##c##c##c##c##.
...b..b..b..b...
..b..b...b...b..
..b...b..b..b...
...b..b...b.b...
...b...b..b..b..
""",
}


def con(n, plan, a, b, c, w="#fff4e0", f=None, hoa=""):
    """One creature. hoa: soc = stripes, cham = spots, lung = dark back, vay = shining scales."""
    im = spr(BODY[plan], dict(PAL, a=a, b=b, c=c, w=w, f=f or c, e="#40283c"))
    k = np.all(im[..., :3] == C(b), -1) & (im[..., 3] > 0)
    yy, xx = np.mgrid[0 : im.shape[0], 0 : im.shape[1]]
    m = {
        "soc": k & (xx % 3 == 0),
        "cham": k & ((xx * 2 + yy * 3) % 7 == 0),
        "lung": k & (yy < im.shape[0] * 0.42),
        "vay": k & ((xx + yy % 2) % 2 == 0) & (yy % 2 == 0),
    }.get(hoa)
    if m is not None:
        im[m, :3] = C(a if hoa == "vay" else c)
    VAT[n] = im


con("ca_diec", "day", "#f4f0d8", "#c8c4a0", "#8c8868", f="#a89868", hoa="vay")
con("ca_ro_dong", "day", "#b4c090", "#7c8c58", "#4c5c38", "#f0e8c0", hoa="soc")
con("ca_loc", "dai", "#9a94a8", "#5c5870", "#38344c", "#e8dcc8", hoa="cham")
con("ca_tre", "rau", "#a89880", "#6c5c4c", "#443a34", "#f0dcc0")
con("ca_bong", "dai", "#ecd8a8", "#c8a468", "#8c6c40", hoa="cham")
con("ca_chach", "luon", "#f0d898", "#d0a85c", "#9c7438")
con("luon", "luon", "#a88c64", "#745840", "#4c3830")
con("ca_linh", "thon", "#ffffff", "#d8e4ec", "#98a8b8", "#ffffff", "#c8d0a8")
con("ca_lang", "rau", "#d8d8e4", "#98a0b8", "#5c6480", "#ffffff", hoa="lung")
con("tom_cang", "tom", "#a8e0f0", "#5ca8d8", "#3468a8", f="#4c88c8")
con("ca_me", "day", "#ffffff", "#ccd8e4", "#8c9cb4", "#ffffff")
con("ca_tram", "ngu", "#c4d4a0", "#8ca468", "#586c40", "#f8f0d0", hoa="vay")
con("ca_ro_phi", "day", "#c8c8d8", "#8c8ca8", "#58587c", "#f0e4e4", hoa="soc")
con("ca_vang", "day", "#ffe08c", "#ff9c3c", "#d8602c", "#fff0c0", "#ffc05c")
con("ca_chim_trang", "day", "#ffffff", "#dce0ec", "#a4a8c0", "#ffd0c0", "#e08c80")
con("ech", "ech", "#c0ec7c", "#74c04c", "#3c8444", "#fff4cc", hoa="cham")
con("ca_tam", "kiem", "#b0b8c8", "#6c788c", "#404c60", "#f0ece0", hoa="cham")
con("ca_hoi_ho", "ngu", "#ffc8a8", "#f08c70", "#b45454", "#fff0e4", hoa="cham")
con("ca_nien", "thon", "#e4f4c8", "#a0c890", "#5c8c64", f="#f0a048")
con("ca_bong_suoi", "ngu", "#ffe4a0", "#d8b05c", "#98743c", f="#f08c4c", hoa="vay")
con("ca_chinh", "luon", "#9cb48c", "#5c7c5c", "#38543c", hoa="cham")
con("ca_hoi_van", "ngu", "#c8e4d8", "#8cb8b4", "#4c7c84", "#ffd4cc", hoa="cham")
con("cua_da", "cua", "#c8a888", "#8c6c5c", "#5c443c")
con("ca_com", "thon", "#ffffff", "#c4e0f4", "#7ca8d4", "#ffffff", "#a4c8e4")
con("ca_nuc", "thon", "#a4d4e4", "#5c9cc0", "#346890", hoa="lung")
con("ca_trich", "thon", "#e4f0ff", "#8cb4e8", "#4c70b8", "#ffffff", hoa="lung")
con("ca_bac_ma", "ngu", "#c8ecd8", "#6cb8a4", "#347c78", "#ffffff", hoa="soc")
con("ca_doi", "dai", "#dce4ec", "#a0b0c4", "#64748c", "#ffffff")
con("ca_chim_bien", "day", "#ffffff", "#d0dcec", "#94a4c4", "#ffffff", "#f4cc4c")
con("ca_hong", "day", "#ffb0a0", "#f0605c", "#b03450", "#ffe4dc")
con("ca_mu", "day", "#e0a888", "#a85c4c", "#743440", "#ffdcc0", hoa="cham")
con("ca_thu", "ngu", "#c0d8f4", "#6c94c8", "#3c5c94", "#ffffff", hoa="soc")
con("ca_ngu", "ngu", "#8cb0ec", "#3c64b4", "#24407c", "#f4f8ff", "#fbce50")
con("ca_duoi", "duoi", "#d8c4a0", "#a08464", "#6c5444", hoa="cham")
con("ca_noc", "noc", "#ffe88c", "#e8b83c", "#a87c2c", "#ffffff", hoa="cham")
con("ca_kiem", "kiem", "#a0c0f0", "#4c70c0", "#2c4484", "#f0f8ff", "#6c50b4")
con("muc_ong", "muc", "#ffe4e4", "#f4a8b0", "#c86c84", "#ffffff", "#f8c4c8")
con("bach_tuoc", "bach", "#ffa898", "#e0584c", "#a03048", "#ffffff")
con("ghe_xanh", "cua", "#a8d8f8", "#4c94d8", "#2c5ca4", hoa="cham")
con("tom_hum", "hum", "#ff9c80", "#e0443c", "#982c40", f="#c03840")
con("sua", "sua", "#f4f0ff", "#c8bcf4", "#9484d4", "#ffffff")
con("cu_chep_vang", "day", "#fffce0", "#ffd84c", "#e09428", "#ffffff", "#ff9c3c", "vay")
con("lao_tre", "rau", "#e8ecf4", "#a4acc0", "#646c88", "#ffffff", "#c8d0e4", "lung")
con("ba_tram_den", "ngu", "#747098", "#3c3860", "#201c3c", "#a8a0c8", "#584c88", "vay")
con("chinh_ngoc", "luon", "#d0fff0", "#54dcb4", "#1c9484", "#ffffff")
con("ngu_vay_sao", "ngu", "#b8c0ff", "#4448b8", "#242468", "#fff8d0", "#ffe46c", "cham")
con("duoi_trang", "duoi", "#ffffff", "#c4ccff", "#8488dc", "#ffffff", hoa="cham")
for n in ("cu_chep_vang", "lao_tre", "ba_tram_den", "chinh_ngoc", "ngu_vay_sao", "duoi_trang"):  # a glint on the old ones
    a = VAT[n]
    a = np.pad(a, ((0, 16 - a.shape[0]), (0, 0), (0, 0)))
    for x, y in ((13, 11), (12, 12), (13, 12), (14, 12), (13, 13), (2, 13)):
        a[y, x] = (*C("#fff2a8"), 255)
    VAT[n] = a

BUG = {
    "buom": """
.##..........##.
#aa##.#..#.##aa#
#abba#.##.#abba#
#abbbb#..#bbbba#
.#bbcb####bcbb#.
..#bbc#qq#cbb#..
...####qq####...
..#ab#.qq.#ba#..
.#abb#.qq.#bba#.
.#bcb#.##.#bcb#.
..###......###..
""",
    "chuon": """
.......##.......
......#ee#......
.####.#ab#.####.
#uuuu##ab##uuuu#
.#uuuu#ab#uuuu#.
..#uuu#ab#uuu#..
.#uuu##ab##uuu#.
..###.#cb#.###..
......#bc#......
......#cb#......
......#bc#......
......#cb#......
.......##.......
""",
    "rua": """
......####......
.....#qqqq#.....
...###qwwq###...
..#aaa####bbb#..
.#aaab#cc#bbbc#.
.#aaebb##bbebc#.
.#abbbb##bbbbc#.
.#abebb##bbebc#.
.#abbbb##bbbbc#.
..#bbeb##bebc#..
...#bbb##bbc#...
....########....
""",
    "sung": """
.......##.......
......#bb#......
.......#b#......
...#...#b#..#...
..#....#bb#..#..
..##.##bbbb###..
....#abbbbbc#...
.####aabbbcc####
....########....
..#.#ab##bc#.#..
.#.#aabb#bbcc#.#
...#aabb#bbcc#..
.#.#abbb#bbbc#.#
#...#abb#bbc#..#
.....#######....
""",
    "ong": """
....##..##......
...#uu##uu#.....
..#uuuuuuuu#....
...#uuu#uu#.....
..##########....
.#cbaa#aa#aa#...
#ecbaa#aa#aab##.
.#cbbb#bb#bb#..#
..##########....
..#..#..#.......
""",
    "de": """
#..#............
.#..#......##...
..#..#....#bc#..
...#..#..#bc#c#.
..#####.#ab#.#c#
.#eabbb##b#..#c#
.#abbbbbbb###.##
..#cccccccccc#..
.#.#.##.##.##...
#.#.#..#...#....
""",
    "ngua": """
..##............
.#ab#...........
#aebb##.........
.####bb#..###...
..#b#.#b##aab#..
.#b#.#abbbbbbb#.
.#bb##abbbbbbbb#
..##..#ccccccc#.
......#b#.#b#...
.....#b#...#b#..
.....##.....##..
""",
    "que": """
.............##.
...........##bb#
.....#...##bbe#.
....#..##abb##..
....###abb##.#..
..##.#bb##....#.
.#.#abb#.#......
..#abb#...#.....
.#abb##....#....
#abb#..#........
#bb#....#.......
.##......#......
""",
    "oc": """
.......####.....
......#abbb#....
.#.#.#ab##bb#...
.#.#.#b#ab#bc#..
..##.#b#bb#bc#..
.#ww##bb##bcc#..
.#wsw#bbbbcc##..
..#sssscccc#ss#.
..#sssssssssss#.
...############.
""",
    "ve": """
.....######.....
...##abbbbb##...
..#eeabbbbbee#..
..#bbbbbbbbbb#..
..#cbbbccbbbc#..
..#ucbbccbbcu#..
.#uuucbccbcuuu#.
.#uuuuccccuuuu#.
.#uuuuuccuuuuu#.
.#uuuu#cc#uuuu#.
..#uuu#cc#uuu#..
..#uu#.##.#uu#..
...##......##...
""",
    "nhen": """
.#..#......#..#.
#..#........#..#
#.#..######..#.#
.##.#aabbbb#.##.
..##aabbbbbb##..
.#.#abbbbbbc#.#.
#.##bbwbbwbc##.#
#.#.#bbbbbc#.#.#
.#.#.######.#.#.
..#..#....#..#..
""",
    "cuong": """
..##........##..
.#bb#..##..#bb#.
.#b#..#ab#..#b#.
..#b##abbb##b#..
...##eabbbe##...
....#aabbcc#....
..###aab#bcc###.
.#..#aab#bcc#..#
....#ab#b#bc#...
.###.#abbbc#.###
#.....#abc#....#
.......##.......
""",
    "dom": """
.....#....#.....
......#..#......
.....######.....
....#crrrrc#....
...#ccc##ccc#...
..#cbbc##cbbc#..
..#abbc##cbbc#..
..#abbc##cbbc#..
...#cbc##cbc#...
...#YYYYYYYY#...
....#yyyyyy#....
.....#ywwy#.....
......####......
""",
    "hung": """
.........####...
.......##aabb#..
......#aabbbbc#.
..###.#abbbbbc#.
.#eeb##abbbbcc#.
#eebbb#bbbbccc#.
#ebbbbb#ccccc#..
#bbbbbb######...
.#bbbb#..#......
..####.#..#.....
.#..#...#.......
""",
}
MINI = {  # two frames each: what flutters, what crawls, what sits on a trunk, what hops, what skates on water
    "luon": ("aa...aa\nabb.bba\n.bbqbb.\n..bqb..\n.ab.ba.", "..a.a..\n..bqb..\n..bqb..\n..bqb..\n..b.b.."),
    "luot": ("uuu.uuu\n..uau..\nuuubuuu\n...b...\n...b...\n...c...", ".uu.uu.\n..uau..\n.uubuu.\n...b...\n...b...\n...c..."),
    "vo": (".uu.uu.\n..uuu..\n.babab.\n.cbcbc.", "uu...uu\n.uu.uu.\n.babab.\n.cbcbc."),
    "bo": (".####.\n#abbc#\n#bbcc#\n.#..#.", ".####.\n#abbc#\n#bbcc#\n#.##.#"),
    "bo_cham": ("..###..\n#.#abb#\nw##bcb#\nssssss.", "..###..\n.##abb#\nw##bcb#\n.ssssss"),
    "cay": (".#..#.\n..##..\n.#bb#.\n#abbc#\n#abbc#\n.#bc#.\n..##..", "#....#\n..##..\n.#bb#.\n#abbc#\n#abbc#\n.#bc#.\n..##.."),
    "nhay": ("....#..\n.##.#b.\n#abbbb#\n.#cc#.#", "..#.#..\n.##b.#.\n#abbb.#\n.c...c."),
    "nuoc": ("#...#\n.#b#.\n..b..\n.#b#.\n#...#", ".#.#.\n.#b#.\n..b..\n.#b#.\n.#.#."),
}
KIND = {}


def bo(n, plan, kieu, a, b, c, u="#e4f4ff", e="#40283c"):
    k = dict(PAL, a=a, b=b, c=c, u=u, e=e)
    if plan:
        VAT[n] = spr(BUG[plan], k)
    KIND[n] = tuple(spr(s, dict(k, w="#ffffff")) for s in MINI[kieu])


bo("buom_trang", "buom", "luon", "#ffffff", "#f4f0dc", "#d8c890")
bo("buom_phuong", "buom", "luon", "#fbce50", "#4c3c64", "#ff8c4c")
bo("ong_vo_ve", "ong", "vo", "#ffe07a", "#f0a830", "#8c5a28", "#d8f0ff")
bo("bo_rua", "rua", "bo", "#ff9a80", "#ee4a3c", "#b02c40")
bo("oc_sen", "oc", "bo_cham", "#ffd8a0", "#d8985c", "#98603c")
bo("ve_sau", "ve", "cay", "#c8b490", "#8c7454", "#5c4a38", "#dcecdc", "#e85c4c")
bo("chuon_ot", "chuon", "luot", "#ff9a80", "#ee4a3c", "#b02c40", "#ffe8e4", "#8c2438")
bo("chuon_ngo", "chuon", "luot", "#c8f49c", "#58b852", "#2f7a8c", "#d8f4ff", "#2c5c9c")
bo("dom_dom", "dom", "luon", "#8c7c94", "#5c4c68", "#3c3048")
bo("kien_vuong", "sung", "cay", "#b87c5c", "#7c4434", "#4c2828")
bo("bo_canh_cung", None, "cay", "#cd8649", "#985532", "#6b3a2c")
bo("canh_cam", "rua", "bo", "#d4ff9c", "#4cc46c", "#1c8464", e="#38a85c")
bo("nhen_nuoc", "nhen", "nuoc", "#a8b8cc", "#64748c", "#40506c")
bo("de_men", "de", "nhay", "#d8a470", "#a8683e", "#6b3a2c")
bo("de_than", "de", "nhay", "#6c6480", "#3c3450", "#241c34")
bo("chau_chau", "de", "nhay", "#d2f27c", "#80c84c", "#42944a")
bo("cao_cao", "de", "nhay", "#f4e49c", "#c8b850", "#8c7c34")
bo("bo_ngua", "ngua", "bo", "#d8f8a0", "#7cc850", "#3c8c4c")
bo("xen_toc", None, "cay", "#7c7898", "#3c3858", "#242038")
bo("bo_que", "que", "cay", "#d8b484", "#a07c50", "#6c5034")
bo("buom_dem", "buom", "luon", "#e8dcc8", "#b09c84", "#7c6454")
bo("ca_cuong", "cuong", "nuoc", "#b4a078", "#7c6848", "#4c3c30")
bo("bo_hung", "hung", "bo", "#c89c6c", "#8c6040", "#5c3c30", e="#3c3448")
bo("nhen_suong", "nhen", "cay", "#ffffff", "#c8d4ec", "#8c9cc4")
# the long-horned beetle is the beetle of the first drawings in black with white spots
x_ = VAT["bo_canh_cung"].copy()
for u, v in (("#cd8649", "#5c5878"), ("#985532", "#3c3858"), ("#6b3a2c", "#e8e4f4")):
    x_[np.all(x_[..., :3] == C(u), -1)] = (*C(v), 255)
VAT["xen_toc"] = x_
VAT["nhen_suong"][np.all(VAT["nhen_suong"][..., :3] == C("#c8d4ec"), -1) & (np.indices(VAT["nhen_suong"].shape[:2]).sum(0) % 3 == 0)] = (*C("#8cc4f4"), 255)
