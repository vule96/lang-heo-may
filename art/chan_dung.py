"""bust(spec, mood) -> 168x184 RGBA portrait. mood None = the person's own resting expression."""

from guong import *


def tay_ao(v, b, c):  # belly and shoulder folds of a heavy trunk
    dk = tone(c, -0.42)
    v.L("M20,104 Q34,110 40,118", dk, 1.5, b)
    v.L("M86,103 Q76,110 71,118", dk, 1.5, b)


def bust(p, mood=None, k=K):
    nu, kid = p.get("sex", "nu") == "nu", p.get("age", "lon") == "tre"
    sk = SKIN[p.get("skin", "sang")]
    h = HAIR[p.get("hair", "den")]
    s = p.get("toc", "dai" if nu else "ngan_nam")
    o2 = tone(sk[2], -0.45)
    v = Ve(int(round(104 * k)), int(round(114 * k)), k, dy=p.get("dy", 2), dx=p.get("dx", 0))
    e = dict(NET[p.get("net", "vui")])
    own = p.get("mieng")
    e.setdefault("mouth", "vui")
    if own:
        e["mouth"] = own
    if mood and mood != "vui":
        keep = own
        e = dict(TAM[mood])
        if mood == "cuoi" and keep in ("ho", "khenh", "sun", "vang", "mom_cuoi", "trau"):
            e["mouth"] = keep
        if mood in ("buon", "gian") and keep == "mom":
            e["mouth"] = "mom"
    w0, w1, w2, w3, h0, h1, base = DAU[p.get("dau", "be" if kid else "xoan" if nu else "vuong")]
    bk, bw, bh, nk, hx, hy = DANG[p.get("dang", "be" if kid else "thuong")]
    hx += p.get("hx", 0)
    hy += p.get("hy", 0)
    rot = math.radians(e.get("rot", 0) if not p.get("thang") else 0)
    co, si = math.cos(rot), math.sin(rot)

    def F(x, y, hair=False):
        s_ = (
            float(np.interp(y, (18, 42, 60, 73, 83), (w0, w0, w1, w2, w3)))
            if not (hair and y > 60)
            else w1 + (1 - w1) * min(1, (y - 60) / 70)
        )
        X, Y = CX + (x - CX) * s_, 62 + (y - 62) * (h1 if y > 62 and not hair else h0 if y <= 62 else 1)
        X, Y = X - 53, Y - 86
        return 53 + X * co - Y * si + hx, 86 + X * si + Y * co + hy

    T = lambda x, y: F(x, y, True)
    B = lambda x, y: (53 + (x - 53) * bw, 118 - (118 - y) * bh)
    cum = p.get("cum", 1.0)  # features drawn closer together (heavy faces) or wider apart

    def at(ax, ay):
        X, Y = F(CX + 2.4 + (ax - CX - 2.4) * cum, 66 + (ay - 66) * cum)
        q = p.get("fs", 1.0)
        return lambda x, y: (X + ((x - ax) * co - (y - ay) * si) * q, Y + ((x - ax) * si + (y - ay) * co) * q)

    # behind the head
    v.wp = T
    toc_sau(v, s, h)
    if p.get("dang") == "cong":
        v.wp = None
        hu = v.F(
            "M8,118 Q4,92 24,82 Q40,76 52,88 L60,118 Z",
            p.get("c", "#7fd084") if p.get("ao") != "gi_le" else "#f8ecd6",
            INK,
            2,
        )
        v.f("M8,118 Q4,92 24,82 Q12,96 18,118 Z", tone(p.get("c", "#7fd084"), 0.2), hu)
    v.wp = B
    b = v.m(BODY[bk or ("nu" if nu else "nam")])
    v.ring(b, INK, 2)
    v.put(b, "#ffffff")
    CLOTH[p.get("ao", "co_tron")](v, b, p.get("c", "#7fd084"), p.get("c2", "#ffd870"), sk, nu)
    if p.get("dang") in ("map", "beo", "lun_map"):
        tay_ao(v, b, p.get("c", "#7fd084"))
    # neck: from the jaw down to the collar
    v.wp = None
    tx, ty = F(53, 70)
    bx, by = B(53, 94)
    q = (8.2 if nu or kid else 12.0) * nk
    cy_ = B(53, 86)[1]
    n = v.F(
        f"M{tx-q},{ty} L{tx+q},{ty} L{bx+q*1.03},{cy_-1} Q{bx+q*.7},{by-1} {bx},{by} Q{bx-q*.7},{by-1} {bx-q*1.03},{cy_-1} Z",
        sk[1],
        o2,
        1 if p.get("ao") in ("ao_dai", "the") else 2,
    )
    cx_, cyy = F(53, 83)
    v.f(f"M{tx-q-2},{ty-4} h{2*q+4} V{cyy+1} Q{bx+2},{cyy+6.5} {tx-q-2},{cyy+2.5} Z", sk[2], n)
    if p.get("ao") in ("ao_dai", "the"):
        v.wp = B
        v.F(
            (
                "M42.5,82 Q53,88 63,81 L64.4,88 Q53,94.6 41.4,88 Z"
                if nk < 1.3
                else "M37,81 Q53,89 69,80 L70.4,88 Q53,96 35.6,88 Z"
            ),
            p["c"] if p["ao"] == "ao_dai" else "#fff8ec",
            tone(p["c"], -0.5),
            1,
        )
    if p.get("khanco"):
        v.wp = B
        khan_co(v, p["khanco"])
    if p.get("khanran"):
        v.wp = B
        khan_ran(v)
    v.wp = F
    if p.get("dau") in ("map", "bu", "le") or p.get("cam_doi"):  # double chin
        z = v.F(ell(53.4, 82.0, 15.5, 7.4), sk[1], o2, 2)
        v.f(ell(53, 80.6, 13.5, 6.0), mix(sk[0], sk[1], 0.5), z)
    tai = p.get("tai", "thuong")
    cover = s in ("dai", "bob", "ngo_nu", "xoan_nu", "vai") or p.get("hat") == "moqua"
    if not cover:
        r = dict(thuong=(4.4, 6.6), to=(6.8, 9.2), dai=(4.8, 9.4), nho=(3.4, 4.8), nhon=(4.6, 8.0))[tai]
        x0 = 29.4 - (2.4 if tai == "to" else 0)
        y0 = 60.4 + (2.2 if tai == "dai" else 0)
        if tai == "nhon":
            v.F("M32,54 L22,48 Q23,62 32,68 Z", sk[0], o2, 2)
        else:
            v.F(ell(x0, y0, *r), sk[0], o2, 2)
            v.L(f"M{x0-1.4},{y0-3} Q{x0+1.6},{y0-.4} {x0-.8},{y0+3.2}", sk[2], 1.4)
        if tai == "to":
            v.F(ell(74.4, 59.4, 4.6, 8.0), sk[1], o2, 2)
    f = v.F(FACE[base], sk[0], o2, 2)
    v.f("M71.8,50 Q72,66 65.4,73 Q59,81 53,86 L56,78 Q64.6,71.6 67.6,60 Z", sk[1], f)
    v.f("M28,20 H76 V50 Q52,45 28,52 Z", sk[1], f)
    if p.get("dau") in ("map", "bu", "le", "be_bu"):
        v.L("M35.4,77 Q38,72.4 43,73.2", sk[2], 1.3, f)
        v.L("M65.4,72.6 Q69,72.4 70,76", sk[2], 1.3, f)
    if p.get("dau") == "vuong" or p.get("dau") == "mom":
        v.L("M52,80.6 q1.8,-1 3.6,0", sk[2], 1.3)
    marks = list(p.get("vet", ())) + list(e.get("dau", ()))
    if p.get("hong", nu or kid) and "ma_do" not in marks and "say" not in marks and "son_ma" not in marks:
        bc = mix(sk[0], "#f47a80", 0.42)
        for x, y in ((36.6, 70), (66, 69.6)):
            v.f(ell(x, y, 4.2, 2.6), bc, f)
    flat = ("ma_do", "say", "quang_tham", "hop_ma", "bot", "son_ma", "lem")
    for m_ in marks:
        if m_ in flat:
            dau_vet(v, m_, sk, at, f)
    # features
    ek = p.get("mat", "to" if nu else "nam") if not kid else p.get("mat", "be")
    ir = p.get("iris", "nau")
    lk = e.get("look", p.get("look", (0.2, 0)))
    fr = e.get("eye")
    if fr and ek == "hat" and fr == "cuoi":
        fr = "cuoi"
    rest = not mood or mood == "vui"
    if rest and p.get("nham"):
        fr = p["nham"]
    for sd, ax in ((-1, 41.4), (1, 63.0)):
        v.wp = at(ax, 62.4)
        kd = fr or ek
        if p.get("chot") and sd == p["chot"]:
            kd = "bang"
        elif e.get("nhay") and sd > 0:
            kd = "cuoi"
        con_mat(v, sd, kd, ir, sk, e.get("lid", 0), lk, nu, e.get("mo", 0))
    if p.get("chot"):
        v.wp = F
        v.L("M27,46 L37,57 M46,55 L76,42" if p["chot"] < 0 else "M28,44 L56,56 M70,56 L76,50", "#1c1424", 2.2)
    v.wp = at(55.6, 68)
    mui(v, p.get("mui", "cham" if nu or kid else "thuong"), sk, f)
    v.wp = F
    for m_ in marks:
        if m_ not in flat + ("nong_ngu", "mo_hoi", "le", "tuc", "cau_may", "bang_mui"):
            dau_vet(v, m_, sk, at, f)
    rk = p.get("rau")
    mr = HAIR[p.get("mau_rau", p.get("hair", "den"))]
    if rk in ("quai", "lun", "dai", "ria_quai"):
        rau(v, "quai" if rk == "ria_quai" else rk, mr)
    if rk not in ("quai", "dai"):
        v.wp = at(54, 74.2)
        mieng_(v, e["mouth"], sk, nu, f)
    elif e["mouth"] in ("ha", "toe", "nhe", "meu", "o_to", "o", "ngap", "vang", "tau", "thang"):
        v.wp = at(54, 74.2)
        mieng_(v, e["mouth"], sk, False, f)
    v.wp = at(54, 74.2)
    if rk in ("mep", "de", "ghi_dong", "ca_tre", "chom_cam", "be"):
        rau2(v, rk, mr)
    if p.get("dang") == "cong" and False:
        pass
    v.wp = T
    if p.get("hat") != "moqua":
        toc_truoc(v, s, h, p.get("mai"))
    top = {
        "to": 11.4,
        "to_xech": 10.6,
        "to_cup": 10.4,
        "to_tron": 12.0,
        "be": 11.6,
        "nam": 9.4,
        "loi": 11.0,
        "tron": 9.6,
        "phuong": 8.8,
    }.get(ek, 7.6) + (1 if fr in ("cuoi", "het") and ek in ("ti", "gia", "sau") else 0)
    mk = p.get("may", "manh" if nu or kid else "thuong")
    mc = p.get("mau_may") or (h[1] if p.get("hair") == "bac" else h[2])
    if mc == h[1] and p.get("hair") == "bac":
        mc = "#b8b0c0" if p.get("skin", "sang") in ("sang", "nhot", "thuong") else "#e8e4ee"
    for sd, ax in ((-1, 41.0), (1, 63.2)):
        v.wp = at(ax, 62.4)
        chan_may(v, sd, mk, mc, e.get("tilt", 0), e.get("lift", 0) + (e.get("lech", 0) if sd > 0 else 0), top)
    v.wp = F
    for m_ in marks:
        if m_ in ("nong_ngu", "mo_hoi", "le", "tuc", "cau_may", "bang_mui"):
            v.wp = at(52.6, 55) if m_ == "cau_may" else at(56, 66) if m_ == "bang_mui" else F
            dau_vet(v, m_, sk, at, f)
    if p.get("kinh"):
        v.wp = F
        kinh2(v, p["kinh"])
    if p.get("khuyen") and not cover or p.get("khuyen") == "to":
        v.wp = F
        v.F(ell(29.6, 68.8 if tai != "dai" else 73, 2.0, 2.6), "#ffd870", "#a8642c", 1)
        v.F(ell(29.6, 72.8, 1.6, 2.2), "#7ce0c0", "#2a7a6a", 1) if p["khuyen"] == "to" else None
    ht = p.get("hat")
    v.wp = T
    if p.get("dy_non"):
        v.wp = lambda x, y: T(x, y + p["dy_non"])
    if ht:
        if ht == "non" and p.get("quai", True):
            v.wp = F
            quai(v, *(p["quai"] if isinstance(p.get("quai"), tuple) else ()))
            v.wp = T
        HAT[ht](v, *p.get("hat_args", ()))
    if p.get("cai"):
        v.wp = T
        cai_dau(v, p["cai"])
    v.wp = None
    for fn in p.get("them", ()):
        fn(v)
    return v.a


def rau2(v, k, h):
    """Beards that sit on the mouth, not on the jaw."""
    o = h[2]
    if k == "mep":
        v.F("M42.6,73 Q48,68.6 54,71.2 Q60,68.6 65.4,72.4 Q60,76 54,74.2 Q48,77 42.6,73 Z", h[1], o, 1)
    if k == "de":
        v.F("M47,72.4 Q54,69.6 61,72 Q57,74 54,73.4 Q50,74.6 47,72.4 Z", h[1], o, 1)
        v.F("M49.4,79 Q54,77.4 58.6,79 Q59,90 54.6,99 Q49,90 49.4,79 Z", h[1], o, 1)
        v.L("M53,82 Q53,90 54.4,95", h[0], 1.2)
    if k == "ghi_dong":
        v.F(
            "M54,71 Q46,68.8 42.4,73 Q38.4,75.6 35.6,70.6 Q35.6,77.8 42,77.4 Q49,77 54,73.8 Q59.6,77 66,76.6 Q71.6,76.6 72,69.8 Q69,74.8 65.4,72.2 Q61,68.4 54,71 Z",
            h[1],
            o,
            1,
        )
    if k == "ca_tre":
        for sd in (-1, 1):
            v.L(f"M{54+sd*1.6},71.8 Q{54+sd*8},72 {54+sd*9.6},80 Q{54+sd*10.6},88 {54+sd*8.6},95", o, 3.0)
            v.L(f"M{54+sd*1.6},71.8 Q{54+sd*8},72 {54+sd*9.6},80 Q{54+sd*10.6},88 {54+sd*8.6},95", h[1], 1.6)
    if k == "chom_cam":
        v.F("M50.6,79.4 Q54,78 57.4,79.4 Q57.4,84.6 54,86 Q50.8,84.6 50.6,79.4 Z", h[1], o, 1)
    if k == "be":
        v.L("M47.6,71.6 h4.4 M55.6,71.6 h4.6", o, 1.4)


def kinh2(v, k):
    c = "#4a3a58"

    def mat_kinh(m, fill=None, a=0.14):
        v.a[m, :3] = (v.a[m, :3] * (1 - a) + np.array(C(fill or "#ffffff")) * a).astype(np.uint8)
        e = nb(nb(m)) & ~m
        v.put(e, c)

    if k in ("tron", "vuong", "ram", "to"):
        for x, r in ((41, 9.4 if k == "to" else 8.6), (63, 8.0 if k == "to" else 7.4)):
            mat_kinh(
                v.m(ell(x, 61.6, r, 8.6 if k != "to" else 10.0) if k != "vuong" else rect(x - r, 55, 2 * r, 12.6, 3)),
                "#2a2038" if k == "ram" else None,
                0.82 if k == "ram" else 0.14,
            )
        v.L("M49.6,60 Q52.6,58 55.4,60", c, 2.0)
        v.L("M32,59 L28,57", c, 2.0)
        v.L("M36,56.6 l4,-1", "#ffffff", 1.6)
        v.L("M59,56.6 l3.4,-.8", "#ffffff", 1.6)
    if k == "nua":  # half-moon reading glasses low on the nose
        for x, r in ((42.6, 7.4), (62.4, 6.4)):
            mat_kinh(v.m(f"M{x-r},66 h{2*r} q0,7 {-r},7 q{-r},0 {-r},-7 Z"))
        v.L("M50.4,67 Q53,65.4 56,67", c, 1.8)
        v.L("M35,66.4 L29,60", c, 1.6)
    if k == "mot":
        mat_kinh(v.m(ell(63, 62, 7.0, 7.8)))
        v.L("M69.4,66 Q75,78 70,92", "#d8a83c", 1.5)


def cai_dau(v, k):
    """Something pinned in the hair."""
    if k == "hoa":
        [
            v.F(ell(74 + 4.4 * math.cos(a), 32 + 4.4 * math.sin(a), 3.0, 3.0), "#ffffff", "#c86a8a", 1)
            for a in np.arange(5) * 1.2566
        ]
        v.F(ell(74, 32, 2.2, 2.2), "#ffd24d", None)
    if k == "no":
        v.F("M72,24 L62,17 L62,31 Z", "#f2543f", "#7a1c34", 2)
        v.F("M72,24 L82,17 L82,31 Z", "#d83c3c", "#7a1c34", 2)
        v.F(ell(72, 24, 2.8, 3.2), "#ff8a78", "#7a1c34", 1)
    if k == "tram":
        v.F("M58,13 L82,3 L83,6 L60,16 Z", "#ffd24d", "#8a5a1c", 1)
        v.F(ell(82.6, 4.4, 3.0, 3.0), "#4ac8a0", "#1c6a5a", 1)
    if k == "bong_dau":
        v.F("M58,10 Q72,2 80,14 Q72,20 62,17 Z", "#ffe0ea", "#c86a8a", 1)
        [v.F(ell(66 + i * 4, 11 + i * 1.6, 2.6, 2.6), "#f48eb0", "#a84a6c", 1) for i in range(3)]
    if k == "sen":  # a wreath of water lilies
        for x, y, r in ((30, 27, 6.4), (42, 20, 7.6), (55, 17, 8.6), (68, 20, 7.6), (77, 28, 6.2)):
            for a in np.arange(5) * 0.6 - 1.2:
                X, Y = x + r * 0.62 * math.sin(a), y - r * 0.5 * math.cos(a)
                q = f"M{x + 1.6},{y + 2} Q{X + r * 0.5},{Y} {x + r * math.sin(a)},{y - r * math.cos(a)} Q{X - r * 0.5},{Y} {x - 1.6},{y + 2} Z"
                v.F(q, "#ffd8e6" if abs(a) > 1 else "#fff4f8", "#c8708c", 1)
            v.F(ell(x, y + 0.6, r * 0.24, r * 0.2), "#ffd24d", None)
        v.L("M24,33 Q52,13 82,34", "#4aa86c", 2.2)
    if k == "but":
        v.L("M22,50 L40,44", "#5a3a2c", 4.0)
        v.L("M22,50 L40,44", "#ffc83c", 2.0)


def chen(v, tay="#7fd084", sk=SKIN["sang"], c=("#6cc4e8", "#4490c8", "#c4f0ff", "#2a4a7a")):
    """Both hands offering a cup of tea."""
    dy = 6
    T = lambda d: tf(P(d), dy=dy)
    for x, y in ((66, 82), (73, 80)):
        v.L(T(f"M{x},{y+4} q-3,-3 0,-6 q3,-3 0,-6"), "#ffffff", 1.6)
    m = v.F(T("M58,92 L81,92 Q81,103 75,108 L64,108 Q58,103 58,92 Z"), c[0], c[3], 2)
    v.f(T("M74,92 L81,92 Q81,103 75,108 L70,108 Q74,102 74,92 Z"), c[1], m)
    v.f(T("M61,95 L64,95 L65,104 L63,102 Z"), c[2], m)
    v.F(T("M58,90.5 Q69.5,87 81,90.5 Q81,94.5 69.5,95 Q58,94.5 58,90.5 Z"), c[2], c[3], 2)
    v.F(T("M61.5,91 Q69.5,89 77.5,91 Q77,93.4 69.5,93.8 Q62,93.4 61.5,91 Z"), "#b8d24a", None)
    for s_, x in ((1, 52), (-1, 87)):
        X = lambda t: x + s_ * t
        g = v.F(
            T(
                f"M{X(-9)},116 Q{X(-7)},99 {X(1)},96 Q{X(9)},95 {X(11)},98 Q{X(12)},101 {X(9)},102 Q{X(12)},104 {X(9)},106 L{X(9)},116 Z"
            ),
            sk[0],
            tone(sk[2], -0.45),
            2,
        )
        v.f(T(f"M{X(-9)},116 Q{X(-6)},103 {X(1)},101 L{X(3)},116 Z"), sk[1], g)
        v.L(T(f"M{X(9)},101.6 L{X(2)},101.6"), sk[2], 1.4)
        v.L(T(f"M{X(9)},105.6 L{X(2)},105.6"), sk[2], 1.4)
        w = v.F(T(f"M{X(-22)},118 Q{X(-18)},100 {X(-7)},98 L{X(-1)},118 Z"), tay, tone(tay, -0.5), 2)
        v.L(T(f"M{X(-7)},99 L{X(-2)},116"), tone(tay, 0.6), 1.8, w)
