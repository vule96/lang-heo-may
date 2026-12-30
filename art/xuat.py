"""Packs everything the game draws: assets/hinh.png + hinh.json (sprites by name), nguoi.png, chan_dung/*.png, chu.txt (font), lang.png (village map)."""

import os
import sys
import json
import cv2
import unicodedata
from noi_that import *
import ca  # these add their icons to VAT
import mon
import do_moi
import ham
import nha_minh
import lang_moi
import hoi
import roi
import cho
import ghe
import bat_ngo
import ket_cuc
import thu
import ve_dat
import nguoi
import pixfont as pf
from ca_lang import spec
from bien_dang import bien_dang
from chan_dung import bust
import bo_nha
import nha_lon
import ve_dat
from ve_dat import luu_png
import do_go  # furniture to the measure of people
import dat_cuoc
import nam_moi
import le_lang
import bia
import hang  # adds its lamps and its cart to it

OUT = "../assets"
A = {}


def lam_tron(a):
    q = a[..., :3].astype(np.uint16) >> 3
    a = a.copy()
    a[..., :3] = ((q << 3) | (q >> 2)).astype(np.uint8)
    a[a[..., 3] == 0] = 0
    return a


for n, a in VT.items():
    A["v/" + n] = a
for n, (a, cx, sn) in NHA.items():
    if n in ve_dat.NHA4:
        q = ve_dat.NHA4[n]
        A["n/" + n] = q[0]
        for m in (1, 2, 3):
            if q[m].shape != q[0].shape or not np.array_equal(q[m], q[0]):
                A[f"n/{n}.{m}"] = q[m]
        continue
    if n == "cay_da":
        continue
    A["n/" + n] = a
    A["n/" + n + ".3"] = tuyet_mai(a, *sn) if sn else tang_tuyet(a, 5)
for n, a in ND.items():
    A["p/" + n] = a
for n, a in VAT.items():
    A["i/" + n] = a
for n, two in ca.KIND.items():
    A[f"b/{n}.0"], A[f"b/{n}.1"] = two
for n, a in do_moi.SIGN.items():
    A["u/" + n] = a
for n, a in do_moi.THAM.items():
    A["p/" + n] = a
for n, a in do_moi.CHUONG.items():
    A["p/" + n] = a
for n, a in do_moi.CONG.items():
    if n + ".0" not in VT:
        A["v/" + n] = a
for n, a in lang_moi.BE.items():
    A["a/" + n] = a
for n, a in hoi.HOI.items():
    A[("u/" if n[:2] == "i_" else "h/") + n] = a
for n, a in ham.HAM.items():
    A["m/" + n] = a
A.update(thu.xuat())
A["v/mu_rom"] = nguoi.mu_rom()
for lv in range(4):  # the player's house by size and roof
    for i, roof in enumerate(nha_minh.ROOFS):
        for m in range(4):
            A[f"n/nha_minh{lv + 1}.{i}" + (f".{m}" if m else "")] = nha_lon.nha_minh(lv, roof, m)[0]
for i, roof in enumerate(nha_minh.ROOFS):  # a sample of each roof
    b = bo_nha.Nha(22, 22, 0, 1)
    bo_nha.lop(b, b.o(0, 0, 22, 22), roof, b.xx, b.yy, "ong")
    A[f"n/mau_mai.{i}"] = b.a
CUA = {n: int(NHA[n][1]) for n in ve_dat.NHA4 if NHA[n][1] is not None}  # where the doors are, from the left edge
json.dump(CUA, open(f"{OUT}/cua_nha.json", "w"), separators=(",", ":"))
MUA_CAY = json.load(open("../data/cay_trong.json")) if os.path.exists("../data/cay_trong.json") else []
SEASON = {c["id"]: c["mua"][0] for c in MUA_CAY}
for n, (u, r) in CAY.items():
    A[f"c/{n}.3"] = u
    A[f"c/{n}.4"] = r
    A["i/hat_" + n] = goi_hat(VAT[n] if n in VAT else r, SEASON.get(n, 0) % 4)
A["c/0"], A["c/1"], A["c/2"] = S["hat"], S["c_mam"], S["c_non"]
A.update(dat_cuoc.DAT)
A.update(nam_moi.NAM)
A.update(le_lang.LE)
A.update(bia.BIA)
heo = {("#80d052", "#d0b070"), ("#d2f27c", "#ecd8a0"), ("#42a04a", "#a08450"), ("#256f48", "#6c5438")}


def heo_(a):
    a = a.copy()
    k = (a[..., 0].astype(np.int32) << 16) | (a[..., 1].astype(np.int32) << 8) | a[..., 2]
    for u, v in heo:
        a[(k == int(u[1:], 16)) & (a[..., 3] > 0), :3] = C(v)
    return a


A["c/heo"] = heo_(S["c_khoai"])
for n in ("tim", "timtrong", "chuon", "mat_nd", "nang", "mua") + tuple(k for k in S if k[:2] in ("n_", "i_")):
    A["u/" + n] = S[n]
try:
    import f_ic

    [A.__setitem__("u/" + k, S[k]) for k in S if k[:2] in ("n_", "i_")]
except Exception as e:
    print("f_ic", e)


def u_(n, s, sw=None):
    A["u/" + n] = spr(s, dict(PAL, **(sw or {})))


def bieu_tuong(q, h):
    """A thing of the village as small as a square of the calendar, with a rim of its own."""
    ys, xs = np.nonzero(q[..., 3])
    q = q[ys.min() : ys.max() + 1, xs.min() : xs.max() + 1].astype(np.float32)
    k = h / max(q.shape[:2])
    al = q[..., 3] / 255
    size = (round(q.shape[1] * k), round(q.shape[0] * k))
    c, al = cv2.resize(q[..., :3] * al[..., None], size, interpolation=cv2.INTER_AREA), cv2.resize(al, size, interpolation=cv2.INTER_AREA)
    c = c / np.maximum(al, 1e-3)[..., None]
    c = np.clip(c + (c - cv2.GaussianBlur(c, (0, 0), 1)) * 0.8, 0, 255)
    z = np.pad(al > 0.4, 1)
    o = np.zeros((*z.shape, 4), np.uint8)
    o[1:-1, 1:-1, :3], o[..., 3] = c, z * 255
    o[(cv2.dilate(z.astype(np.uint8), cv2.getStructuringElement(cv2.MORPH_CROSS, (3, 3))) > 0) & ~z] = (*C("#3c2838"), 255)
    return o


for n_, h_ in (("den_sao", 24), ("nguoi_tuyet", 25), ("lua_trai0", 25), ("trong_cai", 22), ("thuyen_do", 26)):
    A["u/i_" + n_] = bieu_tuong(A.get("v/" + n_, A.get(f"v/{n_}.0")), h_)

MAY_ = """
......####......
....##wwww##....
...#wwwwwwww#...
..#wwwwwwwwww##.
.#wwwwwwwwwwwww#
.#wwwwwwwwwwwww#
#wwwwwwwwwwwwwwx#
#xwwwwwwwwwwwxx#.
.##############..
"""
u_("may", MAY_, {"#": "#7a94b8", "x": "#c8d8ec"})
u_(
    "tuyet",
    MAY_
    + "................\n..u....u...u....\n.uwu..uwu.uwu...\n..u....u...u....\n.....u...u......\n....uwu.uwu.....\n.....u...u......",
    {"#": "#7a94b8", "x": "#c8d8ec", "u": "#9ccaf0"},
)
u_(
    "bao",
    MAY_ + ".....YY..Y......\n....YY..YY......\n...YYYY.YYY.u...\n.u..YY...YY..u..\n..u.Y....Y....u.\n.u.......u......",
    {"#": "#4a4a70", "w": "#8a8ab0", "x": "#6a6a94", "u": "#7cc0f0"},
)
u_(
    "bao_tuyet",
    MAY_ + "..u..u...u...u..\n.uwu..u.uwu.u...\n..u.u....u....u.\n.u.uwu.u..u.uwu.\n....u.uwu....u..\n......u.........",
    {"#": "#4a4a70", "w": "#a8b4d4", "x": "#8894b8", "u": "#ffffff"},
)
BONG = "...##########...\n..#wwwwwwwwww#..\n.#wwwwwwwwwwww#.\n.#wwwwwwwwwwww#.\n%s\n.#wwwwwwwwwwww#.\n..#wwwwwwwwww#..\n...###ww#####...\n.....#ww#.......\n......##........"
for n, r in dict(
    tim="w##ww##w|#rr##rr#|#rrrrrr#|w#rrrr#w|ww#rr#ww",
    than="www##www|www##www|www##www|wwwwwwww|www##www",
    hoi="ww###www|wwwww#ww|www##www|wwwwwwww|www#wwww",
    nhac="www####w|www#ww#w|www#ww#w|w###w###|w##ww##w",
    gian="w#ww#www|w#ww##ww|wwwwwwww|w##ww#ww|ww#ww#ww",
    mo_hoi="wwwuwwww|wwuuwwww|wuuuuwww|wuuuuwww|wwuuwwww",
    ngu="w####www|www#w###|ww#www#w|w####w##|wwwwwwww",
    cham="wwwwwwww|w##w##w#|w##w##w#|wwwwwwww|wwwwwwww",
    y="wwYYYwww|wYYYYYww|wYYYYYww|wwYYYwww|ww###www",
    doi="wwwwwwww|#wwwwww#|#YyYyYy#|w#nnnn#w|ww####ww",
    om="ww####ww|w#gggg#w|w#g#g##w|w#gggg#w|ww####ww",
    sua="www##www|ww#ww#ww|w#wuuw#w|w#uuuu#w|ww####ww",
    len="ww####ww|w#XwwX#w|#wwXXww#|w#XwwX#w|ww####ww",
    trung="www##www|ww#WW#ww|ww#WW#ww|ww#Ww#ww|www##www",
    le="w##ww##w|wwwwwwww|wuuwwuuw|wuuwwuuw|wuwwwwuw",
    buon="wwwwwwww|w##ww##w|wwwwwwww|ww####ww|w#wwww#w",
    so="w##ww##w|w#WwwW#w|wwwwwwww|w#w##w#w|ww#ww#ww",
    tay_do="ww#w#w#w|ww#r#r#r|#w#rrrr#|r##rrrr#|w#rrrr#w",
    tay_xanh="ww#w#w#w|ww#B#B#B|#w#BBBB#|B##BBBB#|w#BBBB#w",
).items():
    u_("b_" + n, BONG % "\n".join(".#ww" + x + "ww#." for x in r.split("|")), {"#": "#40283c", "u": "#6cc0f0", "B": "#3c80d8"})
u_(
    "sao",
    "......#......\n.....#Y#.....\n.....#Y#.....\n####YYYY####.\n#YyyYYYYYYj#.\n.#YYYYYYYj#..\n..#YYYYYj#...\n..#YYYYYj#...\n.#YYYj#YYj#..\n.#Yj##.##Yj#.\n.###.....###.",
)
u_("khoa", "...####...\n..#nnno#..\n..#n##o#..\n.########.\n.#YYYYYj#.\n.#YY##Yj#.\n.#YY##Yj#.\n.#jjjjjj#.\n.########.")
u_("mui_ten", "..##..\n..#r#.\n###rr#\n#rrrrr\n###rr#\n..#r#.\n..##..")
u_(
    "qua",
    "....#..#....\n...#Y##Y#...\n....#YY#....\n.##########.\n#rrrrYYrrrR#\n#rrrrYYrrrR#\n.##########.\n.#rrrYYrrR#.\n.#rrrYYrrR#.\n.#rrrYYrrR#.\n.#RRRjjRRR#.\n.##########.",
)


def o_che(sang, giua, toi):
    """An open umbrella, held up in the rain."""
    a = np.zeros((34, 30, 4), np.uint8)
    vien = C("#40283c")

    def cham(x, y, c):
        a[y, x, :3] = C(c) if isinstance(c, str) else c
        a[y, x, 3] = 255

    for y in range(13, 33):
        cham(22, y, "#8a5c3c" if y < 30 else "#5a3a2c")
    for x in range(1, 29):
        u = (x - 14.5) / 14
        top = int(round(13 - 11.5 * max(0, 1 - u * u) ** 0.5))
        day = 14 - (1 if x % 9 in (4, 5, 6) else 0)
        for y in range(top, day + 1):
            cham(
                x,
                y,
                vien if y in (top, day) or x in (1, 28) else sang if x < 9 - (y - 6) // 3 else toi if x > 20 else giua,
            )
    for x in (10, 19):
        for y in range(4, 13):
            cham(x, y, toi if x > 14 else giua if y > 8 else toi)
    cham(14, 0, vien)
    cham(15, 0, vien)
    return a


for n_, c_ in enumerate(
    (
        ("#ff9c8c", "#e85c5c", "#b83c50"),
        ("#a8d4f8", "#6ca4e4", "#4878bc"),
        ("#ffe48c", "#f4bc4c", "#cc8c34"),
        ("#b4e89c", "#78c070", "#4c9058"),
        ("#e0b8f0", "#b484d4", "#8860ac"),
    )
):
    A[f"u/o{n_}"] = o_che(*c_)
# tools in the hand: as drawn (raised), a quarter turn (struck)
TAY_ = dict(cuoc="cuoc", liem="liem", riu="riu", bua="bua", tuoi="binh_tuoi", can="can_cau")
TAY_ |= {f"{t}{b}": f"{k}.{b}" for t, k in TAY_.items() for b in range(1, 7)}
TAY_["vot"] = "vot"
for t, k in TAY_.items():
    a = VAT[k]
    a = (
        np.pad(a, ((0, 16 - a.shape[0]), (0, 16 - a.shape[1]), (0, 0)))
        if a.shape[0] <= 16 and a.shape[1] <= 16
        else a[:16, :16]
    )
    A[f"t/{t}.0"] = a
    A[f"t/{t}.1"] = np.rot90(a, -1).copy()
    A[f"t/{t}.2"] = np.rot90(a, 2).copy()
    A[f"t/{t}.3"] = np.rot90(a, 1).copy()


def goi(items, W):
    """Shelf packing, tallest first."""
    o = {}
    x = y = hh = 0
    for n, a in sorted(items.items(), key=lambda t: (-t[1].shape[0], t[0])):
        h, w = a.shape[:2]
        if x + w > W:
            x = 0
            y += hh + 1
            hh = 0
        o[n] = (x, y, w, h)
        x += w + 1
        hh = max(hh, h)
    return o, y + hh


def ghi():
    global A
    o, H = goi(A, 1024)
    im = np.zeros((H, 1024, 4), np.uint8)
    for n, (x, y, w, h) in o.items():
        im[y : y + h, x : x + w] = lam_tron(A[n])
    ghi_png(im, f"{OUT}/hinh.png")
    json.dump(o, open(f"{OUT}/hinh.json", "w"), separators=(",", ":"))
    print("hinh", im.shape, len(o), os.path.getsize(f"{OUT}/hinh.png") // 1024, "KB")


def ghi_png(im, f):
    """RGBA picture as a palette PNG when it has few colours."""
    from PIL import Image

    f32 = im.view(np.uint32)[..., 0]
    u, k = np.unique(f32, return_inverse=True)
    if len(u) <= 256:
        p = Image.fromarray(k.reshape(f32.shape).astype(np.uint8), "P")
        c = u.view(np.uint8).reshape(-1, 4)
        p.putpalette(c[:, :3].tobytes())
        p.info["transparency"] = bytes(c[:, 3])
        p.save(f, transparency=bytes(c[:, 3]))
    else:
        Image.fromarray(im).save(f)


def toi():
    """The player: a row for every face he makes, under each other for his straw hat, without it, and for the wedding."""
    fw, fh = nguoi.FW, nguoi.FH
    P1 = nguoi.TOI
    L = (dict(P1, hat="rom"), P1, dict(P1, ao="the", c="#2f4a9a", c2="#ffd870", quan="#fff4e8", hat="dong", hat_args=("#2f4a9a",), khanran=False))
    N = len(nguoi.NET)
    im = np.zeros((fh * len(L) * N, 36 * fw, 4), np.uint8)
    for r_, (q, m) in enumerate((q, m) for q in L for m in nguoi.NET):
        for j, (d, f) in enumerate([(d, f) for d in ("xuong", "len", "trai") for f in range(9)] + [(d, f) for d in ("xuong", "len", "trai") for f in (20, 21, 22)]):
            im[r_ * fh : (r_ + 1) * fh, j * fw : (j + 1) * fw] = nguoi.frame(q, d, f, m)
    ghi_png(lam_tron(im), f"{OUT}/nguoi_choi.png")
    print("nguoi choi", im.shape, os.path.getsize(f"{OUT}/nguoi_choi.png") // 1024, "KB")


def net(ai):
    """What everybody feels, seen from the front and from the side: only what differs from his resting face."""
    NET = ("nham", "vui", "met", "xanh", "gian", "buon", "ngac", "ngai", "ret", "ngap")
    W, x, y, hh, o, l = 1024, 0, 0, 0, [], []
    for _, s in ai:
        for d in ("xuong", "trai"):
            a = nguoi.frame(s, d, 0)
            q = [nguoi.frame(s, d, 0, m) for m in NET]
            z = [(b != a).any(-1) for b in q]
            ys, xs = np.where(np.any(z, 0))
            if not len(ys):  # the little folk keep a straight face
                o.append([0] * 6)
                continue
            x0, y0, w, h = xs.min(), ys.min(), xs.max() - xs.min() + 1, ys.max() - ys.min() + 1
            if x + w * len(NET) > W:
                x, y, hh = 0, y + hh, 0
            o.append([int(v) for v in (x, y, w, h, x0, y0)])
            for i, (b, m) in enumerate(zip(q, z)):
                l.append((y, x + i * w, np.where(m[..., None], b, 0)[y0 : y0 + h, x0 : x0 + w]))
            x, hh = x + w * len(NET), max(hh, h)
    im = np.zeros((y + hh, W, 4), np.uint8)
    for y, x, b in l:
        im[y : y + b.shape[0], x : x + b.shape[1]] = b
    ghi_png(lam_tron(im), f"{OUT}/net.png")
    json.dump(dict(net=NET, o=o), open(f"{OUT}/net.json", "w"), separators=(",", ":"))
    print("net", im.shape, os.path.getsize(f"{OUT}/net.png") // 1024, "KB")


def dan_net():
    L = json.load(open("../data/dan_lang.json"))
    net([(p["id"], spec(p)) for p in L] + bien_dang(L, spec))


def di():
    """Everybody from three sides: standing, two steps, on a stool; then what they feel, and the player."""
    L = json.load(open("../data/dan_lang.json"))
    fw, fh = nguoi.FW, nguoi.FH
    n = 12
    cols = 4
    ai = [(p["id"], spec(p)) for p in L] + bien_dang(L, spec)
    im = np.zeros((((len(ai) + cols - 1) // cols) * fh, cols * n * fw, 4), np.uint8)
    for i, (_, s) in enumerate(ai):
        for j, (d, f) in enumerate([(d, f) for d in ("xuong", "len", "trai") for f in (0, 1, 2, 9)]):
            im[(i // cols) * fh : (i // cols + 1) * fh, ((i % cols) * n + j) * fw : ((i % cols) * n + j + 1) * fw] = (
                nguoi.frame(s, d, f)
            )
    ghi_png(lam_tron(im), f"{OUT}/nguoi.png")
    print("nguoi", im.shape, os.path.getsize(f"{OUT}/nguoi.png") // 1024, "KB")
    net(ai)
    toi()
    da = [int(nguoi.SKIN[s.get("skin", "sang")][0][1:], 16) for _, s in ai]
    ngoi = [0 if s.get("hat") == "nam" else nguoi.dang(s)["L"] - nguoi.GHE for _, s in ai]  # how much lower a head is when they sit
    json.dump(dict(w=fw, h=fh, cot=cols, ds=[i for i, _ in ai], da=da, ngoi=ngoi), open(f"{OUT}/nguoi.json", "w"))


def dan():
    di()
    L = json.load(open("../data/dan_lang.json"))
    ai = [(p["id"], spec(p)) for p in L] + bien_dang(L, spec)
    os.makedirs(f"{OUT}/chan_dung", exist_ok=True)
    T_ = 0
    for ten, s in ai:
        if len(sys.argv) > 2 and ten not in sys.argv[2:]:
            continue
        im = np.concatenate([bust(s, m) for m in (None, "cuoi", "buon", "gian", "ngac", "ngai")], 1)
        f = f"{OUT}/chan_dung/{ten}.png"
        ghi_png(lam_tron(im), f)
        T_ += os.path.getsize(f)
    print("chan dung", T_ // 1024, "KB")
    w, h = 106, 116
    im = np.zeros(((len(L) + 9) // 10 * h, 10 * w, 4), np.uint8)
    for i, p in enumerate(L):
        q = bust(spec(p), None, 1.02)
        im[i // 10 * h : i // 10 * h + q.shape[0], i % 10 * w : i % 10 * w + q.shape[1]] = q
    ghi_png(lam_tron(im), f"{OUT}/nho.png")
    print("nho", im.shape, os.path.getsize(f"{OUT}/nho.png") // 1024, "KB")


def chu():
    """One line per glyph: code advance x,y pixels packed as rows of bits from row -6."""
    base = [chr(c) for c in range(32, 127)] + list("–—…×·“”‘’°★♥→←↑↓")
    v = "aăâeêioôơuưyAĂÂEÊIOÔƠUƯY"
    vi = {
        unicodedata.normalize("NFC", a + t) for a in v for t in ("", "\u0300", "\u0301", "\u0303", "\u0309", "\u0323")
    } | set("đĐ")
    o = []
    for c in base + sorted(vi):
        if c not in pf.G and len(c) == 1 and ord(c) > 0x2000:
            continue
        px, adv = pf.glyph(c)
        rows = [0] * 17
        for x, y in px:
            rows[y + 6] |= 1 << x
        o.append(f"{ord(c):x} {adv} " + " ".join(f"{r:x}" for r in rows))
    open(f"{OUT}/chu.txt", "w").write("\n".join(o))
    print("chu", len(o))


def lang():
    import subprocess

    subprocess.run([sys.executable, "tranh_lang.py"], check=True)


if __name__ == "__main__":
    os.makedirs(OUT, exist_ok=True)
    w = sys.argv[1] if len(sys.argv) > 1 else "all"
    for k, f in dict(hinh=ghi, dan=dan, chu=chu, lang=lang, toi=toi, net=dan_net, di=di).items():
        if w == k or w == "all" and k not in ("toi", "net", "di"):
            f()
