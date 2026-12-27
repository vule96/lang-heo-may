"""Plain flat renderer for icon checks and as base for other styles."""
from kit import *; from icons import I
BASE=dict(wood='#b9793f',metal='#8fa3ad',copper='#c9713c',bamboo='#c9a14a',leaf='#6aa843',lime='#a9cf62',green='#4b8a3f',red='#c9402f',yellow='#f2c33d',gold='#e9b13c',white='#f4f1e6',tan='#c99a5b',cloth='#d9bf93',brown='#8a5334',cream='#f1dfb8',paper='#f3e7cc',amber='#d98a2b',blue='#4f86ad',orange='#e4793a',stone='#98999c',cloud='#e6ebf0',pink='#f0a3b1',dark='#2c2530',blank='#d8cdbb')
def role(r,pal=BASE,hi='#fff6d8',lo='#3a2350',k=(.32,.30)):
    b=r.rstrip('+-'); c=pal[b]
    return mix(c,hi,k[0]) if r.endswith('+') else mix(c,lo,k[1]) if r.endswith('-') else c
def draw(c,name,x,y,s,ink='#2c2530',ow=4.5,pal=BASE,**kw):
    c.save(); c.translate(x,y); c.scale(s/100,s/100); last=None; lw=1
    for k,r,p,w in (I[name] if isinstance(name,str) else name):
        col=role(r,pal,**kw)
        if k=='F':
            c.drawPath(p,paint(col)); 
            if ow: c.drawPath(p,paint(ink,w=ow*(w**.6)))
            last=p; lw=w
        elif k=='N': c.drawPath(p,paint(col))
        elif k=='L':
            if ow: c.drawPath(p,paint(ink,w=w+ow*1.6))
            c.drawPath(p,paint(col,w=w))
        else:
            c.save(); 
            if last is not None: c.clipPath(last,skia.ClipOp.kIntersect,True)
            c.drawPath(p,paint(col) if k=='f' else paint(col,w=w)); c.restore()
            if ow and k=='f' and last is not None: c.drawPath(last,paint(ink,w=ow*(lw**.6)))
    c.restore()
