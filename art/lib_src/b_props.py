"""Everything that stands in the dough world."""
from b3d import *
def P_():     # palette
    mat('grass','#8cc64f',bump=.25,hexb='#74b344',mixs=.35,var=0); mat('blade','#86c04a',var=.16,bump=0); mat('blade2','#a9d65c',var=.14,bump=0)
    mat('soil','#9a5f3c',rough=.85,bump=.9,scale=7,hexb='#86502f',mixs=3,var=.05); mat('wet','#5e3626',rough=.42,bump=.9,scale=7,hexb='#4d2a20',mixs=3,var=.04,coat=.15); mat('path','#e9c98d',rough=.8,bump=.5,hexb='#dcb676',mixs=1.4,var=.05)
    mat('trunk','#8a5a3c',bump=.8,scale=5); mat('leafA','#5da843',var=.12); mat('leafB','#7fc04b',var=.12); mat('leafC','#3f8a4a',var=.1); mat('leafD','#a8d154',var=.1); mat('pink','#f7a8bd',var=.1); mat('pink2','#ffd0da',var=.08)
    mat('wall','#fbe9c6',bump=.4,scale=3,var=0); mat('tile','#d9623e',rough=.5,var=.13,bump=.3); mat('ridge','#b94a35',rough=.5); mat('wood','#a9683f',bump=.7,scale=6,var=.08); mat('wood2','#c98c55',bump=.7,scale=6,var=.1); mat('dark','#4a2f35',var=0); mat('green','#3e9a86',var=.03); mat('stone','#b9b7b3',bump=.8,scale=4,var=.1); mat('stone2','#95969c',bump=.8,scale=4,var=.1)
    mat('straw','#ecc974',bump=.9,scale=12,var=.08); mat('straw2','#d9ae57',bump=.9,scale=12,var=.08); mat('red','#e0483a',rough=.42,var=.04); mat('yellow','#ffc93f',var=.04); mat('white','#fdf8ec',var=.02); mat('cream','#f5e2bb',var=.03); mat('black','#241a24',rough=.18,bump=0,sss=0,var=0,coat=.6)
    mat('skin','#f9c79c',sss=.3,bump=.12,var=0); mat('blush','#f2917c',sss=.2,bump=0,var=0); mat('hair','#3a2a38',rough=.45,bump=.5,scale=6,var=0); mat('navy','#3c5aa6',var=0); mat('khaki','#d9bc7f',var=0); mat('hat','#f0d490',bump=.8,scale=14,var=0); mat('scarfW','#fff6e8',var=0); mat('brown','#7b4a33',var=.04); mat('copper','#d9793f',rough=.32,metal=.25,var=0,bump=.15); mat('sage','#a5d09a',var=0); mat('plum','#9a5595',var=0); mat('grey','#c5c2cc',var=0)
    mat('water','#4fb3d1',rough=.08,bump=.25,scale=1.6,sss=0,var=0,coat=.5,hexb='#3f9fc4',mixs=.5); mat('drop','#bfeaf7',rough=.05,bump=0,sss=0,var=0,coat=1.); mat('lily','#5fae4c',var=.1); mat('cabA','#7dbb4c',var=.06); mat('cabB','#c9e07b',var=.05); mat('rad','#fbf8ef',var=.03); mat('glass','#9adbe6',rough=.1,sss=0,bump=0,var=0,coat=.6); mat('gold','#f4b93c',rough=.35,var=0); mat('lamp','#ffd98a',emit=2.2,var=0,sss=0,bump=0); mat('orange','#f08a3c',var=.05); mat('ten','#c98d55',var=.1); mat('tea','#4f9a48',var=.14); mat('tea2','#83c04f',var=.14); mat('sand','#f1dba6',var=0,bump=.4); mat('blue','#4f8fc0',var=0); mat('snow','#f7fbff',var=0)
    return M
def grass_tuft(seed=0):
    r=random.Random(seed); p=[]
    for i in range(6):
        a=r.random()*6.28; h=r.uniform(.10,.2); d=r.uniform(.01,.05); lean=r.uniform(.02,.07); x,y=math.cos(a)*d,math.sin(a)*d; p.append((tube([(x,y,0),(x+math.cos(a)*lean*.4,y+math.sin(a)*lean*.4,h*.6),(x+math.cos(a)*lean,y+math.sin(a)*lean,h)],[.018,.014,.004],5,k=2),None,M['blade' if r.random()<.6 else 'blade2']))
    return join(p,'tuft')
def flower(col='white',seed=0,stem=.16):
    p=[(tube([(0,0,0),(.01,0,stem*.6),(0,0,stem)],.008,5,k=2),None,M['leafC'])]; q=ball(1,2)
    for i in range(5): a=i*2*pi/5; p.append((q,T(math.cos(a)*.038,math.sin(a)*.038,stem,rz=a,sx=.034,sy=.024,sz=.012),M[col]))
    p.append((q,T(0,0,stem+.008,s=.02),M['yellow' if col!='yellow' else 'orange'])); return join(p,'flower')
def tree(kind='A',seed=0,h=2.6,r=1.15,n=58):
    """Trunk plus a crown of small kneaded balls."""
    rr=random.Random(seed); b=rr.uniform(-.15,.15); p=[(tube([(0,0,-.1),(b*.4,.03,h*.25),(b,-.04,h*.5),(b*.6,.02,h*.72)],[.24,.16,.13,.10],12),None,M['trunk'])]
    for a in(0,2.1,4.2): p.append((tube([(math.cos(a)*.1,math.sin(a)*.1,.12),(math.cos(a)*.24,math.sin(a)*.24,.02),(math.cos(a)*.36,math.sin(a)*.36,-.05)],[.09,.06,.03],7,k=3),None,M['trunk']))
    for a in(.6,2.9): p.append((tube([(b*.8,0,h*.45),(b+math.cos(a)*.3,math.sin(a)*.3,h*.62),(b+math.cos(a)*.5,math.sin(a)*.5,h*.74)],[.07,.05,.03],7,k=3),None,M['trunk']))
    pal={'A':['leafA','leafA','leafB'],'B':['leafB','leafD','leafB'],'C':['leafC','leafC','leafA'],'P':['pink','pink','pink2']}[kind]; bl=[ball(1,2,.22,1.4,s) for s in range(4)]; c=Vector((b*.6,0,h*.92))
    p.append((bl[0],T(*c,s=r*.72),M[pal[0]]))
    for i in range(n):
        z=1-2*(i+.5)/n; ph=i*2.39996; q=math.sqrt(1-z*z); d=Vector((q*math.cos(ph),q*math.sin(ph),z*.80)); 
        if z<-.72: continue
        s=r*rr.uniform(.20,.31); w=c+d*r*rr.uniform(.72,.88); p.append((bl[i%4],T(*w,rr.random()*6,rr.random()*6,0,s=s),M[pal[rr.randrange(3)] if z>-.25 else pal[0]]))
    return join(p,'tree'+kind)
def bush(kind='A',seed=0,s=.4):
    rr=random.Random(seed); bl=[ball(1,2,.22,1.4,q) for q in range(3)]; pal={'A':['leafA','leafB'],'C':['leafC','leafA'],'P':['pink','pink2'],'T':['tea','tea2']}[kind]; p=[]
    for i in range(16): a=i*2.4; d=s*.75*math.sqrt(i/16); p.append((bl[i%3],T(math.cos(a)*d,math.sin(a)*d,s*(.62-.42*(i/16)),rr.random()*6,0,0,s=s*rr.uniform(.34,.46)),M[pal[rr.randrange(2)]]))
    return join(p,'bush')
def cabbage(seed=0):
    r=random.Random(seed); p=[]
    for ring,(n,l,w,b,tilt,mt) in enumerate(((7,.30,.17,1.0,.10,'cabA'),(6,.25,.15,1.25,.55,'cabA'),(5,.20,.13,1.5,.95,'cabB'))):
        lf=leaf(l,w,b*.6,.35,6,7,wave=.12,th=.014)
        for i in range(n): a=2*pi*i/n+ring*.4+r.uniform(-.1,.1); p.append((lf,Matrix.Rotation(a,4,'Z')@T(0,.03,.05+ring*.01,rx=tilt),M[mt]))
    p.append((ball(.135,3,.10,3,seed,(1,1,.92)),T(0,0,.15),M['cabB']))
    lf=leaf(.22,.13,1.6,.5,6,7,th=.012)
    for i in range(3): p.append((lf,Matrix.Rotation(i*2.1+.3,4,'Z')@T(0,-.10,.12,rx=1.25),M['cabB']))
    return join(p,'cabbage')
def radish(seed=0):
    r=random.Random(seed); p=[(ball(.085,3,.05,2,seed,(1,1,.9)),T(0,0,.045),M['rad'])]
    for i in range(7): a=i*2.4; lf=leaf(r.uniform(.26,.36),.055,r.uniform(.5,1.0),.25,4,8,wave=.25,th=.012); p.append((lf,Matrix.Rotation(a,4,'Z')@T(0,.015,.10,rx=r.uniform(1.0,1.3)),M['leafA' if i%3 else 'leafB']))
    return join(p,'radish')
def potato(seed=0):
    r=random.Random(seed); p=[]; lf=leaf(.13,.05,.9,.2,4,6,th=.012)
    for i in range(26): a=i*2.4; d=.02+.13*math.sqrt(i/26); h=.22-.13*(i/26); p.append((lf,Matrix.Translation((math.cos(a)*d,math.sin(a)*d,h))@Matrix.Rotation(a-pi/2,4,'Z')@T(rx=.45-.4*(i/26)),M['leafC' if i%3 else 'leafA']))
    for i in range(5): a=i*1.26; p.append((tube([(0,0,0),(math.cos(a)*.05,math.sin(a)*.05,.12),(math.cos(a)*.1,math.sin(a)*.1,.18)],.012,5,k=2),None,M['leafB']))
    for i in range(3 if seed%2 else 0): a=i*2.1; p.append((flower('white',0,.05),T(math.cos(a)*.07,math.sin(a)*.07,.22),None))
    return join(p,'potato')
def berry(s=1.):
    p=[(lathe(rnd_prof([(0,-.10),(.028,-.085),(.055,-.04),(.066,0),(.056,.028),(.02,.034),(0,.034)],3),16),None,M['red'])]; q=ball(1,1)
    for i in range(20): z=-.075+.09*(i/20); a=i*2.4; rad=np.interp(z,[-.10,-.085,-.04,0,.028],[0,.028,.055,.066,.056]); p.append((q,T(math.cos(a)*rad,math.sin(a)*rad,z,s=.0052),M['yellow']))
    lf=leaf(.05,.016,-.7,.1,2,4,th=.006)
    for i in range(6): p.append((lf,Matrix.Rotation(i*1.047,4,'Z')@T(0,.006,.034),M['leafA']))
    p.append((tube([(0,0,.03),(0,.004,.055),(.006,.01,.075)],.006,5,k=2),None,M['leafB'])); return join(p,'berry')
def strawberry(seed=0,fruit=4):
    r=random.Random(seed); p=[]; lf=leaf(.11,.052,.7,.2,4,6,wave=.1,th=.012)
    for i in range(9):
        a=i*2.4; d=.05+.09*math.sqrt(i/9); h=.17-.08*(i/9); x,y=math.cos(a)*d,math.sin(a)*d; p.append((tube([(0,0,0),(x*.5,y*.5,h*.7),(x,y,h)],.008,5,k=2),None,M['leafB']))
        for k in(-1.1,0,1.1): p.append((lf,Matrix.Translation((x,y,h))@Matrix.Rotation(a-pi/2+k,4,'Z')@T(rx=.15),M['leafA' if i%2 else 'leafC']))
    b=berry()
    for i in range(fruit): a=i*1.7+seed; d=.17; p.append((b,T(math.cos(a)*d,math.sin(a)*d,.085,rx=.35*math.sin(a),ry=.35*math.cos(a),s=r.uniform(.8,1.05)),None))
    if seed%2: 
        for i in range(2): a=i*2.6+1+seed; p.append((flower('white',0,.05),T(math.cos(a)*.10,math.sin(a)*.10,.16),None))
    return join(p,'strawb')
def sprout():
    lf=leaf(.08,.028,.6,.2,3,5,th=.01); return join([(tube([(0,0,0),(0,0,.05)],.008,5,k=2),None,M['leafD']),(lf,T(0,0,.05,rx=.55),M['leafD']),(lf,Matrix.Rotation(pi,4,'Z')@T(0,0,.05,rx=.55),M['leafB'])],'sprout')
def cucumber(): return join([(tube([(0,0,.09),(.008,0,.03),(.004,0,-.04),(-.01,0,-.10)],[.012,.028,.030,.016],10),None,M['leafC']),(ball(.014,2),T(-.01,0,-.112),M['yellow'])],'cuc')
def trellis(n=5,seed=0):
    r=random.Random(seed); p=[]; W_=n*.8
    for i in range(n+1):
        x=i*.8
        for s in(-1,1): p.append((tube([(x,s*.30,0),(x+.01,s*.12,.65),(x,-s*.05,1.2)],.022,7,k=2),None,M['straw2']))
    p.append((tube([(-.08,0,1.12),(W_/2,0,1.13),(W_+.08,0,1.12)],.024,7,k=2),None,M['straw2']))
    for z,y in((.42,-.20),(.78,-.10)): p.append((tube([(-.05,y,z),(W_/2,y,z),(W_+.05,y,z)],.014,6,k=2),None,M['straw2']))
    lf=leaf(.21,.115,.7,.22,5,6,wave=.12,th=.014); cu=cucumber()
    for i in range(int(n*17)):
        x=r.uniform(-.05,W_+.05); z=r.uniform(.12,1.16); y=-.30*(1-z/1.2)-.05; p.append((lf,T(x,y,z,rx=-1.0+r.uniform(-.4,.4),rz=pi+r.uniform(-.7,.7),s=r.uniform(.75,1.15)),M[['leafA','leafC','leafB'][r.randrange(3)]]))
        if i%2: p.append((lf,T(x,-y,z,rx=-1.0+r.uniform(-.4,.4),rz=r.uniform(-.7,.7),s=r.uniform(.75,1.1)),M['leafC']))
    for i in range(int(n*2.2)): x=r.uniform(.05,W_-.05); z=r.uniform(.35,.95); p.append((cu,T(x,-.30*(1-z/1.2)-.13,z,s=1.35),None))
    for i in range(int(n*1.6)): x=r.uniform(.05,W_-.05); z=r.uniform(.45,1.1); p.append((flower('yellow',0,.02),T(x,-.30*(1-z/1.2)-.14,z,rx=1.3,s=1.2),None))
    return join(p,'trellis')
def fence(n=4):
    p=[]
    for i in range(n+1): p.append((lathe(rnd_prof([(.055,-.1),(.058,.3),(.05,.62),(.03,.68),(0,.69)],3),9,wob=.12,seed=i),T(i*.9,0,0),M['wood2']))
    for z in(.24,.48): p.append((tube([(-.1,0,z+.01),(n*.3,.012,z-.01),(n*.6,-.01,z+.012),(n*.9+.1,0,z)],.034,8,k=4),None,M['wood2']))
    return join(p,'fence')
def rock(s=.3,seed=0): return join([(ball(s,3,.45,1.1,seed,(1,.85,.62)),T(0,0,s*.25),M['stone' if seed%2 else 'stone2'])],'rock')
def stump():
    p=[(lathe(rnd_prof([(.25,-.05),(.20,.05),(.18,.2),(.175,.26),(0,.262)],3),16,wob=.1),None,M['trunk']),(lathe([(.155,.262),(.155,.268),(0,.269)],16),None,M['cream'])]
    for q in(.11,.06): p.append((tube([(q*math.cos(a*pi/6),q*math.sin(a*pi/6),.269) for a in range(13)],.005,4,k=1),None,M['ten']))
    return join(p,'stump')
def jar(s=1.,m='brown'): return join([(lathe(rnd_prof([(.10*s,0),(.17*s,.08*s),(.21*s,.22*s),(.17*s,.38*s),(.12*s,.42*s),(.14*s,.46*s),(.13*s,.47*s),(.10*s,.45*s),(0,.44*s)],4),22,wob=.03),None,M[m])],'jar')
def pot(col='pink',seed=0):
    p=[(lathe(rnd_prof([(.09,0),(.12,.1),(.145,.19),(.16,.2),(.16,.235),(.135,.235),(.12,.2),(0,.2)],3),18),None,M['ridge'])]; f=flower(col,0,.18)
    for i in range(7): a=i*2.4; d=.09*math.sqrt(i/7); p.append((f,T(math.cos(a)*d,math.sin(a)*d,.17,rx=-math.sin(a)*.3,ry=math.cos(a)*.3,s=1.35),None))
    p.append((bush('A',seed,.13),T(0,0,.17),None)); return join(p,'pot')
def sack(top='white',s=1.,body='cream'):
    return join([(lathe(rnd_prof([(.15,0),(.22,.05),(.235,.18),(.20,.32),(.19,.37),(.215,.39),(.21,.42),(.18,.40),(0,.385)],4),20,wob=.10,seed=3),T(s=s),M[body]),(ball(1,2,.2,3,1),T(0,0,.385*s,sx=.175*s,sy=.175*s,sz=.075*s),M[top])],'sack')
def seedbag(m='red'):
    return join([(lathe(rnd_prof([(.07,0),(.115,.03),(.125,.11),(.09,.19),(.045,.215),(.06,.245),(.085,.285),(.05,.275),(0,.26)],4),18,wob=.14,seed=5),None,M['cream']),(lathe([(.052,.205),(.06,.212),(.06,.222),(.052,.23)],14),None,M[m])],'seedbag')
def basket(r=.3,h=.22,m='straw2',k=9):
    p=[(lathe(rnd_prof([(r*.72,0),(r*.9,h*.4),(r,h),(r*.93,h),(r*.82,h*.35),(0,h*.2)],4),26),None,M[m])]
    for j in range(5): z=h*(.12+.2*j); rr=r*(.74+.27*(z/h)); p.append((tube([(rr*math.cos(a*pi/9),rr*math.sin(a*pi/9),z+.006*(-1)**a) for a in range(19)],.013,5,k=1),None,M['straw' if j%2 else m]))
    p.append((tube([(r*1.0*math.cos(a*pi/9),r*1.0*math.sin(a*pi/9),h) for a in range(19)],.02,6,k=1),None,M['straw'])); return join(p,'basket')
def crate(w=.9,d=.6,h=.42):
    p=[(box(w-.06,d-.06,.04),T(0,0,.03),M['wood'])]
    for z in(.04,.17,.30):
        for y in(-d/2,d/2): p.append((box(w,.04,.105,.015),T(0,y,z),M['wood2']))
        for x in(-w/2,w/2): p.append((box(.04,d,.105,.015),T(x,0,z),M['wood2']))
    for x in(-w/2,w/2):
        for y in(-d/2,d/2): p.append((box(.07,.07,h+.02,.02),T(x,y,0),M['wood']))
    return join(p,'crate')
def tileshape(w=.26,l=.30): 
    V=[];F=[]; n=6
    for z0 in(0,-.03):
        for j,(y,sc) in enumerate(((0,1),(l*.6,1),(l*.85,.82),(l,.45))):
            for i in range(n+1): u=i/n*2-1; V.append((u*w/2*sc,y,z0+.035*(1-u*u)))
    N_=n+1; off=4*N_
    for j in range(3):
        for i in range(n): a=j*N_+i; F.append((a,a+1,a+N_+1,a+N_)); b=a+off; F.append((b,b+N_,b+N_+1,b+1))
    for i in range(n): a=3*N_+i; F.append((a,a+1,a+off+1,a+off))
    return mesh(V,F,'tile')
def roof(L_=5.4,run=2.3,rise=1.6,flare=.32,seed=0,th='tile',tw=.27,tl=.25):
    """Two slopes of scalloped tiles with eaves that lift toward the ends. Ridge along X, centred, z=0 at the eave."""
    r=random.Random(seed); ts=tileshape(tw,.32); ob=[]; tm=[]
    for v in range(4): q=ts.copy(); q.materials.clear(); q.materials.append(M['tile']); tm.append(q)
    def pt(u,t): # u -1..1 along ridge, t 0 ridge ->1 eave
        s=abs(u)**3.2; y=run*t; z=rise*max(0.,1-t)**1.18-max(0.,t-1)*.5+flare*s*(.35+.65*t)-.06*math.sin(pi*t); return y,z
    nr=int(math.hypot(run,rise)/tl*1.06)+1; nc=int(L_/tw)
    p=[]
    for side in(1,-1):
        for j in range(nr):
            t0=j/nr; t1=min(1.02,(j+1.35)/nr)
            for i in range(nc+(j%2)):
                x=-L_/2+(i+.5*(1-(j%2))*1.0+(0 if j%2 else 0))*tw; x=min(max(x,-L_/2),L_/2); u=x/(L_/2); y0,z0=pt(u,t0); y1,z1=pt(u,t1); d=Vector((0,(y1-y0)*side,z1-z0)); ang=math.atan2(d.z,abs(d.y)); m=Matrix.Translation((x,y0*side,z0+.04+r.uniform(0,.006)))@Matrix.Rotation(0 if side>0 else pi,4,'Z')@Matrix.Rotation(ang,4,'X')@Matrix.Rotation(r.uniform(-.03,.03),4,'Z'); p.append((tm[0],m))
    # under-roof slab
    V=[];F=[]; nu=16; nt=8
    for side in(1,-1):
        for j in range(nt+1):
            for i in range(nu+1): u=i/nu*2-1; y,z=pt(u,j/nt); V.append((u*L_/2*.985,y*side*.98,z-.02))
    for s in range(2):
        for j in range(nt):
            for i in range(nu): a=s*(nt+1)*(nu+1)+j*(nu+1)+i; F.append((a,a+1,a+nu+2,a+nu+1))
    rg=[(-L_/2-.22,0,rise+flare*1.0+.30),(-L_/2,0,rise+flare+.10),(-L_/4,0,rise+flare*.12+.09),(0,0,rise+.09),(L_/4,0,rise+flare*.12+.09),(L_/2,0,rise+flare+.10),(L_/2+.22,0,rise+flare*1.0+.30)]
    ex=[(mesh(V,F,'under'),None,M['wood']),(tube(rg,[.05,.11,.115,.115,.115,.11,.05],10),None,M['ridge'])]
    for side in(1,-1):
        for e in(1,-1): ex.append((tube([(e*L_/2,pt(e,t)[0]*side,pt(e,t)[1]+.06) for t in np.linspace(0,1.06,7)],[.07]*6+[.03],8,k=2),None,M['ridge']))
    return p,join(ex,'roofbase')
def house(mx=Matrix()):
    """Three-bay tiled house with a veranda."""
    W_,D,H_=4.6,3.0,1.98; p=[]
    p.append((box(W_+.9,D+1.7,.28,.06),T(0,-.35,0),M['stone'])); p.append((box(1.3,.35,.14,.04),T(0,-2.12,0),M['stone'])); z=.28
    p.append((box(W_,D,H_,.05),T(0,.15,z),M['wall'])); p.append((box(W_+.04,D+.04,.34,.04),T(0,.15,z),M['ridge']))
    for x in(-W_/2,-.82,.82,W_/2): p.append((lathe(rnd_prof([(.12,0),(.12,.08),(.085,.12),(.08,H_-.1),(.10,H_+.02)],3),14),T(x,-1.78,z),M['wood'])); p.append((box(.13,.10,H_,.03),T(x,-1.37,z),M['wood']))
    p.append((box(W_+.3,.14,.14,.03),T(0,-1.78,z+H_-.04),M['wood']))
    # door
    p.append((box(1.12,.10,1.50,.03),T(0,-1.36,z),M['dark']))
    for s in(-1,1):
        p.append((box(.50,.06,1.42,.03),T(s*.265,-1.41,z+.03),M['wood2'])); p.append((box(.36,.03,.62,.02),T(s*.265,-1.45,z+.72),M['lamp'])); p.append((box(.36,.03,.46,.02),T(s*.265,-1.45,z+.14),M['wood']))
        for q in(-.09,.09): p.append((box(.025,.03,.62,.005),T(s*.265+q,-1.47,z+.72),M['wood']))
        p.append((box(.36,.03,.025,.005),T(s*.265,-1.47,z+1.02),M['wood'])); p.append((ball(.032,2),T(s*.06,-1.47,z+.55),M['gold'])); p.append((box(.15,.03,1.25,.01),T(s*.70,-1.38,z+.18),M['red']))
        for k in range(5): p.append((ball(.035,2),T(s*.70,-1.40,z+.32+k*.24,sx=.04,sy=.012,sz=.05),M['gold']))
    for s in(-1,1):       # windows
        x=s*1.56; p.append((box(.86,.10,.72,.03),T(x,-1.36,z+.70),M['wood'])); p.append((box(.44,.05,.58,.01),T(x,-1.40,z+.77),M['glass'])); p.append((box(.03,.05,.58,.005),T(x,-1.43,z+.77),M['wood'])); p.append((box(.44,.05,.03,.005),T(x,-1.43,z+1.05),M['wood']))
        for q in(-1,1): 
            p.append((box(.20,.05,.62,.02),T(x+q*.33,-1.43,z+.75),M['green']))
            for k in range(5): p.append((box(.15,.03,.045,.012),T(x+q*.33,-1.46,z+.81+k*.11),M['green']))
        p.append((box(.92,.20,.07,.02),T(x,-1.44,z+.62),M['wood2'])); f=flower(['pink','yellow'][s>0],0,.08)
        for k in range(6): p.append((f,T(x-.34+k*.136,-1.48,z+.68,s=1.5),None))
    put(join(p,'house'),mx)
    tl,base=roof(W_+1.4,2.36,1.62,.34); up=T(0,-.28,z+H_-.02); put(base,mx@up)
    for me,m in tl: put(me,mx@up@m)
    # lanterns
    for x in(-1.2,1.2):
        l=[(ball(1,3),T(0,0,0,sx=.13,sy=.13,sz=.11),M['red']),(lathe([(.05,.09),(.055,.12),(0,.121)],10),None,M['gold']),(lathe([(.05,-.12),(.055,-.09),(0,-.089)],10),None,M['gold']),(tube([(0,0,.12),(0,0,.24)],.006,4,k=1),None,M['dark']),(tube([(0,0,-.12),(0,.005,-.26)],[.012,.02],6,k=1),None,M['gold'])]; put(join(l,'lantern'),mx@T(x,-1.85,z+H_-.30))
def coop(mx=Matrix()):
    p=[(box(1.9,1.5,1.0,.05),T(0,0,.22),M['wood2'])]
    for x in np.linspace(-.9,.9,8): p.append((box(.035,.03,1.0,.01),T(x,-.76,.22),M['wood']))
    p.append((box(.5,.06,.62,.02),T(0,-.77,.24),M['dark'])); 
    for x in(-.62,.62): p.append((box(.34,.06,.3,.02),T(x,-.77,.62),M['wood'])); p.append((box(.26,.05,.22,.01),T(x,-.80,.66),M['lamp']))
    for x in(-.8,.8):
        for y in(-.6,.6): p.append((box(.12,.12,.24,.02),T(x,y,0),M['wood']))
    p.append((box(.46,.9,.05,.015),T(0,-1.12,.10,rx=.27),M['wood'])); 
    for k in range(5): p.append((box(.46,.05,.03,.01),T(0,-.80-k*.16,.225-k*.045,rx=.27),M['wood2']))
    # thatch: layered straw rolls
    r=random.Random(4); st_=[lathe(rnd_prof([(.02,0),(.062,.05),(.066,.30),(.050,.46),(.012,.54)],2),7,wob=.25,seed=q) for q in range(5)]
    for side in(1,-1):
        for j in range(7):
            t=j/6; y=side*(.06+1.02*t); z=1.99-.80*t
            for i in range(24): x=-1.24+i*.108; p.append((st_[(i+j)%5],Matrix.Translation((x+r.uniform(-.02,.02),y,z+r.uniform(-.015,.015)))@Matrix.Rotation(side*(2.16)+r.uniform(-.07,.07),4,'X')@Matrix.Rotation(r.uniform(-.06,.06),4,'Y'),M['straw' if r.random()<.68 else 'straw2']))
    p.append((tube([(-1.3,0,1.98),(0,0,2.02),(1.3,0,1.98)],.13,10,k=4),None,M['straw2']))
    for x in(-.9,-.3,.3,.9): p.append((tube([(x,-.16,1.94),(x,0,2.16),(x,.16,1.94)],.02,6,k=3),None,M['wood']))
    put(join(p,'coop'),mx)
def hen(col='orange',s=1.):
    p=[(ball(1,3),T(0,0,.24,sx=.20,sy=.15,sz=.16),M[col]),(tube([(-.11,0,.27),(-.18,0,.38),(-.19,0,.45)],[.11,.085,.075],12),None,M[col]),(ball(1,3),T(-.195,0,.465,sx=.08,sy=.072,sz=.075),M[col])]
    for i,a in enumerate((-.35,0,.35)): p.append((leaf(.24,.06,-.7,.2,4,6,th=.02),Matrix.Translation((.13,a*.12,.28))@Matrix.Rotation(-pi/2+a,4,'Z')@T(rx=.85),M['brown' if col!='white' else 'grey']))
    for i,(x,z,q) in enumerate(((-.235,.535,.026),(-.20,.555,.032),(-.165,.54,.027))): p.append((ball(1,2),T(x,0,z,sx=q,sy=.016,sz=q*1.2),M['red']))
    p.append((lathe([(.024,0),(.012,.03),(0,.05)],8),T(-.262,0,.455,ry=-pi/2),M['yellow'])); p.append((ball(1,2),T(-.262,0,.42,sx=.012,sy=.014,sz=.024),M['red']))
    for y in(-1,1): p.append((ball(.0125,2),T(-.245,y*.055,.48),M['black'])); p.append((ball(1,3),T(.02,y*.135,.26,sx=.12,sy=.035,sz=.085,ry=.25),M['brown' if col!='white' else 'grey'])); p.append((tube([(0,y*.05,.12),(0,y*.05,.03),(-.01,y*.05,0)],.011,5,k=2),None,M['yellow'])); p.append((tube([(.03,y*.05,.008),(-.05,y*.05,.008)],.011,5,k=1),None,M['yellow']))
    return join(p,'hen')
def chick(): return join([(ball(1,3),T(0,0,.075,sx=.07,sy=.058,sz=.06),M['yellow']),(ball(.045,3),T(-.045,0,.14),M['yellow']),(lathe([(.013,0),(0,.025)],6),T(-.085,0,.138,ry=-pi/2),M['orange']),(ball(.007,1),T(-.075,.028,.15),M['black']),(ball(.007,1),T(-.075,-.028,.15),M['black'])],'chick')
def duck():
    p=[(ball(1,3),T(.02,0,.09,sx=.19,sy=.125,sz=.105),M['white']),(tube([(-.10,0,.12),(-.15,0,.22),(-.145,0,.28)],[.07,.048,.045],10),None,M['white']),(ball(1,3),T(-.155,0,.30,sx=.066,sy=.058,sz=.056),M['white']),(ball(1,2),T(-.225,0,.288,sx=.045,sy=.032,sz=.013),M['orange']),(lathe([(.05,0),(.02,.08),(0,.11)],8),T(.17,0,.12,ry=1.0),M['white'])]
    for y in(-1,1): p.append((ball(.0105,2),T(-.18,y*.046,.315),M['black'])); p.append((ball(1,3),T(.04,y*.11,.115,sx=.115,sy=.028,sz=.06,ry=.12),M['grey']))
    return join(p,'duck')
def dog():
    p=[(tube([(-.17,0,.27),(0,0,.27),(.17,0,.28)],[.105,.105,.10],14),None,M['gold']),(ball(1,3),T(-.27,0,.44,sx=.125,sy=.13,sz=.12),M['gold']),(ball(1,3),T(-.375,0,.405,sx=.075,sy=.062,sz=.052),M['cream']),(ball(.02,2),T(-.445,0,.425),M['black']),(tube([(.22,0,.32),(.33,0,.42),(.32,0,.54),(.23,0,.53),(.25,0,.46)],[.05,.045,.038,.03,.015],9),None,M['gold']),(tube([(-.30+.10*math.cos(a),.115*math.sin(a),.335) for a in np.linspace(0,2*pi,13)],.022,7,k=1),T(.05,0,-.0),M['red']),(ball(1,3),T(-.06,0,.215,sx=.17,sy=.085,sz=.07),M['cream'])]
    for y in(-1,1):
        p.append((lathe(rnd_prof([(.045,0),(.03,.07),(0,.125)],3),8),T(-.225,y*.075,.53,rx=-y*.22,sx=1,sy=.55),M['brown'])); p.append((ball(.0165,2),T(-.365,y*.055,.465),M['black']))
        for x in(-.15,.16): p.append((tube([(x,y*.06,.24),(x,y*.065,.10),(x-.01,y*.065,.02)],[.05,.038,.042],8,k=3),None,M['gold']))
    return join(p,'dog')
def cow():
    p=[(tube([(-.42,0,.72),(-.1,0,.74),(.28,0,.73),(.5,0,.74)],[.25,.31,.31,.24],18),None,M['white']),(tube([(.70,0,.88),(.76,0,.6),(.75,0,.42)],[.03,.02,.04],7),None,M['brown']),(ball(1,3),T(.18,0,.46,sx=.13,sy=.11,sz=.08),M['pink']),(tube([(-.55,0,.86),(-.72,0,.95)],[.17,.16],12,k=3),None,M['white']),(ball(1,3),T(-.82,0,.98,sx=.17,sy=.165,sz=.185),M['white']),(ball(1,3),T(-.95,0,.89,sx=.115,sy=.135,sz=.10),M['pink'])]
    for a,b,c,q in((.05,-.27,.90,.17),(.32,.24,.92,.19),(-.25,.27,.80,.13),(.42,-.20,.72,.14),(-.80,-.12,1.07,.10),(-.80,.13,1.05,.09)): p.append((ball(1,3,.25,1.5,int(a*50)),T(a,b*.80,c*.93+.03,sx=q,sy=q*.55,sz=q*.85),M['brown']))
    for y in(-1,1):
        p.append((ball(.024,2),T(-.945,y*.085,1.035),M['black'])); p.append((ball(1,3),T(-.78,y*.235,1.03,sx=.05,sy=.10,sz=.045,rx=y*.3),M['brown'])); p.append((tube([(-.79,y*.10,1.13),(-.80,y*.17,1.22),(-.82,y*.15,1.30)],[.035,.028,.008],7,k=3),None,M['cream'])); p.append((ball(1,2),T(-1.055,y*.045,.90,sx=.01,sy=.018,sz=.022),M['brown']))
        for x in(-.36,.40): p.append((tube([(x,y*.17,.6),(x,y*.17,.3),(x,y*.17,.1)],[.10,.075,.075],10,k=3),None,M['white'])); p.append((lathe([(.085,0),(.082,.09),(0,.091)],12),T(x,y*.17,0),M['brown']))
    return join(p,'cow')
def nonla(r=.42,h=.26,m='hat'):
    p=[(lathe(rnd_prof([(r,0),(r*.98,.012),(r*.5,h*.52),(r*.06,h*.98),(0,h)],4),36),None,M[m])]
    for k in range(1,9): q=k/9; rr=r*(1-q); p.append((tube([(rr*1.004*math.cos(a*pi/12),rr*1.004*math.sin(a*pi/12),h*q**1.02+.004) for a in range(25)],.0045,4,k=1),None,M['straw2']))
    return join(p,'nonla')
def can():
    p=[(lathe(rnd_prof([(.10,0),(.105,.02),(.095,.15),(.09,.165),(.082,.16),(0,.14)],3),20),None,M['copper']),(tube([(-.08,0,.05),(-.16,0,.11),(-.23,0,.20)],[.026,.02,.016],9),None,M['copper']),(lathe([(.016,0),(.042,.03),(0,.034)],12),T(-.23,0,.20,ry=-.95),M['copper']),(tube([(.09,0,.14),(.17,0,.13),(.17,0,.05),(.09,0,.03)],.013,7),None,M['copper']),(tube([(-.06,0,.16),(-.03,0,.25),(.04,0,.25),(.07,0,.16)],.012,7),None,M['copper'])]
    return join(p,'can')
def face(p,x,z,r,mt=1.,smile=True):
    """Bead eyes, cheeks, small smile on a head of radius r centred at (0,0,z); faces -Y."""
    for s in(-1,1):
        a=s*.40; y=-math.cos(a)*r*.965; p.append((ball(1,3),T(x+math.sin(a)*r,y,z+.02*r,sx=r*.088,sy=r*.05,sz=r*.135,rz=a),M['black'])); p.append((ball(1,2),T(x+math.sin(a)*r-.03*r,y-.045*r,z+.085*r,s=r*.028),M['white']))
        b=s*.72; p.append((ball(1,3),T(x+math.sin(b)*r*.955,-math.cos(b)*r*.955,z-.20*r,sx=r*.14,sy=r*.03,sz=r*.085,rz=b),M['blush'])); p.append((tube([(x+math.sin(a+s*q)*r*1.0,-math.cos(a+s*q)*r*1.0,z+(.26+w)*r) for q,w in((-.13,0),(0,.05),(.14,.01))],r*.022,6,k=3),None,M['hair']))
    if smile: p.append((tube([(x-.12*r,-r*.985,z-.27*r),(x,-r*1.005,z-.325*r),(x+.12*r,-r*.985,z-.27*r)],r*.02,6,k=4),None,M['ridge']))
    p.append((ball(1,2),T(x,-r*1.0,z-.10*r,sx=r*.045,sy=r*.05,sz=r*.04),M['skin']))
def farmer():
    p=[]; r=.235; z=1.0
    for s in(-1,1): p.append((tube([(s*.085,0,.42),(s*.09,0,.22),(s*.09,0,.08)],[.085,.075,.07],11,k=3),None,M['khaki'])); p.append((ball(1,3),T(s*.092,-.03,.045,sx=.075,sy=.115,sz=.055),M['brown']))
    p.append((lathe(rnd_prof([(.12,.36),(.185,.40),(.19,.55),(.165,.70),(.10,.79),(0,.80)],4),22),None,M['navy'])); p.append((tube([(.187*math.cos(a*pi/8),.187*math.sin(a*pi/8),.42) for a in range(17)],.018,6,k=1),None,M['khaki']))
    p.append((ball(1,3),T(0,0,z,sx=r,sy=r*.97,sz=r*.95),M['skin'])); face(p,0,z,r)
    p.append((ball(1,3,.06,3),T(0,.035,z+.05,sx=r*1.04,sy=r*.98,sz=r*.95),M['hair'])) if False else None
    for a in np.linspace(1.22,2*pi-1.22,9): b=abs(a-pi)/1.92; p.append((ball(1,3),T(math.sin(a)*r*.90,-math.cos(a)*r*.90,z+.02+.035*b,rz=a,sx=.070-.018*b,sy=.055,sz=.125-.055*b),M['hair']))
    p.append((lathe(rnd_prof([(.40,0),(.41,.02),(.27,.055),(.235,.07),(.225,.16),(.17,.225),(0,.24)],4),34,wob=.05),T(0,.03,z+.10,rx=-.26),M['hat'])); p.append((tube([(.242*math.cos(a*pi/10),.242*math.sin(a*pi/10),.085) for a in range(21)],.022,7,k=1),T(0,.03,z+.10,rx=-.26),M['brown']))
    p.append((tube([(.145*math.cos(a*pi/8),.145*math.sin(a*pi/8),.775+.012*math.sin(a)) for a in range(17)],.052,9,k=1),None,M['red'])); p.append((tube([(.06,-.15,.76),(.09,-.20,.68),(.08,-.21,.58)],[.04,.05,.03],8,flat=.5),None,M['red']))
    for k in range(8): a=k*pi/4+.2; p.append((ball(1,2),T(.19*math.cos(a),.19*math.sin(a),.785,sx=.02,sy=.02,sz=.035),M['scarfW']))
    # arms forward, can held on his right (-X)
    p.append((tube([(-.16,0,.70),(-.27,-.10,.60),(-.36,-.20,.56)],[.06,.055,.05],10),None,M['navy'])); p.append((ball(.05,3),T(-.385,-.225,.55),M['skin'])); p.append((tube([(.16,0,.70),(.17,-.16,.60),(-.02,-.27,.56)],[.06,.055,.045],10),None,M['navy'])); p.append((ball(.048,3),T(-.06,-.28,.555),M['skin']))
    p.append((can(),T(-.43,-.27,.36,ry=-.45,rz=.35,s=1.25),None)); return join(p,'farmer')
def ribbon(pts,w=1.,h=.05,seed=0,k=8,name='ribbon'):
    """Flat strip with soft rounded edges (paths, terraces)."""
    P=spl3([(x,y,0) for x,y in pts],k); n=len(P); V=[];F=[]; m=9; r=random.Random(seed)
    for i,p in enumerate(P):
        t=(P[min(i+1,n-1)]-P[max(i-1,0)]).normalized(); s=Vector((t.y,-t.x,0))
        for j in range(m): u=j/(m-1)*2-1; q=w/2*(1+.16*noise.noise(Vector((p.x*.9+j//(m//2+1)*7,p.y*.9,seed)))); V.append(p+s*u*q+Vector((0,0,h*(1-abs(u)**5)-.005)))
    for i in range(n-1):
        for j in range(m-1): a=i*m+j; F.append((a,a+1,a+m+1,a+m))
    return mesh(V,F,name)
def disc(pts,h=.03,name='disc',rings=5,dome=0.):
    """Filled closed curve with a rounded rim."""
    P=spl3([(x,y,0) for x,y in pts]+[(pts[0][0],pts[0][1],0)],6)[:-1]; c=sum(P,Vector())/len(P); V=[];F=[]; n=len(P)
    for r in range(rings):
        q=1-r*.05 if r<3 else [1,.95,.9,.5,.0][r]; z=[0,h*.8,h,h+dome*.7,h+dome][r]
        for p in P: v=c+(p-c)*q; V.append((v.x,v.y,z))
    for r in range(rings-1):
        for i in range(n): a=r*n+i; b=r*n+(i+1)%n; F.append((a,b,b+n,a+n))
    return mesh(V,F,name)
def bamboo(seed=0,n=9,h=3.4):
    r=random.Random(seed); p=[]; lf=leaf(.42,.045,.9,.1,2,6,th=.01)
    for i in range(n):
        a=i*2.4; d=.45*math.sqrt(i/n); x,y=math.cos(a)*d,math.sin(a)*d; H_=h*r.uniform(.75,1.05); lx,ly=x*r.uniform(1.6,2.6),y*r.uniform(1.6,2.6); top=(lx*1.25,ly*1.25,H_)
        P=[(x,y,-.05),(x*1.05,y*1.05,H_*.4),(lx*.9,ly*.9,H_*.8),top]; p.append((tube(P,[.052,.048,.036,.014],9),None,M['leafB'])); S_=spl3(P,6)
        for q in range(2,len(S_)-1,2): p.append((lathe([(.05,-.012),(.058,0),(.05,.012)],9),Matrix.Translation(S_[q])@align(S_[q+1]-S_[q-1]),M['leafD']))
        for q in range(26):
            t=r.uniform(.42,1.); c=S_[min(len(S_)-1,int(t*(len(S_)-1)))]; p.append((lf,Matrix.Translation(c+Vector((r.uniform(-.16,.16),r.uniform(-.16,.16),r.uniform(-.1,.1))))@Matrix.Rotation(r.uniform(0,6.28),4,'Z')@T(rx=r.uniform(-.5,.5),s=r.uniform(.7,1.2)),M[['leafA','leafB','leafD'][r.randrange(3)]]))
    return join(p,'bamboo')
def banana(seed=0):
    r=random.Random(seed); p=[(lathe(rnd_prof([(.16,-.05),(.14,.3),(.11,.9),(.08,1.3),(0,1.36)],3),14,wob=.06),None,M['leafD'])]
    for i in range(8): a=i*2.4; lf=leaf(r.uniform(1.0,1.35),r.uniform(.22,.28),r.uniform(1.2,1.9),.18,6,12,wave=.10,th=.02); p.append((lf,Matrix.Rotation(a,4,'Z')@T(0,.05,1.22+.02*i,rx=r.uniform(.75,1.15)),M['leafA' if i%3 else 'leafB']))
    return join(p,'banana')
def well():
    r=random.Random(2); p=[]
    for j in range(4):
        for i in range(12): a=(i+.5*(j%2))*2*pi/12; p.append((ball(1,2,.2,2,i+j*12),T(math.cos(a)*.56,math.sin(a)*.56,.09+j*.16,rz=a,sx=.10,sy=.165,sz=.095),M['stone' if (i+j)%3 else 'stone2']))
    p.append((lathe([(.50,.0),(.50,.52),(0,.52)],24),None,M['water'])); p.append((tube([(.6*math.cos(a*pi/10),.6*math.sin(a*pi/10),.70) for a in range(21)],.07,8,k=1),None,M['stone']))
    for s in(-1,1): p.append((tube([(s*.58,0,.1),(s*.58,0,.9),(s*.56,0,1.55)],.05,8,k=2),None,M['wood']))
    p.append((tube([(-.62,0,1.32),(.62,0,1.32)],.045,8,k=2),None,M['wood2'])); p.append((tube([(.08,0,1.32),(.08,0,.95)],.010,5,k=1),None,M['cream'])); p.append((lathe(rnd_prof([(.09,0),(.12,.18),(.10,.18),(0,.05)],3),14),T(.08,0,.76),M['wood2']))
    for s in(-1,1):
        for i in range(8): p.append((box(.19,.52,.05,.02),T(-.66+i*.19,s*.22,1.66,rx=-s*.62),M['tile']))
    p.append((tube([(-.78,0,1.86),(0,0,1.86),(.78,0,1.86)],.06,8,k=2),None,M['ridge'])); return join(p,'well')
def lilypad(): 
    V=[(0,0,.01)]; n=22
    for i in range(n+1): a=.25+i/n*(2*pi-.5); V.append((math.cos(a)*.22,math.sin(a)*.22,.018+.008*math.sin(i*2)))
    return join([(mesh(V,[(0,i+1,i+2) for i in range(n)]),None,M['lily'])],'lily')
def lotus():
    p=[]
    for ring,(n,l,w,t) in enumerate(((7,.15,.05,.35),(6,.14,.045,.8),(4,.12,.04,1.15))):
        lf=leaf(l,w,-.7,.35,4,6,th=.012)
        for i in range(n): p.append((lf,Matrix.Rotation(i*2*pi/n+ring*.5,4,'Z')@T(0,.012,.03,rx=t),M['pink' if ring<2 else 'pink2']))
    p.append((ball(.03,2),T(0,0,.07),M['yellow'])); return join(p,'lotus')

def scarecrow():
    p=[(tube([(0,0,-.1),(.01,0,.9),(0,0,1.45)],.035,8,k=2),None,M['wood']),(tube([(-.62,0,1.06),(0,0,1.10),(.62,0,1.04)],.03,8,k=2),None,M['wood'])]
    p.append((lathe(rnd_prof([(.23,.52),(.20,.60),(.19,.85),(.17,1.06),(.07,1.16),(0,1.17)],3),18,wob=.12,seed=3),None,M['plum'])); p.append((tube([(-.50,0,1.04),(-.2,0,1.08),(0,0,1.09),(.2,0,1.08),(.50,0,1.03)],[.085,.08,.08,.08,.085],10),None,M['plum']))
    for s in(-1,1):
        for i in range(5): p.append((tube([(s*.52,0,1.04),(s*(.60+.01*i),(i-2)*.03,1.02-(abs(i-2))*.02),(s*(.68),(i-2)*.05,.97)],[.014,.012,.004],5,k=2),None,M['straw']))
    p.append((ball(1,3,.05,2),T(0,0,1.33,sx=.17,sy=.165,sz=.17),M['straw'])); 
    for s in(-1,1): p.append((ball(.02,2),T(s*.06,-.155,1.35),M['black']))
    p.append((tube([(-.06,-.158,1.27),(0,-.168,1.25),(.06,-.158,1.27)],.008,5,k=3),None,M['ridge'])); p.append((nonla(.36,.22),T(0,.01,1.42,rx=-.10),None)); p.append((tube([(.15*math.cos(a*pi/7),.15*math.sin(a*pi/7),1.17) for a in range(15)],.03,7,k=1),None,M['yellow']))
    return join(p,'scarecrow')
