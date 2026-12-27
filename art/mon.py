"""Dishes, crocks, groceries and medicine: 16x16 icons from a few vessels, each filled in its own colours."""

from vat import *

# s sauce or main colour, d second, e third, k garnish; V rim pattern, r lid or straw
VESSEL = {
    "to": """
.....w...w......
....w...w.......
...##########...
.##ssdsseskdd##.
#sdsskssdssesds#
#skddssesssdksd#
##sdssskdssdss##
#W############x#
.#WVWWVWWVWWVx#.
..#WWWWWWWWxx#..
...#WWWWWxxx#...
....########....
""",
    "dia": """
.....######.....
...##ssdsse##...
..#sdsskessds#..
.#ssesdsssdsks#.
.#sdsssedssess#.
################
#WWWWWWWWWWWWWx#
.#WWVVVVVVVWxx#.
..############..
""",
    "xao": """
................
...##.####.##...
..#kd#sdss#ds#..
.#dsksdsskdssd#.
.#sdsdskdsdskd#.
################
#WWWWWWWWWWWWWx#
.#WWVVVVVVVWxx#.
..############..
""",
    "cuon": """
................
..####.####.###.
.#sddd#sddd#sdd#
.#sked#sked#ske#
.#sded#sded#sde#
.#sddd#sddd#sdd#
..####.####.###.
################
#WWWWWWWWWWWWWx#
.#WWVVVVVVVWxx#.
..############..
""",
    "bay": """
................
..##..##..##....
.#sd##sd##sd#...
#sddd#ddd#ddd#..
#dddk#dkd#kdd#..
.#ee##ee##ee#...
.##############.
#WWWWWWWWWWWWWx#
.#WWVVVVVVVWxx#.
..############..
""",
    "ly": """
.........##.....
........#r#.....
.......#r#......
...####r####....
..#wsssdsssk#...
..#ssssssssd#...
...#sdsssss#....
...#ssssdss#....
...#ssdssss#....
....#sssss#.....
....#ssssd#.....
.....#####......
......#W#.......
....#WWWWx#.....
.....######.....
""",
    "chen": """
......w..w......
.....w..w.......
......w..w......
..###########...
.#ssssssdsssd#..
.#WWWWWWWWWWx##.
.#WWVVWWVVWWx#x#
.#WWVVWWVVWWx#x#
.#WWWWWWWWWxx##.
..#WWWWWWWxx#...
...#########....
.##WWWWWWWWx##..
..############..
""",
    "kem": """
.....######.....
....#ssssdd#....
...#swsssssd#...
...#ssssksdd#...
..##ssssssdd##..
..#ddsddsddsd#..
...##########...
...#bababab#....
....#abababa#...
.....#babab#....
.....#ababa#....
......#bab#.....
......#aba#.....
.......#b#......
........#.......
""",
    "tron": """
................
....########....
..##ssssssdd##..
.#sswsssskssdd#.
#ssskssdsssksdd#
#sssssssssssddd#
#ddkssdsskssdde#
.#dddddddddddee#
..##eeeeeeeee##.
....#########...
""",
    "lat": """
................
.........###....
.......##kks#...
.....##kssssk#..
...##ksssssss#..
..#ssssssss###..
..##########ddd#
..#dddddddddddd#
..#eeeeeeeeeeee#
..#dddddddddddd#
..#dddddddddddd#
...############.
""",
    "vuong": """
................
...##########...
..#ssdsrsdsss#..
.#sdssdrdssdsd#.
.#ssdssrssdssd#.
.#rrrrrrrrrrrr#.
.#sdssdrdssdsd#.
.#dsdssrssdsdd#.
.#ddddereddddd#.
.#eeedereeedee#.
..############..
""",
    "xien": """
.............#..
............#c#.
.....##....#c#..
...##ss##.#c#...
..#ssdsss#c#....
.#sdsssds##.....
.#ssskssdss#....
#sssdsssskds#...
#dsssssdsssd#...
.#ddskssssdd#...
..#cdddsddd#....
.#c##ddee##.....
#c#..####.......
.#..............
""",
    "noi": """
......w..w......
.....w..w.......
...##########...
..#ssdssedsks#..
.#sdsskssdssds#.
################
#aabbbbbbbbbbcc#
##aabbbbbbbbcc##
.#aabbbbbbbbcc#.
..#abbbbbbbcc#..
...##########...
""",
    "vien": """
................
.....###........
...##ssd##......
..#sswsssd##....
..#ssssssd#sd##.
..#sssssd#wsssd#
.##dsssdd#ssssd#
#WW######ssssdd#
#WWWWWWWW#dddd##
.#WVVVVVVV####x#
..#WWWWWWWWWxx#.
...###########..
""",
    "nam": """
................
......####......
....##ssss##....
...#sssssssd#...
..#swssssssdd#..
..#ssssssssdd#..
.#sssskkkssddd#.
.#ssskkkkksddd#.
.#dsskkkkkdddd#.
..#ddkkkkkdde#..
...##########...
""",
    "la": """
................
.....#....#.....
....#k#..#k#....
.....#kkkk#.....
..###ssssss###..
.#ssdsssssdsss#.
#sdssdssdssdssd#
#ssdssdssdssddd#
#dssdssdssddede#
.#ddeddeddedee#.
..############..
""",
    "gia": """
................
.##...##...##...
#sd#.#sd#.#sd#..
#ssd##ssd##ssd#.
.#ssd##ssd##ssd#
..#skd##skd##kd#
...#sdd##sdd##d#
....#dd#.#dd#.#.
.....##...##....
################
#WWWWWWWWWWWWWx#
.#WWVVVVVVVWxx#.
..############..
""",
    "hu": """
....########....
...#rrrrrrrR#...
...#rrrrrrRR#...
....########....
...#wssssssd#...
..#wsssdssssd#..
..#ssWWWWWWsd#..
..#ssWkkkkWsd#..
..#ssWkkkkWdd#..
..#sdWWWWWWsd#..
..#ssssdsssdd#..
..#dsssssdddd#..
...##########...
""",
    "chai": """
......####......
......#rr#......
......####......
......#ss#......
.....#sssd#.....
....#ssssdd#....
...#wsssssdd#...
...#wWWWWWsd#...
...#sWkkkWsd#...
...#sWkkkWsd#...
...#sWWWWWdd#...
...#sssssddd#...
...#dssdddde#...
....########....
""",
    "goi": """
................
...##########...
..#WWWWWWWWWx#..
..############..
.#WWWWWWWWWWWx#.
.#WssssssssssW#.
.#WsddkkkkddsW#.
.#WssdkkkkdssW#.
.#WssssddssssW#.
.#WWWWWWWWWWxx#.
.#WWWWWWWWWxxx#.
..############..
""",
    "bao": """
.....######.....
....#Wrrrrx#....
.....#WWWx#.....
....#WWWWWx#....
...#WWWWWWWx#...
..#WWkkkkkWWx#..
..#WkssssskWx#..
..#WkssdsskWx#..
..#WkssssskWx#..
..#WWkkkkkWxx#..
..#WWWWWWWxxx#..
...##########...
""",
}
CH = "#40283c"


def mon(n, plan, s, d, e=None, k=None, **o):
    VAT[n] = spr(VESSEL[plan], dict(PAL, s=s, d=d, e=e or d, k=k or e or d, w="#ffffff", V=o.pop("V", "#5ab2ec"), **o))


XA, NAU, DO = "#5cb84c", "#a8683e", "#ee4a3c"
mon("rau_muong_luoc", "dia", "#6cc850", "#3c9848", "#a8e07c", V="#58b852")
VAT["trung_luoc"] = spr(
    """
................
....###.........
..##WWW#..###...
.#wWWWWx##WWW##.
.#WWWYYWx#WWWWx#
#wWWYYYYWx#WWWx#
#WWWYYYjWx#WWWx#
#WWWWYjWWx#WWxx#
.#WWWWWWxx#xxx#.
################
#WWWWWWWWWWWWWx#
.#WWUUUUUUUWxx#.
..############..
""",
    PAL,
)
mon("canh_rau_muong", "to", "#a8d87c", "#5cb84c", "#ee5a44", "#ee5a44", V=DO)
mon("rau_muong_xao", "xao", "#58b852", "#2f8a48", k="#c8a0d8", V="#58b852")
mon("com_chien", "dia", "#fbe48c", "#fff4cc", "#6cc050", "#f0803c", V="#f0924e")
VAT["trung_cuon"] = spr(
    """
................
...##########...
..#YyyyyyyyYj#..
.#YyYYYYYYYyYj#.
.#yY######YYYj#.
.#yY#yyyY#YYjj#.
.#yYY###YYYjj#..
..#YYYYYYYjj#...
################
#WWWWWWWWWWWWWx#
.#WWUUUUUUUWxx#.
..############..
""",
    PAL,
)
mon("banh_mi_trung", "xien", "#f0c078", "#d89850", "#a8683e", "#6cc850", c="#d89850")
VAT["banh_mi"] = spr(
    """
................
..........###...
........##aab#..
......##aaPab#..
....##aaPaabb#..
...#aaPaaabbc#..
..#aPaaaabbc#...
.#aaaaabbbc#....
.#aaPabbbc#.....
#aPaabbbc#......
#aaabbbc#.......
#aabbcc#........
.#bccc#.........
..####..........
""",
    dict(PAL, P="#fff0c8", a="#f8cc84", b="#d8944c", c="#98603c"),
)
mon("canh_chua", "to", "#f8b45c", "#ee6a44", "#fff0a8", "#6cc850", V="#f0924e")
mon("goi_dua_leo", "xao", "#a8e07c", "#5cb84c", k="#c8844c", V="#58b852")
mon("goi_ca", "dia", "#ffc8b0", "#f4947c", "#6cc850", "#fff0e0", V="#5ab2ec")
mon("nom_su_hao", "xao", "#e8f4c0", "#f0903c", k="#6cc850", V="#58b852")
mon("che_dau_xanh", "to", "#e8dc7c", "#c8b84c", "#fffbe8", "#fffbe8", V="#58b852")
mon("che_bi_do", "to", "#ffb04c", "#f0803c", "#fff4d8", "#fff4d8", V="#f0924e")
mon("che_khoai_mon", "to", "#d4b8ec", "#a884cc", "#ffffff", "#ffffff", V="#9264ba")
mon("che_bap", "to", "#fff0b0", "#fbce50", "#fffbe8", "#fffbe8", V="#fbce50")
mon("che_chuoi", "to", "#fff4d0", "#f4d478", "#b8784c", "#ffffff", V="#f0924e")
mon("banh_chung", "vuong", "#7cc050", "#4c9444", "#2f6c3c", r="#f0dca0")
mon("xoi_dau_xanh", "dia", "#fff0a0", "#f0d058", "#ffffff", V="#58b852")
mon("xoi_bap", "dia", "#fffbe4", "#fbce50", "#a86cc4", V="#fbce50")
mon("xoi_la_sen", "la", "#6cb858", "#4c9448", "#2f6c3c", "#fff0a0")
VAT["bap_nuong"] = spr(
    """
................
.........####...
.......##YyYy#..
......#yYcYyYj#.
.....#YyYyYcYj#.
....#yYcYyYyj#..
...#YyYyYcYj#...
..#lyYcYyYj#....
.#gGYyYyYj#.....
.#gGGYcYj#......
#gGgGGjj#.......
#GgGGG##........
.#GG##..........
..##............
""",
    dict(PAL, c="#985532"),
)
mon("ca_tim_nuong", "xien", "#8c5cac", "#6a4488", "#4a2c68", "#e8c084", c="#d89850")
mon("muc_nuong", "xien", "#f4b0a0", "#d87c6c", "#a84c4c", "#ffe0d0", c="#d89850")
mon("chao_tom", "gia", "#ffb090", "#e87c5c", k="#a8e07c", V="#58b852")
mon("hat_de_nuong", "vien", "#b87048", "#8c4c34", V="#f0924e")
mon("canh_nam", "to", "#e8d4a8", "#a8784c", "#fff4e0", "#6cc850", V="#985532")
mon("mang_xao", "xao", "#f8e8b0", "#d8b468", k="#985c3c", V="#985532")
mon("thit_kho_mang", "noi", "#b8683c", "#f0dca0", "#7c3c28", "#e89c6c", a="#d8865c", b="#a85c3c", c="#74382c")
mon("thit_kho_trung", "noi", "#c87840", "#fff8e8", "#8c4828", "#f0b080", a="#a8a4b8", b="#6e6a84", c="#45425c")
mon("bun_ca", "to", "#fff8ec", "#f4e0c4", "#ee6a44", "#6cc850", V="#5ab2ec")
mon("pho_nam", "to", "#fff4e0", "#e4c89c", "#a8683e", "#6cc850", V="#985532")
mon("mien_luon", "to", "#f0dcb8", "#8c6844", "#fff4e0", "#6cc850", V="#58566e")
mon("banh_canh_cua", "to", "#ffb06c", "#fff0dc", "#ee5a44", "#6cc850", V=DO)
VAT["banh_xeo"] = spr(
    """
................
.....#####......
...##YyYyY##....
..#YyYYcYyYY#...
.#yYYcYYYYcYj#..
#yYYYYYcYYYYYj#.
#YYcYYYYYYcYYj#.
##############g#
#gwrgGwgrgGwgG#.
.#############..
################
#WWWWWWWWWWWWWx#
.#WWUUUUUUUWxx#.
..############..
""",
    dict(PAL, c="#d8943c"),
)
mon("goi_cuon", "cuon", "#ffffff", "#eef4e4", "#6cc850", "#f4886c", V="#58b852")
mon("cha_gio", "cuon", "#f4b058", "#d8843c", "#a85c2c", "#fbd898", V="#f0924e")
mon("chao_hanh", "to", "#fffcf0", "#f4ecd8", "#6cc850", "#6cc850", V="#58b852")
mon("chao_ca", "to", "#fff8e4", "#f0dcc0", "#f4a484", "#6cc850", V="#5ab2ec")
mon("canh_bi_do", "to", "#ffc06c", "#f0903c", "#c8844c", "#6cc850", V="#f0924e")
mon("canh_cu_den", "to", "#e85c74", "#b8345c", "#f0903c", "#fbe48c", V="#bc5a82")
mon("canh_cu_mai", "to", "#fff8e8", "#ecdcc0", "#d08868", "#6cc850", V="#985532")
mon("cai_thao_cuon", "cuon", "#c8ec9c", "#8ccc5c", "#e8a080", "#4c9c44", V="#58b852")
mon("su_hao_xao", "xao", "#dcf0a8", "#fbd85c", k="#5cb84c", V="#fbce50")
mon("khoai_tay_chien", "gia", "#ffe07a", "#e8a83c", k="#fff4c0", V=DO)
mon("dau_phu_chien", "bay", "#fff0c8", "#f0c470", "#c8903c", "#6cc850", V="#58b852")
mon("ca_ri", "to", "#f0a838", "#d87c2c", "#fbe48c", "#ee5a44", V="#f0924e")
VAT["ot_nhoi_thit"] = spr(
    """
......##........
.....#gG#.......
...##gG###......
.##rcccccc##....
#irrcScSccrR#...
#irrrccccrrR#...
#rrrrrrrrrRR#...
#rrirrrrrrRR#...
.#rrrrrrrRR#....
..#rrrrrRR#.....
################
#WWWWWWWWWWWWWx#
.#WWUUUUUUUWxx#.
..############..
""",
    dict(PAL, c="#a8684c", S="#d89878"),
)
mon("lau", "noi", "#f08c4c", "#ee4a3c", "#6cc850", "#fff0c8", a="#f0f4fc", b="#b8cad8", c="#7f94b0")
mon("cua_rang_me", "dia", "#f0643c", "#b83c30", "#ffb070", "#6cc850", V="#f0924e")
mon("banh_khoai_mon", "tron", "#c8a4e0", "#a07cc4", "#74549c", "#f4e8ff")
mon("banh_bi_do", "nam", "#ffb450", "#e8843c", "#b85c2c", "#d86c2c")
VAT["banh_trung_thu"] = spr(
    """
................
...#.##.##.#....
..#a#aa#aa#b#...
.#aaaaaaaaabb#..
..#aacaacaabb#..
.#aacaccacabbb#.
#aaaacccaaabbbb#
#aacaaccacabbbc#
.#aaacaacaabbb#.
.#cbbbbbbbbbbc#.
#ccbbbbbbbbbbcc#
.#cccccccccccc#.
..############..
""",
    dict(PAL, a="#f0b060", b="#d08840", c="#985030"),
)
mon("banh_troi", "vien", "#ffffff", "#e8e0ec", V="#d8985c")
mon("banh_com", "vuong", "#b8e07c", "#8cc458", "#5c9c44", r="#7cb850")
mon("banh_da_lon", "lat", "#a8e08c", "#fbe48c", "#6cbc64", "#d0f4b0")
mon("banh_chuoi", "lat", "#e8a858", "#f8d48c", "#b8743c", "#fff0a8")
mon("banh_quy", "tron", "#f4cc80", "#d89c50", "#a86c38", "#6b3a2c")
VAT["banh_kem_dau"] = spr(
    """
.......##.......
......#gG#......
.....#irrR#.....
.....#rrRR#.....
...##wwwwwx##...
..#wwwwwwwwxx#..
.#wtwwtwwtwwtx#.
.#twttwttwttxt#.
.#aaaaaaaaabbb#.
.#rrrrrrrrrRRR#.
.#aaaaaaaaabbb#.
################
#WWWWWWWWWWWWWx#
.#WWTTTTTTTWxx#.
..############..
""",
    dict(PAL, a="#ffe4a8", b="#e8bc74", t="#ffb8cc"),
)
VAT["banh_flan"] = spr(
    """
................
................
.....######.....
...##cbbbbc##...
..#cbbbbbbbcc#..
..#YccbbbccYj#..
..#YyYccccYYj#..
.#YyYYYYYYYYjj#.
.#YyYYYYYYYYjj#.
.#cYYYYYYYYjjc#.
################
#WWWWWWWWWWWWWx#
.#WWUUUUUUUWxx#.
..############..
""",
    dict(PAL, b="#c8743c", c="#985030"),
)
mon("sua_chua", "hu", "#ffffff", "#e4ecf8", "#c8d4e8", "#5ab2ec", r="#5ab2ec", R="#3278c4")
mon("kem", "kem", "#fff8e8", "#f4dcc0", k="#ee4a3c", a="#f8cc84", b="#d8944c")
mon("kem_dua_hau", "kem", "#ff8c94", "#ee5a6c", k="#40283c", a="#a8e07c", b="#5cb84c")
mon("sinh_to_dau", "ly", "#ffb0c4", "#f47c9c", k="#ee4a3c", r="#ffffff")
mon("sinh_to_xoai", "ly", "#ffd86c", "#f8b03c", k="#fff0a8", r="#ee4a3c")
mon("nuoc_ep_dua", "ly", "#fff08c", "#f8d44c", k="#6cc850", r="#5cb84c")
mon("nuoc_ep_ca_rot", "ly", "#ffac5c", "#f0843c", k="#6cc850", r="#ffffff")
mon("sup_bap", "to", "#fff0a0", "#fbd04c", "#ffffff", "#6cc850", V="#fbce50")
mon("tra_gung", "chen", "#e8b45c", "#c88c3c", V="#f0924e")
mon("mon_hong", "dia", "#5c4a54", "#3c2c38", "#8c7480", "#2c1c28", V="#807e94")
# crocks: pickles, jam; bottles: wine; cups and tins: tea
for n, s, d, k in (
    ("cu_cai_muoi", "#fff8e0", "#e8dcb0", "#6cc850"),
    ("cai_thao_muoi", "#d8f0a0", "#e8784c", "#ee5a44"),
    ("dua_leo_muoi", "#a8dc70", "#5ca84c", "#58b852"),
    ("su_hao_muoi", "#e0f0b0", "#a8cc70", "#8ccc5c"),
    ("dua_hanh", "#f0c8e0", "#c884b8", "#a86cc4"),
    ("mang_chua", "#f8e8a8", "#d8b860", "#d8944c"),
    ("ot_ngam", "#ff7c5c", "#d83c34", "#ee4a3c"),
    ("trung_muoi", "#f0f4f8", "#c8d8e4", "#f8a03c"),
    ("nuoc_mam", "#c87840", "#8c4828", "#5ab2ec"),
):
    mon(n, "hu", s, d, k=k, r="#b8704c", R="#8c4c34")
for n, s, d, k in (
    ("mut_dau", "#ff7088", "#d83c5c", "#ee4a3c"),
    ("mut_dau_rung", "#d85c84", "#a03460", "#bc5a82"),
    ("mut_cam", "#ffb44c", "#f0843c", "#f0924e"),
    ("mut_bi", "#ffe0a0", "#f0b860", "#f0924e"),
    ("mut_gung", "#f8dc90", "#d8a850", "#c8844c"),
    ("mut_khoai", "#e8a4b8", "#c0688c", "#bc5a82"),
    ("mut_xoai", "#ffd860", "#f4ac3c", "#fbce50"),
    ("mut_vai", "#fff0f0", "#f4c8cc", "#ee5a6c"),
):
    mon(n, "hu", s, d, k=k, r="#f4f0e4", R="#d8c8b0")
for n, s, d, e, k in (
    ("ruou_nep", "#fffcf0", "#e8e0cc", "#c8bca4", "#f0c84c"),
    ("ruou_man", "#f8a0b8", "#d8607c", "#a83c5c", "#ee4a6c"),
    ("ruou_sim", "#a878c8", "#74489c", "#4c2c70", "#9264ba"),
    ("ruou_nho", "#8c5cac", "#5c3478", "#3c2054", "#623e88"),
    ("ruou_dao", "#ffc8b8", "#f08c84", "#c85c64", "#ff9a80"),
    ("ruou_dua", "#fff09c", "#f0cc50", "#c89838", "#fbce50"),
):
    mon(n, "chai", s, d, e, k, r="#c8844c")
for n, s, d, k in (
    ("tra_hoa", "#f0f8d8", "#c8dc98", "#ffffff"),
    ("tra_cuc", "#fff8c8", "#f0d870", "#fbce50"),
    ("nuoc_voi", "#d8c090", "#a88850", "#58b852"),
    ("tra_sen", "#fce0ec", "#f0a8c4", "#f48eb0"),
    ("tra_linh_chi", "#d8a080", "#8c4c3c", "#b43044"),
):
    mon(n, "goi", s, d, k=k)
# groceries
mon("gao", "bao", "#ffffff", "#e8e0d0", k="#58b852", r="#d8b880")
mon("bot", "bao", "#fff4d8", "#f0d8a0", k="#c8844c", r="#d8b880")
mon("duong", "bao", "#ffe8b8", "#e8b870", k="#f48eb0", r="#d8b880")
mon("cam_ca", "bao", "#c8844c", "#8c5434", k="#5ab2ec", r="#d8b880")
mon("gia_vi", "chai", "#a85c34", "#74382c", "#4c2424", "#ee4a3c", r="#5ab2ec")
mon("dau_an", "chai", "#ffe880", "#f0c040", "#c89030", "#c8844c", r="#f0924e")
VAT["dua_nao"] = spr(
    """
................
.....#####......
...##ccbcc##....
..#cb#####bc#...
.#cb#wwwww#bc#..
.#b#wwwwwwx#c#..
#cb#wwwwwwx#bc#.
#bc##wwwxx##cb#.
#cbcb#####bcbc#.
#bcbcbcbcbcbqc#.
.#cbcbcbcbcbq#..
..#qcbcbcbqq#...
...##qqqqq##....
.....#####......
""",
    dict(PAL, b="#a8704c", c="#7c4c38", q="#54302c"),
)
VAT["bun"] = spr(
    """
................
..#..........#..
.#W##########W#.
..#WxWWxWWxWx#..
..#WxWWxWWxWx#..
..#WxWWxWWxWx#..
..############..
..#rRrrrrrrRr#..
..############..
..#WxWWxWWxWx#..
..#WxWWxWWxWx#..
..#WxWWxWWxWx#..
.#W##########W#.
..#..........#..
""",
    PAL,
)
VAT["dau_phu"] = spr(
    """
................
................
....#########...
...#wwwwwwwW##..
..#wwwwwwwW#x#..
.#wwwwwwwW#xx#..
.#########xxx#..
.#WWWWWWW#xxx#..
.#WWxWWWW#xx##..
.#WWWWWxW#x#g#..
.#WxWWWWW##gG#..
.########GgG#...
...#gGgGgG##....
....######......
""",
    PAL,
)
VAT["thit_heo"] = spr(
    """
................
......#####.....
...###ttttT##...
..#WttttttttT#..
.#WWtrrrrttWW#..
.#WtttttttttWx#.
#WWWWtttWWWWWx#.
#WttrrrrrttWWx#.
#ttttttttttttQ#.
.#WWWWWWWWWWxx#.
.#tttrrrrtttQQ#.
..#QQQQQQQQQ##..
...##########...
""",
    dict(PAL, t="#ffb0a8", T="#f4887c", r="#e8645c", Q="#c04c54"),
)
# medicine
mon("thuoc_bo", "chai", "#ee6a5c", "#c03c44", "#8c2c38", "#ee4a3c", r="#f8ecd2")
VAT["dau_gio"] = spr(
    """
................
.....######.....
.....#YYYj#.....
.....#YYYj#.....
......####......
.....#lggG#.....
....#lgggGG#....
....#gWWWWG#....
....#gWrrWG#....
....#gWrrWG#....
....#gWWWWG#....
....#gggGGD#....
.....######.....
""",
    PAL,
)
VAT["sam_vien"] = spr(
    """
................
..############..
.#iirrYYYYrrRR#.
.#irrrrYYrrrRR#.
.##############.
.#WWWWWWWWWWWx#.
.#W##WW##WW##x#.
.##cq##cq##cq##.
.##qq##qq##qq##.
.#W##WW##WW##x#.
.#WWWWWWWWWWxx#.
.#xxxxxxxxxxxx#.
..############..
""",
    dict(PAL, c="#c08050", q="#7c4830"),
)
