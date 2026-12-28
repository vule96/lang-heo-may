"""Trees and bushes with leaves one can see: crowns built of tufts, each lit from the upper left, in four seasons.
CAY_MOI[name] = sprite for names like cay_xanh0.2 (kind, number, season)."""

from bo_nha import *

CAY_MOI = {}
# light, base, shade, deep, line
LA5 = dict(
    xanh=[("#b4e868", "#74c44c", "#469c44", "#2a7440", "#184a34"), ("#98d854", "#58b044", "#348c3e", "#20663a", "#123f2c"), ("#ffd870", "#f0a040", "#cc6c30", "#94442c", "#582a28"), ("#ffffff", "#e8f0fa", "#b4c8e2", "#7c96c0", "#48608c")],
    non=[("#dcf488", "#a4d858", "#70b04a", "#448444", "#285838"), ("#bce870", "#80c84c", "#50a042", "#2f783e", "#1c4e32"), ("#fff094", "#fcc84c", "#e09838", "#a8682e", "#68402c"), ("#ffffff", "#f0f5fc", "#c4d4ea", "#8ea6cc", "#566e98")],
    dam=[("#88cc58", "#4ca048", "#2c7c42", "#1c5a3c", "#0f3a2c"), ("#74bc50", "#3c9042", "#246c3c", "#164e34", "#0c3226"), ("#f0a058", "#d8703c", "#a84c34", "#74342e", "#442224"), ("#ffffff", "#e0eaf6", "#a4bad8", "#6c86b2", "#405680")],
    dao=[("#fff4f6", "#ffd0dc", "#f8a0bc", "#d87098", "#8c3c64"), ("#b4e464", "#70bc4c", "#409444", "#286e3e", "#184832"), ("#f8cc78", "#e09448", "#b46438", "#7c402e", "#4c2828"), ("#ffffff", "#f2f2fa", "#d0cee6", "#968fc0", "#5c5688")],
    phuong=[("#a8e060", "#64b848", "#3c9040", "#246c3c", "#144630"), ("#ffb078", "#f4603c", "#d03834", "#8c2838", "#54202c"), ("#e8d868", "#b8a844", "#847c38", "#585830", "#383c24"), ("#ffffff", "#e8f0fa", "#b4c8e2", "#7c96c0", "#48608c")],
    lang=[("#e4c4f4", "#bc8ce0", "#8c60bc", "#604090", "#3c285c"), ("#d8b4f0", "#ac7cd8", "#7c54b0", "#543888", "#342456"), ("#f0c070", "#d08c44", "#a06036", "#703e2e", "#442828"), ("#ffffff", "#f0eefa", "#ccc4e6", "#9088bc", "#544e84")],
    lieu=[("#d4f080", "#a0d458", "#70ac48", "#488040", "#2c5834"), ("#b8e468", "#80c04c", "#549840", "#36703a", "#20482c"), ("#f8e078", "#dcb84c", "#b08c3c", "#7c6032", "#4c3c28"), ("#ffffff", "#e8f0f8", "#b8cce0", "#8098bc", "#4c6488")],
    thong=[("#78c868", "#3f9854", "#2a7048", "#1a5040", "#0e3430"), ("#6cbc60", "#368c4c", "#246844", "#174a3a", "#0c302c"), ("#74bc64", "#3a8e4e", "#266a44", "#184c3a", "#0d322c"), ("#ffffff", "#c8e4dc", "#5c9c84", "#2c6856", "#16423a")],
    trang=[("#ffffff", "#fff4d8", "#f0dca8", "#c4ac74", "#7c6844"), ("#98d854", "#58b044", "#348c3e", "#20663a", "#123f2c"), ("#e0d060", "#b0a040", "#7c7834", "#54562c", "#343a22"), ("#ffffff", "#e8f0fa", "#b4c8e2", "#7c96c0", "#48608c")],
)
VO_CAY = ("#d8a070", "#b07848", "#7c4c34", "#4a2c28")
TOP_LA = 0


def chum_la(a, pal, x, y, r, seed, sang=0.0):
    """One tuft: a scalloped blob, its leaves showing as light and dark flecks."""
    h, w = a.shape[:2]
    R = int(r + 3)
    x0, x1, y0, y1 = max(0, int(x) - R), min(w, int(x) + R + 1), max(0, int(y) - R), min(h, int(y) + R + 1)
    if x1 <= x0 or y1 <= y0:
        return
    yy, xx = np.mgrid[y0:y1, x0:x1].astype(float)
    dx, dy = xx - x, (yy - y) * 1.12
    an = np.arctan2(dy, dx)
    q = np.hypot(dx, dy)
    rim = r + 0.9 * np.sin(an * 7 + seed) + 0.5 * np.sin(an * 11 + seed * 2)
    m = q <= rim
    k = RAND[((xx * 7 + yy * 13 + seed * 5).astype(int) * 3) % 4099]
    l = -dx / r * 0.42 - dy / r * 0.62 + (k - 0.5) * 0.52 + sang
    # leaf-shaped flecks: short diagonals
    f = ((xx.astype(int) + 2 * yy.astype(int) + seed) % 6) < 2
    l = l + np.where(f, 0.16, -0.05)
    t = 3 - np.digitize(l, (-0.36, 0.10, 0.56))
    s = a[y0:y1, x0:x1]
    for i in range(4):
        put(s, m & (t == i), pal[i])
    e = m & (q > rim - 1.1) & (dy > r * 0.1)
    put(s, e, pal[3])
    e = m & (q > rim - 0.9) & (dy > r * 0.45)
    put(s, e, pal[4])


def than(a, cx, y0, y1, w, re=True, nghieng=0.0, vo=VO_CAY):
    """A trunk with roots gripping the ground."""
    h = a.shape[0]
    for y in range(int(y0), int(y1)):
        f = (y - y0) / max(1, y1 - y0)
        hw = w / 2 + (max(0, f - 0.70) * w * 1.7 if re else 0)
        c = cx + nghieng * (1 - f)
        L, R = int(round(c - hw)), int(round(c + hw))
        if y >= h:
            break
        a[y, max(0, L) : R + 1] = (*C(vo[1]), 255)
        a[y, max(0, L) : max(0, L) + max(1, int(w * 0.28))] = (*C(vo[0]), 255)
        a[y, R - max(1, int(w * 0.3)) + 1 : R + 1] = (*C(vo[2]), 255)
        if (y * 5 + int(cx)) % 7 < 3:
            a[y, int(c)] = (*C(vo[2]), 255)
    m = a[..., 3] > 0
    put(a, nb(m) & ~m, vo[3])


def cay_tron(kind, m, seed=1, w=54, h=62, cao=0.36, tw=8, day=1.0, qua=None, bet=0.92):
    """Round-headed tree. cao = share of the height the trunk shows."""
    a = np.zeros((h, w, 4), np.uint8)
    pal = LA5[kind][m]
    r = rng(seed * 101 + 7)
    cx = w / 2 - 0.5
    H = h * (1 - cao) + 6
    than(a, cx, H * 0.72, h - 1, tw)
    cy = H / 2
    rx, ry = w / 2 - 8.5, H / 2 - 8
    cy += 1
    P_ = []
    n = int(15 * day * (w * H) / (54 * 46))
    for ring, k in ((1.0, 0.62), (0.62, 0.42), (0.2, 0.2)):
        c = max(3, int(n * k))
        for i in range(c):
            an = (i + r.random() * 0.5) / c * 2 * math.pi
            P_.append((cx + rx * ring * math.cos(an), cy + ry * ring * math.sin(an) * (1 if math.sin(an) < 0 else bet), 0))
    P_.sort(key=lambda p: p[1])
    R = max(6.0, min(w, H) * 0.175)
    for i, (x, y, _) in enumerate(P_):
        s = 0.30 - 0.62 * (y - (cy - ry)) / (2 * ry) - 0.20 * (x - cx) / rx
        chum_la(a, pal, x, y, R * (0.92 + 0.24 * r.random()), seed * 13 + i * 7, s)
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, pal[4])
    if qua and m in qua[1]:
        q = r.integers(0, 1 << 20, 40)
        k = 0
        for v in q:
            x, y = int(8 + v % (w - 16)), int(8 + (v // 64) % max(1, int(H - 16)))
            if a[y, x, 3] and a[y + 3, x, 3] and k < qua[2]:
                k += 1
                a[y - 1 : y + 4, x : x + 3] = (*C(pal[4]), 255)
                a[y : y + 3, x - 1 : x + 4] = (*C(pal[4]), 255)
                a[y : y + 3, x : x + 3] = (*C(qua[0]), 255)
                a[y, x] = (*C(tone_k(qua[0], 0.6)), 255)
    return a


def cay_nhon(m, seed=1, w=52, h=78, kind="thong"):
    """Mountain pine: skirts of needles, each hanging over the next."""
    a = np.zeros((h, w, 4), np.uint8)
    pal = LA5[kind][m]
    r = rng(seed + 40)
    cx = w / 2 - 0.5
    than(a, cx, h - 18, h - 1, 7)
    n = 5 if h > 66 else 4
    for i in range(n):  # from the lowest up, so that upper skirts lie on top
        i = n - 1 - i
        y0 = 2 + i * (h - 26) / n
        rad = (w / 2 - 2) * (0.34 + 0.66 * (i + 1) / n)
        H_ = (h - 26) / n * 1.75
        yy, xx = np.mgrid[0:h, 0:w].astype(float)
        t = (yy - y0) / H_
        hw = rad * np.clip(t, 0, 1) ** 0.72 + 0.8
        jag = 3.2 * np.abs(((xx - cx + 40) % 7) - 3.5) / 3.5 + 1.4 * np.sin(xx * 0.9 + i)
        droop = np.abs(xx - cx) / rad * 3.0
        q = (np.abs(xx - cx) <= hw) & (yy >= y0) & (yy < y0 + H_ - jag + droop - 2)
        k = RAND[((xx * 5 + yy * 11 + i * 50).astype(int) * 7) % 4099]
        f = ((np.abs(xx - cx) * 1.0 + yy * 1.6).astype(int) % 5) < 2
        l = 0.9 - t * 0.95 - (xx - cx) / rad * 0.42 + (k - 0.5) * 0.42 + np.where(f, 0.14, -0.10)
        tt = 3 - np.digitize(l, (0.10, 0.44, 0.84))
        for v in range(4):
            put(a, q & (tt == v), pal[v])
        low = q & ~np.vstack([q[2:], np.zeros((2, w), bool)])
        put(a, low, pal[3])
        put(a, q & ~np.vstack([q[1:], np.zeros((1, w), bool)]), pal[4])
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, pal[4])
    if m == 3:
        a = tang_tuyet(a, 3, seed)
    return a


def bui_tron(kind, m, seed, w, h, hoa=(), day=0.5):
    """A round bush sitting on the ground; hoa = colours of its flowers for this season."""
    a = np.zeros((h, w, 4), np.uint8)
    pal = LA5[kind][m]
    r = rng(seed + 5)
    n = max(5, w * h // 60)
    P_ = []
    for i in range(n):
        an = i / n * 2 * math.pi
        k = 1 if i % 3 else 0.35
        P_.append((w / 2 - 0.5 + (w / 2 - 5) * k * math.cos(an), h / 2 + (h / 2 - 5) * k * math.sin(an)))
    P_.sort(key=lambda p: p[1])
    R = min(w, h) * 0.27 + 0.6
    for i, (x, y) in enumerate(P_):
        chum_la(a, pal, x, y, R, seed * 17 + i * 5, 0.26 - 0.6 * y / h - 0.16 * (x / w - 0.5))
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, pal[4])
    if hoa:
        ys, xs = np.nonzero(z & (cv2.distanceTransform(z.astype(np.uint8), cv2.DIST_L2, 3) > 2.4))
        for i in r.integers(0, max(1, len(ys)), int(w * h / 62 * day * 2)):
            hoa_nho(a, xs[i], ys[i], hoa[int(r.integers(len(hoa)))])
    return a


def hoa_nho(a, x, y, c, nhuy="#ffe27a"):
    """A flower of five pixels with a dark side."""
    h, w = a.shape[:2]
    if not (1 < x < w - 2 and 1 < y < h - 2):
        return
    d = tone_k(c, -0.28)
    for dx, dy, q in ((0, -1, c), (-1, 0, c), (1, 0, d), (0, 1, d)):
        a[y + dy, x + dx] = (*C(q), 255)
    a[y, x] = (*C(nhuy if c != "#ffd24d" else "#e08a30"), 255)


def cay_lieu(m, seed=1, w=72, h=78):
    """Weeping willow for the water's edge."""
    a = np.zeros((h, w, 4), np.uint8)
    pal = LA5["lieu"][m]
    cx = w / 2 - 0.5
    than(a, cx, 26, h - 1, 9, True, 4)
    r = rng(seed)
    for i in range(13):
        an = i / 13 * 2 * math.pi
        chum_la(a, pal, cx + 20 * math.cos(an), 20 + 10 * math.sin(an), 11, seed + i * 9, 0.2 - 0.3 * math.sin(an))
    for i in range(46):  # hanging switches
        x = 3 + i * (w - 6) / 45
        u = abs(x - cx) / (w / 2)
        y0 = 12 + 10 * u**2
        n = int(26 + 20 * u + r.integers(-7, 8))
        for j in range(n):
            y = int(y0 + j)
            X = int(x + 1.6 * math.sin(j * 0.18 + i) * (j / n) + (x - cx) * 0.05 * j / n)
            if 1 <= X < w - 3 and y < h - 5:
                c = pal[0 if (j + i) % 5 == 0 else 1 if (j * 3 + i) % 7 < 4 else 2]
                a[y, X] = (*C(c), 255)
                a[y, X + 1] = (*C(pal[2 if (j + i) % 3 else 3]), 255)
        yb = min(h - 6, int(y0 + n))
        a[yb, min(w - 2, int(X))] = (*C(pal[4]), 255)
    z = a[..., 3] > 0
    put(a, nb(z) & ~z & (np.mgrid[0:h, 0:w][0] < 24), pal[4])
    if m == 3:
        a = tang_tuyet(a, 3, 3)
    return a


def cay_cau(m, seed=1, h=92, w=44):
    """Areca palm: a straight grey stem, a tuft of fronds, betel nuts."""
    a = np.zeros((h, w, 4), np.uint8)
    cx = w // 2
    for y in range(26, h - 1):
        c = ("#c8c0a8", "#a89c84", "#7c705c")
        a[y, cx - 2 : cx + 3] = (*C(c[1]), 255)
        a[y, cx - 2] = (*C(c[0]), 255)
        a[y, cx + 2] = (*C(c[2]), 255)
        if (y - 26) % 7 == 0:
            a[y, cx - 2 : cx + 3] = (*C(c[2]), 255)
    a[17:29, cx - 2 : cx + 3] = (*C("#78b84c"), 255)
    a[17:29, cx + 1 : cx + 3] = (*C("#4c8c3c"), 255)
    pal = LA5["xanh" if m != 2 else "non"][m if m != 2 else 0]
    yy, xx = np.mgrid[0:h, 0:w]
    for ang, n in ((-168, 20), (-145, 20), (-118, 17), (-90, 15), (-62, 17), (-35, 20), (-12, 20)):
        g = np.zeros((h, w), bool)
        for i in range(n * 2):
            t = i / (n * 2 - 1)
            q = math.radians(ang)
            x, y = cx + math.cos(q) * n * t, 17 + math.sin(q) * n * t * 0.85 + 13 * t * t
            th = 3.4 * math.sin(min(1, t * 1.1 + 0.15) * math.pi) + 0.6
            g |= (np.abs(xx - x) <= 0.9) & (np.abs(yy - y) <= th)
        put(a, nb(g) & ~g, pal[4])
        put(a, g, pal[1])
        put(a, g & ((xx + yy) % 3 == 0), pal[2])
        put(a, g & ~np.vstack([np.zeros((1, w), bool), g[:-1]]), pal[0])
    for x, y in ((cx - 5, 27), (cx - 3, 30), (cx + 3, 28), (cx + 5, 31), (cx - 6, 31), (cx + 4, 33)):
        a[y : y + 3, x : x + 3] = (*C("#e08c3c" if m != 0 else "#84b848"), 255)
        a[y, x] = (*C("#ffd078" if m != 0 else "#cce888"), 255)
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, "#3c342c")
    return tang_tuyet(a, 2, 4) if m == 3 else a


def bui_chuoi(m, seed=1, w=64, h=70):
    """A clump of bananas with one purple flower."""
    a = np.zeros((h, w, 4), np.uint8)
    pal = LA5["non" if m == 0 else "xanh"][m if m != 2 else 0]
    yy, xx = np.mgrid[0:h, 0:w]
    r = rng(seed)
    for cx, y0, s in ((18, 30, 0.8), (46, 28, 0.82), (31, 20, 1.0)):
        for y in range(y0, h - 1):
            f = (y - y0) / (h - y0)
            hw = 2.6 + 2.0 * f
            L, R = int(cx - hw), int(cx + hw)
            a[y, L : R + 1] = (*C("#a4c468"), 255)
            a[y, L] = (*C("#d4e898"), 255)
            a[y, R - 1 : R + 1] = (*C("#6c8c48"), 255)
            a[y, L - 1] = a[y, R + 1] = (*C("#38502c"), 255)
        for ang, n in ((-170, 22), (-140, 24), (-105, 21), (-72, 22), (-38, 24), (-8, 21)):
            n = int(n * s)
            g = np.zeros((h, w), bool)
            mid = np.zeros((h, w), bool)
            for i in range(n * 2):
                t = i / (n * 2 - 1)
                q = math.radians(ang)
                x, y = cx + math.cos(q) * n * t, y0 + 2 + math.sin(q) * n * t * 0.95 + 15 * t * t
                th = 5.4 * math.sin(min(1, t * 0.95 + 0.10) * math.pi) + 0.7
                g |= (np.abs(xx - x) <= 1.0) & (np.abs(yy - y) <= th)
                mid |= (np.abs(xx - x) <= 0.6) & (np.abs(yy - y) <= 0.6)
            put(a, nb(g) & ~g, pal[4])
            put(a, g, pal[1])
            put(a, g & ((xx - yy + int(ang)) % 6 == 0), pal[2])
            put(a, g & sh(~g, 0, -1, False), pal[2])
            put(a, g & sh(~g, 0, 1, False), pal[0])
            put(a, mid & g, "#ecf4a8" if m != 3 else "#ffffff")
    if m != 3:
        for i, (x, y) in enumerate(((37, 34), (39, 37), (36, 38), (40, 41), (37, 42))):
            a[y : y + 4, x : x + 3] = (*C("#f8d850" if m else "#a4d058"), 255)
            a[y : y + 4, x + 2] = (*C("#c89c30" if m else "#6c9840"), 255)
        a[46:53, 38:42] = (*C("#8c3c6c"), 255)
        a[46:51, 38] = (*C("#c06c98"), 255)
        a[53, 39:41] = (*C("#5c2448"), 255)
    z = a[..., 3] > 0
    put(a, nb(z) & ~z, "#2c4428")
    return tang_tuyet(a, 2, 5) if m == 3 else a


def cay_da_moi(m, w=176, h=150, seed=3):
    """The old banyan: a crown as wide as a yard, many trunks grown together, roots let down like curtains."""
    a = np.zeros((h, w, 4), np.uint8)
    pal = LA5["dam"][m if m != 2 else 0]
    cx = w / 2 - 0.5
    r = rng(seed)
    yy, xx = np.mgrid[0:h, 0:w].astype(float)
    t = np.clip((yy - h * 0.48) / (h * 0.52), 0, 1)
    g = np.zeros((h, w), bool)
    for dx, q, s_ in ((0, 13, 1), (-20, 7, -0.5), (19, 8, 0.6), (-38, 3.4, -0.3), (39, 3.8, 0.3), (-54, 2.4, 0.2), (55, 2.6, -0.2)):
        g |= (np.abs(xx - cx - dx - s_ * 9 * np.sin(t * 2.2)) < q * (1 + 0.95 * np.clip(t - 0.72, 0, 1) * 2.6)) & (yy > h * 0.42) & (yy < h - 3 - abs(dx) * 0.09)
    put(a, g, "#b08054")
    k = noise(h, w, 5, seed, 1) * 0.6 + RAND[(xx + 1.6 * np.sin(yy / 9)).astype(int) * 7 % 4099] * 0.6
    ld = np.zeros((h, w))  # light from the left on every trunk
    for y in range(h):
        x0 = None
        for x in range(w):
            if g[y, x]:
                x0 = x if x0 is None else x0
                ld[y, x] = x - x0
            else:
                x0 = None
    rd = ld[:, ::-1] * 0
    put(a, g & (k < 0.42), "#8f6242")
    put(a, g & (k > 0.84), "#cc9c6c")
    put(a, g & (ld < 2), "#dcb488")
    rr_ = g & ~(sh(g, -1, 0) & sh(g, -2, 0) & sh(g, -3, 0))
    put(a, rr_, "#7a5038")
    put(a, g & (yy < h * 0.64) & ((xx + yy) % 2 == 0), "#7a5038")
    put(a, g & (yy < h * 0.58), "#6c4632")
    put(a, nb(g) & ~g, "#42282a")
    for _ in range(44):  # aerial roots
        x, y, n = int(r.integers(14, w - 14)), int(h * 0.50), int(r.integers(8, 34))
        a[y : y + n, x] = (*C("#8a6a48"), 255)
        if r.random() < 0.4:
            a[y : y + n - 3, x + 1] = (*C("#b89468"), 255)
    P_ = []
    H = h * 0.70
    for ring, n in ((1.0, 24), (0.74, 18), (0.46, 12), (0.18, 6)):
        for i in range(n):
            an = (i + r.random() * 0.6) / n * 2 * math.pi
            sy = math.sin(an)
            P_.append((cx + (w / 2 - 15) * ring * math.cos(an), H / 2 + 2 + (H / 2 - 13) * ring * sy * (1 if sy < 0 else 0.86)))
    P_.sort(key=lambda p: p[1])
    for i, (x, y) in enumerate(P_):
        chum_la(a, pal, x, y, 13.5 * (0.9 + 0.25 * r.random()), seed * 13 + i * 7, 0.34 - 0.74 * y / H - 0.16 * (x - cx) / (w / 2))
    z = a[..., 3] > 0
    put(a, nb(z) & ~z & (yy < H + 6), pal[4])
    return a


def lap_cay():
    for m in range(4):
        for i, sd in enumerate((1, 12, 15)):
            CAY_MOI[f"cay_xanh{i}.{m}"] = cay_tron("xanh", m, sd, 56 + (i % 3) * 3 - 3, 64 + (i % 2) * 4)
            CAY_MOI[f"cay_non{i}.{m}"] = cay_tron("non", m, sd + 3, 52 + (i % 3) * 3 - 3, 60 + (i % 2) * 4)
            CAY_MOI[f"cay_dam{i}.{m}"] = cay_tron("dam", m, sd + 5, 60 + (i % 3) * 3 - 3, 70 + (i % 2) * 4)
        for i, sd in enumerate((2, 7)):
            CAY_MOI[f"cay_dao{i}.{m}"] = cay_tron("dao", m, sd, 58 + i * 6, 62 + i * 4, 0.34)
        CAY_MOI[f"cay_phuong.{m}"] = cay_tron("phuong", m, 9, 84, 72, 0.40, 9, 1.0, None, 0.6)
        CAY_MOI[f"cay_lang.{m}"] = cay_tron("lang", m, 11, 60, 70, 0.36)
        CAY_MOI[f"cay_dai.{m}"] = cay_tron("trang", m, 13, 58, 58, 0.36)
        CAY_MOI[f"cay_khe.{m}"] = cay_tron("xanh", m, 21, 60, 62, 0.34, 8, 1.0, ("#ffd24d", (1, 2), 9))
        CAY_MOI[f"cay_hong.{m}"] = cay_tron("dam", m, 23, 58, 62, 0.34, 8, 1.0, ("#ff8a3c", (2,), 11))
        CAY_MOI[f"cay_da.{m}"] = cay_da_moi(m) if m != 3 else tang_tuyet(cay_da_moi(3), 3, 2)
        CAY_MOI[f"cay_lieu.{m}"] = cay_lieu(m)
        CAY_MOI[f"cay_cau.{m}"] = cay_cau(m)
        CAY_MOI[f"cay_chuoi.{m}"] = bui_chuoi(m)
        CAY_MOI[f"cay_thong0.{m}"] = cay_nhon(m, 1, 54, 82)
        CAY_MOI[f"cay_thong1.{m}"] = cay_nhon(m, 2, 46, 68)
        CAY_MOI[f"bui0.{m}"] = bui_tron("xanh", m, 2, 30, 22)
        CAY_MOI[f"bui1.{m}"] = bui_tron("non", m, 5, 26, 20)
        CAY_MOI[f"bui2.{m}"] = bui_tron("dam", m, 8, 36, 26)
        cam = [("#8cacf4", "#b4c8ff", "#c8a4f0"), ("#8cacf4", "#f49cc4", "#c8a4f0"), ("#a4b4c8", "#c8b4c4"), ()][m]
        CAY_MOI[f"bui_cam.{m}"] = bui_tron("xanh", m, 11, 30, 24, cam, 1.5)  # hydrangea
        hong = [("#ff7c9c", "#ffb4c8", "#ffffff"), ("#ff6a54", "#ffa078"), ("#f0963c", "#ffd24d"), ("#e8384c", "#ff6478")][m]
        CAY_MOI[f"bui_hong.{m}"] = bui_tron("dam", m if m != 3 else 0, 14, 28, 23, hong, 1.0)  # roses, camellias in winter
        CAY_MOI[f"bui_vang.{m}"] = bui_tron("non", m, 17, 28, 20, [("#ffd24d", "#fff0a0"), ("#ffd24d", "#ffa83c"), ("#ffb03c", "#f07c3c"), ()][m], 1.0)


lap_cay()

if __name__ == "__main__":
    m = int(sys.argv[1]) if len(sys.argv) > 1 else 0
    p = Pix(w=900, h=330)
    co(p, 5)
    x = y = 6
    hh = 0
    for n, a in CAY_MOI.items():
        if not n.endswith(f".{m}"):
            continue
        h, w = a.shape[:2]
        if x + w > 890:
            x, y, hh = 6, y + hh + 6, 0
        p.oval(x + w // 2, y + h - 3, int(w * 0.36), 6, col="#1c3a3c", k=0.32)
        p.blit(a, x, y)
        x += w + 6
        hh = max(hh, h)
    cv2.imwrite("/tmp/cay_dep.png", cv2.resize(p.a, None, fx=2, fy=2, interpolation=cv2.INTER_NEAREST)[..., ::-1])
