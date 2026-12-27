"""The player's own house as it grows: nha_cap(level, roof), level 0 (grandfather's house) to 3, the door always 62 pixels from the left."""

import json
from lang_nha import *

ROOFS = [m["ma"] for m in json.load(open("../data/mau_nha.json"))["mai"]]


def ngoi(roof):
    """The colours of a tiled roof, with the odd tints grandfather's house has."""
    hi, ba, sh_, dp = ROOF[roof]
    return [hi, ba, sh_, dp, hi, mix(hi, ba, 0.6), mix(ba, sh_, 0.4), mix(ba, sh_, 0.6)]


DO = list(ROOF["do"]) + ["#ffb48c", "#f88a62", "#e05c48", "#d8574a"]


def so_mau(a):
    return (a[..., 0].astype(np.int32) << 16) | (a[..., 1].astype(np.int32) << 8) | a[..., 2]


def doi_mai(a, roof):
    """Other tiles on a roof painted in "do"."""
    if roof == "do":
        return a
    k, o = so_mau(a), a.copy()
    for u, v in zip(DO, ngoi(roof)):
        o[(k == int(u[1:], 16)) & (a[..., 3] > 0), :3] = C(v)
    return o


def tuyet(a, roof):
    """Snow on the tiles: every run of roof down a column keeps its eaves bare."""
    pal = [int(C(c)[0]) << 16 | int(C(c)[1]) << 8 | int(C(c)[2]) for c in (DO if roof == "do" else ngoi(roof))]
    k, o = so_mau(a), a.copy()
    m = np.isin(k, pal) & (a[..., 3] > 0)
    h, w = m.shape
    for x in range(w):
        ys = np.nonzero(m[:, x])[0]
        if not len(ys):
            continue
        for run in np.split(ys, np.nonzero(np.diff(ys) > 6)[0] + 1):  # tiles are parted by thin lines only
            y0, y1 = run[0], run[-1] + 1
            end = y1 - 5 - 2.2 * np.sin(x * 0.35) - 1.6 * np.sin(x * 0.11 + 1) if y1 - y0 > 9 else y1 - 1
            for y in run:
                if y < end:
                    o[y, x, :3] = C("#b4c8e8" if y + 1 >= end else "#d4e0f4" if (y - y0) % 5 == 4 and (x + y) % 3 == 0 else "#f4f8ff")
    return o


def bep_sau(b, x, y, w=50):
    """The kitchen wing: low roof, chimney, a wide window over the stove. y = its ground line."""
    b.B(x + w - 19, y - 66, 11, 26, "#c06a50")
    [b.R(x + w - 18, j, 9, 1, "#8f4a40") for j in range(y - 62, y - 40, 4)]
    b.B(x + w - 20, y - 68, 13, 5, "#8a7a88", "#4e4058")
    tuong(b, "vang", x, y - 36, w - 5, 34)
    b.B(x + w - 10, y - 36, 5, 34, "#c98348")
    b.R(x + w - 9, y - 35, 1, 32, "#eeb478")
    so(b, "song", x + 14, y - 27, 19, 12)
    b.B(x + 11, y - 15, 25, 3, "#c98348", "#6b3a2c")
    b.B(x - 2, y - 4, w, 5, "#ddd3cf", "#6d5c6a")
    mai_ngoi(b, "do", x - 10, x + w, y - 52, y - 32)


def lau(b, x, w, y, wins, lan=True):
    """An upper storey: windows, a railing and its own roof. y = where the roof below begins."""
    tuong(b, "vang", x, y - 30, w, 34, False)
    for i in (x, x + w - 5):
        b.B(i, y - 30, 5, 34, "#c98348")
        b.R(i + 1, y - 29, 1, 32, "#eeb478")
    for i in wins:
        so(b, "chop", x + int(w * i) - 7, y - 23, 15, 13)
    if lan:
        b.B(x - 5, y - 1, w + 10, 4, "#c98348")
        [b.B(i, y - 9, 3, 9, "#f0dcb0", "#8a5236") for i in range(x - 3, x + w + 2, 7)]
        b.B(x - 5, y - 11, w + 10, 3, "#e0a868", "#6b3a2c")
    mai_ngoi(b, "do", x - 9, x + w + 9, y - 53, y - 27)


def nha_cap(level):
    if level == 0:
        return nha()
    main = nha()
    h, top = [0, 84, 128, 128][level], [0, 4, 48, 48][level]
    b = Be(152, h)
    bep_sau(b, 104, h - 7, 48)
    if level == 1:
        b.dan(main, 0, top)
    elif level == 2:
        lau(b, 22, 80, top + 14, (0.22, 0.5, 0.78))
        b.dan(main, 0, top)
    else:
        lau(b, 14, 96, top + 14, (0.17, 0.39, 0.61, 0.83))
        b.dan(main, 0, top)
        den_long(b, 36, top + 41)
        den_long(b, 81, top + 41)
        b.dan(S["chau"], 128, h - 17)
    return b.a


if __name__ == "__main__":
    s = [nha_cap(i) for i in range(4)] + [doi_mai(nha_cap(3), r) for r in ROOFS[1:]]
    s += [tuyet(doi_mai(nha_cap(i), r), r) for i, r in ((0, "do"), (3, "xanh"), (2, "nau"))]
    W = 4 * 160
    B_ = np.zeros((3 * 136, W, 3), np.uint8)
    B_[:] = C("#8fd860")
    for i, q in enumerate(s):
        x, y = i % 4 * 160 + 4, i // 4 * 136 + 132 - q.shape[0]
        z = q[..., 3] > 0
        B_[y : y + q.shape[0], x : x + q.shape[1]][z] = q[z][:, :3]
    cv2.imwrite("/tmp/nha_minh.png", cv2.resize(B_, None, fx=3, fy=3, interpolation=cv2.INTER_NEAREST)[..., ::-1])
