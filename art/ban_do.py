"""The eight outdoor maps. Run: ban_do.py [id ...] ; writes assets/ban_do and previews /tmp/bd_<id>.png."""

import sys
from ve_dat import *
from do_moi import CONG
import lang_moi

VT["chuong_treo"] = CONG["chuong_treo"]

CAY = ("cay_xanh0", "cay_xanh1", "cay_xanh2", "cay_non0", "cay_non1", "cay_dam0", "cay_dam1", "cay_dam2")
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
    # the pond and the brook that leaves it for the east
    d.nuoc(m=d.net([(59, 27.4, 1.2), (62, 27.8, 0.9), (66, 28.4, 1.0)], 7, 2) | d.net([(53.6, 24.6, 3.6), (56.2, 25.8, 4.9), (57.6, 26.4, 4.2)], 9, 1), da="xam", sau=34, lon=(9, 15))
    d.vung["ao"] = [50, 20, 11, 11]
    d.duong(
        [
            (0, 14.4, 64, 2.2),
            (13.2, 11.6, 2.2, 5),
            (30.6, -1, 2.4, 17),
            (24.6, 14.4, 2, 9),
            (44.4, 14.4, 2.2, 24),
            (8, 21.6, 38, 1.8),
            (38, 10.6, 2.2, 5),
            (51.4, 11.4, 2.6, 4),
        ]
    )
    d.ruong([(7, 24, 35, 23)])
    d.vung["ruong"] = [7, 24, 35, 23]
    # ---- the house: pickets behind, flowers before it, the dog's corner
    d.nha("nha_minh", 14.3, 12.2, "nha_minh")
    d.rao(3.4, 13.4, 10.4, 13.4, "rao_trang", gap=((7.4, 9.4),))
    d.rao(3.4, 7, 3.4, 13, "rao_trang")
    d.rao(3.4, 6.4, 10.4, 6.4, "rao_trang")
    d.hoa("hong", 11.4, 13.9, "_nho")
    d.hoa("tron", 17.6, 13.9, "_nho")
    d.hoa("rau", 5.6, 10.4)
    d.hoa("vang", 5.6, 12.4)
    d.dat("cay_khe", 8.8, 9.8)
    d.dat("homthu", 9.0, 13.0)
    d.dat("gieng", 23.4, 12.8)
    d.dat("thung", 27.2, 13.0)
    d.dat("chum_nuoc", 21.4, 12.8)
    d.dat("day_phoi", 25.4, 9.4)
    d.dat("bui_hong", 20.4, 13.8)
    d.dat("cay_chuoi", 27.8, 7.8)
    # ---- hens, cows, hay
    d.nha("chuong_ga", 39, 11, "chuong_ga")
    d.nha("chuong_bo", 52.6, 11.8, "chuong_bo")
    d.dat("kho_rom", 46.2, 11.6)
    d.dat("dong_rom", 60.8, 11.4)
    d.rao(33.8, 13.2, 44.8, 13.2, "rao_tre", gap=((37.8, 40.2),))
    d.rao(33.8, 6.8, 33.8, 12.8, "rao_tre")
    d.rao(47.4, 34.2, 62.4, 34.2, gap=((53.6, 56.0),))
    d.rao(47.4, 49.6, 62.4, 49.6)
    d.rao(47.2, 34.8, 47.2, 49.4)
    d.rao(62.6, 34.8, 62.6, 49.4)
    d.vung["bai_co"] = [48, 35, 14, 14]
    # ---- by the water
    d.dat("sen", 53, 24)
    d.dat("sen", 57.6, 28.2)
    d.dat("lasen", 54.6, 26.4)
    d.dat("lasen", 58.4, 23.4)
    d.dat("lasen", 52.4, 27)
    d.dat("lau", 51, 21.8)
    d.dat("lau", 60.6, 30.4)
    d.dat("cay_lieu", 61.4, 21.4)
    d.dat("ghe_dai", 48.4, 19.6)
    d.dat("bui_cam", 50.6, 19.4)
    d.dat("bui_cam", 46.8, 18.4)
    # ---- between the two lanes
    d.dat("cay_dao0", 28.6, 19.6)
    d.dat("bui_vang", 22.8, 18)
    d.dat("bui_hong", 41.8, 18.2)
    d.hoa("vang", 41.4, 20.8)
    d.dat("cay_phuong", 21.8, 20.8)
    for i, (x, y) in enumerate(((43.2, 11.9), (58.9, 13.6), (57.6, 33.5))):  # bells that call the animals
        d.dat("chuong_treo", x, y)
        d.diem(**{f"chuong{i + 1}": (x, y + 0.6, "len")})
    # ---- the edges
    d.dong_co([(-2, 17.6, 6.4, 40), (-2, 50.6, 70, 8)])
    d.dong_co([(43.4, 48, 3.2, 8)])
    d.rung(0, 16.8, 6, 34, 9, CAY, 2.6)
    d.rung(43, 40, 3.6, 10, 3, CAY)
    d.rung(0, 49.4, 64, 5, 15, CAY, 2.8)
    d.rung(34, 0, 30, 4.6, 14, CAY)
    d.rung(0, 0, 30, 5, 12, CAY)
    d.rung(0, 6, 3, 7, 2, CAY)
    d.rung(61.6, 14, 2.4, 6, 2, CAY)
    d.rung(12, 17, 10, 3, 3, BUI)
    d.rai(60, HOA)
    d.loi(29.6, 0, 4.4, 0.6, "xom_tren", "tu_trai")
    d.loi(63.4, 13.6, 0.6, 4, "xom_nghe", "tu_trai")
    d.diem(
        tu_xom_tren=(31.8, 1.6, "xuong"),
        tu_xom_nghe=(62.4, 15.6, "trai"),
        thung=(27.2, 13.6, "len"),
        homthu=(9, 13.9, "len"),
        gieng=(23.4, 13.4, "len"),
        nha_kinh=(9, 21.4),
        chuong_ngua=(35, 21.9),
        guong=(48.4, 24),
        cho_cho=(6.4, 14.2),
        ao=(55, 32, "len"),
        xe=(26, 15.4, "len"),
        to_ong=(14.6, 19.8),
        ra_co=(54.8, 36),
        san1=(17, 14.8),  # where the family stands about without being in the way of the well, the bin or the mailbox
        san2=(29, 15.4),
        san3=(21, 18.9),
        san4=(49.2, 28, "phai"),
    )
    d.vung["san_ga"] = [35, 12, 10, 2]
    d.don(3, 14.6, 11, 7.4)
    d.don(30, 15.6, 9.6, 6.6)
    return d


@ban
def xom_nghe():
    d = Dat("xom_nghe", "Xóm Nghề", 68, 54, 11)
    song = d.net([(61.6, -4, 3.6), (61, 8, 3.4), (61.4, 18, 3.5), (61.2, 28, 3.5), (61.4, 37, 3.7), (61, 48, 3.5), (61.4, 58, 3.6)], 7, 1)
    song[int(16 * T) : int(21 * T), int(57.8 * T) : int(64.6 * T)] = True  # the banks stand still where the bridges rest
    song[int(34.4 * T) : int(38.6 * T), int(57.8 * T) : int(64.6 * T)] = True
    d.nuoc(m=song, da="nau", hut=0.42, sau=44, lon=(9, 16))
    d.duong(
        [
            (0, 17.4, 59, 2.4),
            (19.6, 0, 2.2, 19),
            (30, 17.4, 2.2, 21.6),
            (9.4, 35.6, 42, 2),
            (40.4, 13.6, 2, 5),
            (12.6, 13, 2, 6),
            (48.6, 32, 2, 5),
            (9.4, 32, 2, 7),
            (65.4, 17.4, 4, 2.4),
            (50, 35.6, 8, 2),
            (64.4, 35.6, 5, 2),
        ]
    )
    d.van(56.4, 16.8, 9.8, 3.6)
    # ---- the watchman under his lookout
    d.nha("nha_canh", 13.4, 13.6, "nha_canh")
    d.rao(8.6, 15, 19, 15, "rao_xanh", gap=((12, 15),))
    d.rao(8.6, 7, 8.6, 14.6, "rao_xanh")
    d.hoa("lam", 10.6, 14.6)
    d.dat("cay_hong", 9.8, 10.4)
    # ---- the forge
    d.san(35, 13.4, 13, 3.4)
    d.nha("lo_ren", 41.2, 14.4, "lo_ren")
    d.rao(33.4, 8, 33.4, 15.4, "rao_da")
    d.rao(47.4, 8, 47.4, 15.4, "rao_da")
    d.rao(33.4, 16, 47.4, 16, "rao_da", gap=((38.6, 44),))
    d.dat("xe_keo", 45.4, 15.6)
    d.dat("cui", 35.4, 15.4)
    d.dat("cui", 49.4, 13.4)
    d.dat("da_to0", 36, 11.4)
    # ---- hens
    d.nha("trai_ga", 10.4, 33.2, "trai_ga")
    d.rao(3, 45.6, 18.4, 45.6, "rao_tre")
    d.rao(3, 38.6, 18.4, 38.6, "rao_tre", gap=((9.4, 11.6),))
    d.rao(2.8, 39.2, 2.8, 45.4, "rao_tre")
    d.rao(18.8, 39.2, 18.8, 45.4, "rao_tre")
    d.vung["san_ga"] = [3.4, 39, 15, 6]
    d.dat("dong_rom", 4.6, 33.6)
    d.dat("bui_hong", 6.4, 35)
    d.hoa("vang", 14.2, 34.8)
    # ---- the dairy
    d.nha("trai_bo", 31.1, 33, "trai_bo")
    d.rao(22.4, 50.6, 42, 50.6)
    d.rao(22.4, 39.4, 42, 39.4, gap=((30, 32.4),))
    d.rao(22.2, 40, 22.2, 50.4)
    d.rao(42.2, 40, 42.2, 50.4)
    d.vung["san_bo"] = [23, 40, 18, 10]
    d.dat("kho_rom", 37.6, 32.6)
    d.dat("dong_rom", 41.8, 33)
    d.dat("dong_rom", 40.4, 30.4)
    # ---- the orchard house and its trees in rows
    d.san(43.6, 31.6, 12, 2.6)
    d.nha("vuon_qua", 49.6, 32.6, "vuon_qua")
    d.rao(43.4, 39.2, 56, 39.2, "rao_ong", gap=((47.6, 50),))
    d.rao(43.4, 39.8, 43.4, 53, "rao_ong") if False else None
    for i, k in enumerate(("trai_dao", "xoai", "cam", "trai_hong", "trai_man", "buoi_da_xanh", "trai_vai", "chuoi")):
        d.dat("cay_an_qua", 45.6 + (i % 3) * 4, 42.4 + (i // 3) * 3.8)
    d.dat("to_ong", 54.8, 44)
    d.dat("gio_qua", 45.4, 34.8)
    # ---- fields along the lane: maize and cane in waves
    d.dong_co([(-2, 20.8, 11, 9.6)])
    d.dong_co([(34.2, 20.8, 21, 6.4)])
    d.dong_co([(-2, 47.6, 23.4, 9)])
    # ---- a rest by the way
    d.dat("bang_tin", 24.4, 16.6)
    d.dat("cot_den", 18.2, 16.8)
    d.dat("cot_den", 33.6, 21.2)
    d.dat("cot_den", 54.6, 16.4)
    d.dat("bien_duong", 22.8, 21)
    d.dat("ghe_dai", 16.8, 21.2)
    d.hoa("tron", 13.6, 21.6)
    d.dat("cay_phuong", 25.4, 24.6)
    d.dat("cay_dao1", 13, 26.4)
    d.dat("bui_cam", 19.4, 21)
    d.busy[int(18 * T) : int(29 * T), int(36 * T) : int(41 * T)] = True
    d.dat("cay_lieu", 55.4, 12.6)
    d.dat("cay_lieu", 66.4, 27.6)
    d.dat("cay_cau", 65.8, 14.6)
    d.dat("cay_cau", 66.8, 24)
    d.rung(12, 23, 17, 9, 6, CAY, 3.4)
    d.rung(33.4, 27, 20, 4, 4, CAY, 3.2)
    d.rung(0, 0, 19, 6, 11, CAY, 2.6)
    d.rung(0, 6, 7.4, 10, 4, CAY, 2.6)
    d.rung(23, 0, 33, 6.6, 17, CAY, 2.6)
    d.rung(24, 7, 8.4, 9, 4, CAY, 2.8)
    d.rung(49, 7, 7, 8, 3, CAY, 2.8)
    d.rung(20, 51.6, 36, 3, 8, CAY, 2.6)
    d.rung(65.4, 0, 2.6, 16, 3, CAY)
    d.rung(65.4, 39.6, 2.6, 14, 3, CAY)
    d.rung(20, 40, 2, 9, 1, CAY)
    d.rung(53, 21, 4, 32, 6, BUI)
    d.rai(60, HOA)
    for x, y in ((58.4, 8), (64.2, 27), (58.2, 28), (64, 44), (58, 47)):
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
        goc_xom=(24.8, 26.4),
        de=(44, 15.6),
        canh_gac=(16.6, 16.2),
        cho_choi1=(27, 28.6),
        cho_choi2=(34.4, 28.8),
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
    d.vach([(-2, -3, 28, 8), (40, -3, 30, 7)], 2.2)
    d.nuoc(m=d.net([(51.6, 41.4, 4.0), (54.6, 41.8, 4.9), (57.4, 41.8, 4.0)], 8, 1), da="nau", sau=34, lon=(9, 15))
    d.duong(
        [
            (0, 18.4, 64.8, 2.2),
            (31, 18.4, 2.2, 32),
            (34.6, 0, 2.4, 20),
            (12.6, 14.4, 2, 5),
            (45, 14, 2, 6),
            (25, 14.4, 2, 6),
            (8, 33.6, 25, 2),
            (32, 33.6, 21, 2),
            (43.2, 31, 2, 4),
            (62.6, 18.4, 2.2, 32),
        ]
    )
    d.duong([(10.4, 31, 2, 3)], kieu="lat", r=4)
    # ---- the carpenters
    d.san(6, 14.2, 15.6, 3)
    d.nha("xuong_moc", 13.4, 15.4, "xuong_moc")
    d.rao(3.6, 17.4, 21.6, 17.4, "rao_go" if False else "rao", gap=((11, 15.4),))
    d.dat("cui", 5.2, 13.6)
    d.dat("cui", 5.6, 15.4)
    d.dat("bui_vang", 20.6, 16.6)
    # ---- the miners, stone about them
    d.nha("nha_mo", 26, 15.2, "nha_mo")
    d.rao(22.4, 9.6, 22.4, 16.8, "rao_ong")
    d.rao(30.4, 9.6, 30.4, 16.8, "rao_ong")
    d.rao(22.4, 17.4, 30.4, 17.4, "rao_ong", gap=((24, 28),))
    d.hoa("vang", 28.8, 16.8, "_nho")
    # ---- the potters, their ware set out to dry
    d.san(39.6, 13.6, 14, 3.2, "gach", o=10)
    d.nha("lo_gom", 46, 14.8, "lo_gom")
    d.rao(38.4, 17.4, 56, 17.4, "rao_tre", gap=((44, 48), (49, 51)))
    d.rao(56, 9.4, 56, 17, "rao_tre")
    d.dat("chau0", 40.4, 15.8)
    d.dat("chau1", 41.8, 16)
    d.dat("chau2", 53.4, 15.8)
    d.dat("chau3", 54.6, 16.2)
    # ---- the beekeeper among his flowers
    d.nha("nha_ong", 11.3, 32.2, "nha_ong")
    d.rao(5.6, 33.4, 18, 33.4, "rao_tigon", gap=((9.6, 13),))
    d.rao(18, 26.4, 18, 33, "rao_tigon")
    for x, y in ((3.4, 35), (3.4, 37.6), (6.4, 36.4), (6.4, 39), (9.4, 38), (9.4, 40.6)):
        d.dat("to_ong", x, y)
    d.hoa("tim", 14.4, 38.4)
    d.hoa("vang", 14.4, 40.6)
    d.hoa("tron", 14.4, 42.8)
    d.hoa("lam", 3.6, 42)
    d.hoa("hong", 8.4, 44.6)
    # ---- the puppeteers and their stage in the water
    d.san(37.6, 31.4, 13, 2)
    d.nha("nha_roi", 44, 32, "nha_roi")
    d.rao(37, 26, 37, 31.4, "rao_hoa")
    d.rao(51.4, 26, 51.4, 31.4, "rao_hoa")
    d.dat("cay_dao1", 38.8, 29.8)
    d.nha("thuy_dinh", 54.2, 43)
    d.dat("cay_lieu", 47.4, 38.6)
    d.dat("cay_lieu", 61.4, 38)
    for x in (47.6, 52, 56.4):
        d.dat("ghe_dai", x, 47.8)
    d.dat("bui_cam", 49.8, 48)
    d.dat("bui_cam", 58.8, 48)
    d.dat("sen", 50, 44.4)
    d.dat("lasen", 58.8, 44)
    d.dat("lasen", 49.6, 41)
    # ---- the rice
    d.lua(2, 22, 8, 4)
    d.lua(11.4, 22, 8, 4)
    d.lua(20.8, 22, 8, 4)
    d.lua(20.8, 27.6, 8, 4)
    d.diem(ruong1=(10.7, 21.6, "xuong"), ruong2=(20.1, 21.6, "xuong"), ruong3=(19.6, 28.4, "phai"))
    d.dat("bu_nhin", 30, 26.8)
    # ---- the old well
    d.san(34.6, 25.4, 5, 3.4, "lat")
    d.dat("gieng", 36.6, 26.4)
    d.dat("ghe_dai", 40, 24.2) if False else None
    d.dat("cay_dai", 40.2, 25.4)
    d.dat("da_to0", 58.6, 13)
    d.dat("da_to1", 60.4, 15)
    d.dat("cot_den", 30, 21.6)
    d.dat("cot_den", 38, 21.4)
    d.dat("cot_den", 30, 36.8)
    d.dat("cot_den", 57.6, 21.6)
    d.dat("bien_duong", 38.4, 5.8)
    d.dong_co([(19, 37, 11.4, 9)])
    d.dong_co([(42, 21.8, 20, 3.2)])
    d.rung(18.6, 45, 11.6, 5, 4, CAY, 2.8)
    d.rung(35, 21.4, 7, 3, 2, CAY, 3)
    d.rung(0, 44.6, 18, 6, 9, CAY, 2.6)
    d.rung(34, 36.4, 11.4, 13, 9, CAY, 2.8)
    d.rung(53, 25.6, 9, 10, 8, CAY, 2.6)
    d.rung(0, 0, 26, 4, 10, RAM, 2.4)
    d.rung(41, 0, 25, 3, 9, RAM, 2.4)
    d.rung(56.8, 7, 9, 10, 4, CAY, 2.6)
    d.rung(0, 8, 5, 9, 4, CAY, 2.6)
    d.rung(0, 27.4, 5, 6, 3, CAY, 2.6)
    d.rung(41, 7.6, 14, 3, 0, CAY)
    d.rai(60, HOA)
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
        vuon_hoa=(5.4, 43.2),
        phoi_gom=(49.4, 16.6),
        cho_choi1=(38.4, 28.4),
        cho_choi2=(41.6, 28),
        sau_xuong=(20, 18.4),
        nga_ba=(33.6, 21.4),
    )
    d.vung["ao"] = [47, 37, 14, 10]
    return d


@ban
def lang_giua():
    d = Dat("lang_giua", "Làng Giữa", 96, 66, 17)
    # ---- water first: the lotus pond in the south-east, a rill along the eastern gardens
    d.nuoc(m=d.net([(87.4, 53.4, 2.6), (88.6, 56.2, 3.3), (90.4, 55, 2.6)], 10, 3), da="xam", sau=30)
    d.vung["ho_sen"] = [84, 50, 9, 9]
    # ---- lanes: brick through the middle, earth to the outlying doors, flagstones inside the gardens
    d.duong([(6.5, 12.6, 2.2, 19), (10, 56.6, 40, 2.2), (48, 56.6, 33, 2.2), (10, 46, 2.2, 12), (80, 46, 2.2, 13)])
    d.duong(
        [
            (0, 30, 96, 2.8),
            (59, 28, 4, 3),
            (60, -1, 2.4, 19),
            (59, 16.6, 27, 2.2),
            (83.4, 16, 2.2, 15),
            (47.4, 31, 2.8, 36),
            (10, 45.6, 78, 2.4),
            (37, 27, 24, 5),
        ],
        kieu="gach",
    )
    d.duong([(20.9, 13.2, 2.2, 17.6), (32.5, 13, 2.2, 7.4), (32.5, 18.4, 6, 2), (68.6, 13, 2.2, 4.6), (13.3, 27.6, 2.2, 3), (65, 27.4, 2.2, 3), (81, 43, 2.2, 3.2), (12, 42.8, 2.2, 3.2)], kieu="lat", r=5)
    d.san(37, 16.6, 24, 13.6, "gach", (48.8, 23.4, 4.4))
    d.san(46.6, 14.4, 4.6, 3, "gach")
    d.san(24, 40.6, 20.4, 4.4)  # under the banyan
    d.san(69.6, 55, 11.6, 6.4, "nghieng")  # before the stage
    # ---- the shrine
    d.san(3.4, 11.6, 8.6, 5.4, "lat")
    d.nha("den_lang", 7.6, 13.6, "den_lang")
    d.rao(1.4, 17.6, 14.4, 17.6, "rao_gach", gap=((5.6, 9.6),))
    d.cong("cong_gach", 7.6, 17.7)
    d.rao(14.6, 8, 14.6, 17.2, "rao_gach")
    d.dat("cay_dai", 2.4, 16.4)
    d.dat("cay_dai", 12.8, 16.6)
    d.dat("mieu", 11.8, 20.4)
    d.dat("chau3", 4.4, 15)
    d.dat("chau3", 10.8, 15)
    # ---- the mayor
    d.san(17, 13, 10, 3.4, "gach")
    d.nha("nha_truong_lang", 22, 13.8, "nha_truong_lang")
    d.rao(15.6, 17.4, 28.6, 17.4, "rao_hoa", gap=((20, 24),))
    d.rao(28.4, 9, 28.4, 17, "rao_hoa")
    d.cong("cong_go", 22, 17.5)
    d.dat("cay_cau", 16.6, 14.8)
    d.dat("cay_cau", 27.4, 14.8)
    d.dat("chum_nuoc", 26.4, 15.8)
    d.dat("ban_tra", 17.6, 16.4)
    # ---- the communal hall and its two old trees
    d.nha("dinh_lang", 48.9, 15.4, "dinh_lang")
    for x in (39.4, 58.4):
        d.dat("chau3", x, 17.6)
        d.dat("cay_dai", x, 14.8)
    d.dat("bui_hong", 41, 17.2)
    d.dat("bui_hong", 57, 17.2)
    # ---- the library, white pickets and roses
    d.nha("thu_vien", 69.7, 13.8, "thu_vien")
    d.rao(63.6, 16, 76, 16, "rao_trang", gap=((68, 71.4),))
    d.rao(63.4, 8, 63.4, 15.6, "rao_trang")
    d.rao(76, 8, 76, 15.6, "rao_trang")
    d.hoa("hong", 66, 15.4)
    d.hoa("lam", 73.4, 15.4)
    d.dat("cay_dao0", 65, 10.4)
    d.dat("ghe_dai", 74.2, 13)
    # ---- the rich house: hedges cut with a rule, a round bed, urns
    d.san(78.6, 16, 12, 1.4, "gach")
    d.nha("nha_hao", 84.5, 17, "nha_hao")
    d.rao(77.6, 19.8, 92.6, 19.8, "rao_cay", gap=((82.6, 86.4),))
    d.rao(92.4, 9, 92.4, 19.4, "rao_cay")
    d.dat("bon_tron", 79.6, 22.6)
    d.dat("bon_tron", 89.8, 22.6)
    d.dat("cay_cau", 77.6, 15)
    d.dat("cay_cau", 91.6, 15)
    # ---- the tavern, tables of stone outside, its kitchen garden behind bamboo
    d.san(8.8, 27.4, 12, 2.2)
    d.nha("quan_ba_noi", 14.4, 28.2, "quan_ba_noi")
    d.dat("ban_tra", 26, 29)
    d.dat("ban_tra", 30.6, 29)
    d.dat("cot_den", 24.2, 28.8)
    d.lo(24.4, 19.4, 11.2, 7.6, "rao_tre", ((29, 31),))
    d.cong("cong_tre", 30, 27.1)
    d.hoa("rau", 27.2, 22.2)
    d.hoa("rau", 32.8, 22.2)
    d.hoa("rau", 27.2, 24.6)
    d.hoa("rau", 32.8, 24.6)
    d.dat("gian_bau", 26.8, 27) if False else None
    d.dat("bu_nhin", 30, 22.6)
    # ---- the shop
    d.nha("tap_hoa", 66.1, 28, "tap_hoa")
    d.dat("gio_qua", 72, 28.6)
    d.dat("xe_hoa", 59.4, 26.4) if False else None
    # ---- the public garden between the shop and the rich house
    d.duong([(73.4, 24.2, 9.6, 1.6), (77, 22, 1.8, 8.6)], kieu="lat", r=4)
    d.hoa("tron", 74.6, 22.8)
    d.hoa("tim", 74.6, 28.4)
    d.hoa("vang", 81, 28.4)
    d.dat("gian_hoa", 74.2, 20.4) if False else None
    d.dat("ghe_dai", 81.2, 23.8)
    d.dat("cay_lang", 72, 25.4)
    d.dat("bui_cam", 79.6, 26.6)
    d.dat("bui_cam", 76, 26.6)
    # ---- the grove and a hidden bench in the far east
    d.dat("ghe_dai", 91, 27.6)
    d.dat("bui_vang", 88.4, 28)
    d.dat("bui_vang", 93.6, 28)
    # ---- the banyan and the tea stall
    d.dat("cay_da", 38.6, 41.6)
    d.nha("nha_ba_voi", 28.4, 41.4, "nha_ba_voi")
    d.dat("ghe_dai", 36.4, 43.2)
    d.dat("ghe_dai", 41.6, 43.2)
    d.dat("chum_nuoc", 25, 42)
    d.dat("coi_da", 33.6, 40.4)
    d.rao(23.4, 45, 45.4, 45, "rao_cay", gap=((30, 34), (38, 41)))
    d.dat("bui_hong", 24.6, 38.8)
    d.dat("cay_chuoi", 23.2, 37.4)
    # ---- the post office, blue pickets
    d.nha("buu_tram", 13.1, 43.6, "buu_tram")
    d.rao(8.6, 45, 21.4, 45, "rao_xanh", gap=((11.4, 14.8),))
    d.rao(8.6, 37.4, 8.6, 44.6, "rao_xanh")
    d.rao(21.4, 37.4, 21.4, 44.6, "rao_xanh")
    d.dat("to_chim", 19.4, 43.4)
    d.hoa("vang", 10, 44.4, "_nho")
    d.hoa("lam", 17.4, 44.6, "_nho")
    d.dat("xe_dap", 19.6, 40)
    d.dat("cay_khe", 10, 38.4)
    # ---- the clinic, herbs in raised beds
    d.nha("phong_kham", 82.1, 43.8, "phong_kham")
    d.rao(77.4, 45, 94.4, 45, "rao_trang", gap=((80.6, 84),))
    d.rao(77.4, 37, 77.4, 44.6, "rao_trang")
    d.rao(94.4, 37, 94.4, 44.6, "rao_trang")
    d.hoa("thuoc", 91.4, 40)
    d.hoa("thuoc", 91.4, 42.4)
    d.hoa("tim", 91.4, 44.6) if False else None
    d.dat("cay_dao1", 79, 39.6)
    d.dat("bon_da", 89.4, 44.2)
    # ---- the southern row: their backs to the second road, their doors on the lane
    d.nha("nha_que", 14.4, 56.8, "nha_que")
    d.rao(8, 58.6, 21, 58.6, "rao_tigon", gap=((12.6, 16.2),)) if False else None
    d.rao(12.6, 49.4, 21, 49.4, "rao_tigon")
    d.rao(21, 49.8, 21, 56, "rao_tigon")
    d.hoa("tim", 19, 56.2, "_nho")
    d.dat("cay_lang", 19, 53.4)
    d.dat("day_phoi", 18.8, 51.8) if False else None
    d.nha("tiem_toc", 28.7, 56.8, "tiem_toc")
    d.rao(23.6, 49.4, 37, 49.4, "rao_trang")
    d.rao(23.6, 49.8, 23.6, 56, "rao_trang")
    d.rao(36.8, 49.8, 36.8, 56, "rao_trang")
    d.hoa("hong", 34.6, 56.2, "_nho", 1)
    d.dat("bui_hong", 25.2, 56.2)
    d.dat("day_phoi", 34, 52.8)
    d.nha("nha_det", 61.6, 56.8, "nha_det")
    d.rao(53, 49.4, 69, 49.4, "rao_hoa")
    d.rao(53, 49.8, 53, 56, "rao_hoa")
    d.dat("cay_dau", 55, 53)
    d.dat("cay_dau", 55, 55.4)
    d.dat("chum_nuoc", 56.4, 56.2)
    d.nha("rap_hat", 75.1, 55.4)
    d.rao(69, 48.8, 80, 48.8, "rao_cay") if False else None
    # ---- a small green for children
    d.san(39, 51, 7, 4.4)
    d.dat("cay_phuong", 42.4, 51.8)
    d.dat("ghe_dai", 40.4, 55.4)
    d.hoa("tron", 44.4, 50.2, "_nho") if False else None
    # ---- the village gate, where one comes up from the landing
    a, cx, sn = NHA["cong_lang"]
    h, w = a.shape[:2]
    d.vat.append(["@cong_lang", int(48.8 * T) - w // 2, int(62.2 * T) - h, w, h])
    d.khoa(48.8 * T - 60, 61 * T, 30, 18)
    d.khoa(48.8 * T + 30, 61 * T, 30, 18)
    d.busy[56 * T : 63 * T, int(44 * T) : int(54 * T)] = True
    for x, y in ((36.2, 19.6), (61.6, 20.4), (36.2, 29), (61.6, 26.6), (45.8, 35.6), (52, 35.6), (45.8, 48.8), (52, 55.6), (72.4, 29.2), (86.8, 29.4), (22.6, 45), (58, 45), (70, 45), (4.4, 29.4), (92.6, 33.8), (12.6, 33.8), (30, 33.8), (76.2, 49)):
        d.dat("cot_den", x, y)
    d.dat("bang_tin", 55.6, 20.2)
    d.dat("cot_co", 41.4, 18.4, (12, 8))
    d.dat("gieng", 76, 34.6)
    d.dat("bien_duong", 63.4, 5)
    d.dat("bien_duong", 90.4, 29.2)
    d.dat("bien_duong", 45.4, 64.6)
    d.dat("ghe_dai", 41.8, 28.6)
    d.dat("ghe_dai", 56, 28.6)
    # ---- by the pond
    d.dat("cay_lieu", 84.8, 51.4)
    d.dat("cay_lieu", 92.6, 60.2)
    for x, y in ((87, 54.4), (90, 55.6), (88.6, 57.6)):
        d.dat("sen", x, y)
    for x, y in ((88.6, 53.6), (86.6, 56.6), (90.4, 57.2)):
        d.dat("lasen", x, y)
    d.dat("lau", 85.4, 58)
    d.dat("lau", 92.2, 53.6)
    d.dat("ghe_dai", 86, 62.2)
    # ---- tall grass and trees hold the village together
    d.dong_co([(-2, 34.6, 8.6, 10)])
    d.dong_co([(-2, 60.6, 30, 8), (-2, 47, 9.6, 16)])
    d.dong_co([(54.6, 60.6, 13, 8)])
    d.dong_co([(82.6, 62.6, 16, 6)])
    d.rung(0, 0, 58, 6.4, 24, CAY, 2.6)
    d.rung(63, 0, 33, 6.4, 13, CAY, 2.6)
    d.rung(29, 6, 11, 6, 3, CAY, 2.8)
    d.rung(0, 19, 6, 9.6, 5, CAY, 2.6)
    d.rung(9.6, 21, 1, 1, 0, CAY, 3)
    d.rung(0, 45, 9, 3, 2, CAY, 2.6)
    d.rung(22, 34, 22, 3, 6, CAY, 2.8)
    d.rung(53, 34, 23, 11, 13, CAY, 3)
    d.rung(88, 32.6, 8, 4, 3, CAY, 2.6)
    d.rung(88, 20.6, 8, 6.6, 4, CAY, 2.6)
    d.rung(28, 58.6, 17, 7.4, 9, CAY, 2.6)
    d.rung(53, 58.6, 16, 3, 4, CAY, 2.8)
    d.rung(68, 61, 15, 5, 7, CAY, 2.6)
    d.rung(37.6, 48.4, 9, 2.4, 1, CAY, 3)
    d.rung(93, 0, 3, 30, 5, CAY, 2.6)
    d.rung(10, 59, 18, 6, 6, BUI, 3)
    d.rung(15, 34, 8, 3, 3, BUI, 2)
    d.rai(60, HOA)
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
        ho_sen=(83.6, 55, "phai"),
        ho_sen2=(88.4, 60.8, "len"),
        hang_nuoc=(34.6, 42.8, "phai"),
        nga_tu=(48.8, 47, "xuong"),
        cong=(10.6, 32),
        sau_dinh=(58.4, 12.8),
        hien_quan=(20.6, 29.4),
        ghe_san1=(41.8, 29.4, "xuong"),
        ghe_san2=(56, 29.4, "xuong"),
        cho_choi1=(41, 53.6),
        cho_choi2=(44, 53.8),
        truoc_nha_hao=(80, 18.4),
        rao_tin=(45, 24),
        xa=(42.8, 20.4, "xuong"),
        dien1=(73, 57, "xuong"),
        dien2=(75.1, 57.3, "xuong"),
        dien3=(77.2, 57, "xuong"),
    )
    d.vung["san_dinh"] = [37, 17, 24, 13]
    d.don(28.8, 5, 9.6, 8.6)
    d.diem(nha_khach=(33.6, 13.4), sap_minh=(47.6, 24.4, "xuong"), khach_cho=(47.6, 26.6, "len"), sap1=(37.0, 25.1, "xuong"), sap2=(41.3, 25.1, "xuong"), sap3=(54.0, 25.1, "xuong"))
    return d


@ban
def doi_che():
    d = Dat("doi_che", "Đồi Chè", 60, 50, 23)
    d.vach([(-2, -3, 64, 8), (34, 4, 28, 8.4)], 2.4)

    d.duong(None, m=d.net([(-1, 25.1, 1.1), (12, 25, 1.1), (29.6, 25.1, 1.1), (45, 25, 1.1), (57, 25.3, 1.1)], 3, 1) | d.net([(29.7, 8.6, 1.1), (29.2, 17, 1.1), (29.7, 25, 1.1), (30.2, 35, 1.1), (29.7, 46, 1.1)], 3, 2) | d.mask([(44, 20, 2.2, 5)], 6))
    d.duong([(44, 15, 2.2, 5.6)], kieu="lat", r=5)
    d.duong([(39, 9.4, 13, 1.8), (43.8, 9.6, 2.2, 3)], kieu="lat", r=5)
    d.bac(43.6, 12.2, 2.6, 2.7)
    # ---- the tea house, its yard and its stream of roof water
    d.san(37.4, 19.8, 14.4, 3)
    d.nha("nha_che", 45.1, 20.6, "nha_che")
    d.rao(36.4, 23.4, 54, 23.4, "rao_tre", gap=((43.4, 46.8),))
    d.rao(36.4, 17, 36.4, 23, "rao_tre")
    d.cong("cong_tre", 45.1, 23.5)
    d.dat("ban_tra", 40, 22.6)
    d.dat("bon_da", 50.6, 21.6)
    d.dat("cay_dao0", 34.6, 21.6)
    d.dat("cay_dao1", 53.6, 22)
    d.dat("cay_cau", 37.8, 18.6)
    d.dat("cay_chuoi", 53.4, 17.4)
    d.hoa("hong", 39.4, 16.4)
    # ---- rows of tea, bending with the hill
    for y0, y1, x0, x1, ph in ((8.8, 22.6, 2, 27, 0), (28.4, 46.6, 2, 27, 5), (28.4, 46.6, 33, 58, 9)):
        y = y0
        while y < y1:
            x = x0
            while x < x1 - 2.9:
                X = x + 1.5
                Y = y + 0.9 + 0.55 * math.sin(X * 0.24 + ph * 0.2)
                if Y < y1 + 0.6:
                    d.dat("che", X, Y, (46, 9))
                x += 3
            y += 2.3
    for x, y in ((6, 27.6), (20.4, 27.6), (38, 27.8), (52, 27.8)):
        d.dat("cay_non1", x, y + 0.1)
    for x, y in ((13, 8.6), (24.4, 47.6), (35, 47.4)):
        d.dat("cay_lang", x, y)
    d.dat("ghe_dai", 32.8, 22.6)
    d.dat("cot_den", 31.6, 22.8)
    d.dat("cot_den", 32, 28.2)
    d.dat("bien_duong", 2.6, 23.2)
    d.dat("ghe_dai", 40, 8.6)
    d.dat("gio_qua", 32.6, 34)
    d.dat("bui_cam", 37, 9)
    d.dat("bui_vang", 32.8, 30.4)
    d.rung(0, 0, 60, 4.4, 24, RAM, 2.4)
    d.rung(34, 5, 26, 3.6, 7, RAM, 2.6)
    d.rung(55.6, 14.6, 4, 8, 3, CAY, 2.6)
    d.rung(0, 47.8, 60, 2.2, 10, CAY, 3)
    d.rung(58, 26, 2, 22, 5, CAY, 3)
    d.rai(50, HOA)
    d.loi(0, 23.2, 0.6, 4, "lang_giua", "tu_doi_che")
    d.diem(
        tu_lang_giua=(1.6, 25.4, "phai"),
        hai_che1=(27.7, 14, "trai"),
        hai_che2=(32, 33, "phai"),
        hai_che3=(28, 38, "trai"),
        ghe=(32.8, 23.4, "xuong"),
        ngam=(40, 9.4, "xuong"),
        san_che=(48.4, 22.4),
        cuoi=(55.6, 25.2, "trai"),
    )
    d.don(46.6, 3.6, 10.8, 7.6)
    d.diem(nghi_che=(52, 10.8))
    d.vung["nen"] = [48, 5, 8, 6.2]
    return d


@ban
def rung():
    d = Dat("rung", "Rừng Già", 62, 58, 29)
    d.vach([(-2, -3, 28, 11)], 3.0)
    ho = d.net([(10, 18.4, 4.0), (12.8, 19.4, 5.4), (15.4, 20.4, 4.2)], 10, 1)
    d.nuoc(m=ho | d.mask([(10.6, 10.6, 4.8, 6)], 4), da="xam", sau=36, lon=(10, 17))
    d.extra["thac"] = [[int(10.8 * T), int(7.8 * T), 70, 58]]
    d.duong(
        None,
        m=d.net([(19, 26.6, 1.1), (30, 27.4, 1.1), (38, 26.6, 1.1), (47, 27.4, 1.1), (63, 27.1, 1.1)], 5, 2)
        | d.net([(45, 16, 1.1), (45.6, 22, 1.1), (45.1, 27, 1.1)], 4, 3)
        | d.net([(31, 27, 1.1), (30, 34, 1.1), (32, 41, 1.1), (29, 47, 1.1), (14, 47.2, 1.1)], 5, 4)
        | d.net([(21.4, 23, 1.0), (21.4, 26.6, 1.1), (13, 26.4, 1.0)], 4, 5),
    )
    # ---- the ranger
    d.san(39.6, 16.6, 12, 2.6)
    d.nha("nha_rung", 45.1, 17.4, "nha_rung")
    d.rao(38, 20, 53, 20, "rao", gap=((43.4, 47),))
    d.rao(38, 12, 38, 19.6, "rao")
    d.rao(53, 12, 53, 19.6, "rao")
    d.dat("cui", 50.8, 18.6)
    d.dat("cui", 40.4, 18.8)
    d.hoa("tim", 48.6, 19.6, "_nho")
    # ---- the banyan with a door among its roots
    d.san(8, 45.4, 11, 2.4)
    d.dat("cay_da", 13, 45.4)
    d.cua.append([13 * T - 8, int(45.4 * T) - 12, 16, 10, "nha_ti_hon", "cua", 0])
    d.cho["nha_ti_hon"] = [13 * T, int(46.6 * T), "xuong"]
    d.mo(13 * T - 8, int(45.4 * T) - 16, 16, 18)
    for i in range(9):  # a ring of toadstools before it
        an = math.pi * (0.06 + i / 8 * 0.88)
        d.dat("nam0" if i % 2 else "nam1", 13 + 4.6 * math.cos(an), 46.4 + 2.2 * math.sin(an))
    # ---- the spring
    for x, y in ((9.6, 18), (15.6, 21.8), (11.4, 22.4)):
        d.dat("lasen", x, y)
    d.dat("sen", 15, 19.4)
    d.dat("lau", 8, 22.6)
    d.dat("lau", 18.4, 18)
    d.dat("da_to0", 5, 25.6)
    d.dat("cay_lieu", 21.4, 18.4)
    d.dat("bui_cam", 7, 26.8)
    d.dat("bui_cam", 18.6, 25.2)
    d.dat("mieu", 24.4, 25.6)
    d.canh_hoa([(23.4, 14.6, 8, 5)], "cdab", 2)
    # ---- things to find along the way
    d.dat("than_go", 36.4, 30.4)
    d.dat("than_go", 24, 43.6)
    d.dat("than_go", 54, 25)
    for x, y in ((36, 24.8), (28, 31), (34.4, 38), (27, 40.4), (50, 30), (57, 25)):
        d.dat("nam0", x, y)
    for x, y in ((27.4, 25), (41, 30.4), (33.6, 44.6), (26, 36), (20, 49.6), (52.6, 24.4), (58, 30)):
        d.dat("duong_xi", x, y)
    d.dat("gocay", 34, 33.4)
    d.dat("gocay", 27, 34)
    d.dat("bien_duong", 58.4, 25)
    d.dat("ghe_dai", 38, 24.8)
    d.dong_co([(54, 29.4, 12, 7)])
    d.dong_co([(35, 49, 14, 6)])
    d.rung(0, 0, 25, 6.6, 16, RAM, 2.0)
    d.rung(26, 0, 36, 10, 36, RAM, 2.1)
    d.rung(24, 9.6, 13, 15, 9, RAM, 2.4)
    d.rung(54, 9, 8, 14, 9, RAM, 2.2)
    d.rung(33.6, 29.6, 28, 28, 58, RAM, 2.2)
    d.rung(0, 28.4, 28, 11, 26, RAM, 2.2)
    d.rung(0, 49.4, 32, 8.6, 24, RAM, 2.2)
    d.rung(0, 11, 5, 14, 6, RAM, 2.2)
    d.rung(0, 39, 7, 9, 5, RAM, 2.2)
    d.rung(20, 38, 8, 7, 5, RAM, 2.4)
    d.rung(24, 29, 36, 26, 8, BUI, 3)
    d.rai(90, ("co1", "co2", "hoa_dai", "duong_xi"))
    d.loi(61.4, 25.2, 0.6, 3.8, "xom_tren", "tu_rung")
    d.diem(
        tu_xom_tren=(60.2, 27.2, "trai"),
        suoi=(13, 26, "len"),
        ghe=(38, 25.6, "xuong"),
        sau1=(30.4, 36),
        sau2=(31, 44),
        hai1=(40, 28.6),
        hai2=(24.6, 28.2),
        bo_suoi=(20.2, 24.4, "trai"),
    )
    d.vung["suoi"] = [6, 13, 14, 12]
    return d


@ban
def nui():
    d = Dat("nui", "Núi Heo May", 66, 62, 31)
    d.vach([(-2, -3, 70, 6.8)], 3.2, True)
    d.vach([(-2, 7.4, 17, 7), (16.4, 7.4, 52, 4)], 3.2, True)
    lk = d.net([(47, 30.4, 5.4), (52, 32.2, 8.2), (57, 33.4, 6.4)], 11, 1)
    dao = d.net([(49.4, 31.2, 3.0), (52, 31.6, 4.0), (54.4, 31.2, 3.0)], 5, 2)
    d.nuoc(m=lk & ~dao, da="xam", sau=40, lon=(10, 17))
    d.kind[dao & lk] = "g"
    suoi = d.net([(20.8, 16, 3.2), (20.6, 21, 3.0), (20.4, 26, 1.9), (21, 34, 1.9), (20.4, 41, 2.0), (21, 50, 2.0), (20.6, 64, 2.1)], 6, 3)
    suoi[int(39 * T) : int(43 * T), int(18.4 * T) : int(22.8 * T)] = True
    d.nuoc(m=suoi, da="xam", hut=0.28, sau=26, lon=(8, 15))
    d.extra["thac"] = [[int(18.2 * T), int(11.2 * T), 84, 60]]
    d.duong(
        None,
        m=d.net([(14.1, 22.6, 1.1), (13.8, 32, 1.1), (14.4, 41, 1.1), (13.8, 50, 1.1), (14.1, 64, 1.1)], 4, 4)
        | d.net([(4.6, 22.8, 1.1), (10, 22.5, 1.1), (16.6, 22.8, 1.0)], 3, 5)
        | d.net([(14, 41.1, 1.1), (24, 41.1, 1.1), (32, 41.2, 1.1), (38, 41.6, 1.1), (40, 45.4, 1.1), (50, 45.6, 1.1), (50.2, 52, 1.1), (50, 64, 1.1)], 4, 6)
        | d.net([(31.2, 41, 1.1), (31.6, 34, 1.1), (30.8, 27, 1.1), (31.2, 19.4, 1.1)], 4, 7)
        | d.net([(27.6, 18.6, 1.0), (31, 18.7, 1.1), (34.4, 18.8, 1.0)], 3, 8),
    )
    d.van(17.4, 39.6, 6.4, 3)
    d.nha("cua_mo", 8.2, 20.8, "mo_thac")
    d.nha("cua_mo", 51.8, 33.4, "mo_ho")
    # ---- the hot spring, screened with bamboo
    d.dat("suoi_nong", 36.4, 21)
    d.rao(32.6, 15.6, 40.6, 15.6, "rao_tre")
    d.rao(40.6, 16.2, 40.6, 20.6, "rao_tre")
    d.dat("bui_cam", 41.8, 21.4)
    d.dat("cay_dao1", 42.8, 19.4)
    d.dat("cot_den", 28.6, 21.2)
    d.dat("ghe_dai", 28.4, 23.4)
    # ---- stones, tarn plants, flowers of the heights
    for x, y in ((3, 20.8), (14.2, 20.4), (62.6, 24), (40.2, 25), (63.4, 39), (56, 45.4), (26.4, 29.6), (26, 47), (17.4, 30.4)):
        d.dat("da_to0" if int(x) % 2 else "da_to1", x, y)
    for x, y in ((43.4, 37.6), (60.6, 27.4), (42.6, 28.4), (23.4, 30), (17.8, 46)):
        d.dat("lau", x, y)
    d.dat("lasen", 45.6, 28.6)
    d.dat("lasen", 58.4, 36)
    d.dat("cay_thong1", 47.4, 31.4)
    d.dat("bui2", 56.4, 32.4)
    d.canh_hoa([(24.4, 31.4, 5, 7)], "cd", 2)
    d.canh_hoa([(53.6, 50.4, 9, 5)], "bdc", 2)
    d.dat("bien_duong", 16.2, 38.4)
    d.dat("bien_duong", 47.6, 48.4)
    d.dat("than_go", 35, 44.6)
    d.dat("choi", 57.4, 49.4) if False else None
    d.rung(0, 0, 66, 3.2, 22, ("cay_thong0", "cay_thong1"), 2.4)
    d.rung(0, 7.8, 14, 5, 7, ("cay_thong0", "cay_thong1"), 2.4)
    d.rung(26, 7.6, 40, 2.8, 12, ("cay_thong0", "cay_thong1"), 2.6)
    d.rung(0, 25, 12, 36, 30, RAM, 2.3)
    d.rung(24, 23.4, 5, 8, 2, RAM, 2.6)
    d.rung(33.8, 24, 5.6, 15, 7, RAM, 2.5)
    d.rung(24.4, 44.6, 12.6, 17, 15, RAM, 2.4)
    d.rung(37, 48, 11, 13, 9, RAM, 2.6)
    d.rung(53, 56, 13, 6, 8, RAM, 2.4)
    d.rung(43.4, 15.4, 22, 7, 9, RAM, 2.6)
    d.rung(63, 26, 3, 34, 9, RAM, 2.3)
    d.rai(80, ("co1", "co2", "hoa_dai", "danho", "duong_xi"))
    d.loi(12.2, 61.4, 4, 0.6, "xom_tren", "tu_nui")
    d.loi(48.2, 61.4, 4, 0.6, "lang_giua", "tu_nui")
    d.diem(
        tu_xom_tren=(14.1, 60.2, "len"),
        tu_lang_giua=(50.1, 60.2, "len"),
        suoi_nong=(36.4, 21.9, "len"),
        ke_deo=(29.1, 15.9, "len"),
        ke_canh=(26.6, 16.1, "phai"),
        ho=(41, 33.4, "phai"),
        ho2=(50, 43.6, "len"),
        thac=(24.8, 20.6, "trai"),
        mo=(10.4, 22.8),
        ghe=(28.4, 24.2, "xuong"),
        dinh_nui=(31.4, 18.8),
        sau_ho=(59.6, 43.4),
    )
    d.vung["ho"] = [41, 23, 22, 19]
    d.vung["thac"] = [17, 15, 8, 10]
    q = ran(lk & ~dao, d.seed, 0.2, 0.2)

    def bang_(a, m):
        if m == 3:  # the lake freezes over
            yy, xx = np.mgrid[0 : a.shape[0], 0 : a.shape[1]]
            a = a.copy()
            z = lk & ~dao
            a[z] = C("#c4e6f8")
            a[z & (noise(d.p.h, d.p.w, 40, 5, 2) > 0.6)] = C("#d8f0fc")
            a[z & ((xx * 2 + yy) % 61 < 2)] = C("#eefaff")
            a[z & ((xx - yy * 2) % 97 < 2)] = C("#a4d0ec")
            a[z & ~sh(z, 0, 3)] = C("#93bcdc")
        return a

    d.them_mua = bang_
    d.vung["bang"] = [41, 23, 22, 19]
    d.don(41, 13, 9.4, 10)
    d.diem(nghi_nui=(45.4, 21.4))
    d.vung["nen"] = [41.8, 15.6, 7.6, 6.2]  # where a lodge may go up: nothing grows there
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
    d.duong([(35.6, -1, 2.6, 21), (15, 13, 44, 2)], kieu="gach")
    d.duong([(15.4, 11.6, 2, 2.4), (55.6, 11.6, 2, 2.4)], kieu="lat", r=4)
    d.van(35, 25.4, 4, 13.4, True)
    d.van(30, 38.4, 14, 3)
    d.van(59, 25.6, 2.6, 9, True)
    # ---- the ferryman
    d.nha("nha_chai", 16.4, 12.4, "nha_chai")
    d.rao(9.6, 6, 9.6, 14.4, "rao_luoi")
    d.rao(22.4, 6, 22.4, 12.4, "rao_luoi")
    d.rao(9.8, 15, 14.8, 15, "rao_luoi")
    d.dat("gia_ca", 25.6, 11.6)
    d.dat("gia_ca", 29.4, 11.6)
    d.hoa("lam", 11.8, 14.2)
    # ---- the net menders
    d.nha("nha_luoi", 56.6, 12.4, "nha_luoi")
    d.rao(50, 6, 50, 12.4, "rao_luoi")
    d.rao(63.6, 6, 63.6, 14.4, "rao_luoi")
    d.rao(58.8, 15, 63.8, 15, "rao_luoi")
    d.dat("chai_luoi", 46.4, 12)
    d.dat("cay_chuoi", 61.6, 11)
    d.hoa("vang", 53, 14.2, "_nho") if False else None
    # ---- between the houses: a green with a pavilion that looks out to sea
    d.dat("choi", 43.6, 18.4)
    d.hoa("tron", 32.4, 17.4)
    d.hoa("lam", 40.6, 11.8)
    d.dat("bui_hong", 34, 12.4)
    d.dat("bui_hong", 39.6, 16.4)
    d.dat("cay_dai", 31.8, 11.4) if False else None
    # ---- the strand
    d.dat("thuyen_do", 26, 36.6, (0, 0))
    d.dat("thuyen_xanh", 48.6, 35, (0, 0))
    d.dat("thuyen_luc", 65, 32.6, (0, 0))
    d.dat("thung_chai", 9.6, 26)
    d.dat("thung_chai", 13.6, 25)
    d.dat("thung_chai", 45.6, 26)
    d.dat("chai_luoi", 50, 22.6)
    d.dat("chai_luoi", 62.6, 22.4)
    d.dat("chai_luoi", 24, 22.8)
    d.dat("du_bien", 6.6, 23.4)
    d.dat("du_bien", 67.6, 25.4)
    d.dat("lau_dai_cat", 27, 25.2)
    d.dat("cot_den", 33.6, 23.6)
    d.dat("cot_den", 40.4, 23.6)
    d.dat("cot_den", 34.4, 5)
    d.dat("cot_den", 24, 16.2)
    d.dat("cot_den", 48.6, 16.2)
    d.dat("bien_duong", 40, 6)
    d.dat("ghe_dai", 30.6, 21.6)
    d.dat("ghe_dai", 43.6, 21.6)
    d.dat("da_to0", 3, 27.6)
    d.dat("da_to1", 5.8, 28.6)
    d.dat("da_to0", 71, 28.8)
    for x, y in ((4, 20.8), (20.6, 21.2), (27.2, 20.6), (47, 20.4), (53.8, 21.4), (66, 20.6), (71, 21.6), (1.6, 23.6)):
        d.dat("cay_dua", x, y)
    d.dong_co([(-2, -2, 9, 16)])
    d.dong_co([(67.4, -2, 9, 16)])
    d.rung(7.6, 0, 27, 6.4, 13, CAY, 2.7)
    d.rung(39.6, 0, 27, 6.4, 13, CAY, 2.7)
    d.rung(0, 15, 13, 3.4, 4, CAY, 2.8)
    d.rung(60, 15.4, 14, 3.4, 4, CAY, 2.8)
    d.rung(24, 7, 9, 3, 2, CAY, 3)
    d.rung(17, 16, 14, 2.4, 3, BUI, 3)
    d.rai(40, HOA, 0, 0, 74, 18)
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
        bai3=(9.4, 23.6),
        cau_nho=(60.3, 33, "xuong"),
        thung=(12, 26.4),
        do=(30.8, 39.8, "trai"),
    )
    d.vung["bien"] = [0, 28, 74, 18]
    d.don(8, 14.6, 10, 7.8)
    d.diem(nghi_bien=(12.8, 21.8), ra_dao=(43, 40.2, "phai"))
    d.diem(ghe_la1=(31.1, 40, "trai"), ghe_la2=(38.4, 35.9, "phai"), ghe_ut1=(29.7, 41.2, "trai"), ghe_ut2=(38.4, 37.8, "phai"), do_xa=(36.5, 40.5))  # beside the boats from far away
    d.diem(bai_dua=(42, 27.4, "len"), va_luoi2=(51.9, 23.8, "trai"))
    d.vung["nen"] = [8.6, 16.4, 8.4, 6]
    return d


@ban
def bai_dau():
    """Bãi Dâu, the alluvial flat across the river: mulberries, fields of flowers, a dyke."""
    d = Dat("bai_dau", "Bãi Dâu", 60, 46, 53)
    song = d.net([(0.4, -4, 2.8), (0.2, 8, 3.0), (0.4, 21, 2.9), (0.2, 32, 3.4), (2, 41.4, 4.0), (12, 42.8, 5.0), (30, 43, 5.0), (48, 42.6, 5.2), (64, 43, 5.0)], 7, 1)
    song[int(19 * T) : int(24 * T), : int(3.2 * T)] = True
    d.nuoc(m=song, da="nau", hut=0.38, sau=60, lon=(9, 16))
    d.duong([(2, 20.6, 50, 2.2), (30, 20.6, 2.2, 14), (10, 32.6, 40, 2)])
    d.duong([(18.6, 13.4, 2.2, 8), (41.6, 13.4, 2.2, 8)], kieu="lat", r=5)
    d.van(-0.4, 19.8, 4.2, 3.8)
    # ---- the malt boiler
    d.nha("nha_dau", 19.7, 14, "nha_dau")
    d.rao(14.6, 16.4, 26.8, 16.4, "rao_tigon", gap=((18, 21.4),))
    d.rao(14.6, 9, 14.6, 16, "rao_tigon")
    d.rao(26.8, 9, 26.8, 16, "rao_tigon")
    d.cong("cong_hoa", 19.7, 16.5)
    d.dat("cay_dao0", 25, 13.2)
    d.hoa("hong", 24.4, 15.6)
    # ---- the dyke keeper and his girl
    d.nha("nha_phu", 42.7, 14, "nha_phu")
    d.rao(36.8, 16.4, 49.6, 16.4, "rao_tre", gap=((41, 44.4),))
    d.rao(36.8, 9, 36.8, 16, "rao_tre")
    d.rao(49.6, 9, 49.6, 16, "rao_tre")
    d.dat("day_phoi", 39.4, 11.4) if False else None
    d.dat("cay_dao1", 38.2, 13.4)
    d.hoa("vang", 47.4, 15.6)
    d.dat("xe_hoa", 46.6, 18.8)
    # ---- mulberries in rows
    for y in (25.2, 28.2, 31.2):
        for x in range(7, 28, 3):
            d.dat("cay_dau", x + 0.4, y, (20, 8))
    # ---- the flower fields
    d.canh_hoa([(33.4, 24, 7.6, 7.6)], "ab", 2)
    d.canh_hoa([(43.2, 24, 7.6, 7.6)], "cd", 2)
    d.dat("bu_nhin", 42.1, 28)
    d.dat("choi", 34.6, 38) if False else None
    d.dat("ghe_dai", 33.6, 20)
    d.dat("ghe_dai", 15, 35.8)
    d.dat("cot_den", 28.8, 20.2)
    d.dat("cot_den", 47, 20.2)
    d.dat("cot_den", 28.8, 35.6)
    d.dat("bien_duong", 6.4, 19.8)
    d.dat("thuyen_luc", 40, 43, (0, 0))
    d.dat("chai_luoi", 24.6, 36.4)
    for x, y in ((9, 38.8), (33.4, 38.6), (50.6, 39)):
        d.dat("lau", x, y)
    d.dat("lasen", 15.6, 40.8)
    d.dat("sen", 18.8, 41.6)
    d.dat("sen", 47.4, 41.4)
    d.dat("da_to0", 54.6, 35)
    d.dat("cay_lieu", 7.6, 36.8)
    d.dat("cay_lieu", 45, 36.6)
    d.dat("cay_phuong", 31, 17.6)
    d.dong_co([(52, 24, 11, 9)])
    d.rung(4, 0, 56, 6.6, 34, CAY, 2.6)
    d.rung(4.6, 8, 9, 9, 7, CAY, 2.6)
    d.rung(51.4, 7, 9, 16, 9, CAY, 2.6)
    d.rung(28, 7.4, 8, 8, 4, CAY, 2.6)
    d.rung(52, 33, 8, 4, 3, CAY, 2.6)
    d.rai(80, HOA)
    d.loi(0, 19.6, 0.6, 4.2, "xom_nghe", "tu_bai_dau")
    d.diem(
        tu_xom_nghe=(1.8, 21.8, "phai"),
        hai_dau1=(17.6, 26.4, "len"),
        hai_dau2=(11.6, 32.2, "len"),
        ghe=(33.6, 20.8, "xuong"),
        ghe2=(15, 36.6, "xuong"),
        luong1=(42, 25.8, "trai"),
        luong2=(42, 30.8, "phai"),
        de=(46.8, 35.6, "xuong") if False else (48.6, 35.4, "xuong"),
        bo_song=(36, 36.4, "xuong"),
        choi=(24, 18.4),
        gieng=(27, 18.6),
        truoc=(19.8, 17.6),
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
    d.duong(None, m=d.net([(28.7, 14.6, 1.0), (28.4, 21, 1.0), (28.9, 28, 1.0), (28.7, 35.6, 1.1)], 3, 1) | d.net([(14.6, 22, 1.0), (28, 22.2, 1.0), (43.4, 21.8, 1.0), (43.2, 13.6, 1.0)], 3, 2))
    d.van(27, 34.6, 3.4, 9, True)
    d.nha("hai_dang", 43.2, 13, "hai_dang")
    d.rao(38, 13.8, 41.4, 13.8, "rao_trang")
    d.nha("nha_muoi", 16.4, 20.6, "nha_muoi")
    d.rao(12.4, 20.8, 14.4, 20.8, "rao_luoi") if False else None
    d.hoa("tim", 22.6, 20.2)
    for x, y in ((13, 27), (17.4, 27), (13, 30), (17.4, 30)):
        d.dat("o_muoi", x, y, (52, 26))
    d.dat("thuyen_do", 33.8, 42, (0, 0))
    d.dat("ghe_dai", 33.4, 20.4)
    d.dat("cot_den", 26.4, 20.4)
    d.dat("cot_den", 31, 33.6)
    d.dat("thung_chai", 22.6, 33.4)
    d.dat("chai_luoi", 35.6, 33)
    d.dat("du_bien", 40.6, 34.6)
    d.dat("lau_dai_cat", 18.4, 33.6)
    d.dat("choi", 35.4, 27.6)
    d.hoa("tron", 40.4, 24.6)
    for x, y in ((49.4, 16), (47.6, 10.4), (38, 10), (9, 22)):
        d.dat("da_to0" if int(x) % 2 else "da_to1", x, y)
    for x, y in ((11, 16), (14.6, 12.4), (21, 9.6), (27, 8.4), (33.4, 9.4), (49, 24), (47, 29), (44, 32), (22.8, 30.4), (8.6, 26.4), (34, 14.6), (22.6, 14.4), (40, 19.6)):
        d.dat("cay_dua", x, y)
    d.rung(17, 11, 20, 8, 7, BUI, 3)
    d.rung(20, 24, 7, 5, 3, BUI, 3)
    d.rai(50, HOA, 14, 10, 30, 20)
    d.diem(
        ben=(28.7, 41, "len"),
        ghe=(33.4, 21.2, "xuong"),
        bai1=(22, 34.6),
        bai2=(37.6, 35),
        bai3=(48.6, 20.4, "phai"),
        ruong_muoi=(15.2, 25.4, "xuong"),
        mom=(46.8, 15.6, "phai"),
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
