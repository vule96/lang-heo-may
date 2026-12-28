"""What only comes out on feast days: flags, lanterns, the pots, drums, the bonfire, snow walls; and the boats, hurdles and
puppets of the games. VT gets what stands in the village (foot at the bottom row), HOI what the games draw."""

from noi_that import *
import ca  # both add their icons to VAT
import mon

HOI = {}
TOI = "#5a352c"  # outline of wood
NAM = ("#ee4e40", "#ffd24d", "#58ac64", "#4f8ed0", "#f48eb0")  # the five festive colours


def luoi(b):
    return np.mgrid[0 : b.h, 0 : b.w]


def bau(b, cx, cy, rx, ry, c, k=TOI, hi=None, lo=None):
    """A shaded oval with an outline."""
    yy, xx = luoi(b)
    d = ((xx - cx) / rx) ** 2 + ((yy - cy) / ry) ** 2
    m = d <= 1
    b.put(nb(m) & ~m, k)
    b.put(m, c)
    b.put(m & (((xx - cx + rx * 0.35) / rx) ** 2 + ((yy - cy + ry * 0.4) / ry) ** 2 < 0.24), hi or tone_k(c, 0.45))
    b.put(m & (((xx - cx + rx * 0.3) / rx) ** 2 + ((yy - cy + ry * 0.35) / ry) ** 2 > 1.05), lo or dk(c))
    return m


def lua_(b, cx, y, w, h, f, big=False):
    """Flames; f = frame."""
    yy, xx = luoi(b)
    for k, c in ((1.0, "#e0463c"), (0.72, "#f08a3c"), (0.46, "#ffd24d"), (0.22, "#fff8d8")):
        t = np.clip((y - yy) / (h * k), 0, 1)
        sway = np.sin((yy + f * 5) / 5.0) * (2.2 if big else 1.1) * t
        m = (np.abs(xx - cx - sway) < w * k / 2 * (1 - t**1.6)) & (yy <= y) & (yy > y - h * k)
        for s in (-1, 1):  # two little tongues beside the big one
            t2 = np.clip((y - yy) / (h * k * 0.62), 0, 1)
            m |= (np.abs(xx - cx - s * w * k * 0.3 - sway * 0.6) < w * k / 4.4 * (1 - t2)) & (yy <= y) & (yy > y - h * k * 0.62)
        b.put(m, c)


def co_hoi(f=0, w=34, h=66):
    b = Be(w, h)
    b.R(3, 2, 3, h - 2, TOI)
    b.R(4, 3, 1, h - 4, "#dca068")
    b.B(2, 0, 5, 5, "#ffd24d", TOI)
    for i in range(25):
        dy = int(round(1.6 * np.sin((i + f * 6) / 4.0)))
        for k, c in enumerate(("#3f7a4a", "#58ac64", "#4f8ed0", "#ffd24d", "#ee4e40")):
            q = k * 2 + (0 if k else 0)
            if q <= i < 25 - q:
                b.R(6 + i, 6 + dy + q, 1, 24 - 2 * q, c)
        if i % 4 < 2:  # the ragged edge
            b.R(6 + i, 30 + dy, 1, 3, "#3f7a4a")
            b.R(6 + i, 4 + dy, 1, 2, "#3f7a4a")
        if i > 21:
            b.R(6 + i, 6 + dy, 1, 24, "#58ac64" if i % 2 else "#3f7a4a")
    return b.a


VT["co_hoi0"], VT["co_hoi1"] = co_hoi(0), co_hoi(1)


def day_den(w=112, h=60):
    b = Be(w, h)
    for x in (2, w - 6):
        b.R(x, 4, 4, h - 4, TOI)
        b.R(x + 1, 5, 2, h - 6, "#a8c860")
        [b.R(x, y, 4, 1, "#5c7a3c") for y in range(12, h, 11)]
    for x in range(5, w - 5):
        y = 7 + int(9 * (1 - ((x - w / 2) / (w / 2 - 5)) ** 2))
        b.R(x, y, 1, 1, TOI)
    for i, c in enumerate(NAM):
        x = 14 + i * 19
        y = 7 + int(9 * (1 - ((x + 4 - w / 2) / (w / 2 - 5)) ** 2)) + 3
        bau(b, x + 4, y + 6, 6, 6, c)
        b.R(x + 2, y - 1, 5, 2, "#ffd24d")
        b.R(x + 2, y + 12, 5, 1, "#ffd24d")
        b.R(x + 4, y + 13, 1, 4, "#ee4e40")
        b.R(x + 4, y + 2, 1, 9, dk(c, 0.2))
    return b.a


VT["day_den"] = day_den()


def trong_cai(w=38, h=42):
    b = Be(w, h)
    for x in (4, w - 8):
        b.B(x, 14, 4, h - 15, "#c98348", TOI)
    b.B(2, h - 8, w - 4, 4, "#a8683e", TOI)
    bau(b, w // 2 - 0.5, 17, 16, 14.5, "#c8463c", "#5c1c24", "#ee6a5a", "#942f38")
    bau(b, w // 2 - 0.5, 17, 11.5, 10.5, "#f6e6c4", "#8a5a2c", "#fffaf0", "#d8c090")
    [b.R(int(w / 2 - 0.5 + 14 * np.cos(a)), int(17 + 12.5 * np.sin(a)), 1, 1, "#ffd24d") for a in np.arange(0, 6.28, 0.42)]
    b.R(w // 2 - 3, 14, 6, 6, "#ee4e40")
    b.R(w // 2 - 1, 15, 2, 4, "#ffd24d")
    return b.a


VT["trong_cai"] = trong_cai()


def ban_dai(w=76, h=38):
    b = Be(w, h)
    b.B(0, 11, w, 24, "#c8463c", "#5c1c24")
    b.R(1, 12, w - 2, 6, "#ee6a5a")
    b.R(1, 18, w - 2, 1, "#942f38")
    for x in range(2, w - 3, 5):
        b.R(x, 30, 3, 2, "#ffd24d")
        b.R(x + 1, 32, 1, 2, "#e8a83c")
    [b.R(x, 19, 1, 11, "#a83a38") for x in range(9, w, 12)]
    for x, c in ((8, "#f0f4fa"), (25, "#ffe9a0"), (42, "#f0f4fa"), (59, "#d8f0ff")):
        b.B(x - 5, 12, 12, 4, c, "#6d5c6a")
    for x, k in ((3, "banh_chung"), (20, "ca_kho"), (37, "xoi_dau_xanh"), (54, "banh_kem_dau")):
        if k in VAT:
            b.dan(VAT[k], x, -1)
    return b.a


VT["ban_dai"] = ban_dai()


def noi(w, h, f, big=False):
    b = Be(w, h)
    base = h - 5
    for i, x in enumerate((w // 2 - w // 3, w // 2 + w // 3 - 5, w // 2 - 3)):
        b.B(x, base - 7, 7, 8, ("#9aa0b0", "#8a90a4", "#7c8298")[i], "#4a4a60")
    lua_(b, w / 2, base, w * 0.62, 15 if not big else 20, f)
    cy = h - 24 if not big else h - 32
    r = w * 0.4
    m = bau(b, w / 2 - 0.5, cy, r, h * 0.22, "#5c5468", "#2a2434", "#8c84a0", "#3c3448")
    b.B(int(w / 2 - r) - 2, int(cy - h * 0.2), int(2 * r) + 4, 5, "#746c84", "#2a2434")
    b.R(int(w / 2 - r) + 1, int(cy - h * 0.2) + 1, int(2 * r) - 2, 1, "#a8a0b8")
    top = int(cy - h * 0.2)
    if big:  # soup with everything in it
        b.R(int(w / 2 - r) + 3, top + 1, int(2 * r) - 6, 3, "#e8a050")
        [b.R(int(w / 2 - r) + 6 + i * 6, top + 1, 3, 2, c) for i, c in enumerate(("#ee6a4a", "#7cc84c", "#fff2c0", "#f0b43c", "#7cc84c", "#ee6a4a", "#fff2c0", "#c86cb0"))]
    else:
        [b.B(int(w / 2 - r) + 4 + i * 8, top - 3, 8, 6, "#58a04a", "#1f5a3c") for i in range(3)]
    yy, xx = luoi(b)
    for i in range(4):  # steam
        x = w / 2 - r * 0.6 + i * r * 0.42
        for y in range(2, top - 3):
            if (y + f * 3 + i * 4) % 9 < 5:
                X = int(x + 2 * np.sin((y + f * 4 + i * 7) / 4.0))
                b.a[y, X : X + 2] = (244, 246, 250, 170)
    return b.a


for f_ in (0, 1):
    VT[f"noi_banh{f_}"] = noi(44, 54, f_)
    VT[f"noi_to{f_}"] = noi(84, 74, f_, True)


def la_dong(w=44, h=18):
    b = Be(w, h)
    for x, c in ((1, "#58a04a"), (9, "#7cc85c"), (4, "#46904a")):
        yy, xx = luoi(b)
        m = (((xx - x - 9) / 10) ** 2 + ((yy - 10) / 4.4) ** 2 < 1)
        b.put(nb(m) & ~m, "#1f5a3c")
        b.put(m, c)
        b.put(m & (yy == 10), "#c4ee94")
    bau(b, 33, 9, 9, 7.5, "#dca860", TOI)
    bau(b, 33, 7, 7, 4.5, "#fffaf0", "#b8874c", "#ffffff", "#e6dcc8")
    return b.a


VT["la_dong"] = la_dong()


def cay_neu(w=36, h=112):
    b = Be(w, h)
    yy, xx = luoi(b)
    for y in range(6, h):
        x = 15 + int(round(5 * max(0, (24 - y) / 18) ** 2))
        b.R(x - 1, y, 4, 1, "#3c5a2c")
        b.R(x, y, 2, 1, "#8cc050" if y % 12 else "#4c7a34")
    for x, y, s in ((21, 5, 1), (23, 9, 1), (18, 12, -1), (20, 14, 1), (15, 18, -1), (17, 21, 1)):
        for i in range(9):
            b.R(x + s * i, y + i // 2, 2, 2, "#7cc050" if i % 3 else "#46904a")
    b.R(24, 12, 1, 6, TOI)
    bau(b, 24.5, 22, 4.5, 4.5, "#ee4e40", "#7a1c34")
    b.R(23, 26, 3, 6, "#ffd24d")
    for i, (y, c) in enumerate(((34, "#ffd24d"), (46, "#ee4e40"), (58, "#58ac64"), (70, "#4f8ed0"))):
        b.R(17, y, 10, 1, TOI)
        b.B(22, y + 1, 8, 9, c, TOI)
        b.R(24, y + 3, 4, 1, "#fff2c0")
        b.R(24, y + 6, 4, 1, "#fff2c0")
    return b.a


VT["cay_neu"] = cay_neu()


def chau_cay(kind, w=36, h=56):
    b = Be(w, h)
    r = np.random.default_rng(7 if kind == "dao" else 11)
    b.R(w // 2 - 1, 22, 3, h - 34, "#6d4434")
    for s, y in ((-1, 34), (1, 30), (-1, 24), (1, 20)):
        [b.R(w // 2 + s * i, y - i, 2, 2, "#6d4434") for i in range(9)]
    if kind == "dao":
        yy, xx = luoi(b)
        for i in range(74):
            a, k = r.random() * 6.28, r.random() ** 0.6
            x, y = int(w / 2 + 14 * k * np.cos(a)), int(18 + 15 * k * np.sin(a))
            b.R(x - 1, y - 1, 3, 3, ("#f590b0", "#ffc4d6", "#ffd9e6")[i % 3])
            b.R(x, y, 1, 1, "#fff6a8" if i % 4 == 0 else "#ffffff")
        [b.R(int(w / 2 + 12 * np.cos(i)), int(19 + 12 * np.sin(i * 1.7)), 2, 1, "#7cc85c") for i in range(9)]
    else:
        bau(b, w / 2 - 0.5, 20, 14, 16, "#46904a", "#1f5a3c", "#7cc85c", "#2f7040")
        for i in range(24):
            a, k = r.random() * 6.28, r.random() ** 0.5
            x, y = int(w / 2 + 11 * k * np.cos(a)), int(21 + 13 * k * np.sin(a))
            b.B(x - 2, y - 2, 4, 4, "#f8a030", "#a8522e")
            b.R(x - 1, y - 1, 1, 1, "#ffe08a")
    for i in range(14):
        k = 11 - i // 4 if i > 3 else 12
        b.R(w // 2 - k, h - 15 + i, 2 * k, 1, "#34588c")
        b.R(w // 2 - k + 1, h - 15 + i, 2 * k - 2, 1, "#eef4fc" if i > 3 else "#7cbcec")
        if i in (6, 9):
            b.R(w // 2 - k + 3, h - 15 + i, 2 * k - 6, 1, "#4f8ed0")
    b.B(w // 2 - 5, h - 10, 10, 6, "#ee4e40", "#7a1c34")
    b.R(w // 2 - 2, h - 9, 4, 3, "#ffd24d")
    return b.a


VT["chau_dao"], VT["chau_quat"] = chau_cay("dao"), chau_cay("quat")


def vach_dua(w=128, h=62):
    b = Be(w, h)
    for x in (2, w - 8):
        b.B(x, 6, 6, h - 7, "#eef4fc", TOI)
        [b.R(x + 1, y, 4, 5, "#ee4e40") for y in range(8, h - 6, 10)]
    b.B(4, 8, w - 8, 18, "#c8463c", "#5c1c24")
    b.R(5, 9, w - 10, 2, "#ee6a5a")
    for i in range(0, w - 12, 5):
        for k in range(2):
            b.R(6 + i, 19 + k * 3, 5, 3, "#ffffff" if (i // 5 + k) % 2 else "#40283c")
    if "co_ngua" in VAT:
        b.dan(VAT["co_ngua"], w // 2 - 8, 6)
    for i, c in enumerate(NAM * 3):
        x = 10 + i * 8
        if x > w - 14:
            break
        [b.R(x + k // 2, 26 + k, 6 - k, 1, c) for k in range(6)]
    return b.a


VT["vach_dua"] = vach_dua()


def long_ga(w=28, h=26):
    b = Be(w, h)
    yy, xx = luoi(b)
    m = (((xx - w / 2 + 0.5) / 13) ** 2 + ((yy - 25) / 23) ** 2 < 1) & (yy < 25)
    b.put(nb(m) & ~m, TOI)
    b.put(m, "#8a5a34")
    b.put(m & (((xx - yy) % 6 < 2) | ((xx + yy) % 6 < 2)), "#e8bc74")
    b.put(m & (yy > 21), "#c98f4c")
    b.B(w // 2 - 4, 1, 8, 4, "#e8bc74", TOI)
    return b.a


VT["long_ga"] = long_ga()


def san_dau(w=96, h=44):
    b = Be(w, h)
    m = bau(b, w / 2 - 0.5, h / 2 - 0.5, w / 2 - 2, h / 2 - 2, "#c98f4c", TOI, "#c98f4c", "#c98f4c")
    m2 = bau(b, w / 2 - 0.5, h / 2 - 0.5, w / 2 - 6, h / 2 - 5, "#ecd096", "#a8683e", "#f6e2b0", "#dcb878")
    r = np.random.default_rng(3)
    for _ in range(60):
        x, y = int(r.integers(8, w - 10)), int(r.integers(6, h - 6))
        if m2[y, x]:
            b.R(x, y, int(r.integers(2, 5)), 1, ("#fff2c8", "#c89c58")[int(r.integers(0, 2))])
    return b.a


VT["san_dau"] = san_dau()


def sao5(b, cx, cy, r, c, k, hi):
    yy, xx = luoi(b)
    a = np.arctan2(xx - cx, -(yy - cy))
    d = np.hypot(xx - cx, yy - cy)
    t = np.abs(((a / (2 * np.pi) * 5) % 1) - 0.5) * 2  # 1 at a point, 0 between two
    lim = r * (0.42 + 0.58 * t**1.6)
    m = d < lim
    b.put(nb(m) & ~m, k)
    b.put(m, c)
    b.put(m & (d < lim * 0.55), hi)
    return m


def den_sao(w=32, h=58):
    b = Be(w, h)
    b.R(w // 2 - 1, 24, 3, h - 25, TOI)
    b.R(w // 2, 24, 1, h - 26, "#dca068")
    yy, xx = luoi(b)
    d = np.hypot(xx - w / 2 + 0.5, yy - 16)
    ring = (d < 15.4) & (d > 13.4)
    b.put(ring, "#ffd24d")
    b.put((d >= 15.4) & (d < 16.4), "#a8621c")
    sao5(b, w / 2 - 0.5, 16, 15, "#ee4e40", "#8a1c34", "#ffb04a")
    b.put(d < 3.5, "#fff8d8")
    for s in (-1, 1):
        [b.R(int(w / 2 + s * 12), 26 + i, 2, 1, ("#f48eb0", "#ffd24d")[i // 3 % 2]) for i in range(9)]
    return b.a


VT["den_sao"] = den_sao()


def mam_co(w=58, h=48):
    b = Be(w, h)
    for x in (8, w - 13):
        b.B(x, h - 14, 5, 13, "#a8683e", TOI)
    bau(b, w / 2 - 0.5, h - 15, w / 2 - 2, 8, "#c8463c", "#5c1c24", "#ee6a5a", "#942f38")
    for k, x, y in (("buoi_da_xanh", 5, 16), ("chuoi", 20, 19), ("trai_hong", 36, 18), ("dua_hau", 27, 7), ("banh_trung_thu", 12, 21), ("banh_trung_thu", 40, 22), ("buoi_da_xanh", 14, 6)):
        if k in VAT:
            b.dan(VAT[k], x, y)
    b.B(w // 2 - 2, 0, 3, 9, "#eef4fc", "#6d5c6a")
    b.R(w // 2 - 1, -1, 1, 2, "#ffd24d")
    return b.a


VT["mam_co"] = mam_co()


def dau_lan(w=62, h=46):
    """The lion of the children: a big painted head, a cloth body, two pairs of legs."""
    b = Be(w, h)
    for i in range(34):  # body
        y = 14 + int(3 * np.sin(i / 5.0))
        b.R(26 + i, y - 1, 1, 24, "#7a1c34")
        c = NAM[i // 7 % 5]
        b.R(26 + i, y, 1, 21, c)
        b.R(26 + i, y + 18, 1, 4, "#ffd24d" if i % 2 else "#f08a3c")
        if i % 7 == 0:
            b.R(26 + i, y, 1, 18, dk(c))
    for x in (32, 38, 50, 55):
        b.B(x, 36, 5, 8, "#4f8ed0", "#28406c")
        b.R(x, 42, 5, 2, "#40283c")
    m = bau(b, 18, 20, 17, 16, "#ee4e40", "#5c1c24", "#ff8a6a", "#b83038")
    yy, xx = luoi(b)
    b.put((np.abs(xx - 18) < 14) & (yy > 24) & (yy < 29) & m, "#fff8e8")
    b.put((np.abs(xx - 18) < 14) & (yy >= 29) & (yy < 33) & m, "#7a1c34")
    b.R(6, 24, 25, 1, "#ffd24d")
    for x in (10, 25):
        bau(b, x, 15, 5, 5, "#ffffff", "#40283c", "#ffffff", "#dfe6f4")
        b.R(x - 1, 14, 3, 3, "#40283c")
        b.R(x, 14, 1, 1, "#ffffff")
        [b.R(x - 6 + i * 2, 8 - (i % 2), 2, 3, "#ffd24d") for i in range(6)]
    bau(b, 18, 21, 4, 3, "#ffd24d", "#a8621c")
    b.B(15, 1, 6, 6, "#ffd24d", "#a8621c")
    [b.R(3 + i, 33 + (i % 3), 1, 5, "#fff2c0") for i in range(30)]
    return b.a


VT["dau_lan"] = dau_lan()


def lua_trai(f, w=66, h=74, chay=True):
    b = Be(w, h)
    base = h - 7
    bau(b, w / 2 - 0.5, base, 28, 6, "#5c4a50", "#3c2c34", "#746068", "#4a3a42")
    [b.B(int(w / 2 + 25 * np.cos(a)) - 4, int(base + 4.6 * np.sin(a)) - 3, 8, 6, ("#a8acbc", "#8c90a4")[i % 2], "#4a4a60") for i, a in enumerate(np.arange(0, 6.28, 0.7))]
    for s in (-1, 1):
        for i in range(24):
            b.R(int(w / 2 + s * (20 - i * 1.4)) - 2, base - 2 - i, 5, 3, "#6d3c2c")
            b.R(int(w / 2 + s * (20 - i * 1.4)) - 1, base - 2 - i, 3, 1, "#b87846")
    if not chay:  # wet wood: a thread of smoke is all
        for i in range(26):
            b.R(int(w / 2 + 3 * np.sin(i / 4.0)), base - 28 - i, 2, 1, "#c8ccd8")
        return b.a
    lua_(b, w / 2, base + 1, 34, 58, f, True)
    r = np.random.default_rng(20 + f)
    for _ in range(9):
        b.R(int(w / 2 + r.integers(-22, 23)), int(r.integers(2, 34)), 1, 1, ("#ffd24d", "#f08a3c")[int(r.integers(0, 2))])
    return b.a


for f_ in range(3):
    VT[f"lua_trai{f_}"] = lua_trai(f_)
VT["dong_cui"] = lua_trai(0, chay=False)


def cui_ghe(w=54, h=18):
    b = Be(w, h)
    b.B(3, 4, w - 6, 11, "#a8683e", TOI)
    b.R(4, 5, w - 8, 3, "#d9985e")
    [b.R(x, 9, 7, 1, "#7a442f") for x in range(8, w - 12, 13)]
    bau(b, w - 5, 9.5, 4, 5, "#f0c890", TOI)
    b.R(w - 6, 9, 2, 2, "#a8683e")
    return b.a


VT["cui_ghe"] = cui_ghe()


def ong_phao(w=34, h=30):
    b = Be(w, h)
    b.B(1, h - 9, w - 2, 8, "#a8683e", TOI)
    for i, c in enumerate(("#ee4e40", "#ffd24d", "#4f8ed0", "#58ac64")):
        x, y = 3 + i * 7, 4 + (i % 2) * 4
        b.B(x, y, 7, h - 10 - y, c, "#40283c")
        b.R(x + 1, y + 4, 5, 2, "#ffffff")
        b.R(x + 2, y, 3, 2, "#40283c")
    return b.a


VT["ong_phao"] = ong_phao()


def thanh_tuyet(w=58, h=26):
    b = Be(w, h)
    for row in range(3):
        for i in range(-1, 5):
            x = i * 13 + (row % 2) * 6
            b.B(x, 5 + row * 7, 14, 8, "#eaf2fc", "#8ba2c8")
            b.R(x + 1, 6 + row * 7, 12, 2, "#ffffff")
    b.a[:, :1] = 0
    b.a[:, w - 1 :] = 0
    for i in range(7):
        bau(b, 5 + i * 8, 5, 4.6, 3.8, "#ffffff", "#8ba2c8", "#ffffff", "#d4e2f4")
    return b.a


VT["thanh_tuyet"] = thanh_tuyet()


def nguoi_tuyet(w=32, h=46):
    b = Be(w, h)
    bau(b, w / 2 - 0.5, h - 13, 12.5, 11.5, "#eaf2fc", "#8ba2c8", "#ffffff", "#c4d6ee")
    bau(b, w / 2 - 0.5, 18, 9, 8.5, "#eaf2fc", "#8ba2c8", "#ffffff", "#c4d6ee")
    b.R(w // 2 - 4, 15, 2, 2, "#40283c")
    b.R(w // 2 + 3, 15, 2, 2, "#40283c")
    b.R(w // 2 - 1, 18, 6, 2, "#f08a3c")
    [b.R(w // 2 - 3 + i, 22 + (0 if 0 < i < 5 else -1), 1, 1, "#40283c") for i in range(6)]
    b.B(6, 24, w - 12, 5, "#ee4e40", "#7a1c34")
    b.B(w - 13, 26, 5, 11, "#ee4e40", "#7a1c34")
    [b.R(w // 2 - 1, y, 2, 2, "#40283c") for y in (32, 37)]
    b.B(w // 2 - 10, 9, 20, 3, "#3c3448", "#201828")
    b.B(w // 2 - 7, 1, 14, 9, "#4c4460", "#201828")
    b.R(w // 2 - 6, 7, 12, 2, "#ee4e40")
    for s in (-1, 1):
        [b.R(int(w / 2 + s * (11 + i)), 30 - i, 1, 2, "#6d4434") for i in range(5)]
    return b.a


VT["nguoi_tuyet"] = nguoi_tuyet()


def bang(kind, w=54, h=56):
    b = Be(w, h)
    for x in (6, w - 11):
        b.B(x, 6, 5, h - 7, "#a8683e", TOI)
    b.B(1, 8, w - 2, 32, "#d9985e", TOI)
    b.B(4, 11, w - 8, 26, "#fff8e8", "#a8683e")
    if kind == "diem":
        for i, c in enumerate(("#ffd24d", "#d4dce8", "#e09a5c")):
            y = 14 + i * 7
            bau(b, 10, y + 2, 3, 3, c, "#6d5c6a")
            b.R(17, y + 1, (24, 18, 13)[i], 3, ("#ee4e40", "#4f8ed0", "#58ac64")[i])
    elif kind == "ca":
        for x in range(6, w - 8, 4):
            b.R(x, 32, 1, 4 if (x - 6) % 12 == 0 else 2, "#40283c")
        if "ca_thu" in VAT:
            q = VAT["ca_thu"]
            b.dan(np.repeat(np.repeat(q, 2, 0), 2, 1)[4:22], 10, 13)
    b.B(w // 2 - 8, 1, 16, 9, "#ee4e40", "#7a1c34")
    b.R(w // 2 - 2, 3, 4, 4, "#ffd24d")
    return b.a


VT["bang_diem"], VT["bang_ca"] = bang("diem"), bang("ca")


def ban_phieu(w=58, h=54):
    b = Be(w, h)
    [b.B(x, 12, 4, h - 14, "#c98348", TOI) for x in (3, w - 7)]
    b.B(2, h - 24, w - 4, 18, "#4f8ed0", "#28406c")
    b.R(3, h - 23, w - 6, 6, "#8cc4f4")
    mai_hien(b, 1, 3, w - 2, "#ee4e40", "#fff2c0", 13)
    b.B(8, h - 30, 14, 10, "#dca860", TOI)  # the cash box
    b.R(13, h - 27, 4, 3, "#ffd24d")
    for i in range(3):
        b.B(28 + i * 8, h - 27 + (i % 2), 9, 6, ("#fff8e8", "#ffe08a", "#ffd0c0")[i], "#a8683e")
    if "i_ngua" in S:
        b.dan(S["i_ngua"], w // 2 - 8, h - 19)
    return b.a


VT["ban_phieu"] = ban_phieu()


def ma_xanh(w=46, h=16):
    b = Be(w, h)
    for i in range(4):
        x = 2 + i * 11
        [b.R(x + k, 3 - (k * 3 % 3) + 1, 1, 9, ("#a8e060", "#62b848")[k % 2]) for k in range(9)]
        b.R(x, 9, 9, 2, "#e8bc74")
        b.R(x, 11, 9, 3, "#7a6a44")
    return b.a


VT["ma_xanh"] = ma_xanh()


def dong_lua(w=46, h=42):
    b = Be(w, h)
    for x, y in ((3, 20), (23, 20), (13, 6)):
        for k in range(20):
            b.R(x + k, y + 4 + abs(k - 9) // 3, 1, 14 - abs(k - 9) // 4, ("#e8bc54", "#c89638", "#f6dc84")[k % 3])
            b.R(x + k, y + abs(k - 9) // 2, 1, 5, ("#ffe08a", "#f0c050")[k % 2])
        b.R(x + 1, y + 12, 18, 2, "#a8683e")
    yy, xx = luoi(b)
    m = b.a[..., 3] > 0
    b.put(nb(m) & ~m, "#7a5a24")
    return b.a


VT["dong_lua"] = dong_lua()


def dong_qua(w=48, h=34):
    b = Be(w, h)

    def hop(x, y, w_, h_, c, r):
        b.B(x, y, w_, h_, c, "#40283c")
        b.R(x + 1, y + 1, w_ - 2, 3, tone_k(c, 0.4))
        b.R(x + w_ // 2 - 1, y + 1, 3, h_ - 2, r)
        b.R(x + 1, y + h_ // 2, w_ - 2, 2, r)
        b.B(x + w_ // 2 - 3, y - 3, 3, 4, r, "#40283c")
        b.B(x + w_ // 2 + 1, y - 3, 3, 4, r, "#40283c")

    hop(2, 14, 17, 18, "#ee4e40", "#ffd24d")
    hop(28, 16, 18, 16, "#58ac64", "#fff2c0")
    hop(16, 18, 14, 14, "#4f8ed0", "#ffffff")
    hop(10, 4, 14, 12, "#ffd24d", "#ee4e40")
    hop(25, 6, 13, 11, "#f48eb0", "#ffffff")
    return b.a


VT["dong_qua"] = dong_qua()
for n in ("co_hoi0", "co_hoi1", "day_den", "trong_cai", "ban_dai", "vach_dua", "bang_diem", "bang_ca", "ban_phieu", "den_sao", "cui_ghe", "thanh_tuyet", "cay_neu"):
    VT[n + ".3"] = tang_tuyet(VT[n], 2)

# ------------------------------------------------------------------ the games


def thuyen_rong(c, w=150, h=40):
    """A long racing boat with a dragon's head, seen from the side; the rowers are put in by the game."""
    b = Be(w, h)
    hi, ba, lo = tone_k(c, 0.4), c, dk(c, 0.35)
    yy, xx = luoi(b)
    top = h - 17 - 4 * np.clip(np.abs(xx - w / 2) - w * 0.32, 0, 99) / 10
    m = (yy >= top) & (yy < h - 4 - np.clip(np.abs(xx - w / 2) - w * 0.36, 0, 99) / 3) & (xx > 8) & (xx < w - 8)
    b.put(nb(m) & ~m, "#40283c")
    b.put(m, ba)
    b.put(m & (yy < top + 3), "#ffd24d")
    b.put(m & (yy >= top + 3) & (yy < top + 5), hi)
    b.put(m & (yy > h - 8), lo)
    b.put(m & (yy > top + 5) & ((xx + yy * 2) % 10 < 4) & (yy < h - 7), hi)
    # the head at the right, the tail at the left
    b.B(w - 16, 6, 9, 20, ba, "#40283c")
    b.R(w - 15, 7, 3, 18, hi)
    b.B(w - 17, 0, 16, 12, ba, "#40283c")
    b.R(w - 16, 1, 13, 3, hi)
    b.R(w - 9, 3, 3, 3, "#ffffff")
    b.R(w - 8, 4, 2, 2, "#40283c")
    b.R(w - 8, 9, 7, 2, "#fff8e8")
    [b.R(w - 19 + i % 2, 2 + i * 3, 3, 2, "#ffd24d") for i in range(7)]
    b.R(w - 14, 0, 2, 1, "#ffd24d")
    for i in range(12):
        b.R(4 + i // 2, 10 + i, 3, 2, ("#ffd24d", ba)[i // 3 % 2])
        b.R(3 + i // 2, 10 + i, 1, 2, "#40283c")
    return b.a


for n_, c_ in (("do", "#d8443c"), ("xanh", "#3f7ec8"), ("luc", "#3f9a58"), ("tim", "#8f5cb8")):
    HOI["thuyen." + n_] = thuyen_rong(c_)


def rao_ngua(w=22, h=30):
    b = Be(w, h)
    for x in (0, w - 5):
        b.B(x, 2, 5, h - 3, "#eef4fc", TOI)
    for y in (6, 14):
        b.B(1, y, w - 2, 6, "#ee4e40", "#7a1c34")
        [b.R(x, y + 1, 4, 4, "#fff8e8") for x in range(4, w - 4, 8)]
    return b.a


HOI["rao"] = rao_ngua()


def phao_nuoc(w=20, h=22):
    b = Be(w, h)
    bau(b, w / 2 - 0.5, 14, 8.5, 6.5, "#ee4e40", "#7a1c34")
    yy, xx = luoi(b)
    b.put((yy > 11) & (yy < 16) & (b.a[..., 3] > 0) & (b.a[..., 0] > 150), "#fff8e8")
    b.R(w // 2 - 1, 1, 2, 7, TOI)
    b.R(w // 2 + 1, 1, 7, 5, "#ffd24d")
    return b.a


HOI["phao"] = phao_nuoc()


def teu(pose, w=72, h=84):
    """Chú Tễu, the clown of the water puppets: bare belly, two tufts of hair, a red loincloth. pose = where his arms point."""
    b = Be(w, h)
    cx = w // 2
    da, toi, sang = "#f2b88c", "#7a3c34", "#ffd9b4"
    lean = {"trai": -3, "phai": 3}.get(pose, 0)
    drop = {"xuong": 7}.get(pose, 0)
    y0 = 14 + drop
    # arms
    tay = {
        "": ((-20, 34), (20, 34)),
        "len": ((-17, 2), (17, 2)),
        "xuong": ((-21, 52), (21, 52)),
        "trai": ((-29, 26), (-13, 38)),
        "phai": ((13, 38), (29, 26)),
    }[pose]
    for (dx, dy), s in zip(tay, (-1, 1)):
        x1, y1, x2, y2 = cx + s * 10 + lean, y0 + 27, cx + dx + lean, 14 + dy
        n = max(abs(x2 - x1), abs(y2 - y1), 1)
        for i in range(n + 1):
            x, y = x1 + (x2 - x1) * i // n, y1 + (y2 - y1) * i // n
            b.R(x - 3, y - 3, 7, 7, toi)
        for i in range(n + 1):
            x, y = x1 + (x2 - x1) * i // n, y1 + (y2 - y1) * i // n
            b.R(x - 2, y - 2, 5, 5, da)
            b.R(x - 2, y - 2, 2, 2, sang)
    # belly, loincloth
    bau(b, cx + lean - 0.5, y0 + 36, 14, 15, da, toi, sang, "#d8946c")
    b.R(cx + lean - 1, y0 + 38, 2, 2, toi)
    b.B(cx + lean - 14, y0 + 44, 28, 8, "#ee4e40", "#7a1c34")
    b.B(cx + lean - 5, y0 + 47, 10, 12, "#ee4e40", "#7a1c34")
    b.R(cx + lean - 13, y0 + 45, 26, 2, "#ff8a6a")
    # head
    bau(b, cx + lean - 0.5, y0 + 10, 13.5, 12.5, da, toi, sang, "#e0a078")
    for s in (-1, 1):
        b.R(cx + lean + s * 6 - 2, y0 + 7, 4, 2, "#40283c")
        b.R(cx + lean + s * 6 - 2, y0 + 5, 1, 1, "#40283c")
        bau(b, cx + lean + s * 9 - 0.5, y0 + 13, 2.4, 1.8, "#ff9a84", "#ff9a84", "#ff9a84", "#ff9a84")
        bau(b, cx + lean + s * 8 - 0.5, y0 - 3, 4, 3.6, "#40283c", "#201828", "#5c4460", "#30203c")
        b.R(cx + lean + s * 8 - 2, y0, 4, 2, "#ee4e40")
    b.B(cx + lean - 7, y0 + 13, 14, 6, "#8a1c34", toi)
    b.R(cx + lean - 6, y0 + 14, 12, 2, "#ffffff")
    b.R(cx + lean - 1, y0 + 8, 3, 3, "#d8946c")
    # the water comes up to his knees
    yy, xx = luoi(b)
    for s in (-1, 1):
        b.B(cx + lean + s * 7 - 4, y0 + 52, 8, 12, da, toi)
    return b.a


for p_ in ("", "len", "xuong", "trai", "phai"):
    HOI["teu." + (p_ or "dung")] = teu(p_)


def rong(w=96, h=44):
    """The water dragon that swims past behind the clown."""
    b = Be(w, h)
    for i in range(70):
        y = 22 + int(8 * np.sin(i / 7.0))
        b.R(4 + i, y - 1, 1, 14, "#1f5a3c")
        b.R(4 + i, y, 1, 12, "#58b064" if i // 3 % 2 else "#46984c")
        b.R(4 + i, y + 8, 1, 4, "#ffe08a")
        if i % 6 < 3:
            b.R(4 + i, y - 4, 1, 4, "#ee4e40")
    bau(b, 78, 18, 12, 9, "#58b064", "#1f5a3c")
    b.B(82, 16, 13, 6, "#58b064", "#1f5a3c")
    b.R(83, 19, 11, 1, "#fff8e8")
    b.B(79, 11, 6, 6, "#ffffff", "#40283c")
    b.R(82, 13, 2, 2, "#40283c")
    [b.R(70 - i, 6 + i // 2, 2, 3, "#ffd24d") for i in range(10)]
    [b.R(88 + i, 22 + i, 1, 3, "#ffd24d") for i in range(6)]
    return b.a


HOI["rong"] = rong()


def lop_banh():
    """The layers of a new year's cake from above, 44x44: leaves, rice, beans, pork, tied."""
    o = {}
    for n, c, k in (("la", "#58a04a", "#1f5a3c"), ("gao", "#fffaf0", "#b8a890"), ("dau", "#ffd860", "#a8841c"), ("thit", "#e88a7c", "#8a3c3c"), ("goi", "#46904a", "#1f5a3c"), ("lat", "#46904a", "#1f5a3c")):
        b = Be(44, 44)
        r = np.random.default_rng(5)
        z = {"la": 22, "gao": 18, "dau": 14, "thit": 11, "goi": 19, "lat": 19}[n]
        b.B(22 - z, 22 - z, 2 * z, 2 * z, c, k)
        for _ in range({"la": 0, "gao": 90, "dau": 60, "thit": 16}.get(n, 0)):
            x, y = r.integers(24 - z, 20 + z, 2)
            b.R(int(x), int(y), 2, 1, (tone_k(c, 0.5), dk(c, 0.14))[int(r.integers(0, 2))])
        if n in ("la", "goi", "lat"):
            [b.R(23 - z, y, 2 * z - 2, 1, tone_k(c, 0.25)) for y in range(26 - z, 21 + z, 6)]
            b.R(21, 23 - z, 2, 2 * z - 2, tone_k(c, 0.45))
        if n == "thit":
            [b.R(14, y, 16, 2, "#fff0e4") for y in (17, 24)]
        if n == "lat":
            for q in (14, 28):
                b.R(q, 4, 3, 36, "#a8841c")
                b.R(q, 4, 1, 36, "#ffe08a")
                b.R(4, q, 36, 3, "#a8841c")
                b.R(4, q, 36, 1, "#ffe08a")
        o[n] = b.a
    return o


for n_, a_ in lop_banh().items():
    HOI["banh." + n_] = a_


def bieu_phao():
    b = Be(16, 16)
    bau(b, 7.5, 7.5, 7.4, 7.4, "#28326a", "#1c2450", "#364482", "#1c2450")
    for i, a in enumerate(np.arange(0, 6.28, 6.28 / 10)):
        for r_, c in ((3, "#fff8d8"), (5, NAM[i % 5]), (7, dk(NAM[i % 5], 0.1))):
            b.R(int(round(7.5 + r_ * np.cos(a))), int(round(7.5 + r_ * np.sin(a))), 1, 1, c)
    b.R(7, 7, 2, 2, "#ffffff")
    return b.a


HOI["i_phao"] = bieu_phao()


def bieu_roi():
    b = Be(16, 16)
    bau(b, 7.5, 9, 6, 5.6, "#f2b88c", "#7a3c34", "#ffd9b4", "#e0a078")
    for x in (4, 11):
        bau(b, x - 0.5, 2.5, 2, 1.8, "#40283c", "#201828", "#5c4460", "#30203c")
        b.R(x - 1, 8, 2, 1, "#40283c")
    b.R(5, 11, 5, 2, "#8a1c34")
    b.R(5, 11, 5, 1, "#ffffff")
    return b.a


HOI["i_roi"] = bieu_roi()


def bieu_boi():
    b = Be(16, 16)
    bau(b, 7.5, 7.5, 7.4, 7.4, "#5cb4ee", "#28406c", "#8cd0fa", "#4b8fd0")
    bau(b, 7.5, 5, 2.6, 2.4, "#f2b88c", "#7a3c34")
    b.R(5, 2, 6, 2, "#ee4e40")
    [b.R(2 + i, 9 + (i // 2) % 2, 1, 1, "#ffffff") for i in range(12)]
    [b.R(3 + i, 12 + (i // 2) % 2, 1, 1, "#c4ecff") for i in range(10)]
    return b.a


HOI["i_boi"] = bieu_boi()



def ky_vat():
    b = Be(16, 16)  # a wooden clown
    bau(b, 7.5, 5, 4, 3.8, "#f2b88c", "#7a3c34", "#ffd9b4", "#e0a078")
    b.R(5, 0, 2, 2, "#40283c")
    b.R(9, 0, 2, 2, "#40283c")
    b.R(5, 5, 2, 1, "#40283c")
    b.R(8, 5, 2, 1, "#40283c")
    b.R(6, 7, 3, 1, "#8a1c34")
    b.B(4, 9, 8, 4, "#ee4e40", "#7a1c34")
    b.B(2, 13, 12, 3, "#a8683e", TOI)
    VAT["con_teu"] = b.a
    b = Be(16, 16)  # a book of riddles
    b.B(2, 1, 12, 14, "#4f86d8", "#28406c")
    b.R(3, 2, 2, 12, "#34588c")
    b.R(12, 2, 1, 12, "#fff8e8")
    b.B(6, 4, 6, 8, "#fff2c0", "#a8862c")
    for x, y in ((8, 5), (9, 5), (10, 6), (9, 7), (8, 8), (8, 10)):
        b.R(x, y, 1, 1, "#40283c")
    VAT["sach_do"] = b.a
    b = Be(16, 16)  # a medal on a ribbon
    for i in range(6):
        b.R(3 + i // 2, 1 + i, 3, 1, "#ee4e40")
        b.R(10 - i // 2, 1 + i, 3, 1, "#4f8ed0")
    bau(b, 7.5, 10.5, 4.6, 4.6, "#ffd24d", "#8a5a1c", "#fff2a8", "#e0a030")
    b.R(7, 8, 1, 5, "#a8621c")
    VAT["huy_chuong"] = b.a
    b = Be(16, 16)  # a ticket for the races
    b.B(0, 4, 16, 9, "#ffe08a", "#8a5a1c")
    b.R(1, 5, 14, 2, "#fff2c0")
    [b.R(4, y, 1, 1, "#a8621c") for y in range(5, 12, 2)]
    b.R(7, 7, 6, 3, "#ee4e40")
    b.R(0, 8, 1, 2, "#8a5a1c")
    VAT["phieu"] = b.a


ky_vat()

if __name__ == "__main__":
    p = Pix("#9cdc66", w=900, h=640)
    x = y = 5
    hh = 0
    moi = [n for n in VT if VT[n] is not None and n.split(".")[0].rstrip("0123456789") in ("co_hoi", "day_den", "trong_cai", "ban_dai", "noi_banh", "noi_to", "la_dong", "cay_neu", "chau_dao", "chau_quat", "vach_dua", "long_ga", "san_dau", "den_sao", "mam_co", "dau_lan", "lua_trai", "cui_ghe", "ong_phao", "thanh_tuyet", "nguoi_tuyet", "bang_diem", "bang_ca", "ban_phieu", "ma_xanh", "dong_lua", "dong_qua") and not n.endswith(".3")]
    for a in [VT[n] for n in moi] + list(HOI.values()):
        if x + a.shape[1] > 895:
            x, y, hh = 5, y + hh + 6, 0
        p.blit(a, x, y)
        x += a.shape[1] + 6
        hh = max(hh, a.shape[0])
    from PIL import Image

    im = Image.fromarray(p.a if hasattr(p, "a") else np.asarray(p.im))
    im = im.crop((0, 0, 900, y + hh + 6))
    im.resize((im.width * 2, im.height * 2), Image.NEAREST).save("/tmp/hoi.png")
    print(im.size)
