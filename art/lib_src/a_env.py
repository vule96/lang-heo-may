"""Version A: environment painters, all at native pixels."""
from pix import *; import actors
R=np.random.default_rng
G=dict(hi='#c3e681',lt='#9ad165',b='#8bc65c',sh='#7dba57',dk='#5a9f4c',dp='#327050',ol='#1f4d45')
def cells(v,cw=2,ch=3):
    """Sample a field on staggered little bricks so colour borders step like grass blades."""
    h,w=v.shape; yy,xx=np.mgrid[:h,:w]; r=yy//ch; x=((xx+(r%2)*(cw//2+0))//cw)*cw; return v[np.minimum(r*ch+ch//2,h-1),np.minimum(x,w-1)]
def grass(p,seed=1,mask=None,cols=None):
    c=cols or G; h,w=p.h,p.w; v=noise(h,w,95,seed,3)*.7+noise(h,w,16,seed+1,2)*.3; v=cells(v); m=np.ones((h,w),bool) if mask is None else mask
    p.a[m]=C(c['b']); p.a[m&(v>.60)]=C(c['lt']); p.a[m&(v<.36)]=C(c['sh'])
def road(pts,w): return brush(sample(spline(pts),4)[0][0],w,(0,0))
WEED=dict(a='#c3e681',b='#62ab4e',c='#2c6a4d',y='#f0dc8a',z='#c9a152',w='#ffffff',o='#1f4d45',r='#ff8fa8',s='#8a5a45',t='#c98d55')
WEEDS=[spr(q,WEED) for q in ('''
.....a.......
..a..ab...a..
..ab.ab..ab..
...abab.ab..a
a..abbcab..ab
ab.abcbbb.ab.
.abbbcbbbabb.
..abbccbbbb..
..cbbbcbbbc..
...ccccccc...
''','''
...y....y....
..yz.y.yz..y.
...z.yz.z.yz.
.y..zyz.z.z..
yz.zz.zzzz...
.zzyzzzyz.zy.
..zzzyzzzzz..
...zssszzs...
''','''
..ww.........
.wyyw..rr....
..ww..ryyr...
...b...rr.ww.
...b...b.wyyw
.a.b.a.b..ww.
.ab.bab.ab.b.
..abbbbbbab..
..cbbcbbbbc..
...cccccc....
''','''
..........tt.
.t......tts..
.ts...tts....
..tsttts.tt..
...tsstttss..
.ttts.ssss...
tss..........
''')]
T1=['#..','#.#','###'],['.#.','##.','.##'],['#...','#.#.','.##.','.#..'],['..#','#.#','.##'],['#.#']
def tufts0(p,n,seed,ok,cols=None):
    c=cols or G; r=R(seed)
    for _ in range(n):
        x,y=int(r.integers(2,p.w-6)),int(r.integers(2,p.h-6))
        if not ok[y:y+4,x:x+4].all(): continue
        s=T1[r.integers(len(T1))]; col=c['dk'] if r.random()<.62 else c['hi']
        for j,l in enumerate(s):
            for i,q in enumerate(l):
                if q=='#': p.px(x+i,y+j,col)
def tufts(p,n,seed,ok,cols=None):
    tufts0(p,n,seed,ok,cols); r=R(seed+77); c=cols or G      # tiny clover specks
    for _ in range(n*2):
        x,y=int(r.integers(2,p.w-6)),int(r.integers(2,p.h-6))
        if ok[y:y+3,x:x+3].all(): p.px(x,y,c['sh']); p.px(x+1,y,c['dk'] if r.random()<.3 else c['sh']); p.px(x+(r.random()<.5),y-1,c['lt'])
def flowers(p,n,seed,ok,pal=('#ffffff','#ffe27a','#ff9fb8','#c9b4ff'),area=None):
    r=R(seed); x0,y0,x1,y1=area or (0,0,p.w,p.h)
    for _ in range(n):
        x,y=int(r.integers(x0+2,x1-4)),int(r.integers(y0+2,y1-5))
        if not ok[y-1:y+4,x-1:x+3].all(): continue
        k=pal[r.integers(len(pal))]; mid='#f2a93c' if k!='#ffe27a' else '#d9793a'
        if r.random()<.55:
            for a,b in((1,0),(0,1),(2,1),(1,2)): p.px(x+a,y+b,k)
            p.px(x+1,y+1,mid); p.px(x+1,y+3,G['dk'])
        else: p.px(x,y,k); p.px(x+1,y,k); p.px(x,y+1,k); p.px(x+1,y+1,mid); p.px(x,y+2,G['dk'])
def blobmask(path,seed=0,amp=3.,scale=9,w=W,h=H):
    """Path mask with an uneven hand-cut edge."""
    m=mask(path,w,h,aa=False)>0; d=cv2.distanceTransform(m.astype(np.uint8),cv2.DIST_L2,3)-cv2.distanceTransform((~m).astype(np.uint8),cv2.DIST_L2,3)
    return d+(noise(h,w,scale,seed,2)-.5)*2*amp>0
def dirt(p,m,seed=3):
    p.a[m]=C('#e6c88e'); v=cells(noise(p.h,p.w,26,seed,3),3,2); p.a[m&(v>.62)]=C('#f3dcab'); p.a[m&(v<.32)]=C('#d6b277')
    up=m&~np.roll(m,1,0); dn=m&~np.roll(m,-1,0); sd=(m&~np.roll(m,1,1))|(m&~np.roll(m,-1,1))
    p.a[sd]=C('#c49b63'); p.a[dn]=C('#f8e8bf'); p.a[up]=C('#a97f4e'); u2=np.roll(up,1,0)&m; p.a[u2]=C('#c49b63')
    r=R(seed); ys,xs=np.where(m&np.roll(m,4,0)&np.roll(m,-4,0)&np.roll(m,5,1)&np.roll(m,-5,1))
    for i in r.integers(0,len(ys),max(4,len(ys)//210)):
        x,y=xs[i],ys[i]; p.px(x,y,'#fff3d2'); p.px(x+1,y,'#d9b983'); p.px(x,y+1,'#b98f5c'); p.px(x+1,y+1,'#b98f5c')
def soil(p,tiles,wet,T=16):
    """tiles, wet: sets of (col,row) in pixels origin already applied"""
    m=np.zeros((p.h,p.w),bool); wm=m.copy()
    for x,y in tiles: m[y:y+T,x:x+T]=1
    for x,y in wet: wm[y:y+T,x:x+T]=1
    k=cv2.getStructuringElement(cv2.MORPH_ELLIPSE,(7,7)); q=cv2.morphologyEx(m.astype(np.uint8),cv2.MORPH_OPEN,k)>0; m&=q
    yy,xx=np.mgrid[:p.h,:p.w]; wob=(np.sin(xx*.5+yy//8*2.1)>.55).astype(int); r=(yy+wob)%8
    for mm,c in((m&~wm,('#a86b46','#c58a5b','#8a5239','#d9a16e')),(m&wm,('#74463a','#8c5a44','#573236','#a26d50'))):
        p.a[mm]=C(c[0]); p.a[mm&(r==2)]=C(c[1]); p.a[mm&(r==3)]=C(c[1]); p.a[mm&(r==1)&(xx%5<3)]=C(c[3]); p.a[mm&(r==6)]=C(c[2]); p.a[mm&(r==7)&(xx%7<5)]=C(c[2])
    e=m&~(np.roll(m,1,0)&np.roll(m,-1,0)&np.roll(m,1,1)&np.roll(m,-1,1)); p.a[e]=C('#6a3f35'); up=m&~np.roll(m,1,0); p.a[np.roll(up,1,0)&m]=C('#6a3f35')
    dn=~m&np.roll(m,1,0); p.a[dn]=C(G['dk']); return m
def water(p,m,seed=5):
    bank=np.zeros_like(m)
    for k in range(1,5): bank|=np.roll(m,k,0)
    top=m&~np.roll(m,4,0); p.a[m]=C('#3f9cc0'); v=cells(noise(p.h,p.w,40,seed,3),5,2); p.a[m&(v>.6)]=C('#55b6cd'); p.a[m&(v<.34)]=C('#3286b0')
    p.a[m&~np.roll(m,8,0)]=C('#2a6f9c'); p.a[top]=C('#8a6a48'); p.a[m&~np.roll(m,1,0)]=C('#5d4638'); p.a[top&np.roll(m,3,0)&~np.roll(m,4,0)]=C('#a88a5d')
    e=m&(~np.roll(m,1,1)|~np.roll(m,-1,1)|~np.roll(m,-1,0)); p.a[e]=C('#d8f4ea'); e2=m&~e&(np.roll(e,1,1)|np.roll(e,-1,1)|np.roll(e,-1,0))&~top; p.a[e2]=C('#86d3da')
    r=R(seed); ys,xs=np.where(cv2.erode(m.astype(np.uint8),np.ones((15,15)))>0)
    for i in r.integers(0,len(ys),len(ys)//150):
        x,y,k=xs[i],ys[i],int(r.integers(3,8)); p.rect(x,y,k,1,'#a4e4e4'); 
        if k>4: p.rect(x+1,y+1,k-2,1,'#6cc4d4')
def rock(w=14,h=10,seed=0):
    r=R(seed); a=np.zeros((h,w,4),np.uint8); yy,xx=np.mgrid[:h,:w]; m=((xx-w/2+.5)/(w/2))**2*1.0+((yy-h*.55)/(h*.52))**2<=1; m&=yy<h-0
    s=-(xx-w/2)/w*.8-(yy-h*.45)/h*1.4+(cells(r.random((h,w)),3,2)-.5)*.35
    for t,c in((-9,'#5d6480'),(-.42,'#8389a0'),(-.05,'#abb0bd'),(.38,'#d3d6d8')): a[m&(s>t),:3]=C(c)
    a[m,3]=255; return outline(a,'#3a3b5c')
def foliage(w,h,clumps,ramp,seed=0,ol=None,leaf=(3,2),k=.55):
    """Leafy mass from shaded clumps; ramp dark -> light."""
    r=R(seed); a=np.zeros((h,w,4),np.uint8); yy,xx=np.mgrid[:h,:w].astype(float); jag=cells(r.random((h,w)),*leaf); jag2=cells(r.random((h,w)),2,2); n=len(ramp)
    cm=[C(q) for q in ramp]; top=min(c[1]-c[2] for c in clumps); bot=max(c[1]+c[2] for c in clumps)
    for cx,cy,rad in sorted(clumps,key=lambda c:c[1]):
        d=np.hypot((xx-cx),(yy-cy)*1.12)/rad; m=d+(jag-.5)*.34<1.; 
        s=(-(xx-cx)*.55-(yy-cy)*.95)/rad; s=s*.62+(jag2-.5)*k-.22*((yy-top)/(bot-top)-.35)*2; s-=np.clip(d-.82,0,1)*1.6*(s<.1)
        i=np.clip(((s+.95)/1.75*n).astype(int),0,n-1)
        for t in range(n): q=m&(i==t); a[q,:3]=cm[t]
        a[m,3]=255
    return outline(a,ol) if ol else a
LEAF=['#2c6a4d','#3f8a4c','#62ab4e','#8dcb5b','#bde477']; DEEP=['#1f5350','#2c7050','#44904f','#6cb255','#9fd267']; PINK=['#a84478','#d9668f','#f493ab','#ffbfca','#ffe6e6']; LIME=['#4c8a3a','#74ac41','#a3cc4f','#cfe56e','#f0f7a0']
def tree(kind='leaf',s=1.,seed=0):
    r=R(seed); w,h=int(58*s),int(70*s); a=np.zeros((h,w,4),np.uint8); cx=w/2
    t=skia.Path(); tw_=5*s
    t=union(spl([(cx-tw_,h-1),(cx-tw_*.7,h*.75),(cx-tw_*.8,h*.5),(cx+tw_*.8,h*.5),(cx+tw_*.8,h*.75),(cx+tw_*1.2,h-1)]),poly([(cx-tw_*1.7,h),(cx-tw_*.5,h-6*s),(cx+tw_*.6,h-6*s),(cx+tw_*1.9,h)]))
    m=mask(t,w,h,aa=False)>0; yy,xx=np.mgrid[:h,:w]; a[m,:3]=C('#8a5a43'); a[m&(xx<cx-1)]=[*C('#b3794f'),255]; a[m&(xx>cx+2)]=[*C('#5f3b3c'),255]; a[m,3]=255
    q=(yy%5==0)&(xx%4<2)&m; a[q,:3]=C('#6d4640')
    ramp=dict(leaf=LEAF,deep=DEEP,pink=PINK,lime=LIME)[kind]; cl=[(cx,h*.26,w*.27),(cx-w*.22,h*.36,w*.25),(cx+w*.22,h*.36,w*.25),(cx-w*.12,h*.50,w*.25),(cx+w*.15,h*.50,w*.25),(cx,h*.40,w*.28)]
    cl=[(x+r.normal(0,1.6*s),y+r.normal(0,1.4*s),q*(1+r.normal(0,.05))) for x,y,q in cl]
    f=foliage(w,h,cl,ramp,seed); m=f[...,3]>0; sh=np.roll(m,int(4*s),0)&~m&(a[...,3]>0); a[sh,:3]=(a[sh,:3]*.55).astype(np.uint8); a[m]=f[m]
    return outline(a,{'pink':'#7a2f62'}.get(kind,G['ol']))
def spl(p): return spline(p,True)
def bush(w=30,h=20,kind='leaf',seed=0,berries=None):
    ramp=dict(leaf=LEAF,deep=DEEP,pink=PINK,lime=LIME)[kind]; f=foliage(w,h,[(w*.3,h*.55,h*.44),(w*.7,h*.55,h*.44),(w*.5,h*.45,h*.46),(w*.5,h*.62,h*.4)],ramp,seed)
    if berries:
        r=R(seed+9); ys,xs=np.where(cv2.erode((f[...,3]>0).astype(np.uint8),np.ones((5,5)))>0)
        for i in r.integers(0,len(ys),max(4,len(ys)//34)):
            y,x=ys[i],xs[i]; f[y:y+2,x:x+2,:3]=C(berries); f[y,x,:3]=C('#ffffff')
    return outline(f,G['ol'])
def bamboo(h=92,n=7,seed=0):
    r=R(seed); w=64; a=np.zeros((h,w,4),np.uint8)
    for i in range(n):
        x=8+i*(w-18)/(n-1)+r.normal(0,1.5); top=int(r.integers(4,22)); lean=r.normal(0,4)
        for y in range(h-1,top,-1):
            xx=int(round(x+lean*(1-(y-top)/(h-top))**2)); seg=(y+i*3)%11
            for dx,c in((0,'#2f6b46'),(1,'#a9d06a'),(2,'#7db455'),(3,'#4c8d4d'),(4,'#2f6b46')):
                if 0<=xx+dx<w: a[y,xx+dx]=[*C(c if seg not in(0,) else '#d9ea9a' if dx in(1,2) else '#2f6b46'),255]
    f=foliage(w,h,[(x,y,q) for x,y,q in ((14,16,11),(30,10,11),(48,15,12),(22,26,10),(42,28,11),(56,34,8),(8,36,8))],['#3a7a44','#6fae4a','#a6cf57','#dcec8a'],seed,leaf=(4,2),k=.95); m=f[...,3]>0; a[m]=f[m]
    return outline(a,G['ol'])
def tiles(a,x0,x1,y0,y1,shape,seed=0,cols=('#ffb07a','#e2714a','#bd4b41','#82324a'),tw_=6,th=6,moss=.04):
    """Rows of scalloped roof tiles clipped by shape(y)->(left,right)."""
    r=R(seed); yy=y1-th; row=0
    ys=list(range(y0-th,y1,th))
    for row,y in enumerate(ys):
        off=(row%2)*(tw_//2)
        for x in range(x0-tw_,x1+tw_,tw_):
            v=r.random(); hi,b,sh,dk=cols
            if v<.13: b,hi=mix(b,hi,.35),hi
            elif v<.26: b,sh=mix(b,sh,.45),sh
            elif v<.26+moss: b,hi,sh='#93a05a','#bcc777','#667a4c'
            for j in range(th):
                l,rr=shape(y+j)
                if not(y0<=y+j<y1): continue
                for i in range(tw_):
                    q=x+off+i
                    if not(l<=q<=rr) or not 0<=q<a.shape[1]: continue
                    c=b
                    if j==0: c=dk if i in(0,tw_-1) else mix(sh,dk,.35)
                    elif i==0: c=sh if j<th-1 else dk
                    elif i==1 and j<th-2: c=hi
                    elif i==2 and j==1: c=hi
                    elif j==th-1: c=sh if 1<i<tw_-1 else dk
                    elif i==tw_-1: c=mix(b,sh,.5)
                    a[y+j,q]=[*C(c),255]
def farmhouse(seed=2):
    w,h=146,126; a=np.zeros((h,w,4),np.uint8); p=Pix(w=w,h=h); K='#3b2440'
    def rc(x,y,ww,hh,c): a[y:y+hh,x:x+ww]=[*C(c),255]
    # walls
    rc(14,66,118,50,'#fbe7bf'); 
    v=cells(noise(h,w,14,seed,2),3,2); m=np.zeros((h,w),bool); m[66:116,14:132]=1; a[m&(v>.68)]=[*C('#fff5da'),255]; a[m&(v<.24)]=[*C('#eacb98'),255]
    rc(14,106,118,10,'#b9776a')
    for x in range(14,132,8):
        for j in(0,5): rc(x+(4 if j else 0),106+j,7,4,'#cf8f7a'); rc(x+(4 if j else 0),106+j,7,1,'#e3ab92')
    rc(14,105,118,1,'#8a4f55')
    for x in(14,44,88,126): rc(x,66,6,50,'#8a553f'); rc(x,66,2,50,'#b97a51'); rc(x+5,66,1,50,'#5b3440')
    rc(14,66,118,7,'#7d4a44'); rc(14,73,118,3,'#c79b78')      # eaves shadow
    # door (double, panelled) + red couplets
    rc(52,76,30,40,K); rc(54,78,26,38,'#7a4334'); rc(55,79,12,37,'#a8623f'); rc(68,79,11,37,'#a8623f')
    for x in(56,69):
        rc(x,81,10,14,'#7a4334'); rc(x+1,82,8,12,'#f6d58c'); 
        for i in(3,6): rc(x+i,82,1,12,'#7a4334')
        rc(x+1,87,8,1,'#7a4334'); rc(x+1,82,8,1,'#d9a45f'); rc(x,99,10,13,'#8a4d38'); rc(x+1,100,8,11,'#bd7347'); rc(x+1,100,8,1,'#d9935c')
    rc(65,96,2,3,'#ffd24d'); rc(68,96,2,3,'#ffd24d')
    for x in(47,83):
        rc(x,78,4,28,'#d8353a'); rc(x,78,4,1,'#ffd24d'); rc(x,105,4,1,'#ffd24d')
        for y in range(81,103,5): rc(x+1,y,2,3,'#ffd98a')
    # windows with green shutters
    for x in(22,98):
        rc(x-1,80,25,21,K); rc(x,81,23,19,'#3f8f7d'); rc(x+6,82,11,17,'#5b3440'); rc(x+7,83,9,15,'#9fdce0'); rc(x+7,83,9,4,'#5da9c2'); rc(x+11,83,1,15,'#5b3440'); rc(x+7,90,9,1,'#5b3440')
        for sx in(x+1,x+18):
            rc(sx,82,4,17,'#4fae93'); 
            for y in range(83,98,2): rc(sx,y,4,1,'#2f7468')
        rc(x-2,101,27,3,'#c98a58'); rc(x-2,103,27,1,'#7a4334')
        for i in range(0,24,3): c=('#ff8fa8','#ffd24d','#ffffff')[i%3 if False else (i//3)%3]; rc(x-1+i,98,2,2,c); rc(x-1+i,100,2,1,'#3f8a4c')
    # porch
    rc(8,116,130,4,'#d9c3a2'); rc(8,116,130,1,'#f6e8cc'); rc(8,120,130,3,'#9c7f76'); rc(46,120,42,5,'#cbb394'); rc(46,120,42,1,'#efe0c2'); rc(46,124,42,1,'#8a6e6a')
    # roof: concave sides, lifted corners
    def side(y): t=np.clip((y-8)/60.,0,1); d=20*(1-t)**1.7; lift=0; return (4+d,w-5-d)
    m=np.zeros((h,w),bool)
    tiles(a,0,w,8,68,side,seed)
    for y in range(8,68):
        l,r_=side(y); l,r_=int(np.ceil(l)),int(r_); a[y,l:l+2]=[*C('#f7c08a'),255]; a[y,l+2]=[*C('#8f3a47'),255]; a[y,r_-1:r_+1]=[*C('#bd5a45'),255]; a[y,r_-2]=[*C('#8f3a47'),255]
    rc(4,67,w-9,3,'#8f3a47'); rc(4,67,w-9,1,'#ffc08f'); 
    for x in range(5,w-6,6): rc(x,68,4,3,'#d9693f'); rc(x,68,4,1,'#ffb07a')
    rc(20,3,w-41,6,'#a8413a'); rc(20,3,w-41,2,'#ffb07a'); rc(20,8,w-41,1,'#6a2744')
    for x in range(24,w-24,8): rc(x,5,1,3,'#7f3040')
    for x,s in((14,1),(w-22,-1)):      # curled ridge ends
        for i,(dx,dy) in enumerate(((0,3),(1,1),(2,0),(3,0),(4,1),(5,2),(6,3))): 
            q=x+dx if s==1 else x+7-dx; rc(q,dy,1,8-dy if dx>1 else 6-dy,'#c9553f'); rc(q,dy,1,1,'#ffc08f')
    for x,s in((0,1),(w-1,-1)):       # lifted eave corners
        for dx,dy in((0,-6),(1,-5),(2,-3),(3,-2),(4,-1),(5,-1)): rc(x+s*dx if s==1 else x-dx,68+dy,1,4,'#d9693f'); rc(x+s*dx if s==1 else x-dx,68+dy,1,1,'#ffc08f')
    # chimney
    rc(104,0,13,22,K); rc(105,1,11,20,'#c98a72'); rc(105,1,4,20,'#e6b195'); rc(113,1,3,20,'#93596080'[:7]); rc(103,0,15,4,'#8a5a5c'); rc(103,0,15,1,'#d8a893')
    for y in(7,12,17): rc(105,y,11,1,'#a06a60')
    return outline(a,K)
def thatch(w,h,seed=0,cols=('#fff0b5','#eccb7a','#c99a52','#93683f')):
    """Straw roof: long strokes, layered."""
    r=R(seed); a=np.zeros((h,w,4),np.uint8)
    def side(y): t=y/(h-1.); d=w*.17*(1-t)**1.4; return int(d),int(w-1-d)
    for y in range(h):
        l,q=side(y); a[y,l:q+1]=[*C(cols[1]),255]
    for k in range(int(w*h/7)):
        x,y,L_=int(r.integers(0,w)),int(r.integers(0,h)),int(r.integers(3,8)); c=cols[r.choice([0,0,1,2,2,3])]; sl=(x-w/2)/w*.5
        for j in range(L_):
            xx,yy=int(x+sl*j),y+j
            if yy<h:
                l,q=side(yy)
                if l<=xx<=q: a[yy,xx,:3]=C(c)
    for y0 in(int(h*.36),int(h*.68)):
        l,q=side(y0)
        for x in range(l,q+1): 
            j=int(r.integers(0,3)); a[y0+j,x,:3]=C(cols[3]); a[y0+j-1,x,:3]=C(cols[0]) if a[y0+j-1,x,3] else a[y0+j-1,x,:3]
    l,q=side(h-1)
    for x in range(l,q+1):
        for j in range(int(r.integers(0,4))): a[h-1-j,x]=[*C(cols[2] if j else cols[3]),255]
    l,q=side(0); a[0:4,l-2:q+3]=[*C(cols[2]),255]; a[0,l-2:q+3]=[*C(cols[0]),255]; a[3,l-2:q+3]=[*C(cols[3]),255]
    for x in range(l,q,7): a[0:5,x:x+2]=[*C('#7f4a37'),255]
    return a
def coop():
    w,h=76,66; a=np.zeros((h,w,4),np.uint8)
    def rc(x,y,ww,hh,c): a[y:y+hh,x:x+ww]=[*C(c),255]
    rc(8,28,60,34,'#b9793f')
    for x in range(8,68,6): rc(x,28,1,34,'#7f4a37'); rc(x+1,28,2,34,'#d59a5c')
    rc(8,30,60,5,'#5b3440'); rc(26,40,18,22,'#3b2440'); rc(28,42,14,20,'#4e2f3e'); 
    for y in(56,59): rc(28,y,14,1,'#d2a44c')
    rc(50,42,12,10,'#3b2440'); rc(51,43,10,8,'#f6d58c'); rc(55,43,1,8,'#7f4a37'); rc(51,46,10,1,'#7f4a37'); rc(12,42,10,10,'#3b2440'); rc(13,43,8,8,'#f6d58c'); rc(16,43,1,8,'#7f4a37')
    for i in range(7): rc(24-i*1,62+i//2,22,1,'#e3a869' if i%2 else '#93683a') if 62+i//2<h else None
    t=thatch(w-2,34,4); m=t[...,3]>0; a[0:34,1:w-1][m]=t[m]; return outline(a,'#3b2440')
def fence(p,x,y,n,vert=False):
    L_,M,D,K='#f0c78a','#c98d55','#8a5a45','#4a2f45'
    def rc(x,y,w,h,c): p.rect(x,y,w,h,c)
    if not vert:
        for yy in(y+4,y+9): rc(x,yy,n*16,3,K); rc(x,yy,n*16,2,M); rc(x,yy,n*16,1,L_)
        for i in range(n+1): q=x+i*16-2; rc(q-1,y-1,6,17,K); rc(q,y,4,15,M); rc(q,y,1,15,L_); rc(q+3,y,1,15,D); rc(q,y,4,1,'#ffe6b5')
    else:
        rc(x+1,y,3,n*16,K); rc(x+1,y,2,n*16,D); rc(x+1,y,1,n*16,M)
        for i in range(n+1): q=y+i*16-4; rc(x-1,q-1,6,15,K); rc(x,q,4,13,M); rc(x,q,1,13,L_); rc(x+3,q,1,13,D); rc(x,q,4,1,'#ffe6b5')
def crop(p,k,cx,by,n=17,**kw):
    q=pic(k,n,ink='#23483c' if not k.startswith('p_mam') else '#2d5a3c',**kw); p.oval(cx+1,by-1,n*.42,2.2,col='#3a2036',k=.35); p.blit(q,cx-q.shape[1]//2,by-q.shape[0]+2)
def trellis(p,x,y,n):
    """Cucumber A-frame seen from the front, n tiles wide."""
    r=R(n+x); K='#4a2f45'
    for i in range(n*2+1):
        q=x+i*8; 
        for j in range(26): p.px(q+(1 if j<4 else 0),y-26+j,'#d2a44c' if j%7 else '#93683a'); p.px(q+1+(1 if j<4 else 0),y-26+j,'#7f4a37')
    for yy in(y-22,y-13): p.rect(x-1,yy,n*16+3,1,'#f4d98a'); p.rect(x-1,yy+1,n*16+3,1,'#93683a')
    f=foliage(n*16+6,27,[(6+i*9+r.normal(0,1.5),7+(i%3)*6,6.4) for i in range(int(n*16/9)+1)]+[(8+i*12,19,5.5) for i in range(int(n*16/12)+1)],DEEP[:1]+LEAF[1:],n+3,leaf=(3,2),k=.8)
    h_=np.random.default_rng(4).random(f.shape[:2]); f[cells(h_,4,4)<.10,3]=0
    p.blit(outline(f,G['ol']),x-4,y-29)
    for i in range(n*2): 
        q=x+3+i*8+int(r.integers(-1,2)); yy=y-17+int(r.integers(0,8))
        if i%2: p.rect(q-1,yy-1,4,9,G['ol']); p.rect(q,yy,2,7,'#3f9a4c'); p.rect(q,yy,1,6,'#a9dd74'); p.px(q,yy+7,'#ffe27a')
        else:
            for a,b in((1,0),(0,1),(2,1),(1,2)): p.px(q+a,yy+b-6,'#ffe04d')
            p.px(q+1,yy-5,'#e08a2c')
def stump(): 
    a=spr("""
...aaaaaaaa...
.aabbbbbbbbaa.
abbbccccccbbba
abbcbbbbbbcbba
abbcbbccbbcbba
abbbcccccbbbba
adabbbbbbbbada
adddaaaaaadded
adddddeddddeed
aeddddeddddee.
.aeeeeeeeeeea.
""",dict(a='#4a2f45',b='#f0c78a',c='#c98d55',d='#a06a48',e='#6d4640')); return a
def crate():
    a=np.zeros((24,34,4),np.uint8)
    def rc(x,y,w,h,c): a[y:y+h,x:x+w]=[*C(c),255]
    rc(1,6,32,17,'#4a2f45'); rc(2,7,30,15,'#c98d55')
    for y in(7,12,17): rc(2,y,30,4,'#d9a067'); rc(2,y,30,1,'#f3cf97'); rc(2,y+4,30,1,'#8a5a45')
    for x in(2,28): rc(x,6,4,16,'#a86f47'); rc(x,6,1,16,'#e3b07a')
    return a
def smoke(p,x,y,seed=0):
    r=R(seed)
    for i in range(6):
        q=2.4+i*1.0; cx,cy=x+math.sin(i*.9)*3+i*2.2,y-i*6
        yy,xx=np.mgrid[-9:10,-9:10]; m=(xx**2+yy**2)<=q*q; s=Pix(w=19,h=19); a=np.zeros((19,19,4),np.uint8); a[m,:3]=C('#ffffff'); a[m,3]=255; p.blit(a,cx-9,cy-9,alpha=.62-.08*i)
        m2=((xx+1)**2+(yy+1)**2)<=(q-1.3)**2; b=np.zeros((19,19,4),np.uint8); b[m2,:3]=C('#ffffff'); b[m2,3]=255; p.blit(b,cx-9,cy-9,alpha=.5-.06*i)
