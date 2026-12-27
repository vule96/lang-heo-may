"""Close-up dough people. Head radius 1, face toward -Y, head centre at the origin."""
from b_props import *
def headmesh(seg=5):
    m=ball(1.,seg); 
    for v in m.vertices:
        x,y,z=v.co; k=1-(.24*max(0,-z)**1.6); f=1-(.10*max(0,-z)); v.co=(x*.97*k,(y*.93*f if y<0 else y*.95),z*1.0-(.04*max(0,-z)))
    m.update(); return m
def onface(ax,z,push=1.):
    """Point on the face surface at angle ax from the front and height z."""
    k=1-(.24*max(0,-z)**1.6); f=1-(.10*max(0,-z)); r=math.sqrt(max(0,1-z*z)); return Vector((math.sin(ax)*r*.97*k*push,-math.cos(ax)*r*.93*f*push,z))
def arc(pts,r,m,flat=1.,k=6): return (tube([tuple(q) for q in pts],r,8,flat=flat,k=k),None,m)
def cute_eyes(p,ax=.36,z=-.04,closed=False,lash=True):
    for s in(-1,1):
        if closed: p.append(arc([onface(s*(ax-.17),z-.03,1.01),onface(s*ax,z+.075,1.015),onface(s*(ax+.17),z-.03,1.01)],[.012,.030,.012],M['hair2'])); continue
        c=onface(s*ax,z,.985); p.append((ball(1,4),T(*c,rz=s*ax,sx=.105,sy=.055,sz=.150),M['black'])); c=onface(s*ax,z-.045,1.012); p.append((ball(1,4),T(*c,rz=s*ax,sx=.070,sy=.048,sz=.080),M['iris'])); c=onface(s*ax,z+.005,1.036); p.append((ball(1,3),T(*c,rz=s*ax,sx=.045,sy=.04,sz=.060),M['black']))
        for dx,dz,q in((-.038,.055,.036),(.036,-.060,.017)): c=onface(s*ax+dx,z+dz,1.055); p.append((ball(q,3),T(*c),M['shine']))
        if lash: p.append(arc([onface(s*(ax-.13),z+.075,1.01),onface(s*(ax-.02),z+.170,1.025),onface(s*(ax+.10),z+.135,1.02),onface(s*(ax+.185),z+.045,1.01)],[.012,.030,.032,.008],M['hair2']))
def brows(p,ax=.37,z=.27,m='hair2',r=.024,tilt=.02):
    for s in(-1,1): p.append(arc([onface(s*(ax-.15),z-.01+tilt*0,1.0),onface(s*ax,z+.05,1.008),onface(s*(ax+.17),z-.01,1.0)],[.010,r,.008],M[m]))
def cheeks(p,ax=.66,z=-.27,q=.13):
    for s in(-1,1): c=onface(s*ax,z,.978); p.append((ball(1,3),T(*c,rz=s*ax,rx=-.25,sx=q*1.15,sy=.035,sz=q*.78),M['blush']))
def base():
    mat('hair2','#3a2a3c',rough=.38,bump=.35,scale=3,var=0); mat('iris','#8a4f33',rough=.15,bump=0,sss=0,var=0,coat=.8); mat('shine','#ffffff',rough=.2,bump=0,sss=0,var=0,emit=.7); mat('lip','#e07468',rough=.35,bump=0,var=0); mat('gray','#c9c6d2',rough=.45,bump=.35,scale=3,var=0); mat('jade','#5fb08a',rough=.15,var=0,coat=.6); mat('apron','#9b6a4e',bump=.5,scale=5,var=0); mat('check','#4a3b55',var=0); mat('cup','#8cc4b6',rough=.15,var=0,coat=.8,bump=.05); mat('teaw','#b9772f',rough=.05,var=0,sss=0,bump=0,coat=1.); mat('skin2','#fbcfa9',sss=.35,bump=.10,scale=4,var=0,rough=.55); mat('mouth','#a83f3f',rough=.4,var=0,bump=0); mat('hatin','#ecd08c',bump=.8,scale=8,var=0,rough=.7)
def tflower(s=1.):
    p=[]
    for i in range(6): a=i*pi/3+.2; p.append((ball(1,3),T(math.sin(a)*.19,0,math.cos(a)*.19,ry=a,sx=.105,sy=.05,sz=.145),M['white']))
    p.append((ball(.085,3),T(0,-.05,0),M['yellow'])); p+= [(ball(.017,1),T(.055*math.cos(q),-.125,.055*math.sin(q)),M['orange']) for q in np.linspace(0,6.28,8)[:-1]]
    p.append((leaf(.42,.12,.5,.2,5,8,th=.025),Matrix.Translation((-.08,.03,-.10))@Matrix.Rotation(1.9,4,'Z')@T(rx=-.5),M['tea2'])); return join(p,'tfl')
def hand(p,mx,skin='skin2'):
    p.append((ball(1,3),mx@T(0,0,0,sx=.24,sy=.20,sz=.26),M[skin]))
    for i in range(4): p.append((tube([(.02,-.12,.17-i*.115),(.16,-.23,.17-i*.115),(.30,-.22,.165-i*.112)],[.066,.064,.054],8,k=3),mx,M[skin]))
    p.append((tube([(0,-.10,.20),(.10,-.20,.30),(.20,-.24,.31)],[.07,.065,.05],8,k=3),mx,M[skin]))
def suong3():
    base(); p=[(headmesh(),None,M['skin2'])]; cute_eyes(p); brows(p); cheeks(p); p.append((ball(1,3),T(*onface(0,-.20,.995),sx=.045,sy=.05,sz=.038),M['skin2']))
    p.append(arc([onface(-.17,-.385,1.0),onface(-.08,-.425,1.004),onface(0,-.435,1.006),onface(.08,-.425,1.004),onface(.17,-.385,1.0)],[.008,.017,.019,.017,.008],M['mouth'])); p.append((ball(1,3),T(*onface(0,-.475,.985),sx=.07,sy=.03,sz=.022),M['lip']))
    # hair mass, then rolled strands from the parting
    p.append((ball(1.06,5,.02,2),T(0,.27,.13,sy=.93,sz=1.0),M['hair2'])); p.append((ball(1,4),T(0,.40,-.55,sx=.88,sy=.62,sz=.80),M['hair2']))
    top=Vector((-.06,-.40,1.03))
    for s in(-1,1):
        for i in range(9):
            t=i/8; a0=.30+.95*t; q=[top+Vector((s*.01,.10*i-.02,.03*math.sin(t*3))),Vector((s*(.26+.24*t),-.80+.50*t,.80-.02*t)),Vector((s*(.60+.30*t),-.80+.62*t,.42)),Vector((s*(.90+.07*t),-.56+.60*t,-.05)),Vector((s*(.96-.02*t),-.42+.55*t,-.52)),Vector((s*(.88-.06*t),-.34+.55*t,-.86-.10*(1-t)))]; p.append((tube([tuple(v) for v in q],[.03,.115,.135,.125,.10,.02],9,flat=.75),None,M['hair2']))
        p.append((tube([tuple(top),(s*.20,-.93,.70),(s*.40,-.97,.44),(s*.55,-.90,.24)],[.02,.075,.06,.008],8,flat=.6),None,M['hair2']))
    pts=spl3([(.93,-.10,-.72),(1.08,-.42,-1.10),(1.12,-.80,-1.60),(1.06,-1.00,-2.15),(.98,-1.08,-2.65)],4); n=len(pts)
    for i,c in enumerate(pts[:-1:2]):
        w=.25-.010*i
        for s in(-1,1): p.append((ball(1,3),T(c.x+s*w*.52,c.y-.05,c.z,ry=s*.62,sx=w*.62,sy=w*.72,sz=w*.98),M['hair2']))
    e=pts[-1]; p.append((lathe([(.13,-.05),(.15,0),(.13,.05)],14),T(*e),M['red'])); p.append((lathe(rnd_prof([(.10,0),(.15,-.16),(.10,-.36),(0,-.44)],3),12,wob=.2),T(e.x,e.y,e.z-.02),M['hair2']))
    p.append((tflower(),T(-.80,-.72,.62,rz=-.85,rx=.12,s=1.15),None))
    # hat on her back, inside showing its rings
    hat=[(lathe(rnd_prof([(2.05,0),(2.0,.03),(1.1,.62),(.12,1.18),(0,1.2)],5),56,caps=False),None,M['hatin'])]
    for k in range(1,14): q=k/14; r=2.03*(1-q); hat.append((tube([(r*math.cos(a*pi/18),r*math.sin(a*pi/18),1.2*q-.030) for a in range(37)],.026,5,k=1),None,M['straw2']))
    for k in range(22): a=k*2*pi/22; hat.append((tube([(1.99*math.cos(a),1.99*math.sin(a),-.01),(1.05*math.cos(a),1.05*math.sin(a),.57),(.2*math.cos(a),.2*math.sin(a),1.07)],.016,4,k=2),None,M['straw2']))
    hat.append((tube([(2.04*math.cos(a*pi/20),2.04*math.sin(a*pi/20),0) for a in range(41)],.05,7,k=1),None,M['straw2'])); p.append((join(hat,'hat'),T(.10,.85,-.05,rx=-pi/2+.16,ry=.0),None))
    # neck, body, sleeves
    p.append((tube([(0,.10,-.72),(0,.10,-1.10),(0,.08,-1.40)],[.36,.34,.42],18,k=3),None,M['skin2'])); p.append((lathe(rnd_prof([(1.42,-4.4),(1.36,-3.6),(1.30,-2.7),(1.18,-2.10),(.86,-1.66),(.50,-1.42),(.42,-1.36),(0,-1.34)],5),44,wob=.02),T(0,.12,0,sy=.74),M['sage']))
    for s in(-1,1): p.append((tube([(s*.40,-.10,-1.22),(s*.30,-.40,-1.42),(s*.05,-.56,-1.60)],[.13,.15,.09],10,flat=.55),None,M['sage'])); p.append((tube([(s*.62,.35,-1.52),(s*.66,-.36,-1.70),(s*.62,-.86,-2.4),(s*.60,-.98,-3.6)],.15,10,flat=.45),None,M['apron'])); p.append((tube([(s*1.62,.66,-.62),(s*1.02,-.12,-1.02),(s*.42,-.60,-1.50),(0,-.72,-1.66)],[.045,.055,.055,.05],8),None,M['red']))
    p.append((ball(1,3),T(0,-.76,-1.67,sx=.12,sy=.09,sz=.10),M['red'])); [p.append((tube([(0,-.76,-1.70),(s*.12,-.84,-1.92),(s*(.20 if s>0 else .28),-.88,-2.16)],[.05,.075,.02],8,flat=.5),None,M['red'])) for s in(-1,1)]
    for z in(-2.02,-2.42): p.append((ball(1,3),T(0,-.93-.05*(-z-2),z,sx=.07,sy=.04,sz=.07),M['gold']))
    for s in(-1,1):
        p.append((tube([(s*1.02,.10,-1.78),(s*1.62,-.10,-2.45),(s*1.52,-.75,-3.05),(s*.80,-1.45,-2.96)],[.34,.40,.38,.27],16),None,M['sage'])); p.append((tube([(s*.86,-1.42,-2.97),(s*.76,-1.50,-2.95)],[.29,.29],14,k=2),None,M['sage'])); hand(p,Matrix.Translation((s*.54,-1.60,-2.86))@Matrix.Diagonal((-s,1,1,1)))
    p.append((lathe(rnd_prof([(.0,-.36),(.22,-.36),(.24,-.30),(.42,-.05),(.50,.30),(.46,.30),(.38,-.02),(0,-.10)],4),30),T(0,-1.72,-2.80,s=1.05),M['cup'])); p.append((lathe([(0,.16),(.44,.16),(.44,.17),(0,.171)],26),T(0,-1.72,-2.80,s=1.05),M['teaw']))
    return join(p,'suong')
def elder3():
    base(); p=[(headmesh(),None,M['skin2'])]; cute_eyes(p,.37,-.02,True); brows(p,.38,.24,'gray',.034); cheeks(p,.64,-.25,.15); p.append((ball(1,3),T(*onface(0,-.18,1.0),sx=.07,sy=.07,sz=.055),M['skin2']))
    c=onface(0,-.46,.955); p.append((ball(1,4),T(c.x,c.y,c.z,sx=.19,sy=.07,sz=.085),M['mouth'])); p.append((ball(1,3),T(c.x,c.y-.045,c.z+.05,sx=.13,sy=.04,sz=.026),M['white']))
    for s in(-1,1): p.append(arc([onface(s*.24,-.30,1.0),onface(s*.33,-.42,1.0),onface(s*.32,-.54,.995)],[.006,.012,.006],M['ridge'])); [p.append(arc([onface(s*.60,-.02+q,1.0),onface(s*.72,-.03+q*2.4,1.0)],[.010,.006],M['ridge'],k=3)) for q in(-.03,.03)]
    p.append((ball(1.06,5,.02,2),T(0,.27,.13,sy=.93),M['gray']))
    for s in(-1,1):
        for i in range(8): t=i/7; q=[Vector((s*.01,-.50+.14*i,1.04)),Vector((s*(.34+.24*t),-.74+.52*t,.82)),Vector((s*(.72+.22*t),-.62+.60*t,.40)),Vector((s*(.96+.04*t),-.30+.52*t,-.06)),Vector((s*.92,-.02+.42*t,-.42))]; p.append((tube([tuple(v) for v in q],[.03,.115,.125,.11,.03],9,flat=.7),None,M['gray']))
        p.append((ball(1,3),T(s*1.0,-.16,-.14,sx=.08,sy=.13,sz=.18),M['skin2'])); p.append((ball(.075,3),T(s*1.05,-.20,-.36),M['jade']))
    p.append((ball(.42,4,.05,3),T(0,.16,1.36,sz=.92),M['gray'])); p.append((tube([(.36*math.cos(a*pi/10),.16+.36*math.sin(a*pi/10),1.10) for a in range(21)],.085,8,k=1),None,M['hair2']))
    p.append((tube([(0,.10,-.72),(0,.10,-1.3)],[.40,.42],18,k=3),None,M['skin2'])); p.append((lathe(rnd_prof([(1.6,-4.6),(1.62,-3.4),(1.52,-2.5),(1.34,-1.95),(.95,-1.52),(.52,-1.32),(0,-1.30)],5),44,wob=.02),T(0,.14,0,sy=.78),M['plum'])); p.append((tube([(0,-.80,-1.62),(0,-1.08,-2.3),(0,-1.13,-3.6)],.035,6,k=4),None,M['gold']))
    for z in(-2.05,-2.55): p.append((ball(1,3),T(0,-1.10-.05*(-z-2),z,sx=.08,sy=.05,sz=.08),M['gold']))
    ring=[(.66*math.cos(a*pi/12),.08+.60*math.sin(a*pi/12),-1.18+.08*math.sin(a*pi/12)) for a in range(25)]; p.append((tube(ring,.21,12,k=1),None,M['scarfW']))
    for a in range(24):
        for q in(0,1): c=Vector(ring[a]); n=Vector((math.cos(a*pi/12),math.sin(a*pi/12),0)); w=c+n*.19*math.cos(.2+q*.9)+Vector((0,0,.19*math.sin(.2+q*.9))); (p.append((ball(1,2),T(*w,rz=a*pi/12,sx=.035,sy=.055,sz=.055),M['check'])) if (a+q)%2 else None)
    p.append((tube([(.30,-.52,-1.28),(.42,-.88,-1.70),(.38,-1.10,-2.35)],[.16,.22,.15],10,flat=.5),None,M['scarfW'])); [p.append((ball(1,2),T(.34+.10*(k%2),-.86-.10*k,-1.55-.17*k,sx=.05,sy=.05,sz=.05),M['check'])) for k in range(5)]
    # one arm waving, one resting on the counter
    p.append((tube([(1.15,.05,-1.85),(1.95,-.20,-2.05),(2.12,-.45,-1.15)],[.36,.36,.26],14),None,M['plum'])); p.append((ball(1,3),T(2.14,-.52,-.72,sx=.22,sy=.13,sz=.25),M['skin2'])); [p.append((tube([(2.02+i*.085,-.52,-.62),(1.98+i*.11,-.54,-.30-(.06 if i in(0,3) else 0))],[.06,.05],7,k=2),None,M['skin2'])) for i in range(4)]; p.append((tube([(1.98,-.56,-.78),(1.80,-.62,-.62)],[.065,.05],7,k=2),None,M['skin2']))
    p.append((tube([(-1.15,.05,-1.85),(-1.78,-.45,-2.65),(-1.05,-1.35,-2.95)],[.36,.37,.27],14),None,M['plum'])); hand(p,Matrix.Translation((-.86,-1.46,-2.95))@Matrix.Diagonal((1,1,1,1))); return join(p,'elder')
