"""What the outdoor ground is made of: grass, tall grass, lanes of brick, earth and stone, yards, water, boulders. Nothing is flat:
every surface has its own grain. Colours that change with the seasons stand in DOI as (spring, summer, autumn, winter)."""

from e_env import *
from kit import noise

DOI = dict(
    # lawn
    co_l=("#98dc5c", "#84d04c", "#e0d678", "#ffffff"),
    co_b=("#80cc4c", "#6cc040", "#ccc05c", "#eef4fe"),
    co_d=("#6cbc44", "#58ac3a", "#b6a84a", "#dce7f7"),
    co_s=("#54a43c", "#449438", "#98903c", "#c2d2ea"),
    co_o=("#357c36", "#2c6e34", "#6c6a30", "#8ca4ca"),
    # tall grass
    ca_l=("#7ccc50", "#64bc44", "#d8c060", "#f6faff"),
    ca_b=("#56ae44", "#429e3c", "#b89c48", "#d4e2f4"),
    ca_d=("#3a8c3c", "#2c7c38", "#8c7c38", "#a8bfe0"),
    ca_o=("#256438", "#1f5834", "#5a5430", "#6d88b4"),
    # flowers in the lawn
    h_t=("#ffffff", "#fffbe0", "#fff0b8", "#f6faff"),
    h_v=("#ffd84c", "#ffe04c", "#f0a040", "#eef4fe"),
    h_h=("#f890b8", "#ff7c68", "#e87848", "#eef4fe"),
    h_x=("#8cacf4", "#b48cf0", "#c89058", "#eef4fe"),
    # fields of flowers: head and its shade
    hf_a=("#ff7cac", "#ff6858", "#f0a03c", "#f3f7ff"),
    hf_A=("#d84c84", "#cc3c40", "#c46c28", "#d3dff1"),
    hf_b=("#ffd860", "#ffc428", "#e87c40", "#f2f6ff"),
    hf_B=("#e0a030", "#dc8c18", "#b44c2c", "#d2def0"),
    hf_c=("#b890f4", "#9484f4", "#cc74a8", "#f1f5ff"),
    hf_C=("#8860c8", "#6454c4", "#984878", "#d1ddef"),
    hf_d=("#fff8f4", "#fff0f8", "#ffdca4", "#f0f4ff"),
    hf_D=("#e4c8d0", "#e8bcd4", "#dca464", "#d0dcee"),
    # earth
    da_l=("#f2d69a", "#f4d892", "#ecca90", "#f0eef2"),
    da_b=("#e4c07c", "#e6c274", "#dab272", "#dedde6"),
    da_d=("#cfa460", "#d0a65a", "#c29458", "#c6c6d4"),
    da_s=("#a87c44", "#a87c42", "#9a6e40", "#9a9cb4"),
    # brick lanes
    ga_l=("#f2b48c", "#f4b68a", "#e8a47c", "#f0e6e6"),
    ga_b=("#dc9068", "#de9266", "#d0825c", "#d8c4c4"),
    ga_d=("#c67850", "#c87a50", "#b86c48", "#c0a4a4"),
    ga_m=("#a45c40", "#a45c40", "#965438", "#9c8088"),
    # flagstones and kerbs
    lat_l=("#eee6d4", "#f0e8d2", "#e6dcc8", "#ffffff"),
    lat_b=("#d2c8b4", "#d4cab2", "#c8bca6", "#e2e6f0"),
    lat_d=("#b2a694", "#b2a692", "#a89a86", "#c0c6d8"),
    lat_m=("#7e8a5c", "#76865a", "#86805a", "#98a4bc"),
    # soil of beds
    do_l=("#c89060", "#c89060", "#bc8458", "#d8ccc8"),
    do_b=("#ac7248", "#ac7248", "#a06842", "#bcaca8"),
    do_d=("#8c5638", "#8c5638", "#825034", "#988884"),
    do_s=("#6c3e2c", "#6c3e2c", "#643a2a", "#746464"),
    # sand
    ct_l=("#fff2ca", "#fff4c8", "#f8eac4", "#fdfcfa"),
    ct_b=("#f6e0a8", "#f8e2a4", "#eed8a4", "#efeef0"),
    ct_d=("#e6c884", "#e8ca80", "#dcbe82", "#d6d8e0"),
    ct_s=("#c8a460", "#caa65c", "#bc9a60", "#b4b8c8"),
    # fresh water from the bank to the middle
    nu_f=("#d4f6f2", "#d8f8f0", "#d8f0ea", "#f0faff"),
    nu_1=("#8ce0dc", "#84e4dc", "#8cd4d0", "#b8dcec"),
    nu_2=("#60c8d8", "#58cce0", "#60b8c8", "#94c4e0"),
    nu_3=("#48b0d0", "#40b4dc", "#4a9ebc", "#78acd2"),
    nu_s=("#3484b0", "#3084b8", "#3a7ca0", "#5888b4"),
    # sea
    bi_1=("#80dcec", "#7ce4f0", "#7cd0e0", "#a4d4ea"),
    bi_2=("#58c0e8", "#50c8f0", "#54b0d8", "#80b8dc"),
    bi_3=("#409ede", "#38a4e8", "#4090cc", "#5e9ccc"),
    bi_4=("#3484cc", "#2c88d8", "#3678b8", "#4a84bc"),
)
MAU = {k: v[0] for k, v in DOI.items()}
MUA_NEN = [{}, {}, {}, {}]
for k_, v_4 in DOI.items():
    for i_ in (1, 2, 3):
        MUA_NEN[i_][v_4[0]] = v_4[i_]
GR.update(b=MAU["co_b"], l=MAU["co_l"], d=MAU["co_d"], D=MAU["co_s"], O=MAU["co_o"])

BAYER = (np.array([[0, 8, 2, 10], [12, 4, 14, 6], [3, 11, 1, 9], [15, 7, 13, 5]]) + 0.5) / 16


def bay(h, w):
    return np.tile(BAYER, (h // 4 + 1, w // 4 + 1))[:h, :w]


def dai(p, m, v, cols, thr, soft=0.08):
    """Bands of flat colour by a field v, running into each other as a dither."""
    q = v + (bay(*m.shape) - 0.5) * 2 * soft
    i = np.digitize(q, thr)
    for k, c in enumerate(cols):
        p.fill(m & (i == k), MAU.get(c, c))


def xa(m, cap=64):
    """How far inside the mask, in pixels."""
    return np.minimum(cv2.distanceTransform(m.astype(np.uint8), cv2.DIST_L2, 5), cap)


def ran(m, seed=1, k=5.0, fine=1.6):
    """The same shape with an edge as nature leaves it."""
    h, w = m.shape
    d = xa(m) - xa(~m)
    r = rng(seed)
    d += (noise(h, w, 22, seed, 2) - 0.5) * k + (r.random((h, w)) - 0.5) * fine
    q = (d > 0).astype(np.uint8)
    q = cv2.medianBlur(q, 3)
    return q > 0


def rai_net(p, m, seed, dens, marks):
    """Scatter little marks inside a mask: marks = [(weight, colour, ((dx, dy), ...)), ...]"""
    h, w = m.shape
    r = rng(seed)
    n = int(h * w / dens)
    ws = np.array([q[0] for q in marks], float)
    pick = r.choice(len(marks), n, p=ws / ws.sum())
    xs, ys = r.integers(2, w - 6, n), r.integers(2, h - 6, n)
    for k, (_, c, pts) in enumerate(marks):
        z = pick == k
        X, Y = xs[z], ys[z]
        ok = m[Y, X] & m[np.minimum(h - 1, Y + 3), np.minimum(w - 1, X + 4)] & m[Y, np.minimum(w - 1, X + 4)]
        X, Y = X[ok], Y[ok]
        for q in pts:
            cc = c
            if len(q) == 3:
                cc = q[2]
            p.a[Y + q[1], X + q[0]] = C(MAU.get(cc, cc))


NET_CO = [
    (5, "co_d", ((0, 0), (1, 1), (2, 1), (3, 0))),
    (5, "co_l", ((0, 1), (1, 0), (2, 0))),
    (4, "co_l", ((0, 0), (1, 1), (2, 2))),
    (4, "co_d", ((2, 0), (1, 1), (0, 2))),
    (3, "co_s", ((0, 0), (1, 1), (3, 1), (4, 0), (2, 2))),
    (2, "co_s", ((0, 1), (1, 2), (2, 0), (2, 1), (2, 2), (3, 2), (4, 1))),
]
NET_HOA = [
    (6, "h_t", ((1, 0), (0, 1), (2, 1), (1, 2), (1, 1, "h_v"), (1, 3, "co_s"))),
    (4, "h_v", ((0, 0), (1, 0), (0, 1), (1, 1), (0, 2, "co_s"))),
    (4, "h_h", ((1, 0), (0, 1), (2, 1), (1, 2), (1, 1, "h_t"), (1, 3, "co_s"))),
    (3, "h_x", ((0, 0), (2, 0), (1, 1), (0, 2), (2, 2), (1, 0, "h_t"))),
]


def co(p, seed=1, hoa=1.0):
    """The lawn: broad patches of light and shade, blades, and flowers that keep together in families."""
    h, w = p.h, p.w
    v = 0.5 * noise(h, w, 150, seed, 2) + 0.5 * noise(h, w, 34, seed + 1, 2)
    m = np.ones((h, w), bool)
    dai(p, m, v, ("co_d", "co_b", "co_l"), (0.30, 0.72), 0.12)
    rai_net(p, m, seed + 2, 62, NET_CO)
    if hoa:
        f = noise(h, w, 70, seed + 3, 2)
        rai_net(p, f > 0.80, seed + 4, 120 / hoa, NET_HOA)
        rai_net(p, m, seed + 5, 2600 / hoa, NET_HOA)


def co_cao(p, m, seed=1, luong=11):
    """Tall grass standing over the lawn, in waves that follow the edge of the field. -> the mask"""
    h, w = m.shape
    m = ran(m, seed, 4, 1.4)
    d = xa(m, 400)
    r = rng(seed)
    ph = d + (noise(h, w, 30, seed, 2) - 0.5) * 7
    v = 0.5 + 0.42 * np.sin(ph / luong * 2 * math.pi) + (noise(h, w, 9, seed + 1, 1) - 0.5) * 0.35
    dai(p, m, v, ("ca_o", "ca_d", "ca_b", "ca_l"), (0.14, 0.42, 0.86), 0.10)
    rai_net(p, m, seed + 3, 22, [(3, "ca_l", ((0, 1), (1, 0))), (4, "ca_d", ((0, 0), (0, 1), (1, 2))), (3, "ca_o", ((1, 0), (0, 1)))])
    p.fill(m & ~sh(m, 0, 2), MAU["ca_l"])
    lo = m & ~sh(m, 0, -3)
    p.fill(lo, MAU["ca_o"])
    p.fill(m & ~(sh(m, 1, 0) & sh(m, -1, 0)), MAU["ca_o"])
    dro = sh(m, 0, 3, False) & ~m
    p.fill(dro, MAU["co_s"])
    p.fill(nb(m) & ~m & ~dro, MAU["ca_d"])
    return m


def dong_hoa(p, m, mau="abcd", seed=1, bang_=3):
    """A field of flowers in rows, so many rows of each colour."""
    h, w = m.shape
    m = ran(m, seed, 3, 0.8)
    p.fill(m, MAU["ca_d"])
    rai_net(p, m, seed, 9, [(3, "ca_b", ((0, 0), (0, 1))), (2, "ca_l", ((0, 0),)), (2, "ca_o", ((0, 0), (1, 1)))])
    r = rng(seed)
    ys = np.nonzero(m.any(1))[0]
    j = 0
    for y in range(ys[0] + 4, ys[-1] - 1, 7):
        k = mau[(j // bang_) % len(mau)]
        x = int(r.integers(1, 5)) + (j % 2) * 3
        while x < w - 5:
            Y = y + int(r.integers(-1, 2))
            if 1 < Y < h - 4 and m[Y - 1, x] and m[min(h - 1, Y + 3), x + 3]:
                p.a[Y + 3 : Y + 5, x + 1] = C(MAU["ca_o"])
                p.a[Y : Y + 3, x : x + 4] = C(MAU["hf_" + k])
                p.a[Y + 3, x + 1 : x + 3] = C(MAU["hf_" + k.upper()])
                p.a[Y + 2, x] = p.a[Y + 2, x + 3] = C(MAU["hf_" + k.upper()])
                p.a[Y + 1, x + 1] = C(MAU["hf_d" if k != "d" else "hf_b"])
            x += int(r.integers(5, 8))
        j += 1
    p.fill(m & ~sh(m, 0, -2), MAU["ca_o"])
    p.fill(nb(m) & ~m, MAU["ca_d"])
    return m


def mep_co(p, m, seed=1, sau="co_o"):
    """Blades of the lawn hanging over the rim of whatever lies lower."""
    h, w = m.shape
    r = rng(seed)
    out = ~m
    for dx, dy, n in ((0, 1, 3), (0, -1, 2), (1, 0, 2), (-1, 0, 2)):
        e = m & sh(out, dx, dy, False)
        ys, xs = np.nonzero(e)
        if not len(ys):
            continue
        k = r.random(len(ys))
        for q in range(n):
            z = k > (0.25 + 0.27 * q)
            Y, X = ys[z] + dy * q, xs[z] + dx * q
            ok = (Y >= 0) & (Y < h) & (X >= 0) & (X < w)
            p.a[Y[ok], X[ok]] = C(MAU["co_s" if q == n - 1 else "co_d"])
    p.fill(nb(m) & ~m, MAU["co_s"])


def duong_dat(p, m, seed=1, mep=True):
    """A lane of beaten earth: darker towards the edges, worn light in the middle, pebbles."""
    h, w = m.shape
    m = ran(m, seed, 5, 1.8)
    d = xa(m)
    v = np.clip(d / 13, 0, 1) * 0.75 + noise(h, w, 24, seed + 1, 2) * 0.4
    dai(p, m, v, ("da_d", "da_b", "da_l"), (0.24, 0.84), 0.12)
    rai_net(
        p,
        m,
        seed + 2,
        90,
        [
            (6, "da_d", ((0, 0), (1, 0))),
            (4, "da_l", ((0, 0), (1, 0), (2, 0))),
            (2, "da_s", ((0, 1), (1, 1), (0, 0, "da_l"), (1, 0, "da_l"))),
            (1, "da_s", ((0, 2), (1, 2), (2, 2), (0, 1, "lat_b"), (1, 1, "lat_b"), (2, 1, "lat_d"), (1, 0, "lat_l"), (0, 0, "lat_l"))),
        ],
    )
    p.fill(m & ~sh(m, 0, 2), MAU["da_s"])
    p.fill(m & ~(sh(m, 1, 0) & sh(m, -1, 0) & sh(m, 0, -1)), MAU["da_d"])
    if mep:
        mep_co(p, m, seed + 3)
    return m


def gach(p, m, u=4):
    """Bricks on edge in a herringbone, as the old village lanes are laid."""
    h, w = m.shape
    yy, xx = np.mgrid[0:h, 0:w]
    X, Y = xx // u, yy // u
    k = (X - Y) % 4
    fx, fy = xx % u, yy % u
    ngang = k < 2
    bx = np.where(ngang, X - k, X)
    by = np.where(ngang, Y, np.where(k == 3, Y, Y - 1))
    tone = ((bx * 73 + by * 151 + (bx * by) % 7 * 31) % 17) / 17
    p.fill(m, MAU["ga_b"])
    p.fill(m & (tone < 0.28), MAU["ga_d"])
    p.fill(m & (tone > 0.76), MAU["ga_l"])
    top = np.where(ngang, fy == 0, (k == 3) & (fy == 0))
    left = np.where(ngang, (k == 0) & (fx == 0), fx == 0)
    hi = np.where(ngang, fy == 1, fx == 1) & (tone <= 0.76) & (tone >= 0.28)
    p.fill(m & hi & ((xx + yy) % 3 > 0), MAU["ga_l"])
    p.fill(m & (top | left), MAU["ga_m"])


def bo_via(p, m, rong=4):
    """Kerb of cut stones inside the rim of a mask, with a dark joint every few pixels."""
    h, w = m.shape
    yy, xx = np.mgrid[0:h, 0:w]
    d = xa(m)
    k = m & (d <= rong)
    p.fill(k, MAU["lat_b"])
    p.fill(m & (d <= 1.5), MAU["lat_l"])
    p.fill(k & (d > rong - 1), MAU["lat_d"])
    j = ((xx + yy) % 11 == 0) & k
    p.fill(j, MAU["lat_d"])
    p.fill(m & (d > rong) & (d <= rong + 1), MAU["ga_m"])
    p.fill(nb(m) & ~m, MAU["co_o"])


def duong_gach(p, m, seed=1):
    """Village lane: herringbone between two kerbs, tufts of grass here and there along them."""
    gach(p, m)
    bo_via(p, m)
    h, w = m.shape
    f = noise(h, w, 30, seed, 2)
    e = nb(nb(nb(m & (xa(m) <= 1.5)))) & (f > 0.66)
    rai_net(p, e, seed + 1, 14, [(3, "co_d", ((0, 1), (0, 0), (2, 0), (1, 1))), (2, "co_l", ((0, 0), (1, 1)))])
    return m


def lat_da(p, m, seed=1, co_=11, mep=True):
    """Flagstones with grass in the joints."""
    h, w = m.shape
    r = rng(seed)
    gx, gy = np.meshgrid(np.arange(-1, w // co_ + 2), np.arange(-1, h // co_ + 2))
    px = (gx + 0.5 + (r.random(gx.shape) - 0.5) * 0.7 + (gy % 2) * 0.5) * co_
    py = (gy + 0.5 + (r.random(gx.shape) - 0.5) * 0.6) * co_ * 0.86
    ys, xs = np.nonzero(m)
    if not len(ys):
        return m
    from scipy.spatial import cKDTree

    t = cKDTree(np.stack([px.ravel(), py.ravel() * 1.15], 1))
    dd, ii = t.query(np.stack([xs, ys * 1.15], 1), k=2)
    gap = dd[:, 1] - dd[:, 0]
    tone = r.random(px.size)[ii[:, 0]]
    col = np.where(tone[:, None] < 0.25, C(MAU["lat_d"]), np.where(tone[:, None] > 0.62, C(MAU["lat_l"]), C(MAU["lat_b"])))
    p.a[ys, xs] = col
    cx, cy = px.ravel()[ii[:, 0]], py.ravel()[ii[:, 0]]
    lit = (gap < 3.4) & ((xs - cx) + (ys - cy) < -2)
    p.a[ys[lit], xs[lit]] = C(MAU["lat_l"])
    dk_ = (gap < 3.0) & ((xs - cx) + (ys - cy) > 2)
    p.a[ys[dk_], xs[dk_]] = C(MAU["lat_d"])
    j = gap < 1.5
    p.a[ys[j], xs[j]] = C(MAU["lat_m"])
    if mep:
        mep_co(p, m, seed + 3)
    return m


def san_gach(p, m, o=12, vong=None, seed=1):
    """Yard of big square tiles, checked, with a border; vong = (x, y, r) a drum pattern laid into the middle."""
    h, w = m.shape
    yy, xx = np.mgrid[0:h, 0:w]
    X, Y = xx // o, yy // o
    q = (X + Y) % 2 == 0
    t = ((X * 57 + Y * 113) % 13) / 13
    p.fill(m, MAU["da_l"])
    p.fill(m & q, MAU["ga_l"])
    p.fill(m & (t < 0.2) & ~q, MAU["da_b"])
    p.fill(m & (t < 0.2) & q, MAU["ga_b"])
    p.fill(m & (((xx % o == 0) | (yy % o == 0))), MAU["ga_d"])
    p.fill(m & ((xx % o == 1) & (yy % o > 0) & (yy % o < o - 2)) & ((yy % 3) > 0), MAU["ct_l"])
    d = xa(m)
    p.fill(m & (d <= 15), MAU["ga_b"])
    b = m & (d > 5) & (d <= 13)
    p.fill(b, MAU["ga_l"])
    p.fill(b & (((xx + yy) // 5) % 2 == 0), MAU["ga_d"])
    p.fill(m & (d > 4) & (d <= 5), MAU["ga_m"])
    p.fill(m & (d > 13) & (d <= 14), MAU["ga_m"])
    bo_via(p, m)
    if vong:
        x, y, R = vong
        rr = np.hypot(xx - x, yy - y)
        an = np.arctan2(yy - y, xx - x)
        z = m & (rr <= R)
        p.fill(z, MAU["da_l"])
        for r0, r1, c in ((R - 2, R, "ga_m"), (R - 7, R - 2, "ga_b"), (R - 8, R - 7, "ga_m"), (R * 0.60, R * 0.60 + 1.4, "ga_m"), (R * 0.64 + 1, R * 0.7, "ga_b"), (R * 0.70, R * 0.70 + 1.2, "ga_m")):
            p.fill(m & (rr > r0) & (rr <= r1), MAU[c])
        zg = m & (rr > R - 7) & (rr <= R - 2) & (((an * 36 / math.pi) % 2) < 1)
        p.fill(zg, MAU["ga_l"])
        # petals of a lotus, sixteen of them
        a16 = np.abs(((an * 8 / math.pi) % 1) - 0.5) * 2
        pe = m & (rr > R * 0.72) & (rr < R - 9) & (a16 < np.sqrt(np.clip(1 - np.clip((rr - R * 0.72) / (R * 0.28 - 9), 0, 1) ** 1.6, 0, 1)))
        p.fill(pe, MAU["ga_l"])
        p.fill(pe & (a16 < 0.16), MAU["ga_b"])
        # a star in the middle, as on the old bronze drums
        k = 12
        a12 = np.abs(((an * k / 2 / math.pi) % 1) - 0.5) * 2
        st = m & (rr < R * 0.5 * (1 - a12 * 0.62))
        p.fill(m & (rr <= R * 0.58), MAU["da_b"])
        p.fill(st, MAU["ga_b"])
        p.fill(m & (rr < R * 0.5 * (1 - a12 * 0.62) - 3), MAU["ga_l"])
        p.fill(m & (rr < R * 0.13), MAU["ga_m"])
        p.fill(m & (rr < R * 0.13 - 1.5), MAU["ct_l"])
    return m


def san_dat(p, m, seed=1):
    """Swept earth in front of a house, no grass hanging in."""
    h, w = m.shape
    m = ran(m, seed, 4, 1.2)
    v = np.clip(xa(m) / 9, 0, 1) * 0.6 + noise(h, w, 20, seed + 1, 2) * 0.5
    dai(p, m, v, ("da_b", "da_l", "ct_l"), (0.28, 0.98), 0.14)
    rai_net(p, m, seed + 2, 110, [(4, "da_b", ((0, 0), (1, 0), (2, 0))), (2, "da_d", ((0, 0), (1, 0)))])
    p.fill(m & ~sh(m, 0, 1), MAU["da_d"])
    mep_co(p, m, seed + 3)
    return m


def dat_trong(p, m, seed=1, luong=8):
    """Tilled bed with ridges."""
    h, w = m.shape
    yy, xx = np.mgrid[0:h, 0:w]
    p.fill(m, MAU["do_b"])
    f = yy % luong
    p.fill(m & (f == 0), MAU["do_l"])
    p.fill(m & (f == 1) & ((xx // 3 + yy // luong) % 3 > 0), MAU["do_l"])
    p.fill(m & (f >= luong - 2), MAU["do_d"])
    rai_net(p, m, seed, 40, [(3, "do_d", ((0, 0), (1, 0))), (2, "do_l", ((0, 0), (1, 0)))])
    p.fill(m & ~sh(m, 0, 2), MAU["do_s"])
    p.fill(m & ~(sh(m, 1, 0) & sh(m, -1, 0) & sh(m, 0, -1)), MAU["do_s"])
    return m


# ---------------------------------------------------------------- boulders
DA = dict(
    xam=("#f0f0e6", "#cfd0c6", "#a6a8a2", "#7c7e80", "#565864", "#393848"),
    nau=("#f4e2c4", "#dabf98", "#b89672", "#927052", "#6a4e40", "#443230"),
    reu=("#dce8b0", "#b4c890", "#8ea074", "#6c7c60", "#4c5a50", "#333c40"),
    tim=("#ece6f4", "#c8c0d8", "#a098b8", "#787094", "#565070", "#383350"),
)


def tang(w, h, seed=1, k="xam", reu=0.0, vuong=2.6):
    """One boulder: lit from the upper left, cracked, sometimes mossy."""
    c = DA[k]
    W_, H_ = w + 2, h + 2
    a = np.zeros((H_, W_, 4), np.uint8)
    yy, xx = np.mgrid[0:H_, 0:W_].astype(float)
    r = rng(seed)
    u = (xx - (W_ - 1) / 2) / (w / 2)
    v = (yy - (H_ - 1) / 2) / (h / 2)
    an = np.arctan2(v, u)
    ph = r.random(3) * 6.28
    wob = 1 + 0.06 * np.sin(an * 3 + ph[0]) + 0.05 * np.sin(an * 5 + ph[1]) + 0.03 * np.sin(an * 9 + ph[2])
    e = (np.abs(u) ** vuong + np.abs(v) ** vuong) ** (1 / vuong) / wob
    m = e <= 1
    z = np.sqrt(np.clip(1 - e**2.2, 0, 1))
    l = -0.46 * u - 0.62 * v + 0.62 * z + (noise(H_, W_, max(4, w / 3), seed + 9, 2) - 0.5) * 0.5
    l = l + (bay(H_, W_) - 0.5) * 0.16
    t = 4 - np.digitize(l, (-0.30, 0.10, 0.48, 0.86))
    for i in range(5):
        put(a, m & (t == i), c[i])
    for _ in range(max(1, w * h // 160)):  # cracks
        x, y = int(r.integers(W_ // 4, max(W_ // 4 + 1, W_ * 3 // 4))), int(r.integers(H_ // 4, max(H_ // 4 + 1, H_ * 3 // 4)))
        for q in range(int(r.integers(3, 3 + max(2, w // 4)))):
            if 0 <= y < H_ - 1 and 0 <= x < W_ - 1 and m[y, x] and m[y + 1, x]:
                a[y, x, :3] = C(c[4])
                a[y + 1, x, :3] = C(c[1] if t[y, x] < 3 else c[2])
            x += 1
            y += int(r.integers(0, 2))
    if reu:
        g = m & (noise(H_, W_, 7, seed + 4, 2) + (0.5 - yy / H_) * 0.8 > 1 - reu)
        put(a, g, "#7ab04c")
        put(a, g & (t < 2), "#a0d060")
        put(a, g & ~sh(g, 0, -1), "#467c3c")
    put(a, nb(m) & ~m, c[5])
    return a


def dan(p, a, x, y):
    """Lay a sprite into the ground with its foot centre at pixel x,y."""
    h, w = a.shape[:2]
    p.blit(a, int(x - w // 2), int(y - h))


def vien(p, m, seed=1, k="xam", cach=11, lon=(7, 13), hut=0.0, khi=None):
    """Boulders along the rim of a mask, laid into the ground; hut = share of the rim left bare."""
    r = rng(seed)
    cs, _ = cv2.findContours(m.astype(np.uint8), cv2.RETR_LIST, cv2.CHAIN_APPROX_NONE)
    out = []
    h, w = m.shape
    f = noise(h, w, 60, seed + 5, 2)
    for c in cs:
        c = c[:, 0, :]
        if len(c) < 24:
            continue
        i = 0
        while i < len(c) - 4:
            x, y = c[i]
            s = int(r.integers(lon[0], lon[1] + 1))
            if 3 < x < w - 4 and 3 < y < h - 4 and f[y, x] >= hut and (khi is None or khi(x, y)):
                out.append((y, x, s, int(r.integers(1 << 20))))
            i += int(s * 0.9 + r.integers(0, max(1, cach - 8)))
    for y, x, s, sd in sorted(out):
        a = tang(s + int(sd % 4), max(5, int(s * 0.78)), sd, k, 0.34 if sd % 3 == 0 else 0)
        p.shade(np.ones((2, a.shape[1] - 2), bool), x - a.shape[1] // 2 + 1, y + a.shape[0] // 2 - 1, col="#1c4058", k=0.4)
        dan(p, a, x, y + a.shape[0] // 2)
    return out


# ---------------------------------------------------------------- water
def song_nuoc(m, fam, seed, buoc=6, dai_=(3, 7), xa_=(6, 17), min_=2.0):
    """Wavelets in staggered rows. fam gets the number, 1 to 4, of the family each belongs to: they shine in turn (scene/village.go)."""
    h, w = m.shape
    r = rng(seed)
    d = xa(m, 40)
    for j in range(3, h - 5, buoc):
        i = int(r.integers(0, 14))
        while i < w - dai_[1] - 4:
            n = int(r.integers(*dai_))
            if d[j, i] > min_ and d[j, i + n + 1] > min_:
                q = int(r.integers(0, 4))
                fam[j + 1, i] = fam[j + 1, i + n] = q + 1
                fam[j, i + 1 : i + n] = q + 1
                if n > 4:
                    fam[j + 3, i + 2 : i + 4] = (q + 2) % 4 + 1
            i += n + int(r.integers(*xa_))


def nuoc(p, m, seed=1, sau=26, bo=True, fam=None):
    """Ponds and streams: pale at the rim, deeper inside, waves lying in rows; a bank of earth at the far side."""
    h, w = m.shape
    yy, xx = np.mgrid[0:h, 0:w]
    d = xa(m, 90) + (noise(h, w, 26, seed, 2) - 0.5) * 9
    dai(p, m, d / sau, ("nu_1", "nu_2", "nu_3"), (0.30, 0.72), 0.13)
    if fam is not None:
        song_nuoc(m, fam, seed + 1)
    f = m & ~(sh(m, 0, -1) & sh(m, 1, 0) & sh(m, -1, 0) & sh(m, 0, 1))
    p.fill(f, MAU["nu_f"])
    f2 = m & ~(sh(m, 0, -2) & sh(m, 2, 0) & sh(m, -2, 0)) & (noise(h, w, 9, seed + 2, 1) > 0.45)
    p.fill(f2, MAU["nu_f"])
    if bo:
        for n, c in ((9, "nu_s"), (6, "do_s"), (5, "do_d"), (3, "do_b"), (1, "do_l")):
            z = m & ~sh(m, 0, n)
            if c in ("nu_s",):
                z &= (bay(h, w) < 0.7) | (m & ~sh(m, 0, 8))
            p.fill(z, MAU[c])
        z = m & ~sh(m, 0, 5)
        p.fill(z & ((xx + (yy // 2) * 3) % 13 < 2), MAU["do_s"])
        p.fill(nb(m) & ~m, MAU["co_o"])
    return m


def giot(h, w, pts, r0=20, seed=1, k=9.0):
    """Mask of a pond or a stream from circles (x, y, r) along its way: smooth, never straight."""
    yy, xx = np.mgrid[0:h, 0:w].astype(np.float32)
    f = np.full((h, w), -1e9, np.float32)
    for x, y, r in pts:
        f = np.maximum(f, r - np.hypot(xx - x, yy - y))
    g = cv2.GaussianBlur(np.clip(f, -30, 60), (0, 0), 5)
    g += (noise(h, w, 46, seed, 2) - 0.5) * k
    return g > 0


def dong(pts, n=12):
    """Points along a smooth line through (x, y, r) stops."""
    q = np.array(pts, float)
    out = []
    for i in range(len(q) - 1):
        p0, p1, p2, p3 = q[max(0, i - 1)], q[i], q[i + 1], q[min(len(q) - 1, i + 2)]
        for t in np.linspace(0, 1, n, endpoint=False):
            out.append(0.5 * (2 * p1 + (p2 - p0) * t + (2 * p0 - 5 * p1 + 4 * p2 - p3) * t**2 + (3 * p1 - p0 - 3 * p2 + p3) * t**3))
    out.append(q[-1])
    return out


# ---------------------------------------------------------------- rock face
def vach_da(p, m, cao, seed=1, k="nau"):
    """The southern side of higher ground: a wall of boulders `cao` pixels high, moss and grass hanging over its rim."""
    h, w = m.shape
    f = np.zeros_like(m)
    for q in range(1, cao + 1):
        f |= sh(m, 0, q, False)
    f &= ~m
    c = DA[k]
    p.fill(f, c[5])
    r = rng(seed)
    top = f & sh(m, 0, 1, False)
    ty = np.full(w, -1)
    ys, xs = np.nonzero(top)
    ty[xs] = ys
    rocks = []
    rows = max(2, round(cao / 13))
    for j in range(rows + 1):
        x = int(r.integers(0, 10)) - 6
        while x < w + 8:
            s = int(r.integers(15, 26))
            hh = int(s * (0.62 + 0.2 * r.random()))
            cx = min(w - 1, max(0, x + s // 2))
            if ty[cx] >= 0:
                y = ty[cx] + int((j + 0.75) * cao / (rows + 0.4)) + int(r.integers(-2, 3))
                rocks.append((j, x + s // 2, min(y + hh // 2, ty[cx] + cao + 3), s, hh, int(r.integers(1 << 20))))
            x += int(s * 0.80)
    lay_ = Pix(w=w, h=h)
    lay_.a[:] = p.a
    for j, x, y, s, hh, sd in sorted(rocks, key=lambda t: (t[0], t[2])):
        dan(lay_, tang(s, hh, sd, k, 0.3 if sd % 4 == 0 else 0, 3.0), x, y)
    z = f | (sh(f, 0, 3, False) & ~m)
    p.a[z] = lay_.a[z]
    for n, a_ in ((3, 0.45), (6, 0.22)):  # the overhang throws a shadow
        q = f & sh(m, 0, n, False)
        p.a[q] = (p.a[q] * (1 - a_) + C("#2a2038") * a_).astype(np.uint8)
    p.a[(sh(f, 0, 6, False) & ~f & ~m & ~sh(f, 0, 3, False))] = C(MAU["co_s"])
    # grass creeping over the edge
    xs2 = np.arange(w)
    n = (3 + 3 * noise(1, w, 9, seed + 3, 2)[0] + (rng(seed + 4).random(w) > 0.7) * 3).astype(int)
    for x in xs2[ty >= 0]:
        y = ty[x]
        p.a[y : min(h, y + n[x]), x] = C(MAU["ca_b"])
        p.a[min(h - 1, y + n[x] - 1), x] = C(MAU["ca_o"])
    rim = m & ~sh(m, 0, -2)
    p.fill(rim, MAU["ca_l"])
    side = m & ~(sh(m, 2, 0) & sh(m, -2, 0) & sh(m, 0, 2)) & ~rim
    p.fill(side, MAU["ca_d"])
    return f


def bong_mem(p, m, k=0.2, col="#1c3a3c"):
    q = m
    p.a[q] = (p.a[q] * (1 - k) + C(col) * k).astype(np.uint8)
