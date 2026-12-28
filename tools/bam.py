"""Plays the Windows build under Wine with real key presses and mouse moves: drive.py out-prefix < script"""
import sys, time, subprocess
from Xlib import X, XK, display
from Xlib.ext import xtest
d = display.Display(); root = d.screen().root; out = sys.argv[1]
def find(w, best=None):
    for c in w.query_tree().children:
        try:
            g = c.get_geometry(); a = c.get_attributes()
            if a.map_state == X.IsViewable and g.width > 400 and (best is None or g.width*g.height >= best[1]): best = (c, g.width*g.height)
        except Exception: pass
        best = find(c, best) if best is None else best
    return best
def key(name, ms=60):
    k = d.keysym_to_keycode(XK.string_to_keysym(name)); xtest.fake_input(d, X.KeyPress, k); d.sync(); time.sleep(ms/1000); xtest.fake_input(d, X.KeyRelease, k); d.sync(); time.sleep(.08)
def shot(n): subprocess.run(['import', '-window', 'root', f'{out}{n}.png'])
for l in sys.stdin:
    a = l.split()
    if not a: continue
    if a[0] == 'focus':
        for _ in range(60):
            w = find(root)
            if w: break
            time.sleep(.5)
        time.sleep(1.5)
        if w: w[0].set_input_focus(X.RevertToParent, X.CurrentTime); d.sync(); g = w[0].get_geometry(); print('window', g.x, g.y, g.width, g.height, w[0].get_wm_name())
        else: print('no window')
    elif a[0] == 'key': key(a[1], int(a[2]) if len(a) > 2 else 60)
    elif a[0] == 'combo':
        ks = [d.keysym_to_keycode(XK.string_to_keysym(x)) for x in a[1:]]
        for k in ks: xtest.fake_input(d, X.KeyPress, k); d.sync(); time.sleep(.05)
        for k in ks[::-1]: xtest.fake_input(d, X.KeyRelease, k); d.sync(); time.sleep(.05)
    elif a[0] == 'type':
        for c in a[1]: key(c)
    elif a[0] == 'move': xtest.fake_input(d, X.MotionNotify, x=int(a[1]), y=int(a[2])); d.sync(); time.sleep(.1)
    elif a[0] in ('down', 'up'): xtest.fake_input(d, X.ButtonPress if a[0] == 'down' else X.ButtonRelease, int(a[1]) if len(a) > 1 else 1); d.sync(); time.sleep(.08)
    elif a[0] == 'click':
        xtest.fake_input(d, X.MotionNotify, x=int(a[1]), y=int(a[2])); d.sync(); time.sleep(.1); b = int(a[3]) if len(a) > 3 else 1
        xtest.fake_input(d, X.ButtonPress, b); d.sync(); time.sleep(.08); xtest.fake_input(d, X.ButtonRelease, b); d.sync(); time.sleep(.1)
    elif a[0] == 'wait': time.sleep(float(a[1]))
    elif a[0] == 'shot': shot(a[1])
