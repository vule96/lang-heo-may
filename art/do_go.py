"""Furniture of rooms, seen a little from above, to the measure of the people who use it. It replaces the pictures of
noi_that.py name by name: ND[name]. Look at all of it: do_go.py -> /tmp/do_go.png."""

import math

from noi_that import ND, VAT
from nha_trong import *
from nha_trong import SON

R1 = np.random.default_rng(5).random(997)


def cat(a):
    """Without the empty rim."""
    z = a[..., 3] > 0
    ys, xs = np.nonzero(z.any(1))[0], np.nonzero(z.any(0))[0]
    return a[ys[0] : ys[-1] + 1, xs[0] : xs[-1] + 1].copy()


def go_ngang(b, x, y, w, h, p, seed=1):
    """A piece of board lying across: middle tone with grain."""
    b.R(x, y, w, h, p[1])
    for i in range(w * h // 30):
        a, c, l = int(R1[(i * 7 + seed) % 997] * w), int(R1[(i * 13 + seed * 3) % 997] * h), 2 + int(R1[(i * 5 + seed) % 997] * 6)
        b.R(x + a, y + c, min(l, w - a), 1, (p[0], p[2])[i % 2] if i % 3 else mix(p[1], p[2], 0.5))


def mat(b, x, y, w, d, p, seed=1):
    """The top of a table or a counter, d deep, with its front edge."""
    b.R(x, y, w, d + 4, p[4])
    go_ngang(b, x + 1, y + 1, w - 2, d, p, seed)
    b.R(x + 1, y + 1, w - 2, 1, p[0]), b.R(x + 1, y + 1, 1, d, p[0]), b.R(x + w - 2, y + 2, 1, d - 1, p[2])
    b.R(x + 1, y + d + 1, w - 2, 2, p[2]), b.R(x + 1, y + d, w - 2, 1, mix(p[1], p[0], 0.6))
    b.a[y, x] = b.a[y, x + w - 1] = 0


def mat_truoc(b, x, y, w, h, p, n=None, keo=False):
    """The front of a counter or a chest: n panels, or drawers with knobs."""
    b.R(x, y, w, h, p[4]), b.R(x + 1, y, w - 2, h - 1, p[1])
    b.R(x + 1, y, 2, h - 1, p[0]), b.R(x + w - 3, y, 2, h - 1, p[2])
    n = n or max(1, round((w - 4) / 17))
    s = (w - 4) / n
    for i in range(n):
        a, z = int(x + 2 + i * s), int(x + 2 + (i + 1) * s)
        q = z - a
        b.R(a + 1, y + 2, q - 2, h - 6, p[3]), b.R(a + 2, y + 3, q - 4, h - 8, mix(p[1], p[2], 0.4))
        b.R(a + 2, y + 3, q - 4, 1, p[2]), b.R(a + 2, y + h - 6, q - 4, 1, p[0]), b.R(z - 3, y + 3, 1, h - 8, mix(p[1], p[0], 0.5))
        if keo:
            b.R(a + q // 2 - 2, y + h // 2 - 1, 4, 2, "#ffe07c"), b.R(a + q // 2 - 2, y + h // 2 + 1, 4, 1, p[3])
    b.R(x + 1, y + h - 3, w - 2, 2, p[3])


def bay(b, items, y, x0=3, x1=None):
    """Things on a surface, their feet about row y."""
    x1 = x1 or b.w - 3
    q = [VAT[k] if isinstance(k, str) else k for k in items]
    s = (x1 - x0) / max(1, len(q))
    for i, a in enumerate(q):
        X, Y = int(x0 + i * s + (s - a.shape[1]) / 2), y - a.shape[0] - (i % 2) * 2
        z = b.o(X + 2, Y + a.shape[0] - 1, a.shape[1] - 3, 2)
        b.toi(z, 0.25)
        b.dan(a, X, Y)


def quay(w, son="vua", items=(), khan=None):
    """A counter: customers stand below it."""
    p = SON[son]
    b = Nha(w, 46)
    mat(b, 0, 10, w, 13, p, w)
    if khan:
        b.R(3, 12, w - 6, 11, khan), b.R(3, 12, w - 6, 1, tone_k(khan, 0.4))
        for i in range(4, w - 6, 5):
            b.R(i, 24, 3, 2, tone_k(khan, 0.3))
    mat_truoc(b, 1, 26, w - 2, 20, p)
    bay(b, items, 21)
    return b.a


def chan(b, x, y, h, p):
    b.R(x, y, 5, h, p[4]), b.R(x + 1, y, 3, h - 1, p[2]), b.R(x + 1, y, 1, h - 1, p[1])


def ban(w, son="vua", items=(), d=15, khan=None, cao=36):
    """A table on four legs."""
    p = SON[son]
    b = Nha(w, cao)
    y = cao - d - 15
    b.R(4, y + d + 4, w - 8, 5, mix(p[4], p[3], 0.4))
    chan(b, 2, y + d + 3, 12, p), chan(b, w - 7, y + d + 3, 12, p)
    mat(b, 0, y, w, d, p, w + d)
    if khan:  # a cloth hanging down in front
        c, k = khan
        b.R(2, y, w - 4, d + 7, dk(c, 0.5)), b.R(3, y + 1, w - 6, d + 5, c)
        for i in range(3, w - 4, 6):
            for j in range(y + 1, y + d + 5, 6):
                if (i // 6 + (j - y) // 6) % 2 == 0:
                    b.R(i, j, min(6, w - 3 - i), min(6, y + d + 6 - j), k)
        b.R(3, y + d, w - 6, 1, dk(c, 0.22)), b.R(3, y + 1, w - 6, 1, tone_k(c, 0.5))
        for i in range(3, w - 4, 4):
            b.R(i, y + d + 6, 2, 1, dk(c, 0.3))
    bay(b, items, y + d - 1)
    return b.a


def hang(b, x, y, w, h, kieu, seed):
    """What stands on one shelf."""
    r = rng(seed)
    if kieu == "sach":
        i = x
        while i < x + w - 2:
            n, q = int(r.integers(3, 6)), int(r.integers(h - 5, h))
            n = min(n, x + w - i)
            if r.random() < 0.1 and i < x + w - 12:  # some lie on their sides
                for k in range(3):
                    c = ("#ee6050", "#5c98d8", "#f0c050")[k]
                    b.R(i, y + h - 3 * k - 3, 10, 3, c), b.R(i, y + h - 3 * k - 3, 10, 1, tone_k(c, 0.4)), b.R(i, y + h - 3 * k - 1, 10, 1, dk(c, 0.35))
                i += 11
                continue
            c = ("#e85848", "#4f8ed0", "#54a868", "#f0b84c", "#9068bc", "#f0dcb0", "#48b0a4", "#c46c50", "#38567c")[int(r.integers(9))]
            b.R(i, y + h - q, n, q, c), b.R(i, y + h - q, 1, q, tone_k(c, 0.4)), b.R(i + n - 1, y + h - q, 1, q, dk(c, 0.4)), b.R(i, y + h - q, n, 1, tone_k(c, 0.5))
            if n > 3:
                b.R(i + 1, y + h - q + 3, n - 2, 1, "#ffe8a8"), b.R(i + 1, y + h - 4, n - 2, 1, "#ffe8a8")
            i += n
    elif kieu == "lo":
        for k, i in enumerate(range(x + 1, x + w - 6, 8)):
            c = ("#8fd07c", "#f0b84c", "#6cc4e8", "#ee7a6a", "#c8a4e8", "#f4e8b0")[(k * 3 + seed) % 6]
            t = 10 - (k + seed) % 3 * 2
            b.B(i, y + h - t, 7, t, c, dk(c, 0.55)), b.R(i + 1, y + h - t - 2, 5, 3, "#8c5a3c"), b.R(i + 1, y + h - t - 2, 5, 1, "#c89060")
            b.R(i + 1, y + h - t + 2, 1, t - 4, "#ffffff"), b.R(i + 3, y + h - t + 3, 3, 3, "#fff8e4")
    elif kieu == "vai":
        for k, i in enumerate(range(x + 1, x + w - 8, 9)):
            c = ("#f48eb0", "#5a7ad0", "#8fd07c", "#ffd24d", "#9a72c4", "#f08a3c", "#e85c50")[(k + seed) % 7]
            b.B(i, y + 2, 9, h - 2, c, dk(c, 0.5)), b.R(i + 1, y + 3, 2, h - 4, tone_k(c, 0.45)), b.R(i + 6, y + 3, 1, h - 4, dk(c, 0.2))
            for j in range(y + 5, y + h - 2, 4):
                b.R(i + 3, j, 2, 2, tone_k(c, 0.7))
    elif kieu == "thu":
        for k, i in enumerate(range(x, x + w - 9, 11)):
            b.R(i, y, 1, h, "#4c342c")
            if (k * 5 + seed) % 4:
                t = (k + seed) % 3
                b.B(i + 2, y + h - 9 + t, 8, 7 - t, "#fffdf2", "#a8906c"), b.R(i + 3, y + h - 8 + t, 3, 1, "#d8c49c"), b.R(i + 7, y + h - 7 + t, 2, 2, "#e85c50")
    elif kieu == "bat":
        for k, i in enumerate(range(x + 1, x + w - 8, 10)):
            c = ("#ffffff", "#8cc4ec", "#f4b0a0")[(k + seed) % 3]
            q = np.hypot((b.xx - i - 4) / 4.6, (b.yy - y - h + 6) / 5.4)
            b.put(q <= 1.05, "#6c7898"), b.put(q <= 0.84, c), b.put(q <= 0.5, "#e8f0f8"), b.put(q <= 0.22, "#5c8cc8")


def ke(w, rows, son="vua", h=None, dinh=()):
    """Shelves against a wall. A row is a kind of thing (hang) or a list of pictures. dinh: what stands on top."""
    p = SON[son]
    s = 19
    top = 10 if dinh else 0
    h = h or len(rows) * s + 12
    b = Nha(w, h + top)
    y0 = top
    b.R(0, y0, w, h, p[4])
    b.R(1, y0 + 1, w - 2, 5, p[1]), b.R(1, y0 + 1, w - 2, 1, p[0]), b.R(1, y0 + 5, w - 2, 1, p[2])
    b.R(1, y0 + 6, 3, h - 7, p[1]), b.R(1, y0 + 6, 1, h - 7, p[0]), b.R(w - 4, y0 + 6, 3, h - 7, p[2]), b.R(w - 4, y0 + 6, 1, h - 7, p[1])
    b.R(4, y0 + 6, w - 8, h - 8, mix(p[3], "#241420", 0.45))
    for j, it in enumerate(rows):
        y = y0 + 6 + (j + 1) * s - 3
        b.toi(b.o(4, y - s + 3, w - 8, 4), 0.4)
        if isinstance(it, str):
            hang(b, 5, y - 15, w - 10, 15, it, w + j * 7)
        else:
            bay(b, it, y + 1, 4, w - 4)
        b.R(4, y, w - 8, 3, p[1]), b.R(4, y, w - 8, 1, p[0]), b.R(4, y + 3, w - 8, 1, p[4])
    b.R(1, y0 + h - 4, w - 2, 3, p[2])
    if dinh:
        bay(b, dinh, y0 + 3)
    return b.a


def tu(w, h, son="vua", canh=2):
    """A cupboard with doors."""
    p = SON[son]
    b = Nha(w, h)
    b.R(0, 3, w, h - 3, p[4]), b.R(1, 4, w - 2, h - 6, p[1])
    b.R(0, 0, w, 6, p[4]), b.R(1, 1, w - 2, 4, p[1]), b.R(1, 1, w - 2, 1, p[0]), b.R(1, 4, w - 2, 1, p[2])  # cornice
    s = (w - 4) // canh
    for i in range(canh):
        x = 2 + i * s
        b.R(x, 8, s - 1, h - 14, p[3]), b.R(x + 1, 9, s - 3, h - 16, p[1]), b.R(x + 1, 9, s - 3, 1, p[0]), b.R(x + 1, 9, 1, h - 16, p[0])
        for y, q in ((12, (h - 26) // 2), (15 + (h - 26) // 2, h - 26 - (h - 26) // 2)):
            b.R(x + 3, y, s - 7, q, p[3]), b.R(x + 4, y + 1, s - 9, q - 2, mix(p[1], p[0], 0.25)), b.R(x + 4, y + q - 2, s - 9, 1, p[2])
        k = x + s - 5 if i == 0 and canh > 1 else x + 1
        b.R(k, h // 2 + 1, 2, 5, "#ffe07c"), b.R(k, h // 2 + 5, 2, 1, "#a87820")
    b.R(1, h - 5, w - 2, 3, p[2]), b.R(1, h - 5, w - 2, 1, p[0])
    b.R(2, h - 2, 5, 2, p[4]), b.R(w - 7, h - 2, 5, 2, p[4])
    return b.a


def giuong(c, doi=False, son="vua", kieu=0):
    """A bed with its head to the wall: carved board, pillows, a quilt."""
    p = SON[son]
    w, h = (50 if doi else 32), 58
    b = Nha(w, h)
    # the head
    m = (b.yy >= 3 + np.abs(b.xx - (w - 1) / 2) ** 2 * 5 / (w / 2) ** 2) & (b.yy < 17)
    b.put(nb(m) | m, p[4]), b.put(m & (b.xx > 0) & (b.xx < w - 1), p[1])
    e = m & ~sh(m, 0, 1)
    b.put(e, p[0]), b.put(sh(e, 0, 4) & m, p[2]), b.put(sh(e, 0, 5) & m, p[0])
    b.R(w // 2 - 2, 8, 5, 4, p[2]), b.R(w // 2 - 1, 9, 3, 2, p[0])
    for x in (0, w - 5):
        b.B(x, 2, 5, 16, p[1], p[4]), b.R(x + 1, 3, 1, 14, p[0]), b.R(x + 1, 0, 3, 3, p[4]), b.R(x + 2, 1, 1, 1, "#ffe07c")
    # sheet and pillows
    b.R(1, 16, w - 2, 38, p[4]), b.R(2, 16, w - 4, 37, "#fffaf0"), b.R(2, 16, w - 4, 2, "#d8ccd4")
    for x, q in ((4, w - 8),) if not doi else ((4, 20), (26, 20)):
        b.B(x, 18, q, 10, "#ffffff", "#b4a8bc"), b.R(x + 1, 26, q - 2, 1, "#dcd4e0"), b.R(x + 2, 19, q - 6, 1, "#f4f0fa")
        b.R(x + q // 2 - 3, 23, 7, 1, "#e4dce8")
    # the quilt, its upper end folded back
    hi, sh_, dp = tone_k(c, 0.42), dk(c, 0.18), dk(c, 0.40)
    b.R(2, 31, w - 4, 23, c)
    for i in range(2, w - 2, 7):
        for j in range(36, 54, 7):
            k = ((i - 2) // 7 + (j - 36) // 7) % 2
            if k:
                b.R(i, j, min(7, w - 2 - i), min(7, 54 - j), mix(c, hi, 0.45))
            u, v = i + 3, j + 3
            if u < w - 4 and v < 53:
                f = "#fff4d0" if k else hi
                b.R(u - 1, v, 3, 1, f), b.R(u, v - 1, 1, 3, f), b.R(u, v, 1, 1, dp)
    b.R(2, 31, w - 4, 5, "#fffaf0"), b.R(2, 35, w - 4, 1, "#d4c8d0"), b.R(2, 36, w - 4, 1, dp)
    b.R(2, 31, 1, 23, hi), b.R(w - 3, 36, 1, 18, sh_), b.R(w - 4, 36, 1, 18, sh_)
    # the foot
    b.R(0, 52, w, 6, p[4]), b.R(1, 53, w - 2, 3, p[1]), b.R(1, 53, w - 2, 1, p[0]), b.R(1, 56, w - 2, 1, p[3])
    return b.a


# ---------------------------------------------------------------- counters, tables, shelves
for son in ("sang", "vua", "dam", "do", "trang", "tre"):
    for w_, n_ in ((32, 2), (48, 3)):
        ND[f"quay{n_}_{son}"] = quay(w_, son)
        ND[f"ban{'' if n_ == 2 else n_}_{son}"] = ban(w_, son)
    ND[f"ban1_{son}"] = ban(22, son, d=12, cao=30)
for n_, w_, son, it, kh in (
    ("tap_hoa", 64, "sang", ("cu_cai", "trung", "ca_chua"), None),
    ("quan", 80, "do", ("ruou_nep", "ca_kho", "banh_ran", "ruou_nep"), None),
    ("thuoc", 56, "trang", ("ngai_cuu", "gung"), "#9cd8c4"),
    ("thu", 56, "luc", ("thu",), None),
    ("mat", 48, "tre", ("mat_ong", "mat_ong"), None),
    ("che", 48, "tre", ("tra_kho", "hoa_che"), "#a8cc84"),
    ("ren", 48, "dam", ("bua", "cuoc"), None),
    ("sua", 48, "vua", ("sua_bo", "sua_bo"), None),
    ("trung", 48, "sang", ("trung", "trung_vit"), "#f8d07c"),
    ("moc", 48, "vua", ("riu",), None),
    ("gom", 48, "vua", ("chum",), None),
    ("qua", 48, "luc", ("cam", "trai_man"), None),
    ("ca", 48, "xanh", ("ca_chep", "ca_loc"), None),
):
    ND["quay_" + n_] = quay(w_, son, it, kh)
ND["ke_hat"] = ke(48, [("cu_cai", "khoai_tay", "bap_cai"), ("dua_leo", "dau_tay", "su_hao")], "sang")
ND["ke_do"] = ke(48, [("gui_may", "phan_u", "binh_tuoi"), ("go", "chum", "da")], "vua")
ND["ke_an"] = ke(48, [("com_nam", "banh_ran", "mat_ong"), ("tra_kho", "trung", "sua_bo")], "sang")
ND["ke_ruou"] = ke(48, [("ruou_nep", "ruou_nep", "ruou_nep"), ("mat_ong", "ruou_nep", "mat_ong")], "dam")
ND["ke_gom"] = ke(48, ["bat", ("chum", "chum", "chum")], "vua")
ND["ke_dung_cu"] = ke(48, [("cuoc", "riu", "bua"), ("liem", "can_cau", "cuoc")], "dam")
ND["ke_ca"] = ke(48, [("ca_chep", "vo_so", "ca_loc"), ("can_cau", "ngoc_trai", "vo_so")], "xanh")
ND["ke_qua"] = ke(48, [("cam", "trai_hong", "xoai"), ("trai_man", "trai_vai", "buoi_da_xanh")], "luc")
ND["ke_pho_mai"] = ke(34, [("sua_bo", "sua_bo"), ("len_cuu", "sua_bo")], "vua")
ND["ke_da"] = ke(48, [("quang_dong", "quang_bac", "quang_vang"), ("hong_ngoc", "lam_ngoc", "thach_anh")], "dam")
for i, w_ in ((2, 32), (3, 48)):
    ND[f"ke_sach{i}"] = ke(w_, ["sach", "sach"], "vua", 54)
    ND[f"ke_vai{i}"] = ke(w_, ["vai", "vai"], "sang")
    ND[f"ke_lo{i}"] = ke(w_, ["lo", "lo"], "trang")
    ND[f"ke_thu{i}"] = ke(w_, ["thu", "thu"], "luc")
ND["ke_bat"] = ke(34, ["bat", "lo"], "sang")
ND["ban_viet"] = ban(36, "vua", ("sach",))
ND["ban_an"] = ban(40, "vua", ("com_nam", "ca_kho"), khan=("#fff6e8", "#f09c94"))
ND["ban_moc"] = ban(48, "sang", ("riu", "go"))
ND["ban_nau"] = ban(40, "sang", ("bap_cai", "ca_rot"))
ND["ban_ve"] = ban(36, "sang", ("hoa_lam", "thu"))
ND["ban_xoi"] = ban(32, "do", ("banh_ran", "ruou_nep"))
ND["ban_may"] = ban(36, "vua", ("keo", "len_cuu"))
ND["ban_boi"] = ban(32, "do", ("cau_xem",), khan=("#8c5cc0", "#7448a4"))


def ban_co():
    b = Nha(28, 36)
    b.dan(ban(28, "sang"), 0, 0)
    for j in range(6):
        for i in range(8):
            b.R(6 + i * 2, 8 + j * 2, 2, 2, ("#fff2cc", "#8c5a3c")[(i + j) % 2])
    for x, y, c in ((7, 8, "#d84038"), (13, 9, "#d84038"), (18, 8, "#2c2438"), (11, 15, "#2c2438"), (17, 14, "#2c2438")):
        b.R(x, y, 3, 3, c), b.R(x, y, 2, 1, tone_k(c, 0.4))
    return b.a


def ban_tra():
    """A low table with a teapot, cups and a plate of cakes."""
    b = Nha(34, 34)
    b.dan(ban(34, "dam", d=16, cao=34), 0, 0)
    y = 11
    b.R(8, y + 2, 12, 7, "#3c70b0"), b.R(9, y + 1, 10, 7, "#5c98d8"), b.R(10, y + 2, 4, 2, "#c4e4fc"), b.R(12, y - 1, 4, 2, "#3c70b0"), b.R(19, y + 3, 3, 2, "#3c70b0"), b.R(6, y + 2, 2, 4, "#3c70b0")
    for x, yy_ in ((23, y - 1), (27, y + 3), (22, y + 6)):
        b.R(x, yy_, 5, 4, "#5c7898"), b.R(x + 1, yy_, 3, 3, "#ffffff"), b.R(x + 1, yy_, 3, 1, "#8cb86c")
    return b.a


def ghe(p="vua"):
    q = SON[p]
    b = Nha(16, 17)
    chan(b, 1, 7, 10, q), chan(b, 10, 7, 10, q)
    b.R(4, 11, 8, 2, q[4]), b.R(4, 11, 8, 1, q[2])
    m = np.hypot((b.xx - 7.5) / 8, (b.yy - 4.5) / 4.6)
    b.put(m <= 1.02, q[4]), b.put(m <= 0.86, q[1]), b.put((m <= 0.86) & (b.yy < 4), q[0])
    b.put((m <= 0.5) & (m > 0.36), q[2])
    b.R(1, 8, 14, 1, q[3])
    return b.a


def ghe_dua(p="vua"):
    q = SON[p]
    b = Nha(17, 28)
    b.B(1, 0, 15, 14, q[1], q[4]), b.R(2, 1, 13, 2, q[0]), b.R(4, 4, 9, 7, q[4]), b.R(5, 4, 2, 7, q[1]), b.R(8, 4, 2, 7, q[1]), b.R(11, 4, 1, 7, q[1])
    chan(b, 0, 19, 9, q), chan(b, 12, 19, 9, q)
    b.R(0, 13, 17, 8, q[4]), b.R(1, 14, 15, 4, "#d85048"), b.R(1, 14, 15, 1, "#f48c7c"), b.R(1, 18, 15, 2, q[2])
    return b.a


def ghe_dai(p="vua"):
    q = SON[p]
    b = Nha(36, 16)
    chan(b, 3, 6, 10, q), chan(b, 28, 6, 10, q)
    b.R(0, 1, 36, 8, q[4]), go_ngang(b, 1, 2, 34, 4, q, 3), b.R(1, 2, 34, 1, q[0]), b.R(1, 6, 34, 2, q[2])
    return b.a


# ---------------------------------------------------------------- kitchen
def bep():
    """A tiled range: a pot that steams, a kettle, the fire behind its little window."""
    b = Nha(32, 42)
    b.R(0, 12, 32, 30, "#4c4458")
    b.R(1, 13, 30, 9, "#dfe4ec"), b.R(1, 13, 30, 1, "#ffffff"), b.R(1, 22, 30, 1, "#9ca4b8")
    for x in (3, 18):
        b.R(x, 15, 11, 5, "#5c586c"), b.R(x + 1, 16, 9, 3, "#34303e"), b.R(x + 3, 17, 5, 1, "#ff9c3c")
    for i in range(6):
        for j in range(3):
            c = "#f6f0e4" if (i + j) % 2 else "#8cc4cc"
            b.R(1 + i * 5, 23 + j * 6, 5, 6, c), b.R(1 + i * 5, 23 + j * 6, 5, 1, tone_k(c, 0.4)), b.R(5 + i * 5, 23 + j * 6, 1, 6, "#a8b0b8")
    b.B(8, 26, 16, 12, "#3c3444", "#2a2430"), b.R(10, 28, 12, 7, "#c8482c"), b.R(11, 30, 10, 5, "#ff9c3c"), b.R(13, 32, 6, 3, "#ffe884"), b.R(9, 27, 14, 1, "#8c8898")
    for i in range(11, 22, 3):
        b.R(i, 28, 1, 7, "#2a2430")
    b.R(1, 40, 30, 1, "#6c6478")
    # pot and kettle
    b.B(2, 6, 14, 10, "#d85040", "#5c1c28"), b.R(3, 7, 12, 1, "#f89484"), b.R(3, 7, 2, 7, "#f07864"), b.R(2, 5, 14, 3, "#5c1c28"), b.R(3, 5, 12, 2, "#e87060"), b.R(7, 3, 4, 2, "#5c1c28")
    b.R(0, 8, 2, 3, "#5c1c28"), b.R(16, 8, 2, 3, "#5c1c28")
    b.B(20, 7, 10, 9, "#a8b4c8", "#38405c"), b.R(21, 8, 3, 5, "#e4ecf8"), b.R(23, 4, 4, 3, "#38405c"), b.R(24, 5, 2, 1, "#a8b4c8"), b.R(29, 9, 3, 2, "#38405c")
    return b.a


def tu_lanh():
    b = Nha(24, 46)
    c = ("#dff4ec", "#b4e0d2", "#84bcb0", "#4c7c7c", "#28444c")
    b.R(0, 1, 24, 44, c[4]), b.R(1, 2, 22, 41, c[1]), b.R(1, 2, 22, 2, c[0]), b.R(1, 2, 2, 41, c[0]), b.R(20, 3, 3, 40, c[2])
    b.a[1, 0] = b.a[1, 23] = 0
    b.R(1, 16, 22, 2, c[3]), b.R(1, 18, 22, 1, c[0])
    b.R(4, 9, 2, 5, "#ffffff"), b.R(4, 22, 2, 9, "#ffffff"), b.R(6, 9, 1, 5, c[3]), b.R(6, 22, 1, 9, c[3])
    b.R(11, 7, 7, 6, "#fff8dc"), b.R(12, 8, 5, 1, "#e87c5c"), b.R(12, 10, 4, 1, "#a89c90")
    for x, y, k in ((10, 22, "#f05c50"), (15, 25, "#ffc83c"), (11, 30, "#5c98e0"), (16, 34, "#5cbc6c")):
        b.R(x, y, 3, 3, k), b.R(x, y, 1, 1, "#ffffff")
    b.R(2, 43, 5, 3, c[4]), b.R(17, 43, 5, 3, c[4])
    return b.a


def be_rua():
    """A stone sink with a copper tap."""
    b = Nha(36, 42)
    p = SON["sang"]
    b.R(0, 14, 36, 28, p[4]), b.R(1, 15, 34, 9, "#c4c8d4"), b.R(1, 15, 34, 1, "#f0f2f8")
    b.B(6, 16, 20, 7, "#6cb8dc", "#5c6478"), b.R(8, 18, 8, 1, "#d4f4ff")
    b.R(15, 6, 3, 11, "#8c5c24"), b.R(15, 6, 9, 3, "#8c5c24"), b.R(16, 7, 7, 1, "#f0c060"), b.R(16, 7, 1, 9, "#f0c060"), b.R(22, 9, 2, 3, "#8c5c24")
    mat_truoc(b, 0, 24, 36, 18, p, 2)
    b.dan(cat(VAT["bap_cai"]) if "bap_cai" in VAT else np.zeros((1, 1, 4), np.uint8), 24, 4)
    return b.a


# ---------------------------------------------------------------- small comforts
def tivi():
    b = Nha(30, 40)
    p = SON["vua"]
    b.dan(quay_nho(30, 14, p), 0, 24)
    b.R(9, 0, 1, 7, "#5c586c"), b.R(8, 0, 1, 2, "#5c586c"), b.R(20, 0, 1, 7, "#5c586c"), b.R(21, 0, 1, 2, "#5c586c")
    b.B(3, 6, 24, 20, "#b8683c", "#4c2420"), b.R(4, 7, 22, 1, "#eca070"), b.R(4, 23, 22, 2, "#8c4830")
    b.B(5, 9, 16, 13, "#8cdcf4", "#2c2838")
    b.R(6, 17, 14, 4, "#74c45c"), b.R(6, 17, 14, 1, "#b4e884"), b.R(14, 11, 3, 3, "#fff4a0")
    b.R(9, 13, 2, 3, "#ffffff"), b.R(12, 13, 1, 3, "#ffffff"), b.R(8, 15, 6, 4, "#ffffff"), b.R(9, 16, 1, 1, "#e0607c"), b.R(7, 10, 5, 1, "#e8faff")
    b.R(22, 10, 3, 3, "#ffe07c"), b.R(22, 15, 3, 2, "#4c2420"), b.R(22, 18, 3, 2, "#4c2420")
    return b.a


def quay_nho(w, h, p):
    b = Nha(w, h + 2)
    b.R(0, 0, w, h + 2, p[4]), b.R(1, 1, w - 2, 3, p[1]), b.R(1, 1, w - 2, 1, p[0]), b.R(1, 4, w - 2, h - 5, p[2])
    for x in (2, w // 2 + 1):
        b.R(x, 6, w // 2 - 3, h - 8, p[3]), b.R(x + 1, 7, w // 2 - 5, h - 10, p[1]), b.R(x + w // 4 - 2, 8 + (h - 10) // 2 - 1, 3, 1, "#ffe07c")
    return b.a


def cay_canh(kieu=0):
    """Pot plants: broad leaves, a palm, sword leaves, flowers, an orange tree in fruit."""
    b = Nha(26, 40)
    pot = (("#e88c5c", "#c06040", "#8c3c30"), ("#8cc8f0", "#5494d0", "#34609c"), ("#ffffff", "#d8d8e4", "#9c9cb4"), ("#f8c860", "#d89838", "#9c6424"), ("#c8e08c", "#94b858", "#5c7c38"))[kieu]
    b.put((np.abs(b.xx - 12.5) <= 7.4 - (b.yy - 28) * 0.22) & (b.yy >= 28) & (b.yy < 40), INK1)
    b.put((np.abs(b.xx - 12.5) <= 6.4 - (b.yy - 28) * 0.22) & (b.yy >= 29) & (b.yy < 39), pot[1])
    b.put((b.xx < 9) & (np.abs(b.xx - 12.5) <= 6.4 - (b.yy - 28) * 0.22) & (b.yy >= 29) & (b.yy < 39), pot[0])
    b.B(4, 26, 18, 5, pot[1]), b.R(5, 27, 16, 1, pot[0]), b.R(5, 29, 16, 1, pot[2])
    if kieu == 1:
        for i in range(7):
            b.R(9 + i, 32 + (i % 3), 1, 2, "#ffffff")
    L = ("#b8f07c", "#6ccc58", "#3c9c4c", "#24683c")
    if kieu in (0, 4):
        b.R(12, 16, 2, 11, "#7c4c34")
        r = rng(3 + kieu)
        for x, y, q in ((12, 9, 8), (6, 14, 6), (19, 13, 6), (9, 19, 5), (17, 20, 5), (13, 4, 5)):
            m = np.hypot(b.xx - x, (b.yy - y) * 1.15)
            b.put(m <= q + 0.9, L[3]), b.put(m <= q, L[2])
            b.put((m <= q) & (np.hypot(b.xx - x + 1.6, (b.yy - y + 1.8) * 1.15) <= q - 1.6), L[1])
            for _ in range(q * 2):
                u, v = x + int(r.integers(-q + 1, q - 1)), y + int(r.integers(-q + 1, 1))
                b.R(max(0, u), max(0, v), 2, 1, L[0])
        if kieu == 4:
            for x, y in ((8, 10), (15, 7), (18, 14), (6, 17), (12, 14), (14, 20)):
                b.R(x, y, 4, 4, "#8c3c1c"), b.R(x, y, 3, 3, "#ffa034"), b.R(x, y, 1, 1, "#ffe8a0")
    elif kieu == 1:  # a palm
        for k, (dx, h_) in enumerate(((-11, 9), (-8, 2), (-3, 0), (3, 0), (8, 3), (11, 10))):
            for t in np.linspace(0, 1, 26):
                x, y = 12.5 + dx * t, 26 - (26 - h_) * (1 - (1 - t) ** 2)
                w_ = 2.6 * math.sin(math.pi * min(1, t * 0.9 + 0.1))
                b.R(int(x - w_ / 2), int(y - w_ / 2), max(1, int(w_) + 1), max(1, int(w_) + 1), L[(k + int(t * 6)) % 2 + 1])
        z = b.a[..., 3] > 0
        z[26:] = False
        b.put(nb(z) & ~(b.a[..., 3] > 0) & (b.yy < 27), L[3])
    elif kieu == 2:  # sword leaves
        for x, l, h_ in ((7, -3, 14), (10, -1, 22), (13, 0, 26), (16, 1, 20), (19, 3, 13)):
            for q in range(h_):
                u = int(x + l * q / h_)
                w_ = 3 if q < h_ * 0.7 else 2 if q < h_ - 1 else 1
                b.R(u - 1, 27 - q, w_ + 2, 1, L[3]), b.R(u, 27 - q, w_, 1, L[2] if q % 4 < 2 else L[1]), b.R(u, 27 - q, 1, 1, "#f0e87c")
    elif kieu == 3:  # flowers
        r = rng(9)
        for x, y in ((6, 18), (12, 14), (19, 17), (9, 21), (16, 21)):
            b.R(x, y, 1, 27 - y, L[2]), b.R(x - 2, y + 5, 3, 2, L[1]), b.R(x + 1, y + 7, 3, 2, L[2])
        for i, (x, y) in enumerate(((6, 15), (12, 10), (19, 14), (9, 19), (16, 19))):
            c = ("#ff7c94", "#ffd84c", "#ffffff", "#ff9c4c", "#e88cf0")[i]
            q = np.hypot(b.xx - x, b.yy - y)
            b.put(q <= 4.3, dk(c, 0.45)), b.put(q <= 3.4, c), b.put((q <= 3.4) & ((b.xx - x) * (b.yy - y) == 0), tone_k(c, 0.4)), b.put(q <= 1.2, "#c87c20")
    return cat(b.a)


def dong_ho():
    b = Nha(16, 34)
    p = SON["dam"]
    b.B(1, 3, 14, 30, p[1], p[4]), b.R(2, 4, 12, 1, p[0]), b.R(5, 0, 6, 4, p[4]), b.R(6, 1, 4, 2, p[0])
    q = np.hypot(b.xx - 7.5, b.yy - 10.5)
    b.put(q <= 5.6, p[4]), b.put(q <= 4.8, "#fff8e4")
    b.R(7, 7, 1, 4, "#2a2030"), b.R(8, 10, 3, 1, "#2a2030"), b.R(7, 6, 1, 1, "#c84838"), b.R(7, 14, 1, 1, "#c84838"), b.R(3, 10, 1, 1, "#c84838"), b.R(11, 10, 1, 1, "#c84838")
    b.R(4, 18, 8, 12, p[4]), b.R(5, 19, 6, 10, "#2c2030"), b.R(7, 18, 1, 8, "#e8b844"), b.R(6, 24, 3, 3, "#ffe07c")
    return b.a


def khung_tranh(w, h, ve, son="vua"):
    p = SON[son]
    b = Nha(w, h)
    b.R(0, 0, w, h, p[4]), b.R(1, 1, w - 2, h - 2, p[1]), b.R(1, 1, w - 2, 1, p[0]), b.R(1, 1, 1, h - 2, p[0]), b.R(1, h - 2, w - 2, 1, p[2])
    b.R(3, 3, w - 6, h - 6, p[4])
    ve(b, 4, 4, w - 8, h - 8)
    return b.a


def ve_nui(b, x, y, w, h):
    b.R(x, y, w, h, "#ffe4b0"), b.R(x, y, w, h // 3, "#ffc894"), b.R(x + w * 2 // 3, y + 1, 4, 4, "#ff7c50")
    for cx, t, c in ((w * 0.3, 0.3, "#8cb0cc"), (w * 0.72, 0.42, "#6c94b8"), (w * 0.5, 0.55, "#4c8c7c")):
        m = (b.yy >= y + h * t + np.abs(b.xx - x - cx) * 0.62) & b.o(x, y, w, h)
        b.put(m, c)
    b.R(x, y + h - 3, w, 3, "#74b060"), b.R(x + 3, y + h - 6, 5, 4, "#e85c48"), b.R(x + 4, y + h - 4, 3, 3, "#fff4dc")


def ve_ca(b, x, y, w, h):
    b.R(x, y, w, h, "#fff4d8")
    q = np.hypot((b.xx - x - w * 0.44) / (w * 0.32), (b.yy - y - h * 0.5) / (h * 0.27))
    b.put(q <= 1.1, "#8c2c2c"), b.put(q <= 0.9, "#f0603c")
    for i in range(4):
        b.R(int(x + w * 0.30 + i * 3), int(y + h * 0.42), 1, 4, "#ffb454")
    m = b.o(x, y, w, h) & (b.xx > x + w * 0.70) & (np.abs(b.yy - y - h * 0.5) <= (b.xx - x - w * 0.68) * 0.9)
    b.put(m, "#f0603c"), b.R(int(x + w * 0.2), int(y + h * 0.40), 2, 2, "#2a1c28")
    b.R(x + 1, y + h - 3, w - 2, 1, "#5c98c8"), b.R(x + 3, y + h - 1, w - 7, 1, "#5c98c8"), b.R(x + w - 6, y + 1, 4, 3, "#f48cb0"), b.R(x + w - 5, y + 4, 1, 3, "#4c9c54")


def ve_ga(b, x, y, w, h):
    b.R(x, y, w, h, "#fff0c4")
    b.R(x + 4, y + h - 9, 8, 6, "#d8503c"), b.R(x + 2, y + h - 12, 4, 7, "#f08c3c"), b.R(x + 2, y + h - 14, 4, 2, "#d8303c"), b.R(x + 3, y + h - 11, 1, 1, "#2a1c28"), b.R(x, y + h - 10, 2, 1, "#f8c83c")
    b.R(x + 11, y + h - 13, 3, 8, "#3c7c54"), b.R(x + 13, y + h - 11, 2, 5, "#2c5c8c"), b.R(x + 6, y + h - 3, 1, 3, "#c88c2c"), b.R(x + 9, y + h - 3, 1, 3, "#c88c2c")
    b.R(x, y + h - 1, w, 1, "#94b858")


def ve_sen(b, x, y, w, h):
    b.R(x, y, w, h, "#e4f4f0"), b.R(x, y + h - 5, w, 5, "#8cccd8")
    cx = x + w // 2
    b.R(cx, y + h // 2, 1, h // 2, "#3c8c54")
    for d, c in ((5, "#e87ca4"), (3, "#ffb0cc"), (1, "#ffe0ec")):
        q = np.hypot((b.xx - cx) / (d + 0.6), (b.yy - y - h * 0.36) / 5.4)
        b.put((q <= 1) & b.o(x, y, w, h), c)
    b.R(x + 1, y + h - 5, 6, 2, "#4ca464"), b.R(x + w - 6, y + h - 3, 5, 2, "#4ca464")


def ve_chu(b, x, y, w, h):
    """Red paper with a gold figure."""
    b.R(x, y, w, h, "#d83c34")
    cx, cy = x + w // 2, y + h // 2
    for d, c in ((6, "#ffd860"), (4, "#d83c34"), (2, "#ffd860")):
        b.put((np.abs(b.xx - cx) + np.abs(b.yy - cy) <= d) & b.o(x, y, w, h), c)
    for u, v in ((x + 1, y + 1), (x + w - 2, y + 1), (x + 1, y + h - 2), (x + w - 2, y + h - 2)):
        b.R(u, v, 1, 1, "#ffd860")


def lich():
    b = Nha(18, 24)
    b.R(8, 0, 2, 3, "#5c4048"), b.B(1, 2, 16, 21, "#fffaf0", "#5c4048"), b.R(2, 3, 14, 6, "#d84038"), b.R(2, 3, 14, 1, "#f88474")
    b.R(5, 4, 8, 3, "#ffe8a8")
    for j in range(3):
        for i in range(4):
            b.R(3 + i * 3 + (i > 1), 11 + j * 4, 2, 2, "#a89cac" if (i, j) != (2, 1) else "#d84038")
    return b.a


def guong():
    b = Nha(22, 30)
    q = np.hypot((b.xx - 10.5) / 10.6, (b.yy - 14.5) / 14.6)
    p = SON["vua"]
    b.put(q <= 1, p[4]), b.put(q <= 0.91, p[1]), b.put((q <= 0.91) & (b.xx + b.yy < 22), p[0]), b.put(q <= 0.76, p[4]), b.put(q <= 0.69, "#a8dcf0")
    for k in range(3):
        b.put((q <= 0.69) & (np.abs(b.xx + b.yy - 18 - k * 9) < 2 - k * 0.6), "#ecfaff")
    b.R(9, 0, 4, 3, "#ffe07c")
    return b.a


def guong_to():
    b = Nha(26, 48)
    p = SON["vua"]
    b.B(2, 1, 22, 42, p[1], p[4]), b.R(3, 2, 20, 1, p[0]), b.R(3, 2, 1, 40, p[0]), b.B(5, 5, 16, 34, "#a8dcf0", p[4])
    m = b.o(6, 6, 14, 32)
    for k in range(4):
        b.put(m & (np.abs(b.xx + b.yy - 18 - k * 11) < 3 - k * 0.7), "#ecfaff")
    b.R(0, 42, 9, 6, p[4]), b.R(1, 43, 7, 3, p[1]), b.R(17, 42, 9, 6, p[4]), b.R(18, 43, 7, 3, p[1]), b.R(9, 0, 8, 3, "#ffe07c")
    return b.a


def den_dung():
    b = Nha(20, 46)
    b.R(9, 14, 3, 29, "#4c342c"), b.R(10, 14, 1, 28, "#c89c5c"), b.R(4, 42, 13, 4, "#4c342c"), b.R(5, 43, 11, 1, "#c89c5c")
    m = (b.yy >= 1) & (b.yy < 15) & (np.abs(b.xx - 10) <= 4.4 + (b.yy - 1) * 0.36)
    b.put(nb(m) | m, "#6c4434"), b.put(m, "#ffd878"), b.put(m & (b.xx < 9), "#fff2bc"), b.put(m & (b.yy > 12), "#f0a848"), b.put(m & ((b.xx - 10) % 4 == 0), "#f4b85c")
    return b.a


def den_treo():
    """A paper lantern on its cord."""
    b = Nha(16, 26)
    b.R(7, 0, 2, 6, "#5c3428"), b.R(4, 5, 8, 3, "#5c3428"), b.R(5, 6, 6, 1, "#ffd860")
    q = np.hypot((b.xx - 7.5) / 7.6, (b.yy - 13) / 6.6)
    b.put(q <= 1.04, "#6c1c24"), b.put(q <= 0.88, "#e8403c"), b.put((q <= 0.88) & (b.xx < 7), "#ff7c5c"), b.put(q <= 0.42, "#ffc860")
    b.put((q <= 0.88) & ((b.xx - 7) % 4 == 0) & (q > 0.42), "#b8283c")
    b.R(4, 18, 8, 3, "#5c3428"), b.R(5, 19, 6, 1, "#ffd860")
    for x in (6, 8):
        b.R(x, 21, 1, 5, "#ffb83c")
    return b.a


def chum(w=24, h=28, c=("#e0986c", "#b06844", "#7c4430", "#44241e"), day=True):
    b = Nha(w, h)
    cx = (w - 1) / 2
    q = np.hypot((b.xx - cx) / (w / 2), (b.yy - h * 0.60) / (h * 0.42))
    b.put(q <= 1.02, c[3]), b.put(q <= 0.90, c[1]), b.put((q <= 0.9) & (np.hypot((b.xx - cx + 3) / (w / 2), (b.yy - h * 0.52) / (h * 0.42)) <= 0.58), c[0]), b.put((q <= 0.9) & (b.xx > cx + w * 0.26), c[2])
    b.put((q <= 0.9) & (np.abs(b.yy - h * 0.52) < 1), c[2]), b.put((q <= 0.9) & (np.abs(b.yy - h * 0.52 + 2) < 1) & (b.xx % 4 < 2), c[2])
    x0, n = int(cx - w * 0.27), int(w * 0.54) + 1
    if day:  # covered with cloth and tied
        b.R(x0 - 2, 1, n + 4, 8, c[3]), b.R(x0 - 1, 2, n + 2, 5, "#d84c44"), b.R(x0 - 1, 2, n + 2, 1, "#f88c7c"), b.R(x0 - 1, 6, n + 2, 1, "#ffe0a0")
        for x in range(x0 - 1, x0 + n + 1, 3):
            b.R(x, 8, 2, 2, "#a83038")
    else:
        b.R(x0 - 1, 3, n + 2, 7, c[3]), b.R(x0, 4, n, 5, c[1]), b.R(x0, 4, n, 1, c[0]), b.R(x0 + 1, 5, n - 2, 3, "#2c1a1c")
    b.R(int(cx - 5), h - 2, 11, 2, c[3])
    return b.a


def thung():
    b = Nha(26, 30)
    p = SON["vua"]
    m = np.abs(b.xx - 12.5) <= 10.4 + 2.2 * np.sin(np.clip((b.yy - 2) / 27, 0, 1) * math.pi)
    m &= (b.yy >= 5) & (b.yy < 30)
    b.put(m, p[4]), b.put(m & ~nb(~m), p[1])
    z = m & ~nb(~m)
    for x in range(2, 25, 4):
        b.put(z & (b.xx == x), p[3]), b.put(z & (b.xx == x + 1), p[0])
    for y in (9, 23):
        b.put(z & (b.yy >= y) & (b.yy < y + 3), "#585c70"), b.put(z & (b.yy == y), "#a8b0c4")
    q = np.hypot((b.xx - 12.5) / 11, (b.yy - 5) / 4.6)
    b.put(q <= 1.02, p[4]), b.put(q <= 0.86, p[1]), b.put((q <= 0.86) & (b.xx % 5 == 2), p[2]), b.put((q <= 0.86) & (b.yy < 4), p[0])
    b.R(11, 17, 4, 4, p[4]), b.R(12, 18, 2, 2, "#c8903c")
    return b.a


def bao(c=("#fff2d4", "#e8d0a0", "#c4a46c", "#6c4c34"), dau="#5cac54"):
    b = Nha(22, 26)
    q = np.hypot((b.xx - 10.5) / 10.6, (b.yy - 16.5) / 9.4)
    b.put(q <= 1.02, c[3]), b.put(q <= 0.90, c[1]), b.put((q <= 0.9) & (np.hypot((b.xx - 8) / 10, (b.yy - 14) / 9) <= 0.5), c[0]), b.put((q <= 0.9) & (b.xx + b.yy > 32), c[2])
    b.R(6, 3, 10, 7, c[3]), b.R(7, 4, 8, 4, c[1]), b.R(7, 4, 8, 1, c[0]), b.R(5, 8, 12, 2, "#a8483c")
    b.R(7, 14, 7, 6, dau), b.R(9, 13, 3, 8, dau), b.R(10, 15, 1, 4, "#e8ffc4")
    return b.a


def ruong():
    b = Nha(30, 28)
    p = SON["vua"]
    b.R(0, 2, 30, 26, p[4])
    go_ngang(b, 1, 3, 28, 9, p, 9), b.R(1, 3, 28, 2, p[0]), b.R(1, 11, 28, 1, p[2])
    b.R(1, 13, 28, 13, p[1]), b.R(1, 13, 28, 1, p[0]), b.R(1, 19, 28, 1, p[3]), b.R(1, 24, 28, 2, p[2])
    for x in (4, 22):
        b.R(x, 2, 4, 25, "#8c5c1c"), b.R(x, 2, 3, 24, "#f0bc48"), b.R(x, 2, 1, 24, "#fff0a4")
    b.B(11, 10, 8, 8, "#ffe07c", "#6c4418"), b.R(14, 12, 2, 4, "#6c4418")
    return b.a


# ---------------------------------------------------------------- trades
def be_ren():
    """The forge: a hood of stone, coals that never go out, bellows at its side."""
    b = Nha(54, 56)
    d = SON["thep"]
    b.R(4, 0, 34, 16, d[4])
    m = (b.yy >= 1) & (b.yy < 24) & (np.abs(b.xx - 20.5) <= 9 + np.clip(b.yy - 6, 0, 99) * 0.62) & (b.xx < 41)
    b.a[:16, :] = 0
    b.put(nb(m) | m, d[4])
    r = rng(3)
    for j in range(1, 24, 6):
        for i in range(-(j // 6 % 2) * 5, 44, 11):
            z = m & b.o(i, j, 10, 5)
            c = (d[1], d[2], mix(d[1], d[2], 0.5))[int(r.integers(3))]
            b.put(z, c), b.put(z & (b.yy == j), d[0])
    b.R(0, 24, 42, 32, d[4]), b.R(1, 25, 40, 5, d[1]), b.R(1, 25, 40, 1, d[0])
    for j in range(30, 55, 6):
        for i in range(1 - (j // 6 % 2) * 5, 41, 11):
            a, z = max(1, i), min(41, i + 10)
            c = (d[1], d[2], mix(d[1], d[2], 0.5))[int(r.integers(3))]
            b.R(a, j, z - a, 5, c), b.R(a, j, z - a, 1, d[0])
    b.put((np.abs(b.xx - 20.5) <= 13) & (b.yy >= 15) & (b.yy < 28), "#201420")
    for i, c in enumerate(("#b8301c", "#f0642c", "#ffb03c", "#fff0a0")):
        q = np.hypot((b.xx - 20.5) / (12 - i * 2.6), (b.yy - 27) / (9 - i * 2))
        b.put((q <= 1) & (b.yy < 28), c)
    for x in range(9, 33, 4):
        b.R(x, 25 + x % 3, 3, 2, "#3c2028"), b.R(x, 25 + x % 3, 1, 1, "#ff9440")
    g = SON["dam"]
    b.R(43, 38, 11, 18, g[4]), b.R(44, 39, 9, 5, g[1]), b.R(44, 39, 9, 1, g[0])
    for j in range(45, 53, 2):
        b.R(44, j, 9, 1, "#a85c44"), b.R(44, j + 1, 9, 1, "#6c3430")
    b.R(47, 30, 3, 9, g[4]), b.R(48, 31, 1, 8, g[0]), b.R(41, 47, 4, 3, "#585c70")
    return b.a


def de():
    """An anvil on its block, a hot shoe on it."""
    b = Nha(32, 30)
    p, d = SON["vua"], SON["thep"]
    b.B(6, 16, 20, 14, p[1], p[4]), b.R(7, 17, 18, 1, p[0])
    for x in (10, 15, 20):
        b.R(x, 18, 1, 11, p[2])
    b.R(6, 21, 20, 2, "#585c70")
    b.R(9, 11, 14, 7, d[4]), b.R(10, 11, 12, 6, d[2]), b.R(4, 4, 26, 9, d[4]), b.R(5, 5, 24, 6, d[1]), b.R(5, 5, 24, 2, d[0]), b.R(5, 10, 24, 2, d[3])
    b.R(0, 6, 6, 4, d[4]), b.R(1, 7, 5, 2, d[1]), b.R(1, 7, 5, 1, d[0])
    b.R(13, 2, 9, 4, "#8c2c1c"), b.R(14, 2, 7, 3, "#ff8c34"), b.R(15, 3, 5, 1, "#fff0a0")
    return b.a


def lo_nung():
    """The potter's kiln."""
    b = Nha(52, 50)
    q = np.hypot((b.xx - 25.5) / 25, (b.yy - 50) / 42)
    b.R(18, 0, 14, 14, "#5c2c28"), b.R(19, 1, 12, 12, "#b8644c"), b.R(19, 1, 12, 2, "#e89878"), b.R(17, 0, 16, 3, "#5c2c28"), b.R(18, 1, 14, 1, "#e89878")
    m = q <= 1
    b.put(m, "#5c2c28")
    z = q <= 0.96
    r = rng(8)
    for j in range(6, 50, 6):
        for i in range(-(j // 6 % 2) * 6, 54, 12):
            c = ("#d07c5c", "#b8644c", "#c4704c")[int(r.integers(3))]
            k = z & b.o(i, j, 11, 5)
            b.put(k, c), b.put(k & (b.yy == j), "#ec a07c".replace(" ", ""))
    b.toi(z & (b.xx > 38), 0.22)
    f = (np.hypot((b.xx - 25.5) / 11, (b.yy - 50) / 20) <= 1)
    b.put(nb(nb(f)) | f, "#3c1c1c"), b.put(f, "#c8401c")
    for i, c in ((8, "#ff8c30"), (5, "#ffd050"), (3, "#fff4b0")):
        b.put(np.hypot((b.xx - 25.5) / i, (b.yy - 50) / (i * 1.7)) <= 1, c)
    return b.a


def khung_cui(vai=("#5c7cd0", "#f0c850", "#e06478")):
    """A loom with a cloth growing on it."""
    b = Nha(46, 46)
    p = SON["vua"]
    for x in (1, 40):
        b.B(x, 2, 5, 43, p[1], p[4]), b.R(x + 1, 3, 1, 41, p[0])
    b.B(0, 4, 46, 6, p[1], p[4]), b.R(1, 5, 44, 1, p[0])
    for x in range(7, 39, 2):
        b.R(x, 10, 1, 13, "#f4ecdc")
    b.B(4, 20, 38, 4, p[2], p[4])
    for j, k in enumerate((0, 0, 1, 0, 2, 2, 0, 1, 1, 0, 2, 0)):
        b.R(7, 24 + j, 32, 1, vai[k])
        if k == 1:
            for x in range(8, 38, 4):
                b.R(x, 24 + j, 2, 1, "#ffffff")
    b.B(3, 35, 40, 6, p[1], p[4]), b.R(4, 36, 38, 1, p[0])
    b.R(14, 13, 12, 3, p[4]), b.R(15, 13, 10, 2, "#e8c080"), b.R(17, 13, 4, 1, vai[2])
    return b.a


def ghe_cat():
    b = Nha(24, 36)
    d = SON["thep"]
    b.R(10, 26, 4, 6, d[3]), b.R(11, 26, 1, 6, d[0]), b.R(4, 32, 16, 4, d[4]), b.R(5, 33, 14, 1, d[1])
    b.B(3, 0, 18, 20, "#d8404c", "#5c1828"), b.R(4, 1, 16, 2, "#f8848c"), b.R(5, 5, 14, 11, "#b82c40"), b.R(6, 6, 12, 9, "#e0505c"), b.R(7, 1, 10, 4, "#fff0e4")
    b.B(0, 13, 5, 12, d[1], d[4]), b.B(19, 13, 5, 12, d[1], d[4])
    b.B(3, 18, 18, 9, "#e0505c", "#5c1828"), b.R(4, 19, 16, 2, "#f8848c")
    return b.a


def ban_xoay():
    """A potter's wheel, a bowl half made."""
    b = Nha(30, 32)
    p = SON["vua"]
    chan(b, 3, 18, 14, p), chan(b, 22, 18, 14, p), b.R(12, 16, 6, 12, p[4]), b.R(13, 16, 3, 11, p[2])
    q = np.hypot((b.xx - 14.5) / 14.6, (b.yy - 14) / 6.6)
    b.put(q <= 1.02, p[4]), b.put(q <= 0.9, "#8c90a8"), b.put((q <= 0.9) & (b.yy < 13), "#c4c8d8")
    c = ("#f0b48c", "#d08c64", "#9c5c44")
    b.put((np.abs(b.xx - 14.5) <= 4 + np.clip(12 - b.yy, 0, 9) * 0.35) & (b.yy >= 3) & (b.yy < 14), c[2])
    b.put((np.abs(b.xx - 14) <= 3 + np.clip(12 - b.yy, 0, 9) * 0.35) & (b.yy >= 4) & (b.yy < 13), c[1])
    b.put((b.xx < 13) & (np.abs(b.xx - 14) <= 3 + np.clip(12 - b.yy, 0, 9) * 0.35) & (b.yy >= 4) & (b.yy < 13), c[0]), b.R(9, 3, 12, 2, c[2])
    return b.a


def gia_roi():
    """Puppets of the water theatre on their hooks."""
    b = Nha(48, 34)
    p = SON["dam"]
    b.B(0, 2, 48, 5, p[1], p[4]), b.R(1, 3, 46, 1, p[0])
    for i, (x, ao, mu) in enumerate(((3, "#d84038", "#2c2030"), (14, "#4c9c5c", "#5c3428"), (25, "#4f7ed0", "#2c2030"), (36, "#f0b83c", "#d84038"))):
        b.R(x + 4, 6, 1, 4, "#c8a878")
        b.B(x + 1, 9, 8, 9, "#ffdcb8", "#5c3028"), b.R(x + 1, 8, 8, 4, mu), b.R(x + 3, 13, 1, 1, "#2a1c28"), b.R(x + 6, 13, 1, 1, "#2a1c28"), b.R(x + 4, 15, 2, 1, "#d84038"), b.R(x + 2, 14, 1, 1, "#ff9c94"), b.R(x + 7, 14, 1, 1, "#ff9c94")
        b.B(x, 17, 10, 12, ao, dk(ao, 0.55)), b.R(x + 1, 18, 2, 10, tone_k(ao, 0.35)), b.R(x + 4, 18, 2, 10, "#ffe8a8"), b.R(x - 1, 19, 2, 5, "#ffdcb8"), b.R(x + 9, 19, 2, 5, "#ffdcb8")
        b.R(x + 2, 29, 2, 4, "#5c3028"), b.R(x + 6, 29, 2, 4, "#5c3028")
    return b.a


def ban_tho():
    """The altar: lacquer and gold, fruit, flowers, two candles, incense."""
    b = Nha(60, 66)
    p = SON["do"]
    b.B(16, 0, 28, 26, "#f0b838", "#5c2018"), b.R(17, 1, 26, 1, "#fff0a0"), b.B(20, 4, 20, 20, "#fff2cc", "#8c4c1c")
    b.R(24, 7, 12, 1, "#c89c54"), b.R(26, 10, 8, 8, "#e8d0a0"), b.R(28, 9, 4, 10, "#d8b880"), b.R(24, 20, 12, 1, "#c89c54")
    for x in (13, 44):
        b.R(x, 4, 3, 22, "#8c4c1c"), b.R(x + 1, 5, 1, 20, "#ffe07c")
    mat(b, 0, 26, 60, 11, p, 4)
    b.R(0, 41, 60, 25, p[4]), b.R(1, 41, 58, 23, p[1]), b.R(1, 41, 58, 1, p[0])
    for i in range(3):
        x = 4 + i * 18
        b.R(x, 44, 16, 14, p[3]), b.R(x + 1, 45, 14, 12, p[2])
        q = np.abs(b.xx - x - 7.5) + np.abs(b.yy - 50.5) * 1.2
        b.put(q <= 6, "#c88c28"), b.put(q <= 4.4, "#ffd860"), b.put(q <= 2, p[2])
    b.R(1, 60, 58, 2, "#f0b838"), b.R(1, 62, 58, 2, p[3])
    for x in (7, 50):  # candles
        b.R(x - 1, 31, 6, 3, "#c88c28"), b.R(x, 20, 4, 12, "#8c1c28"), b.R(x + 1, 20, 2, 11, "#f05048"), b.R(x + 1, 15, 2, 5, "#ff9c34"), b.R(x + 1, 16, 1, 3, "#fff4b0")
    for x in (15, 41):  # flowers
        b.R(x, 26, 6, 8, "#3c6cb0"), b.R(x + 1, 27, 2, 6, "#8cc0f0")
        for u, v, c in ((x - 1, 20, "#ff7c94"), (x + 4, 19, "#ffd84c"), (x + 1, 17, "#ffffff"), (x + 2, 22, "#ff7c94")):
            b.R(u, v, 4, 4, c), b.R(u + 1, v + 1, 2, 2, "#e8a020")
        b.R(x - 1, 24, 3, 2, "#4c9c54"), b.R(x + 5, 24, 2, 2, "#4c9c54")
    b.B(26, 28, 9, 7, "#d8a83c", "#5c3c18"), b.R(27, 29, 7, 1, "#fff0a0")  # incense
    for x in (28, 30, 32):
        b.R(x, 20, 1, 9, "#b84c34"), b.R(x, 19, 1, 1, "#ffb040")
    return b.a


def bat_huong():
    b = Nha(26, 28)
    b.R(3, 23, 4, 5, "#5c3c18"), b.R(19, 23, 4, 5, "#5c3c18")
    q = np.hypot((b.xx - 12.5) / 12.6, (b.yy - 18) / 7)
    b.put(q <= 1.02, "#5c3c18"), b.put(q <= 0.9, "#d8a03c"), b.put((q <= 0.9) & (b.yy < 16), "#ffe48c"), b.put(np.hypot((b.xx - 12.5) / 10, (b.yy - 13.5) / 2.6) <= 1, "#a88c74")
    for i, x in enumerate((8, 10, 12, 14, 16)):
        b.R(x, 3 + (i % 2) * 2, 1, 11, "#c04c34"), b.R(x, 2 + (i % 2) * 2, 1, 1, "#ffb040")
    return b.a


def cau_thang():
    """Stairs to the floor above."""
    b = Nha(42, 62)
    p = SON["vua"]
    b.R(0, 0, 42, 62, p[4])
    for i in range(8):
        y = 54 - i * 7
        t = tone_k(p[1], -0.045 * i)
        b.R(5, y, 32, 7, t), b.R(5, y, 32, 2, mix(t, p[0], 0.8)), b.R(5, y + 5, 32, 2, mix(t, p[3], 0.7))
    b.toi(b.o(5, 0, 32, 14), 0.4)
    for x in (0, 37):
        b.R(x, 0, 5, 62, p[4]), b.R(x + 1, 0, 3, 60, p[2]), b.R(x + 1, 0, 1, 60, p[0])
        b.B(x - (x > 0), 52, 6, 10, p[1], p[4]), b.R(x, 50, 5, 3, p[0])
    return b.a


def cua_trong():
    """The door to the rooms behind."""
    b = Nha(32, 50)
    p = SON["vua"]
    b.R(0, 0, 32, 50, p[4]), b.R(1, 1, 30, 49, p[0]), b.R(3, 3, 26, 47, p[4])
    b.R(4, 4, 24, 46, p[1]), b.R(4, 4, 24, 1, p[0]), b.R(4, 4, 1, 46, p[0])
    for x in (7, 17):
        b.R(x, 8, 8, 15, p[3]), b.R(x + 1, 9, 6, 13, "#ffe8b0"), b.R(x + 1, 9, 6, 3, "#f0c078"), b.R(x + 4, 9, 1, 13, p[3]), b.R(x + 1, 15, 6, 1, p[3])
        b.R(x, 27, 8, 17, p[3]), b.R(x + 1, 28, 6, 15, mix(p[1], p[2], 0.5)), b.R(x + 1, 28, 6, 1, p[2]), b.R(x + 1, 42, 6, 1, p[0])
    b.R(25, 25, 2, 4, "#ffe07c"), b.R(25, 28, 2, 1, "#a87820")
    return b.a


def cua_so(kieu=0, mua=0, dem=False, w=34, rem=("#f8a0a0", "#d8606c", "#a83c50")):
    """A window with what lies behind it: the season, and at night the moon or a star."""
    b = Nha(w, 34)
    p = SON[("vua", "trang")[kieu % 2]]
    b.R(3, 0, w - 6, 30, p[4]), b.R(4, 1, w - 8, 28, p[0]), b.R(5, 2, w - 10, 26, p[1])
    x0, x1, y0, y1 = 7, w - 7, 4, 26
    b.R(x0 - 1, y0 - 1, x1 - x0 + 2, y1 - y0 + 2, p[4])
    if dem:
        b.R(x0, y0, x1 - x0, y1 - y0, "#2c3c7c"), b.R(x0, y0 + 13, x1 - x0, 9, "#3c5490")
        b.R(x0 + 3, y0 + 4, 1, 1, "#fff8d0"), b.R(x0 + 9, y0 + 8, 1, 1, "#fff8d0"), b.R(x0 + 13, y0 + 5, 1, 1, "#c8d8ff")
        q = np.hypot(b.xx - x1 + 5, b.yy - y0 - 5)
        b.put(q <= 3.2, "#fff4c0")
        g = ("#28503c", "#24483c", "#5c4430", "#a8b8dc")[mua]
        b.put(b.o(x0, y0, x1 - x0, y1 - y0) & (b.yy > y0 + 15 + 2.4 * np.sin(b.xx * 0.5)), g)
    else:
        b.R(x0, y0, x1 - x0, y1 - y0, ("#a8e4fc", "#8cd8fc", "#c8e4f0", "#dcecf8")[mua])
        b.R(x0, y0, x1 - x0, 5, ("#d4f4ff", "#bcecff", "#f4e8cc", "#f4faff")[mua])
        b.R(x0 + 2, y0 + 6, 6, 2, "#ffffff"), b.R(x0 + 4, y0 + 5, 3, 1, "#ffffff")
        g = (("#94dc6c", "#5cb454"), ("#7cd05c", "#3c9c4c"), ("#f0b04c", "#cc7434"), ("#ffffff", "#c8d8f0"))[mua]
        m = b.o(x0, y0, x1 - x0, y1 - y0)
        z = m & (b.yy > y0 + 13 + 3 * np.sin(b.xx * 0.42 + 1))
        b.put(z, g[1]), b.put(z & ~sh(z, 0, 2), g[0])
        z = m & (b.yy > y0 + 18 + 1.6 * np.sin(b.xx * 0.3))
        b.put(z, g[0])
    b.R(w // 2 - 1, y0, 2, y1 - y0, p[0]), b.R(x0, y0 + 11, x1 - x0, 1, p[0]), b.R(w // 2 + 1, y0, 1, y1 - y0, p[3])
    b.R(0, 28, w, 5, p[4]), b.R(1, 29, w - 2, 2, p[0]), b.R(1, 31, w - 2, 1, p[2])  # sill
    if kieu < 2:  # curtains
        for x, s_ in ((3, 1), (w - 10, -1)):
            for q in range(7):
                hh = 20 - (q if s_ > 0 else 6 - q) * 1 // 1
                c = rem[(q + (s_ < 0)) % 3 if q % 3 else 0]
                b.R(x + q, 2, 1, max(6, int(hh + 4)), c)
            b.R(x + (0 if s_ > 0 else 1), 17, 6, 2, "#ffe8a8")
        b.R(1, 0, w - 2, 3, p[4]), b.R(2, 0, w - 4, 2, "#e8b048"), b.R(0, 0, 2, 3, "#ffe07c"), b.R(w - 2, 0, 2, 3, "#ffe07c")
        for x in range(4, w - 5, 5):
            b.R(x, 3, 4, 3, rem[1]), b.R(x, 3, 4, 1, rem[0])
    return b.a


# ---------------------------------------------------------------- barns and sheds
def rom(b, m, seed=1):
    """Straw inside a mask."""
    r = rng(seed)
    b.put(m, "#d8a848")
    for _ in range(int(m.sum() / 3.2)):
        x, y, l, d = int(r.integers(0, b.w)), int(r.integers(0, b.h)), int(r.integers(3, 8)), int(r.integers(-1, 2))
        c = ("#fff0b0", "#f4d070", "#e0b454", "#b8883c")[int(r.integers(4))]
        for q in range(l):
            u, v = x + q, y + q * d // 3
            if 0 <= u < b.w and 0 <= v < b.h and m[v, u]:
                b.a[v, u] = (*C(c), 255)


def mang(day):
    """A trough, full or empty."""
    b = Nha(30, 18)
    p = SON["vua"]
    b.B(3, 9, 5, 9, p[2], p[4]), b.B(22, 9, 5, 9, p[2], p[4])
    b.R(0, 3, 30, 12, p[4]), b.R(1, 4, 28, 5, "#4c3028"), go_ngang(b, 1, 10, 28, 4, p, 4), b.R(1, 10, 28, 1, p[0])
    if day:
        m = b.o(2, 1, 26, 8) & (b.yy >= 3 + 1.5 * np.sin(b.xx * 0.8))
        rom(b, m, 4)
        b.put(nb(m) & ~m & (b.yy < 4), "#8c6428")
    return b.a


def o_ga(trung=False):
    """A nest in its box."""
    b = Nha(26, 24)
    p = SON["vua"]
    b.R(0, 2, 26, 22, p[4]), b.R(1, 3, 24, 3, p[1]), b.R(1, 3, 24, 1, p[0]), b.R(1, 6, 24, 11, "#4c3028"), go_ngang(b, 1, 17, 24, 5, p, 6), b.R(1, 17, 24, 1, p[0])
    m = (np.hypot((b.xx - 12.5) / 12, (b.yy - 16) / 7) <= 1) & (b.yy < 19)
    rom(b, m, 7)
    b.put((np.hypot((b.xx - 12.5) / 7, (b.yy - 13.5) / 2.6) <= 1), "#a87830")
    if trung:
        for x, c in ((8, "#fff6e4"), (13, "#f8d8b0")):
            q = np.hypot((b.xx - x - 1.5) / 3, (b.yy - 11.5) / 3.6)
            b.put(q <= 1.15, "#8c6448"), b.put(q <= 0.86, c), b.put((q <= 0.86) & (b.xx < x + 1) & (b.yy < 11), "#ffffff")
    return b.a


def dong_rom():
    b = Nha(42, 30)
    m = np.hypot((b.xx - 20.5) / 20, (b.yy - 29) / (26 + 2 * np.sin(b.xx * 0.7))) <= 1
    rom(b, m, 11)
    b.put(nb(m) & ~m, "#7c5424"), b.toi(m & (b.xx > 30) & (b.yy > 14), 0.18, "#8c4c1c")
    b.R(33, 2, 2, 22, "#7c4c30"), b.R(33, 2, 1, 22, "#d8a06c")  # a fork stuck in it
    b.R(29, 0, 9, 2, "#585c70")
    return b.a


def kien_rom():
    """A bale of straw."""
    b = Nha(30, 24)
    b.R(0, 1, 30, 23, "#7c5424")
    rom(b, b.o(1, 2, 28, 9), 3), rom(b, b.o(1, 11, 28, 12), 5)
    b.toi(b.o(1, 11, 28, 12), 0.16, "#8c4c1c"), b.R(1, 10, 28, 1, "#a87830")
    for x in (8, 20):
        b.R(x, 2, 2, 21, "#c84c3c"), b.R(x, 2, 1, 21, "#f08c70")
    return b.a


def thung_xuat():
    """The box from which things of the barn are sent off."""
    b = Nha(26, 24)
    p = SON["sang"]
    b.R(0, 2, 26, 22, p[4]), go_ngang(b, 1, 3, 24, 7, p, 5), b.R(1, 3, 24, 1, p[0]), b.R(1, 10, 24, 1, p[3])
    for y in (11, 17):
        go_ngang(b, 1, y, 24, 5, p, y), b.R(1, y, 24, 1, p[0]), b.R(1, y + 5, 24, 1, p[3])
    b.R(3, 10, 3, 13, p[2]), b.R(20, 10, 3, 13, p[2]), b.R(5, 5, 16, 3, p[4])
    b.B(9, 12, 8, 7, "#fff6dc", "#8c5c38"), b.R(11, 14, 4, 1, "#d84c3c"), b.R(12, 15, 2, 2, "#d84c3c")
    return b.a


def may(c, dinh):
    """A machine of the barn: enamel, a wheel with a handle, what it makes on its front."""
    b = Nha(30, 38)
    hi, sh_, ink = tone_k(c, 0.45), dk(c, 0.25), dk(c, 0.62)
    b.R(4, 33, 5, 5, ink), b.R(19, 33, 5, 5, ink)
    b.R(1, 10, 26, 25, ink), b.R(2, 11, 24, 22, c), b.R(2, 11, 24, 2, hi), b.R(2, 11, 2, 22, hi), b.R(23, 13, 3, 20, sh_)
    b.R(6, 3, 16, 9, ink), b.R(7, 4, 14, 7, "#c4c8d8"), b.R(7, 4, 14, 1, "#ffffff"), b.R(5, 2, 18, 3, ink), b.R(6, 3, 16, 1, "#eceef6")
    b.B(5, 16, 16, 13, "#fff6e4", ink)
    q = dinh.shape
    b.dan(dinh, 13 - q[1] // 2, 22 - q[0] // 2)
    z = np.hypot(b.xx - 26, b.yy - 18)
    b.put((z <= 4.2), ink), b.put(z <= 3, "#a8acbc"), b.put(z <= 1.2, ink), b.R(26, 11, 3, 5, ink), b.R(27, 9, 3, 4, "#d84c3c")
    return b.a


def nua(a):
    """A picture at half its size."""
    return cat(a)[::2, ::2]


def nong_tam():
    """A tray of silkworms on mulberry leaves."""
    b = Nha(28, 15)
    q = np.hypot((b.xx - 13.5) / 13.6, (b.yy - 7) / 7)
    b.put(q <= 1.02, "#6c4c28"), b.put(q <= 0.92, "#e8cc88"), b.put(q <= 0.78, "#a88448"), b.put(q <= 0.72, "#5cac50")
    r = rng(4)
    for _ in range(30):
        x, y = int(r.integers(4, 24)), int(r.integers(2, 12))
        if q[y, x] < 0.66:
            b.R(x, y, 2, 1, ("#8cd46c", "#3c8c44")[int(r.integers(2))])
    for x, y in ((8, 4), (14, 3), (18, 7), (10, 8), (15, 10), (6, 7)):
        b.R(x, y, 4, 2, "#ffffff"), b.R(x, y + 1, 4, 1, "#d8d4e4"), b.R(x, y, 1, 1, "#5c4c5c")
    return b.a


def cui():
    """Split wood, stacked."""
    b = Nha(28, 22)
    for j, (n, x0) in enumerate(((3, 0), (2, 4), (1, 9))):
        for i in range(n):
            x, y = x0 + i * 9, 14 - j * 7
            q = np.hypot((b.xx - x - 4.4) / 5, (b.yy - y - 3.6) / 4.4)
            b.put(q <= 1.04, "#4c2c24"), b.put(q <= 0.84, "#ecc08c"), b.put((q <= 0.6) & (q > 0.42), "#b8804c"), b.put(q <= 0.2, "#b8804c")
    return b.a


def can_treo():
    """Rods on the wall."""
    b = Nha(30, 26)
    p = SON["vua"]
    b.B(0, 4, 30, 4, p[1], p[4]), b.B(0, 19, 30, 4, p[1], p[4])
    for i, c in enumerate(("#c89050", "#8c5a3c", "#d8b04c")):
        x = 5 + i * 9
        b.R(x, 0, 2, 26, "#4c2c24"), b.R(x, 0, 1, 25, c), b.R(x + 2, 1, 1, 14, "#e8f4ff"), b.R(x + 1, 14, 3, 3, "#d84c3c"), b.R(x - 1, 20, 4, 4, "#585c70")
    return b.a


def luoi_treo():
    """A net hung up for mending, with its floats."""
    b = Nha(50, 34)
    p = SON["vua"]
    for x in (0, 45):
        b.B(x, 0, 5, 34, p[1], p[4]), b.R(x + 1, 1, 1, 32, p[0])
    sag = 4 + 5 * np.sin(np.clip((b.xx - 4) / 41, 0, 1) * math.pi)
    m = (b.xx > 4) & (b.xx < 45) & (b.yy >= sag) & (b.yy < sag + 21)
    b.put(m & (((b.xx + b.yy) % 5 == 0) | ((b.xx - b.yy) % 5 == 0)), "#5c98b8"), b.put(m & (b.yy < sag + 1.4), "#38688c")
    for i, x in enumerate(range(8, 43, 7)):
        y = int(4 + 5 * math.sin((x - 4) / 41 * math.pi))
        b.R(x - 1, y - 1, 5, 5, "#5c2420"), b.R(x, y, 3, 3, ("#f06c4c", "#ffd050")[i % 2]), b.R(x, y, 1, 1, "#ffffff")
    return b.a


def bang_den():
    b = Nha(44, 28)
    p = SON["vua"]
    b.R(0, 0, 44, 26, p[4]), b.R(1, 1, 42, 24, p[1]), b.R(1, 1, 42, 1, p[0]), b.B(3, 3, 38, 19, "#34705c", p[4]), b.R(4, 4, 36, 1, "#285848")
    for x, y, l in ((7, 7, 9), (18, 7, 5), (7, 11, 14), (7, 15, 6)):
        b.R(x, y, l, 1, "#f0fff4")
    b.put(np.abs(np.hypot(b.xx - 32, b.yy - 12) - 4.4) < 0.7, "#ffe48c"), b.R(30, 10, 1, 2, "#ffe48c"), b.R(34, 10, 1, 2, "#ffe48c"), b.R(30, 14, 5, 1, "#ffe48c")
    b.R(8, 22, 6, 2, "#ffffff"), b.R(18, 22, 5, 2, "#f0a0a0")
    return b.a


def be_nuoc():
    """The basin of the glass house."""
    b = Nha(40, 34)
    d = SON["thep"]
    b.R(0, 8, 40, 26, d[4]), b.R(1, 9, 38, 11, d[1]), b.R(1, 9, 38, 1, d[0]), b.B(3, 11, 34, 8, "#5cb4e4", d[3]), b.R(6, 13, 12, 1, "#d0f4ff"), b.R(20, 15, 9, 1, "#d0f4ff")
    r = rng(2)
    for j in range(20, 33, 6):
        for i in range(-(j // 6 % 2) * 6, 40, 13):
            a, z = max(1, i), min(39, i + 12)
            if z > a:
                c = (d[1], d[2], mix(d[1], d[2], 0.5))[int(r.integers(3))]
                b.R(a, j, z - a, 5, c), b.R(a, j, z - a, 1, d[0])
    b.R(18, 0, 4, 12, "#4c5468"), b.R(19, 0, 1, 11, "#d8e4f0"), b.R(12, 2, 8, 3, "#4c5468"), b.R(12, 2, 7, 1, "#d8e4f0"), b.R(12, 4, 3, 3, "#4c5468"), b.R(13, 7, 1, 5, "#a0e0ff"), b.R(20, 0, 6, 2, "#d84c3c")
    return b.a


def chau():
    b = Nha(16, 20)
    b.B(2, 10, 12, 10, "#c86c48", "#5c2c24"), b.R(3, 11, 2, 8, "#ec9c74"), b.B(1, 8, 14, 4, "#d87c54", "#5c2c24"), b.R(2, 9, 12, 1, "#f8b48c")
    for x, y, c in ((3, 3, "#ff7c94"), (9, 1, "#ffffff"), (6, 5, "#ffd84c")):
        b.R(x + 1, y + 3, 1, 5, "#3c8c44"), b.R(x, y, 4, 4, c), b.R(x + 1, y + 1, 2, 2, "#e8a020")
    b.R(2, 7, 3, 1, "#6ccc58"), b.R(10, 6, 3, 2, "#6ccc58")
    return b.a


for son, c in (("xanh", "#5c9cdc"), ("do", "#e8604c"), ("luc", "#6cb464"), ("tim", "#a078d0"), ("vang", "#f4bc3c"), ("hong", "#f48ca8")):
    ND["giuong_" + son], ND["giuong2_" + son] = giuong(c), giuong(c, True)
ND["giuong_benh"] = giuong("#cfe4f0", False, "trang")
ND["ban_co"], ND["ban_tra"], ND["ghe"], ND["ghe_dua"], ND["ghe_dai"] = ban_co(), ban_tra(), ghe(), ghe_dua(), ghe_dai()
ND["bep"], ND["tu_lanh"], ND["be_rua"], ND["tivi"] = bep(), tu_lanh(), be_rua(), tivi()
for i in range(5):
    ND["cay_canh" + ("" if i == 0 else "abcd"[i - 1])] = cay_canh(i)
ND["dong_ho"], ND["lich"], ND["guong"], ND["guong_to"] = dong_ho(), lich(), guong(), guong_to()
ND["tranh"], ND["tranh2"] = khung_tranh(32, 25, ve_nui), khung_tranh(22, 28, ve_sen)
ND["tranh_ca"], ND["tranh_ga"], ND["tranh_chu"] = khung_tranh(32, 25, ve_ca, "do"), khung_tranh(24, 26, ve_ga), khung_tranh(20, 24, ve_chu, "dam")
ND["den_dung"], ND["den_treo"] = den_dung(), den_treo()
ND["chum_to"], ND["chum_nho"], ND["thung_ruou"], ND["bao_hat"], ND["ruong"] = chum(), chum(20, 22, ("#8cc4d8", "#5890b4", "#38648c", "#1c3450"), False), thung(), bao(), ruong()
ND["tu_ao"], ND["tu_go"], ND["tu_thuoc"], ND["ban_tho"], ND["bat_huong"] = tu(38, 56, "do"), tu(32, 52, "vua"), ke(48, ["lo", "lo", "lo"], "vua", 68), ban_tho(), bat_huong()
ND["be_ren"], ND["de"], ND["lo_nung"], ND["khung_cui"], ND["ghe_cat"], ND["ban_xoay"], ND["gia_roi"] = be_ren(), de(), lo_nung(), khung_cui(), ghe_cat(), ban_xoay(), gia_roi()
ND["cau_thang"], ND["cua_trong"] = cau_thang(), cua_trong()
ND["mang_co"], ND["mang_khong"], ND["o_ga"], ND["o_trung"], ND["dong_rom"], ND["kien_rom"], ND["thung_xuat"] = mang(True), mang(False), o_ga(), o_ga(True), dong_rom(), kien_rom(), thung_xuat()
ND["may_xot"] = may("#f0b444", nua(VAT["trung"]))
ND["may_pho_mai"] = may("#5ca8d8", nua(VAT["pho_mai"] if "pho_mai" in VAT else VAT["sua_bo"]))
ND["may_len"] = may("#e07c94", nua(VAT["len_cuu"]))
ND["nong_tam"], ND["cui"], ND["cui_nho"], ND["can_treo"], ND["luoi_treo"], ND["bang_den"], ND["be_nuoc"], ND["chau"] = nong_tam(), cui(), cui(), can_treo(), luoi_treo(), bang_den(), be_nuoc(), chau()
for m_ in range(4):
    for d_ in (False, True):
        for k_, n_ in ((0, "cua_so"), (1, "cua_so_trang")):
            s_ = cua_so(k_, m_, d_, rem=(("#f8a0a0", "#d8606c", "#a83c50"), ("#a8dcf4", "#6cb0dc", "#4480b0"))[k_])
            ND[f"{n_}.{m_}" + (".dem" if d_ else "")] = s_
    ND["cua_so"], ND["cua_so_trang"] = ND["cua_so.0"], ND["cua_so_trang.0"]

if __name__ == "__main__":
    from PIL import Image

    W_ = 640
    o = np.zeros((2600, W_, 4), np.uint8)
    o[:] = (214, 170, 116, 255)
    x = y = hh = 0
    for n, a in ND.items():
        h, w = a.shape[:2]
        if x + w + 5 > W_:
            x, y, hh = 0, y + hh + 5, 0
        z = a[..., 3] > 0
        o[y : y + h, x : x + w][z] = a[z]
        x, hh = x + w + 5, max(hh, h)
    im = Image.fromarray(o[: y + hh + 4, :, :3])
    im.resize((im.width * 2, im.height * 2), 0).save("/tmp/do_go.png")
    print(im.size, len(ND))
