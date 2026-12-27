"""Version A interface: windows edged with patterned cement tiles (gạch bông)."""
from a_env import *
TEAL,TEALD,CREAM,CREAM2,OX,MUS,TXT,TXT2='#2f8a8c','#1f5a68','#fdf3dc','#f0dfbb','#b0433f','#f2b544','#3a2a48','#8a6f78'
def ts(rows,key): return spr(rows,key)
KEY=dict(t='#2f8a8c',d='#1f5a68',c='#fdf3dc',r='#c8463f',m='#f2b544',w='#ffffff')
TILE8=ts("""
ttcccctt
trtccttrt
""".strip(),KEY) if False else ts("""
dttccttd
ttccrctt
tccttccc
ccttmtcr
crtmttcc
ccctttct
ttcrcctt
dttccttd
""",KEY)
TILE8=ts("""
ddtcctdd
dmtcctmd
ttcrrctt
ccrmmrcc
ccrmmrcc
ttcrrctt
dmtcctmd
ddtcctdd
""",KEY)
def band(p,x,y,w,h):
    for j in range(0,h,8):
        for i in range(0,w,8): p.blit(TILE8[:min(8,h-j),:min(8,w-i)],x+i,y+j)
def window(p,x,y,w,h,title=None,fill=CREAM,shadow=True,b=8):
    if shadow: p.shade(np.ones((h,w),bool),x+3,y+4,col='#1b1530',k=.42)
    p.rect(x,y,w,h,INK); p.rect(x+1,y+1,w-2,h-2,'#fff9ea'); 
    band(p,x+2,y+2,w-4,b); band(p,x+2,y+h-2-b,w-4,b); band(p,x+2,y+2,b,h-4); band(p,x+w-2-b,y+2,b,h-4)
    q=b+2; p.rect(x+q,y+q,w-2*q,h-2*q,INK); p.rect(x+q+1,y+q+1,w-2*q-2,h-2*q-2,fill); p.rect(x+q+1,y+q+1,w-2*q-2,1,'#d9c39a'); p.rect(x+q+1,y+q+1,1,h-2*q-2,'#d9c39a')
    for cx,cy in((x,y),(x+w-b-4,y),(x,y+h-b-4),(x+w-b-4,y+h-b-4)):
        p.rect(cx,cy,b+4,b+4,INK); p.rect(cx+1,cy+1,b+2,b+2,OX); p.rect(cx+1,cy+1,b+2,1,'#e0776a'); p.rect(cx+1,cy+1,1,b+2,'#e0776a'); 
        c0=cx+b//2; c1=cy+b//2; p.rect(c0,c1,4,4,MUS); p.rect(c0+1,c1-1,2,6,MUS); p.rect(c0-1,c1+1,6,2,MUS); p.rect(c0+1,c1+1,2,2,OX)
    if title: ribbon(p,x+w//2,y-7,title)
def ribbon(p,cx,y,t):
    w=pf.width(t)*2+36; x=cx-w//2; h=26
    p.shade(np.ones((h,w),bool),x+2,y+3,col='#1b1530',k=.4)
    for s in(-1,1):
        q=x-9 if s<0 else x+w-5; p.rect(q,y+5,14,h-3,INK); p.rect(q+1,y+6,12,h-5,'#7f2c39'); e=q if s<0 else q+11
        for j in range(5): p.rect(q if s<0 else q+13-(4-abs(2-j))*0,y+5+j,0,0,INK)
    p.rect(x,y,w,h,INK); p.rect(x+1,y+1,w-2,h-2,OX); p.rect(x+1,y+1,w-2,2,'#dd7466'); p.rect(x+1,y+h-3,w-2,2,'#84303b'); p.frame(x+3,y+4,w-6,h-8,'#d9695c')
    p.text(t,cx,y+6,'#fff3d2',big=True,align='c',shadow='#6a2233')
def panel(p,x,y,w,h,fill=CREAM):
    """Small HUD plate: thin teal rim, tile strip on the left."""
    p.shade(np.ones((h,w),bool),x+2,y+3,col='#1b1530',k=.38); p.rect(x+1,y,w-2,h,INK); p.rect(x,y+1,w,h-2,INK); p.rect(x+1,y+1,w-2,h-2,TEAL); p.rect(x+1,y+1,w-2,1,'#6cc3bb'); p.rect(x+3,y+3,w-6,h-6,INK); p.rect(x+4,y+4,w-8,h-8,fill)
def slot(p,x,y,n=24,sel=False,empty=False):
    p.rect(x+1,y,n-2,n,INK); p.rect(x,y+1,n,n-2,INK); p.rect(x+1,y+1,n-2,n-2,MUS if sel else TEAL); p.rect(x+3,y+3,n-6,n-6,'#fff9ea' if sel else CREAM2 if not empty else '#e2cfa8'); p.rect(x+3,y+3,n-6,1,'#cdb58a'); p.rect(x+3,y+3,1,n-6,'#cdb58a')
    if sel: p.frame(x-1,y-1,n+2,n+2,'#ffffff')
def key(p,x,y,t):
    w=pf.width(t)+7; p.rect(x,y,w,13,INK); p.rect(x+1,y+1,w-2,9,'#ffffff'); p.rect(x+1,y+10,w-2,2,'#b9b3cf'); p.text(t,x+4,y+2,INK); return w
def hearts(p,x,y,n,tot=10,s=11,gap=13):
    for i in range(tot): p.blit(pic('tim' if i<n else 'timtrong',s),x+i*gap,y)
def dial(p,x,y,w=34,h=36,t=.17):
    """Tiny landscape window: the sun crosses it during the day."""
    p.rect(x,y,w,h,INK); p.rect(x+1,y+1,w-2,h-2,'#8fd6ee')
    for i,c in enumerate(('#6fc3e8','#8fd6ee','#b8e8ee','#e4f5e0')): p.rect(x+1,y+1+i*7,w-2,7,c)
    sx,sy=int(x+4+t*(w-10)),int(y+24-math.sin(t*math.pi)*22); yy,xx=np.mgrid[-6:7,-6:7]
    for r_,c in((6,'#ffe9a0'),(4.4,'#ffc93d')):
        m=xx**2+yy**2<=r_*r_
        for a,b in zip(*np.where(m)): 
            if x<sx+b-6<x+w-1 and y<sy+a-6<y+h-1: p.px(sx+b-6,sy+a-6,c)
    for i in range(1,w-1):
        a=int(5+3*math.sin(i*.22)+2*math.sin(i*.5)); p.rect(x+i,y+h-1-a-4,1,a+4,'#62ab4e'); b=int(4+2.5*math.sin(i*.31+2)); p.rect(x+i,y+h-1-b,1,b,'#3f8a4c')
    p.rect(x+w-13,y+h-13,7,6,'#fbe7bf'); 
    for j in range(4): p.rect(x+w-14-0+j,y+h-14-j,9-2*j,1,'#d4603f')
