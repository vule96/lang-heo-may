"""Version C scenery: loose washes with pencil on top."""
from aqua import *; from icons import *
@icon('w_nongdan')     # natural proportions, asp 2.2, facing left
def _(): return [F('khaki',"M44 120 L84 118 C87 150 81 176 79 197 L64 197 C64 176 63 158 62 146 C58 160 55 178 53 199 L38 197 C40 172 42 146 44 120 Z"),f('khaki-',"M70 119 L84 118 C87 150 81 176 79 197 L70 197 C74 170 76 144 70 119 Z"),
  F('brown',"M36 195 L54 197 L54 211 L25 211 C25 203 31 199 36 195 Z"),F('brown',"M63 195 L80 195 L83 209 L56 209 C56 201 59 199 63 195 Z")]+place('tuoi',.46,-38,98,-24)+[
  F('navy',"M38 62 C46 68 62 68 74 58 C86 72 88 96 85 123 L44 126 C40 104 33 80 38 62 Z"),f('navy-',"M66 63 L74 58 C86 72 88 96 85 123 L68 124 C74 100 74 80 66 63 Z"),
  F('skin',"M2 104 L12 102 L18 112 L8 118 Z"),F('navy',"M42 64 C30 72 22 86 8 100 L18 112 C32 102 46 94 54 82 Z"),
  F('hair',"M56 26 C70 24 77 36 72 52 C64 52 58 42 56 26 Z"),F('skin',"M37 28 C32 40 36 52 46 55 C58 56 66 46 66 30 Z"),N('pink',ell(45,46,3.6,2.4)),N('dark',ell(41,38.5,1.7,2.6)),l('brown',"M38 49 C40 51 42 51 44 50",1.6),
  F('red',"M39 52 C48 60 60 60 69 49 L76 58 C65 69 46 70 37 62 Z"),F('red',"M66 58 L82 66 L76 80 L62 68 Z"),
  F('khaki',"M34 18 C33 -2 63 -8 73 10 C63 20 45 24 34 18 Z"),F('bamboo',"M12 25 C29 9 63 5 92 17 C82 29 40 36 12 25 Z"),L('brown',"M35 15 C47 20 61 18 73 9",3)]
@icon('w_suong')       # natural proportions, asp 2.2, facing right, basket on her back
def _(): return [F('bamboo',"M2 74 L34 70 L36 118 L8 120 Z"),l('bamboo-',"M4 86 L34 82 M5 98 L35 95 M7 110 L36 107 M14 74 L18 118 M24 72 L28 118",1.6),
  F('hair',"M34 124 L74 124 C76 150 72 178 70 200 L56 200 C57 180 56 160 54 146 C51 160 49 180 48 200 L35 200 C34 176 33 150 34 124 Z"),F('brown',"M34 198 L49 198 L56 209 L34 210 Z"),F('brown',"M56 198 L71 198 L79 209 L56 209 Z"),
  F('sage',"M28 66 C40 58 58 58 68 64 C78 82 78 108 76 128 L30 130 C28 108 22 84 28 66 Z"),f('sage-',"M28 66 C24 84 28 108 30 130 L42 130 C36 106 32 84 36 62 Z"),F('brown',"M42 90 L76 88 L77 130 L40 132 Z"),
  F('skin',"M86 88 L95 84 L98 93 L89 98 Z"),F('sage',"M56 64 C68 70 78 80 92 86 L88 98 C72 94 58 88 50 82 Z"),
  F('hair',"M24 28 C30 14 54 12 62 26 C62 44 52 58 40 62 C34 74 30 90 30 104 L20 102 C18 80 16 48 24 28 Z"),F('skin',"M42 26 C54 20 66 28 65 42 C62 54 52 58 44 54 C38 46 36 36 42 26 Z"),F('hair',"M30 26 C38 12 60 12 66 30 C58 26 50 26 44 32 C40 38 38 44 36 48 C30 42 28 34 30 26 Z"),N('pink',ell(55,46,3.6,2.4)),N('dark',ell(58.5,38,1.7,2.6)),l('brown',"M57 49.5 C59 51 61 50.5 62 49",1.6),
  F('bamboo',"M4 26 C18 2 36 -8 44 -10 C54 -6 72 6 84 24 C66 34 26 36 4 26 Z"),l('bamboo-',"M16 14 C32 20 58 20 72 12 M44 -10 L34 30 M44 -10 L58 30",1.6),F('white',ell(36,28,4)),N('gold',ell(36,28,1.6))]
def blobp(x,y,r,n=9,j=.22,rg=None,sy=1.):
    rg=rg or np.random.default_rng(int(x*7+y*3)); return spline([(x+math.cos(i*6.2832/n)*r*(1+rg.normal(0,j)),y+math.sin(i*6.2832/n)*r*sy*(1+rg.normal(0,j))) for i in range(n)],True)
def foliage(a,x,y,r,cols=('#c3d978','#8fbd66','#5a9a68'),n=26,sy=.8,pen=True,seed=1,res=.92):
    """Leaf masses: masked out first, one light wash, then darker dabs on the shaded side and light gouache on the sunny side."""
    g=np.random.default_rng(seed); bl=[]
    for i in range(9): t=i*.7+g.uniform(-.2,.2); d=r*(.60 if i else 0); bl.append(blobp(x+math.cos(t)*d,y+math.sin(t)*d*sy,r*g.uniform(.40,.52)*(1 if i else 1.25),10,.13,g,sy))
    for q in bl: a.reserve(q,res,2.)
    U_=union(*bl); a.wash(U_,cols[0],.80,edge=.4,var=.7,col2=cols[1],warp=2.5)
    a.wash(blobp(x+r*.16,y+r*sy*.30,r*.78,11,.14,g,sy*.62),cols[1],.55,edge=.15,wet=r*.05,var=.5)
    for i in range(n):
        t=g.uniform(0,6.28); d=r*.90*math.sqrt(g.random()); u,v=x+math.cos(t)*d,y+math.sin(t)*d*sy; k=((v-y)/(r*sy)*.7+(u-x)/r*.4); 
        if k+g.normal(0,.25)<-.05: continue
        a.wash(blobp(u,v,r*g.uniform(.08,.17),7,.30,g,.75),cols[1] if g.random()<.6 else cols[2],.42,edge=.7,var=.5,warp=2.)
    for i in range(int(n*.5)):
        t=g.uniform(2.6,5.2); d=r*g.uniform(.15,.85); u,v=x+math.cos(t)*d,y+math.sin(t)*d*sy; a.body(blobp(u,v,r*g.uniform(.05,.10),6,.32,g,.7),mix(cols[0],'#fffbe0',.45),.62,1.)
    for i in range(int(n*1.1)):
        t=g.uniform(0,6.28); d=r*g.uniform(.88,1.10); u,v=x+math.cos(t)*d,y+math.sin(t)*d*sy; q=tf(P("M0 0 C4 -5 12 -5 16 0 C12 4 4 4 0 0 Z"),max(.35,r/80)*g.uniform(.7,1.2),rot=math.degrees(t)+g.uniform(-50,50),dx=u,dy=v); a.reserve(q,.7,.4); a.wash(q,cols[int(g.integers(3))],.8,edge=.4,warp=.5)
    if pen:
        for i in range(int(n*.5)):
            t=g.uniform(0,6.28); d=r*g.uniform(.3,1.0); u,v=x+math.cos(t)*d,y+math.sin(t)*d*sy; h=r*.08; a.pen([(u-h*1.4,v+h*.3),(u-h*.6,v-h*.7),(u+h*.2,v),(u+h*.9,v-h*.6),(u+h*1.5,v+h*.4)],1.4,.5)
def trunk(a,pts,w,col='#a5806a'):
    q=brush(sample(spline(pts),4)[0][0],w,(0,.1)); a.reserve(q,.8); a.wash(q,col,.9,edge=.6,var=.6,col2='#7f7f86'); a.edge(q,1.8,.7); 
    for d in(-.22,.2): a.pen([(x+d*np.mean(w),y) for x,y in pts],1.3,.45,(.3,.5))
def ridge(a,x0,x1,y,amp,sc,seed,col,d=.5,fade=130,**k):
    n=noise(4,int(x1-x0)+8,sc,seed,5)[1]; pts=[(x0+i*8,y-amp*n[min(len(n)-1,i*8)]) for i in range(int((x1-x0)/8)+1)]; q=poly(pts+[(x1,y+fade),(x0,y+fade)]); a.wash(q,col,d,edge=.55,var=.55,warp=1.5,grad=((0,y-amp*.7,1.15),(0,y+fade*.92,.0)),**k); return pts
def grass(a,x,y,h,n=9,cols=('#a9cb6b','#7fb368','#d2dd86','#5f9f68'),sp=1.,seed=0):
    g=np.random.default_rng(int(x*3+y*5+seed)); 
    for i in range(n): t=g.uniform(-.7,.7); l=h*g.uniform(.55,1.1); x0=x+g.normal(0,h*.18*sp); q=brush(sample(spline([(x0,y),(x0+math.sin(t)*l*.4,y-l*.6),(x0+math.sin(t)*l*1.05,y-l*math.cos(t*.8))]),3)[0][0],max(2.4,h*.09),(0,.9),minw=.12); a.reserve(q,.82,.3); a.wash(q,cols[int(g.integers(len(cols)))],.95,edge=.5,warp=.4); (a.edge(q,1.,.35) if g.random()<.3 else None)
def daisy(a,x,y,r,col='#fffdf6',h=None,ctr='#f0b23c'):
    if h: a.wash(brush(sample(spline([(x+h*.10,y+h),(x+h*.02,y+h*.5),(x,y)]),3)[0][0],max(1.6,r*.22),(0,0)),'#6f9d5b',.9,edge=.3,warp=.4)
    for i in range(6):
        q=tf(ell(0,-r*.62,r*.30,r*.46),1,rot=i*60+12,dx=x,dy=y); a.body(q,col,.95,.4); a.edge(q,1.2,.55)
    a.body(ell(x,y,r*.27),ctr,.95,.3); a.edge(ell(x,y,r*.27),1.1,.6)
def wchouse(a,x=0,y=0,s=1.):
    T_=lambda q:[(x+u*s,y+v*s) for u,v in q]; g=np.random.default_rng(4)
    front=T_([(208,452),(612,456),(612,622),(208,604)]); side=T_([(612,456),(762,450),(762,590),(612,622)]); gab=T_([(606,458),(690,306),(770,452)])
    for q in(front,side,gab): a.reserve(poly(q))
    a.wash(poly(front),'#f9e6c0',.75,edge=.25,var=.6,col2='#f7d9b8'); a.wash(poly(side),'#d9c4c4',.85,edge=.3,var=.5,col2='#c9c2d4'); a.wash(poly(gab),'#d9c4c4',.8,edge=.3,var=.5)
    a.wash(poly(T_([(208,452),(612,456),(612,496),(208,490)])),'#9a8fae',.55,edge=.1,wet=5)       # eaves shade
    a.wash(poly(T_([(208,574),(612,590),(612,622),(208,604)])),'#d99a7c',.8,edge=.4); a.wash(poly(T_([(612,590),(762,564),(762,590),(612,622)])),'#b5776a',.85,edge=.4)
    for q in(front,side): a.edge(poly(q),2,.7)
    a.pen(T_([(690,306),(770,452)]),2,.7)
    # door, windows, posts, couplets
    def quad(u0,u1,v0,v1,col,d=.9,ln=1.8,res=True): 
        f=lambda u,v:(x+(208+404*u)*s,y+(452+4*u+(152+14*u)*v)*s); q=poly([f(u0,v0),f(u1,v0),f(u1,v1),f(u0,v1)]); (a.reserve(q) if res else None); a.wash(q,col,d,edge=.5,var=.5); a.edge(q,ln,.75); return f
    f=quad(.40,.60,.20,1.,'#a8623f'); 
    for i in range(4): u=.41+i*.0475; quad(u,u+.042,.24,.56,'#f3cf7f',.9,1.3); quad(u,u+.042,.62,.95,'#b9704a',.8,1.3,False); a.pen([f(u+.021,.24),f(u+.021,.56)],1.1,.6); a.pen([f(u,.40),f(u+.042,.40)],1.1,.6)
    for u in(.10,.72):
        quad(u,u+.18,.30,.66,'#8fbfc4',.8); quad(u-.045,u,.28,.68,'#5f9a86',.95,1.4); quad(u+.18,u+.225,.28,.68,'#5f9a86',.95,1.4); a.pen([f(u+.09,.30),f(u+.09,.66)],1.4,.7); a.pen([f(u,.48),f(u+.18,.48)],1.4,.7)
        for i in range(6): q=f(u-.03+i*.045,.72); daisy(a,q[0],q[1],7*s,['#f6a3b0','#fff7e6','#f6cf55'][i%3])
    for u in(.355,.61): quad(u,u+.035,.22,.82,'#d9483b',1.,1.3); [a.body(ell(*f(u+.0175,.32+k*.13),3.4*s,4.6*s),'#f6cf55') for k in range(4)]
    for u in(0,.335,.655,.985): quad(u,u+.022,.04,1.,'#9c6a4d',.95,1.5)
    sf=lambda u,v:(x+(612+150*u)*s,y+(456-6*u+(166-26*u)*v)*s); q=poly([sf(.32,.28),sf(.68,.28),sf(.68,.68),sf(.32,.68)]); a.reserve(q); a.wash(q,'#7fa9b8',.9); a.edge(q,1.8,.7); a.pen([sf(.5,.28),sf(.5,.68)],1.4,.7); a.pen([sf(.32,.48),sf(.68,.48)],1.4,.7)
    # roof
    roof=P("M{} {} C{} {} {} {} {} {} L{} {} C{} {} {} {} {} {} L{} {} C{} {} {} {} {} {} Z".format(*[round(v,1) for q in T_([(160,458),(200,478),(280,476),(330,474),(520,478),(570,480),(610,482),(640,470),(696,300),(560,306),(400,310),(262,300)]) for v in q]))
    a.reserve(roof); a.wash(roof,'#e07a55',.95,edge=.5,var=.75,col2='#c9553f',warp=2.); a.wash(roof,'#b04a4a',.32,edge=.3,wet=3,grad=((0,y+300*s,.1),(0,y+480*s,1.)))
    bb=T_([(640,470),(696,300),(708,298),(796,462),(778,464),(698,322),(656,474)]); a.reserve(poly(bb)); a.wash(poly(bb),'#a85547',1.,edge=.5); a.edge(poly(bb),1.8,.7); a.edge(roof,2.2,.8)
    for j in range(9):
        t=j/9.; L_=(160+102*(t),458-158*t); R_=(640+56*t,472-172*t); n=26
        for i in range(n):
            u=(i+.5*(j%2))/n; px,py=L_[0]+(R_[0]-L_[0])*u,L_[1]+(R_[1]-L_[1])*u+12*math.sin(math.pi*u)*(1-t); w=(R_[0]-L_[0])/n
            if g.random()<.62: a.pen([(x+(px-w*.45)*s,y+(py-9)*s),(x+px*s,y+(py-3)*s),(x+(px+w*.45)*s,y+(py-9)*s)],1.3,.5)
            if g.random()<.20: a.wash(ell(x+px*s,y+(py-9)*s,w*.42*s,6*s),['#b8503f','#f0a070','#8f9a5a'][int(g.integers(3))],.45,edge=.3,warp=.8)
    rg=T_([(250,302),(262,288),(400,298),(560,294),(700,286),(716,296),(700,304),(400,312)]); q=spline(rg,True); a.reserve(q); a.wash(q,'#a34a44',1.); a.edge(q,1.8,.8)
    # step + jars
    q=poly(T_([(180,604),(612,622),(780,588),(792,600),(618,642),(176,620)])); a.reserve(q); a.wash(q,'#cfc4bb',.8,var=.6); a.edge(q,1.8,.7)
