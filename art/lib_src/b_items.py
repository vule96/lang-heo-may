"""Goods and tools as dough models, each about 1 unit tall, standing at z=0, front = -Y."""
from b_props import *
def more():
    mat('metal','#a9bccb',rough=.28,metal=.55,var=0,bump=.15,sss=0); mat('ore','#8f93a3',bump=.9,scale=4,var=.05); mat('milkcap','#4f8fc0',var=0); mat('sprout','#8dc653',var=.05); mat('mush','#8a5638',bump=.5,var=.04); mat('carp','#f08a3c',rough=.35,var=0,coat=.3); mat('carp2','#d9602f',rough=.35,var=0); mat('tealeaf','#5fa84f',var=.06); mat('china','#5b93bd',rough=.2,var=0,coat=.6,bump=.1); mat('compost','#6b4630',bump=1.,scale=16,var=.05); mat('paper2','#fff3d6',var=0,bump=.1); mat('bambooL','#e3c06a',var=.05); return M
def handle(L_=1.15,r=.045,m='wood2'): return (lathe(rnd_prof([(r*.9,0),(r*1.05,.05),(r*.85,L_*.4),(r,L_*.9),(r*1.05,L_)],3),12,wob=.06),m)
def tool(kind):
    h,m=handle(); p=[(h,None,M[m])]
    if kind=='cuoc': p.append((box(.44,.05,.34,.02),T(0,-.10,.93,rx=-1.15),M['metal'])); p.append((tube([(0,.03,1.0),(0,-.12,1.05)],.06,10,k=2),None,M['metal']))
    if kind=='riu':
        bm=bmesh.new(); pts=[(-.06,.70),(-.10,1.12),(-.42,1.22),(-.52,.95),(-.42,.62)]; V=[(x,y,z) for y in(-.045,.045) for x,z in pts]; n=len(pts); bm.free(); me=mesh([(x,y*(1 if i%n<2 else .25),z) for i,(x,y,z) in enumerate(V)],[tuple(range(n)),tuple(range(2*n-1,n-1,-1))]+[(i,i+n,(i+1)%n+n,(i+1)%n) for i in range(n)],'axe',False); p.append((me,T(.06,0,0),M['metal'])); p.append((box(.17,.13,.42,.03),T(0,0,.70),M['metal']))
    if kind=='bua': p.append((box(.62,.26,.28,.05),T(0,0,.92),M['metal'])); 
    if kind=='liem': 
        p=[(handle(.45)[0],None,M['wood2'])]; a=[(0,0,.42),(.02,0,.62),(-.10,0,.98),(-.42,0,1.18),(-.78,0,1.02),(-.92,0,.74)]; p.append((tube(a,[.05,.07,.085,.08,.06,.012],10,flat=.28),None,M['metal']))
    if kind=='can':
        p=[(tube([(.42,0,0),(.05,0,.62),(-.42,0,1.28)],[.045,.034,.014],9),None,M['bambooL'])]; 
        for t in(.15,.35,.55,.75): q=Vector((.42,0,0)).lerp(Vector((-.42,0,1.28)),t); p.append((ball(1,2),T(q.x+.01,0,q.z,s=.045*(1-t*.5)),M['straw2']))
        p.append((tube([(-.42,0,1.28),(-.52,0,1.0),(-.50,0,.62)],.008,5,k=4),None,M['cream'])); p.append((ball(1,3),T(-.50,0,.60,sx=.06,sy=.06,sz=.085),M['red'])); p.append((ball(1,3),T(-.50,0,.565,sx=.055,sy=.055,sz=.05),M['white']))
    return join(p,'tool')
def item(k):
    if k in('cuoc','liem','riu','bua','can'): return tool(k)
    if k=='tuoi': return join([(can(),T(.10,0,0,rz=0,s=3.1),None)],'i')
    if k=='cucai':
        p=[(lathe(rnd_prof([(0,0),(.05,.05),(.16,.28),(.23,.52),(.20,.66),(.10,.72),(0,.73)],4),20,wob=.05),None,M['rad'])]; 
        for i in range(7): a=i*2.4; p.append((leaf(.5,.10,.7,.25,4,8,wave=.2,th=.02),Matrix.Rotation(a,4,'Z')@T(0,.03,.70,rx=1.05),M['leafA' if i%3 else 'leafB']))
        return join(p,'i')
    if k=='khoai': return join([(ball(1,3,.22,1.3,3),T(0,0,.36,sx=.50,sy=.36,sz=.36),M['ten'])]+[(ball(1,2),T(math.cos(a)*.40,-.31,.36+math.sin(a*2)*.16,sx=.035,sy=.02,sz=.02),M['wood']) for a in(.6,1.2,2.0,2.6)]+[(ball(1,3,.22,1.3,7),T(.42,.20,.22,sx=.28,sy=.22,sz=.22),M['ten'])],'i')
    if k=='bapcai': return join([(cabbage(1),T(s=2.0),None)],'i')
    if k=='dualeo': return join([(cucumber(),T(-.10,0,.40,ry=1.05,s=3.6),None),(cucumber(),T(.20,-.18,.22,ry=1.35,rz=.3,s=3.2),None)],'i')
    if k=='dau': return join([(berry(),T(-.05,0,.52,ry=.10,s=5.0),None),(berry(),T(.42,-.12,.26,ry=.5,s=2.9),None)],'i')
    if k=='trung': return join([(lathe(rnd_prof([(0,0),(.22,.05),(.34,.28),(.28,.62),(.12,.84),(0,.88)],5),26),T(-.10,0,.02),M['cream']),(lathe(rnd_prof([(0,0),(.16,.04),(.25,.2),(.2,.44),(.09,.6),(0,.63)],5),22),T(.36,-.16,.02),M['white'])],'i')
    if k=='sua': return join([(lathe(rnd_prof([(0,0),(.26,.0),(.28,.05),(.28,.55),(.24,.70),(.14,.82),(.13,.95),(0,.95)],4),24),None,M['white']),(lathe(rnd_prof([(.16,.92),(.17,.95),(.17,1.05),(0,1.07)],3),18),None,M['milkcap']),(lathe([(.286,.18),(.29,.2),(.29,.44),(.286,.46)],24),None,M['milkcap'])],'i')
    if k=='mang':
        p=[(lathe(rnd_prof([(.34,0),(.36,.10),(.30,.42),(.16,.80),(0,1.05)],4),22,wob=.05),None,M['ten'])]
        for i in range(9): a=i*2.4; z=.06+i*.085; r=np.interp(z,[0,.1,.42,.8],[.34,.36,.30,.16]); p.append((leaf(.42-.02*i,.17-.008*i,-.5,.9,5,7,th=.02),Matrix.Rotation(a,4,'Z')@T(0,r*.96,z,rx=1.35),M['wood' if i%2 else 'ten']))
        p.append((lathe(rnd_prof([(.10,0),(.07,.14),(0,.28)],3),12),T(0,0,.86),M['sprout'])); return join(p,'i')
    if k=='nam':
        def m_(s,x,y): return [(lathe(rnd_prof([(.13,0),(.11,.2),(.10,.42),(.14,.5)],4),18),T(x,y,0,s=s),M['cream']),(lathe(rnd_prof([(.10,.42),(.36,.42),(.42,.50),(.34,.70),(.16,.82),(0,.85)],5),26,wob=.05),T(x,y,0,s=s),M['mush'])]+[(ball(1,2),T(x+math.cos(a)*.24*s,y+math.sin(a)*.24*s,.755*s,sx=.045*s,sy=.045*s,sz=.018*s),M['cream']) for a in(0,1.1,2.4,3.6,4.8)]
        return join(m_(1.05,-.08,.06)+m_(.62,.38,-.2),'i')
    if k=='cachep':
        p=[(ball(1,3),T(-.06,0,.42,sx=.52,sy=.19,sz=.27),M['carp']),(ball(1,3),T(-.10,-.03,.33,sx=.40,sy=.17,sz=.16),M['cream'])]
        for z,rr in((.62,.55),(.26,-.55)): p.append((leaf(.36,.13,.2,.1,4,6,th=.03),Matrix.Translation((.38,0,.42))@Matrix.Rotation(-pi/2,4,'Z')@T(ry=pi/2,rx=0)@Matrix.Rotation(rr,4,'Z'),M['carp2']))
        p.append((leaf(.34,.10,.6,.1,4,6,th=.03),Matrix.Translation((.10,0,.62))@Matrix.Rotation(pi/2,4,'Z')@T(ry=pi/2,rx=0)@Matrix.Rotation(-.5,4,'Z'),M['carp2'])); p.append((ball(1,3),T(-.40,-.12,.48,s=.055),M['white'])); p.append((ball(1,2),T(-.42,-.165,.485,s=.03),M['black'])); 
        for i in range(12): p.append((ball(1,2),T(-.16+(i%4)*.13+(i//4%2)*.06,-.172+.02*(i//4),.40+(i//4)*.09,sx=.05,sy=.02,sz=.035),M['carp2']))
        return join(p,'i')
    if k=='quang': return join([(ball(1,2,.35,1.2,4),T(0,0,.40,sx=.52,sy=.42,sz=.46),M['ore'])]+[(ball(1,1,.3,2,i),T(x,-y,z,s=s,rx=i),M['copper']) for i,(x,y,z,s) in enumerate(((-.22,.34,.48,.13),(.12,.40,.36,.15),(.30,.24,.62,.12),(-.05,.30,.74,.10),(-.32,.22,.22,.10)))],'i')
    if k=='go':
        p=[]
        for x,z in((-.27,.25),(.27,.25),(0,.68)): p.append((lathe(rnd_prof([(0,0),(.235,.0),(.25,.03),(.25,.72),(.235,.75),(0,.75)],2),20,wob=.05,seed=int(x*9)),T(x,.35,z,rx=pi/2),M['trunk'])); p.append((lathe([(0,0),(.205,0),(.205,.015),(0,.016)],20),T(x,-.395,z,rx=pi/2),M['cream'])); [p.append((tube([(x+q*math.cos(a*pi/7),-.413,z+q*math.sin(a*pi/7)) for a in range(15)],.010,5,k=1),None,M['ten'])) for q in(.14,.07)]
        return join(p,'i')
    if k=='hoache':
        p=[]; 
        for i in range(6): a=i*pi/3; p.append((ball(1,3),T(math.sin(a)*.28,0,.50+math.cos(a)*.28,ry=a,sx=.17,sy=.07,sz=.22),M['white']))
        p.append((ball(1,3),T(0,-.07,.50,sx=.14,sy=.09,sz=.14),M['yellow'])); [p.append((ball(1,2),T(.10*math.cos(q),-.15,.50+.10*math.sin(q),s=.028),M['orange'])) for q in np.linspace(0,6.28,9)[:-1]]; [p.append((leaf(.5,.15,.4,.2,5,8,th=.025),Matrix.Translation((s*.12,.10,.26))@Matrix.Rotation(-s*1.9,4,'Z')@T(rx=-.35),M['tealeaf'])) for s in(-1,1)]; return join(p,'i')
    if k=='tra': return join([(lathe(rnd_prof([(0,0),(.22,0),(.36,.18),(.36,.36),(.22,.56),(.12,.60),(0,.60)],5),26),None,M['china']),(tube([(-.30,0,.22),(-.50,0,.34),(-.60,0,.54)],[.085,.06,.045],10),None,M['china']),(tube([(.32,0,.46),(.58,0,.46),(.56,0,.18),(.33,0,.14)],.045,9),None,M['china']),(lathe(rnd_prof([(.17,.56),(.16,.62),(.06,.67),(.05,.70),(.07,.74),(0,.78)],3),18),None,M['china']),(ball(1,3),T(0,-.31,.28,sx=.17,sy=.06,sz=.13),M['white']),(leaf(.22,.06,.2,.1,4,6,th=.02),Matrix.Translation((-.10,-.375,.25))@Matrix.Rotation(-pi/2,4,'Z')@T(ry=0,rx=.3)@Matrix.Rotation(pi/2,4,'Y'),M['tealeaf'])],'i')
    if k=='phan': return join([(sack('compost',2.15,'ten'),None,None),(leaf(.30,.10,.2,.1,4,7,th=.02),Matrix.Translation((0,-.49,.32))@T(rx=pi/2),M['leafA'])],'i')
    if k=='gui':
        p=[(basket(.40,.78,'straw2'),T(0,0,.0),None)]; [p.append((tube([(s*.30,-.20,.72),(s*.44,-.48,.46),(s*.26,-.30,.12)],.035,8,flat=.6),None,M['red'])) for s in(-1,1)]; return join(p,'i')
    if k.startswith('h_'):
        c=k[2:]; p=[(seedbag({'dau':'red','bapcai':'leafA','cucai':'pink','dualeo':'leafC','khoai':'wood','co':'yellow'}[c]),T(-.08,.10,0,s=3.1),None)]
        x,y=.26,-.34
        if c=='dau': p+=[(berry(),T(x,y,.27,ry=.35,rx=-.1,s=2.8),None),(berry(),T(x-.42,y-.02,.20,ry=-.4,s=2.1),None)]
        if c=='bapcai': p.append((cabbage(1),T(x-.05,y,0,s=1.0),None))
        if c=='cucai': p+=[(item('cucai'),T(x-.22,y,.13,ry=.75,s=.56),None)]
        if c=='dualeo': p+=[(cucumber(),T(x-.05,y,.11,ry=1.5,rz=.2,s=2.7),None),(cucumber(),T(x+.0,y-.18,.10,ry=1.45,rz=-.2,s=2.3),None)]
        if c=='khoai': p+=[(ball(1,3,.22,1.3,3),T(x,y,.17,sx=.24,sy=.17,sz=.17),M['ten']),(ball(1,3,.22,1.3,5),T(x-.38,y-.04,.13,sx=.18,sy=.13,sz=.13),M['ten'])]
        if c=='co': p+=[(leaf(.5,.05,.7,.2,3,8,th=.015),Matrix.Translation((x-.02,y,.02))@Matrix.Rotation(i*2.4,4,'Z')@T(rx=1.1),M['blade' if i%2 else 'blade2']) for i in range(9)]
        return join(p,'i')
    raise KeyError(k)
ORDER=['cuoc','liem','riu','bua','tuoi','can','cucai','khoai','trung','sua','mang','nam','cachep','quang','go','hoache','tra','h_cucai','h_dau','h_bapcai','h_dualeo','h_khoai','h_co','phan','gui','dau','bapcai','dualeo']
if __name__=='__main__':
    reset(); P_(); more(); C,Rw,g=7,4,1.55
    for i,k in enumerate(ORDER): put(item(k),T((i%C-(C-1)/2)*g,0,((Rw-1)/2-i//C)*g-.5,rz=.0,rx=.0))
    c=camera((0,-20,5.2),(0,0,0),50); c.data.type='ORTHO'; c.data.ortho_scale=C*g; 
    # keep verticals of every item equal: tilt objects, not camera
    c.location=(0,-20,0); c.rotation_euler=(pi/2,0,0)
    for o in bpy.context.scene.objects:
        if o.type=='MESH': o.matrix_world=Matrix.Translation(o.matrix_world.translation)@Euler((.42,0,.30)).to_matrix().to_4x4()
    s=sun((0,0,0),3.2,'#fff1d8',12); s.rotation_euler=Vector((.6,1.,-.95)).to_track_quat('-Z','Y').to_euler(); area((-6,-9,8),(0,0,0),6,420); world('#dff0ff','#fff3e0',.85)
    render('/home/claude/work/out/b_items.png',C*200,Rw*200,40,exposure=.15,transparent=True)
