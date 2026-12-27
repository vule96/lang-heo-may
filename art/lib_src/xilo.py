"""Version D: folk woodblock print engine. Colour blocks + black key block on shell-powder paper."""
from kit import *; from icons import I; import actors
INK='#2a1f1c'
PD=dict(wood='#b57a45',metal='#a9b4ab',copper='#cf6f3c',bamboo='#e3b14e',leaf='#7ea75a',lime='#c5cf7a',green='#3f7a55',red='#c43d2a',yellow='#eab23e',gold='#e9a936',white='#fbf4e2',tan='#dba965',cloth='#ead3a2',brown='#8a5031',cream='#f6e3b6',paper='#fbf1d8',amber='#d98a35',blue='#3f7386',orange='#dc7140',stone='#a8a496',cloud='#f4ead2',pink='#e79a86',dark='#2a1f1c',blank='#efe0bd',skin='#f8dcb2',navy='#34596b',khaki='#dcbf82',olive='#8c8a4a',hair='#2a1f1c',plum='#8d3f4c',sage='#9db67c')
def rc(r):
    if r.startswith('#'): return r
    b=PD[r.rstrip('+-')]; return mix(b,'#fff3cf',.42) if r.endswith('+') else mix(b,'#5a2a22',.30) if r.endswith('-') else b
class Print:
    def __init__(s,w=1920,h=1080,paper='#f3e4c1',seed=3,k=1.):
        s.w,s.h,s.seed=w,h,seed; s.C=surf(w,h); s.K=surf(w,h); s.U=surf(w,h); s.c,s.k,s.u=s.C.getCanvas(),s.K.getCanvas(),s.U.getCanvas(); s.paper=paper; s.er=skia.Paint(AntiAlias=True,BlendMode=skia.BlendMode.kDstOut)
    def each(s,f): [f(q) for q in(s.c,s.k,s.u)]
    def save(s): s.each(lambda q:q.save())
    def restore(s): s.each(lambda q:q.restore())
    def translate(s,x,y): s.each(lambda q:q.translate(x,y))
    def scale(s,a,b=None): s.each(lambda q:q.scale(a,a if b is None else b))
    def rotate(s,a,x=0,y=0): s.each(lambda q:q.rotate(a,x,y))
    def clip(s,p): s.each(lambda q:q.clipPath(p,skia.ClipOp.kIntersect,True))
    def fill(s,p,col,a=1.): s.c.drawPath(p,paint(rc(col),a)); s.k.drawPath(p,s.er)
    def tint(s,p,col,a=1.): s.c.drawPath(p,paint(rc(col),a))
    def out(s,p,w=4.,col=INK): s.k.drawPath(p,paint(col,w=w))
    def shape(s,p,col,w=4.): s.fill(p,col); s.out(p,w)
    def ink(s,p,col=INK): s.k.drawPath(p,paint(col))
    def ln(s,pts,w=4.,t=(.35,.35),sm=True,minw=.25): s.ink(brush(sample(spline(pts),3)[0][0] if sm and len(pts)>2 else pts if len(pts)>2 else [(pts[0][0]+(pts[1][0]-pts[0][0])*i/8,pts[0][1]+(pts[1][1]-pts[0][1])*i/8) for i in range(9)],w,t,minw=minw))
    def cln(s,pts,w,col,t=(.3,.3)): s.c.drawPath(brush(sample(spline(pts),3)[0][0],w,t,minw=.3),paint(rc(col)))
    def icon(s,name,x,y,z,ow=5.,rot=0,fx=1):
        s.save(); s.translate(x,y); 
        if rot: s.rotate(rot,z/2,z/2)
        if fx<0: s.translate(z,0); s.scale(-1,1)
        s.scale(z/100); last=None; lw=1
        for k,r,p,w in (I[name] if isinstance(name,str) else name):
            if k=='F': s.fill(p,r); s.out(p,ow*(w**.6)); last=p; lw=w
            elif k=='N': 
                if r=='dark': s.ink(p)
                else: s.fill(p,r)
            elif k=='L': 
                s.k.drawPath(p,paint(INK,w=w+ow*1.7)); 
                if r!='dark': e=paint('#000000',w=w); e.setBlendMode(skia.BlendMode.kDstOut); s.k.drawPath(p,e); s.c.drawPath(p,paint(rc(r),w=w))
            else:
                s.save(); 
                if last is not None: s.clip(last)
                if k=='f': s.tint(p,r)
                elif r.endswith('-') : s.k.drawPath(p,paint(INK,w=w*.95))
                else: s.c.drawPath(p,paint(rc(r),w=w*1.1))
                s.restore()
        s.restore()
    def layers(s,lay,cm,x,y,k,ow=3.4,dark=('lash','lipD','hairD','skinD','sageD','hatD','check','ink')):
        s.save(); s.translate(x,y); s.scale(k); last=None; lw=1
        for kd,r,q,w in lay:
            if r not in cm and r not in dark: continue
            if kd=='F': s.fill(q,cm[r]); last=q; lw=w or 1; (s.out(q,ow*lw) if w>=0 else None)
            elif kd in 'NB':
                if r in dark and r not in cm: s.ink(q)
                else: s.fill(q,cm[r])
            elif kd=='L': s.k.drawPath(q,paint(INK,w=(w or 4)+ow*1.6)); e=paint('#000000',w=w or 4); e.setBlendMode(skia.BlendMode.kDstOut); s.k.drawPath(q,e); s.c.drawPath(q,paint(rc(cm[r]),w=w or 4))
            else:
                s.save(); s.clip(last); col=cm.get(r)
                if col is None: s.k.drawPath(q,paint(INK) if (kd=='f' or not w) else paint(INK,w=w))
                elif kd=='f' or not w: s.c.drawPath(q,paint(rc(col)))
                else: s.c.drawPath(q,paint(rc(col),w=w))
                s.restore()
        s.restore()
    def halo(s,name,x,y,z,pad=9,col='#fbf1d8',rot=0,fx=1,ow=5.,line=True):
        """Paper edge around an icon so it reads on any ground."""
        u=None; m=skia.Matrix(); m.setTranslate(x,y)
        if rot: m.preRotate(rot,z/2,z/2)
        if fx<0: m.preTranslate(z,0); m.preScale(-1,1)
        m.preScale(z/100,z/100)
        for k,r,p,w in (I[name] if isinstance(name,str) else name):
            if k in 'FL': 
                q=skia.Path(p); q.transform(m); W=(w*z/100 if k=='L' else 0)+pad*2+ow*z/100
                if line: s.k.drawPath(q,paint(INK,w=W+5)); 
        for k,r,p,w in (I[name] if isinstance(name,str) else name):
            if k in 'FL':
                q=skia.Path(p); q.transform(m); W=(w*z/100 if k=='L' else 0)+pad*2+ow*z/100; e=paint('#000000',w=W); e.setBlendMode(skia.BlendMode.kDstOut); s.k.drawPath(q,e); s.c.drawPath(q,paint(col,w=W+2)); 
                if k=='F': s.c.drawPath(q,paint(col))
        s.icon(name,x,y,z,ow,rot,fx)
    def text(s,t,x,y,f,col=INK,align='l',ls=0,**k): return text(s.u,t,x,y,f,rc(col) if not col.startswith('#') else col,align,ls,**k)
    def finish(s,rough=.5,offset=(2,1),grain=True):
        """Pull the print: mottled colour, slightly off register, rough key lines."""
        h,w=s.h,s.w; r=np.random.default_rng(s.seed); P=np.ones((h,w,3),np.float32)*rgb(s.paper).astype(np.float32)
        st=cv2.GaussianBlur(r.normal(0,1,(h,w)).astype(np.float32),(0,0),sigmaX=26,sigmaY=.8); st/=st.std(); st2=cv2.GaussianBlur(r.normal(0,1,(h,w)).astype(np.float32),(0,0),1.1); st2/=st2.std(); P*=(1+.013*st+.012*st2)[...,None]
        spk=r.random((h,w))<.0022; q=cv2.GaussianBlur(cv2.dilate(spk.astype(np.float32),np.ones((2,2))),(0,0),.7)[...,None]; P=P*(1-q*.8)+np.array([255,253,244],np.float32)*q*.8
        C=arr(s.C).astype(np.float32); M_=np.float32([[1,0,offset[0]],[0,1,offset[1]]]); C=cv2.warpAffine(C,M_,(w,h)); a=C[...,3]/255.; n1=noise(h,w,120,s.seed+1,3); n2=cv2.GaussianBlur(r.normal(0,1,(h,w)).astype(np.float32),(0,0),1.3); n2/=n2.std()
        dens=.955+.045*n1+.022*n2+.012*st; lack=(cv2.GaussianBlur(r.normal(0,1,(h,w)).astype(np.float32),(0,0),1.6)); lack/=lack.std(); dens=np.where(lack>2.75,.55,dens); al=np.clip(a*dens,0,1)[...,None]; col=C[...,:3]*(1+.02*st[...,None]); O=P*(1-al)+col*al
        K=arr(s.K).astype(np.float32); ka=K[...,3]/255.; e=cv2.GaussianBlur(ka,(0,0),.8); nz=cv2.GaussianBlur(r.normal(0,1,(h,w)).astype(np.float32),(0,0),1.4); nz/=nz.std(); kk=np.clip((e+nz*.085*rough*2-.36)*4.2,0,1)*np.where(lack>2.9,.7,1.)*(.965+.035*n1); O=O*(1-kk[...,None])+K[...,:3]*kk[...,None] if False else O*(1-kk[...,None])+rgb(INK).astype(np.float32)*kk[...,None]
        U=arr(s.U).astype(np.float32); ua=(U[...,3]/255.*(.97+.03*n1))[...,None]; O=O*(1-ua)+U[...,:3]*ua
        return np.clip(O,0,255).astype(np.uint8)
