"""The big buildings of the valley and everything that stands on the player's farm. Same register as nha_dep.py.
The player's house: nha_minh(level 0..3, roof, season), its door always CUA_NHA pixels from the left."""

import json

from nha_dep import *

CUA_NHA = 66


def can_giua(a, cx):
    """Pad the narrower side so that the door is in the middle."""
    w = a.shape[1]
    l, r = cx, w - cx
    n = max(l, r)
    o = np.zeros((a.shape[0], 2 * n, 4), np.uint8)
    o[:, n - l : n - l + w] = a
    return o, int(n)


def can_trai(a, cx, n):
    """Bring the door to column n."""
    if cx < n:
        return np.pad(a, ((0, 0), (n - cx, 0), (0, 0))), n
    if cx > n:
        print("door too far right:", cx, n)
        return a[:, cx - n :], n
    return a, cx


# ================================================================== the big houses of the village
@nha_
def dinh_lang(m):
    """The communal house: seven bays under one great roof that sweeps up at the corners, dragons on the ridge."""
    b = Nha(252, 152, m, 71)
    G = 140
    wy = G - 58
    b.R(26, wy, 200, 50, "#5a2a2c")
    b.R(26, wy, 200, 6, "#38202c")
    for i in range(5):
        x = 34 + i * 38
        if i == 2:
            b.B(x - 1, wy + 4, 34, 46, "#38202c")
            b.R(x + 2, wy + 14, 28, 32, "#8f2f38")
            b.B(x + 8, wy + 18, 16, 14, "#ffd24d", "#8a5a1c")
            b.R(x + 12, wy + 22, 8, 6, "#ee4e40")
            b.R(x + 5, wy + 34, 22, 9, "#c98348")
            for k in range(4):
                b.R(x + 8 + k * 5, wy + 30, 1, 4, "#ffb050")
                b.R(x + 8 + k * 5, wy + 29, 1, 1, "#fff0a0")
        else:
            cua2(b, "ban", x + 1, wy + 9, 30, 36, "#c07a44")
    for i in range(6):
        cot(b, 26 + i * 38, wy, 50, "#d0503f", 9)
    nen_nha(b, 14, G - 9, 224, 8)
    nen_nha(b, 8, G - 3, 236, 8)
    bac_them(b, 102, G - 4, 48, 3)
    y0, y1 = 24, wy + 8
    cx = 125.5
    t = np.clip((b.yy - y0) / (y1 - y0), 0, 1)
    hw = 78 + 42 * t**1.8
    lift = 11 * np.clip((np.abs(b.xx - cx) - 78) / 42, 0, 1) ** 2
    r = (np.abs(b.xx - cx) <= hw) & (b.yy >= y0) & (b.yy < y1 - lift)
    lop(b, r, "do", b.xx, b.yy - y0 + lift, "ong")
    reu_mai(b, 0.07)
    b.muc(r)
    e = np.zeros_like(r)
    for x in range(b.w):  # eaves
        ys = np.nonzero(r[:, x])[0]
        if len(ys):
            y = ys[-1]
            b.R(x, y - 1, 1, 2, ROOF["do"][3] if (x // 3) % 2 else ROOF["do"][0])
            b.R(x, y + 1, 1, 3, GO[1])
            b.R(x, y + 1, 1, 1, GO[0])
            b.R(x, y + 4, 1, 1, INK1)
    b.toi(b.o(26, wy + 9, 200, 6), 0.4)
    hi, ba, sh_, dp = ROOF["do"]
    b.B(44, y0 - 9, 164, 12, ba)
    b.R(45, y0 - 8, 162, 3, hi)
    b.R(45, y0 + 1, 162, 1, dp)
    for x in range(54, 204, 10):
        b.B(x, y0 - 6, 6, 5, "#ffd24d", dp)
    for s_ in (0, 1):  # dragons
        pts = [(40, y0 - 4), (52, y0 - 12), (64, y0 - 8), (76, y0 - 13), (88, y0 - 9), (98, y0 - 15)]
        for x, y, q in dong([(a, c, 0) for a, c in pts], 14):
            X = int(x) if not s_ else 251 - int(x)
            b.R(X - 2, int(y) - 2, 5, 5, INK1)
        for x, y, q in dong([(a, c, 0) for a, c in pts], 14):
            X = int(x) if not s_ else 251 - int(x)
            b.R(X - 1, int(y) - 1, 3, 3, "#58ac84" if int(x) % 6 < 4 else "#ffd24d")
        rong = spr("....##....\n..#y#yy#..\n.#yggg##..\n.#gggwkg##\n#ygggggggo\n#yggggg##.\n.#gg#rr#..\n..##.##...", {"#": INK1, "g": "#58ac84", "y": "#ffd24d", "w": "#ffffff", "k": INK1, "r": "#ee4e40", "o": "#ffb050"})
        b.dan(flip(rong) if s_ else rong, 95 if not s_ else 251 - 105, y0 - 21)
    q = np.hypot(b.xx - 125.5, b.yy - (y0 - 14)) <= 6
    b.put(nb(q) | q, "#8a5a1c")
    b.put(q, "#ffd24d")
    b.put(np.hypot(b.xx - 124, b.yy - (y0 - 16)) <= 2.4, "#fff2a8")
    for s_ in (-1, 1):  # the corners run out into horns
        for w_, c in ((3.4, INK1), (2.2, ba), (0.8, hi)):
            for i in range(60):
                t_ = i / 59
                x, y = cx + s_ * (104 + 17 * t_), y1 - 9 - 13 * t_**1.9
                k_ = max(0.5, w_ * (1 - 0.55 * t_))
                q = np.hypot(b.xx - x, b.yy - y) <= k_
                b.put(q, c)
    for x in (62, 100, 144, 182):
        den_long(b, x, wy + 10)
    return b.xong(126)


@nha_
def den_lang(m):
    """The shrine: two roofs, one over the other, whitewash gone pink, round windows, an incense urn before the steps."""
    b = Nha(146, 148, m, 73)
    G = 136
    b.B(46, G - 98, 54, 20, "#d0503f")
    for x in range(51, 96, 9):
        b.R(x, G - 95, 5, 12, "#ffe9a8")
        b.R(x + 2, G - 95, 1, 12, "#a9643a")
    mai_truoc(b, 34, 112, G - 122, G - 94, "cam", "ong", 15)

    def mo():
        so2(b, "tron", 24, G - 36, 20, 20, "#e0a060")
        so2(b, "tron", 102, G - 36, 20, 20, "#e0a060")
        cua2(b, "ban", 58, G - 39, 30, 34, "#b0382f")

    khoi(b, 14, 118, G, 50, 34, "voi", "cam", mau="hong", cot_="#d0503f", mo=mo, noc=False, loe=18)
    cot(b, 50, G - 45, 41, "#d0503f", 6)
    cot(b, 90, G - 45, 41, "#d0503f", 6)
    b.B(60, G - 56, 26, 11, "#5a1c24", "#ffd24d")
    b.R(65, G - 53, 4, 5, "#ffd24d")
    b.R(71, G - 53, 4, 5, "#ffd24d")
    b.R(77, G - 53, 4, 5, "#ffd24d")
    den_long(b, 46, G - 34)
    den_long(b, 93, G - 34)
    bac_them(b, 54, G - 2, 38, 3)
    return b.xong(73)


@nha_
def nha_hao(m):
    """The richest house: two floors in white and jade, a balcony with urns, columns, a clipped garden at its feet."""
    b = Nha(196, 172, m, 75)
    G = 162
    tuong2(b, "voi", 36, G - 104, 124, 46, "trang", "#f6efe4", False, 9)
    for x in (48, 74, 106, 132):
        so2(b, "chop", x, G - 92, 15, 16, "#4cb8a8")
    cua2(b, "ban", 88, G - 94, 18, 32, "#c86c50") if False else None

    def mo():
        so2(b, "vuong", 28, G - 40, 22, 22, hoa=True)
        so2(b, "vuong", 146, G - 40, 22, 22, hoa=True)
        cua2(b, "ban", 82, G - 42, 32, 36, "#b8503c")

    khoi(b, 14, 168, G, 54, 22, "voi", "ngoc", mau="trang", cot_="#f6efe4", mo=mo, noc=False, loe=14)
    for x in (66, 122):
        cot(b, x, G - 50, 46, "#f6efe4", 8)
    lan_can(b, 24, G - 70, 148, "#f6efe4")
    for x in (22, 60, 128, 166):  # urns on the balcony
        b.B(x, G - 78, 9, 9, "#5c9cc0", "#2c4c68")
        if m != 3:
            q = np.hypot(b.xx - x - 4, b.yy - G + 82) <= 5
            tan(b, q, "xanh", ("#ff6a54", "#ff9cc0"), 0.7, x)
    mai_truoc(b, 22, 174, G - 142, G - 99, "ngoc", "ong", 18)
    for x in (66, 126):
        so2(b, "tron", x - 6, G - 124, 14, 14, "#f6efe4")
    b.B(94, G - 153, 8, 9, "#ffd24d", "#8a5a1c")
    b.B(96, G - 157, 4, 5, "#ffd24d", "#8a5a1c")
    den_long(b, 74, G - 42)
    den_long(b, 116, G - 42)
    b.B(84, G - 58, 28, 11, "#2c5c54", "#ffd24d")
    for x in (89, 95, 101):
        b.R(x, G - 55, 4, 5, "#ffd24d")
    bac_them(b, 78, G - 2, 40, 2)
    return b.xong(98)


def cong_lang(m):
    """The village gate: two old pillars, bricks showing through the plaster, a little roof across, a fig tree that has taken root."""
    b = Nha(128, 118, m, 77)
    G = 114
    for x in (4, 94):
        tuong2(b, "voi", x, G - 66, 30, 66, "vang", None, True, 0)
        phu(b, b.o(x + 1, G - 30, 28, 22) & (noise(b.h, b.w, 10, x, 2) > 0.42), "gach", x, 0, 40, "gach")
        b.B(x + 5, G - 56, 20, 24, "#c8463c", "#8a5a1c")
        for y in range(G - 53, G - 35, 6):
            b.R(x + 11, y, 8, 3, "#ffd24d")
    b.B(30, G - 62, 68, 16, "#d0503f")
    b.R(31, G - 61, 66, 2, "#f08c74")
    b.B(38, G - 60, 52, 12, "#5a1c24", "#ffd24d")
    for i in range(4):
        b.R(44 + i * 11, G - 57, 7, 6, "#ffd24d")
        b.R(46 + i * 11, G - 55, 3, 2, "#8a5a1c")
    mai_truoc(b, 0, 128, G - 96, G - 60, "do", "ong", 15)
    b.a[: G - 96 - 12] = 0 if False else b.a[: G - 96 - 12]
    reu_mai(b, 0.2)
    leo(b, [(108, G - 98), (118, G - 84), (120, G - 62), (112, G - 40)], (), 5, "dam", seed=9)
    den_long(b, 41, G - 44)
    den_long(b, 80, G - 44)
    if m == 3:
        b.tuyet()
    return b.a, None


NHA_MOI["cong_lang"] = cong_lang


def thuy_dinh(m):
    """The water stage: a pavilion on posts in the pond, red blinds down to the water."""
    b = Nha(144, 116, m, 79)
    G = 112
    b.R(22, G - 62, 100, 56, "#7c2830")
    for i in range(22, 122, 5):
        b.R(i, G - 46, 4, 40, "#e4bc60")
        b.R(i, G - 46, 1, 40, "#fbe298")
        b.R(i + 3, G - 46, 1, 40, "#b08838")
    for j in (G - 38, G - 28, G - 18):
        b.R(22, j, 100, 1, "#8f6c2c")
    b.R(22, G - 62, 100, 15, "#ee4e40")
    for i in range(22, 122, 10):
        b.R(i, G - 49, 9, 3, "#ffd24d")
        b.R(i + 3, G - 46, 3, 3, "#ffd24d")
        b.put(np.hypot(b.xx - i - 4, b.yy - G + 56) <= 3, "#ffd24d")
    for x in (16, 46, 92, 122):
        cot(b, x, G - 66, 64, "#d0503f", 7)
    b.toi(b.o(16, G - 8, 112, 8), 0.3, "#1c4a78")
    mai_truoc(b, 6, 138, G - 92, G - 60, "do", "ong", 17, noc=False)
    b.B(48, G - 100, 48, 14, "#fff2d0")
    for x in (54, 66, 78):
        so2(b, "song", x, G - 98, 9, 9)
    mai_truoc(b, 38, 106, G - 114 + 2, G - 97, "do", "ong", 10, noc=True) if False else None
    mai_truoc(b, 36, 108, G - 108, G - 94, "do", "ong", 14, noc=False)
    b.dan(VAT["roi"] if "roi" in VAT else S["roi"], 64, G - 112) if ("roi" in VAT or "roi" in S) else None
    if m == 3:
        b.tuyet()
    return b.a, None


NHA_MOI["thuy_dinh"] = thuy_dinh


def rap_hat(m):
    """The travelling theatre: a stage of boards, velvet, painted stars, bunting to the corner posts."""
    b = Nha(152, 122, m, 81)
    G = 116
    b.R(18, G - 84, 116, 44, "#3c2a60")
    r = rng(5)
    for _ in range(26):
        x, y = int(r.integers(26, 126)), int(r.integers(G - 80, G - 46))
        b.R(x, y, 1, 1, "#ffe98c")
        if r.random() < 0.3:
            b.R(x - 1, y, 3, 1, "#ffe98c")
            b.R(x, y - 1, 1, 3, "#ffe98c")
    q = np.hypot(b.xx - 96, b.yy - G + 68) <= 9
    b.put(q, "#fff4c8")
    b.put(q & (np.hypot(b.xx - 93, b.yy - G + 71) <= 7), "#ffffff")
    for x0, s_ in ((16, 1), (106, -1)):  # curtains gathered to the sides
        for i in range(30):
            k = i if s_ > 0 else 29 - i
            n = 44 - int(24 * (k / 29) ** 1.6)
            c = ("#ff8a74", "#e8503f", "#d03c38", "#b03036", "#d03c38", "#e8503f")[i % 6]
            b.R(x0 + i, G - 84, 1, n, c)
            if n < 44:
                b.R(x0 + i, G - 85 + n, 1, 2, "#ffd24d")
    for i, x in enumerate(range(14, 136, 11)):  # the valance
        z = (np.hypot((b.xx - x - 5) * 1.0, (b.yy - G + 86) * 0.9) <= 7) & (b.yy >= G - 86)
        b.put(z, ("#ffd24d", "#e8503f")[i % 2])
        b.muc(z, "#8a2c30")
    b.B(8, G - 42, 136, 10, "#e8b87c", "#5a352c")
    b.R(9, G - 41, 134, 2, "#fbdca8")
    b.B(10, G - 33, 132, 34, "#b8603c", "#5a352c")
    phu(b, b.o(11, G - 32, 130, 32), "go", 11, G - 32, 32, ("#d8845c", "#b8603c", "#8a4232"))
    for x in (26, 62, 98):  # painted panels
        b.B(x, G - 27, 28, 20, "#ffe9a8", "#8a4232")
        b.put(np.hypot(b.xx - x - 14, b.yy - G + 17) <= 7, "#e8503f")
        b.put(np.hypot(b.xx - x - 14, b.yy - G + 17) <= 4, "#ffd24d")
    for x in (6, 138):
        cot(b, x, G - 92, 92, "#c98a50", 8)
    mai_truoc(b, 0, 152, G - 112, G - 84, "tim", "vay", 15)
    den_long(b, 24, G - 76)
    den_long(b, 121, G - 76)
    if m == 3:
        b.tuyet()
    return b.a, None


NHA_MOI["rap_hat"] = rap_hat


@nha_
def hai_dang(m):
    """The lighthouse: a white tower banded red, a gallery of iron, the keeper's lean-to with roses at its foot."""
    b = Nha(120, 180, m, 83)
    G = 170
    c = 46
    for y in range(44, G):
        t = (y - 44) / (G - 44)
        r = int(14 + 10 * t)
        red = 64 <= y < 84 or 108 <= y < 130
        hi, ba, sh_ = ("#fffaf6", "#e4dade", "#bcaeba") if not red else ("#f67c68", "#d04a40", "#96303a")
        b.R(c - r - 1, y, 2 * r + 3, 1, INK1)
        b.R(c - r, y, 2 * r + 1, 1, hi)
        b.R(c + r // 4, y, r - r // 4, 1, ba)
        b.R(c + r - 4, y, 5, 1, sh_)
        if y % 7 == 0 and not red:
            b.R(c - r + (y % 5) * 3, y, 6, 1, ba)
    for y in (90, 136):
        so2(b, "vuong", c - 6, y, 12, 13)
    tuong2(b, "da", 66, G - 32, 40, 32, ("#fffaf0", "#e8dcd4", "#b8a8a8"), None, True, 0)
    so2(b, "chop", 82, G - 27, 12, 12, "#5cb0d0", True)
    mai_truoc(b, 58, 112, G - 50, G - 27, "do", "vay", 7, noc=False)
    b.B(c - 21, 36, 43, 8, "#7c6c80", "#3c3444")
    for x in range(c - 20, c + 21, 5):
        b.R(x, 26, 1, 10, "#3c3444")
    b.R(c - 20, 26, 41, 1, "#3c3444")
    b.R(c - 20, 31, 41, 1, "#3c3444")
    b.B(c - 12, 14, 25, 23, "#ffe99a", "#4e4058")
    b.R(c - 9, 16, 5, 19, "#fffbe0")
    for x in (c - 4, c + 4):
        b.R(x, 15, 1, 21, "#8a7a88")
    for i in range(13):
        b.R(c - 15 + i, 14 - i, 31 - 2 * i, 1, "#d04a40" if i else INK1)
        b.R(c - 15 + i, 14 - i, 5, 1, "#f67c68")
    b.B(c - 1, 0, 3, 4, "#ffd24d", "#8a5a1c") if False else None
    cua2(b, "vom", c - 9, G - 36, 19, 34, "#4f86d8")
    leo(b, [(c - 26, G - 2), (c - 25, G - 18), (c - 22, G - 34)], ("#ff8cac", "#ffffff"), 4.6, seed=31)
    bac_them(b, c - 14, G - 2, 28)
    return b.xong(c)


@nha_
def cua_mo(m):
    """A mouth in the mountain: boulders piled into an arch, timbers, a lantern, and the dark going down."""
    b = Nha(152, 118, m, 85)
    G = 112
    cx = 76
    p = Pix(w=b.w, h=b.h, bg="#010203")
    r = rng(12)
    hang = ((b.xx - cx) / 23.0) ** 2 + ((b.yy - G) / 47.0) ** 2 < 1
    hang &= b.yy <= G
    rocks = []
    for R, n, s0 in ((60, 13, 30), (49, 12, 27), (37, 12, 22), (29, 11, 17)):
        for i in range(n + 1):
            an = math.pi * (1 + i / n)
            x, y = cx + R * math.cos(an) * 0.96, G - 2 + R * math.sin(an) * 1.42
            rocks.append((R, y, x, s0 + int(r.integers(-4, 5)), int(r.integers(1 << 20))))
    for R, y, x, s0, sd in sorted(rocks, key=lambda t: (-t[0], t[1])):
        a = tang(s0, int(s0 * 0.8), sd, "xam", 0.42 if sd % 3 == 0 and m != 3 else 0, 2.8)
        h, w = a.shape[:2]
        b.dan(a, int(x - w / 2), int(min(G - h + 4, y - h / 2)))
    b.a[G + 5 :] = 0
    # the way in: darker and darker
    k = np.clip((G - b.yy) / 46, 0, 1)
    q = k + (bay(b.h, b.w) - 0.5) * 0.24
    b.put(hang, "#1a1226")
    b.put(hang & (q < 0.62), "#2a1f36")
    b.put(hang & (q < 0.34), "#46364c")
    b.put(hang & (q < 0.14), "#6c5660")
    b.muc(hang, "#1a1226")
    for i in range(4):  # steps going down
        b.R(cx - 17 + i * 2, G - 6 - i * 6, 34 - i * 4, 2, ("#a08890", "#7c6874", "#5a4a5c", "#40344a")[i])
    for s_ in (-1, 1):  # timbers
        x = cx + s_ * 24 - 4
        b.B(x, G - 50, 8, 52, GO[1], "#4c2c28")
        b.R(x + 1, G - 49, 2, 50, GO[0])
        b.R(x + 2, G - 30, 4, 1, GO[2])
        b.R(x + 1, G - 14, 4, 1, GO[2])
    b.B(cx - 34, G - 57, 68, 10, GO[1], "#4c2c28")
    b.R(cx - 33, G - 56, 66, 2, GO[0])
    b.R(cx - 33, G - 50, 66, 2, GO[2])
    for x in (cx - 28, cx + 25):
        b.R(x, G - 53, 3, 3, "#5a5264")
    b.R(cx, G - 47, 1, 4, "#3c3444")
    b.B(cx - 4, G - 43, 9, 11, "#ffd860", "#4c3c2c")
    b.R(cx - 2, G - 41, 3, 7, "#fffbd0")
    b.B(cx - 3, G - 46, 7, 3, "#6c6c80", "#3c3444")
    b.mai = (b.a[..., 3] > 0) & ~hang & (b.yy < G - 60)
    if m != 3:  # ivy from the ledge above
        for x, n in ((34, 34), (41, 22), (47, 14), (104, 18), (111, 30), (118, 24)):
            y = int(np.nonzero(b.a[:, x, 3])[0][0]) + 2
            leo(b, [(x, y), (x + 1, y + n // 2), (x - 1, y + n)], ("#ffffff",) if x == 111 else (), 2.6, "dam", 0.4, x)
    return b.xong(cx)


def nha_kinh(m, vo=False):
    """The greenhouse: white iron, a pitched glass roof, plants pressing against the panes."""
    b = Nha(136, 104, m, 87)
    G = 96
    cx = 68
    k = "#5c7484"
    w = b.o(12, G - 54, 112, 50)
    b.put(w, "#c4ecf4")
    for n, x in (("ca_chua", 16), ("huong_duong", 30), ("bap", 43), ("hong_do", 82), ("ca_tim", 95), ("huong_duong", 108)):
        q = CAY[n][1]
        b.dan(q, x, G - 6 - q.shape[0])
        if x not in (30, 108):
            b.dan(q, x, G - 26 - q.shape[0])
            b.R(x - 3, G - 27, 16, 2, "#a8683e")
    z = w & (((b.xx + b.yy * 2) % 41) < 5)
    b.sang(z, 0.5)
    for x in range(12, 126, 14):
        b.R(x, G - 54, 2, 50, "#f8fcff")
        b.R(x + 1, G - 54, 1, 50, "#a8c4d0")
    for y in (G - 54, G - 38, G - 22):
        b.R(12, y, 112, 2, "#f8fcff")
        b.R(12, y + 1, 112, 1, "#a8c4d0")
    f = b.o(11, G - 55, 114, 52)
    b.put(f & ~b.o(12, G - 54, 112, 50), k)
    r = b.da_giac((36, G - 86), (100, G - 86), (130, G - 52), (6, G - 52))
    b.put(r, "#a4def0")
    b.put(r & (((b.xx - cx) * 1.0 + b.yy * 1.4) % 47 < 7), "#e0f8fc")
    for i in range(-5, 6):
        for j in range(34):
            x = int(cx + i * (6.4 + j / 34 * 6.0))
            b.R(x, G - 86 + j, 2 if i else 3, 1, "#f8fcff")
    for y in (G - 86, G - 70):
        b.put(r & (b.yy >= y) & (b.yy < y + 2), "#f8fcff")
    b.muc(r, k)
    b.B(4, G - 54, 128, 5, "#f8fcff", k)
    b.B(34, G - 90, 68, 6, "#f8fcff", k)
    for i, (x, y) in enumerate(((26, G - 74), (92, G - 80), (30, G - 48), (100, G - 44), (60, G - 84)) if vo else ()):
        a = canh_vo[:, ::-1] if i % 2 else canh_vo
        b.dan(a, x, y)
    b.B(cx - 12, G - 42, 25, 40, "#dcf4fa", k)
    b.B(cx - 9, G - 38, 19, 18, "#b8e4f0", k)
    b.R(cx, G - 38, 1, 18, k)
    b.B(cx - 9, G - 17, 19, 13, "#f0f8fc", k)
    b.R(cx + 6, G - 20, 3, 3, "#ffd24d")
    nen_nha(b, 8, G - 6, 120, 8)
    b.B(cx - 14, G - 3, 29, 6, "#ddd2ca", "#6d5c6a")
    b.mai |= r
    return can_giua(*b.xong(cx))


canh_vo = VO
NHA_MOI["nha_kinh"] = nha_kinh
NHA_MOI["nha_kinh_vo"] = lambda m: nha_kinh(m, True)


# ================================================================== the farm
def nha_minh(lv, roof, m):
    """Grandfather's house and what it grows into: a kitchen wing, then an upper floor, then a balcony and a second gable."""
    b = Nha(190, 160, m, 91 + lv)
    G = 150
    X = 34  # left end of the main block; the door stands 34 further
    if lv >= 1:  # kitchen
        ong_khoi2(b, X + 122, G - 98, 44)
        tuong2(b, "voi", X + 90, G - 42, 52, 42, "vang", "#b8703c", True, 9)
        so2(b, "song", X + 104, G - 32, 22, 13)
        b.B(X + 101, G - 17, 28, 4, GO[1], "#6b3a2c")
        for i, c in enumerate(("#c87850", "#5c9cc0", "#ffd24d")):
            b.B(X + 104 + i * 8, G - 23, 6, 7, c, "#4c2c28")
        mai_truoc(b, X + 82, X + 150, G - 66, G - 37, roof, "ong", 10)
        if lv >= 1:
            day_treo(b, X + 98, G - 32, "ngo", 3)
            day_treo(b, X + 132, G - 32, "ot", 3)
    if lv >= 2:  # the upper floor
        x0, w = (X + 4, 88) if lv == 2 else (X - 4, 108)
        tuong2(b, "voi", x0, G - 96, w, 42, "vang", "#b8703c", False, 9)
        for x in np.linspace(x0 + 14, x0 + w - 29, 3 if lv == 2 else 4).astype(int):
            so2(b, "chop", x, G - 84, 14, 14, "#4d9c74")
        mai_truoc(b, x0 - 8, x0 + w + 8, G - 128, G - 91, roof, "ong", 14)
        if lv == 3:
            tuong2(b, "voi", x0 + 34, G - 124, 40, 24, "vang", None, False, 0)
            so2(b, "tron", x0 + 46, G - 118, 16, 16, "#c98a50")
            mai_hoi(b, x0 + 26, x0 + 82, G - 104, G - 130, 12, roof, "ong")
            lan_can(b, x0 + 2, G - 66, w - 4, "#f0dcb0")
            for x in (x0 + 6, x0 + w - 16):
                hoa_cua(b, x, G - 68, 14, x % 3)

    def mo():
        cua2(b, "mot", X + 34, G - 37, 19, 32, "#c8604a", "#7c3c34")
        so2(b, "chop", X + 8, G - 34, 14, 14, "#4d9c74", True)
        so2(b, "chop", X + 66, G - 34, 16, 14, "#4d9c74", True)

    khoi(b, X, 94, G, 46, 42 if lv < 2 else 18, "voi", roof, mau="vang", mo=mo, noc=lv < 2, loe=13)
    if lv < 2:  # a dormer to look out over the field
        tuong2(b, "voi", X + 30, G - 76, 26, 20, "vang", None, False, 0)
        so2(b, "tron", X + 36, G - 74, 14, 14, "#c98a50")
        mai_hoi(b, X + 22, X + 65, G - 60, G - 80, 9, roof, "ong")
    b.R(X + 24, G - 45, 40, 1, INK1)
    leo(b, [(X + 27, G - 2), (X + 26, G - 22), (X + 31, G - 41), (X + 43, G - 45), (X + 55, G - 41)], ("#ff8cac", "#ffc4d4", "#ffffff"), 3.8, seed=3, day=0.55)
    den_long(b, X + 57, G - 38)
    if lv == 3:
        den_long(b, X + 24, G - 38)
    b.B(X + 86, G - 13, 11, 13, "#a85c3c", "#5a2c2c")  # the rain jar with its ladle
    b.R(X + 88, G - 11, 2, 8, "#d88c5c")
    b.R(X + 87, G - 13, 9, 2, "#5cb4d8")
    b.R(X + 90, G - 18, 1, 6, GO[2])
    bac_them(b, X + 30, G - 2, 27)
    co_chan(b, X + 2, X + 28, G + 1, 41)
    a, cx = b.xong(X + 43)
    return can_trai(a, cx, CUA_NHA)


def chuong_ga(m, lon=False):
    """The hen house: on short legs, a ramp, a heart cut in the gable, a hen for a weathercock; the big one has nest boxes on both sides."""
    W = 160 if lon else 124
    b = Nha(W, 124, m, 95)
    G = 116
    cx = W // 2
    if lon:
        for s_ in (-1, 1):
            x = cx + s_ * 50 - 20
            tuong2(b, "go", x, G - 40, 40, 34, ("#f8d08c", "#e0aa5c", "#a87438"), None, False, 0)
            for j in range(2):
                for i in range(2):
                    X, Y = x + 5 + i * 16, G - 32 + j * 13
                    b.B(X, Y, 13, 10, "#5c3038", "#3c2028")
                    b.R(X + 1, Y + 7, 11, 2, ROM[1])
                    if (i + j + (s_ > 0)) % 2 == 0:
                        b.R(X + 3, Y + 3, 6, 4, "#ffffff")
                        b.R(X + 8, Y + 1, 3, 3, "#ffffff")
                        b.R(X + 8, Y, 2, 1, "#e0463c")
                        b.R(X + 11, Y + 2, 1, 1, "#f0a040")
            mai_truoc(b, x - 6, x + 46, G - 58, G - 36, "vang", "vay", 8)
            for q in (x + 3, x + 32):
                b.B(q, G - 7, 5, 8, GO[2], "#4c2c28")
    w0 = 72
    x = cx - w0 // 2
    for q in (x + 4, x + w0 - 9):
        b.B(q, G - 8, 5, 9, GO[2], "#4c2c28")
    tuong2(b, "go", x, G - 46, w0, 40, ("#f8d08c", "#e0aa5c", "#a87438"), "#fff0d0", False, 0)
    cua2(b, "vom", cx - 9, G - 37, 19, 31, "#c8604a")
    for X in (x + 9, x + w0 - 21):
        so2(b, "tron", X, G - 34, 12, 12, "#fff0d0")

    def t(w):
        phu(b, w, "go", x, 0, 60, ("#f8d08c", "#e0aa5c", "#a87438"))

    mai_hoi(b, cx - 48, cx + 48, G - 36, G - 78, 17, "vang", "vay", "#fff0d0", t)
    for dx in (-3, 2):  # the heart
        b.put(np.hypot(b.xx - cx - dx, b.yy - G + 59) <= 3.6, "#c8463c")
    b.put(b.da_giac((cx - 7, G - 57), (cx + 6, G - 57), (cx, G - 49)), "#c8463c")
    b.R(cx - 4, G - 61, 2, 1, "#ffb0a0")
    b.B(x - 3, G - 9, w0 + 6, 4, GO[1], "#4c2c28")
    for i in range(9):  # the ramp
        b.R(cx - 10 - i // 4, G - 6 + i, 21 + i // 2, 1, "#d8a868" if i % 3 else "#8f5c38")
    # the hen on the ridge
    y = G - 104
    b.R(cx, y + 6, 1, 5, "#6b3a2c")
    hen = spr("..##......\n.#rr#..##.\n.#ww##.#w#\no#wkw###w#\n.#wwwwwww#\n..#wwwww#.\n...#####..", {"#": INK1, "w": "#fffaf0", "r": "#e8463c", "k": INK1, "o": "#f0a040"})
    b.dan(hen, cx - 5, y)
    return can_giua(*b.xong(cx))


NHA_MOI["chuong_ga"] = chuong_ga
NHA_MOI["chuong_ga_lon"] = lambda m: chuong_ga(m, True)


def chuong_bo(m, lon=False):
    """The barn: a red gambrel front with white battens, hay spilling from the loft, a cow's face over the doors; lean-tos when it grows."""
    W = 196 if lon else 164
    b = Nha(W, 144, m, 97)
    G = 136
    cx = W // 2
    do = ("#ec7c64", "#cc5448", "#8f3438")
    for s_ in (-1, 1) if lon else (1,):
        x = cx + s_ * (62 if lon else 52) - (24 if lon else 18)
        w = 48 if lon else 36
        tuong2(b, "go", x, G - 42, w, 42, do, "#fff0dc", True, 9)
        so2(b, "chop", x + w // 2 - 7, G - 31, 14, 14, "#fff0dc")
        mai_truoc(b, x - 6, x + w + 6, G - 62, G - 37, "xanh", "vay", 7)
    a, y1, y2 = 45, G - 56, G - 88
    w = b.da_giac((cx - a + 4, G), (cx - a + 4, y1), (cx - 26, y2), (cx, y2 - 16), (cx + 26, y2), (cx + a - 4, y1), (cx + a - 4, G))
    b.put(nb(w) | w, INK1)
    phu(b, w, "go", cx - a, 0, 130, do)
    up = [(cx - a - 3, y1 + 3), (cx - 30, y2 - 3), (cx, y2 - 21), (cx + 30, y2 - 3), (cx + a + 3, y1 + 3)]
    for i in range(4):
        (x0, y0), (x1, y_) = up[i], up[i + 1]
        q = b.da_giac((x0, y0), (x1, y_), (x1, y_ - 19), (x0, y0 - 19))
        lop(b, q, "xanh", b.yy, np.abs(b.xx - cx) + 2, "vay", int(i > 1))
        b.muc(q)
    for i in range(4):
        (x0, y0), (x1, y_) = up[i], up[i + 1]
        for t in np.linspace(0, 1, 70):
            X, Y = int(round(x0 + (x1 - x0) * t)), int(round(y0 + (y_ - y0) * t))
            b.R(X - 1, Y - 1, 3, 1, INK1)
            b.R(X - 1, Y, 3, 5, "#fff0dc")
            b.R(X - 1, Y + 5, 3, 1, INK1)
    b.B(cx - 13, y2 + 1, 26, 21, "#4c2432", "#fff0dc")  # loft
    b.R(cx - 12, y2 + 11, 24, 10, ROM[1])
    f = noise(b.h, b.w, 5, 3, 1)
    b.put(b.o(cx - 12, y2 + 9, 24, 12) & (f > 0.42), ROM[0])
    for i in range(cx - 12, cx + 12, 3):
        b.R(i, y2 + 21, 1, 2 + (i * 7) % 5, ROM[i % 3])
    b.B(cx - 21, G - 48, 42, 48, "#a83c3c", "#fff0dc")  # doors
    for s_ in (0, 1):
        x = cx - 20 + s_ * 20
        b.R(x, G - 47, 20, 47, "#b4483f")
        for i in range(x + 3, x + 20, 5):
            b.R(i, G - 47, 1, 47, "#8f3438")
        for i in range(42):
            b.R(x + 2 + i * 15 // 42, G - 45 + i, 3, 1, "#fff0dc")
            b.R(x + 15 - i * 15 // 42, G - 45 + i, 3, 1, "#fff0dc")
        b.R(x, G - 47, 20, 3, "#fff0dc")
        b.R(x, G - 4, 20, 3, "#fff0dc")
        b.R(x, G - 26, 20, 2, "#fff0dc")
        b.R(x, G - 47, 2, 46, "#fff0dc")
        b.R(x + 18, G - 47, 2, 46, "#fff0dc")
    b.R(cx, G - 47, 1, 47, INK1)
    bo_mat = spr(  # the cow's face
        """
.##........##.
#oo#..##..#oo#
#owo######owo#
.##wwwbbbww##.
.#wwwwbbbbww#.
.#wkwwwbbkww#.
.#wkwwwwbkww#.
.#wwwwwwwwww#.
..#pppppppp#..
..#pnppppnp#..
..#pppppppp#..
...########...
""",
        {"#": INK1, "o": "#e8c8a0", "w": "#fffaf4", "b": "#4c3c4c", "k": INK1, "p": "#ffb8b4", "n": "#c46c74"},
    )
    b.dan(bo_mat, cx - 7, G - 63)
    nen_nha(b, cx - a + 1, G - 6, 2 * a - 2 - 44 if False else 22)
    nen_nha(b, cx + 23, G - 6, 21)
    b.B(cx - 22, G - 2, 44, 5, "#d8a868", "#6b3a2c")
    return can_giua(*b.xong(cx))


NHA_MOI["chuong_bo"] = chuong_bo
NHA_MOI["chuong_bo_lon"] = lambda m: chuong_bo(m, True)


def chuong_ngua(m):
    """The stable: half doors, one horse looking out, a horseshoe, saddle on the rail."""
    b = Nha(124, 100, m, 99)
    G = 92
    cx = 62

    def mo():
        b.B(cx - 13, G - 40, 27, 40, "#4c2c34", "#fff0dc")
        b.B(cx - 12, G - 20, 25, 20, "#a86c48", "#5a352c")
        for i in range(17):
            b.R(cx - 10 + i * 20 // 17, G - 19 + i, 3, 1, "#fff0dc")
            b.R(cx + 8 - i * 20 // 17, G - 19 + i, 3, 1, "#fff0dc")
        for x in (17, 86):
            b.B(x, G - 36, 21, 28, "#4c2c34", "#fff0dc")
            b.B(x, G - 21, 21, 14, "#a86c48", "#5a352c")
            b.R(x + 1, G - 20, 19, 1, "#d09868")
        ngua = spr("....##....\n...#mb#...\n..#mbbb#..\n..#mbbkb#.\n.#mmbbbb#.\n.#mbbbbbb#\n.#mbb#bwn#\n.#mbb#.##.\n.#mbb#....", {"#": INK1, "b": "#b87848", "m": "#5c3430", "k": INK1, "w": "#f4dcc0", "n": "#7c4c3c"})
        b.dan(ngua, 21, G - 31)

    khoi(b, 10, 104, G, 44, 34, "go", "nau", "vay", mau=("#e8b888", "#c89058", "#8f5c38"), cot_="#fff0dc", mo=mo, chan=False)
    q = (np.hypot(b.xx - cx, b.yy - (G - 55)) <= 9) & ~((np.hypot(b.xx - cx, b.yy - (G - 54)) <= 5.4) | ((np.abs(b.xx - cx) < 5) & (b.yy > G - 54)))
    b.muc(q)
    b.put(q, "#b8c4d4")
    b.put(q & (b.xx < cx - 4), "#e8f0f8")
    b.B(88, G - 12, 22, 3, GO[1])
    b.B(92, G - 18, 14, 8, "#c8604a", "#5a2c2c")
    b.R(93, G - 17, 12, 2, "#ec8c74")
    nen_nha(b, 8, G - 5, 108, 6)
    b.B(cx - 14, G - 2, 29, 5, "#d8a868", "#6b3a2c")
    return can_giua(*b.xong(cx))


NHA_MOI["chuong_ngua"] = chuong_ngua


def do_trai(m):
    """Small things of the yard by name: dog house, letter box, shipping bin, well, silo, hay."""
    D = {}
    b = Nha(48, 52, m, 1)  # the dog's own house
    G = 48
    tuong2(b, "go", 8, G - 22, 32, 22, ("#f8c890", "#dc9c5c", "#a0683c"), None, False, 0)
    q = ((np.hypot(b.xx - 23.5, b.yy - G + 11) <= 7.5) & (b.yy < G - 11)) | b.o(16, G - 11, 16, 11)
    b.put(nb(q) | q, INK1)
    b.put(q, "#3c2430")
    b.put(q & (b.yy > G - 5), "#8c5c44")

    def t(w):
        phu(b, w, "go", 8, 0, 40, ("#f8c890", "#dc9c5c", "#a0683c"))

    mai_hoi(b, 1, 47, G - 17, G - 36, 9, "do", "vay", "#fff0dc", t, False)
    x, y = 24, G - 26  # a bone for a name plate
    b.B(x - 7, y, 15, 4, "#fffaf0", "#8a6a5c")
    for u in (x - 8, x + 6):
        b.B(u, y - 2, 4, 4, "#fffaf0", "#8a6a5c")
        b.B(u, y + 2, 4, 4, "#fffaf0", "#8a6a5c")
    b.R(x - 6, y + 1, 13, 2, "#fffaf0")
    D["v/chuong_cho"], _ = b.xong(24)
    b = Nha(30, 40, m, 2)  # letter box: a bird house on a post, its flag
    b.B(13, 16, 5, 23, GO[1], "#6b3a2c")
    b.R(14, 17, 1, 21, GO[0])
    b.B(5, 12, 21, 13, "#ec6450")
    b.R(6, 13, 19, 1, "#ff9c84")
    b.R(6, 22, 19, 2, "#b83c3c")
    b.B(8, 16, 9, 6, "#fff4dc", "#7c2c34")
    b.R(9, 17, 7, 1, "#d8b8a0")
    b.R(23, 9, 1, 8, "#6b3a2c")
    b.R(24, 9, 4, 4, "#ffd24d")
    mai_truoc(b, 2, 29, 5, 13, "xanh", "vay", 5, noc=False, cong=False)
    if m != 3:
        leo(b, [(11, 39), (13, 33), (17, 29)], ("#ffffff", "#ffd24d"), 1.9, seed=4)
    b.R(11, 38, 9, 2, MUA_CO[m][0])
    D["v/homthu"], _ = b.xong(15)
    b = Nha(46, 38, m, 3)  # the shipping bin: a chest with a round lid, vegetables peeping out
    b.B(4, 14, 38, 20, "#c98a50")
    phu(b, b.o(5, 15, 36, 18), "go_ngang", 5, 15, 18, "go")
    for x in (4, 37):
        b.B(x, 13, 5, 22, "#e8b478")
    for i, c in enumerate(("#ff7c4c", "#8cd050", "#fff4e4", "#e84c5c", "#8cd050", "#ffc83c", "#b060b8")):
        b.put(np.hypot(b.xx - 9 - i * 4.6, b.yy - 13) <= 3.4, INK1)
        b.put(np.hypot(b.xx - 9 - i * 4.6, b.yy - 13) <= 2.4, c)
        b.R(int(9 + i * 4.6), 9, 1, 2, "#4f9e3c")
    l = b.da_giac((6, 9), (39, 9), (41, 3), (36, 0), (9, 0), (4, 3))
    phu(b, l, "go_ngang", 4, 0, 10, "go")
    b.muc(l)
    b.B(2, 16, 42, 4, "#e8b478")
    b.B(19, 21, 8, 8, "#ffd24d", "#8a5a1c")
    b.R(22, 24, 2, 3, "#8a5a1c")
    D["v/thung"], _ = b.xong(23) if False else (b.a, 0)
    b = Nha(56, 66, m, 4)  # the well under its own roof
    G = 62
    b.B(8, G - 48, 5, 40, GO[1], "#6b3a2c")
    b.B(43, G - 48, 5, 40, GO[1], "#6b3a2c")
    b.B(10, G - 34, 36, 4, GO[2], "#4c2c28")
    b.B(23, G - 35, 11, 6, "#e0c890", "#6b4a2c")
    b.R(28, G - 29, 1, 9, "#e0c890")
    b.B(23, G - 22, 11, 8, "#c98a50", "#5a352c")
    b.R(24, G - 19, 9, 1, "#8a8a9c")
    o_ = ((b.xx - 27.5) / 23.0) ** 2 + ((b.yy - G + 13) / 7.5) ** 2
    body = ((np.abs(b.xx - 27.5) <= 23) & (b.yy >= G - 13) & (b.yy <= G - 4)) | (((b.xx - 27.5) / 23.0) ** 2 + ((b.yy - G + 5) / 7.5) ** 2 <= 1)
    keep = b.a.copy()
    b.put(nb(body) | body, "#4c4058")
    phu(b, body, "da", 0, 0, 60, ("#e4e0dc", "#c0b8b8", "#8c8490"))
    b.put((o_ <= 1), "#d8d0cc")
    b.put((o_ <= 0.62), "#4c4058")
    b.put((o_ <= 0.55), "#2c6c98")
    b.put((o_ <= 0.55) & (b.yy > G - 12), "#58b4dc")
    z = (keep[..., 3] > 0) & (b.yy < G - 13)
    b.a[z] = keep[z]
    if m != 3:
        tan(b, body & (noise(b.h, b.w, 7, 3, 2) > 0.80), "xanh", (), 0, 4)
    mai_truoc(b, 1, 55, G - 60, G - 43, "xanh", "vay", 10)
    D["v/gieng"], _ = b.xong(28)
    b = Nha(60, 128, m, 5)  # the silo
    G = 124
    for y in range(G - 92, G):
        b.R(7, y, 46, 1, INK1)
    phu(b, b.o(8, G - 92, 44, 90), "da_ong" if False else "go", 8, G - 92, 90, ("#f4e4d0", "#dcc4b0", "#a88c88"))
    for y in range(G - 82, G - 4, 17):
        b.B(6, y, 48, 5, "#b8a4a8", "#5c4c60")
        b.R(7, y + 1, 46, 1, "#e8dcdc")
    b.toi(b.o(42, G - 92, 11, 92), 0.22)
    b.sang(b.o(12, G - 92, 5, 92), 0.4)
    d_ = ((b.xx - 29.5) / 27.0) ** 2 + ((b.yy - G + 90) / 26.0) ** 2 <= 1
    d_ &= b.yy < G - 88
    lop(b, d_, "xanh", b.xx + (b.xx - 30) * (b.yy - G + 116) // 40, b.yy, "vay")
    b.toi(d_ & (b.xx > 42), 0.2)
    b.muc(d_)
    b.B(3, G - 90, 54, 5, "#fff0dc")
    b.B(27, G - 122, 6, 8, "#ffd24d", "#8a5a1c")
    b.B(19, G - 30, 22, 30, "#cc5448")
    for i in range(28):
        b.R(20 + i * 18 // 28, G - 29 + i, 2, 1, "#fff0dc")
        b.R(38 - i * 18 // 28, G - 29 + i, 2, 1, "#fff0dc")
    b.R(20, G - 29, 20, 2, "#fff0dc")
    for y in range(G - 84, G - 32, 6):  # ladder
        b.R(26, y, 8, 1, "#5c4c60")
    b.R(26, G - 86, 1, 54, "#5c4c60")
    b.R(33, G - 86, 1, 54, "#5c4c60")
    D["v/kho_rom"], _ = b.xong(30)
    b = Nha(58, 66, m, 6)  # a haystack round its pole
    G = 62
    q = b.da_giac((29, 6), (40, 22), (52, 44), (53, G - 2), (5, G - 2), (6, 44), (18, 22)) | ((((b.xx - 29) / 25) ** 2 + ((b.yy - G + 8) / 10) ** 2) <= 1)
    lop(b, q, "rom", (b.xx - 29) * 40 // np.maximum(8, b.yy - 2) + 60, b.yy + (np.abs(b.xx - 29) * 0.25).astype(int), "rom")
    b.toi(q & (b.xx - 29 > (b.yy - 6) * 0.22 + 4), 0.18)
    b.muc(q)
    b.B(27, 0, 4, 9, GO[1], "#6b3a2c")
    h_ = np.hypot((b.xx - 24) / 1.0, (b.yy - G + 8)) <= 7
    b.put(h_ & q, ROM[3])
    b.put((np.hypot((b.xx - 24), (b.yy - G + 7)) <= 5) & q, "#6b4424")
    D["v/dong_rom"], _ = (b.a, 0) if m != 3 else (b.tuyet() or b.a, 0)
    return D


if __name__ == "__main__":
    mua = int(sys.argv[1]) if len(sys.argv) > 1 else 0
    keep = dict(NHA_MOI)
    NHA_MOI.clear()
    for lv in range(4):
        NHA_MOI[f"nha_minh{lv}"] = lambda m, lv=lv: nha_minh(lv, ["do", "do", "do", "do"][lv], m)
    for n, a in do_trai(mua).items():
        NHA_MOI[n] = lambda m, a=a: (a, a.shape[1] // 2)
    for n in ("chuong_ga", "chuong_ga_lon", "chuong_bo", "chuong_bo_lon", "chuong_ngua", "nha_kinh", "nha_kinh_vo", "cua_mo", "dinh_lang", "den_lang", "nha_hao", "cong_lang", "thuy_dinh", "rap_hat", "hai_dang"):
        NHA_MOI[n] = keep[n]
    ve(sys.argv[2:] or None, mua, "/tmp/nha_lon.png")
