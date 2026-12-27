"""Every room behind a door. Run: phong.py [id ...] -> assets/ban_do/<id>.png + .json, previews /tmp/ph_<id>.png."""

import sys
import json
from noi_that import *
from ve_dat import luu_png, T

SAN = dict(
    go=("#e0a868", "#c98c50", "#a86c3e", "#eebc80"),
    go_dam=("#b07a56", "#94603f", "#744a38", "#c08c66"),
    gach=("#e8b89c", "#d49478", "#b87460", "#f4ccb4"),
    da=("#b4b0c0", "#9c98ac", "#7c788e", "#c8c4d2"),
    dat=("#d8b488", "#c49a6c", "#a87c54", "#e4c49c"),
    bong=("#f4ead8", "#d8c8b0", "#8cb4b8", "#ffffff"),
    chieu=("#e8dca0", "#d0c078", "#a89850", "#f4ecc0"),
    trang=("#e8eef4", "#ccd6e2", "#a8b4c8", "#ffffff"),
    rom=("#e8c878", "#d0a850", "#a88038", "#f8e0a0"),
)
TUONG = dict(
    voi=("#fbeccb", "#efd8a8", "#d8b884"),
    go=("#d8a06c", "#c08450", "#94603c"),
    tre=("#ecd890", "#d4ba68", "#a88c48"),
    gach=("#dc9478", "#c4745c", "#9c5448"),
    da=("#b8b4c4", "#a09cb0", "#7c788e"),
    xanh=("#cce4ec", "#aaccdc", "#84aac4"),
    hong=("#fbdcdc", "#efbcc0", "#d49aa4"),
    tim=("#dccdee", "#c0aadc", "#9c84bc"),
    luc=("#dcecc8", "#bcd4a0", "#94b47c"),
    trang=("#f8f8fc", "#e0e2ec", "#bcc0d0"),
)
RM = {}


def san(p, k, x, y, w, h):
    lt, ba, sh_, hi = SAN[k]
    p.rect(x, y, w, h, lt)
    r = rng(w * h)
    if k in ("go", "go_dam", "rom"):
        for j in range(y, y + h, 8):
            p.rect(x, j + 7, w, 1, sh_)
            p.rect(x, j, w, 1, hi)
            for i in range(x + int(r.integers(0, 40)), x + w, 46):
                p.rect(i, j, 1, 8, sh_)
                p.rect(i + 1, j + 1, 1, 6, hi)
        for _ in range(w * h // 500):
            i, j = x + int(r.integers(0, max(1, w - 8))), y + int(r.integers(0, h // 8)) * 8 + int(r.integers(2, 6))
            p.rect(i, j, int(r.integers(3, 8)), 1, ba)
    if k in ("gach", "da", "trang"):
        for j in range(y, y + h, 16):
            for i in range(x, x + w, 16):
                p.rect(i, j, min(16, x + w - i), 1, hi)
                p.rect(i, j, 1, min(16, y + h - j), hi)
                p.rect(i, j + 15, min(16, x + w - i), 1, sh_) if j + 15 < y + h else None
                p.rect(i + 15, j, 1, min(16, y + h - j), sh_) if i + 15 < x + w else None
                ((i // 16 + j // 16) % 2 == 0) and p.rect(
                    i + 1,
                    j + 1,
                    min(14, x + w - i - 1),
                    min(14, y + h - j - 1),
                    lt if k != "gach" else mix(lt, ba, 0.5),
                )
    if k == "bong":
        for j in range(y, y + h, 16):
            for i in range(x, x + w, 16):
                a, b = i + 8, j + 8
                p.rect(i, j, min(16, x + w - i), 1, ba)
                p.rect(i, j, 1, min(16, y + h - j), ba)
                if b + 4 > y + h or a + 4 > x + w:
                    continue
                for q in range(4):
                    p.rect(a - 4 + q, b - 1 - q, 2 * (4 - q), 1, sh_) if b - 1 - q >= y else None
                    p.rect(a - 4 + q, b + q, 2 * (4 - q), 1, sh_) if b + q < y + h else None
                p.rect(a - 1, b - 1, 2, 2, "#e07a5c")
    if k == "chieu":
        for j in range(y, y + h, 4):
            p.rect(x, j + 3, w, 1, ba)
        for i in range(x, x + w, 32):
            p.rect(i, y, 1, h, sh_)
    if k == "dat":
        for _ in range(w * h // 60):
            i, j = x + int(r.integers(0, w - 2)), y + int(r.integers(0, h))
            p.rect(i, j, 2, 1, (ba, hi)[int(r.integers(2))])


def phong(id, ten, w, h, s, t, items, cho=None, ra=None, tham=(), cao=3, cx=None, **ex):
    """w x h tiles, the top `cao` rows are the back wall, the bottom row holds the way out."""
    p = Pix("#1c1424", w=w * T, h=h * T)
    hi, ba, sh_ = TUONG[t]
    X0, X1, Y0, Y1 = 8, w * T - 8, cao * T, h * T - 8
    san(p, s, X0, Y0, X1 - X0, Y1 - Y0)
    p.rect(X0, 6, X1 - X0, Y0 - 6, hi)
    if t in ("go", "tre"):
        for i in range(X0, X1, 8):
            p.rect(i, 6, 1, Y0 - 6, sh_)
            p.rect(i + 1, 6, 1, Y0 - 6, mix(hi, "#ffffff", 0.3))
    if t in ("gach", "da"):
        for r_, j in enumerate(range(6, Y0, 6)):
            p.rect(X0, j + 5, X1 - X0, 1, ba)
            [p.rect(i, j, 1, 5, ba) for i in range(X0 + (r_ % 2) * 6, X1, 12)]
    p.rect(X0, 4, X1 - X0, 4, "#6b3a2c")
    p.rect(X0, 5, X1 - X0, 1, "#c98348")
    p.rect(X0, 8, X1 - X0, 3, ba)
    p.rect(X0, Y0 - 6, X1 - X0, 6, "#a8683e")
    p.rect(X0, Y0 - 6, X1 - X0, 1, "#e0a868")
    p.rect(X0, Y0 - 1, X1 - X0, 1, "#5a352c")
    p.shade(np.ones((5, X1 - X0), bool), X0, Y0, col="#3a2040", k=0.22)
    for x in (X0 - 4, X1):
        p.rect(x, 4, 4, Y1 - 4 + 4, "#8a5236")
        p.rect(x, 4, 1, Y1, "#c98348")
        p.shade(np.ones((Y1 - Y0, 3), bool), X0 if x < 99 and x < X0 else X1 - 3, Y0, col="#3a2040", k=0.14)
    c = int((cx if cx is not None else w / 2) * T)
    p.rect(X0 - 4, Y1, X1 - X0 + 8, 4, "#8a5236")
    p.rect(X0 - 4, Y1, X1 - X0 + 8, 1, "#c98348")
    san(p, s, c - 14, Y1, 28, 8)
    p.rect(c - 12, Y1 - 5, 24, 9, "#a83c4c")
    p.rect(c - 11, Y1 - 4, 22, 7, "#e07a6c")
    p.rect(c - 9, Y1 - 2, 18, 1, "#ffd28c")
    p.rect(c - 9, Y1, 18, 1, "#ffd28c")
    for x, y, a, b, co in tham:
        X, Y, A, B_ = int(x * T), int(y * T), int(a * T), int(b * T)
        p.rect(X, Y, A, B_, dk(co, 0.4))
        p.rect(X + 1, Y + 1, A - 2, B_ - 2, co)
        p.frame(X + 3, Y + 3, A - 6, B_ - 6, mix(co, "#fff2c0", 0.6))
        [p.rect(i, Y + B_, 1, 2, "#fff2c0") for i in range(X + 1, X + A - 1, 3)]
        for i in range(X + 8, X + A - 8, 12):
            for j in range(Y + 8, Y + B_ - 8, 10):
                p.rect(i, j, 3, 3, mix(co, "#fff2c0", 0.45))
    chan = np.zeros((h * 2, w * 2), bool)
    chan[: cao * 2] = True
    chan[:, :1] = chan[:, -1:] = True
    chan[-1:] = True
    chan[-1:, int((c - 12) // 8) : int((c + 12) // 8)] = False
    vat = []
    for it in items:
        n, x, y = it[:3]
        a = ND[n]
        hh, ww = a.shape[:2]
        X, Y = int(round(x * T - ww / 2)), int(round(y * T - hh))
        wall = y < cao - 0.2
        vat.append([n, X, Y] + ([1] if wall else []))
        d = it[3] if len(it) > 3 else None
        if not wall and d != 0:
            dep = d or (
                14
                if n.startswith(("giuong",)) and False
                else hh - 6 if n.startswith("giuong") else 8 if n in ("ghe", "ghe_dua", "den_dung", "cay_canh") else 13
            )
            x0, x1 = int(math.floor((X + 3) / 8)), int(math.ceil((X + ww - 3) / 8))
            y1 = int(math.ceil((Y + hh - 1) / 8))
            y0 = int(math.floor((Y + hh - dep) / 8))
            chan[max(0, y0) : y1, max(0, x0) : x1] = True
    q = p.a.astype(np.uint16) >> 3
    p.a[:] = ((q << 3) | (q >> 2)).astype(np.uint8)
    cho = {k: [int(v[0] * T), int(v[1] * T), v[2] if len(v) > 2 else "xuong"] for k, v in (cho or {}).items()}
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
phong(
    "nha_minh",
    "Nhà mình",
    12,
    11,
    "go",
    "voi",
    W_(3, 9)
    + [
        ("giuong_xanh", 2.1, 5.8),
        ("tivi", 5.2, 4.2),
        ("lich", 6.6, 2),
        ("ruong", 9.9, 4.2),
        ("ban_vua", 6, 7.4),
        ("ghe", 4.4, 7.4),
        ("tranh2", 5, 1.9),
        ("chum_to", 10.2, 9.4),
        ("den_dung", 3.7, 4.2),
        ("bang_den", 6, 2) if False else ("cui_nho", 9.8, 10) if False else ("chau", 1.4, 9.6),
    ],
    dict(
        giuong=(3.4, 5.4, "trai"),
        tivi=(5.2, 4.8, "len"),
        ruong=(9.9, 4.8, "len"),
        lich=(6.7, 3.9, "len"),
        vo=(8, 6),
        con=(4, 8.6),
    ),
    "nong_trai",
    [(4.4, 5, 3.6, 3.6, "#7cb870")],
)
phong(
    "nha_minh2",
    "Nhà mình",
    18,
    12,
    "go",
    "voi",
    W_(3, 8.6, 15)
    + [
        ("giuong_xanh", 2.1, 5.8),
        ("tivi", 5.2, 4.2),
        ("lich", 6.4, 2),
        ("ruong", 8.8, 4.2),
        ("tranh2", 4.8, 1.9),
        ("ban_an", 8, 8.2),
        ("ghe", 6, 8.2),
        ("ghe", 10, 8.2),
        ("den_dung", 3.7, 4.2),
        ("bep", 12.6, 4.2),
        ("ban_nau", 15, 4.4),
        ("tu_lanh", 16.9, 4.4),
        ("tu_go", 11, 4.2),
        ("chum_to", 16.6, 10.6),
        ("cay_canh", 1.4, 10.6),
    ],
    dict(
        giuong=(3.4, 5.4, "trai"),
        tivi=(5.2, 4.8, "len"),
        ruong=(8.8, 4.8, "len"),
        lich=(6.4, 3.9, "len"),
        bep=(12.6, 4.8, "len"),
        tu_lanh=(16.4, 5.2, "len"),
        vo=(13.6, 6),
        con=(5, 10),
    ),
    "nong_trai",
    [(5.4, 5.8, 5.2, 3.6, "#7cb870")],
)
phong(
    "nha_minh3",
    "Nhà mình",
    24,
    14,
    "go",
    "voi",
    W_(3.4, 9, 15, 20)
    + [
        ("giuong2_do", 2.5, 5.8),
        ("tu_ao", 5, 4.4),
        ("tivi", 7.6, 4.2),
        ("lich", 6.4, 2),
        ("tranh", 11.8, 2),
        ("ruong", 9.6, 4.2),
        ("ban_tho", 12, 4.4),
        ("ban_an", 8, 10),
        ("ghe", 6, 10),
        ("ghe", 10, 10),
        ("den_dung", 4.2, 6) if False else ("den_dung", 1.2, 8),
        ("bep", 16.2, 4.2),
        ("ban_nau", 18.6, 4.4),
        ("tu_go", 20.6, 4.2),
        ("tu_lanh", 22.4, 4.4),
        ("chum_to", 22.4, 12.4),
        ("cay_canh", 1.4, 12.6),
        ("ke_sach3", 16, 10) if False else ("dong_ho", 14, 2),
        ("ban_viet", 17, 10),
        ("ghe", 17, 11),
    ],
    dict(
        giuong=(4.4, 5.6, "trai"),
        tivi=(7.6, 4.8, "len"),
        ruong=(9.6, 4.8, "len"),
        lich=(6.4, 5, "len"),
        bep=(16.2, 4.8, "len"),
        tu_lanh=(21.8, 5.2, "len"),
        vo=(17.4, 6),
        con=(6, 12),
        noi=(5.4, 7.4),
    ),
    "nong_trai",
    [(5.4, 7.6, 5.2, 3.6, "#e07a6c"), (15, 8, 4, 3.6, "#6cacd8")],
)
phong(
    "nha_minh4",
    "Nhà mình",
    30,
    14,
    "go",
    "voi",
    W_(3.4, 9, 15, 20, 26)
    + [
        ("giuong2_do", 2.5, 5.8),
        ("tu_ao", 5, 4.4),
        ("tivi", 7.6, 4.2),
        ("lich", 6.4, 2),
        ("tranh", 11.8, 2),
        ("ruong", 9.6, 4.2),
        ("ban_tho", 12, 4.4),
        ("ban_an", 8, 10),
        ("ghe", 6, 10),
        ("ghe", 10, 10),
        ("den_dung", 1.2, 8),
        ("bep", 16.2, 4.2),
        ("ban_nau", 18.6, 4.4),
        ("tu_go", 20.6, 4.2),
        ("tu_lanh", 22.4, 4.4),
        ("chum_to", 15, 12.4),
        ("cay_canh", 1.4, 12.6),
        ("dong_ho", 14, 2),
        ("ban_viet", 17, 10),
        ("ghe", 17, 11),
        ("giuong_vang", 28.4, 5.8),
        ("giuong_hong", 25.8, 5.8),
        ("ruong", 28.4, 8.6),
        ("ke_sach2", 24.6, 9.6) if False else ("tu_go", 24, 9.6) if False else ("cay_canh", 28.6, 12.6),
    ],
    dict(
        giuong=(4.4, 5.6, "trai"),
        tivi=(7.6, 4.8, "len"),
        ruong=(9.6, 4.8, "len"),
        lich=(6.4, 5, "len"),
        bep=(16.2, 4.8, "len"),
        tu_lanh=(21.8, 5.2, "len"),
        vo=(17.4, 6),
        con=(26, 8.4),
        noi=(24, 6),
    ),
    "nong_trai",
    [(5.4, 7.6, 5.2, 3.6, "#e07a6c"), (15, 8, 4, 3.6, "#6cacd8"), (24.6, 7, 4, 3.6, "#f0c050")],
)
phong(
    "chuong_ga",
    "Chuồng gà",
    14,
    11,
    "rom",
    "go",
    W_(7)
    + [("thung_xuat", 1.8, 4), ("o_ga", 11.8, 4), ("may_xot", 4, 4.2), ("bao_hat", 5.6, 3.8)]
    + [("mang_co", 3.2 + i * 2.6, 6.4) for i in range(4)],
    dict(thung=(1.8, 4.6, "len"), o=(11.8, 4.8, "len"), may=(4, 4.8, "len"), kho=(5.6, 4.6, "len")),
    "nong_trai",
)
phong(
    "chuong_bo",
    "Chuồng gia súc",
    18,
    13,
    "rom",
    "gach",
    W_(5, 13)
    + [("thung_xuat", 1.8, 4), ("may_pho_mai", 14.6, 4.2), ("may_len", 16.4, 4.2), ("dong_rom", 4.2, 4.2)]
    + [("mang_co", 2.4 + i * 3.2, 7.2) for i in range(5)],
    dict(thung=(1.8, 4.6, "len"), may=(14.6, 4.8, "len"), may2=(16.4, 4.8, "len"), kho=(4.2, 4.8, "len")),
    "nong_trai",
)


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
        ("quay_tap_hoa", 6, 6),
        ("ke_hat", 9.6, 3.9),
        ("ke_an", 12.8, 3.9),
        ("ke_do", 15.2, 7.2) if False else ("ke_do", 14.8, 7.4),
        ("lich", 7.4, 2),
        ("chum_to", 11.6, 7.4),
        ("bao_hat", 3.2, 9.6),
        ("bao_hat", 4.2, 10),
        ("ban_co", 12.4, 10.2),
        ("ghe", 10.9, 10),
        ("ghe", 14, 10),
        ("den_treo", 6, 1.6),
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
)
tiem(
    "quan_ba_noi",
    "Quán Ba Nồi",
    21,
    14,
    "gach",
    "voi",
    W_(9, 18)
    + [
        ("quay_quan", 6.2, 6.2),
        ("bep", 4, 4),
        ("ke_ruou", 7.4, 3.9),
        ("chum_to", 12, 4),
        ("chum_to", 13.2, 4),
        ("ban_xoi", 11.6, 7.8),
        ("ban_sang", 16.6, 6),
        ("ban3_do", 16.4, 10.4),
        ("ban_do", 11, 11.2) if False else ("ban_do", 10.8, 11.4),
        ("ghe", 14.9, 5.8),
        ("ghe", 18.3, 5.8),
        ("ghe", 14, 10.2),
        ("ghe", 18.8, 10.2),
        ("ghe", 9, 11.2),
        ("ghe", 12.6, 11.2),
        ("tranh", 15, 2),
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
    W_(4.6, 11.6)
    + [
        ("ban_tho", 8, 4),
        ("ban_tra", 8, 7.8),
        ("ghe_dua", 6.2, 7.8),
        ("ghe_dua", 9.8, 7.8),
        ("ke_sach3", 13, 4),
        ("giuong_tim", 14.6, 9.6) if False else ("tu_ao", 14.4, 8),
        ("dong_ho", 6, 2),
        ("tranh2", 10, 2),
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
    W_(5, 16)
    + [
        ("ke_sach3", 8.2, 4),
        ("ke_sach3", 11.3, 4),
        ("ke_sach3", 19, 4),
        ("ke_sach3", 19, 7.6),
        ("quay3_vua", 5, 6.4),
        ("bang_den", 14.4, 2.2) if False else ("bang_den", 13.6, 2.1),
        ("ban3_vua", 13.4, 8),
        ("ban3_vua", 13.4, 11),
        ("ghe", 11.4, 8),
        ("ghe", 15.4, 8),
        ("ghe", 11.4, 11),
        ("ghe", 15.4, 11),
        ("dong_ho", 3.2, 2),
        ("ban_viet", 7.6, 10.8),
        ("ghe", 6, 10.6),
        ("cay_canh", 1.3, 11.6),
        ("cay_canh", 20.8, 11.6),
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
        ("ghe_dai_", 4, 10) if False else ("ghe", 3.4, 9.8),
        ("ghe", 5, 9.8),
        ("cay_canh", 16.6, 10.6),
        ("dong_ho", 7.2, 2),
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
        ("tranh", 9.8, 1.6) if False else ("dong_ho", 8, 2),
        ("ban_viet", 10.4, 8.6),
        ("cay_canh", 1.3, 9.6),
    ],
    dict(quay=(6, 4.6), quay2=(4.6, 4.6), khach=(6, 6.9, "len")),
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
    W_(5, 13)
    + [
        ("khung_cui", 5, 5.2),
        ("khung_cui", 9, 5.2),
        ("guong_to", 12, 5),
        ("ke_vai3", 15.4, 4),
        ("ban_may", 14, 8),
        ("quay3_do", 5.4, 8.6),
        ("ke_vai2", 8.6, 9.6) if False else ("nong_tam", 9.6, 9.6),
        ("nong_tam", 11.8, 10.4),
        ("ghe", 15.9, 7.8),
        ("tranh2", 8, 1.8),
        ("cay_canh", 16.6, 10.6),
    ],
    dict(
        quay=(5.4, 7.2),
        khach=(5.4, 9.6, "len"),
        det1=(3.6, 6, "phai") if False else (5, 5.8, "len"),
        det2=(9, 5.8, "len"),
        to=(12, 5.7, "len"),
        may=(15.9, 7.6, "trai"),
        tam=(10.6, 8.4),
    ),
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
        ("tranh2", 4, 2),
        ("den_treo", 3, 1.6),
        ("den_treo", 9, 1.6),
        ("ke_lo2", 9.6, 4),
        ("ghe", 6, 7.6),
        ("dong_ho", 7.6, 2),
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
    W_(6) + [("giuong_luc", 9.4, 5.6), ("ban_tra", 5, 6.4), ("ghe", 3.4, 6.2), ("chum_to", 1.4, 8.6), ("bep", 4, 4)],
    dict(quay=(5, 4.9), khach=(5, 7.4, "len"), ghe=(3.4, 6, "phai")),
)
tiem(
    "nha_hao",
    "Nhà ông Hào",
    24,
    14,
    "bong",
    "trang",
    W_(5, 19)
    + [
        ("ban_tho", 12, 4),
        ("tranh", 8.4, 2),
        ("tranh", 15.6, 2),
        ("dong_ho", 6.8, 2),
        ("ban3_do", 12, 8),
        ("ghe_dua", 9.6, 7.8),
        ("ghe_dua", 14.4, 7.8),
        ("tu_ao", 4, 4.2),
        ("ke_ruou", 20, 4),
        ("ruong", 22.4, 4),
        ("cau_thang", 22, 9),
        ("cay_canh", 1.4, 12.6),
        ("cay_canh", 22.6, 12.6),
        ("guong", 17.6, 2.2),
        ("ban_boi", 5, 10) if False else ("ban1_do", 5, 9.6),
        ("den_treo", 10.4, 1.6),
        ("den_treo", 13.6, 1.6),
    ],
    dict(
        quay=(12, 5.2),
        khach=(12, 9.4, "len"),
        ghe1=(9.6, 7.6, "phai"),
        ghe2=(14.4, 7.6, "trai"),
        guong=(17.6, 4.2, "len"),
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
        ("den_treo", 5, 1.6),
        ("den_treo", 11, 1.6),
        ("chum_to", 4, 4),
        ("chum_to", 12, 4),
        ("cay_canh", 14.6, 11.6),
        ("quay2_do", 12.6, 8),
        ("tranh2", 6, 1.9),
        ("tranh2", 10, 1.9),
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
        ("den_treo", 13, 1.4),
        ("ban3_do", 6, 8),
        ("ban3_do", 20, 8),
        ("ban3_do", 6, 11.6),
        ("ban3_do", 20, 11.6),
        ("chum_to", 2, 4),
        ("chum_to", 24, 4),
        ("tranh", 4, 2),
        ("tranh", 22, 2),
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
    W_(5, 11)
    + [
        ("quay_trung", 6, 6),
        ("ke_do", 13, 4),
        ("o_ga", 9.6, 4),
        ("bao_hat", 11, 3.9),
        ("ban_an", 11, 8.6),
        ("ghe", 9.2, 8.4),
        ("ghe", 12.8, 8.4),
        ("tranh2", 7.6, 1.8),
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
    W_(5, 11)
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
    W_(5, 11)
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
    W_(6)
    + [
        ("ban_an", 6, 6.8),
        ("ghe", 4.2, 6.6),
        ("ghe", 7.8, 6.6),
        ("giuong_xanh", 10.4, 5.6),
        ("ke_do", 4, 4),
        ("chum_to", 10.4, 8.6),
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
        ("cui_nho", 6.6, 3.8),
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
    W_(5, 11)
    + [
        ("quay_mat", 5.6, 6),
        ("ke_an", 8.4, 4),
        ("ban_ve", 11, 7),
        ("ghe", 9.2, 6.8),
        ("to_ong_", 12, 4) if False else ("chum_to", 12.6, 4),
        ("chum_to", 11.4, 4),
        ("cay_canh", 1.3, 9.6),
        ("cay_canh", 12.6, 9.6),
    ],
    dict(quay=(5.6, 4.6), khach=(5.6, 6.9, "len"), nen=(9.2, 6.6, "phai")),
    "xom_tren",
)
tiem(
    "nha_roi",
    "Nhà rối ông Rối",
    15,
    11,
    "go_dam",
    "voi",
    W_(5)
    + [
        ("gia_roi", 8.6, 3.6, 0),
        ("gia_roi", 11.8, 3.6, 0),
        ("ban_moc", 7, 7),
        ("ghe", 9.4, 6.8),
        ("ruong", 13, 7),
        ("tu_go", 13, 4.2),
        ("cay_canh", 1.3, 9.6),
        ("ban1_do", 11, 9.4),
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
        ("den_treo", 6.6, 1.6),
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
        ("nong_tam", 3.4, 9.6) if False else ("cay_canh", 1.3, 9.6),
        ("tranh2", 8, 1.6) if False else ("lich", 7.4, 1.9),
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
    W_(5, 11)
    + [
        ("ke_do", 4.6, 4),
        ("ban_an", 7, 7),
        ("ghe", 5.2, 6.8),
        ("ghe", 8.8, 6.8),
        ("be_ren", 9, 4.4) if False else ("cui", 8.6, 4),
        ("cui", 9.8, 4.2),
        ("giuong_luc", 12.4, 5.6),
        ("ke_lo2", 11.6, 9.6) if False else ("chum_to", 12.4, 9.4),
        ("cay_canh", 1.3, 9.6),
    ],
    dict(quay=(7, 5.4), khach=(7, 8.2, "len"), ghe1=(5.2, 6.6, "phai"), ghe2=(8.8, 6.6, "trai")),
    "rung",
)
tiem(
    "nha_chai",
    "Nhà ông Chài",
    15,
    11,
    "go",
    "xanh",
    W_(5, 11)
    + [
        ("quay_ca", 6, 6),
        ("ke_ca", 9.4, 4),
        ("can_treo", 12, 2),
        ("can_treo", 13, 2),
        ("ban_an", 11, 8.4),
        ("ghe", 9.2, 8.2),
        ("ghe", 12.8, 8.2),
        ("chum_to", 13.6, 4),
        ("bang_den", 7.4, 2) if False else ("dong_ho", 7.4, 2),
        ("cay_canh", 1.3, 9.6),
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
        ("luoi_treo", 9.4, 4.2),
        ("ban_an", 6, 6.8),
        ("ghe", 4.2, 6.6),
        ("ghe", 7.8, 6.6),
        ("giuong_xanh", 11.4, 5.6),
        ("chum_to", 4, 4),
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
        ("ke_an", 14, 9.6) if False else ("chum_to", 14.4, 9.4),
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
for id_, ten_ in (("mo_thac", "Mỏ Thác"), ("mo_ho", "Mỏ Hồ")):
    phong(
        id_,
        ten_,
        15,
        11,
        "da",
        "da",
        [
            ("ke_da", 3.4, 3.9),
            ("ke_dung_cu", 11.6, 3.9),
            ("cua_trong", 7.5, 3.05, 0),
            ("den_treo", 6, 1.8),
            ("den_treo", 9, 1.8),
            ("thung_ruou", 1.8, 8.6),
            ("cui_nho", 12.8, 8.4),
            ("ban_dam", 4, 7),
        ],
        dict(xuong=(7.5, 3.9, "len"), quay=(4, 5.4), khach=(4, 8, "len")),
        "nui",
    )
if __name__ == "__main__":
    d = "../assets/ban_do"
    os.makedirs(d, exist_ok=True)
    for n in sys.argv[1:] or RM:
        p, j = RM[n]
        luu_png(p.a, f"{d}/{n}.png")
        json.dump(j, open(f"{d}/{n}.json", "w"), ensure_ascii=False, separators=(",", ":"))
    X = Pix("#000000", w=1290, h=1330)
    x = y = 0
    hh = 0
    for n, (p, j) in RM.items():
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
