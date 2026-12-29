"""The old stone in its nine pieces (data/bia.txt): on the map in its wooden frame, piece by piece, then upright on a base of
bricks; and the young one before the village hall. mat(i, k): one piece as large as wanted, for the stills of canh_nam.py."""

from cay_dep import *

W0, H0 = 36, 45  # the whole stone on the map
TAM = ((10, 8, 1.35), (30, 5, 0.92), (30, 17, 0.86), (5, 24, 0.95), (18, 26, 0.95), (31, 28, 0.86), (6, 39, 0.98), (18, 40, 0.92), (31, 40, 0.95))
CHU = [[q.strip() for q in s.split("|")][1:] for s in open("../data/bia.txt", encoding="utf8") if s[0] in "123456789"]
DA = ("#e4e0e8", "#bcb8c8", "#9c98ac", "#787490", "#403c58")
BIA = {}


def manh(k=1):
    """Which piece every pixel belongs to, 1 to 9, 0 outside; k times as large. The edges are the same at every size."""
    h, w = int(H0 * k), int(W0 * k)
    yy, xx = np.mgrid[0:h, 0:w] / k + 0.5 / k
    lech = [cv2.resize(noise(24, 20, 4, 40 + i, 2).astype(np.float32), (w, h), interpolation=cv2.INTER_CUBIC) * 5 - 2.5 for i in range(2)]
    d = np.stack([np.hypot((xx + lech[0] - x) * 0.92, yy + lech[1] - y) / s for x, y, s in TAM])
    m = d.argmin(0) + 1
    vom = 9 - np.sqrt(np.clip(18**2 - (xx - 18) ** 2, 0, None)) * 0.5
    side = np.clip((H0 - yy) * 0.035, 0, 1.4)
    m[(yy < vom) | (xx < side) | (xx > W0 - side)] = 0
    return m


def khac(i, k, back=False):
    """One piece alone, k times life-size, as RGBA, with its words cut into it; and where the words stand."""
    m = manh(k) == i
    ys, xs = np.where(m)
    m = np.pad(m[ys.min() : ys.max() + 1, xs.min() : xs.max() + 1], 3)
    if back:
        m = m[:, ::-1]
    h, w = m.shape
    o = np.zeros((h, w, 4), np.uint8)
    n = noise(h, w, 9, 60 + i, 3) + (np.tile(BAYER, (h // 4 + 1, w // 4 + 1))[:h, :w] - 0.5) * 0.22
    o[m] = (*C(DA[2]), 255)
    o[m & (n > 0.56)] = (*C(tone_k(DA[2], 0.14)), 255)
    o[m & (n < 0.36)] = (*C(tone_k(DA[2], -0.05)), 255)
    e = max(1, k // 4)
    for q in range(e):
        o[m & ~sh(m, 1 + q, 1 + q)] = (*C(DA[0]), 255)
        o[m & ~sh(m, -1 - q, -1 - q)] = (*C(DA[3]), 255)
    o[m & nb(~m)] = (*C(DA[4]), 255)
    return o, m


def be_mat(m, yy, xx):
    """The face of the stone on the map: grain, moss below, and scratches where the words are."""
    o = np.zeros(m.shape + (4,), np.uint8)
    n = noise(*m.shape, 5, 9, 2)
    o[m] = (*C(DA[2]), 255)
    o[m & (n > 0.55)] = (*C(DA[1]), 255)
    o[m & (yy > H0 - 7) & (n > 0.5)] = (*C("#7c9c6c"), 255)
    chu = (yy % 4 == 2) & (yy > 7) & (yy < H0 - 3) & ((xx * 7 + yy * 5) % 11 > 2) & (xx > 3) & (xx < W0 - 4)
    o[m & chu] = (*C(DA[3]), 255)
    return o


def ve():
    m = manh()
    h, w = m.shape
    yy, xx = np.mgrid[0:h, 0:w]
    ca = m > 0
    face = be_mat(ca, yy, xx)
    KW, KH, dx, dy = 50, 64, 7, 10
    for i in range(1, 10):
        q = m == i
        o = face.copy()
        o[~q] = 0
        o[q & ~sh(q, 1, 1)] = (*C(DA[0]), 255)
        o[q & ~sh(q, -1, 0)] = (*C(DA[3]), 255)
        o[q & ~sh(q, 0, -1)] = (*C(DA[3]), 255)
        o[q & nb(~ca)] = (*C(DA[4]), 255)
        for v in range(2):
            c = np.zeros((KH, KW, 4), np.uint8)
            c[dy : dy + h, dx : dx + w] = o
            if v:  # snow on its shoulders
                for x in range(w):
                    l = np.where(ca[:, x])[0]
                    if len(l) and q[l[0], x]:
                        c[dy + l[0] : dy + l[0] + 2, dx + x] = (*C("#ffffff"), 255)
            BIA[f"v/bia_m{i}" + (".3" if v else "")] = c
    for v in range(4):  # the frame: two posts, a beam, boards behind on which he has chalked the whole of it
        b = Nha(KW, KH, v)
        b.B(5, 10, 40, 48, "#c08858", "#4c2c28")
        for y in range(19, 57, 9):
            b.R(6, y, 38, 1, "#8c5838")
        b.R(6, 11, 38, 1, "#e0b080")
        phan = np.zeros((KH, KW), bool)
        phan[dy : dy + h, dx : dx + w] = (ca & nb(~ca)) | (ca & ((m != sh(m, 1, 0)) | (m != sh(m, 0, 1))) & ((xx + yy) % 3 < 2))
        b.a[phan] = (*C("#f0dcc0"), 255)
        for x in (1, 44):
            b.B(x, 3, 5, 60, "#a86848", "#4c2c28")
            b.R(x + 1, 4, 1, 58, "#d89468")
        b.B(0, 4, 50, 5, "#a86848", "#4c2c28")
        b.R(1, 5, 48, 1, "#d89468")
        for x in (3, 45):
            b.R(x, 3, 2, 7, "#f0dca0")
            b.R(x, 5, 2, 1, "#b89058")
        if v == 3:
            b.R(0, 2, 50, 3, "#ffffff")
        BIA[f"v/bia_khung.{v}"] = b.a
        b = Nha(KW, KH, v)  # and when it stands: a base of bricks, flowers before it
        b.B(2, 53, 46, 10, "#d88868", "#4c2c28")
        b.R(3, 54, 44, 2, "#f4b494")
        for x in range(3, 47, 8):
            b.R(x, 56, 1, 3, "#8c4838"), b.R(x + 4, 60, 1, 2, "#8c4838")
        b.R(3, 59, 44, 1, "#8c4838")
        for i, x in enumerate((1, 6, 40, 45)):
            if v < 3:
                b.R(x, 57, 5, 5, "#3c8c40"), b.R(x + 1, 56, 3, 2, "#64b44c")
                b.R(x + 1 + i % 2, 56, 2, 2, ("#ff7ca4", "#ffd24d", "#ffffff", "#ff8c5c")[i]), b.R(x + 3, 59, 1, 1, "#ffd24d")
        if v == 3:
            b.R(2, 52, 46, 2, "#ffffff")
        BIA[f"v/bia_de.{v}"] = b.a
        for co in (True, False):  # the stone before the village hall, and what is left of it: a base with a flowerpot
            b = Nha(30, 32, v)
            if co:
                q = m == 1
                l = face.copy()
                l[~q] = 0
                l[q] = (*C(DA[1]), 255)
                l[q & ~sh(q, 1, 1)] = (*C("#f4f0f8"), 255)
                l[q & (~sh(q, -1, 0) | ~sh(q, 0, -1))] = (*C(DA[3]), 255)
                l[q & nb(~q)] = (*C(DA[4]), 255)
                ys, xs = np.where(q)
                l = l[ys.min() : ys.max() + 1, xs.min() : xs.max() + 1]
                hh, ww = l.shape[:2]
                x0, y0 = 15 - ww // 2, 28 - hh
                s = b.a[y0 : y0 + hh, x0 : x0 + ww]
                s[l[..., 3] > 0] = l[l[..., 3] > 0]
                for t, chu in ((4, ("X.X.XXX.XXX", "XXX.XX..X.X", "X.X.X...X.X", "X.X.XXX.XXX")), (10, ("X...X..X..X.X", "XX.XX.X.X.X.X", "X.X.X.XXX..X.", "X...X.X.X..X."))):  # two words, as straight as can be
                    for j, r in enumerate(chu):
                        for i, ch in enumerate(r):
                            if ch == "X":
                                b.a[y0 + t + j, x0 + 6 - (len(r) - 11) // 2 + i] = (*C("#c8504a"), 255)
                b.B(3, 24, 24, 7, "#c0b4b0", "#5c5064")
                b.R(4, 25, 22, 1, "#ece4de")
            else:
                b.B(3, 24, 24, 7, "#c0b4b0", "#5c5064")
                b.R(4, 25, 22, 1, "#ece4de")
                b.B(10, 16, 10, 9, "#d88868", "#4c2c28")
                b.R(11, 17, 8, 1, "#f4b494")
                b.R(8, 9, 14, 8, "#3c8c40"), b.R(10, 7, 9, 5, "#64b44c")
                for x, y, c in ((9, 10, "#ff7ca4"), (13, 7, "#ffffff"), (17, 9, "#ffd24d"), (12, 12, "#ff7ca4"), (19, 12, "#ffffff")):
                    b.R(x, y, 2, 2, c)
            if v == 3:
                b.R(3, 23, 24, 2, "#ffffff")
            BIA[f"v/bia_lang{'' if co else '_trong'}.{v}"] = b.a


ve()

if __name__ == "__main__":
    o = np.zeros((70, 420, 3), np.uint8)
    o[:] = C("#6cc048")

    def dan(q, x, y):
        a = q[..., 3] > 0
        o[y : y + q.shape[0], x : x + q.shape[1]][a] = q[a][:, :3]

    for j, co in enumerate(((), (6,), (6, 2, 4), (6, 2, 4, 7, 8), (2, 3, 4, 5, 6, 7, 8), (1, 2, 3, 4, 5, 6, 7, 8))):
        dan(BIA["v/bia_khung.0" if j < 5 else "v/bia_de.0"], j * 56, 3)
        for i in co:
            dan(BIA[f"v/bia_m{i}"], j * 56, 3)
    dan(BIA["v/bia_lang.0"], 344, 30), dan(BIA["v/bia_lang_trong.0"], 380, 30)
    cv2.imwrite("/tmp/bia.png", cv2.resize(o, None, fx=4, fy=4, interpolation=cv2.INTER_NEAREST)[..., ::-1])
