"""Everybody's sprite from the front, the side and behind, four times enlarged."""

from ca_lang import *
from nguoi import *

L = json.load(open("../data/dan_lang.json"))
n = 13
cw, ch = 32 * 3 + 4, 44
r = (len(L) + n - 1) // n
a = np.zeros((ch * r, cw * n, 3), np.uint8)
a[:] = C("#9cdc66")
for i, p in enumerate(L):
    s = spec(p)
    for j, (d, f) in enumerate((("xuong", 0), ("trai", 1), ("len", 0))):
        q = frame(s, d, f)
        y, x = (i // n) * ch + 1, (i % n) * cw + j * 32
        z = q[..., 3] > 0
        a[y : y + FH, x : x + FW][z] = q[z][:, :3]
cv2.imwrite(
    "/tmp/ng.png",
    cv2.resize(
        a, None, fx=1.5 if len(sys.argv) < 2 else 3, fy=1.5 if len(sys.argv) < 2 else 3, interpolation=cv2.INTER_NEAREST
    )[..., ::-1],
)
