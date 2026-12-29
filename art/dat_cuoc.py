"""Tilled soil: furrows that run on from tile to tile, rounded where the bed ends. c/dat<v>.<m>, c/datuot<v>.<m>: v = which of
three, m = the neighbours that are tilled as well (1 above, 2 right, 4 below, 8 left)."""

import cv2
import numpy as np

from ve_dat import *

DRY = ("#ecb87c", "#dca268", "#d0925a", "#ca8a54", "#c4824e", "#b87646", "#a0643a", "#b06f40")
WET = ("#a47250", "#905f42", "#82533a", "#7a4c36", "#724631", "#673d2c", "#543024", "#603729")


def o_(m, v, uot):
    k = np.zeros((48, 48), np.uint8)
    n, e, s, w = (m & 1) > 0, (m & 2) > 0, (m & 4) > 0, (m & 8) > 0
    for y, x, on in ((1, 1, True), (0, 1, n), (1, 2, e), (2, 1, s), (1, 0, w), (0, 0, n and w), (0, 2, n and e), (2, 0, s and w), (2, 2, s and e)):
        if on:
            k[y * 16 : y * 16 + 16, x * 16 : x * 16 + 16] = 1
    k = cv2.erode(k, np.ones((3, 3), np.uint8), borderValue=1)
    for x in range(48):  # the edge is not cut with a knife
        if x % 16 in (3, 4, 11):
            c = np.nonzero(k[:, x])[0]
            for y in c:
                if y > 0 and not k[y - 1, x] and x % 16 != 4:
                    k[y, x] = 2
                if y < 47 and not k[y + 1, x] and x % 16 != 3:
                    k[y, x] = 2
    k = (k == 1).astype(np.uint8)
    k = cv2.morphologyEx(k, cv2.MORPH_OPEN, cv2.getStructuringElement(cv2.MORPH_ELLIPSE, (7, 7)), borderValue=1) & 1
    M = k > 0
    yy, xx = np.mgrid[0:48, 0:48]
    wob = ((xx % 16 > 4) & (xx % 16 < 11)).astype(int)
    r = (yy + wob) % 8
    a = np.zeros((48, 48, 4), np.uint8)
    col = WET if uot else DRY
    for i, c in enumerate(col):
        a[M & (r == i)] = (*C(c), 255)
    g = rng(40 + v * 7)
    for _ in range(9):  # clods
        x, y, c = int(g.integers(17, 30)), int(g.integers(17, 30)), col[int(g.integers(0, 8))]
        if M[y, x] and M[y, x + 1]:
            a[y, x : x + 2] = (*C(c), 255)
    up, dn = M & ~sh(M, 0, 1), M & ~sh(M, 0, -1)
    lf, rt = M & ~sh(M, 1, 0), M & ~sh(M, -1, 0)
    a[up] = (*C(col[1]), 255)
    a[lf | rt] = (*C(col[5]), 255)
    a[dn] = (*C(col[6]), 255)
    b = sh(M, 0, 1) & ~M
    a[b] = (*C("#3c2418"), 90)
    return a[16:32, 16:32]


DAT = {f"c/{'datuot' if u else 'dat'}{v}.{m}": o_(m, v, u) for u in (0, 1) for v in range(3) for m in range(16)}
if __name__ == "__main__":
    from PIL import Image

    o = np.zeros((10 * 16, 24 * 16, 3), np.uint8)
    o[:] = C("#f0c880")
    B = ["111100001111111", "111100001111111", "111101001111111", "100000001110111", "111011100111000", "111010100000011"]
    for y, l in enumerate(B):
        for x, c in enumerate(l):
            if c == "1":
                f = lambda X, Y: 0 <= Y < len(B) and 0 <= X < len(l) and B[Y][X] == "1"
                m = f(x, y - 1) + 2 * f(x + 1, y) + 4 * f(x, y + 1) + 8 * f(x - 1, y)
                q = DAT[f"c/{'datuot' if x > 7 else 'dat'}{(x * 5 + y * 3) % 3}.{int(m)}"]
                t = o[16 + y * 16 : 32 + y * 16, 16 + x * 16 : 32 + x * 16]
                al = q[..., 3:] / 255
                t[:] = t * (1 - al) + q[..., :3] * al
    Image.fromarray(o).resize((o.shape[1] * 3, o.shape[0] * 3), 0).save("/tmp/dat_cuoc.png")
