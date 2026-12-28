"""The eight outdoor maps. Run: ban_do.py [id ...] ; writes assets/ban_do and previews /tmp/bd_<id>.png."""

import sys
from ve_dat import *
from do_moi import CONG
import lang_moi

VT["chuong_treo"] = CONG["chuong_treo"]

CAY = ("cay_xanh0", "cay_xanh1", "cay_xanh2", "cay_non0", "cay_non1", "cay_dam0", "cay_dam1")
RAM = ("cay_dam0", "cay_dam1", "cay_dam2", "cay_xanh1", "cay_thong0", "cay_thong1")
BUI = ("bui0", "bui1", "bui2")
HOA = ("co1", "co2", "hoa_dai")
B = {}
BAI_CHO = (52.9, 33.4, 23, 12.8)  # the ground over the road that the village clears for its market (cho.py, world/town.go)


def ban(f):
    B[f.__name__] = f
    return f


@ban
def nong_trai():
    d = Dat("nong_trai", "Nông trại", 64, 55, 7)
    d.duong(
        [
            (0, 14.4, 64, 2.2),
            (13.2, 11, 2.2, 5),
            (30.6, -1, 2.4, 17),
            (24.6, 14.4, 2, 9),
            (44.4, 14.4, 2.2, 24),
            (8, 21.6, 38, 1.8),
        ]
    )
    d.ruong([(7, 24, 35, 23)])
    d.vung["ruong"] = [7, 24, 35, 23]
    d.nuoc([(50, 20, 11.4, 11.4)], r=52)
    d.vung["ao"] = [50, 20, 11, 11]
    d.nha("nha_minh", 14.3, 12.2, "nha_minh")
    d.nha("chuong_ga", 39, 11, "chuong_ga")
    d.nha("chuong_bo", 52.6, 11.8, "chuong_bo")
    d.dat("gieng", 21.4, 12.6)
    d.dat("homthu", 9.0, 12.6)
    d.dat("thung", 24.4, 13.0)
    d.dat("kho_rom", 46.0, 11.6, (34, 20))
    d.dat("dong_rom", 60.4, 11.6)
    d.dat("tre", 26.6, 6.4)
    d.dat("tre", 5, 6.2)
    for x, y in ((12, 5.4), (17.6, 4.8), (21.4, 5.8), (36.6, 5), (60, 4.6), (1.8, 11.8)):
        d.dat(CAY[int(d.r.integers(len(CAY)))], x, y)
    d.rao(47.4, 34.2, 62.4, 34.2, gap=((53.6, 56.0),))
    d.rao(47.4, 49.6, 62.4, 49.6)
    d.rao(47.2, 35, 47.2, 49)
    d.rao(62.6, 35, 62.6, 49)
    d.vung["bai_co"] = [48, 35, 14, 14]
    d.dat("sen", 53, 24)
    d.dat("sen", 57.6, 28.2)
    d.dat("lasen", 54.6, 26.4)
    d.dat("lasen", 58.4, 23.4)
    d.dat("lasen", 52.2, 28.4)
    d.dat("lau", 50.8, 22.4)
    d.dat("lau", 60.2, 29.6)
    d.dat("cay_dao0", 28.6, 12.4)
    d.dat("ghe_dai", 48.4, 19.6)
    for i, (x, y) in enumerate(((43.2, 11.9), (58.6, 12.1), (57.6, 33.5))):  # bells that call the animals
        d.dat("chuong_treo", x, y)
        d.diem(**{f"chuong{i + 1}": (x, y + 0.6, "len")})
    d.rung(0, 16.5, 5.6, 34, 12, CAY)
    d.rung(42.8, 40, 4, 12, 4, CAY)
    d.rung(0, 50.8, 64, 4, 18, CAY, 2.6)
    d.rung(33, 0, 31, 7.4, 12, CAY)
    d.rung(0, 0, 30, 4, 8, CAY)
    d.rai(90, HOA)
    d.loi(29.6, 0, 4.4, 0.6, "xom_tren", "tu_trai")
    d.loi(63.4, 13.6, 0.6, 4, "xom_nghe", "tu_trai")
    d.diem(
        tu_xom_tren=(31.8, 1.6, "xuong"),
        tu_xom_nghe=(62.4, 15.6, "trai"),
        thung=(24.4, 13.6, "len"),
        homthu=(9, 13.2, "len"),
        gieng=(21.4, 13.2, "len"),
        nha_kinh=(9, 21.4),
        chuong_ngua=(35, 21.9),
        guong=(48.4, 24),
        cho_cho=(18.2, 12.6),
        ao=(55, 32, "len"),
        xe=(26, 15.4, "len"),
        to_ong=(14.6, 19.8),
        ra_co=(54.8, 36),
        san1=(17, 13.7),  # where the family stands about without being in the way of the well, the bin or the mailbox
        san2=(27.6, 15.4),
        san3=(21, 18.9),
        san4=(49.2, 28, "phai"),
    )
    d.vung["san_ga"] = [35, 12, 10, 2]
    return d


@ban
def xom_nghe():
    d = Dat("xom_nghe", "Xóm Nghề", 68, 54, 11)
    d.nuoc([(57.6, -2, 7.4, 60)], r=8)
    d.duong(
        [
            (0, 17.4, 59, 2.4),
            (19.6, 0, 2.2, 19),
            (30, 17.4, 2.2, 20),
            (9.4, 35.6, 42, 2),
            (40.4, 13.6, 2, 5),
            (12.6, 13, 2, 6),
            (48.6, 32, 2, 5),
            (9.4, 32, 2, 5),
            (65.4, 17.4, 4, 2.4),
            (50, 35.6, 8, 2),
            (64.4, 35.6, 5, 2),
        ]
    )
    d.van(56.4, 16.8, 9.8, 3.6)
    d.nha("nha_canh", 13.4, 13.6, "nha_canh")
    d.nha("lo_ren", 41.2, 14.4, "lo_ren")
    d.nha("trai_ga", 10.4, 33.2, "trai_ga")
    d.nha("trai_bo", 31.1, 33, "trai_bo")
    d.nha("vuon_qua", 49.6, 32.6, "vuon_qua")
    d.rao(3, 45.6, 18.4, 45.6, "rao_tre")
    d.rao(3, 38.6, 18.4, 38.6, "rao_tre", gap=((9.4, 11.6),))
    d.rao(2.8, 39.4, 2.8, 45, "rao_tre")
    d.rao(18.8, 39.4, 18.8, 45, "rao_tre")
    d.vung["san_ga"] = [3.4, 39, 15, 6]
    d.rao(22.4, 50.6, 42, 50.6)
    d.rao(22.4, 39.4, 42, 39.4, gap=((30, 32.4),))
    d.rao(22.2, 40.2, 22.2, 50)
    d.rao(42.2, 40.2, 42.2, 50)
    d.vung["san_bo"] = [23, 40, 18, 10]
    for i, k in enumerate(("trai_dao", "xoai", "cam", "trai_hong", "trai_man", "buoi_da_xanh", "trai_vai", "chuoi")):
        d.dat("cay_an_qua", 46.4 + (i % 3) * 3.6, 41.4 + (i // 3) * 3.6)
    d.dat("dong_rom", 25, 33.4)
    d.dat("dong_rom", 37.6, 32.8)
    d.dat("kho_rom", 38.6, 24.6, (34, 20))
    d.dat("xe_keo", 47, 15.6)
    d.dat("da_to0", 34.6, 14.8)
    d.dat("cui", 48.6, 13.4)
    d.dat("cui", 50, 14.2)
    d.dat("to_ong", 53.6, 45)
    d.dat("bang_tin", 24.4, 16.8)
    d.dat("cot_den", 18.2, 16.8)
    d.dat("cot_den", 33.4, 21.2)
    d.dat("cot_den", 54.6, 16.4)
    d.dat("bien_duong", 22.8, 21)
    d.dat("ghe_dai", 16.8, 21.2)
    d.busy[int(18 * T) : int(29 * T), int(36 * T) : int(41 * T)] = True
    d.rung(0, 20.6, 8, 11, 7, CAY)
    d.rung(13, 21, 16.4, 11, 9, CAY, 3.4)
    d.rung(33.4, 21, 20, 9, 9, CAY, 3.4)
    d.rung(0, 0, 19, 8, 9, CAY)
    d.rung(23, 0, 33, 8.6, 13, CAY)
    d.rung(0, 47.4, 56, 7, 14, CAY, 2.6)
    d.rung(65.6, 0, 2.4, 54, 9, CAY)
    d.rung(52.6, 20, 4, 30, 6, BUI)
    d.rai(90, HOA)
    for x, y in ((57.8, 8), (64.4, 27), (57, 28), (63.6, 44), (56.4, 47)):
        d.dat("lau", x, y)
    d.loi(0, 16.8, 0.6, 3.8, "nong_trai", "tu_xom_nghe")
    d.loi(18.8, 0, 3.8, 0.6, "xom_tren", "tu_xom_nghe")
    d.loi(67.4, 16.8, 0.6, 3.6, "lang_giua", "tu_xom_nghe")
    d.diem(
        tu_trai=(1.6, 18.8, "phai"),
        tu_xom_tren=(20.8, 1.8, "xuong"),
        tu_lang_giua=(66, 18.8, "trai"),
        bang_tin=(24.4, 17.6, "len"),
        ghe=(16.8, 22, "xuong"),
        cau=(61, 18.6, "xuong"),
        san_ga=(11, 42),
        san_bo=(32, 45),
        vuon=(48.4, 43),
        ben_song=(56, 26, "phai"),
        goc_xom=(24.8, 23),
        de=(44, 15.6),
        canh_gac=(16.6, 15.8),
        cho_choi1=(27, 26),
        cho_choi2=(36.6, 26),
    )
    d.vung["song"] = [57, 0, 8, 54]
    d.don(50, 34, 8, 4.6)
    d.don(64, 34, 4, 4.6)
    d.loi(67.4, 34.6, 0.6, 4, "bai_dau", "tu_xom_nghe")
    d.diem(tu_bai_dau=(66.4, 36.8, "trai"), cau_gay=(56.4, 36.9, "phai"), cau_moi=(56.6, 34.4))
    return d


@ban
def xom_tren():
    d = Dat("xom_tren", "Xóm Trên", 66, 50, 13)
    d.vach([(-2, -3, 28, 8), (40, -3, 30, 7)], 2)
    d.duong(
        [
            (0, 18.4, 64.8, 2.2),
            (31, 18.4, 2.2, 32),
            (34.6, 0, 2.4, 20),
            (12.6, 14, 2, 6),
            (45, 14, 2, 6),
            (25, 14.4, 2, 6),
            (10, 33.6, 23, 2),
            (32, 33.6, 21, 2),
            (10.4, 31, 2, 4),
            (43.2, 31, 2, 4),
            (62.6, 18.4, 2.2, 32),
        ]
    )
    d.nuoc([(46.6, 36.6, 14.4, 10.6)], r=60)
    d.nha("xuong_moc", 13.4, 15.4, "xuong_moc")
    d.nha("nha_mo", 26, 15.2, "nha_mo")
    d.nha("lo_gom", 46, 14.8, "lo_gom")
    d.nha("nha_ong", 11.3, 32.2, "nha_ong")
    d.nha("nha_roi", 44, 32, "nha_roi")
    d.nha("thuy_dinh", 54.2, 42.2)
    for x, y in ((3.4, 35), (3.4, 37.6), (6.4, 36.4), (6.4, 39), (9.4, 38), (9.4, 40.6)):
        d.dat("to_ong", x, y)
    for x, y in ((18.4, 14.4), (19.8, 15.2), (18.8, 16.2)):
        d.dat("cui", x, y)
    d.dat("da_to0", 55.6, 14)
    d.dat("da_to1", 58, 15.2)
    d.dat("cot_den", 30, 17.6)
    d.dat("cot_den", 38, 21.4)
    d.dat("cot_den", 30, 36.8)
    d.dat("bien_duong", 38.4, 17.6)
    d.dat("ghe_dai", 47.6, 47.8)
    d.dat("ghe_dai", 52, 47.8)
    d.dat("ghe_dai", 56.4, 47.8)
    d.dat("sen", 50, 45)
    d.dat("lasen", 58.6, 44.6)
    d.dat("lasen", 49.4, 40.4)
    d.dat("gieng", 36.6, 26.4)
    d.lua(2, 22, 8, 4)
    d.lua(11.4, 22, 8, 4)
    d.lua(20.8, 22, 8, 4)
    d.lua(20.8, 27.6, 8, 4)
    d.diem(ruong1=(10.7, 21.6, "xuong"), ruong2=(20.1, 21.6, "xuong"), ruong3=(19.4, 28.4, "phai"))
    d.rung(14, 36.6, 16, 13, 12, CAY)
    d.rung(35, 21.4, 18, 7, 7, CAY, 3.2)
    d.rung(0, 42, 13, 8, 7, CAY)
    d.rung(34, 36.4, 11.4, 13, 9, CAY)
    d.rung(54, 21.6, 7.6, 10, 7, CAY)
    d.rung(0, 0, 26, 4, 8, RAM)
    d.rung(41, 0, 25, 3, 8, RAM)
    d.rung(60.6, 8, 5, 9, 4, CAY)
    d.rung(0, 8, 6.4, 9, 4, CAY)
    d.rai(100, HOA)
    for i in range(7):
        d.dat("hoa_dai", 2 + (i * 1.7) % 10, 41.6 + (i % 3) * 0.8, (0, 0))
    d.loi(30.2, 49.4, 4, 0.6, "nong_trai", "tu_xom_tren")
    d.loi(61.6, 49.4, 4, 0.6, "xom_nghe", "tu_xom_tren")
    d.loi(0, 17.6, 0.6, 3.8, "rung", "tu_xom_tren")
    d.loi(33.8, 0, 4, 0.6, "nui", "tu_xom_tren")
    d.diem(
        tu_trai=(32.1, 48.4, "len"),
        tu_xom_nghe=(63.7, 48.4, "len"),
        tu_rung=(1.6, 19.8, "phai"),
        tu_nui=(35.8, 1.8, "xuong"),
        gieng=(36.6, 27, "len"),
        ghe1=(47.6, 48.6, "len"),
        ghe2=(52, 48.6, "len"),
        xem_roi=(54.2, 48.7, "len"),
        to_ong=(8, 38.4, "trai"),
        vuon_hoa=(5, 42.8),
        phoi_gom=(49.4, 16.4),
        cho_choi1=(38.4, 28.4),
        cho_choi2=(41, 24.6),
        sau_xuong=(20, 17.4),
        nga_ba=(33.6, 21.4),
    )
    d.vung["ao"] = [47, 37, 14, 10]
    return d


@ban
def lang_giua():
    d = Dat("lang_giua", "Làng Giữa", 96, 66, 17)
    d.duong(
        [
            (0, 30, 96, 2.8),
            (37, 17, 24, 15),
            (47.6, 14, 2.6, 5),
            (8.6, 12.6, 2.2, 19),
            (25, 13, 2.2, 18),
            (60, -1, 2.4, 19),
            (59, 16.6, 27, 2.2),
            (68.6, 13, 2.2, 5),
            (83.4, 16, 2.2, 15),
            (65, 27.4, 2.2, 3.4),
            (13.6, 26.8, 2.2, 5),
            (47.4, 31, 2.8, 36),
            (10, 45.6, 78, 2.4),
            (12, 42.4, 2.2, 5),
            (27.6, 47, 2.2, 6),
            (74, 46, 2.2, 6),
            (81, 43, 2.2, 3.4),
            (12.3, 45.6, 2.2, 11),
            (63, 46, 2.2, 7),
            (74, 46, 2.2, 6),
        ]
    )
    d.nha("den_lang", 9.7, 13.6, "den_lang")
    d.nha("nha_truong_lang", 26.1, 13.8, "nha_truong_lang")
    d.nha("dinh_lang", 48.9, 15.4, "dinh_lang")
    d.nha("thu_vien", 69.7, 13.8, "thu_vien")
    d.nha("nha_hao", 84.5, 17, "nha_hao")
    d.nha("quan_ba_noi", 14.7, 28.2, "quan_ba_noi")
    d.nha("tap_hoa", 66.1, 28, "tap_hoa")
    d.nha("phong_kham", 82.1, 43.8, "phong_kham")
    d.nha("buu_tram", 13.1, 43.6, "buu_tram")
    d.nha("tiem_toc", 28.7, 54, "tiem_toc")
    d.nha("nha_det", 64.1, 54.2, "nha_det")
    d.nha("nha_que", 13.4, 56.6, "nha_que")
    d.nha("nha_ba_voi", 28.4, 41.4, "nha_ba_voi")
    d.nha("rap_hat", 75.1, 55.4)
    d.vuon(17.6, 17.4, 5, 5.4, ("cai_thao", "ca_rot", "bap_cai"))
    d.rao(17, 24, 23.4, 24, "rao_tre")
    d.vuon(68.4, 19.8, 6.4, 3.6, ("hong_do", "cuc_hoa_mi", "huong_duong"))
    d.vuon(90, 13.4, 4.4, 5, ("van_tho", "thuy_tien", "hoa_lam"))
    a, cx, sn = NHA["cong_lang"]
    d.vat.append(["@cong_lang", int(4.6 * T), int(34.2 * T) - 104, 128, 104])
    d.khoa(4.8 * T, 32.9 * T, 28, 18)
    d.khoa(4.6 * T + 96, 32.9 * T, 30, 18)
    d.busy[27 * T : 35 * T, 4 * T : 13 * T] = True
    d.dat("cay_da", 38.6, 41.6)
    d.dat("ghe_dai", 36.4, 43.2)
    d.dat("ghe_dai", 41.6, 43.2)
    d.dat("ghe_dai", 41.8, 28.6)
    d.dat("ghe_dai", 56, 28.6)
    for x, y in (
        (38, 19.4),
        (59.8, 19.4),
        (38, 29.4),
        (59.8, 29.4),
        (22.8, 29.2),
        (45.8, 35.6),
        (52, 35.6),
        (45.8, 49.6),
        (52, 56),
        (72.4, 29.2),
        (86.8, 29.4),
        (20, 49.4),
    ):
        d.dat("cot_den", x, y)
    d.dat("bang_tin", 55.6, 20.2)
    d.dat("cot_co", 41.4, 17.6, (12, 8))
    d.dat("gieng", 76, 34.6)
    d.dat("bien_duong", 63.4, 5)
    d.dat("bien_duong", 90.4, 29.2)
    d.dat("bien_duong", 45.4, 62.2)
    for x, y in ((34.2, 22), (34.2, 26), (62.6, 24.4)):
        d.dat("bui0", x, y)
    for x in (37.6, 40, 57.6, 60):
        d.dat("chau", x, 16.4)
    d.nuoc([(84, 49.6, 9.4, 10)], r=60)
    d.dat("sen", 87, 54.6)
    d.dat("sen", 90, 57)
    d.dat("lasen", 88.6, 53)
    d.dat("lasen", 86, 57)
    d.vung["ho_sen"] = [84, 50, 9, 9]
    d.rung(0, 0, 58, 5, 18, CAY, 3)
    d.rung(64, 0, 32, 5, 11, CAY, 3)
    d.rung(13, 17, 11, 6, 4, CAY, 3)
    d.rung(28, 17, 8, 12, 5, CAY, 3)
    d.rung(0, 36, 9, 9, 5, CAY, 3)
    d.rung(17, 34, 8, 10, 4, CAY, 3)
    d.rung(53, 34, 12, 10, 7, CAY, 3)
    d.rung(64, 34, 14, 10, 5, CAY, 3.2)
    d.rung(88.6, 32, 7, 14, 5, CAY, 3)
    d.rung(32, 50, 13, 15, 9, CAY, 3)
    d.rung(53, 57, 30, 8, 12, CAY, 3)
    d.rung(0, 58.6, 44, 7, 14, CAY, 3)
    d.rung(70, 49, 12, 7, 5, CAY, 3)
    d.rung(0, 14, 6, 14, 4, CAY, 3)
    d.rung(88, 6, 8, 9, 3, CAY, 3)
    d.rung(16.6, 49, 9, 8, 3, CAY, 3)
    d.rai(150, HOA)
    d.loi(0, 29.4, 0.6, 4.2, "xom_nghe", "tu_lang_giua")
    d.loi(95.4, 29.4, 0.6, 4.2, "doi_che", "tu_lang_giua")
    d.loi(59.2, 0, 4, 0.6, "nui", "tu_lang_giua")
    d.loi(46.6, 65.4, 4.6, 0.6, "ben_thuyen", "tu_lang_giua")
    d.diem(
        tu_xom_nghe=(1.6, 31.6, "phai"),
        tu_doi_che=(94.2, 31.6, "trai"),
        tu_nui=(61.2, 1.8, "xuong"),
        tu_ben_thuyen=(48.8, 64.2, "len"),
        goc_da=(38.6, 42.6, "xuong"),
        ghe_da1=(36.4, 44, "xuong"),
        ghe_da2=(41.6, 44, "xuong"),
        san1=(42, 22),
        san2=(48.8, 22),
        san3=(55, 23.6),
        san4=(44.6, 26),
        san5=(52.6, 26.4),
        san6=(48.8, 28.6),
        san7=(40, 24.4),
        san8=(57.6, 26),
        bang_tin=(55.6, 21, "len"),
        gieng=(76, 35.2, "len"),
        ho_sen=(83.4, 55, "phai"),
        ho_sen2=(88.4, 60, "len"),
        hang_nuoc=(34.6, 42.8, "phai"),
        nga_tu=(48.8, 47, "xuong"),
        cong=(10.6, 32),
        sau_dinh=(56.6, 9),
        hien_quan=(18.6, 29.2),
        ghe_san1=(41.8, 29.4, "xuong"),
        ghe_san2=(56, 29.4, "xuong"),
        cho_choi1=(35, 48.8),
        cho_choi2=(54.6, 49.4),
        truoc_nha_hao=(80, 19.6),
        rao_tin=(45, 24),
        xa=(42.8, 20.4, "xuong"),
        dien1=(73, 57, "xuong"),
        dien2=(75.1, 57.3, "xuong"),
        dien3=(77.2, 57, "xuong"),
    )
    d.vung["san_dinh"] = [37, 17, 24, 13]
    d.don(29.6, 6, 8, 8.6)
    d.diem(nha_khach=(33.6, 13.4), sap_minh=(47.6, 24.4, "xuong"), khach_cho=(47.6, 26.6, "len"), sap1=(37.0, 25.1, "xuong"), sap2=(41.3, 25.1, "xuong"), sap3=(54.0, 25.1, "xuong"))
    return d


@ban
def doi_che():
    d = Dat("doi_che", "Đồi Chè", 60, 50, 23)
    d.vach([(-2, -3, 64, 8), (34, 4, 28, 8.4)], 2.2)
    d.duong([(0, 24, 58, 2.2), (28.6, 8, 2.2, 38), (44, 16.6, 2.2, 9), (44, 16.6, 2.2, 9)])
    d.bac(43.6, 12.2, 2.6, 2.4)
    d.nha("nha_che", 45.1, 20.6, "nha_che")
    for y0, y1, x0, x1 in ((9.4, 23, 3, 27), (28.6, 47, 3, 27), (28.6, 47, 33, 57)):
        y = y0
        while y < y1:
            x = x0
            while x < x1 - 2.9:
                d.dat("che", x + 1.5, y + 0.9, (46, 9))
                x += 3
            y += 2.2
    d.rung(0, 0, 60, 4.2, 18, RAM, 2.8)
    d.rung(36, 5.4, 24, 4, 6, CAY, 3)
    d.rung(32, 9.6, 1.6, 10, 2, CAY)
    d.rung(50, 18, 9, 4, 3, CAY, 3)
    d.rung(0, 47.6, 60, 2.4, 9, CAY, 4)
    d.dat("cay_dao0", 36, 22)
    d.dat("cay_dao1", 53.6, 23)
    d.dat("ghe_dai", 32.8, 22.6)
    d.dat("cot_den", 31.6, 22.8)
    d.dat("cot_den", 31.6, 28.2)
    d.dat("bien_duong", 2.6, 23.2)
    d.dat("ghe_dai", 40, 8.6)
    d.rai(70, HOA)
    d.loi(0, 23.2, 0.6, 4, "lang_giua", "tu_doi_che")
    d.diem(
        tu_lang_giua=(1.6, 25.4, "phai"),
        hai_che1=(27.9, 14, "trai"),
        hai_che2=(31.6, 33, "phai"),
        hai_che3=(27.9, 38, "trai"),
        ghe=(32.8, 23.4, "xuong"),
        ngam=(40, 9.4, "xuong"),
        san_che=(48.8, 22.2),
        cuoi=(55.6, 25.2, "trai"),
    )
    d.don(47.4, 4.6, 9, 7.6)
    d.diem(nghi_che=(52, 10.8))
    d.vung["nen"] = [48.6, 6, 7, 5.4]
    return d


@ban
def rung():
    d = Dat("rung", "Rừng Già", 62, 58, 29)
    d.vach([(-2, -3, 28, 11)], 2.4)
    w = d.nuoc([(6, 13.6, 14, 11.6)], r=70)
    d.nuoc([(11.4, 10.4, 3, 5)], bank=False, r=3)
    d.duong(
        [(20, 26, 42, 2.2), (44, 16, 2.2, 11), (30, 26, 2.2, 22), (14, 46, 18, 2), (21, 22, 2, 5), (14, 25.2, 9, 1.8)]
    )
    d.extra["thac"] = [[int(11.4 * T), int(7.8 * T), 48, 42]]
    d.nha("nha_rung", 45.1, 17.4, "nha_rung")
    d.dat("cay_da", 13, 45.4)
    d.cua.append([13 * T - 8, int(45.4 * T) - 12, 16, 10, "nha_ti_hon", "cua", 0])
    d.cho["nha_ti_hon"] = [13 * T, int(46.6 * T), "xuong"]
    d.mo(13 * T - 8, int(45.4 * T) - 16, 16, 18)
    for x, y in ((8, 26), (18.6, 13.4), (20.6, 17.6), (6, 27.4)):
        d.dat("da_to1", x, y)
    for x, y in ((8.6, 18), (16.6, 21.6), (10.4, 22.4)):
        d.dat("lasen", x, y)
    d.dat("sen", 14.6, 19.4)
    d.dat("bien_duong", 58.4, 25)
    d.dat("cui", 50.4, 17)
    d.dat("cui", 51.8, 17.8)
    d.dat("ghe_dai", 38, 24.8)
    d.rung(0, 0, 25, 6, 12, RAM, 2.2)
    d.rung(26, 0, 36, 13, 34, RAM, 2.3)
    d.rung(23, 13, 20, 11.6, 14, RAM, 2.4)
    d.rung(49, 13, 13, 11, 10, RAM, 2.4)
    d.rung(33, 29, 29, 28, 52, RAM, 2.4)
    d.rung(0, 28, 28, 14, 26, RAM, 2.4)
    d.rung(0, 48.6, 29, 9, 20, RAM, 2.4)
    d.rung(0, 10.4, 5, 16, 6, RAM, 2.4)
    d.rung(0, 42, 8, 7, 4, RAM, 2.4)
    d.rung(18.6, 41, 10, 4, 4, RAM, 2.4)
    d.rai(110, ("co1", "co2", "hoa_dai", "co1"))
    d.rung(24, 29, 36, 26, 9, BUI, 3)
    d.loi(61.4, 25.2, 0.6, 3.8, "xom_tren", "tu_rung")
    d.diem(
        tu_xom_tren=(60.2, 27.4, "trai"),
        suoi=(13, 26, "len"),
        ghe=(38, 25.6, "xuong"),
        sau1=(31, 36),
        sau2=(31, 44),
        hai1=(36.4, 28.8),
        hai2=(24.6, 28.4),
        bo_suoi=(20.4, 24.6, "trai"),
    )
    d.vung["suoi"] = [6, 13, 14, 12]
    return d


@ban
def nui():
    d = Dat("nui", "Núi Heo May", 66, 62, 31)
    d.vach([(-2, -3, 70, 7.4)], 2.6, True)
    d.vach([(-2, 8, 17, 7), (16.4, 8, 52, 4)], 2.6, True)
    lk = d.nuoc([(41, 23.4, 21, 18)], r=110)
    d.nuoc([(17.4, 14.4, 6.6, 10), (18.6, 24, 4, 40)], r=9)
    d.extra["thac"] = [[int(18.2 * T), int(11.6 * T), 80, 52]]
    d.duong(
        [
            (13, 24, 2.2, 40),
            (4, 21.6, 14, 2.2),
            (13, 40, 26, 2.2),
            (30, 19, 2.2, 22),
            (30, 19, 2.2, 22),
            (37, 40, 2.2, 6),
            (37, 44.4, 14, 2.2),
            (49, 44, 2.2, 18),
            (27, 17.6, 8, 2),
        ]
    )
    d.van(17.4, 39.6, 6.4, 3)
    d.nha("cua_mo", 8.2, 20.8, "mo_thac")
    d.dat("suoi_nong", 36.4, 20.6, (88, 52))
    d.dat("da_to0", 3.4, 20.6)
    d.dat("da_to1", 13, 20.4)
    d.dat("ghe_dai", 28.4, 22.4)
    d.dat("bien_duong", 16, 38.6)
    d.dat("bien_duong", 47.4, 48.4)
    d.dat("cot_den", 28.6, 19.6)
    isl = rmask(d.p.h, d.p.w, d.R([(48.6, 30, 6.4, 5)]), 30)
    d.p.fill(isl, GR["b"])
    d.p.fill(nb(isl) & ~isl, "#6d4c3a")
    d.kind[isl] = "g"
    d.nha("cua_mo", 51.8, 33.4, "mo_ho")
    for x, y in ((62.6, 24), (40.4, 24.6), (63.4, 38), (56, 45.4), (26.4, 28.6), (26, 47)):
        d.dat("da_to0" if int(x) % 2 else "da_to1", x, y)
    for x, y in ((43.4, 38.8), (60.6, 27.4), (42.4, 29)):
        d.dat("lau", x, y)
    d.rung(0, 0, 66, 3.6, 16, ("cay_thong0", "cay_thong1"), 2.8)
    d.rung(0, 8.8, 14, 5, 5, ("cay_thong0", "cay_thong1"), 2.6)
    d.rung(26, 8.6, 40, 2.8, 8, ("cay_thong0", "cay_thong1"), 3)
    d.rung(0, 25, 11.6, 36, 28, RAM, 2.4)
    d.rung(24.6, 23.4, 4.8, 15, 5, RAM, 2.6)
    d.rung(33.4, 24, 5.4, 15, 6, RAM, 2.6)
    d.rung(24.4, 44, 11.6, 17, 14, RAM, 2.5)
    d.rung(37, 48, 11, 13, 9, RAM, 2.6)
    d.rung(52.6, 47, 13, 14, 12, RAM, 2.6)
    d.rung(43, 15.6, 22, 6, 9, RAM, 2.6)
    d.rung(63, 26, 3, 18, 5, RAM, 2.4)
    d.rai(100, ("co1", "co2", "hoa_dai", "danho", "co1"))
    d.loi(12.2, 61.4, 4, 0.6, "xom_tren", "tu_nui")
    d.loi(48.2, 61.4, 4, 0.6, "lang_giua", "tu_nui")
    d.diem(
        tu_xom_tren=(14.1, 60.2, "len"),
        tu_lang_giua=(50.1, 60.2, "len"),
        suoi_nong=(36.4, 21.4, "len"),
        ke_deo=(29.1, 15.9, "len"),
        ke_canh=(26.6, 16.1, "phai"),
        ho=(40.4, 33, "phai"),
        ho2=(50, 43.4, "len"),
        thac=(24.6, 20.6, "trai"),
        mo=(10.4, 22.6),
        ghe=(28.4, 23.2, "xuong"),
        dinh_nui=(31.4, 18.4),
        sau_ho=(58, 44),
    )
    d.vung["ho"] = [41, 23, 21, 19]
    d.vung["thac"] = [17, 16, 7, 10]
    q = fringe(rmask(d.p.h, d.p.w, d.R([(41, 23.4, 21, 18)]), 110)) & ~isl

    def bang_(a, m):
        if m == 3:  # the lake freezes over
            yy, xx = np.mgrid[0 : a.shape[0], 0 : a.shape[1]]
            a = a.copy()
            a[q] = C("#c4e6f8")
            a[q & ((xx * 2 + yy) % 61 < 2)] = C("#eefaff")
            a[q & ((xx - yy * 2) % 97 < 2)] = C("#a4d0ec")
            a[q & ~sh(q, 0, 3)] = C("#93bcdc")
        return a

    d.them_mua = bang_
    d.vung["bang"] = [41, 23, 21, 19]
    d.don(42, 14, 7.6, 9)
    d.diem(nghi_nui=(45.4, 21.4))
    d.vung["nen"] = [42.5, 17, 7, 5]  # where a lodge may go up: nothing grows there
    return d


@ban
def ben_thuyen():
    d = Dat("ben_thuyen", "Bến Thuyền", 74, 46, 37)
    yy, xx = np.mgrid[0 : d.p.h, 0 : d.p.w]
    X = xx / T
    Y = yy / T
    edge = 18.6 + 1.3 * np.sin(X * 0.22) + 0.8 * np.sin(X * 0.51 + 1)
    sea = Y > 27.4 + 1.5 * np.sin(X * 0.17 + 0.6) + 0.7 * np.sin(X * 0.43)
    d.cat(Y > edge)
    d.bien(sea)
    d.duong([(35.6, -1, 2.6, 21), (15, 13, 44, 2), (15.4, 11, 2, 3), (55.6, 11, 2, 3)])
    d.van(35, 25.4, 4, 13.4, True)
    d.van(30, 38.4, 14, 3)
    d.van(59, 25.6, 2.6, 9, True)
    d.nha("nha_chai", 16.4, 12.4, "nha_chai")
    d.nha("nha_luoi", 56.6, 12.4, "nha_luoi")
    d.dat("thuyen_do", 26, 36.6, (0, 0))
    d.dat("thuyen_xanh", 48.6, 35, (0, 0))
    d.dat("thuyen_luc", 65, 32.6, (0, 0))
    d.dat("thung_chai", 10, 26)
    d.dat("thung_chai", 13.4, 25)
    d.dat("thung_chai", 45.6, 26)
    d.dat("chai_luoi", 50, 22.6)
    d.dat("chai_luoi", 62.6, 22.4)
    d.dat("chai_luoi", 24, 22.8)
    d.dat("cot_den", 33.6, 23.6)
    d.dat("cot_den", 40.4, 23.6)
    d.dat("bien_duong", 40, 6)
    d.dat("ghe_dai", 30.6, 21.6)
    d.dat("ghe_dai", 43.6, 21.6)
    d.dat("da_to0", 3, 27)
    d.dat("da_to1", 5.6, 28)
    d.dat("da_to0", 71, 28.4)
    for x, y in ((6, 21.8), (20.6, 21), (27.4, 20.6), (47, 20.4), (53.6, 21.4), (67.4, 21.8), (71, 20.8), (2.4, 20.6)):
        d.dat("cay_dua", x, y)
    d.rung(0, 0, 33, 9, 17, CAY, 3)
    d.rung(40, 0, 34, 9, 17, CAY, 3)
    d.rung(0, 14, 13, 3.4, 4, CAY, 3)
    d.rung(60, 13.4, 14, 3.6, 4, CAY, 3)
    d.rung(20, 15.6, 14, 2.4, 3, BUI, 3)
    d.rai(60, HOA, 0, 0, 74, 18)
    d.loi(34.8, 0, 4.4, 0.6, "lang_giua", "tu_ben_thuyen")
    d.diem(
        tu_lang_giua=(36.9, 1.8, "xuong"),
        cau_tau=(37, 37, "xuong"),
        mui_cau=(33, 40, "xuong"),
        mui_cau2=(41, 40, "xuong"),
        va_luoi=(50, 23.4, "len"),
        ghe1=(30.6, 22.4, "xuong"),
        ghe2=(43.6, 22.4, "xuong"),
        bai1=(18, 24.6),
        bai2=(54, 24.8),
        bai3=(8.4, 24),
        cau_nho=(60.3, 33, "xuong"),
        thung=(12, 26.4),
        do=(30.8, 39.8, "trai"),
    )
    d.vung["bien"] = [0, 28, 74, 18]
    d.don(9, 15, 8, 7.4)
    d.diem(nghi_bien=(12.8, 21.8), ra_dao=(43, 40.2, "phai"))
    d.diem(ghe_la1=(31.1, 40, "trai"), ghe_la2=(38.4, 35.9, "phai"), ghe_ut1=(29.7, 41.2, "trai"), ghe_ut2=(38.4, 37.8, "phai"), do_xa=(36.5, 40.5))  # beside the boats from far away
    d.diem(bai_dua=(42, 27.4, "len"), va_luoi2=(51.9, 23.8, "trai"))
    d.vung["nen"] = [9.4, 17, 7, 5.4]
    return d


@ban
def bai_dau():
    """Bãi Dâu, the alluvial flat across the river: mulberries, flowers, a dyke."""
    d = Dat("bai_dau", "Bãi Dâu", 60, 46, 53)
    d.nuoc([(-3, -2, 6.4, 50), (-3, 37.4, 66, 12)], r=26)
    d.duong([(2, 20.6, 50, 2.2), (18.6, 13, 2.2, 9), (41.6, 13, 2.2, 9), (30, 20.6, 2.2, 14), (10, 32.6, 40, 2)])
    d.van(-0.4, 19.8, 4.2, 3.8)
    d.nha("nha_dau", 19.7, 14, "nha_dau")
    d.nha("nha_phu", 42.7, 14, "nha_phu")
    for y in (24.8, 27.6, 30.4):
        for x in range(7, 28, 3):
            d.dat("cay_dau", x + 0.4, y, (20, 8))
    d.vuon(35, 23.6, 6.4, 3.6, ("huong_duong", "van_tho", "hong_do"))
    d.vuon(43, 23.6, 6.4, 3.6, ("cuc_hoa_mi", "hong_do", "huong_duong"))
    d.vuon(35, 28.4, 6.4, 3, ("van_tho", "thuy_tien"))
    d.vuon(43, 28.4, 6.4, 3, ("hoa_lam", "cuc_hoa_mi"))
    d.dat("bu_nhin", 42, 28)
    d.dat("ghe_dai", 33.6, 20)
    d.dat("ghe_dai", 15, 35.8)
    d.dat("cot_den", 28.8, 20.2)
    d.dat("cot_den", 47, 20.2)
    d.dat("bien_duong", 6.4, 19.8)
    d.dat("thuyen_luc", 40, 41.4, (0, 0))
    d.dat("chai_luoi", 24.6, 36.2)
    d.dat("lau", 9, 38.6)
    d.dat("lau", 33.4, 38.4)
    d.dat("lau", 50.6, 38.8)
    d.dat("lasen", 15.6, 40.6)
    d.dat("sen", 18.8, 41.4)
    d.dat("da_to0", 54.6, 35)
    d.dat("cay_dao0", 24.6, 13.2)
    d.dat("cay_dao1", 37.4, 13.4)
    d.rung(4, 0, 56, 7, 26, CAY, 2.8)
    d.rung(5, 8, 9, 9, 5, CAY, 2.8)
    d.rung(52, 7, 8, 26, 12, CAY, 2.8)
    d.rung(28, 8, 8, 9, 4, CAY, 2.8)
    d.rai(120, HOA)
    d.loi(0, 19.6, 0.6, 4.2, "xom_nghe", "tu_bai_dau")
    d.diem(
        tu_xom_nghe=(1.8, 21.8, "phai"),
        hai_dau1=(17.6, 26.2, "len"),
        hai_dau2=(11.6, 31.4, "len"),
        ghe=(33.6, 20.8, "xuong"),
        ghe2=(15, 36.6, "xuong"),
        luong1=(42, 25.8, "trai"),
        luong2=(42, 30.8, "phai"),
        de=(46, 35.6, "xuong"),
        bo_song=(36, 36.4, "xuong"),
        choi=(24, 18.4),
        gieng=(27, 18.6),
        truoc=(19.8, 17),
    )
    return d


@ban
def dao_dua():
    """Đảo Dừa: palms, a lighthouse on its rock, salt pans."""
    d = Dat("dao_dua", "Đảo Dừa", 58, 46, 61)
    yy, xx = np.mgrid[0 : d.p.h, 0 : d.p.w]
    X, Y = xx / T, yy / T
    q = ((X - 29) / 23.5) ** 2 + ((Y - 21.5) / 16.4) ** 2 + 0.05 * np.sin(X * 0.7) + 0.05 * np.sin(Y * 0.9 + 1)
    d.cat(q > 0.62)
    d.bien(q > 1.0)
    d.duong([(27.6, 14, 2.2, 22), (14, 21, 30, 2), (42.2, 12, 2, 10)])
    d.van(27, 34.6, 3.4, 9, True)
    d.nha("hai_dang", 43.2, 13, "hai_dang")
    d.nha("nha_muoi", 16.4, 20.6, "nha_muoi")
    for x, y in ((13, 27), (17.4, 27), (13, 30), (17.4, 30)):
        d.dat("o_muoi", x, y, (52, 26))
    d.dat("thuyen_do", 33.4, 42, (0, 0))
    d.dat("ghe_dai", 33.4, 20.4)
    d.dat("cot_den", 26.4, 20.4)
    d.dat("cot_den", 31, 33.6)
    d.dat("thung_chai", 22.6, 33.4)
    d.dat("chai_luoi", 35.6, 33)
    for x, y in ((49.4, 16), (47.6, 10.4), (38, 10), (9, 22)):
        d.dat("da_to0" if int(x) % 2 else "da_to1", x, y)
    for x, y in ((11, 16), (14.6, 12.4), (21, 9.6), (27, 8.4), (33.4, 9.4), (49, 24), (47, 29), (41.6, 32.4), (36.8, 29.4), (22.8, 30.4), (8.6, 26.4), (34, 14.6), (22.6, 14.4), (38.4, 25.6)):
        d.dat("cay_dua", x, y)
    d.rung(18, 11, 20, 8, 6, BUI, 3)
    d.rung(30, 24, 12, 6, 4, BUI, 3)
    d.rai(60, HOA, 14, 10, 30, 20)
    d.diem(
        ben=(28.7, 41, "len"),
        ghe=(33.4, 21.2, "xuong"),
        bai1=(22, 34),
        bai2=(38, 34.4),
        bai3=(48.6, 20.4, "phai"),
        ruong_muoi=(15.2, 25.6, "xuong"),
        mom=(45.6, 15.6, "phai"),
        rung_dua=(28.7, 14.8),
    )
    d.vung["bien"] = [0, 0, 58, 46]
    return d


if __name__ == "__main__":
    for n in sys.argv[1:] or B:
        d = B[n]()
        d.xong()
        d.xem(f"/tmp/bd_{n}.png", 0, 1)
        print(
            n,
            d.w,
            d.h,
            len(d.vat),
            sum(os.path.getsize(f"../assets/ban_do/{n}.{m}.png") for m in range(4)) // 1024,
            "KB",
        )
