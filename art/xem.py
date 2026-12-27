"""xem.py out.png id[:mood] ... -> big portraits side by side, to judge details."""

import sys
from ca_lang import *

L = {p["id"]: p for p in json.load(open("../data/dan_lang.json"))}
q = sys.argv[2:]
n = min(len(q), 6)
r = (len(q) + n - 1) // n
a = np.zeros((H * r, W * n, 3), np.uint8)
a[:] = C("#cdeeb0")
for i, t in enumerate(q):
    d, _, m = t.partition(":")
    b = bust(spec(L[d]), m or None)
    y, x = (i // n) * H, (i % n) * W
    z = b[..., 3] > 0
    a[y : y + H, x : x + W][z] = b[z][:, :3]
cv2.imwrite(sys.argv[1], cv2.resize(a, None, fx=1.9, fy=1.9, interpolation=cv2.INTER_NEAREST)[..., ::-1])
