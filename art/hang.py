"""The two caverns one enters from the mountain, each painted whole: walls of boulders, water, timber, daylight at the mouth.
phong.py takes them in with the other rooms."""

import ham
from ham import *
from noi_that import ND

T = 16


def cong_ham(k, bang=False):
    """The way down: a tunnel in a frame of heavy timber, steps going into the dark. The foot of the picture is the ground."""
    b = Nha(78, 66)
    c = LOOK[k][0]
    hole = (np.abs(b.xx - 38.5) <= 21) & (b.yy >= 22) & (b.yy < 64) | (np.hypot((b.xx - 38.5) / 21, (b.yy - 26) / 14) <= 1)
    b.put(nb(nb(hole)), c[5])
    b.put(hole, "#0a070e")
    for i in range(5):  # steps, each deeper one darker
        y = 60 - i * 6
        t = 0.62 - i * 0.13
        z = hole & (b.yy >= y - 2) & (b.yy < y + 4) & (np.abs(b.xx - 38.5) <= 20 - i * 2.4)
        b.put(z, tron("#0a070e", c[3], max(0.05, t)))
        b.put(z & (b.yy < y), tron("#0a070e", c[1], max(0.05, t)))
    for x in (8, 60):  # posts
        b.B(x, 14, 11, 51, GO[1])
        b.R(x + 1, 15, 3, 49, GO[0]), b.R(x + 8, 15, 2, 49, GO[2])
        for y in (24, 37, 52):
            b.R(x + 3, y, 5, 1, GO[2]), b.R(x + 4, y + 3, 3, 1, GO[3])
        b.R(x - 2, 60, 15, 6, INK1), b.R(x - 1, 61, 13, 4, c[2]), b.R(x - 1, 61, 13, 1, c[1])
    b.B(1, 6, 77, 12, GO[1])
    b.R(2, 7, 75, 3, GO[0]), b.R(2, 14, 75, 3, GO[2])
    for x in (10, 30, 52, 66):
        b.R(x, 11, 9, 1, GO[2])
    for x in (12, 63):
        b.R(x, 9, 3, 3, INK1), b.R(x, 9, 2, 2, "#d8dce8")
    for s_, x in ((1, 19), (-1, 58)):
        for i in range(12):
            b.R(x + s_ * i - 1, 29 - i, 5, 5, INK1)
        for i in range(12):
            b.R(x + s_ * i, 30 - i, 3, 3, GO[1])
    b.B(27, 0, 24, 15, "#f4e2b8", "#5a352c")  # a board: pick and hammer
    for i in range(8):
        b.R(33 + i, 11 - i, 2, 2, "#8a5236"), b.R(43 - i, 11 - i, 2, 2, "#8a5236")
    b.R(30, 3, 7, 2, "#5c6078"), b.R(41, 2, 6, 4, "#5c6078")
    for x in (26, 50):  # lamps on the lintel
        b.R(x + 1, 18, 1, 3, "#c8c4d0")
        b.B(x - 2, 20, 7, 9, "#ffcc48"), b.R(x - 1, 21, 3, 5, "#fff8d0")
    if bang:
        for i, x in enumerate((4, 10, 20, 33, 47, 58, 68)):
            b.dan(HAM[f"bang.nhu{i % 4}"], x, 17)
        b.put((b.yy == 6) & (b.a[..., 3] > 0), "#ffffff"), b.put((b.yy == 7) & (b.a[..., 3] > 0) & (b.xx % 5 > 0), "#ffffff")
    return b.a


def ray_doc():
    b = Nha(20, 16)
    for y in (1, 9):
        b.B(0, y, 20, 6, GO[2]), b.R(1, y + 1, 18, 1, GO[1])
    for x in (3, 14):
        b.R(x, 0, 3, 16, INK1), b.R(x, 0, 1, 16, "#dce0ec"), b.R(x + 1, 0, 1, 16, "#8c90a4")
    return b.a


def hang(id, ten, look, w, h, hinh, tuong=(), nuoc_=None, thac=(), do=(), vat=(), cho=None, den=(), sang="#fff2c0", cx=12, cong=(12, 5.2)):
    """hinh: circles (x, y, r) in tiles that make up the cavern. do: what is painted into it: (sprite, x of its middle, y of its foot).
    vat: furniture one can bump into. den: lights (x, y, how far)."""
    W, H = w * T, h * T
    k, kd = "h_" + look, "hd_" + look
    sd = sum(map(ord, id))
    r = rng(sd)
    p = Pix("#000000", w=W, h=H)
    nen_ = lambda a: np.tile(a[..., :3], (H // a.shape[0] + 1, W // a.shape[1] + 1, 1))[:H, :W]
    p.a[:] = nen_(HAM[f"{look}.tran"])
    m = giot(H, W, [(x * T, y * T, r_ * T) for x, y, r_ in hinh], seed=sd, k=11)
    m[H - 40 :, int((cx - 1.6) * T) : int((cx + 1.6) * T)] = True
    m[: int(4.2 * T)] = False
    m = ran(m, sd, 5, 0.8)
    p.a[m] = nen_(HAM[f"{look}.san"])[m]
    cao, tang_ = 52, 5
    foot = [np.nonzero(m[1:, x] & ~m[:-1, x])[0] + 1 for x in range(W)]
    for x in range(W):
        for b in foot[x][:1]:
            p.a[max(0, b - cao) : b, x] = C(LOOK[look][0][4])
            for q in range(10):
                if b + q < H and m[b + q, x]:
                    p.a[b + q, x] = (p.a[b + q, x] * (0.52 + q * 0.048) + C("#1c1430") * (0.48 - q * 0.048)).astype(np.uint8)
    for j in range(tang_):
        x = -6 - int(r.integers(0, 10))
        while x < W + 8:
            s = int(r.integers(20, 34))
            hh = int(s * (0.60 + 0.16 * r.random()))
            c = min(W - 1, max(0, x + s // 2))
            for b in foot[c][:1]:
                dan(p, tang(s, hh, int(r.integers(1 << 20)), k, 0.3 if look == "dat" and r.random() < 0.3 else 0, 2.9), x + s // 2, b - cao + 15 + int((j + 0.2) * (cao - 12) / (tang_ - 1)) + int(r.integers(-2, 3)))
            x += int(s * 0.74)
    for x in range(W):  # it gets dark up there
        b0 = foot[min((q for q in range(W) if len(foot[q])), key=lambda q: abs(q - x))][0]
        for y in range(0, b0):
            t = min(1, max(0, (y - (b0 - cao - 14)) / 30))
            if not m[y, x]:
                p.a[y, x] = (p.a[y, x] * t + C(LOOK[look][2]) * (1 - t)).astype(np.uint8)
    song = np.zeros((H, W), np.uint8)
    wm = np.zeros((H, W), bool)
    if nuoc_:
        wm = giot(H, W, [(x * T, y * T, r_ * T) for x, y, r_ in nuoc_], seed=sd + 1, k=7) & m & ~nb(nb(~m))
        nuoc(p, wm, sd + 2, 20, False, song)
        if look == "bang":  # frozen over but for a hole
            z = wm & (xa(wm) < 13)
            p.a[z] = C("#c4e6f8")
            yy, xx = np.mgrid[0:H, 0:W]
            p.a[z & ((xx * 2 + yy) % 47 < 2)] = C("#eefaff")
            p.a[z & ~sh(z, 0, 2)] = C("#93bcdc")
            song[z] = 0
        vien(p, wm, sd + 3, k, 11, (9, 15))
    # the other walls: boulders seen from above their backs
    cs, _ = cv2.findContours(m.astype(np.uint8), cv2.RETR_EXTERNAL, cv2.CHAIN_APPROX_NONE)
    out = []
    for c in cs:
        c = c[:, 0, :]
        i = 0
        while i < len(c) - 2:
            x, y = c[i]
            s = int(r.integers(13, 23))
            top = len(foot[x]) and y < foot[x][0] + 3
            if not top and y < H - 3:
                dx = -1 if x > 2 and not m[y, max(0, x - 3)] else 1 if x < W - 3 and not m[y, min(W - 1, x + 3)] else 0
                dy = 1 if y < H - 4 and not m[min(H - 1, y + 3), x] else 0
                out.append((y + dy * 6, x + dx * 5, s, int(r.integers(1 << 20))))
            i += int(s * 0.7)
    for y, x, s, q in sorted(out):
        dan(p, tang(s, int(s * 0.74), q, kd if q % 3 else k, 0, 2.8), x, y + int(s * 0.5))
    # daylight comes in at the mouth
    yy, xx = np.mgrid[0:H, 0:W]
    d = H - yy
    z = np.clip(1 - np.abs(xx - cx * T) / (26 + d * 0.28), 0, 1) * np.clip(1 - d / 108, 0, 1) * 0.72
    z = np.floor(z * 7 + bay(H, W)) / 7 * m
    p.a[:] = (p.a * (1 - z[..., None]) + C(sang) * z[..., None]).astype(np.uint8)
    for a, x, y in do:
        a = a if isinstance(a, np.ndarray) else HAM[a]
        X, Y = int(x * T - a.shape[1] / 2), int(y * T - a.shape[0])
        p.blit(a, X, Y)
    # what is in the way
    chan = np.zeros((h * 2, w * 2), bool)
    ok = m & ~wm
    ok[H - 8 :] &= (np.abs(xx - cx * T) < 12)[H - 8 :]
    for j in range(h * 2):
        for i in range(w * 2):
            chan[j, i] = ok[j * 8 : j * 8 + 8, i * 8 : i * 8 + 8].mean() < 0.86
    V = []
    for n, x, y, *dep in vat:
        a = ND[n]
        hh, ww = a.shape[:2]
        X, Y = int(round(x * T - ww / 2)), int(round(y * T - hh))
        V.append([n, X, Y])
        dep = dep[0] if dep else 12
        chan[max(0, (Y + hh - dep) // 8) : -(-(Y + hh - 1) // 8), max(0, (X + 3) // 8) : -(-(X + ww - 3) // 8)] = True
    f = song * wm
    p.a[f > 0] = (p.a[f > 0] * 0.86 + 255 * 0.14).astype(np.uint8)
    q = p.a.astype(np.uint16) >> 3
    p.a[:] = ((q << 3) | (q >> 2)).astype(np.uint8)
    p.a[..., 2] ^= f
    c = int(cx * T)
    dat = ["".join("w" if wm[j * T + 8, i * T + 8] else "f" for i in range(w)) for j in range(h)]
    pos = {n: [int(v[0] * T), int(v[1] * T), v[2] if len(v) > 2 else "xuong"] for n, v in (cho or {}).items()}
    pos.setdefault("cua", [c, H - 14, "len"])
    return p, dict(
        id=id, ten=ten, ngoai=False, w=w, h=h, dat=dat, chan=["".join("#" if v else "." for v in l) for l in chan], vat=V,
        cua=[[c - 12, H - 7, 24, 8, "nui", id, 1]], cho=pos, vung={"thac": [0, 0, 1, 1]} if thac else {},
        thac=[[int(v * T) for v in t] for t in thac], den=[[int(x * T), int(y * T), int(r_)] for x, y, r_ in den],
    )


def cot_den_go():
    """A lantern on a post, for halls under the ground."""
    b = Nha(16, 34)
    b.B(6, 8, 4, 25, GO[1]), b.R(7, 9, 1, 23, GO[0])
    b.R(3, 30, 10, 4, INK1), b.R(4, 31, 8, 2, "#8c8898")
    b.B(2, 0, 12, 13, "#ffcc48"), b.R(4, 2, 5, 8, "#fff8d0"), b.R(1, 0, 14, 3, "#54404c"), b.R(1, 11, 14, 3, "#54404c")
    return b.a


ND.setdefault("den_ham", cot_den_go())
ND.setdefault("xe_quang", HAM["xe"])
R_ = [(ray_doc(), 12, 6 + j) for j in range(13)]
SANH = {}
SANH["mo_thac"] = hang(
    "mo_thac",
    "Mỏ Thác",
    "dat",
    24,
    18,
    [(4.6, 9.4, 3.2), (6, 11.4, 3.6), (8.6, 9, 4.2), (12, 8.6, 4.6), (15.6, 8.8, 4.4), (19, 9.6, 3.6), (18.4, 12, 3.4), (12, 12, 4.2), (12, 15.6, 2.0)],
    nuoc_=[(4.4, 9.8, 1.9), (5.4, 11.4, 1.8), (3.8, 11, 1.5)],
    thac=[(3.3, 3.7, 2.4, 4.7)],
    do=[(HAM["dat.tinh0"], 8.3, 6.0), (HAM["nam0"], 7.4, 8.6), (HAM["vung0"], 9.4, 12.8), (HAM["oc"], 14.8, 4.6), (HAM["re"], 9.2, 3.5), (HAM["dat.mam1"], 20.8, 8.4), (HAM["nam1"], 21, 12.6), (HAM["nam0"], 9, 14.6)]
    + R_
    + [(cong_ham("dat"), 12, 5.5)]
    + [(HAM[f"dat.nhu{i % 4}"], x, y) for i, (x, y) in enumerate(((6.4, 3.4), (7.2, 3.1), (8.6, 2.6), (15.4, 2.5), (16.2, 3.0), (18, 3.2), (19.6, 3.9)))],
    vat=[("ke_da", 16.4, 6.7), ("ke_dung_cu", 19.9, 8.0), ("ban_dam", 17.4, 11.0), ("thung_ruou", 21.2, 10.6), ("cui_nho", 20.2, 13.6), ("xe_quang", 15.0, 13.0), ("den_ham", 9.6, 7.0), ("den_ham", 18.6, 14.6)],
    cho=dict(xuong=(12, 5.9, "len"), quay=(17.4, 9.6), khach=(17.4, 12.2, "len"), nuoc=(7.6, 10.8, "trai")),
    den=[(12, 3.4, 78), (9.6, 5.3, 56), (18.6, 12.9, 60), (4.6, 9, 52), (8.3, 5.6, 26), (7.4, 8.2, 26), (9, 14.2, 26), (21, 12.2, 26), (12, 17.2, 104), (18, 8, 40)],
)
SANH["mo_ho"] = hang(
    "mo_ho",
    "Mỏ Hồ",
    "bang",
    24,
    18,
    [(5, 9.6, 3.6), (8.4, 8.8, 4.2), (12, 8.6, 4.6), (15.8, 8.8, 4.2), (19, 10, 3.8), (17.6, 12.4, 3.6), (7, 12.2, 3.4), (12, 12, 4.2), (12, 15.6, 2.0)],
    nuoc_=[(17.6, 11, 2.3), (19.2, 12, 2.0)],
    thac=[],
    do=[(HAM["bang.tinh0"], 7.6, 6.2), (HAM["bang.tinh0"], 17.6, 6.0), (HAM["bang.tinh0"], 20.8, 8.6), (HAM["tim.tinh1"], 19.2, 7.0), (HAM["bang.tinh0"], 5.2, 14.6), (HAM["bang.mam1"], 9, 6.6), (HAM["bang.mam0"], 15.4, 6.2), (HAM["bang.mam1"], 4, 8.4), (HAM["vung0.bang"], 8.6, 12.4)]
    + R_
    + [(cong_ham("bang", True), 12, 5.5)]
    + [(HAM[f"bang.nhu{i % 4}"], x, y) for i, (x, y) in enumerate(((4.8, 4.2), (5.8, 3.6), (6.6, 3.3), (7.8, 2.9), (8.8, 2.6), (15.2, 2.5), (16.2, 2.9), (17.2, 3.0), (18.2, 3.3), (19.4, 3.9), (20.4, 4.6)))],
    vat=[("ke_da", 4.8, 8.8), ("ke_dung_cu", 8.4, 7.2), ("ban_dam", 6.6, 11.6), ("thung_ruou", 2.9, 11.4), ("cui_nho", 9.4, 14), ("den_ham", 14.6, 7.0), ("den_ham", 9.0, 10.6)],
    cho=dict(xuong=(12, 5.9, "len"), quay=(6.6, 10.2), khach=(6.6, 12.8, "len"), nuoc=(15, 12, "phai")),
    den=[(12, 3.4, 78), (14.6, 5.3, 56), (9, 8.9, 56), (7.4, 5.8, 32), (17.6, 5.6, 32), (20.8, 8.2, 32), (5.2, 14.2, 28), (18.4, 11.4, 46), (12, 17.2, 104)],
    sang="#f0fbff",
)
if __name__ == "__main__":
    from PIL import Image

    o = np.zeros((18 * 16, 48 * 16 + 8, 3), np.uint8)
    for i, (p, j) in enumerate(SANH.values()):
        a = p.a.copy()
        q = Pix(w=p.w, h=p.h)
        q.a[:] = a
        for n, X, Y in sorted(j["vat"], key=lambda v: v[2] + ND[v[0]].shape[0]):
            q.oval(X + ND[n].shape[1] // 2, Y + ND[n].shape[0] - 1, ND[n].shape[1] * 0.48, 2, col="#1c1430", k=0.35)
            q.blit(ND[n], X, Y)
        if "chan" in sys.argv:
            [q.frame(x * 8, y * 8, 8, 8, "#ff0000") for y, l in enumerate(j["chan"]) for x, c in enumerate(l) if c == "#"]
        o[:, i * (24 * 16 + 8) : i * (24 * 16 + 8) + 24 * 16] = q.a
    Image.fromarray(o).resize((o.shape[1] * 2, o.shape[0] * 2), 0).save("/tmp/hang.png")
