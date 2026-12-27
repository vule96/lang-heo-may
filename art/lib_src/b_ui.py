"""Version B interface: chunky dough buttons, rounded type, everything floats free of the edges."""
from kit import *; import json
TXT,SUB,CORAL,LEAFC,SUN,CREAM,TEAL,NIGHT='#4a2f3a','#8d6a68','#ef6a50','#6bb04a','#ffc23d','#fff6e6','#2f8f8c','#33415e'
R7=lambda s:font('Baloo2',s,700); R8=lambda s:font('Baloo2',s,800); R6=lambda s:font('Baloo2',s,600); R5=lambda s:font('Baloo2',s,500)
ITEMS=None
def items():
    """Cut the rendered goods sheet into trimmed icons, with a little more colour."""
    global ITEMS
    if ITEMS: return ITEMS
    from_=['cuoc','liem','riu','bua','tuoi','can','cucai','khoai','trung','sua','mang','nam','cachep','quang','go','hoache','tra','h_cucai','h_dau','h_bapcai','h_dualeo','h_khoai','h_co','phan','gui','dau','bapcai','dualeo']
    a=cv2.imread('out/b_items.png',cv2.IMREAD_UNCHANGED)[...,[2,1,0,3]]; ITEMS={}
    for i,k in enumerate(from_):
        q=a[(i//7)*200:(i//7+1)*200,(i%7)*200:(i%7+1)*200].copy(); nl,lb,st,_=cv2.connectedComponentsWithStats((q[...,3]>20).astype(np.uint8)); big=st[1:,4].max(); [q.__setitem__((lb==j,3),0) for j in range(1,nl) if st[j,4]<big*.06]; hsv=cv2.cvtColor(q[...,:3],cv2.COLOR_RGB2HSV).astype(np.float32); hsv[...,1]=np.clip(hsv[...,1]*1.38,0,255); hsv[...,2]=np.clip((hsv[...,2]/255)**1.12*262,0,255); q[...,:3]=cv2.cvtColor(hsv.astype(np.uint8),cv2.COLOR_HSV2RGB); ys,xs=np.where(q[...,3]>40); q=q[ys.min():ys.max()+1,xs.min():xs.max()+1]; pm=q.astype(np.float32); pm[...,:3]*=pm[...,3:]/255; ITEMS[k]=skia.Image.fromarray(pm.astype(np.uint8),colorType=skia.kRGBA_8888_ColorType)
    return ITEMS
SMP=skia.SamplingOptions(skia.CubicResampler.Mitchell())
def it(c,k,cx,cy,s,shadow=True,a=1.):
    im=items()[k]; w,h=im.width(),im.height(); z=s/max(w,h); r=skia.Rect.MakeXYWH(cx-w*z/2,cy-h*z/2,w*z,h*z)
    if shadow: c.drawPath(ell(cx,cy+h*z/2-2,w*z*.36,s*.055),paint('#3a2036',.28,blur=4))
    p=skia.Paint(AntiAlias=True); p.setAlphaf(a); c.drawImageRect(im,r,SMP,p)
def dough(c,x,y,w,h,col,r=None,lift=7,hi=.42,sh=.30,a=1.,stroke=None):
    """A pressed lump of coloured dough: soft cast shadow, thick lower lip, sheen along the top."""
    r=h/2 if r is None else r; q=rect(x,y,w,h,r)
    c.drawPath(rect(x+2,y+lift+5,w-4,h,r),paint('#2b1530',sh,blur=9)); c.drawPath(rect(x,y+lift,w,h,r),paint(mix(col,'#3a1a2a',.30),a)); p=paint('#ffffff'); p.setShader(lin((0,y),(0,y+h),[(mix(col,'#ffffff',.16),a),(col,a),(mix(col,'#3a1a2a',.05),a)],[0,.45,1.])); c.drawPath(q,p)
    c.save(); c.clipPath(q,skia.ClipOp.kIntersect,True); c.drawPath(rect(x+r*.45,y+max(3,h*.055),w-r*.9,max(3,min(9,h*.09)),6),paint('#ffffff',hi)); c.restore()
    if stroke: c.drawPath(q,paint(stroke,w=5))
def ico(c,name,x,y,s,**k):
    import flat; flat.draw(c,name,x,y,s,ink=k.pop('ink','#4a2f3a'),ow=k.pop('ow',4.2),pal=dict(flat.BASE,gold='#ffc23d',yellow='#ffd65c',red='#ef6a50',blue='#4fa9d6',leaf='#7ac04f',green='#4aa45a'),**k)
def ring(c,cx,cy,r,w,t,col,bg='#ffffff',ba=.35):
    c.drawPath(ell(cx,cy,r),paint(bg,ba,w=w)); q=skia.Path(); q.addArc(skia.Rect.MakeLTRB(cx-r,cy-r,cx+r,cy+r),-90,360*t); c.drawPath(q,paint(col,w=w))
def load(f):
    a=cv2.imread(f)[...,::-1].copy(); return a
def grade(a,sat=1.10,con=1.05,warm=(1.015,1.0,.985),vig=.10):
    f=a.astype(np.float32)/255; g=f.mean(-1,keepdims=True); f=g+(f-g)*sat; f=(f-.5)*con+.5; f*=np.array(warm,np.float32); h,w=f.shape[:2]; yy,xx=np.mgrid[:h,:w].astype(np.float32); d=((xx/w-.5)**2+(yy/h-.5)**2)*2; f*=(1-vig*np.clip(d-.25,0,1))[...,None]; return np.clip(f*255,0,255).astype(np.uint8)
def stage(a):
    s=surf(a.shape[1],a.shape[0]); c=s.getCanvas(); c.drawImage(img(np.ascontiguousarray(a)),0,0); return s,c
