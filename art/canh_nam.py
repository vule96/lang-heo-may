"""The stills of what a year brings, of the customs, and of the old stone (data/bat_ngo/nam*.txt, bia.txt). Painted with the
tools of canh_phim.py, which also writes them out."""

from bia import CHU, H0, W0, khac
from bia import manh as mieng
from canh_phim import *

CANH.clear()  # only the new ones: canh_phim.py adds them to its own


def dat_(p, y, c, c2, seed=3, g=14):
    """Ground in two tones from y down, with a light edge."""
    p.fill(YY >= y, c), p.fill((YY >= y) & (noise(H, W, g, seed) + (BAY - 0.5) * 0.3 > 0.52), c2), p.fill((YY >= y) & (YY < y + 2), tone_k(c2, 0.25))


def hang_nguoi(p, l, toi=None, m=0.0, nhun=3):
    """People: (id, x, y, 0 front 1 back 2 side, mirrored); now and then one of them moves."""
    for i, (id_, x, y, h, lat) in enumerate(sorted(l, key=lambda q: q[2])):
        a = toi_(h, 0, 0, 1, bool(lat)) if id_ == "ta" else nguoi_(id_, h, 0, bool(lat))
        p.fill(np.hypot((XX - x) / 9, (YY - y + 1) / 2.4) < 1, "#1c1830", 0.35)
        p.dan(a, x, y - (1 if (i + p.t) % nhun == 0 else 0), toi=toi, m=m)


def cay_(p, n, x, y, mua=0, toi=None, m=0.0):
    p.dan(h_(n, mua), x, y, toi=toi, m=m)


@ve(4, 14)
def doan_nam(p):
    """Three old heads over one teapot, under the banyan."""
    p.troi(("#7cc4f0", "#a8dcf4", "#e0f4f0", "#fff4d0"), 0, 110)
    p.may_(3, 6, 60, ("#eef8ff", "#ffffff"))
    p.doi(98, "#8cbc9c", 10, 0.02, 4), p.doi(112, "#6cac64", 8, 0.03, 7)
    dat_(p, 128, "#e4bc84", "#f0cc98")
    p.fill((np.abs(XX - 262) < 46 - np.clip(YY - 30, 0, 90) * 0.12 + np.clip(YY - 120, 0, 40) * 0.7) & (YY < 146), "#5c3c34")
    for i, x in enumerate(range(222, 306, 7)):
        p.fill((np.abs(XX - x - 3 * np.sin(YY * 0.05 + i)) < 1.6) & (YY < 144), ("#80584a", "#46302c")[i % 2])
    r = rng(8)
    for i in range(260):
        x, y = r.integers(120, 366), int(r.integers(-8, 58) - abs(r.normal(0, 6)))
        p.fill(np.hypot((XX - x) / 11, (YY - y) / 7) < 1, ("#1f5a3c", "#2c7c44", "#46a04c", "#74c454")[min(3, i * 4 // 260)])
    for x in (150, 178, 206, 318, 344):
        p.fill((np.abs(XX - x - 2 * np.sin(YY * 0.08 + x + p.q * 0.5)) < 0.9) & (YY > 44) & (YY < 80 + x % 30), "#6c4c40")
    p.fill(np.hypot((XX - 138) / 98, (YY - 164) / 23) < 1, "#8c5a40"), p.fill(np.hypot((XX - 138) / 96, (YY - 163) / 21.5) < 1, "#e8b878")
    for x in range(48, 232, 9):
        p.fill((np.hypot((XX - 138) / 96, (YY - 163) / 21.5) < 1) & (np.abs(XX - x) < 0.7), "#cc9458")
    p.fill(np.hypot((XX - 138) / 27, (YY - 160) / 8.5) < 1, "#6c3c2c"), p.fill(np.hypot((XX - 138) / 25, (YY - 159) / 7) < 1, "#b4704c")
    p.fill(np.hypot((XX - 138) / 9, (YY - 152) / 7) < 1, "#3c6c8c"), p.fill(np.hypot((XX - 136) / 5, (YY - 154) / 4) < 1, "#74b4d4"), p.fill((np.abs(XX - 138) < 3) & (YY > 142) & (YY < 146), "#28506c"), p.fill((np.abs(YY - 152 - (XX - 147) * -0.5) < 1.6) & (XX > 146) & (XX < 155), "#3c6c8c")
    for x in (118, 158, 146):
        p.fill(np.hypot((XX - x) / 4, (YY - 162) / 2.6) < 1, "#fffaf0"), p.fill(np.hypot((XX - x) / 2.6, (YY - 161.4) / 1.4) < 1, "#8cb454")
    for q in range(46):
        x = 156 + 5 * math.sin(q / 8 + p.q) + q * 0.15
        p.fill(np.hypot(XX - x, YY - 146 + q) < 2 + q * 0.07, "#ffffff", max(0, 0.16 - q * 0.0032))
    hang_nguoi(p, (("ong_chai", 82, 160, 2, 1), ("ong_nghe", 138, 145, 0, 0), ("ba_voi", 196, 162, 2, 0)))
    p.dan(toi_(1, 0, 0, 1), 142, 196)
    for i in range(9):
        a = p.q + i * 2.1
        x, y = (i * 47 + 20 + 12 * math.sin(a)) % W, (i * 31 + p.t * 6) % 120 + 10
        p.fill(np.hypot((XX - x) / 2.6, (YY - y) / 1.5) < 1, ("#9cd860", "#6cb84c")[i % 2])


@ve(3, 16)
def xep_hang(p):
    """Everybody with a pail, one behind the other, before the only well that still has water."""
    p.troi(("#f0a45c", "#f8c078", "#fcd898", "#fff0c4"), 0, 120)
    p.sang_(262, 46, 90, "#fff8d8", 0.7, 6), p.fill(np.hypot(XX - 262, YY - 46) < 21, "#fffdf0")
    p.doi(104, "#dca468", 9, 0.02, 2), p.doi(116, "#c88c50", 7, 0.03, 5)
    for x, n, m in ((300, "n/phong_kham", 0.34), (30, "n/buu_tram", 0.34)):
        p.dan(h_(n), x, 136, toi="#f0b068", m=m)
    dat_(p, 132, "#d8a060", "#e4b070")
    r = rng(5)
    for _ in range(26):  # the ground has split
        x, y, a = r.integers(0, W), r.integers(138, 198), r.uniform(0, 6.28)
        for q in range(16):
            if 0 <= int(y) < H and 0 <= int(x) < W:
                p.a[int(y), int(x)] = C("#9c6438")
            a += r.uniform(-0.6, 0.6)
            x, y = x + math.cos(a), y + math.sin(a) * 0.5
    p.dan(h_("v/gieng"), 70, 168)
    l = (("ong_thuan", 112, 170), ("ba_dong", 138, 172), ("long", 163, 170), ("ba_gung", 188, 173), ("te", 212, 170), ("chu_noi", 238, 173), ("nhep", 262, 172), ("ri", 281, 173), ("chu_de", 305, 171), ("ba_to", 330, 173), ("kien", 354, 170))
    hang_nguoi(p, [(n, x, y, 2, 0) for n, x, y in l], "#f8b868", 0.12, 4)
    for i, (n, x, y) in enumerate(l):
        X, Y = x + 9, y - 1
        p.fill((np.abs(XX - X) < 5 - (Y - YY) * -0.12) & (YY > Y - 9) & (YY <= Y), "#5c3c34"), p.fill((np.abs(XX - X) < 4) & (YY > Y - 8) & (YY < Y), ("#c87c4c", "#6c9cb8", "#a87c50")[i % 3]), p.fill((np.abs(XX - X) < 4) & (YY == Y - 7), "#fff0c8")
    for i in range(5):  # the heat
        y = 122 + i * 3
        p.fill((np.abs(YY - y - 1.5 * np.sin(XX * 0.09 + p.q + i)) < 0.8), "#fff4d0", 0.22)


@ve(4, 7)
def hien_mua(p):
    """Under the long eaves, behind a curtain of water."""
    p.troi(("#5c6c84", "#74889c", "#90a4b0", "#b0c0c4"), 0, 130)
    p.doi(96, "#64808c", 8, 0.02, 3), p.doi(110, "#547468", 7, 0.03, 5)
    for x, n in ((70, "n/quan_ba_noi"), (300, "n/tap_hoa")):
        p.dan(h_(n), x, 134, toi="#7c90a4", m=0.52)
    p.fill(YY >= 130, "#6c8ca4"), p.fill((YY >= 130) & (np.sin(YY * 0.9 + 2 * np.sin(XX * 0.05 + p.q)) > 0.72), "#a0bccc")
    p.fill((np.hypot((XX - 210) / 17, (YY - 142) / 5) < 1), "#5c3c34"), p.fill((np.hypot((XX - 210) / 15, (YY - 141) / 3.6) < 1), "#d8a468")
    p.dan(nguoi_("vai_", 0, 0), 210, 144 + (p.t % 2))
    p.mua(120, 0.12, (8, 18), "#d4e4f4", 0.5)
    p.fill(YY < 26, "#4c2c28"), p.fill((YY >= 12) & (YY < 24), "#7c4838")
    for x in range(0, W, 12):
        p.fill((XX >= x) & (XX < x + 11) & (YY >= 24 + 0) & (YY < 32), "#8c4c3c"), p.fill((XX >= x) & (XX < x + 11) & (YY >= 24) & (YY < 26), "#c0705a"), p.fill(np.hypot(XX - x - 5.5, YY - 32) < 3.4, "#6c3830")
        for q in range(6):  # the drip from every tile
            y = (q * 31 + x * 7 + p.t * 13) % 134 + 34
            p.fill((np.abs(XX - x - 5) < 0.8) & (YY >= y) & (YY < y + 9), "#e8f4ff", 0.8)
    for x in (26, 128, 232, 334):
        p.fill((np.abs(XX - x) < 7) & (YY >= 30) & (YY < 176), "#4c2c28"), p.fill((np.abs(XX - x) < 5) & (YY >= 30) & (YY < 176), "#a86048"), p.fill((np.abs(XX - x + 3) < 1) & (YY >= 30) & (YY < 176), "#d88c68")
    p.fill(YY >= 166, "#5c3830"), p.fill(YY >= 168, "#b87850"), p.fill((YY >= 168) & (YY < 170), "#e8ac78")
    for y in range(178, H, 9):
        p.fill((YY >= y) & (YY < y + 1), "#94583c")
    hang_nguoi(p, (("ba_voi", 56, 182, 1, 0), ("ong_dau", 84, 183, 1, 0), ("thay_nghien", 108, 182, 1, 0), ("co_lua", 158, 183, 1, 0), ("ta", 184, 185, 1, 0), ("chu_keo", 210, 183, 1, 0), ("nhep", 262, 184, 1, 0), ("ri", 282, 184, 1, 0), ("co_mo", 306, 182, 1, 0)), "#5c7088", 0.16)
    p.mo_(0.3, "#1c2438")


@ve(3, 5, True)
def chang_mai(p):
    """A dozen people on one rope, and a roof that wants to fly."""
    p.troi(("#141830", "#202844", "#303c5c", "#465474") if not p.no else ("#6c74a8", "#8c94c4", "#b4bce0", "#d8dcf4"), 0, 140)
    p.may_(11, 0, 80, ("#1c2238", "#28304c", "#3c4864"), 60, 0.36)
    if p.no:
        p.chop(306, 0, 108, 5)
    p.doi(120, "#1c2c34", 8, 0.03, 4)
    p.fill(YY >= 146, "#28382c"), p.fill((YY >= 146) & (noise(H, W, 9, 5) > 0.55), "#34483a")
    p.dan(lech(h_("v/cay_da"), 13 + 3 * math.sin(p.q)), 326, 156, toi="#182438", m=0.55)
    p.fill((XX > 66) & (XX < 154) & (YY > 108) & (YY < 150), "#4c3830"), p.fill((XX > 69) & (XX < 151) & (YY > 110) & (YY < 148), "#a87c58"), p.fill((XX > 100) & (XX < 120) & (YY > 118) & (YY < 148), "#ffc860"), p.sang_(110, 136, 44, "#ffb850", 0.45, 5)
    lift = 9 + 3 * math.sin(p.q)
    u = (XX - 110) * math.cos(-0.16) - (YY - 98 + lift) * math.sin(-0.16)
    v = (XX - 110) * math.sin(-0.16) + (YY - 98 + lift) * math.cos(-0.16)
    m = (v < 14) & (v > -26) & (np.abs(u) < 58 + v * 0.9)
    p.fill(nb(m), "#2c1c1c"), p.fill(m, "#c89048"), p.fill(m & (np.sin(u * 0.8 + v * 0.2) > 0.4), "#e8b868"), p.fill(m & (v % 9 < 1.4), "#8c5c30")
    for i in range(26):  # straw in the wind
        a = i * 53 + p.t * 41
        x, y = (150 + a) % (W + 20) - 10, 40 + (i * 37) % 96 + 6 * math.sin(i + p.q)
        p.fill((np.abs(YY - y - (XX - x) * 0.12) < 0.8) & (np.abs(XX - x) < 5), "#e8c070")
    y0 = lambda x: 78 - lift + (x - 150) * 0.44
    p.fill((np.abs(YY - (84 - lift + (XX - 150) * 0.40)) < 1.1) & (XX > 146) & (XX < 330), "#f0d8a0")
    l = (("chu_xoan", 182), ("canh", 200), ("buoi", 218), ("nhien", 236), ("chu_de", 254), ("long", 272), ("co_mo", 290), ("ta", 308))
    hang_nguoi(p, [(n, x, 128 + (x - 182) * 0.42, 2, 0) for n, x in l], "#1c2844", 0.34, 2)
    p.dan(nguoi_("ba_voi", 0, 0), 44, 176, toi="#1c2844", m=0.3)
    p.mua(170, 0.9, (12, 26), "#a8bce0", 0.42)


@ve(4, 12)
def day_den(p):
    """Lanterns held hand in hand, going through the white."""
    p.troi(("#c4d0d8", "#d4dee4", "#e4eaec", "#eef2f2"), 0, 150)
    for x, n, k in ((52, "n/dinh_lang", 0.80), (290, "n/thu_vien", 0.84), (180, "v/cay_xanh0", 0.72), (236, "v/cay_dam1", 0.78)):
        p.dan(h_(n), x, 134, toi="#dce4e8", m=k)
    p.fill(YY >= 132, "#ccd6d4"), p.fill((YY >= 132) & (noise(H, W, 18, 4) + (BAY - 0.5) * 0.3 > 0.5), "#dae2e0")
    l = [("ri", 334), ("nhep", 312), ("thu_", 288), ("be_", 264), ("ta", 240), ("canh", 214), ("ba_hoa", 188), ("chu_tram", 162), ("binh", 138), ("vai_", 116), ("co_cuc", 92), ("ong_tu", 66), ("ba_to", 40), ("kien", 14)]
    f = lambda x: 158 + 10 * math.sin(x * 0.022 + 0.6)
    for i, (n, x) in enumerate(l):
        k = 0.12 + 0.34 * abs(x - 220) / 200
        a = toi_(2, (p.t + i) % 2, 0, 1, True) if n == "ta" else nguoi_(n, 2, (p.t + i) % 2, True)
        p.dan(a, x, f(x), toi="#e4eaec", m=k)
    for i, (n, x) in enumerate(l):
        X, Y = x + 10, f(x) - 14 + math.sin(p.q + i)
        p.sang_(X, Y, 26, "#ffcc70", 0.62, 5)
        p.fill(np.hypot((XX - X) / 3.6, (YY - Y) / 4.4) < 1, ("#f0704c", "#ffb84c", "#f4a040")[i % 3]), p.fill(np.hypot((XX - X) / 2, (YY - Y) / 3) < 1, "#fff6c8")
    for i in range(9):  # banks of mist before and behind
        x = (i * 67 + p.t * 9 + 30) % (W + 160) - 80
        p.fill(np.hypot((XX - x) / 86, (YY - 96 - i * 11) / 11) < 1 + (BAY - 0.5) * 0.3, "#f6f9f9", 0.34)


@ve(4, 7)
def bep_lua(p):
    """The first cold night: one fire for all."""
    p.troi(DEM, 0, 118), p.sao(90, 90)
    p.doi(104, "#2c3458", 8, 0.02, 4)
    for x, n in ((60, "n/dinh_lang"), (312, "n/thu_vien")):
        p.dan(h_(n, 3), x, 134, toi="#28305c", m=0.46)
    p.fill(YY >= 128, "#7484b4"), p.fill((YY >= 128) & (noise(H, W, 16, 3) + (BAY - 0.5) * 0.3 > 0.5), "#8c9cc8")
    p.sang_(180, 158, 150, "#ff9440", 0.62, 8)
    for i in range(7):
        x = 180 + (i - 3) * 9
        p.fill((np.abs(YY - 172 + abs(i - 3) * 1.4 - (XX - x) * (0.12 * (i - 3))) < 3) & (np.abs(XX - x) < 20), ("#5c3424", "#7c4830")[i % 2])
    lua_(p, 162, 172, 19, 3), lua_(p, 198, 172, 19, 8), lua_(p, 180, 172, 27, 5)
    r = rng(7 + p.t)
    for _ in range(24):
        x, y = 180 + r.normal(0, 26), r.uniform(40, 130)
        if 0 <= x < W:
            p.a[int(y), int(x)] = C(("#ffd870", "#ff9c48")[int(r.integers(2))])
    l = (("ba_gung", 96, 158, 2, 1), ("ong_dau", 74, 166, 2, 1), ("ba_dong", 56, 172, 2, 1), ("co_hong", 116, 150, 2, 1), ("chu_de", 252, 154, 2, 0), ("nhien", 274, 162, 2, 0), ("ong_hao", 296, 170, 2, 0), ("kim", 318, 176, 2, 0), ("vai_", 128, 186, 1, 0), ("ta", 156, 194, 1, 0), ("gu", 206, 192, 1, 0), ("be_", 232, 188, 1, 0), ("ba_bup", 34, 178, 2, 1))
    hang_nguoi(p, l, "#ff9c50", 0.10, 4)
    r = rng(2)
    for i in range(70):  # it snows
        x, y = (r.integers(W) + 8 * math.sin(p.q + i)) % W, (r.integers(H) + p.t * 9) % H
        p.fill((np.abs(XX - x) < 1) & (np.abs(YY - y) < 1), "#f4f8ff", 0.9)
    p.mo_(0.4)


@ve(4, 10)
def dao_dong(p):
    """A peach in full flower on a brown winter morning, and the bees that believe it."""
    p.troi(("#8cc8ec", "#b4dcf0", "#dcecec", "#f8ecd4"), 0, 130)
    p.doi(108, "#b8a07c", 9, 0.02, 3), p.doi(122, "#a08c5c", 7, 0.03, 6)
    p.dan(h_("n/nha_minh", 2), 296, 150, toi="#e8d8b8", m=0.10)
    dat_(p, 144, "#b8a058", "#c8b068")
    for x in (228, 344):
        cay_(p, "v/cay_xanh1", x, 152, 2)
    r = rng(12)
    seg = [(96, 176, 96, 118, 9), (96, 128, 62, 84, 6), (96, 122, 132, 78, 6), (62, 84, 38, 58, 4), (62, 84, 78, 46, 4), (132, 78, 160, 54, 4), (132, 78, 118, 38, 4), (78, 46, 66, 22, 3), (118, 38, 138, 18, 3), (160, 54, 188, 46, 3), (38, 58, 14, 50, 3)]
    m = np.zeros((H, W), np.uint8)
    for x0, y0, x1, y1, w in seg:
        cv2.line(m, (x0, y0), (x1, y1), 1, w)
    p.fill(nb(m > 0), "#3c2428"), p.fill(m > 0, "#7c4c44"), p.fill((m > 0) & ~sh(m > 0, 2, 0), "#a87060")
    N = 900
    for i in range(N):
        x0, y0, x1, y1, w = seg[int(r.integers(1, len(seg)))]
        t = r.random() ** 0.7
        x, y = x0 + (x1 - x0) * t + r.normal(0, 8), y0 + (y1 - y0) * t + r.normal(0, 7)
        k = i / N
        s_ = 4.4 - 2.6 * k
        X0, X1, Y0, Y1 = max(0, int(x - 6)), min(W, int(x + 7)), max(0, int(y - 6)), min(H, int(y + 7))
        if X0 < X1 and Y0 < Y1:
            d = np.hypot(XX[Y0:Y1, X0:X1] - x, YY[Y0:Y1, X0:X1] - y - 1.5 * (1 - k))
            p.a[Y0:Y1, X0:X1][d < s_] = C(("#c84878", "#e8648c", "#ff8cb0", "#ffb0c8", "#ffd8e4")[min(4, int(k * 5))])
        if i % 9 == 0 and k > 0.6 and 0 <= int(x) < W and 0 <= int(y) < H:
            p.a[int(y), int(x)] = C("#fff0a0")
    for i in range(12):  # bees
        a = p.q + i * 1.9
        x, y = 40 + (i * 47) % 170 + 7 * math.cos(a), 24 + (i * 29) % 84 + 5 * math.sin(2 * a)
        p.fill(np.hypot((XX - x) / 3, (YY - y) / 2.2) < 1, "#3c2820"), p.fill((np.hypot((XX - x) / 2.4, (YY - y) / 1.7) < 1) & ((XX - int(x)) % 2 < 1), "#ffc83c"), p.fill(np.hypot((XX - x + 1) / 1.8, (YY - y + 2.6 + (p.t % 2)) / 1.3) < 1, "#ffffff", 0.85)
    r = rng(5)
    for i in range(30):
        x, y = (r.integers(W) - p.t * 5) % W, (r.integers(H) + p.t * 7) % H
        p.fill((np.abs(XX - x) < 1.4) & (np.abs(YY - y) < 0.8), "#ffc4d4")
    hang_nguoi(p, (("bac_nho", 164, 182, 2, 0), ("ong_mat", 196, 186, 2, 0), ("ta", 132, 194, 1, 0)))
    p.dan(h_("v/to_ong"), 236, 184)


@ve(4, 14)
def trang_to(p):
    """The moon as large as a winnowing basket, and people on the roofs."""
    p.troi(("#0c1440", "#182260", "#263880", "#3c58a4", "#5c84c4"), 0, 150), p.sao(60, 110)
    p.trang(214, 66, 54, "#fff8d8", "#a8c4f8")
    for i in range(5):
        x = (i * 90 + p.t * 5) % (W + 100) - 50
        p.fill(np.hypot((XX - x) / 46, (YY - 60 - i * 13) / 4) < 1, "#c8dcff", 0.24)
    p.doi(140, "#1c3060", 7, 0.02, 3)
    for x, n in ((40, "n/dinh_lang"), (208, "n/nha_ba_voi"), (326, "n/thu_vien")):
        p.dan(h_(n), x, 182, toi="#1c2c64", m=0.50)
    p.fill(YY >= 176, "#1c3450"), p.fill((YY >= 176) & (noise(H, W, 12, 3) > 0.55), "#28486c")
    for n, x, y, h, lat in (("cua", 192, 124, 1, 0), ("yen", 212, 123, 1, 0), ("te", 34, 100, 1, 0), ("ong_dau", 66, 100, 1, 0), ("truc", 306, 124, 1, 0)):
        p.dan(nguoi_(n, h, 0, bool(lat)), x, y, toi="#24387c", m=0.42)
    p.dan(h_("a/meo.trang.xuong5"), 232, 124, toi="#3c58a4", m=0.3)
    hang_nguoi(p, (("nhep", 118, 194, 1, 0), ("ta", 142, 197, 1, 0), ("ba_voi", 252, 195, 1, 0), ("vai_", 274, 196, 1, 0)), "#24387c", 0.34)
    for i in range(10):
        a = p.q + i * 1.7
        x, y = 20 + (i * 71) % 330 + 8 * math.cos(a), 150 + (i * 23) % 44 + 4 * math.sin(a)
        if math.sin(a * 1.3 + i) > -0.2:
            p.sang_(x, y, 7, "#e8ff8c", 0.6, 3), p.fill(np.hypot(XX - x, YY - y) < 1.1, "#fcffd0")


@ve(4, 11)
def duong_hoa(p):
    """The lane that nobody can walk through."""
    p.troi(("#6cc0f4", "#9cd8f8", "#d0f0f4", "#fff8dc"), 0, 100), p.may_(5, 4, 50, ("#f4fbff", "#ffffff"))
    p.doi(88, "#8ccc80", 8, 0.02, 3), p.doi(98, "#64b45c", 6, 0.03, 6, "#4c9c4c")
    p.dan(h_("n/nha_ong"), 70, 124), p.dan(h_("n/nha_roi"), 296, 122)
    p.fill(YY >= 112, "#5cb04c")
    lane = np.abs(XX - 184) < 14 + (YY - 112) * 0.95
    p.fill(lane & (YY >= 112), "#e8c48c")
    r = rng(4)
    pal = ("#ff7ca4", "#ffd24d", "#ffffff", "#b48cf4", "#ff8c5c", "#7cb0ff", "#ffb4d0")
    l = sorted((int(r.integers(112, 206)), int(r.integers(-4, W + 4)), int(r.integers(len(pal)))) for _ in range(1500))
    for i, (y, x, c) in enumerate(l):
        k = 0.7 + (y - 112) / 60
        sway = 1.4 * math.sin(p.q + x * 0.06 + y * 0.03) * k
        for q in range(int(5 * k)):
            X, Y = int(x + sway * q / (5 * k)), int(y - q)
            if 0 <= X < W and 0 <= Y < H:
                p.a[Y, X] = C("#3c8c40")
        X, Y, rr = x + sway, y - 5 * k, 1.1 * k
        x0, x1, y0, y1 = max(0, int(X - rr - 1)), min(W, int(X + rr + 2)), max(0, int(Y - rr - 1)), min(H, int(Y + rr + 2))
        if x0 < x1 and y0 < y1:
            d = np.hypot(XX[y0:y1, x0:x1] - X, YY[y0:y1, x0:x1] - Y)
            p.a[y0:y1, x0:x1][d <= rr] = C(pal[c])
            p.a[y0:y1, x0:x1][d <= rr * 0.4] = C("#ffe46c" if c != 1 else "#f0783c")
    p.dan(nguoi_("kien", 0, 0), 162, 146), p.dan(nguoi_("hoa_si", 0, 0), 208, 150)
    for i in range(8):
        a = p.q * 2 + i
        x, y = (30 + i * 46 + 9 * math.sin(p.q + i)) % W, 60 + (i * 37) % 80 + 6 * math.cos(p.q + i * 2)
        w = 1.2 + abs(math.sin(a)) * 2.6
        p.fill((np.hypot((np.abs(XX - x) - w * 0.7) / w, (YY - y) / 2.6) < 1), pal[(i * 3) % 7]), p.fill((np.abs(XX - x) < 0.7) & (np.abs(YY - y) < 2.6), "#3c2430")


@ve(4, 7)
def ca_nhay(p):
    """The sea boils with fish, and they come into the boat by themselves."""
    p.troi(("#5cb0e8", "#90d0f0", "#d0ecec", "#ffe8b8"), 0, 86), p.sang_(70, 78, 60, "#fff4c8", 0.7, 5), p.fill(np.hypot(XX - 70, YY - 78) < 15, "#fffbe4")
    p.fill(YY >= 86, "#2c84c4"), p.fill((YY >= 86) & (YY < 88), "#a8e0f4")
    for i in range(26):
        y = 90 + i * 4.4
        p.fill((np.abs(YY - y - 1.6 * np.sin(XX * 0.05 + p.q + i)) < 0.8 + i * 0.03) & (np.sin(XX * 0.07 + i * 2.3) > 0.1), ("#4ca4d8", "#7cc8ec")[i % 2])
    for sx, sy, k in ((206, 158, 1),):
        m = (YY > sy - 26) & (YY < sy + 10) & (np.abs(XX - sx) < 104 - (YY - sy + 26) ** 1.25 * 0.72)
        p.fill(nb(m), "#3c2420"), p.fill(m, "#c4744c"), p.fill(m & (YY < sy - 20), "#e8a068"), p.fill(m & (np.abs(YY - sy + 8) < 1.2), "#8c4830")
        p.fill((np.hypot((XX - sx - 72) / 7, (YY - sy + 13) / 5) < 1), "#fffaf0"), p.fill((np.hypot((XX - sx - 73) / 3, (YY - sy + 13) / 3) < 1), "#2c2430")
    q_ = lambda x, y, a, s, c: ca_mot(p, x, y, a, s, c)
    r = rng(9)
    for i in range(17):
        t = (i * 0.37 + p.t / 4) % 1
        x = 16 + (i * 61) % 330 + 26 * t
        y = 104 + (i * 17) % 40 - 62 * math.sin(math.pi * t)
        q_(x, y, math.pi * (0.5 - t) * -0.9, 8 + i % 4, ("#e8f0f8", "#ffb86c", "#a8d8f4", "#ff8c6c")[i % 4])
        if t < 0.15 or t > 0.85:
            for d in (-7, -3, 3, 7):
                p.fill(np.hypot(XX - x - d, YY - 108 - (i * 17) % 40 + abs(d)) < 1.4, "#e4f6ff")
    for i in range(9):
        q_(142 + i * 15, 130 - (i % 2) * 5, (i % 3 - 1) * 0.5, 8, ("#e8f0f8", "#ffb86c", "#a8d8f4")[i % 3])
    p.dan(nguoi_("long", 0, 0), 176, 146 - (p.t % 2)), p.dan(nguoi_("chu_luoi", 2, 0), 250, 145), p.dan(nguoi_("cua", 0, 0), 212, 146)


def ca_mot(p, x, y, a, s, c):
    """One fish, nose to the right, turned by a."""
    u, v = (XX - x) * math.cos(a) + (YY - y) * math.sin(a), -(XX - x) * math.sin(a) + (YY - y) * math.cos(a)
    b, t = np.hypot(u / s, v / (s * 0.42)) < 1, (u < -s * 0.7) & (u > -s * 1.5) & (np.abs(v) < (-u - s * 0.7) * 0.7 + 1)
    p.fill(nb(b | t), "#28405c"), p.fill(b | t, c), p.fill(b & (v > s * 0.1), tone_k(c, 0.35)), p.fill(b & (v < -s * 0.2), tone_k(c, -0.18)), p.fill(np.hypot(u - s * 0.55, v + s * 0.06) < 1.1, "#1c2030")


@ve(4, 10)
def nui_rung(p):
    """The mountain turns over in its sleep: a crack, and something bright in it."""
    p.troi(("#3c3464", "#6c4c80", "#b8688c", "#f09c80", "#ffd0a0"), 0, 150), p.sao(30, 50)
    d = 1.5 * math.sin(p.q * 2)
    l = 58 + 44 * np.abs(np.sin((XX[0] + d) * 0.0115 + 0.5)) * -1 + 34 * np.sin(XX[0] * 0.021) + 6 * np.sin(XX[0] * 0.13) + 46
    m = YY >= l[None]
    p.fill(m, "#5c4c68"), p.fill(m & (noise(H, W, 11, 6) + (BAY - 0.5) * 0.3 > 0.5), "#6c5c78"), p.fill(m & (YY < l[None] + 3), "#a888a0")
    x, r = 196.0, rng(5)
    for y in range(70, 170):
        x += r.uniform(-2.6, 2.6)
        w = 2 + 5 * math.sin((y - 70) / 100 * math.pi) + 0.6 * math.sin(p.q + y)
        if m[y, int(x)]:
            p.fill((np.abs(YY - y) < 1) & (np.abs(XX - x) < w * 5), "#8cd8ff", 0.10), p.fill((np.abs(YY - y) < 1) & (np.abs(XX - x) < w), "#a0f0ff"), p.fill((np.abs(YY - y) < 1) & (np.abs(XX - x) < w * 0.45), "#ffffff")
    for i in range(16):  # stones that roll
        t = (i * 0.29 + p.t / 4) % 1
        X, Y = 90 + (i * 53) % 220 + 34 * t * (1 if i % 2 else -1), 96 + (i * 13) % 30 + 80 * t * t
        s = 2.4 + i % 4
        p.fill(np.hypot(XX - X, YY - Y) < s + 1, "#2c2434"), p.fill(np.hypot(XX - X, YY - Y) < s, "#a898a8"), p.fill(np.hypot(XX - X + 1, YY - Y + 1) < s * 0.5, "#d0c4cc")
    for i in range(4):  # warm breath out of the crack
        for q in range(50):
            X, Y = 190 + i * 7 + 8 * math.sin(q / 11 + i * 1.7 + p.q), 74 - q
            p.fill(np.hypot(XX - X, YY - Y) < 3 + q * 0.13, "#fff0f4", max(0, 0.09 - q * 0.0016))
    p.fill(YY >= 172, "#3c3048"), p.fill((YY >= 172) & (YY < 174), "#6c5870")
    hang_nguoi(p, (("chu_da", 72, 192, 1, 0), ("tung", 96, 194, 1, 0), ("ta", 122, 196, 1, 0)), "#4c3c68", 0.3)


@ve(4, 9)
def hat_dem(p):
    """Voices by the well."""
    p.troi(DEM, 0, 130), p.sao(110, 110), p.trang(306, 40, 19)
    p.doi(116, "#1c2c4c", 8, 0.02, 4)
    for x, n in ((44, "n/phong_kham"), (322, "v/cay_dam0")):
        p.dan(h_(n), x, 146, toi="#1c2850", m=0.5)
    p.fill(YY >= 138, "#28483c"), p.fill((YY >= 138) & (noise(H, W, 13, 3) + (BAY - 0.5) * 0.3 > 0.52), "#34584a")
    p.sang_(180, 146, 118, "#ffb450", 0.52, 7)
    p.dan(h_("v/gieng"), 180, 160)
    p.fill(np.hypot((XX - 214) / 6, (YY - 138) / 7) < 1, "#f0704c"), p.fill(np.hypot((XX - 214) / 4, (YY - 138) / 5) < 1, "#fff0b0")
    l = (("nep", 120, 166, 2, 1), ("ba_voi", 96, 172, 2, 1), ("co_vung", 72, 178, 2, 1), ("truc", 244, 166, 2, 0), ("chu_de", 268, 172, 2, 0), ("cham", 292, 178, 2, 0), ("ta", 158, 193, 1, 0), ("vai_", 204, 193, 1, 0), ("canh", 136, 188, 1, 0))
    hang_nguoi(p, l, "#ffac58", 0.10, 3)
    for i in range(9):  # the notes go up
        t = (i / 9 + p.t / 4 * 0.33) % 1
        x, y = 100 + (i * 41) % 170 + 10 * math.sin(t * 6 + i), 128 - 96 * t
        c = ("#ffe48c", "#ffb4c8", "#a8e0ff")[i % 3]
        p.fill(np.hypot((XX - x) / 2.8, (YY - y) / 2.1) < 1, c, 1 - t * 0.6), p.fill((np.abs(XX - x - 2.2) < 0.7) & (YY < y) & (YY > y - 9), c, 1 - t * 0.6), p.fill((np.abs(YY - y + 8 - (XX - x - 2.2) * 0.6) < 1) & (XX > x + 2) & (XX < x + 6), c, 1 - t * 0.6)
    p.mo_(0.35)


@ve(3, 20)
def hang_rao(p):
    """A new fence between two old neighbours, and the gate that nobody has asked for."""
    p.troi(("#80c8f0", "#acdcf4", "#dcf0ec", "#fff4d4"), 0, 110), p.may_(7, 8, 60, ("#f0f8ff", "#ffffff"))
    p.doi(98, "#94c490", 8, 0.02, 3), p.doi(110, "#6cb060", 6, 0.03, 6)
    p.dan(h_("n/lo_gom"), 74, 146), p.dan(h_("n/nha_mo"), 292, 146)
    dat_(p, 142, "#74bc54", "#88cc60")
    for i, y in enumerate(range(118, 206, 11)):
        x = 180 + (i - 4) * 1.4
        k = 0.8 + i * 0.09
        if i in (4, 5):
            continue
        m = (np.abs(XX - x) < 6 * k) & (YY < y + 4) & (YY > y - 24 * k + np.abs(XX - x) * 0.7)
        p.fill(nb(m), "#4c2c28"), p.fill(m, "#e0a468"), p.fill(m & (XX < x - 3 * k), "#f8d098"), p.fill(m & (np.abs(YY - y + 12 * k) < 1.4), "#a86c40")
    m = (np.abs(XX - 194 - (YY - 166) * 0.1) < 15) & (YY > 138) & (YY < 180)  # it stands open
    p.fill(nb(m), "#4c2c28"), p.fill(m, "#d0905c"), p.fill(m & ((XX.astype(int) % 7) < 1), "#8c5838"), p.fill(m & (np.abs(YY - 146) < 1.6), "#a86c40"), p.fill(m & (np.abs(YY - 172) < 1.6), "#a86c40"), p.fill(np.hypot(XX - 204, YY - 160) < 1.8, "#ffd24d")
    hang_nguoi(p, (("chu_nung", 110, 184, 2, 0), ("chu_da", 262, 184, 2, 1), ("kien", 226, 196, 2, 0)))
    for x, y in ((128, 158), (246, 158)):
        for j in range(3):
            p.fill(np.hypot((XX - x - j * 4 * (1 if x < 180 else -1)) / 1.4, (YY - y) / 1.4) < 1, "#4c3040")
    r = rng(3)
    for i in range(9):
        x, y = 150 + (i * 23) % 60, 110 + (i * 17) % 60
        p.fill((np.hypot((XX - (x + 6 * p.t) % W) / 2.4, (YY - y - 2 * math.sin(p.q + i)) / 1.4) < 1), "#c4e88c")


@ve(4, 11)
def com_ram(p):
    """One long meal on the mats at noon."""
    p.fill(YY >= 0, "#e4bc84"), p.fill((noise(H, W, 20, 3) + (BAY - 0.5) * 0.3 > 0.5), "#f0cc98")
    sun = noise(H, W, 26, 9)  # leaves over it: spots of light
    p.fill(sun + 0.02 * math.sin(p.q) + (BAY - 0.5) * 0.12 > 0.56, "#fff0c0", 0.55), p.fill(sun < 0.40, "#b88c64", 0.5)
    for x0, y0, x1, y1, c in ((36, 64, 324, 146, "#e8b070"),):
        p.fill((XX > x0) & (XX < x1) & (YY > y0) & (YY < y1), "#8c5038"), p.fill((XX > x0 + 2) & (XX < x1 - 2) & (YY > y0 + 2) & (YY < y1 - 2), c)
        p.fill((XX > x0 + 2) & (XX < x1 - 2) & (YY > y0 + 2) & (YY < y1 - 2) & ((YY.astype(int) % 5) < 1), "#d0945c")
        for x in (x0 + 6, x1 - 9):
            p.fill((XX > x) & (XX < x + 3) & (YY > y0 + 2) & (YY < y1 - 2), "#d8504c")
    r = rng(6)
    ds = ("#ffffff", "#7cc050", "#e8704c", "#ffd24d", "#c88454", "#f4f0e0", "#8cc8a0")
    for i in range(34):
        x, y = 58 + (i % 9) * 30 + r.integers(-4, 5), 80 + i // 9 * 16 + r.integers(-3, 4)
        a = 9 if i % 4 == 0 else 6.4
        p.fill(np.hypot((XX - x) / (a + 1), (YY - y) / (a * 0.62 + 1)) < 1, "#4c3040"), p.fill(np.hypot((XX - x) / a, (YY - y) / (a * 0.62)) < 1, "#fffaf0"), p.fill(np.hypot((XX - x) / (a * 0.7), (YY - y) / (a * 0.4)) < 1, ds[i % 7]), p.fill(np.hypot((XX - x + 1) / (a * 0.3), (YY - y + 1) / (a * 0.18)) < 1, tone_k(ds[i % 7], 0.3))
        if i % 6 == 0:
            for q in range(26):
                p.fill(np.hypot(XX - x - 3 * math.sin(q / 6 + p.q), YY - y + q + 3) < 1.6 + q * 0.08, "#ffffff", max(0, 0.16 - q * 0.006))
    up = (("ba_voi", 60), ("chu_noi", 90), ("co_vung", 118), ("ong_thuan", 146), ("ba_hoa", 174), ("bac_rung", 202), ("ong_nghe", 230), ("ba_sua", 258), ("chu_tinh", 286), ("co_que", 312))
    hang_nguoi(p, [(n, x, 66, 0, 0) for n, x in up])
    dn = (("chi_san", 52), ("binh", 80), ("vai_", 104), ("ta", 134), ("te", 164), ("hoa_si", 194), ("long", 224), ("thien", 254), ("nhep", 282), ("ri", 306))
    hang_nguoi(p, [(n, x, 184, 1, 0) for n, x in dn])
    hang_nguoi(p, (("ong_hao", 20, 116, 2, 1), ("ba_dong", 344, 116, 2, 0)))


@ve(3, 14)
def trong_cay(p):
    """New Year's morning: at every door somebody is digging."""
    p.troi(("#f8b888", "#fcd0a0", "#ffe8c0", "#fff8e0"), 0, 116), p.sang_(180, 100, 110, "#fff8dc", 0.7, 6), p.fill(np.hypot(XX - 180, YY - 100) < 18, "#fffdf0")
    p.doi(98, "#c8b48c", 9, 0.02, 3), p.doi(110, "#94b06c", 7, 0.03, 6)
    for x, n in ((44, "n/nha_ong"), (142, "n/lo_gom"), (236, "n/tap_hoa"), (326, "n/tiem_toc")):
        p.dan(h_(n), x, 146, toi="#ffdcae", m=0.16)
    dat_(p, 140, "#7cbc54", "#90cc60")
    p.fill(np.abs(YY - 158 - 2 * np.sin(XX * 0.03)) < 7, "#e8c48c")
    for i, (n, x) in enumerate((("ong_mat", 30), ("co_men", 116), ("ba_dong", 206), ("chu_keo", 298))):
        cay_(p, "v/cay_tet0", x + 24, 178), p.fill(np.hypot((XX - x - 24) / 9, (YY - 178) / 2.6) < 1, "#8c5638")
        p.dan(nguoi_(n, 2, 0, True), x, 180 - (2 if (p.t + i) % 3 == 0 else 0))
        p.fill((np.abs(YY - 170 - (XX - x - 12) * 0.9 + (3 if (p.t + i) % 3 == 0 else 0)) < 1.2) & (XX > x + 6) & (XX < x + 18), "#8c5838")
    cay_(p, "v/cay_tet0", 196, 197), p.dan(toi_(2, 0, 0, 1, True), 172, 198)
    r = rng(3)
    for i in range(26):
        x, y = (r.integers(W) - p.t * 6) % W, (r.integers(150) + p.t * 5) % 150
        p.fill((np.abs(XX - x) < 1.5) & (np.abs(YY - y) < 0.8), ("#ffb0c8", "#ffd4e0")[i % 2])


@ve(4, 16)
def meo_mai(p):
    """The cats of the whole village in council on the ridge."""
    p.troi(DEM, 0, 150), p.sao(120, 130), p.trang(180, 62, 34)
    p.doi(150, "#182448", 7, 0.02, 3)
    m = (YY > 112 + np.abs(XX - 180) * 0.16) & (YY < H)
    p.fill(m, "#3c2c50")
    for j, y in enumerate(range(112, H, 9)):
        q = m & (YY >= y + np.abs(XX - 180) * 0.16) & (YY < y + 2 + np.abs(XX - 180) * 0.16)
        p.fill(q, "#241c3c")
        p.fill(m & (YY >= y + np.abs(XX - 180) * 0.16) & (YY < y + 9 + np.abs(XX - 180) * 0.16) & (((XX + (j % 2) * 6).astype(int) % 12) < 1), "#2c2044")
    p.fill(m & (YY < 115 + np.abs(XX - 180) * 0.16), "#6c5c8c")
    cs = ("muop", "vang", "tam_the", "xam", "trang", "mun")
    for i in range(19):
        a = math.pi * 2 * i / 19
        x, y = 180 + 120 * math.cos(a), 150 + 34 * math.sin(a)
        f = "len5" if y > 160 else "xuong5" if y < 140 else "trai5"
        s = h_(f"a/meo.{cs[i % 6]}.{f}")
        if f == "trai5" and x < 180:
            s = s[:, ::-1]
        if (i + p.t) % 7 == 0 and f == "xuong5":
            s = h_(f"a/meo.{cs[i % 6]}.xuong3")
        p.dan(s, x, y + 12, toi="#24305c", m=0.34)
        if f == "xuong5" and (i + p.t) % 7:
            for d in (-4, 4):
                p.fill(np.hypot(XX - x - d, YY - y + 3) < 1.2, "#f4ff8c")
    p.mo_(0.3)


# ------------------------------------------------------------------ the old stone (data/bia.txt)
def xuong_dong(s, rong):
    """Breaks words into lines no wider than so many pixels at twice the size of the letters."""
    l = [""]
    for w in s.split():
        t = (l[-1] + " " + w).strip()
        if pf.width(t) * 2 > rong and l[-1]:
            l.append(w)
        else:
            l[-1] = t
    return l


def duc(p, s, x, y, k=2, c="#3c3850", c2="#e8e4ee"):
    """Words cut into the stone: dark in the depth, light on the lower edge; x, y the middle."""
    m = np.kron(pf.bitmap(s), np.ones((k, k), bool))
    h, w = m.shape
    x0, y0 = int(x - w / 2), int(y - h / 2)
    q = np.zeros((H, W), bool)
    X0, X1, Y0, Y1 = max(0, x0), min(W, x0 + w), max(0, y0), min(H, y0 + h)
    q[Y0:Y1, X0:X1] = m[Y0 - y0 : Y1 - y0, X0 - x0 : X1 - x0]
    p.fill(sh(q, 1, 1) & ~q, c2), p.fill(q, c)


def phien(p, i, x, y, k, back=False, chu=True, sang=None):
    """Piece i lying with its middle at x, y, k times as large as on the map, with its words."""
    o, m = khac(i, k, back)
    h, w = m.shape
    q = np.zeros((H, W), bool)
    X, Y = int(x - w / 2), int(y - h / 2)
    x0, x1, y0, y1 = max(0, X), min(W, X + w), max(0, Y), min(H, Y + h)
    q[y0:y1, x0:x1] = m[y0 - Y : y1 - Y, x0 - X : x1 - X]
    for d in range(1, 7):
        p.fill(sh(q, d, d) & ~q, "#1c1424", 0.16)
    a = o[y0 - Y : y1 - Y, x0 - X : x1 - X]
    b = p.a[y0:y1, x0:x1]
    b[a[..., 3] > 0] = a[a[..., 3] > 0][:, :3]
    if chu:
        l = [CHU[i - 1][1].rstrip(".").upper()] if back else xuong_dong(CHU[i - 1][0], w * 0.72)
        ys = np.where(m)[0]
        cy = Y + ys.mean()
        kk = 3 if back or i == 1 else 2
        l = xuong_dong(CHU[0][0], w * 0.5) if i == 1 and not back else l
        for j, s in enumerate(l):
            xs = np.where(m[min(h - 1, max(0, int(cy - Y + (j - (len(l) - 1) / 2) * 11 * kk)))])[0]
            duc(p, s, X + (xs.min() + xs.max()) / 2 if len(xs) else x, cy + (j - (len(l) - 1) / 2) * 11 * kk, kk)
    return q


def nen_dat(p, c, c2, seed=4, g=16):
    p.fill(YY >= 0, c), p.fill(noise(H, W, g, seed) + (BAY - 0.5) * 0.3 > 0.54, c2), p.fill(noise(H, W, g * 0.6, seed + 9) + (BAY - 0.5) * 0.3 < 0.34, tone_k(c, -0.12))


def choi(p, x, y, t):
    """The digger's little broom, and the dust it raises."""
    d = 5 * math.sin(t)
    p.fill((np.abs((XX - x - d) - (YY - y) * -0.55) < 2.6) & (YY > y - 62) & (YY < y - 12), "#4c2c28"), p.fill((np.abs((XX - x - d) - (YY - y) * -0.55) < 1.6) & (YY > y - 62) & (YY < y - 12), "#d89468")
    m = (YY >= y - 16) & (YY < y + 12) & (np.abs(XX - x - d + (YY - y) * 0.35) < 7 + (YY - y + 16) * 0.42)
    p.fill(nb(m), "#6c4420"), p.fill(m, "#f0c860"), p.fill(m & ((XX + YY * 0.4).astype(int) % 4 < 1), "#c08a34"), p.fill(m & (YY < y - 12), "#c8504a")
    r = rng(int(t * 10) + 3)
    for _ in range(16):
        X, Y = x + d + r.normal(0, 26), y + 8 + r.normal(0, 9)
        p.fill(np.hypot(XX - X, YY - Y) < r.uniform(0.8, 2.6), "#f0dcb8", 0.6)


def _manh(i, nen, them):
    @ve(3, 14)
    def f(p):
        nen_dat(p, *nen)
        p.sang_(180, 96, 190, "#ffe8b0", 0.34, 6)
        k = {1: 8, 2: 11, 3: 10, 4: 11, 5: 8, 6: 12, 7: 11, 8: 10}[i]
        them(p, False)
        phien(p, i, 180, 98, k)
        them(p, True)
        choi(p, 282, 148, p.q)
        p.mo_(0.4)

    f.__name__ = f"manh_{i}"
    CANH[f"manh_{i}"] = CANH.pop("f")


def _giun(p, sau):
    """An earthworm that has slept in a stroke, and roots."""
    if not sau:
        r = rng(6)
        for i in range(16):
            x, y, a = r.integers(0, W), r.integers(0, H), r.uniform(0, 6.28)
            for q in range(60):
                p.fill((np.abs(XX - x) < 1.2) & (np.abs(YY - y) < 1.2), "#8c6448")
                a += r.uniform(-0.3, 0.3)
                x, y = x + 1.6 * math.cos(a), y + 1.6 * math.sin(a)
        return
    for q in range(34):
        x, y = 96 + q * 1.3, 58 + 5 * math.sin(q * 0.32 + p.q)
        p.fill(np.hypot(XX - x, YY - y) < 3.4, "#8c4048"), p.fill(np.hypot(XX - x + 0.6, YY - y + 0.8) < 2.2, "#ff9c98" if q % 9 else "#ffc4b8")


def _bien(p, sau):
    """Wet boards, a rope round the stone, a crab."""
    if not sau:
        for y in range(0, H, 22):
            p.fill((YY >= y) & (YY < y + 2), "#4c3438"), p.fill((YY >= y + 2) & (YY < y + 4), "#c08c70")
        for i in range(26):
            p.fill(np.hypot((XX - (i * 97) % W) / 9, (YY - (i * 53) % H) / 3) < 1, "#8cc0d8", 0.4)
        return
    for q in range(150):
        x, y = 16 + q * 0.7, 30 + 22 * math.sin(q * 0.045) + q * 0.62
        p.fill(np.hypot(XX - x, YY - y) < 4.2, "#5c3c28"), p.fill(np.hypot(XX - x, YY - y) < 3.2, ("#e8c48c", "#c89c64")[q // 4 % 2])
    x, y = 74 + 3 * math.sin(p.q), 160
    for d in (-1, 1):
        for j in range(3):
            p.fill((np.abs(YY - y - j * 3 + 3 + d * (XX - x) * 0.1) < 1) & (np.abs(XX - x - d * 12) < 5), "#a83828")
        p.fill(np.hypot(XX - x - d * 13, YY - y + 9 + math.sin(p.q)) < 4, "#e8604c"), p.fill(np.hypot((XX - x - d * 3) / 1.4, (YY - y + 8) / 1.6) < 1, "#1c2030")
    p.fill(np.hypot((XX - x) / 10, (YY - y) / 6.5) < 1, "#8c3024"), p.fill(np.hypot((XX - x) / 9, (YY - y) / 5.5) < 1, "#ff7c5c")


def _co(p, sau):
    """The men of the chess game that stood on its back."""
    if not sau:
        for x in range(-20, W, 34):
            p.fill(np.abs(XX - x) < 0.8, "#b88858")
        return
    for i, (x, y, s, c) in enumerate(((58, 44, "xe", "#d8403c"), (86, 150, "mã", "#2c2c3c"), (44, 112, "tốt", "#d8403c"), (300, 48, "sĩ", "#2c2c3c"), (324, 96, "tốt", "#2c2c3c"), (118, 178, "xe", "#d8403c"))):
        y += 1.5 * math.sin(p.q + i) if i == 0 else 0
        p.fill(np.hypot(XX - x - 2, YY - y - 3) < 15, "#1c1424", 0.35), p.fill(np.hypot(XX - x, YY - y) < 14, "#6c4028"), p.fill(np.hypot(XX - x, YY - y) < 12.6, "#f4d8a0"), p.fill((np.hypot(XX - x, YY - y) < 11) & (np.hypot(XX - x, YY - y) > 9.8), c)
        duc(p, s, x, y, 1, c, "#fff4d8")


def _bo(p, sau):
    """Straw, clover, and the tongue that has polished it for twenty-one years."""
    if not sau:
        r = rng(8)
        for i in range(150):
            x, y, a = r.integers(0, W), r.integers(0, H), r.uniform(-0.6, 0.6)
            p.fill((np.abs(YY - y - (XX - x) * a) < 1) & (np.abs(XX - x) < 9), ("#f0cc70", "#c89838")[i % 2])
        return
    d = 6 * math.sin(p.q)
    p.fill(np.hypot((XX - 40) / 62, (YY - 74) / 46) < 1, "#4c2c28"), p.fill(np.hypot((XX - 40) / 60, (YY - 74) / 44) < 1, "#f0b45c"), p.fill(np.hypot((XX - 64) / 32, (YY - 86) / 27) < 1, "#ffd8b0")
    for y in (76, 94):
        p.fill(np.hypot((XX - 82) / 4, (YY - y) / 5) < 1, "#a86050")
    p.fill(np.hypot((XX - 34) / 5, (YY - 56) / 7) < 1, "#2c2024"), p.fill(np.hypot(XX - 36, YY - 53) < 2, "#ffffff")
    p.fill(np.hypot((XX - 92 - d) / 18, (YY - 103) / 7) < 1, "#a83c50"), p.fill(np.hypot((XX - 92 - d) / 16.6, (YY - 103) / 5.6) < 1, "#ff8c98"), p.fill((np.abs(YY - 103) < 0.7) & (np.abs(XX - 92 - d) < 13), "#d8606c")


def _dua(p, sau):
    """Leaves of pickled cabbage, on which the words have printed themselves."""
    if not sau:
        return
    for i, (x, y, a, s) in enumerate(((56, 52, 0.4, "Nồm"), (48, 130, -0.3, "cấy"), (314, 52, -0.4, "dưới"))):
        u, v = (XX - x) * math.cos(a) + (YY - y) * math.sin(a), -(XX - x) * math.sin(a) + (YY - y) * math.cos(a)
        m = np.hypot(u / 34, v / (19 + 2.4 * np.sin(u * 0.5))) < 1
        p.fill(sh(m, 3, 4) & ~m, "#1c1424", 0.3), p.fill(nb(m), "#5c6c20"), p.fill(m, "#d8d468"), p.fill(m & (noise(H, W, 8, i) > 0.55), "#bcc04c"), p.fill(m & (np.abs(v) < 2.4 - np.abs(u) * 0.03), "#f4f0b0")
        duc(p, s, x, y - 1, 2, "#6c7424", "#f0f0a0")
    for i in range(5):
        x, y = 40 + i * 70, 20 + (i * 53 + p.t * 5) % 150
        p.fill(np.hypot(XX - x, YY - y) < 2.4, "#f4f4d0", 0.7)


def _che(p, sau):
    """A cup of the stall by the banyan, and fifty years of drops."""
    if not sau:
        for i in range(30):
            p.fill(np.hypot((XX - (i * 71) % W) / 7, (YY - (i * 37) % H) / 5) < 1, "#8c5c38", 0.45)
        return
    x, y = 58, 128
    p.fill(np.hypot((XX - x - 4) / 28, (YY - y - 20) / 9) < 1, "#1c1424", 0.35)
    m = (YY > y - 20) & (YY < y + 20) & (np.abs(XX - x) < 20 - (YY - y + 20) * 0.16)
    p.fill(nb(m), "#28506c"), p.fill(m, "#f4f8fc"), p.fill(m & (XX > x + 8), "#c8dcec"), p.fill(m & (np.abs(YY - y - 2) < 2), "#4c8cc8"), p.fill(np.hypot((XX - x) / 20, (YY - y + 20) / 6) < 1, "#28506c"), p.fill(np.hypot((XX - x) / 18, (YY - y + 20) / 4.6) < 1, "#9cb440")
    for q in range(56):
        X = x + 6 * math.sin(q / 9 + p.q)
        p.fill(np.hypot(XX - X, YY - y + 26 + q) < 2.4 + q * 0.08, "#ffffff", max(0, 0.2 - q * 0.0035))
    for i in range(7):
        a = p.q + i
        p.fill(np.hypot((XX - 300 - i * 9) / 4, (YY - 30 - i * 17 - 3 * math.sin(a)) / 2.2) < 1, ("#6cb84c", "#9cd860")[i % 2])


def _tien(p, sau):
    """What lay under it every night, counted."""
    if not sau:
        for y in range(0, H, 40):
            p.fill((YY >= y) & (YY < y + 1.6), "#5c3430")
            for x in range((y // 40 % 2) * 30, W, 60):
                p.fill((np.abs(XX - x) < 0.9) & (YY >= y) & (YY < y + 40), "#5c3430")
        return
    r = rng(12)
    for i in range(34):
        x, y = (r.integers(12, 104), r.integers(20, 186)) if i % 2 else (r.integers(300, 352), r.integers(14, 110))
        p.fill(np.hypot((XX - x - 1.5) / 7.5, (YY - y - 2) / 6.4) < 1, "#1c1424", 0.35), p.fill(np.hypot((XX - x) / 7, (YY - y) / 6) < 1, "#8c5a1c"), p.fill(np.hypot((XX - x) / 6, (YY - y) / 5) < 1, "#ffcc48"), p.fill((np.abs(XX - x) < 1.6) & (np.abs(YY - y) < 1.6), "#8c5a1c")
        if (i + p.t) % 9 == 0:
            p.fill((np.abs(XX - x + 3) < 0.8) & (np.abs(YY - y + 3) < 4) | (np.abs(YY - y + 3) < 0.8) & (np.abs(XX - x + 3) < 4), "#ffffff")


def _reu(p, sau):
    """Moss, and a chisel."""
    if not sau:
        r = rng(3)
        for i in range(90):
            x, y = r.integers(0, W), r.integers(0, H)
            p.fill(np.hypot((XX - x) / 9, (YY - y) / 6) < 1, ("#4c7c44", "#64984c", "#3c6838")[i % 3], 0.7)
        return
    u, v = (XX - 62) * 0.8 + (YY - 120) * 0.6, -(XX - 62) * 0.6 + (YY - 120) * 0.8
    m = (np.abs(v) < 6) & (np.abs(u) < 44)
    p.fill(sh(m, 4, 5) & ~m, "#1c1424", 0.35), p.fill(nb(m), "#2c2434"), p.fill(m, "#8c98b0"), p.fill(m & (v < -2), "#dce4f0"), p.fill(m & (u < -14), "#b87848"), p.fill(m & (u < -14) & (v < -2), "#e0a874")


for _i, _nen, _them in ((1, ("#6c5c48", "#7c6c54"), _reu), (2, ("#8c6458", "#9c7464"), _bien), (3, ("#d0a068", "#dcb07c"), _co), (4, ("#a07848", "#b08858"), _bo), (5, ("#b89470", "#c8a47c"), _dua), (6, ("#7c5438", "#8c6444"), _giun), (7, ("#c89c64", "#d8ac74"), _che), (8, ("#a85c44", "#b46850"), _tien)):
    _manh(_i, _nen, _them)


@ve(3, 14)
def them_da(p):
    """The doorstep of the house, on its edge: under it the letters that nobody has seen for fifty years."""
    p.fill(YY >= 0, "#f4dcb0")
    d = np.kron(h_("n/nha_minh"), np.ones((4, 4, 1), np.uint8))
    p.dan(d, 176, 150)
    p.fill(YY >= 148, "#74bc54"), p.fill((YY >= 148) & (noise(H, W, 14, 3) + (BAY - 0.5) * 0.3 > 0.5), "#88cc60")
    p.fill(np.hypot((XX - 172) / 74, (YY - 168) / 18) < 1, "#4c3024"), p.fill(np.hypot((XX - 172) / 70, (YY - 167) / 15) < 1, "#6c4430"), p.fill(np.hypot((XX - 172) / 58, (YY - 166) / 10) < 1, "#5c3828")
    for x, y in ((130, 166), (206, 172)):
        for q in range(16):
            p.fill(np.hypot(XX - x - q, YY - y - 2.4 * math.sin(q * 0.5 + p.q)) < 1.8, "#ff9c98")
    phien(p, 6, 172, 106 + math.sin(p.q), 11)
    p.dan(np.kron(toi_(1, 0, 0, 1), np.ones((2, 2, 1), np.uint8)), 84, 198)
    p.dan(np.kron(nguoi_("phi", 1, 0), np.ones((2, 2, 1), np.uint8)), 262, 198)
    for i in range(4):
        p.fill((np.abs(XX - 238 - i * 9) < 0.9) & (YY > 98 - (i % 2) * 5) & (YY < 106 - (i % 2) * 5), "#ffd24d")


@ve(4, 8)
def khac_da(p):
    """At night, by one lamp: the best stone-cutter of the valley, sober."""
    p.troi(DEM, 0, 130), p.sao(110, 100), p.trang(56, 36, 15)
    p.doi(118, "#182448", 7, 0.02, 3)
    p.dan(h_("n/dinh_lang"), 268, 150, toi="#1c2850", m=0.56)
    p.fill(YY >= 142, "#2c3454"), p.fill((YY >= 142) & (noise(H, W, 12, 3) + (BAY - 0.5) * 0.3 > 0.5), "#384064")
    p.sang_(150, 134, 150, "#ffb450", 0.7, 8)
    q = phien(p, 1, 176, 122, 5, chu=False)
    for l in (150, 110, 74):
        p.fill(q & (np.hypot(XX - 128, YY - 176) + (BAY - 0.5) * 26 < l), "#ffd898", 0.16)
    p.fill(q & (np.hypot(XX - 128, YY - 176) + (BAY - 0.5) * 26 > 118), "#1c2450", 0.4)
    t = np.kron(nguoi_("chu_tinh", 2, 0, True), np.ones((3, 3, 1), np.uint8))
    p.dan(t, 92, 190)
    hit = p.t % 2 == 0
    x0, y0 = 124, 128
    p.fill((np.abs(YY - y0 - (XX - x0) * -0.12) < 1.8) & (XX > x0 - 8) & (XX < x0 + 16), "#dce4f0")
    p.fill((np.abs((XX - x0 + 12) + (YY - y0 + (8 if hit else 20)) * 0.9) < 2) & (np.abs(YY - y0 + (8 if hit else 20)) < 12), "#8c5838"), p.fill(np.hypot((XX - x0 + (10 if hit else 2)) / 7, (YY - y0 + (2 if hit else 20)) / 5) < 1, "#5c6478")
    if hit:
        r = rng(p.t + 4)
        for _ in range(26):
            a, l = r.uniform(-1.4, 1.4), r.uniform(4, 30)
            p.fill(np.hypot(XX - x0 - 16 - l * math.cos(a), YY - y0 - 2 - l * math.sin(a)) < 1.2, ("#fff4b0", "#ffb84c")[int(r.integers(2))])
    p.fill((np.abs(XX - 128) < 9) & (YY > 168) & (YY < 192), "#5c3424"), p.fill((np.abs(XX - 128) < 7) & (YY > 170) & (YY < 190), "#fff0b0"), p.fill(np.hypot((XX - 128) / 3, (YY - 182 - math.sin(p.q)) / 5) < 1, "#ff9c40"), p.fill((np.abs(XX - 128) < 10) & (YY >= 166) & (YY < 170), "#8c5838")
    p.fill(np.hypot((XX - 40) / 8, (YY - 184) / 10) < 1, "#4c3040"), p.fill(np.hypot((XX - 40) / 6.6, (YY - 184) / 8.6) < 1, "#b06848"), p.fill((np.abs(XX - 40) < 3) & (YY > 170) & (YY < 176), "#e8604c")
    p.mo_(0.4)


@ve(4, 7)
def bia_xua(p):
    """Long ago, one night: torches on two sides, and between them a man who has asked to be the one to break it."""
    p.troi(("#241424", "#3c2028", "#5c3030", "#8c4c38"), 0, 140)
    p.may_(6, 0, 70, ("#2c1a28", "#38202c", "#4c2c30"), 60, 0.4)
    p.doi(116, "#2c1c24", 8, 0.02, 4)
    p.fill(YY >= 138, "#4c3028"), p.fill((YY >= 138) & (noise(H, W, 14, 3) + (BAY - 0.5) * 0.3 > 0.52), "#5c3c30")
    trai = ("ong_thuan", "ba_dong", "chu_de", "ong_nghe", "co_vung", "buoi", "chu_da", "ba_to")
    phai = ("ong_chai", "ong_hao", "thay_nghien", "co_que", "chu_luoi", "ba_sua", "canh", "long")
    for l, s in ((trai, 1), (phai, -1)):
        for i, n in enumerate(l):
            x, y = 180 - s * (92 + (i % 4) * 22 + (i // 4) * 10), 150 + (i // 4) * 20 + (i % 2) * 4
            p.sang_(x + s * 8, y - 40, 44, "#ff9040", 0.40, 4)
    p.sang_(180, 150, 96, "#ffb060", 0.36, 6)
    for l, s in ((trai, 1), (phai, -1)):
        for i, n in enumerate(l):
            x, y = 180 - s * (92 + (i % 4) * 22 + (i // 4) * 10), 150 + (i // 4) * 20 + (i % 2) * 4
            p.dan(nguoi_(n, 2, 0, s > 0), x, y - ((p.t + i) % 4 == 0), toi="#7c4430", m=0.62)
            p.fill((np.abs(XX - x - s * 9) < 1.2) & (YY > y - 34) & (YY < y - 12), "#4c2c1c"), lua_(p, x + s * 9, y - 33, 5, i + 2)
    m = mieng(2) > 0
    q = np.zeros((H, W), bool)
    hh, ww = m.shape
    q[150 - hh + 6 : 156, 180 - ww // 2 : 180 - ww // 2 + ww] = m
    p.fill(nb(q), "#2c1c24"), p.fill(q, "#a08c88"), p.fill(q & (noise(H, W, 8, 5) > 0.55), "#b8a49c"), p.fill(q & ~sh(q, 2, 2), "#e8d0b8")
    for y in range(80, 146, 8):
        p.fill(q & (np.abs(YY - y) < 1) & ((XX * 7 + y * 3).astype(int) % 13 > 3) & sh(q, 6, 0) & sh(q, -6, 0), "#6c5458")
    p.dan(nguoi_("chu_tinh", 1, 0), 180, 184 - (p.t % 2), toi="#8c5438", m=0.45)
    r = rng(p.t + 2)
    for _ in range(12):
        p.fill(np.hypot(XX - 192 - r.normal(0, 7), YY - 150 - r.normal(0, 7)) < 1.1, "#fff0a0")
    r = rng(4)
    for i in range(16):  # the wind blows from both sides
        x, y = (r.integers(W) + p.t * (13 if i % 2 else -13)) % W, r.integers(20, 180)
        p.fill((np.abs(YY - y - 2 * np.sin(XX * 0.05 + i)) < 0.8) & (np.abs(XX - x) < 16), "#d8a080", 0.35)
    p.mo_(0.5, "#140810")


def ca_tam(p, x, y, k, back=False, thieu=(9,), chu=True, moi=()):
    """The whole stone with its foot at y, without the pieces that are missing; back: seen from behind."""
    m = mieng(k)
    if back:
        m = m[:, ::-1]
    h, w = m.shape
    X, Y = int(x - w / 2), int(y - h)
    M = np.zeros((H, W), int)
    y0, y1 = max(0, Y), min(H, Y + h)
    M[y0:y1, X : X + w] = m[y0 - Y : y1 - Y]
    for t in thieu:
        M[M == t] = 0
    q = M > 0
    for d in range(1, 6):
        p.fill(sh(q, d, d) & ~q, "#1c1424", 0.13)
    n = noise(H, W, 9, 33, 3) + (BAY - 0.5) * 0.22
    p.fill(q, "#a09cb0"), p.fill(q & (n > 0.56), "#aeaabc"), p.fill(q & (n < 0.36), "#9894a8"), p.fill(q & (YY > y - h * 0.13) & (n > 0.5), "#7c9c6c")
    e = max(1, k // 3)
    p.fill(q & (~sh(q, e, 0) | ~sh(q, 0, e)), "#e4e0e8"), p.fill(q & (~sh(q, -e, 0) | ~sh(q, 0, -e)), "#787490"), p.fill(q & nb(~q), "#403c58")
    s = q & ((M != sh(M, 1, 0)) | (M != sh(M, 0, 1)))
    p.fill(s, "#5c5874"), p.fill(sh(s, 1, 1) & q & ~s, "#d0ccd8")
    if chu:
        for i in range(1, 10):
            if i in thieu:
                continue
            ys, xs = np.where(m == i)
            cx, cy = X + (xs.min() + xs.max()) / 2 + ({2: -3, 6: 4}.get(i, 0) if back else 0), Y + ys.mean()
            l = [CHU[i - 1][1].rstrip(".").upper()] if back else xuong_dong(CHU[i - 1][0], 2 * (xs.max() - xs.min()) * 0.80)
            z = 2 if back else 1
            if back and i == 1:  # what stood there alone for twenty years
                duc(p, "HEO MAY", cx, cy - 15, 1, "#a84838"), duc(p, l.pop(), cx, cy + 3, 2, "#c84c34")
            for j, t in enumerate(l):
                duc(p, t, cx, cy + (j - (len(l) - 1) / 2) * 8 * z, z, "#c84c34" if i in moi else "#3c3850")
    return q


@ve(3, 12)
def bia_mat(p):
    """Its face, whole but for one corner through which the light comes."""
    p.troi(("#fcd8a0", "#ffe8c0", "#fff4dc"), 0, H)
    p.doi(150, "#b8cc84", 9, 0.02, 3), p.doi(168, "#8cb85c", 6, 0.03, 6)
    for i in range(7):
        a = -0.35 + i * 0.12 + 0.02 * math.sin(p.q)
        p.fill((np.abs((XX - 252) * math.sin(a) - (YY - 210) * math.cos(a)) < 5 + np.hypot(XX - 252, YY - 210) * 0.03) & (XX > 200), "#ffffff", 0.16)
    ca_tam(p, 180, 200, 4.4)
    p.fill(np.hypot((XX - 222) / 26, (YY - 178) / 22) < 1, "#fffbe0", 0.16)


@ve(3, 12)
def bia_lung(p):
    """Its back: one word on every piece, cut in haste, and the first of them cut anew."""
    p.troi(("#3c3464", "#5c4c7c", "#8c6c8c", "#d89c8c"), 0, H)
    p.doi(156, "#4c4464", 8, 0.02, 5)
    p.sang_(180, 120, 150, "#ffcc80", 0.4, 6)
    ca_tam(p, 180, 200, 4.4, back=True, moi=(1,))


@ve(4, 12)
def bia_dung(p):
    """The whole village round it, and nobody has opened his shop."""
    p.troi(("#6cc0f4", "#a4dcf8", "#d8f0f0", "#fff4d4"), 0, 110), p.may_(9, 6, 56, ("#f0f8ff", "#ffffff"))
    p.doi(92, "#94c88c", 9, 0.02, 4), p.doi(104, "#6cb45c", 7, 0.03, 7)
    for x, n in ((46, "n/dinh_lang"), (320, "n/thu_vien")):
        p.dan(h_(n), x, 128)
    dat_(p, 122, "#74bc54", "#88cc60")
    p.fill(np.hypot((XX - 180) / 150, (YY - 176) / 40) < 1, "#e0b880"), p.fill(np.hypot((XX - 180) / 146, (YY - 176) / 38) < 1, "#ecc894")
    xa = (("ong_dau", 62, 146), ("ba_dong", 84, 140), ("chu_noi", 106, 137), ("co_vung", 128, 135), ("chu_de", 232, 135), ("co_hong", 254, 137), ("kien", 276, 140), ("suong", 298, 146), ("ba_sua", 40, 154), ("te", 320, 154), ("man", 22, 164), ("tung", 338, 164))
    hang_nguoi(p, [(n, x, y, 0, 0) for n, x, y in xa])
    p.fill((np.abs(XX - 180) < 50) & (YY >= 160) & (YY < 174), "#4c2c28"), p.fill((np.abs(XX - 180) < 48) & (YY >= 161) & (YY < 173), "#d88868"), p.fill((np.abs(XX - 180) < 48) & (YY >= 161) & (YY < 164), "#f4b494")
    for x in range(134, 230, 12):
        p.fill((np.abs(XX - x) < 0.7) & (YY >= 164) & (YY < 173), "#8c4838")
    ca_tam(p, 180, 163, 2, chu=False)
    for i, x in enumerate((128, 140, 220, 232)):
        p.fill(np.hypot((XX - x) / 8, (YY - 172) / 6) < 1, "#3c8c40")
        for j in range(4):
            p.fill(np.hypot(XX - x + 5 - j * 3.4, YY - 170 + (j % 2) * 3) < 1.7, ("#ff7ca4", "#ffd24d", "#ffffff", "#ff8c5c")[(i + j) % 4])
    gan = (("ba_hoa", 86, 186), ("ong_thuan", 108, 190), ("thay_nghien", 130, 193), ("ta", 154, 196), ("chu_tinh", 180, 197), ("co_ngoan", 206, 196), ("ong_chai", 230, 193), ("ong_nghe", 252, 190), ("ong_hao", 274, 186), ("nhep", 66, 180), ("ri", 294, 180))
    hang_nguoi(p, [(n, x, y, 1, 0) for n, x, y in gan])
    r = rng(6)
    for i in range(22):
        x, y = (r.integers(W) + p.t * 6) % W, (r.integers(170) + p.t * 5) % 170
        p.fill((np.hypot((XX - x) / 2.2, (YY - y) / 1.3) < 1), ("#ffd24d", "#f4a040", "#c8e070")[i % 3])
