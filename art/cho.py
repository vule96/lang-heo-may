"""The market beyond the road: thatched stands, the gate with its board, the ground they stand on; the mats of those who come
before there is room, and the small things one can only buy there. VT gets what stands in the village, VAT the icons."""

import cv2
from hoi import *
from roi import da_giac, net, be, mat

RA = ("#ffe494", "#e8bc5c", "#c89440", "#94682c")  # thatch: light to dark
VAI = dict(rau="#58ac64", an="#f08a3c", ca="#4f8ed0", vat="#f0c040", hoa="#f07aa8", rung="#4a7a4c", quy="#8f68b8", minh="#e0463c")


def mai_ra(b, x0, x1, y0, y1, seed=1):
    """A straw roof: strands hang in three layers, each with a ragged edge."""
    yy, xx = luoi(b)
    r = rng(seed)
    cx, hw1 = (x0 + x1) / 2, (x1 - x0) / 2
    t = np.clip((yy - y0) / (y1 - y0), 0, 1)
    rag = np.repeat(r.integers(0, 4, b.w // 2 + 1), 2)[: b.w]
    m = (np.abs(xx - cx + 0.5) <= hw1 - 9 * (1 - t)) & (yy >= y0) & (yy < y1 + rag[xx])
    b.put(nb(m) & ~m, TOI)
    b.put(m, RA[1])
    strand = r.random((3, b.w))
    n = (y1 - y0) / 3
    for k in range(3):
        q = m & (yy >= y0 + k * n) & ((yy < y0 + (k + 1) * n) | (k == 2))
        b.put(q & (strand[k][xx] < 0.26), RA[0])
        b.put(q & (strand[k][xx] > 0.78), RA[2])
        if k < 2:  # where the next layer comes out from under this one
            e = q & (yy >= y0 + (k + 1) * n - 1 - (rag[xx] > 1))
            b.put(e, RA[3])
    b.put(m & ~np.roll(m, -1, 0), RA[3])
    b.R(int(x0) + 8, y0 - 2, int(x1 - x0) - 16, 3, TOI)  # a bamboo pole holds the ridge
    b.R(int(x0) + 9, y0 - 1, int(x1 - x0) - 18, 1, "#b8d868")
    for x in range(int(x0) + 14, int(x1) - 10, 12):
        b.R(x, y0 - 2, 2, 4, "#6a9a48")


def leu(vai=None, w=66, h=72):
    """A stand with a straw roof; the cloth tells what is sold, a bare one is empty."""
    b = Be(w, h)
    for x in (5, w - 10):
        b.B(x, 18, 5, h - 19, "#c98348", TOI)
        b.R(x + 1, 19, 1, h - 21, "#e8a868")
    b.B(3, h - 25, w - 6, 19, "#d9985e", TOI)
    b.R(4, h - 24, w - 8, 8, "#f0c890")
    b.R(4, h - 24, w - 8, 1, "#ffe4b8")
    b.R(4, h - 16, w - 8, 1, "#985532")
    for x in (w // 3, 2 * w // 3):
        b.R(x, h - 15, 1, 8, "#b87846")
    if vai:  # a cloth over the front, its hem in points
        c = VAI[vai]
        b.R(8, h - 18, w - 16, 9, c)
        b.R(8, h - 18, w - 16, 1, tone_k(c, 0.45))
        b.R(8, h - 12, w - 16, 1, "#ffe9a8")
        for x in range(8, w - 8, 5):
            b.R(x + 1, h - 9, 3, 1, c)
            b.R(x + 2, h - 8, 1, 1, dk(c))
    mai_ra(b, 1, w - 1, 4, 24, 5)
    return b.a


def cong(w=112, h=92):
    """The gate: two trunks, a straw roof and the board the name is painted on (the game writes it)."""
    b = Be(w, h)
    for x in (9, w - 17):
        b.B(x, 24, 8, h - 25, "#b87840", TOI)
        b.R(x + 1, 25, 2, h - 27, "#dca068")
        b.R(x + 6, 25, 1, h - 27, "#8a5236")
        for y in (44, 66):
            b.R(x, y, 8, 3, "#ffe494")
            b.R(x, y + 2, 8, 1, "#c89440")
    b.B(3, 27, w - 6, 6, "#c98348", TOI)
    b.R(4, 28, w - 8, 1, "#e8a868")
    b.B(20, 35, w - 40, 19, "#8a3a2c", TOI)
    b.R(21, 36, w - 42, 1, "#ffd24d")
    b.R(21, 52, w - 42, 1, "#ffd24d")
    b.R(21, 36, 1, 17, "#ffd24d")
    b.R(w - 22, 36, 1, 17, "#ffd24d")
    for x in (26, w - 27):
        b.R(x, 33, 1, 2, TOI)
    mai_ra(b, 0, w, 4, 25, 9)
    return b.a


def chieu(w=60, h=26):
    """A mat for whoever has no stand: two baskets, and room for the goods."""
    b = Be(w, h)
    yy, xx = luoi(b)
    m = (yy >= 8) & (yy < h - 1) & (xx > 2 + (h - yy) // 6) & (xx < w - 3 - (h - yy) // 6)
    b.put(nb(m) & ~m, "#94682c")
    b.put(m, "#ecd08c")
    b.put(m & ((xx + yy) % 4 == 0), "#d8b468")
    b.put(m & ((yy == 10) | (yy == h - 4)), "#d8504c")
    b.put(m & ((yy == 12) | (yy == h - 6)), "#58a064")
    return b.a


def thung_ganh(w=20, h=18):
    """One of the two baskets of a shoulder pole."""
    b = Be(w, h)
    bau(b, w // 2, 11, 8, 6, "#d8a860", TOI)
    for x in range(3, w - 3, 3):
        b.R(x, 7, 1, 9, "#b07c3c")
    b.B(2, 5, w - 4, 4, "#f0cc88", TOI)
    return b.a


def bai():
    """The ground over the road as it looks once it has been cleared, for each season: only what differs from the old picture."""
    import ban_do
    from ve_dat import khac_mua

    a, b = ban_do.B["lang_giua"](), ban_do.B["lang_giua"]()
    b.duong([ban_do.BAI_CHO, (61.6, 32, 5, 3), (0, 30, 96, 2.8), (10, 45.6, 78, 2.4), (47.4, 31, 2.8, 36), (81, 43, 2.2, 3.4), (74, 46, 2.2, 6), (63, 46, 2.2, 7), (37, 17, 24, 15), (65, 27.4, 2.2, 3.4), (83.4, 16, 2.2, 15)])  # with the roads it touches: no hedge of grass between them
    x0, y0, w, h = [int(v * 16) for v in ban_do.BAI_CHO]
    x0, y0, x1, y1 = x0 - 8, y0 - 16, x0 + w + 8, y0 + h + 8
    o = []
    for m in range(4):
        p, q = khac_mua(a.p.a, m)[y0:y1, x0:x1], khac_mua(b.p.a, m)[y0:y1, x0:x1]
        z = np.zeros((y1 - y0, x1 - x0, 4), np.uint8)
        d = (p[..., :3] != q[..., :3]).any(-1)
        z[d, :3], z[d, 3] = q[d][:, :3], 255
        o.append(z)
    return (x0, y0), o


# ---------------------------------------------------------------- what one buys here: 16 x 16


K_ = "#5a2c28"


def o16(f):
    b = Be(16, 16)
    f(b)
    return b.a


@o16
def to_he(b):  # a rooster of coloured dough on a stick
    b.R(7, 11, 1, 5, "#b07c3c")
    b.R(8, 11, 1, 5, "#7a4a2c")
    bau(b, 8, 8, 4, 3, "#e8483c", K_)
    b.R(3, 4, 2, 5, "#58b064")
    b.R(2, 5, 1, 3, K_)
    b.R(4, 6, 2, 4, "#ffd24d")
    b.R(10, 2, 3, 5, "#ffd24d")
    b.R(9, 3, 1, 4, K_)
    b.R(13, 3, 1, 3, K_)
    b.R(10, 1, 3, 1, "#e8483c")
    b.R(11, 4, 1, 1, "#40283c")
    b.R(13, 4, 2, 1, "#f08a3c")


@o16
def chong_chong(b):
    b.R(7, 8, 1, 8, "#c89440")
    b.R(8, 8, 1, 8, "#7a4a2c")
    for p, c in (([(8, 7), (3, 2), (8, 1)], "#e8483c"), ([(8, 7), (13, 2), (14, 7)], "#ffd24d"), ([(8, 7), (13, 12), (8, 12)], "#4f8ed0"), ([(8, 7), (2, 12), (2, 7)], "#58b064")):
        da_giac(b, p, c, K_)
    b.R(7, 6, 2, 2, "#fff8e8")


@o16
def trong_boi(b):  # a drum on a stick with two beads
    b.R(7, 11, 1, 5, "#c89440")
    b.R(8, 11, 1, 5, "#7a4a2c")
    bau(b, 8, 7, 5, 5, "#e8483c", K_)
    bau(b, 8, 7, 3, 3, "#fff2d0", "#ffd24d")
    b.R(7, 6, 2, 2, "#e8483c")
    b.R(1, 6, 2, 1, "#7a4a2c")
    b.R(13, 6, 2, 1, "#7a4a2c")
    b.R(0, 7, 2, 2, "#ffd24d")
    b.R(14, 7, 2, 2, "#ffd24d")


@o16
def dieu_giay(b):
    da_giac(b, [(9, 1), (14, 6), (8, 11), (4, 5)], "#4f8ed0", K_)
    net(b, [(9, 1), (8, 11)], "#fff8e8")
    net(b, [(4, 5), (14, 6)], "#fff8e8")
    net(b, [(8, 11), (6, 12), (7, 14), (4, 15)], "#e8483c")
    b.R(5, 12, 2, 1, "#ffd24d")
    b.R(6, 14, 2, 1, "#ffd24d")


@o16
def mach_nha(b):  # malt sugar wound round a stick
    b.R(7, 9, 1, 7, "#e8bc78")
    b.R(8, 9, 1, 7, "#a87840")
    bau(b, 8, 6, 5, 5, "#e89a30", "#7a3c18")
    b.R(5, 3, 4, 2, "#ffd890")
    b.R(4, 7, 7, 1, "#c0702a")
    b.R(6, 9, 5, 1, "#c0702a")
    b.R(5, 5, 6, 1, "#f8bc58")


@o16
def khan_len(b):  # a scarf of seven leftover wools
    c = ("#e8483c", "#ffd24d", "#58b064", "#4f8ed0", "#f07aa8", "#8f68b8", "#f08a3c")
    b.B(1, 3, 14, 6, "#fff2d0", K_)
    for i in range(6):
        b.R(2 + i * 2, 4, 2, 4, c[i])
        b.R(2 + i * 2, 4, 1, 1, tone_k(c[i], 0.4))
    b.B(8, 8, 6, 7, "#fff2d0", K_)
    for j in range(5):
        b.R(9, 9 + j, 4, 1, c[(j + 3) % 7])
    for x in (9, 11, 13):
        b.R(x, 15, 1, 1, K_)


@o16
def ga_gom_con(b):  # a small clay hen, a little askew
    bau(b, 8, 10, 6, 4, "#d8845c", K_)
    b.R(2, 5, 3, 4, "#d8845c")
    b.R(1, 6, 1, 3, K_)
    b.R(10, 3, 4, 6, "#d8845c")
    b.R(9, 4, 1, 4, K_)
    b.R(14, 4, 1, 4, K_)
    b.R(10, 2, 4, 1, K_)
    b.R(11, 1, 2, 2, "#e8483c")
    b.R(12, 5, 1, 1, "#40283c")
    b.R(15, 6, 1, 1, "#f08a3c")
    b.R(5, 9, 5, 1, "#4a90a0")
    b.R(6, 11, 4, 1, "#4a90a0")
    b.R(5, 14, 6, 1, K_)


@o16
def khuy_ao(b):  # a button with four holes
    yy, xx = luoi(b)
    d = (xx - 7.5) ** 2 + (yy - 7.5) ** 2
    b.put(d < 49, K_)
    b.put(d < 38, "#d8985a")
    b.put((d < 38) & (xx + yy < 11), "#f4c88c")
    b.put((d < 38) & (xx + yy > 20), "#a86c38")
    b.put((d < 20) & (d > 13), "#a86c38")
    for x, y in ((5, 5), (9, 5), (5, 9), (9, 9)):
        b.R(x, y, 2, 2, K_)
    net(b, [(6, 6), (9, 9)], "#fff2d0")
    net(b, [(9, 6), (6, 9)], "#fff2d0")


@o16
def xu_am(b):  # an old coin with a square hole, warm at the rim
    yy, xx = luoi(b)
    d = (xx - 7.5) ** 2 + (yy - 7.5) ** 2
    b.put(d < 52, "#ffe9a8")
    b.put(d < 42, K_)
    b.put(d < 33, "#d8a040")
    b.put((d < 33) & (xx + yy < 11), "#f8d880")
    b.put((d < 33) & (d > 24), "#b07c2c")
    b.R(6, 6, 4, 4, K_)
    b.R(7, 7, 2, 2, "#fff2d0")
    for x, y in ((7, 3), (7, 11), (3, 7), (11, 7)):
        b.R(x, y, 2, 2, "#8a5a20")


for n in VAI:
    VT["leu_" + n] = leu(n)
VT["leu_trong"] = leu()
VT["cong_cho"] = cong()
for n in [q for q in VT if q.startswith("leu_")] + ["cong_cho"]:
    VT[n + ".3"] = tuyet_mai(VT[n], 3, 24)
VT["chieu_ban"] = chieu()
VT["thung_ganh"] = thung_ganh()
GOC, _b = bai()
for m, a in enumerate(_b):
    VT["san_cho" + (f".{m}" if m else "")] = a
for n in ("to_he", "chong_chong", "trong_boi", "dieu_giay", "mach_nha", "khan_len", "ga_gom_con", "khuy_ao", "xu_am"):
    VAT[n] = globals()[n]

if __name__ == "__main__":
    from PIL import Image

    print("san_cho", GOC, _b[0].shape)
    o = Be(900, 420)
    o.R(0, 0, 900, 420, "#f4cca0")
    x = 4
    for n in ("leu_trong", "leu_rau", "leu_an", "leu_ca", "leu_quy", "leu_minh", "cong_cho", "chieu_ban", "thung_ganh"):
        q = VT[n]
        o.dan(q, x, 100 - q.shape[0])
        x += q.shape[1] + 6
    o.dan(_b[0], 4, 110)
    o.dan(_b[3], 400, 110)
    for i, n in enumerate(("to_he", "chong_chong", "trong_boi", "dieu_giay", "mach_nha", "khan_len", "ga_gom_con", "khuy_ao")):
        q = np.kron(VAT[n], np.ones((4, 4, 1), np.uint8))
        o.dan(q, 4 + i * 72, 340)
    Image.fromarray(o.a).resize((1800, 840), 0).save("/tmp/x/cho.png")
