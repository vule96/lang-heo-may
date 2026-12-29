"""Every room behind a door. Run: phong.py [id ...] -> assets/ban_do/<id>.png + .json, previews /tmp/ph_<id>.png."""

import sys
import json
from do_go import *
import nha_trong as nt
from ve_dat import luu_png, T
import hang

RM = {}
CAO = 4  # tiles of wall. The lists below were drawn up for a wall of three: phong() moves everything down by one.
HOA_ = ("cay_canh", "cay_canha", "cay_canhb", "cay_canhc", "cay_canhd")


def phong(id, ten, w, h, s, t, items, cho=None, ra=None, tham=(), cx=None, mau="#a83c4c", **ex):
    """w x h tiles for a wall of three rows; the bottom row holds the way out."""
    h, cao = h + 1, CAO
    p = Pix("#1c1424", w=w * T, h=h * T)
    X0, X1, Y0, Y1 = 8, w * T - 8, cao * T, h * T - 8
    c = int((cx if cx is not None else w / 2) * T)
    nt.nen_phong(p, s, t, w, h, cao, c, sum(map(ord, id.rstrip("234"))), mau)
    for x, y, a, b, co in tham:
        nt.tham(p, int(x * T), int((y + 1) * T), int(a * T), int(b * T), co)
    chan = np.zeros((h * 2, w * 2), bool)
    chan[: cao * 2] = True
    chan[:, :1] = chan[:, -1:] = True
    chan[-1:] = True
    chan[-1:, int((c - 12) // 8) : int((c + 12) // 8)] = False
    vat = []
    for k, it in enumerate(items):
        n, x, y = it[:3]
        wall = y < 2.8
        y += 0.95 if wall else 1
        if n == "cay_canh":
            n = HOA_[(sum(map(ord, id)) + k * 3) % 5]
        if n == "cua_so" and t in ("xanh", "hong", "trang", "tim"):
            n = "cua_so_trang"
        a = ND[n]
        hh, ww = a.shape[:2]
        X, Y = int(round(x * T - ww / 2)), int(round(y * T - hh))
        if not wall:  # nothing stands in the side walls
            X = min(max(X, X0 + 1), X1 - 1 - ww)
        vat.append([n, X, Y] + ([1] if wall else []))
        d = it[3] if len(it) > 3 else None
        if not wall and d != 0:
            dep = d or (hh - 6 if n.startswith("giuong") else 9 if n.startswith(("ghe", "den_dung", "cay_canh", "chau")) else 13)
            x0, x1 = int(math.floor((X + 3) / 8)), int(math.ceil((X + ww - 3) / 8))
            y1 = int(math.ceil((Y + hh - 1) / 8))
            y0 = int(math.floor((Y + hh - dep) / 8))
            chan[max(0, y0) : y1, max(0, x0) : x1] = True
    q = p.a.astype(np.uint16) >> 3
    p.a[:] = ((q << 3) | (q >> 2)).astype(np.uint8)
    cho = {k: [int(v[0] * T), int((v[1] + 1) * T), v[2] if len(v) > 2 else "xuong"] for k, v in (cho or {}).items()}
    cho.setdefault("cua", [c, Y1 - 6, "len"])
    RM[id] = (
        p,
        dict(
            id=id,
            ten=ten,
            ngoai=False,
            w=w,
            h=h,
            dat=["f" * w] * h,
            chan=["".join("#" if v else "." for v in r) for r in chan],
            vat=vat,
            cua=[[c - 12, Y1 + 1, 24, 8, ra or "", id, 1]],
            cho=cho,
            vung={},
            **ex,
        ),
    )


W_ = lambda *xs: [("cua_so", x, 2.1) for x in xs]
# ------------------------------------------------------------------ home and farm
MAU = json.load(open("../data/mau_nha.json"))  # colours the player can buy for his walls and floors


def nha_rieng(n, w, h, items, cho):
    """The player's house, only what is built in: the rest is furniture he sets out himself (cong_trinh.json).
    One picture per colour: the game takes the wall of one and the floor of another."""
    fixed = [("tivi", 5.2, 4.2), ("lich", 6.6, 2), ("ruong", 9.9, 4.2)]
    spots = dict(tivi=(5.2, 4.8, "len"), ruong=(9.9, 4.8, "len"), lich=(6.7, 3.9, "len"), giuong=(3.4, 5.4, "trai"))
    for k in range(max(len(MAU["tuong"]), len(MAU["san"]))):
        f, t = (MAU[q][k % len(MAU[q])]["ma"] for q in ("san", "tuong"))
        phong(n, "Nhà mình", w, h, f, t, fixed + items, {**spots, **cho}, "nong_trai")
        if k:
            RM[f"{n}.{k}"] = (RM[n][0], None)
        else:
            base = RM[n]
    RM[n] = base


BEP = lambda x: [("bep", x, 4.2), ("ban_nau", x + 2.4, 4.4), ("tu_lanh", x + 4.4, 4.4)]
BEP_ = lambda x: dict(bep=(x, 4.8, "len"), bep_vo=(x + 2.1, 5.2, "len"), tu_lanh=(x + 3.9, 5.2, "len"))  # she cooks beside the stove, not in front of it
nha_rieng("nha_minh", 12, 11, W_(3, 9) + [("giuong_xanh", 2.1, 5.8)], dict(vo=(8, 6), con=(4, 8.6)))
nha_rieng(
    "nha_minh2",
    18,
    12,
    W_(3, 8.6, 14.6) + [("giuong_xanh", 2.1, 5.8)] + BEP(12.5),
    dict(vo=(13.6, 6), con=(5, 10), **BEP_(12.5)),
)
DOI = [("giuong2_do", 2.5, 5.8)]
nha_rieng(
    "nha_minh3",
    24,
    14,
    W_(3.4, 8.6, 14.6, 20) + DOI + BEP(18.4),
    dict(giuong=(4.4, 5.6, "trai"), vo=(17.4, 6), con=(6, 12), noi=(8, 5.4), **BEP_(18.4)),
)
nha_rieng(
    "nha_minh4",
    30,
    14,
    W_(3.4, 8.6, 14.6, 20, 26.2) + DOI + BEP(18.4) + [("giuong_vang", 28.4, 5.8), ("giuong_hong", 25.8, 5.8)],
    dict(giuong=(4.4, 5.6, "trai"), vo=(17.4, 6), con=(26, 8.4), noi=(24, 6.6), **BEP_(18.4)),
)
# Barns. What is bought later (machines, eggs in the nests) and the troughs, empty or full, are put in by the game: internal/world/barn.go.
for n_, w_, k_ in (("chuong_ga", 14, 4), ("chuong_ga2", 21, 8)):
    phong(
        n_,
        "Chuồng gà",
        w_,
        11,
        "rom",
        "go",
        W_(*((7,) if w_ < 20 else (6, 12.4))) + [("thung_xuat", 1.8, 4), ("bao_hat", 5.8, 4), ("den_treo", 4.4, 1.6), ("den_treo", w_ - 4.4, 1.6), ("tranh_ga", w_ - 2.2, 2), ("kien_rom", w_ - 1.6, 9.7), ("bao_hat", 1.4, 9.7)] + [("o_ga", w_ - 5.4 + i * 1.7, 4) for i in range(3)],
        dict(
            thung=(1.8, 4.6, "len"),
            may_xot=(3.8, 4.8, "len"),
            kho=(5.8, 4.6, "len"),
            **{f"o{i + 1}": (w_ - 5.4 + i * 1.7, 4.8, "len") for i in range(3)},
            **{f"mang{i + 1}": (2.4 + i * ((w_ - 4.8) / (k_ - 1)), 6.4, "len") for i in range(k_)},
        ),
        "nong_trai",
    )
for n_, w_, k_ in (("chuong_bo", 18, 4), ("chuong_bo2", 26, 8)):
    phong(
        n_,
        "Chuồng gia súc",
        w_,
        13,
        "rom",
        "gach",
        W_(*((7, 13) if w_ < 20 else (7, 13, 20))) + [("thung_xuat", 1.8, 4), ("dong_rom", 4.4, 4.2), ("den_treo", 3, 1.6), ("den_treo", 10, 1.6), ("den_treo", w_ - 2, 1.6), ("kien_rom", w_ - 1.6, 11.7), ("kien_rom", w_ - 3.4, 11.7), ("kien_rom", w_ - 2.5, 10.7), ("thung_ruou", 1.5, 11.6)],
        dict(
            thung=(1.8, 4.6, "len"),
            kho=(4.4, 4.8, "len"),
            khung_cui=(w_ - 7.6, 4.8, "len"),
            may_pho_mai=(w_ - 4.6, 4.8, "len"),
            may_len=(w_ - 2.4, 4.8, "len"),
            **{f"mang{i + 1}": (2.8 + i * ((w_ - 5.6) / (k_ - 1)), 7, "len") for i in range(k_)},
        ),
        "nong_trai",
    )
phong(
    "chuong_ngua",
    "Chuồng ngựa",
    12,
    10,
    "rom",
    "go",
    W_(6) + [("dong_rom", 2.6, 4.2), ("ke_dung_cu", 9.6, 4.2), ("chum_nho", 1.8, 8.6), ("kien_rom", 10.4, 8.7), ("den_treo", 4, 1.6), ("den_treo", 7.8, 1.6)],
    dict(kho=(2.6, 4.8, "len"), mang1=(6, 5.4, "len"), ngua=(6, 7.4, "trai")),
    "nong_trai",
)



def nha_kinh():
    """Glass walls and a bed 15 x 8 at tile 2, 6: internal/sim/field.go knows the same rectangle."""
    w, h = 19, 15
    phong(
        "nha_kinh",
        "Nhà kính",
        w,
        h,
        "da",
        "trang",
        [("ke_hat", 2.6, 4.1), ("chau", 4.9, 4), ("chau", 6, 4), ("chau", 7.1, 4), ("chum_nho", 13.4, 4), ("cay_canh", 14.6, 4), ("chum_nho", 17.6, 13.9), ("be_nuoc", 16.9, 4.1)],
        dict(gieng=(16.4, 4.6, "len")),
        "nong_trai",
        cx=9.5,
    )
    p, j = RM["nha_kinh"]
    X0, X1 = 8, w * T - 8
    Y = 52
    p.rect(X0, 5, X1 - X0, Y - 5, "#c4ecf8")  # panes, with the trees outside showing through
    r = rng(5)
    for x in range(X0, X1, 3):
        y = 26 + int(6 * np.sin(x * 0.09) + 3 * np.sin(x * 0.31)) + int(r.integers(0, 2))
        p.rect(x, y, 3, Y - y, "#a4dcb4"), p.rect(x, y, 3, 1, "#c8f0cc"), p.rect(x, y + 9, 3, max(0, Y - y - 9), "#84c898")
    for x in range(X0, X1, 24):
        for i in range(12):
            p.rect(x + 16 - i, 8 + i, 4, 1, "#ecfcff"), p.rect(x + 20 - i, 28 + i, 2, 1, "#d8f4ec")
        p.rect(x, 5, 3, Y - 5, "#ffffff"), p.rect(x + 3, 5, 1, Y - 5, "#7c9cb4")
    for y in (5, 26):
        p.rect(X0, y, X1 - X0, 2, "#ffffff"), p.rect(X0, y + 2, X1 - X0, 1, "#7c9cb4")
    for x, l in ((40, 13), (88, 9), (136, 15), (184, 11), (232, 8), (280, 13)):  # baskets that hang from the ridge
        p.rect(x, 7, 1, l, "#5c6c80"), p.rect(x - 5, 7 + l, 11, 6, "#5c3c2c"), p.rect(x - 4, 8 + l, 9, 4, "#b87c4c"), p.rect(x - 4, 8 + l, 9, 1, "#e8b484")
        for i, c in enumerate(("#5cb454", "#ff7c94", "#7cd05c", "#ffd84c", "#5cb454", "#ffffff")):
            p.rect(x - 6 + i * 2, 5 + l + (i * 5) % 3, 3, 3, c)
        p.rect(x - 7, 9 + l, 2, 5, "#5cb454"), p.rect(x + 6, 9 + l, 2, 7, "#3c9c4c")
    p.rect(X0, Y, X1 - X0, 12, "#8cb0c4"), p.rect(X0, Y, X1 - X0, 2, "#ffffff"), p.rect(X0, Y + 11, X1 - X0, 1, "#3c5468")
    a, b, A, B_ = 2 * T, 6 * T, 15 * T, 8 * T
    p.rect(a - 6, b - 6, A + 12, B_ + 12, "#5a352c")
    p.rect(a - 5, b - 5, A + 10, B_ + 10, "#c06a50")
    for i in range(0, A + 10, 10):  # a kerb of bricks
        for y in (b - 5, b + B_):
            p.rect(a - 5 + i, y, 1, 5, "#8f4a40"), p.rect(a - 4 + i, y, 8, 1, "#ec9c84"), p.rect(a - 4 + i, y + 4, 8, 1, "#9c5448")
    for i in range(0, B_ + 10, 8):
        for x in (a - 5, a + A):
            p.rect(x, b - 5 + i, 5, 1, "#8f4a40"), p.rect(x, b - 4 + i, 1, 6, "#ec9c84")
    m = np.zeros((p.h, p.w), bool)
    m[b : b + B_, a : a + A] = True
    nt.dat_san(p, a, b, A, B_, ("#b8845c", "#a47048", "#8c5c3a", "#744830"), 7)
    p.shade(np.ones((3, A), bool), a, b, col="#3a2040", k=0.3), p.shade(np.ones((B_, 2), bool), a, b, col="#3a2040", k=0.2)
    q = p.a.astype(np.uint16) >> 3
    p.a[:] = ((q << 3) | (q >> 2)).astype(np.uint8)


nha_kinh()


# ------------------------------------------------------------------ shops and homes
def tiem(id, ten, w, h, s, t, items, cho, o="lang_giua", **k):
    phong(id, ten, w, h, s, t, items + [("cua_trong", 1.5, 3.05, 0)], dict(trong=(1.5, 3.9), **cho), o, **k)


tiem(
    "tap_hoa",
    "Tạp hóa bà Đong",
    17,
    12,
    "go",
    "voi",
    W_(4.2)
    + [
        ("chum_to", 15.6, 4.2),
        ("tranh_chu", 15.5, 1.9),
        ("bao_hat", 2.4, 10.3),
        ("thung_ruou", 15.8, 9.8),
        ("quay_tap_hoa", 6, 6),
        ("ke_hat", 9.6, 3.9),
        ("ke_an", 12.8, 3.9),
        ("ke_do", 14.8, 7.4),
        ("lich", 7.4, 2),
        ("chum_to", 11.6, 7.4),
        ("bao_hat", 3.2, 9.6),
        ("bao_hat", 4.2, 10),
        ("ban_co", 12.4, 10.2),
        ("ghe", 10.9, 10),
        ("ghe", 13.9, 10),
        ("den_treo", 6.2, 1.6),
        ("cay_canh", 1.3, 10.6),
    ],
    dict(
        quay=(6, 4.6),
        quay2=(4.6, 4.6),
        khach=(6, 6.9, "len"),
        co=(10.9, 9.7, "phai"),
        co2=(14, 9.7, "trai"),
        xem=(9.4, 5.2, "len"),
    ),
    tham=[(6.6, 8.6, 3.8, 2.0, "#e0a040")],
)
tiem(
    "quan_ba_noi",
    "Quán Ba Nồi",
    21,
    14,
    "gach",
    "voi",
    W_(9.9, 14.4)
    + [
        ("quay_quan", 6.2, 6.2),
        ("bep", 4, 4),
        ("ke_ruou", 7.4, 3.9),
        ("chum_to", 12, 4),
        ("chum_to", 10.7, 4),
        ("ban_xoi", 11.6, 7.8),
        ("ban_sang", 16.6, 6),
        ("ban3_do", 16.4, 10.4),
        ("ban_do", 10.8, 11.4),
        ("ghe", 14.9, 5.8),
        ("ghe", 18.3, 5.8),
        ("ghe", 14, 10.2),
        ("ghe", 18.8, 10.2),
        ("ghe", 9, 11.2),
        ("ghe", 12.6, 11.2),
        ("tranh_ca", 16.8, 2),
        ("cay_canh", 1.4, 12.4),
        ("be_rua", 14.6, 4.2),
        ("thung_ruou", 1.6, 5.6),
        ("den_treo", 4, 1.6),
        ("den_treo", 11.6, 1.6),
        ("cay_canh", 19.6, 12.6),
        ("cau_thang", 19.4, 4.4),
    ],
    dict(
        quay=(6.2, 4.8),
        bep=(4, 4.7, "len"),
        khach=(6.2, 7.1, "len"),
        ban1=(14.9, 5.6, "phai"),
        ban2=(18.3, 5.6, "trai"),
        ban3=(14, 10, "phai"),
        ban4=(18.8, 10, "trai"),
        ban5=(9, 11, "phai"),
        ban6=(12.6, 11, "trai"),
        chay_ban=(10.6, 9),
        gac=(19.4, 4.9),
        ve=(17, 8),
        khach_ghe1=(5.2, 9.4, "phai"),
        khach_ghe2=(3.5, 11, "phai"),
        khach_ghe3=(15.6, 12.4, "len"),
    ),
    tham=[(12.4, 8.2, 7.6, 3.4, "#c8606c")],
)
tiem(
    "nha_truong_lang",
    "Nhà trưởng làng",
    16,
    12,
    "go",
    "voi",
    W_(3.8,)
    + [
        ("ban_tho", 8, 4),
        ("ban_tra", 8, 7.8),
        ("ghe_dua", 6.2, 7.8),
        ("ghe_dua", 9.8, 7.8),
        ("ke_sach3", 13.2, 4),
        ("tu_ao", 14.4, 8),
        ("dong_ho", 5.5, 2),
        ("tranh2", 10.8, 2),
        ("den_dung", 4.2, 4.6),
        ("chum_nho", 2.6, 10.4),
        ("cay_canh", 1.3, 10.6),
        ("chum_to", 14.4, 10.6),
    ],
    dict(quay=(8, 5), khach=(8, 9, "len"), ghe1=(6.2, 7.7, "phai"), ghe2=(9.8, 7.7, "trai"), so=(12, 5, "len")),
    tham=[(5, 6, 6, 3.2, "#c8606c")],
)
tiem(
    "thu_vien",
    "Thư viện",
    22,
    13,
    "go_dam",
    "xanh",
    W_(5, 16.4)
    + [
        ("ke_sach3", 8.2, 4),
        ("ke_sach3", 11.3, 4),
        ("ke_sach3", 19, 4),
        ("ke_sach3", 19, 7.6),
        ("quay3_vua", 5, 6.4),
        ("bang_den", 13.6, 2.1),
        ("ban3_vua", 13.4, 8),
        ("ban3_vua", 13.4, 11),
        ("ghe", 11.4, 8),
        ("ghe", 15.4, 8),
        ("ghe", 11.4, 11),
        ("ghe", 15.4, 11),
        ("dong_ho", 3.3, 2),
        ("den_dung", 17.4, 9.6),
        ("ke_sach2", 21, 11),
        ("cay_canh", 14.8, 4.2),
        ("ban_viet", 7.6, 10.8),
        ("ghe", 6, 10.6),
        ("cay_canh", 1.3, 11.6),
        ("cay_canh", 19.4, 11.6),
    ],
    dict(
        quay=(5, 5),
        khach=(5, 7.4, "len"),
        doc1=(11.4, 7.8, "phai"),
        doc2=(15.4, 7.8, "trai"),
        doc3=(11.4, 10.8, "phai"),
        doc4=(15.4, 10.8, "trai"),
        giang=(13.6, 5.2),
        viet=(6, 10.4, "phai"),
        ke=(8.6, 5, "len"),
    ),
    tham=[(10.4, 5.8, 6.4, 5.8, "#6c9cc8")],
)
tiem(
    "phong_kham",
    "Phòng khám",
    18,
    12,
    "trang",
    "trang",
    W_(5.4, 14.4)
    + [
        ("quay_thuoc", 5, 6),
        ("tu_thuoc", 9, 4),
        ("ke_lo2", 12, 4),
        ("giuong_benh", 14.2, 7.4),
        ("giuong_benh", 16.6, 7.4),
        ("ban_viet", 10.6, 8),
        ("ghe", 12.2, 7.8),
        ("ghe", 3.4, 9.8),
        ("ghe", 5, 9.8),
        ("cay_canh", 16.6, 10.6),
        ("dong_ho", 3.4, 2),
        ("tranh2", 16.6, 2),
        ("den_dung", 1.4, 6.6),
    ],
    dict(
        quay=(5, 4.6),
        khach=(5, 6.9, "len"),
        kham=(10.4, 6.4),
        kham2=(12.2, 7.6, "trai"),
        doi=(3.4, 9.6),
        doi2=(5, 9.6),
        giuong=(14.2, 8.2, "len"),
        bao_che=(9, 5, "len"),
    ),
)
tiem(
    "buu_tram",
    "Bưu trạm",
    13,
    11,
    "go",
    "luc",
    W_(6.6)
    + [
        ("quay_thu", 6, 6),
        ("ke_thu3", 10, 4),
        ("ke_thu2", 4, 4),
        ("dong_ho", 8, 2),
        ("ghe_dai", 3.6, 8.8),
        ("bao_hat", 11.8, 6),
        ("bao_hat", 11.2, 6.6),
        ("ban_viet", 10.4, 8.6),
        ("cay_canh", 1.3, 9.6),
    ],
    dict(quay=(6, 4.6), quay2=(4.6, 4.6), khach=(6, 6.9, "len")),
    tham=[(5, 7.4, 3, 2, "#5ca868")],
)
tiem(
    "tiem_toc",
    "Tiệm tóc chú Kéo",
    13,
    11,
    "bong",
    "hong",
    W_(4)
    + [
        ("guong", 6.6, 2.2),
        ("guong", 9.4, 2.2),
        ("ghe_cat", 6.6, 5),
        ("ghe_cat", 9.4, 5),
        ("ke_lo2", 11.6, 4),
        ("ghe", 3, 8.8),
        ("ghe", 4.6, 8.8),
        ("quay2_do", 10.4, 8.4),
        ("cay_canh", 1.3, 9.6),
        ("tranh2", 8, 2),
        ("den_treo", 5.3, 1.6),
        ("den_treo", 10.5, 1.6),
    ],
    dict(quay=(8, 5.4, "len"), khach=(8, 7), doi=(3, 8.6), doi2=(4.6, 8.6), ghe1=(6.6, 4.9)),
)
tiem(
    "nha_det",
    "Nhà dệt",
    18,
    12,
    "go",
    "hong",
    W_(4.6, 11.8)
    + [
        ("khung_cui", 5, 5.2),
        ("khung_cui", 9, 5.2),
        ("guong_to", 12, 5),
        ("ke_vai3", 15.4, 4),
        ("ban_may", 14, 8),
        ("quay3_do", 5.4, 8.6),
        ("nong_tam", 9.6, 9.6),
        ("nong_tam", 11.8, 10.4),
        ("ghe", 15.9, 7.8),
        ("tranh2", 8, 1.9),
        ("tui_len", 12.6, 8.2),
        ("den_treo", 6.6, 1.6),
        ("cay_canh", 16.6, 10.6),
    ],
    dict(
        quay=(5.4, 7.2),
        khach=(5.4, 9.6, "len"),
        det1=(5, 5.8, "len"),
        det2=(9, 5.8, "len"),
        to=(12, 5.7, "len"),
        may=(15.9, 7.6, "trai"),
        tam=(10.6, 8.4),
    ),
    tham=[(3.6, 8.9, 3.6, 2.0, "#e07c94")],
)
tiem(
    "nha_que",
    "Nhà cô Quẻ",
    12,
    10,
    "go_dam",
    "tim",
    [
        ("ban_boi", 6, 6),
        ("tranh_chu", 6.2, 2),
        ("den_treo", 3, 1.6),
        ("ke_sach2", 4.6, 4),
        ("cay_canh", 10.6, 5.8),
        ("den_treo", 8, 1.6),
        ("ke_lo2", 9.6, 4),
        ("ghe", 6, 7.6),
        ("dong_ho", 7.2, 2),
        ("chum_to", 1.4, 8.6),
        ("thung_ruou", 10.4, 8.4),
    ],
    dict(quay=(6, 4.6), khach=(6, 7.8, "len"), goc=(8.6, 8)),
    tham=[(3.6, 4.6, 4.8, 3.8, "#8f5aa8")],
)
tiem(
    "nha_ba_voi",
    "Nhà bà Vối",
    11,
    10,
    "dat",
    "tre",
    W_(8.4) + [("ke_bat", 6.2, 4), ("chum_nho", 9.8, 8.4), ("cay_canh", 7.8, 8.6), ("giuong_luc", 9.4, 5.6), ("ban_tra", 5, 6.4), ("ghe", 3.4, 6.2), ("chum_to", 1.4, 8.6), ("bep", 4, 4)],
    dict(quay=(5, 4.9), khach=(5, 7.4, "len"), ghe=(3.4, 6, "phai")),
)
tiem(
    "nha_hao",
    "Nhà ông Hào",
    24,
    14,
    "bong",
    "trang",
    W_(6.2,)
    + [
        ("ban_tho", 12, 4),
        ("dong_ho", 7.8, 2),
        ("tranh_ca", 16.3, 2),
        ("ban3_do", 12, 8),
        ("ghe_dua", 9.6, 7.8),
        ("ghe_dua", 14.4, 7.8),
        ("tu_ao", 3.9, 4.2),
        ("ke_ruou", 20.4, 4),
        ("ruong", 22.8, 4.1),
        ("cau_thang", 22, 9),
        ("cay_canh", 1.4, 12.6),
        ("cay_canh", 22.6, 12.6),
        ("guong", 18, 2.2),
        ("ban_tra", 5, 9.6),
        ("ghe_dua", 3.2, 9.5),
        ("den_dung", 1.4, 6),
        ("ghe_dai", 18, 11.8),
        ("den_treo", 9.4, 1.6),
        ("den_treo", 14.6, 1.6),
    ],
    dict(
        quay=(12, 5.2),
        khach=(12, 9.4, "len"),
        ghe1=(9.6, 7.6, "phai"),
        ghe2=(14.4, 7.6, "trai"),
        guong=(18, 4.2, "len"),
        ruong=(21.6, 4.6, "len"),
        gac=(22, 9.6),
    ),
    tham=[(8, 5.8, 8, 4.4, "#c8506c")],
)
tiem(
    "den_lang",
    "Đền làng",
    16,
    13,
    "da",
    "hong",
    [
        ("ban_tho", 8, 4),
        ("bat_huong", 8, 6.4),
        ("den_treo", 5.4, 1.6),
        ("den_treo", 10.6, 1.6),
        ("chum_to", 4, 4),
        ("chum_to", 12, 4),
        ("cay_canh", 14.6, 11.6),
        ("quay2_do", 12.6, 8),
        ("tranh_chu", 3.6, 2),
        ("tranh_chu", 13, 2),
        ("cay_canh", 1.4, 11.4),
    ],
    dict(quay=(12.6, 6.6), khach=(12.6, 9, "len"), le=(8, 7.4, "len"), quet=(5, 8.6)),
    tham=[(6, 6.8, 4, 4, "#c8303c")],
)
phong(
    "dinh_lang",
    "Đình làng",
    26,
    15,
    "gach",
    "go",
    [
        ("ban_tho", 13, 4),
        ("ban_tho", 9.4, 4),
        ("ban_tho", 16.6, 4),
        ("den_treo", 6, 1.6),
        ("den_treo", 20, 1.6),
        ("den_treo", 3.4, 1.6),
        ("den_treo", 22.8, 1.6),
        ("ban3_do", 6, 8),
        ("ban3_do", 20, 8),
        ("ban3_do", 6, 11.6),
        ("ban3_do", 20, 11.6),
        ("chum_to", 2, 4),
        ("chum_to", 24, 4),
        ("tranh", 4.8, 2),
        ("tranh_ca", 21.4, 2),
        ("cay_canh", 1.4, 13),
        ("cay_canh", 24.6, 13),
    ],
    dict(
        bua=(13, 6.4),
        quay=(13, 5),
        khach=(13, 8, "len"),
        goi1=(6, 8.8, "phai"),
        goi2=(20, 8.8, "trai"),
        goi3=(10, 9.4, "len"),
        goi4=(16, 9.4, "len"),
    ),
    "lang_giua",
    [(11.4, 5, 3.2, 8.6, "#c8303c")],
)
tiem(
    "lo_ren",
    "Lò rèn",
    16,
    12,
    "da",
    "da",
    [
        ("be_ren", 6, 4.4),
        ("de", 6, 6.6),
        ("ke_dung_cu", 10, 4),
        ("ke_da", 13.4, 4),
        ("quay_ren", 11.6, 7.6),
        ("chum_to", 3.4, 6.8),
        ("thung_ruou", 14.6, 10.6),
        ("cui_nho", 3.4, 4.2),
        ("ban_dam", 4, 9.6),
        ("den_treo", 8, 1.6),
        ("cui_nho", 1.8, 10.4),
        ("chum_nho", 8.8, 10.4),
    ],
    dict(
        quay=(11.6, 6), khach=(11.6, 8.6, "len"), de=(7.6, 6.2, "trai"), be=(6, 5.1, "len"), bep=(3, 8), nghi=(6, 9.4)
    ),
    "xom_nghe",
)
tiem(
    "trai_ga",
    "Trại gà cô Mơ",
    15,
    11,
    "go",
    "voi",
    W_(5, 9.4)
    + [
        ("quay_trung", 6, 6),
        ("ke_do", 13, 4),
        ("o_ga", 9.6, 4),
        ("bao_hat", 11, 3.9),
        ("ban_an", 11, 8.6),
        ("ghe", 9.2, 8.4),
        ("ghe", 12.8, 8.4),
        ("tranh_ga", 7.2, 2),
        ("kien_rom", 13.8, 10),
        ("cay_canh", 1.3, 9.6),
    ],
    dict(quay=(6, 4.6), khach=(6, 6.9, "len"), ghe1=(9.2, 8.2, "phai"), ghe2=(12.8, 8.2, "trai"), choi=(4, 8.6)),
    "xom_nghe",
)
tiem(
    "trai_bo",
    "Trại bò ông Nghé",
    16,
    12,
    "go",
    "gach",
    W_(4.9, 12.6)
    + [
        ("quay_sua", 6, 6),
        ("ke_pho_mai", 9.4, 4),
        ("may_pho_mai", 12, 4.2),
        ("ke_do", 14, 7.6),
        ("ban_an", 10, 9.6),
        ("ghe", 8.2, 9.4),
        ("ghe", 11.8, 9.4),
        ("chum_to", 3.4, 4),
        ("cay_canh", 1.3, 10.6),
        ("tranh", 7.7, 2),
        ("kien_rom", 14.4, 10.6),
    ],
    dict(
        quay=(6, 4.6),
        khach=(6, 6.9, "len"),
        ghe1=(8.2, 9.2, "phai"),
        ghe2=(11.8, 9.2, "trai"),
        may=(12, 4.9, "len"),
        choi=(4, 9),
    ),
    "xom_nghe",
)
tiem(
    "vuon_qua",
    "Nhà bác Nho",
    16,
    12,
    "go",
    "luc",
    W_(5, 12.8)
    + [
        ("quay_qua", 6, 6),
        ("ke_qua", 9.6, 4),
        ("thung_ruou", 12.6, 4.2),
        ("thung_ruou", 14.2, 4.2),
        ("thung_ruou", 14.4, 6.4),
        ("chum_to", 14.6, 8.4),
        ("chum_to", 13.4, 8.8),
        ("ban_an", 9, 9.8),
        ("ghe", 7.2, 9.6),
        ("ghe", 10.8, 9.6),
        ("cay_canh", 1.3, 10.6),
        ("tranh2", 7.2, 2),
        ("bao_hat", 2.6, 10.4),
    ],
    dict(
        quay=(6, 4.6),
        quay2=(4.8, 4.6),
        khach=(6, 6.9, "len"),
        u=(12.6, 5.2, "len"),
        ghe1=(7.2, 9.4, "phai"),
        ghe2=(10.8, 9.4, "trai"),
    ),
    "xom_nghe",
)
tiem(
    "nha_canh",
    "Nhà anh Canh",
    12,
    10,
    "go",
    "xanh",
    W_(7.2)
    + [
        ("ban_an", 6, 6.8),
        ("ghe", 4.2, 6.6),
        ("ghe", 7.8, 6.6),
        ("giuong_xanh", 10.4, 5.6),
        ("ke_do", 4, 4),
        ("chum_to", 10.6, 8.6),
        ("dong_ho", 9, 2),
        ("den_dung", 1.4, 8.4),
    ],
    dict(quay=(6, 5), khach=(6, 7.8, "len"), ghe1=(4.2, 6.4, "phai"), ghe2=(7.8, 6.4, "trai")),
    "xom_nghe",
)
tiem(
    "xuong_moc",
    "Xưởng mộc",
    18,
    12,
    "go",
    "go",
    W_(5, 13)
    + [
        ("quay_moc", 5.4, 6),
        ("ban_moc", 11, 6.4),
        ("ban_moc", 11, 9.6),
        ("ke_dung_cu", 9, 4),
        ("cui", 14, 4),
        ("cui", 15.4, 4.3),
        ("cui", 14.8, 3.6),
        ("tu_go", 16.4, 7.6),
        ("ghe", 16, 9.4),
        ("ban1_sang", 14.6, 10),
        ("cay_canh", 1.3, 10.6),
        ("den_treo", 7, 1.6),
        ("den_treo", 11, 1.6),
        ("ghe_dua", 3.6, 10.2),
        ("ghe", 5, 10.4),
    ],
    dict(
        quay=(5.4, 4.6),
        khach=(5.4, 6.9, "len"),
        bao=(11, 5, "xuong"),
        dong=(11, 8.2, "xuong"),
        son=(15.4, 8.2, "phai"),
        choi=(5, 9.4),
    ),
    "xom_tren",
)
tiem(
    "lo_gom",
    "Lò gốm",
    17,
    12,
    "dat",
    "gach",
    W_(4.6)
    + [
        ("lo_nung", 8.6, 4),
        ("ke_gom", 12, 4),
        ("ke_gom", 15, 4),
        ("quay_gom", 5.4, 7),
        ("ban_xoay", 10.2, 7.4),
        ("ban_ve", 13.6, 8),
        ("ghe", 15.4, 7.8),
        ("chum_to", 15.4, 10.6),
        ("chum_to", 14, 10.8),
        ("cui_nho", 5.9, 4),
        ("chum_nho", 1.6, 10.4),
        ("chum_to", 2.8, 10.8),
        ("den_treo", 6.6, 1.6),
    ],
    dict(
        quay=(5.4, 5.6),
        khach=(5.4, 7.9, "len"),
        xoay=(10.2, 5.8),
        lo=(8.6, 4.8, "len"),
        ve=(15.4, 7.6, "trai"),
        choi=(8, 9.8),
    ),
    "xom_tren",
)
tiem(
    "nha_ong",
    "Nhà ông Mật",
    14,
    11,
    "go",
    "voi",
    W_(5.4, 11.6)
    + [
        ("quay_mat", 5.6, 6),
        ("ke_an", 8.4, 4),
        ("ban_ve", 11, 7),
        ("ghe", 9.2, 6.8),
        ("chum_to", 12.6, 4),
        ("chum_to", 11.4, 4),
        ("cay_canh", 1.3, 9.6),
        ("cay_canh", 12.6, 9.6),
        ("tranh_chu", 3.1, 2),
        ("den_treo", 9.9, 1.6),
    ],
    dict(quay=(5.6, 4.6), khach=(5.6, 6.9, "len"), nen=(9.2, 6.6, "phai")),
    "xom_tren",
    tham=[(4.2, 8, 3.2, 1.9, "#f0b840")],
)
tiem(
    "nha_roi",
    "Nhà rối ông Rối",
    15,
    11,
    "go_dam",
    "voi",
    W_(4.6)
    + [
        ("gia_roi", 7.9, 3.6, 0),
        ("gia_roi", 11, 3.6, 0),
        ("ban_moc", 7, 7),
        ("ghe", 9.4, 6.8),
        ("ruong", 13, 7),
        ("tu_go", 13.7, 4.2),
        ("cay_canh", 1.3, 9.6),
        ("ban1_do", 11, 9.4),
        ("den_treo", 6.2, 1.6),
        ("ghe", 9.4, 9.2),
    ],
    dict(quay=(7, 5.6), khach=(7, 7.9, "len"), got=(9.4, 6.6, "trai"), choi=(4, 8.8), choi2=(5.6, 9.2)),
    "xom_tren",
)
tiem(
    "nha_mo",
    "Nhà chú Đá",
    13,
    10,
    "da",
    "da",
    [
        ("ke_da", 5, 4),
        ("ban_an", 7, 7),
        ("ghe", 5.2, 6.8),
        ("ghe", 8.8, 6.8),
        ("giuong_vang", 11.4, 5.6),
        ("ke_dung_cu", 8.4, 4),
        ("chum_to", 11.4, 8.6),
        ("den_treo", 10.4, 1.6),
        ("thung_ruou", 1.8, 8.4),
        ("cui", 3, 8.4),
    ],
    dict(quay=(7, 5.2), khach=(7, 8.2, "len"), ghe1=(5.2, 6.6, "phai"), ghe2=(8.8, 6.6, "trai")),
    "xom_tren",
)
tiem(
    "nha_che",
    "Nhà chè",
    15,
    11,
    "chieu",
    "tre",
    W_(5, 11)
    + [
        ("quay_che", 5.6, 6),
        ("ke_an", 8.6, 4),
        ("chum_to", 13.4, 4),
        ("chum_to", 12.2, 4),
        ("ban_tra", 11, 8),
        ("ghe", 9.4, 7.8),
        ("ghe", 12.6, 7.8),
        ("cay_canh", 1.3, 9.6),
        ("lich", 6.6, 1.9),
        ("cay_canh", 13.7, 9.4),
    ],
    dict(
        quay=(5.6, 4.6),
        khach=(5.6, 6.9, "len"),
        sao=(12.8, 5, "len"),
        ghe1=(9.4, 7.6, "phai"),
        ghe2=(12.6, 7.6, "trai"),
    ),
    "doi_che",
)
tiem(
    "nha_rung",
    "Nhà bác Rừng",
    14,
    11,
    "go_dam",
    "go",
    W_(7.3,)
    + [
        ("ke_do", 4.6, 4),
        ("ban_an", 7, 7),
        ("ghe", 5.2, 6.8),
        ("ghe", 8.8, 6.8),
        ("cui", 8.6, 4),
        ("cui", 9.8, 4.2),
        ("giuong_luc", 12.4, 5.6),
        ("chum_to", 12.4, 9.4),
        ("cay_canh", 1.3, 9.6),
        ("tranh", 9.6, 1.9),
        ("cui", 10.6, 4.2),
        ("den_dung", 11, 9.4),
    ],
    dict(quay=(7, 5.4), khach=(7, 8.2, "len"), ghe1=(5.2, 6.6, "phai"), ghe2=(8.8, 6.6, "trai")),
    "rung",
    tham=[(4.4, 7.4, 5.2, 2.0, "#a8603c")],
)
tiem(
    "nha_chai",
    "Nhà ông Chài",
    15,
    11,
    "go",
    "xanh",
    W_(5)
    + [
        ("quay_ca", 6, 6),
        ("ke_ca", 9.4, 4),
        ("can_treo", 12.4, 2),
        ("ban_an", 11, 8.4),
        ("ghe", 9.2, 8.2),
        ("ghe", 12.8, 8.2),
        ("chum_to", 13.6, 4),
        ("dong_ho", 7.4, 2),
        ("cay_canh", 1.3, 9.6),
        ("chum_nho", 12.2, 4),
        ("thung_ruou", 2.8, 9.4),
    ],
    dict(quay=(6, 4.6), khach=(6, 6.9, "len"), ghe1=(9.2, 8, "phai"), ghe2=(12.8, 8, "trai"), ky_luc=(9.4, 5, "len")),
    "ben_thuyen",
)
tiem(
    "nha_luoi",
    "Nhà chú Lưới",
    13,
    10,
    "chieu",
    "tre",
    W_(6)
    + [
        ("luoi_treo", 8.6, 4.2),
        ("ban_an", 6, 6.8),
        ("ghe", 4.2, 6.6),
        ("ghe", 7.8, 6.6),
        ("giuong_xanh", 11.4, 5.6),
        ("chum_to", 4, 4),
        ("chum_nho", 5.4, 4.1),
        ("den_dung", 1.4, 8.4),
        ("chum_to", 11.4, 8.6),
    ],
    dict(quay=(6, 5), khach=(6, 7.8, "len"), va=(9.4, 5, "len"), ghe1=(4.2, 6.4, "phai")),
    "ben_thuyen",
)
phong(
    "nha_ti_hon",
    "Nhà tí hon",
    16,
    12,
    "rom",
    "go",
    [
        ("ban3_tre", 8, 7.6),
        ("giuong_do", 3, 5.6),
        ("giuong_vang", 5, 5.6),
        ("giuong_luc", 7, 5.6),
        ("giuong_xanh", 9, 5.6),
        ("giuong_tim", 11, 5.6),
        ("giuong_hong", 13, 5.6),
        ("den_treo", 4, 1.6),
        ("den_treo", 12, 1.6),
        ("tranh2", 8, 1.9),
        ("tranh_chu", 10, 1.9),
        ("tranh_chu", 6, 1.9),
        ("chum_nho", 13, 10.2),
        ("kien_rom", 2.8, 10.6),
        ("chum_to", 14.4, 9.4),
        ("cay_canh", 1.4, 10.4),
    ],
    dict(
        quay=(8, 6.2),
        khach=(8, 8.6, "len"),
        t1=(4, 8),
        t2=(5.4, 9.4),
        t3=(3, 9.8),
        t4=(10.6, 9.6),
        t5=(12, 8),
        t6=(12.6, 10.2),
        t7=(7, 10),
        t8=(10.4, 7.2),
        t9=(5.6, 7),
    ),
    "rung",
    [(5, 6.4, 6, 3.2, "#7cb870")],
)
RM.update(hang.SANH)
# ------------------------------------------------------------------ the fourth stage: newcomers and lodges
tiem(
    "nha_khach",
    "Nhà khách đình",
    18,
    12,
    "gach",
    "voi",
    W_(4, 14)
    + [
        ("ban_tra", 5, 7.4),
        ("ghe", 3.2, 7.2),
        ("ghe", 6.8, 7.2),
        ("giuong_do", 16.4, 5.6),
        ("giuong_xanh", 14.4, 5.6),
        ("giuong_luc", 12.4, 5.6),
        ("tranh", 9, 2),
        ("den_treo", 6.4, 1.7),
        ("den_treo", 11.4, 1.7),
        ("ke_sach2", 9, 4),
        ("ghe_dai", 13.4, 9.6),
        ("chum_to", 1.6, 4.4),
        ("cay_canh", 1.3, 10.4),
        ("den_dung", 10.9, 5.2),
        ("cay_canh", 16.7, 10.4),
    ],
    dict(quay=(5, 5.6), khach=(5, 8.6, "len"), ghe1=(3.2, 7, "phai"), ghe2=(6.8, 7, "trai"), dan=(13.4, 8.4), mua=(10, 8), choi=(15.4, 8)),
    "lang_giua",
    tham=[(7.6, 6.4, 4.6, 3.4, "#c8463c")],
)
tiem(
    "nha_dau",
    "Nhà bà Dâu",
    14,
    11,
    "go",
    "hong",
    W_(5.8, 11.4)
    + [
        ("bep", 3.6, 4.2),
        ("ban_nau", 5.9, 4.4),
        ("chum_to", 8, 4.2),
        ("chum_nho", 9.4, 4.2),
        ("nong_tam", 11.4, 4.6),
        ("ban_an", 5, 8.2),
        ("ghe", 3.2, 8),
        ("ghe", 6.8, 8),
        ("giuong_hong", 12.4, 8.4),
        ("cay_canh", 1.3, 9.8),
        ("tranh2", 7.6, 2),
    ],
    dict(bep=(3.6, 4.8, "len"), quay=(5, 6.4), khach=(5, 9.4, "len"), ghe1=(3.2, 7.8, "phai"), ghe2=(6.8, 7.8, "trai"), tam=(9.4, 5.2, "phai")),
    "bai_dau",
    tham=[(8.4, 6.6, 2.8, 2.6, "#e8a0b8")],
)
tiem(
    "nha_phu",
    "Nhà anh Phù",
    15,
    11,
    "dat",
    "tre",
    W_(5.6, 12)
    + [
        ("giuong2_vang", 13.4, 5.8),
        ("giuong_hong", 11.2, 5.8),
        ("bep", 3.6, 4.2),
        ("ban_nau", 5.9, 4.4),
        ("ke_hat", 8.8, 4),
        ("ban_an", 5, 8.2),
        ("ghe", 3.2, 8),
        ("ghe", 6.8, 8),
        ("chau", 1.4, 6.4),
        ("cay_canh", 13.7, 9.8),
        ("cay_canh", 1.3, 9.8),
    ],
    dict(bep=(3.6, 4.8, "len"), quay=(5, 6.4), khach=(5, 9.4, "len"), ghe1=(3.2, 7.8, "phai"), ghe2=(6.8, 7.8, "trai"), hat=(8.8, 4.8, "len"), choi=(10.6, 8.6)),
    "bai_dau",
    tham=[(9, 7, 3.4, 2.6, "#f0c060")],
)
tiem(
    "hai_dang",
    "Hải đăng",
    12,
    11,
    "da",
    "trang",
    W_(3.7)
    + [
        ("cau_thang", 10, 5),
        ("ban_viet", 3.4, 6),
        ("giuong_xanh", 1.9, 9.6),
        ("ke_sach2", 6.4, 4),
        ("ban_dam", 6.6, 8.4),
        ("ghe", 4.9, 8.2),
        ("ghe", 8.3, 8.2),
        ("den_dung", 10.7, 9.6),
        ("dong_ho", 8, 2),
    ],
    dict(quay=(6.6, 6.8), khach=(6.6, 9.4, "len"), viet=(3.4, 4.8), ghe1=(4.9, 8, "phai"), ghe2=(8.3, 8, "trai"), len_dinh=(9.2, 5.6, "len")),
    "dao_dua",
)
tiem(
    "nha_muoi",
    "Nhà chị San",
    12,
    10,
    "go",
    "xanh",
    W_(6.2, 10)
    + [
        ("bep", 3.6, 4.2),
        ("chum_to", 5.6, 4.2),
        ("chum_to", 7.1, 4.2),
        ("bao_hat", 8.5, 4.2),
        ("giuong_luc", 10.4, 5.6),
        ("ban_tre", 5, 7.4),
        ("ghe", 3.2, 7.2),
        ("ghe", 6.8, 7.2),
        ("cay_canh", 1.3, 8.8),
        ("bao_hat", 10.6, 8.6),
        ("tranh_ca", 8.2, 1.9),
    ],
    dict(bep=(3.6, 4.8, "len"), quay=(5, 5.6), khach=(5, 8.6, "len"), ghe1=(3.2, 7, "phai"), ghe2=(6.8, 7, "trai")),
    "dao_dua",
)
NGHI = dict(giuong=(4.4, 5.6, "trai"), ruong=(8.4, 4.8, "len"), bep=(11.4, 4.8, "len"), vo=(7, 8), con=(10.4, 8.4))
for id_, ten_, san_, tuong_, map_, mau_, do_ in (
    ("nghi_nui", "Nhà nghỉ trên núi", "go_dam", "go", "nui", "#c8463c", [("giuong2_do", 2.5, 5.8), ("cui", 12.4, 9.8), ("tranh", 6.8, 2), ("den_dung", 5.6, 4.6)]),
    ("nghi_bien", "Nhà nghỉ ngoài biển", "go", "xanh", "ben_thuyen", "#4f9ed8", [("giuong2_xanh", 2.5, 5.8), ("thung_ruou", 12.4, 9.8), ("tranh_ca", 6.8, 2), ("den_dung", 5.6, 4.6)]),
    ("nghi_che", "Nhà nghỉ đồi chè", "chieu", "luc", "doi_che", "#7cb870", [("giuong2_luc", 2.5, 5.8), ("chum_to", 12.4, 9.8), ("tranh2", 6.8, 2), ("den_dung", 5.6, 4.6)]),
):
    phong(
        id_,
        ten_,
        15,
        11,
        san_,
        tuong_,
        W_(2.6, 11.4) + do_ + [("ruong", 8.4, 4.2), ("bep", 11.4, 4.2), ("ke_bat", 13.6, 4.1), ("ban_an", 7, 7.2), ("ghe", 5.2, 7), ("ghe", 8.8, 7), ("cay_canh", 13.7, 9.8), ("chum_nho", 1.3, 9.8)],
        NGHI,
        map_,
        tham=[(4.4, 5.8, 5.2, 2.6, mau_)],
    )
if __name__ == "__main__":
    d = "../assets/ban_do"
    os.makedirs(d, exist_ok=True)
    if "xem" in sys.argv:  # only to look at
        RM = {k: v for k, v in RM.items() if len(sys.argv) < 3 or k in sys.argv}
    for n in [] if "xem" in sys.argv else [n for n in sys.argv[1:] if n != "chan"] or list(RM):
        p, j = RM[n]
        luu_png(p.a, f"{d}/{n}.png")
        j and json.dump(j, open(f"{d}/{n}.json", "w"), ensure_ascii=False, separators=(",", ":"))
    X = Pix("#000000", w=1290, h=3400)
    x = y = 0
    hh = 0
    for n, (p, j) in RM.items():
        if not j:
            continue
        q = Pix(w=p.w, h=p.h)
        q.a[:] = p.a
        for v in sorted(j["vat"], key=lambda v: (0 if len(v) > 3 else 1, v[2] + ND[v[0]].shape[0])):
            a = ND[v[0]]
            (
                q.oval(v[1] + a.shape[1] // 2, v[2] + a.shape[0] - 1, a.shape[1] * 0.48, 2, col="#3a2040", k=0.25)
                if len(v) < 4
                else None
            )
            q.blit(a, v[1], v[2])
        if "chan" in sys.argv:
            [
                q.frame(i * 8, k * 8, 8, 8, "#ff0000")
                for k, r in enumerate(j["chan"])
                for i, c in enumerate(r)
                if c == "#"
            ]
        if x + q.w > 1290:
            x = 0
            y += hh + 4
            hh = 0
        X.blit(np.dstack([q.a, np.full(q.a.shape[:2], 255, np.uint8)]), x, y)
        x += q.w + 4
        hh = max(hh, q.h)
    print(y + hh, len(RM))
    X.out("/tmp/ph.png", 1)
