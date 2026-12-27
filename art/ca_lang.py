"""The whole village on one sheet: portrait, walking sprite, name and job."""

import json
import sys
from chan_dung import *
import nguoi
import pixfont as pf


def spec(p):
    h = dict(p["hinh"])
    h.setdefault("sex", p["gioi"])
    h.setdefault("age", "tre" if p["tuoi"] < 14 else "gia" if p["tuoi"] >= 60 else "lon")
    if isinstance(h.get("look"), list):
        h["look"] = tuple(h["look"])
    if "hat_args" in h:
        h["hat_args"] = tuple(h["hat_args"])
    if isinstance(h.get("quai"), list):
        h["quai"] = tuple(h["quai"])
    if h.get("toc") == "gay":
        h["toc"] = "bui_thap"
    return h


if __name__ == "__main__":
    L = json.load(open("../data/dan_lang.json"))
    n = 8
    cw, ch = 238, 214
    R = (len(L) + n - 1) // n
    a = np.zeros((R * ch + 4, n * cw + 4, 3), np.uint8)
    a[:] = C("#fff8e2")
    BG = ["#cdeeb0", "#c8ecfc", "#ffe0ea", "#fff0b8", "#e4dcf8", "#ffe0c0"]

    def txt(t, x, y, col):
        m = pf.bitmap(t)
        h_, w_ = m.shape
        q = a[y - 6 : y - 6 + h_, x : x + w_]
        q[m[: q.shape[0], : q.shape[1]]] = C(col)

    for i, p in enumerate(L):
        x, y = 4 + (i % n) * cw, 4 + (i // n) * ch
        a[y : y + 184, x : x + cw - 4] = C(BG[sum(map(ord, p["nha"] or "khach")) % len(BG)])
        s = spec(p)
        q = bust(s)
        z = q[..., 3] > 0
        a[y : y + 184, x + 2 : x + 2 + 168][z] = q[z][:, :3]
        f = np.repeat(np.repeat(nguoi.frame(s, "xuong", 0), 2, 0), 2, 1)
        z = f[..., 3] > 0
        a[y + 182 - 84 : y + 182, x + cw - 66 : x + cw - 6][z] = f[z][:, :3]
        txt(p["ten"] + ", " + str(p["tuoi"]), x + 2, y + 190, "#40283c")
        txt(p["nghe"] if pf.width(p["nghe"]) < cw - 6 else p["nghe"].split(",")[0], x + 2, y + 203, "#93705e")
    cv2.imwrite(sys.argv[1] if len(sys.argv) > 1 else "/tmp/ca_lang.png", a[..., ::-1])
