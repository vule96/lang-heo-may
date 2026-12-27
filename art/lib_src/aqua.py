"""Version C: watercolour simulator. Pigment multiplies light, pools at edges, settles in paper grain."""
from kit import *; from icons import I; import actors
def nz(h,w,s,seed): r=np.random.default_rng(seed); n=cv2.GaussianBlur(r.normal(0,1,(h,w)).astype(np.float32),(0,0),s); return n/n.std()
class Aqua:
    def __init__(s,w=1920,h=1080,paper='#fbf7ee',seed=11):
        s.w,s.h=w,h; s.paper=(rgb(paper)/255).astype(np.float32); s.r=np.random.default_rng(seed)
        g=nz(h,w,1.15,seed)*.55+nz(h,w,2.6,seed+1)*.6+nz(h,w,.6,seed+5)*.25; s.g=np.clip(g/g.std()*.22+.5,0,1); s.c=np.ones((h,w,3),np.float32)*s.paper
        s.dx=(noise(h,w,70,seed+2,4)-.5)*2; s.dy=(noise(h,w,70,seed+3,4)-.5)*2; s.fx=np.clip(nz(h,w,2.2,seed+6)*.5,-1.6,1.6); s.fy=np.clip(nz(h,w,2.2,seed+7)*.5,-1.6,1.6)
        s.flow=noise(h,w,210,seed+4,4); s.flow2=noise(h,w,90,seed+8,4); s.lines=np.zeros((h,w),np.float32); s.U=surf(w,h); s.u=s.U.getCanvas()
    def _m(s,p,warp,pad,stroke=None):
        b=p.getBounds(); k=int(pad+warp*2+4+(stroke or 0)); x0,y0=max(0,int(b.left())-k),max(0,int(b.top())-k); x1,y1=min(s.w,int(b.right())+k),min(s.h,int(b.bottom())+k)
        if x1-x0<3 or y1-y0<3: return None
        m=mask(p,x1-x0,y1-y0,dx=-x0,dy=-y0,stroke=stroke)
        if warp:
            yy,xx=np.mgrid[0:y1-y0,0:x1-x0].astype(np.float32); sl=(slice(y0,y1),slice(x0,x1)); m=cv2.remap(m,xx+s.dx[sl]*warp*2.2+s.fx[sl]*min(warp,1.6)*.7,yy+s.dy[sl]*warp*2.2+s.fy[sl]*min(warp,1.6)*.7,cv2.INTER_LINEAR)
        return m.astype(np.float32)/255,(slice(y0,y1),slice(x0,x1))
    def reserve(s,p,a=.95,warp=1.5):
        """Masking fluid: bring the paper back before painting something in front."""
        q=s._m(p,warp,3)
        if q is None: return
        m,sl=q; m=(m*a)[...,None]; s.c[sl]=s.c[sl]*(1-m)+s.paper*m; s.lines[sl]*=1-m[...,0]
    def wash(s,p,col,d=1.,edge=.45,wet=0,gran=.22,var=.35,warp=2.2,col2=None,grad=None,ew=3.2,clip=None):
        """grad=((x0,y0,d0),(x1,y1,d1)) scales density along a direction."""
        q=s._m(p,warp,wet*3+6)
        if q is None: return
        m,sl=q
        if clip is not None: m=m*(mask(clip,sl[1].stop-sl[1].start,sl[0].stop-sl[0].start,dx=-sl[1].start,dy=-sl[0].start)/255.)
        if edge: D=cv2.distanceTransform((m>.45).astype(np.uint8),cv2.DIST_L2,3); e=np.exp(-D/ew)*edge+np.exp(-D/(ew*4))*edge*.35
        else: e=0
        if wet: m=cv2.GaussianBlur(m,(0,0),wet)
        f,f2,g=s.flow[sl],s.flow2[sl],s.g[sl]; D_=m*d*(1+var*((f*.6+f2*.4)-.5)*2.1)*(1+e)*(1+gran*(g-.5)*2.4)
        if grad:
            (xa,ya,da),(xb,yb,db)=grad; yy,xx=np.mgrid[sl[0].start:sl[0].stop,sl[1].start:sl[1].stop].astype(np.float32); t=np.clip(((xx-xa)*(xb-xa)+(yy-ya)*(yb-ya))/max(1e-6,(xb-xa)**2+(yb-ya)**2),0,1); D_*=da+(db-da)*t
        ab=-np.log(np.clip(rgb(col)/255,.015,.995)).astype(np.float32)
        if col2: ab2=-np.log(np.clip(rgb(col2)/255,.015,.995)).astype(np.float32); t=np.clip((f2*.65+f*.35-.36)/.28,0,1)[...,None]; ab=ab*(1-t)+ab2*t
        s.c[sl]*=np.exp(-D_[...,None]*ab)
    def lift(s,p,a=.4,wet=6):
        q=s._m(p,1.5,wet*3+4)
        if q is None: return
        m,sl=q; m=cv2.GaussianBlur(m,(0,0),wet) if wet else m; m=(m*a)[...,None]; s.c[sl]=s.c[sl]**(1-m)*np.where(True,1,1)
    def body(s,p,col,a=.9,warp=1.):
        """Opaque white gouache touches."""
        q=s._m(p,warp,3)
        if q is None: return
        m,sl=q; m=(m*a*(.86+.28*s.g[sl]))[...,None].clip(0,1); s.c[sl]=s.c[sl]*(1-m)+(rgb(col)/255).astype(np.float32)*m; s.lines[sl]*=1-m[...,0]
    def pen(s,pts,w=2.,a=.8,t=(.25,.35),sm=True,wob=1.,closed=False):
        """Pencil line: breaks on the grain, never perfectly even."""
        if sm and len(pts)>2: pts=sample(spline(pts,closed),3.)[0][0]
        pts=np.asarray(pts,float); n=len(pts)
        if n<2: return
        if n<8: k=np.linspace(0,1,12); pts=np.stack([np.interp(k,np.linspace(0,1,n),pts[:,i]) for i in(0,1)],1); n=12
        k=max(3,n//9); j=np.stack([np.interp(np.linspace(0,1,n),np.linspace(0,1,k),s.r.normal(0,.55*wob,k)) for _ in(0,1)],1); W_=np.interp(np.linspace(0,1,n),np.linspace(0,1,k),np.clip(s.r.normal(1,.22,k),.45,1.5))
        q=s._m(brush(pts+j,[max(.6,w*v) for v in W_[::max(1,n//40)]],t,minw=.3),0,2)
        if q is None: return
        m,sl=q; m=m*a*np.clip(.55+(s.g[sl]-.28)*1.25,.25,1.05); s.lines[sl]=np.maximum(s.lines[sl],m)
    def edge(s,p,w=2.,a=.8,step=3.,**k):
        for pts,c in sample(p,step): s.pen(pts,w,a,(0,0) if c else (.2,.2),sm=False,**k)
    def spatter(s,x,y,r,col,n=20,d=.7,mx=5):
        for _ in range(n): a=s.r.uniform(0,6.28); q=r*abs(s.r.normal(0,.55)); s.wash(ell(x+math.cos(a)*q,y+math.sin(a)*q,s.r.uniform(.8,mx)),col,d*s.r.uniform(.4,1),edge=.5,warp=.5)
    def shape(s,p,col,d=.9,line=2.,a=.8,res=True,**k):
        if res: s.reserve(p)
        s.wash(p,col,d,**k)
        if line: s.edge(p,line,a)
    def icon(s,name,x,y,z,pal=None,line=1.9,d=.92,a=.8,rot=0,fx=1,res=True):
        P_=pal or PW; m=skia.Matrix(); m.setTranslate(x,y)
        if rot: m.preRotate(rot,z/2,z/2)
        if fx<0: m.preTranslate(z,0); m.preScale(-1,1)
        k=z/100; m.preScale(k,k); last=None; wv=min(2.,z/60)
        for kd,r,p,w in (I[name] if isinstance(name,str) else name):
            q=skia.Path(p); q.transform(m); b=r.rstrip('+-'); c=P_[b]; dd=d*(1.35 if r.endswith('-') else .62 if r.endswith('+') else 1.)
            if kd=='F':
                if res: s.reserve(q,.95,.8)
                s.wash(q,c,dd,edge=.5,warp=wv*.55,var=.42,col2=PW2.get(b)); s.edge(q,line*(w**.5),a); last=q
            elif kd=='N':
                if b=='dark': s.wash(q,'#2c2a3a',1.2,edge=.2,warp=.4)
                elif b in('white','cream','yellow','gold','paper') : s.body(q,P_[b] if b not in('white',) else '#fffdf6',.92,.4)
                else: s.wash(q,c,dd,warp=wv*.4)
            elif kd=='L':
                s.reserve(tube_(q,w*k),.9,.4); s.wash(tube_(q,w*k),c,dd,edge=.4,warp=.4); s.edge(tube_(q,w*k),line*.8,a*.85)
            elif kd=='f':
                if r.endswith('-'): s.wash(q,c,.55*d,edge=.35,warp=wv*.7,clip=last,col2=PW2.get(b))
                elif r.endswith('+'): s.lift_in(q,last,.42)
                else: s.reserve_in(q,last); s.wash(q,c,dd,edge=.3,warp=.5,clip=last)
            else: s.edge(inter(tube_(q,1.),last) if False else q,line*.62,a*.62)
    def lift_in(s,p,clip,a):
        q=s._m(p,1.,14)
        if q is None: return
        m,sl=q; m=cv2.GaussianBlur(m,(0,0),2.); m*=(mask(clip,sl[1].stop-sl[1].start,sl[0].stop-sl[0].start,dx=-sl[1].start,dy=-sl[0].start)/255.) if clip is not None else 1; m=(m*a)[...,None]; s.c[sl]=s.c[sl]**(1-m)
    def reserve_in(s,p,clip):
        q=s._m(p,.5,3)
        if q is None: return
        m,sl=q; m*=(mask(clip,sl[1].stop-sl[1].start,sl[0].stop-sl[0].start,dx=-sl[1].start,dy=-sl[0].start)/255.) if clip is not None else 1; m=(m*.92)[...,None]; s.c[sl]=s.c[sl]*(1-m)+s.paper*m
    def text(s,t,x,y,f,col='#3a3348',align='l',ls=0,**k): return text(s.u,t,x,y,f,col,align,ls,**k)
    def deckle(s,x0,y0,x1,y1,amp=16,seed=5,soft=2.2):
        """Leave a ragged paper margin around the picture."""
        yy,xx=np.mgrid[:s.h,:s.w].astype(np.float32); d=np.minimum(np.minimum(xx-x0,x1-xx),np.minimum(yy-y0,y1-yy)); d+=(noise(s.h,s.w,60,seed,4)-.5)*2*amp+(noise(s.h,s.w,9,seed+1,2)-.5)*5+np.sin(yy*.9+xx*.05)*.8; m=np.clip(d/soft,0,1)[...,None]; e=np.exp(-np.clip(d,0,99)/5.)[...,None]*m*.16; s.c=(s.c**(1+e))*m+s.paper*(1-m); s.lines*=m[...,0]
    def finish(s,ink='#40384f'):
        o=s.c*(1+.030*(s.g[...,None]-.5)*2); L_=s.lines[...,None]; o=o*(1-L_)+o*(rgb(ink)/255).astype(np.float32)*L_*.55+(rgb(ink)/255).astype(np.float32)*L_*.45*.55+o*L_*.0; U=arr(s.U).astype(np.float32)/255; ua=U[...,3:]*(.90+.10*np.clip(s.g[...,None]*1.6,0,1)); o=o*(1-ua)+U[...,:3]*ua; return np.clip(o*255,0,255).astype(np.uint8)
def tube_(p,w):
    ps=skia.Paint(Style=skia.Paint.kStroke_Style,StrokeWidth=max(1.,w)); ps.setStrokeCap(skia.Paint.kRound_Cap); ps.setStrokeJoin(skia.Paint.kRound_Join); q=skia.Path()
    try: r=ps.getFillPath(p,q); 
    except Exception:
        import skia as k; b=k.PathBuilder() if hasattr(k,'PathBuilder') else None; raise
    return q
PW=dict(wood='#c79a68',metal='#a9bccb',copper='#dd9464',bamboo='#e6c67c',leaf='#8fb963',lime='#cbdc86',green='#5f9a63',red='#dd5b4a',yellow='#f6cf55',gold='#efb94f',white='#f3f0ea',tan='#dcb27c',cloth='#e6d2a8',brown='#a5714f',cream='#f7e8c6',paper='#f8efda',amber='#e8a24e',blue='#7fb0cf',orange='#ee9a5c',stone='#b3b4bd',cloud='#dfe6f0',pink='#f2b3c0',dark='#3a3348',blank='#efe8dc',skin='#fbd9bd',navy='#5d7cb4',khaki='#ecd8a4',olive='#b0ad66',hair='#4a3d4c',plum='#a9709c',sage='#b9d6ab')
PW2=dict(leaf='#6fa877',green='#7fb063',red='#e98550',orange='#e2705a',wood='#b58a72',stone='#9fb0c0',gold='#f2cc6a',copper='#c9785c',navy='#7b8fc4',brown='#b98a5c',bamboo='#d9b277',blue='#8fbfc0',hair='#5b5573',sage='#9cc6b0',lime='#b5d07a',pink='#f6c7a8',plum='#c08aa0')
