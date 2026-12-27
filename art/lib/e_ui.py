"""Version E interface: cream boards in frames of green bamboo lashed with rope, titles on a strip of banana leaf, a dragonfly as cursor."""

from e_env import *

INKT, SUB, SHD, RED, GRN = "#4a2c42", "#93705e", "#ecd8ae", "#d23c3c", "#2f8f4a"
BAM = dict(D="#1f5a3c", w="#f6ffc4", l="#d6f486", g="#a0dc58", G="#6abc4c", n="#3f8f42", c="#f4e6a6", C="#caa866")
FILL, FILL2 = "#fff8e2", "#f8e8c0"


@functools.lru_cache(None)
def ong(n, seed=0):
    """A horizontal bamboo cane n pixels long, 7 rows (one spare row above and below for the joints)."""
    a = np.zeros((7, n, 4), np.uint8)
    row = {1: "D", 2: "l", 3: "g", 4: "G", 5: "D"}
    for y, c in row.items():
        a[y, :] = (*C(BAM[c]), 255)
    a[1:6, 0] = a[1:6, -1] = (*C(BAM["D"]), 255)
    a[2:5, 1] = a[2:5, n - 2] = (*C(BAM["c"]), 255)
    a[4, 1] = a[4, n - 2] = (*C(BAM["C"]), 255)
    a[2:5, 2] = a[2:5, n - 3] = (*C(BAM["D"]), 255)
    x = 16 + seed * 7 % 11
    while x < n - 12:
        a[0, x - 1 : x + 2] = a[6, x - 1 : x + 2] = (*C(BAM["D"]), 255)
        a[1, x - 1 : x + 2] = (*C(BAM["l"]), 255)
        a[5, x - 1 : x + 2] = (*C(BAM["G"]), 255)
        a[1:6, x] = (*C(BAM["n"]), 255)
        a[2:4, x + 1] = (*C(BAM["w"]), 255)
        x += 27
    return a


DAY = spr(
    """
.#####.
#rRrRr#
#RrRrR#
#rRrRr#
#RrRrR#
#rRrRr#
.#####.
""",
    {"#": "#6b4632", "r": "#f4d79c", "R": "#c99656"},
)


def khung(p, x, y, w, h, title=None, fill=FILL, shadow=True, tx=None):
    """Bamboo-framed board. x,y,w,h = outer edge of the canes; ends stick out 3 px."""
    if shadow:
        p.shade(np.ones((h, w), bool), x + 3, y + 4, col="#2a2048", k=0.38)
    p.rect(x + 4, y + 4, w - 8, h - 8, fill)
    p.rect(x + 5, y + 5, w - 10, 1, SHD)
    p.rect(x + 5, y + 5, 1, h - 10, SHD)
    v = ong(h + 6, 1).transpose(1, 0, 2)
    p.blit(v, x - 1, y - 3)
    p.blit(ong(h + 6, 4).transpose(1, 0, 2), x + w - 6, y - 3)
    p.blit(ong(w + 6, 2), x - 3, y - 1)
    p.blit(ong(w + 6, 5), x - 3, y + h - 6)
    for a in (x - 1, x + w - 6):
        for b in (y - 1, y + h - 6):
            p.blit(DAY, a, b)
    if title:
        la(p, x + w // 2 if tx is None else tx, y - 6, title)


def la(p, cx, y, t, col=("#54b04c", "#3c9848", "#2a7a42", "#1c5438")):
    """Title on a strip of banana leaf."""
    w = pf.width(t) + 34
    h = 17
    x = cx - w // 2
    yy, xx = np.mgrid[0:h, 0:w].astype(float)
    hh = 7.6 * np.minimum(1, np.minimum((np.maximum(xx - 3, 0) / 8) ** 0.6, (np.maximum(w - 2 - xx, 0) / 10) ** 0.6))
    q = np.abs(yy - 8) <= hh
    q[:, :3] = False
    a = np.zeros((h + 2, w + 2, 4), np.uint8)
    m = np.zeros((h + 2, w + 2), bool)
    m[1:-1, 1:-1] = q
    Y, X = np.mgrid[0 : h + 2, 0 : w + 2]
    put(a, m, col[1])
    put(a, m & (Y < 9), col[0])
    v = ((X + np.abs(Y - 9) * 1.0).astype(int) % 7 == 0) & ((X < 15) | (X > w - 14))
    put(a, m & v, col[2])
    put(a, m & (Y == 9) & ((X < 13) | (X > w - 13)), "#d6f486")
    e = nb(m) & ~m
    put(a, e, col[3])
    a[9, 0:4] = (*C(col[3]), 255)
    p.shade(m, x + 1, y + 2, col="#2a2048", k=0.35)
    p.blit(a, x - 1, y - 1)
    p.text(t, cx + 1, y + 5, "#ffffff", align="c", shadow="#1c5438")
    return x, w


def the(p, x, y, w, h, rim="#6abc4c", fill=FILL, dk="#1f5a3c", shadow=True):
    """Small plate with rounded corners for the play screen."""
    m = np.ones((h, w), bool)
    for a, b in ((0, 0), (0, 1), (1, 0)):
        for u in (a, h - 1 - a):
            for v in (b, w - 1 - b):
                m[u, v] = False
    if shadow:
        p.shade(m, x + 1, y + 2, col="#2a2048", k=0.34)
    a = np.zeros((h, w, 4), np.uint8)
    put(a, m, dk)
    i = np.zeros_like(m)
    i[1:-1, 1:-1] = m[1:-1, 1:-1]
    i &= ~(nb(~m))
    put(a, i, rim)
    j = np.zeros_like(m)
    j[3:-3, 3:-3] = True
    put(a, j, fill)
    k = np.zeros_like(m)
    k[1, 3:-3] = True
    k[3:-3, 1] = True
    put(a, k & i, "#d6f486" if rim == "#6abc4c" else "#ffffff")
    for u in (3, h - 4):
        for v in (3, w - 4):
            put(a, (np.arange(h)[:, None] == u) & (np.arange(w)[None] == v), rim)
    p.blit(a, x, y)


def o(p, x, y, n=20, sel=False, empty=False, tint=None):
    """Bag slot."""
    f = "#ffe48a" if sel else tint or ("#f3e2b8" if not empty else "#efdcb0")
    e = "#e0862e" if sel else "#d3b27e"
    p.rect(x + 1, y, n - 2, n, e)
    p.rect(x, y + 1, n, n - 2, e)
    p.rect(x + 1, y + 1, n - 2, n - 2, f)
    p.rect(x + 1, y + 1, n - 2, 1, "#fff2bc" if sel else "#e3cc98")
    p.rect(x + 1, y + 1, 1, n - 2, "#fff2bc" if sel else "#e3cc98")
    if sel:
        p.frame(x - 1, y - 1, n + 2, n + 2, "#a34a24")
        [p.px(a, b, p_) for a, b, p_ in ()]


DIG = {
    c: r.split()
    for c, r in zip(
        "0123456789",
        (
            "### #.# #.# #.# ###",
            ".#. ##. .#. .#. ###",
            "### ..# ### #.. ###",
            "### ..# .## ..# ###",
            "#.# #.# ### ..# ..#",
            "### #.. ### ..# ###",
            "### #.. ### #.# ###",
            "### ..# ..# .#. .#.",
            "### #.# ### #.# ###",
            "### #.# ### ..# ###",
        ),
    )
}


def num(p, x, y, t):
    """Quantity in a slot corner: 3x5 digits on a dark tab, right-aligned at x."""
    w = 4 * len(t) + 1
    p.rect(x - w, y, w, 7, "#40283c")
    for i, c in enumerate(t):
        for j, r in enumerate(DIG[c]):
            for k, q in enumerate(r):
                if q == "#":
                    p.px(x - w + 1 + 4 * i + k, y + 1 + j, "#ffffff")


def wrap(t, w):
    out = [""]
    for q in t.split(" "):
        n = (out[-1] + " " + q).strip()
        if pf.width(n) > w:
            out.append(q)
        else:
            out[-1] = n
    return out


def im(p, name, x, y):
    p.blit(S[name], x, y)


def giua(p, name, x, y, n=20):
    a = S[name]
    p.blit(a, x + (n - a.shape[1]) // 2, y + (n - a.shape[0] + 1) // 2)


def phim(p, x, y, t):
    w = pf.width(t) + 5
    p.rect(x, y, w, 11, "#40283c")
    p.rect(x + 1, y + 1, w - 2, 7, "#ffffff")
    p.rect(x + 1, y + 8, w - 2, 2, "#b8b4c0")
    p.text(t, x + 3, y + 1, "#40283c")
    return w


def tx(p, t, x, y, col=INKT, align="l", sd=SHD):
    return p.text(t, x, y, col, align=align, shadow=sd)


def tims(p, x, y, n, tot=10, gap=8):
    for i in range(tot):
        p.blit(S["tim" if i < n else "timtrong"], x + i * gap, y)


def xuat(p, f):
    """Handheld screens had 15-bit colour: round every channel to 5 bits, then enlarge 6x with hard pixels."""
    a = p.a.astype(np.uint16) >> 3
    p.a[:] = ((a << 3) | (a >> 2)).astype(np.uint8)
    p.out(f, 6)
