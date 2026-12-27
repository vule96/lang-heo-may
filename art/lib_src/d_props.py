"""Version D scenery, drawn the woodblock way: flat colour, strong contour, pattern instead of shading."""
from icons import *; from xilo import *
A=lambda *p:list(p)
def tuft(p,x,y,s=1,col='green'):
    for a,l in((-.55,20),(-.2,30),(.15,34),(.5,24)): p.ln([(x,y),(x+math.sin(a)*l*.5*s,y-l*.62*s),(x+math.sin(a)*l*1.15*s,y-l*s)],4.2*s,(.0,.9),minw=.1)
def blossom(p,x,y,r=9,col='pink'):
    for i in range(5): a=i*72+18; q=ell(x+math.cos(math.radians(a))*r*.72,y+math.sin(math.radians(a))*r*.72,r*.62); p.fill(q,col); p.out(q,1.8)
    p.fill(ell(x,y,r*.42),'yellow'); p.out(ell(x,y,r*.42),1.6)
def areca(p,x,y,h,s=1.,seed=0):
    """Areca palm."""
    r=np.random.default_rng(seed); w=9*s; top=(x+10*s,y-h); L=[(x-w*1.25,y),(x-w*.8,y-h*.5),(top[0]-w*.62,top[1])]; R=[(x+w*1.25,y),(x+w*.8+4,y-h*.5),(top[0]+w*.62,top[1])]
    q=spline(L+R[::-1],True,.35); p.shape(q,'#cbb98a',4*s)
    for i in range(1,int(h/(20*s))): t=i/(h/(20*s)); cx=x+10*s*t; p.ln([(cx-w*(1.1-.4*t),y-h*t),(cx,y-h*t+4*s),(cx+w*(1.1-.4*t),y-h*t)],3*s,(.2,.2))
    q=spline([(top[0]-11*s,top[1]+8),(top[0]-8*s,top[1]-40*s),(top[0]+8*s,top[1]-40*s),(top[0]+11*s,top[1]+8)],True,.4); p.shape(q,'leaf',4*s)
    for i in range(9): a=r.uniform(0,6.28); q=ell(top[0]+math.cos(a)*24*s-6*s+i%3*6*s,top[1]+16*s+abs(math.sin(a))*16*s,6.5*s,8*s); p.shape(q,'orange' if i%3 else 'yellow',2.6*s)
    fr=[(-1,.10),(1,.12),(-1,.55),(1,.6),(-.72,1.05),(.75,1.08),(.05,1.3)]
    for sx,up in fr:
        L_=(118 if up<1 else 96)*s; c=[(top[0],top[1]-36*s),(top[0]+sx*L_*.45,top[1]-36*s-up*62*s),(top[0]+sx*L_,top[1]-36*s-up*46*s+34*s*(1.15-up))]; P_=sample(spline(c),4)[0][0]; n=len(P_); d=np.gradient(np.array(P_),axis=0)
        up_,dn=[],[]
        for i,(a,b) in enumerate(P_):
            t=i/(n-1); ln=np.hypot(*d[i])+1e-6; nx,ny=-d[i][1]/ln,d[i][0]/ln; wd=(math.sin(math.pi*min(1,t*.92+.08))**.7)*25*s*(1 if i%2 else .72); up_.append((a+nx*wd+d[i][0]/ln*8*s,b+ny*wd)); dn.append((a-nx*wd+d[i][0]/ln*8*s,b-ny*wd))
        p.shape(poly(up_+dn[::-1]),'green' if up<.3 or up>1.2 else 'leaf',3*s); p.ln(P_,3.4*s,(0,.8),sm=False)
def banana(p,x,y,s=1.,fx=1):
    def m(q): return [(x+a*s*fx,y+b*s) for a,b in q]
    p.shape(spline(m([(-15,4),(-10,-70),(-7,-140),(9,-140),(13,-70),(19,4)]),True,.35),'lime',4*s); p.ln(m([(-3,0),(0,-70),(1,-130)]),3*s); 
    for mid,wd,c in(([(0,-130),(-60,-190),(-128,-150),(-150,-84)],26,'green'),([(0,-130),(66,-186),(128,-140),(146,-70)],26,'green'),([(0,-132),(-36,-222),(-92,-262),(-128,-250)],25,'leaf'),([(2,-132),(44,-226),(98,-262),(132,-246)],25,'leaf'),([(0,-134),(6,-210),(-6,-276),(-22,-312)],23,'lime')):
        P_=sample(spline(m(mid)),5)[0][0]; n=len(P_); d=np.gradient(np.array(P_),axis=0); U_,D_=[],[]
        for i,(a,b) in enumerate(P_):
            t=i/(n-1); L_=np.hypot(*d[i])+1e-6; nx,ny=-d[i][1]/L_,d[i][0]/L_; w=wd*s*max(0,math.sin(math.pi*min(1,t*.95+.05)))**.62*(1-.10*(i%5==0)); U_.append((a+nx*w,b+ny*w)); D_.append((a-nx*w,b-ny*w))
        p.shape(poly(U_+D_[::-1]),c,3.6*s); p.ln(P_,4*s,(0,.6),sm=False)
        for i in range(3,n-2,3): p.ln([P_[i],((P_[i][0]*.35+U_[min(n-1,i+2)][0]*.65),(P_[i][1]*.35+U_[min(n-1,i+2)][1]*.65))],2*s,(0,.8)); p.ln([P_[i],((P_[i][0]*.35+D_[min(n-1,i+2)][0]*.65),(P_[i][1]*.35+D_[min(n-1,i+2)][1]*.65))],2*s,(0,.8))
def scales(p,shape,x0,y0,x1,y1,sx,sy,shift,cols,w=2.4,seed=0,rows=None):
    """Fish-scale roof tiles inside a sheared box. shift = x move from bottom to top row."""
    r=np.random.default_rng(seed); p.save(); p.clip(shape); n=int((y1-y0)/sy)+2
    for j in range(n):
        y=y0+j*sy-sy; t=1-(y-y0)/(y1-y0); 
        for i in range(-2,int((x1-x0)/sx)+3):
            x=x0+i*sx+(j%2)*sx/2+shift*t; q=P(f"M{x:.1f} {y:.1f} L{x:.1f} {y+sy*.62:.1f} C{x:.1f} {y+sy*1.28:.1f} {x+sx:.1f} {y+sy*1.28:.1f} {x+sx:.1f} {y+sy*.62:.1f} L{x+sx:.1f} {y:.1f} Z"); p.c.drawPath(q,paint(cols[int(r.choice(len(cols),p=[.62,.24,.14]))])); 
        for i in range(-2,int((x1-x0)/sx)+3): x=x0+i*sx+(j%2)*sx/2+shift*t; q=P(f"M{x:.1f} {y+sy*.3:.1f} L{x:.1f} {y+sy*.62:.1f} C{x:.1f} {y+sy*1.28:.1f} {x+sx:.1f} {y+sy*1.28:.1f} {x+sx:.1f} {y+sy*.62:.1f} L{x+sx:.1f} {y+sy*.3:.1f}"); p.k.drawPath(q,paint(INK,w=w))
    p.restore()
def house(p,x,y,W_=640,hw=156,hr=176,dx=176,dy=104,seed=1):
    """Three-bay house in oblique view. (x,y) = front-left ground corner."""
    # plinth
    q=poly([(x-34,y),(x+W_+34,y),(x+W_+34+dx,y-dy),(x-34+dx,y-dy)]); p.shape(q,'#d9c9a0',4); q=poly([(x-34,y),(x+W_+34,y),(x+W_+34,y+30),(x-34,y+30)]); p.shape(q,'#b9a883',4); q=poly([(x+W_+34,y),(x+W_+34+dx,y-dy),(x+W_+34+dx,y-dy+30),(x+W_+34,y+30)]); p.shape(q,'#9d8c6b',4)
    for i in range(1,10): p.ln([(x-34+i*(W_+68)/10,y),(x-34+i*(W_+68)/10,y+30)],2.6,(0,0))
    p.shape(poly([(x+W_/2-86,y+30),(x+W_/2+86,y+30),(x+W_/2+98,y+48),(x+W_/2-98,y+48)]),'#cbb98f',4)
    # side wall
    q=poly([(x+W_,y-6),(x+W_+dx*.86,y-6-dy*.86),(x+W_+dx*.86,y-hw-dy*.86),(x+W_+dx*.43,y-hw-dy*.43-hr*.90),(x+W_,y-hw)]); p.shape(q,'#f3dca6',4); 
    qx,qy=x+W_+dx*.43,y-hw*.62-dy*.43; w=poly([(qx-24,qy+30+14),(qx+24,qy+30-14),(qx+24,qy-34-14),(qx-24,qy-34+14)]); p.shape(w,'green',4); [p.ln([(qx-24+i*12,qy+44-i*7),(qx-24+i*12,qy-20-i*7)],3,(0,0)) for i in range(1,4)]
    # front
    p.shape(rect(x,y-hw,W_,hw-4),'#f6e1ae',4); bay=W_/3
    for b in range(3):
        bx=x+b*bay
        if b==1:
            p.shape(rect(bx+22,y-hw+16,bay-44,hw-22),INK if False else '#5a2f28',4); n=4; pw=(bay-52)/n
            for i in range(n):
                qx=bx+26+i*pw; p.shape(rect(qx+2,y-hw+20,pw-4,hw-30),'orange' if i in(1,2) else '#b9552f',3); p.shape(rect(qx+7,y-hw+27,pw-14,50),'yellow',2.6); [p.ln([(qx+7+k*(pw-14)/4,y-hw+27),(qx+7+k*(pw-14)/4,y-hw+77)],2.2,(0,0)) for k in(1,2,3)]; p.ln([(qx+7,y-hw+52),(qx+pw-7,y-hw+52)],2.2,(0,0)); p.shape(rect(qx+7,y-hw+86,pw-14,36),'red',2.6); c=(qx+pw/2,y-hw+104); p.out(ell(c[0],c[1],8,10),2.2)
        else:
            wx,wy=bx+bay/2,y-hw*.60; p.shape(rect(wx-62,wy-34,124,72),'#5a2f28',3.4); p.shape(rect(wx-28,wy-29,56,62),'#8fb5a5',2.6); [p.ln([(wx-28+k*14,wy-29),(wx-28+k*14,wy+33)],2.6,(0,0)) for k in(1,2,3)]
            for s in(-1,1):
                q=rect(wx+s*45-14,wy-29,28,62); p.shape(q,'green',2.8); [p.ln([(wx+s*45-10,wy-22+k*10),(wx+s*45+10,wy-22+k*10)],2.2,(0,0)) for k in range(6)]
            p.shape(rect(bx+14,y-40,bay-28,32),'#cf7f55',3); [p.ln([(bx+14+k*30,y-40),(bx+14+k*30,y-8)],2,(0,0)) for k in range(1,6)]; p.ln([(bx+14,y-24),(bx+bay-14,y-24)],2,(0,0))
    for i in range(4):
        cx=x+i*bay; p.shape(rect(cx-10,y-hw,20,hw),'brown',3.4); p.shape(rect(cx-16,y-14,32,16),'stone',3.2)
        if i in(1,2): 
            q=rect(cx-9,y-hw+18,18,96); p.shape(q,'red',2.6); [p.fill(rect(cx-3.5,y-hw+28+k*20,7,10),'yellow') for k in range(4)]
    # roof
    ex,ey=x-52,y-hw+16; fx=x+W_+52; rl=(x+4+dx*.43,y-hw-hr-dy*.43); rr=(x+W_-4+dx*.43,y-hw-hr-dy*.43)
    q=P(f"M{ex-14} {ey-20} C{ex+16} {ey+2} {ex+70} {ey+6} {ex+130} {ey+4} L{fx-120} {ey+4} C{fx-60} {ey+6} {fx-20} {ey+2} {fx+14} {ey-20} C{fx-6} {ey-60} {rr[0]+20} {rr[1]+60} {rr[0]} {rr[1]} L{rl[0]} {rl[1]} C{rl[0]-30} {rl[1]+66} {ex+30} {ey-60} {ex-14} {ey-20} Z")
    sd=P(f"M{fx+14} {ey-20} C{fx-6} {ey-60} {rr[0]+20} {rr[1]+60} {rr[0]} {rr[1]} C{rr[0]+34} {rr[1]+46} {fx+dx*.62} {ey-dy-50} {fx+dx*.86} {ey-dy-34} L{fx+dx*.80} {ey-dy-10} C{fx+dx*.55} {ey-dy-26} {rr[0]+34} {rr[1]+84} {rr[0]+8} {rr[1]+44} L{fx-8} {ey-6} Z"); p.shape(sd,'#9c3526',4)
    p.fill(q,'red'); scales(p,q,ex-20,rl[1],fx+20,ey+6,34,23,dx*.43,[rc('red'),'#d4583a','#a8332a'],2.6,seed); p.out(q,5)
    p.shape(P(f"M{ex-14} {ey-20} C{ex+16} {ey+2} {ex+70} {ey+6} {ex+130} {ey+4} L{fx-120} {ey+4} C{fx-60} {ey+6} {fx-20} {ey+2} {fx+14} {ey-20} L{fx+10} {ey-6} C{fx-20} {ey+16} {fx-60} {ey+20} {fx-120} {ey+18} L{ex+130} {ey+18} C{ex+70} {ey+20} {ex+16} {ey+16} {ex-12} {ey-6} Z"),'yellow',3.4)
    # ridge with curled ends
    p.shape(P(f"M{rl[0]-34} {rl[1]-40} C{rl[0]-30} {rl[1]-14} {rl[0]-8} {rl[1]-10} {rl[0]+20} {rl[1]-10} L{rr[0]-20} {rr[1]-10} C{rr[0]+8} {rr[1]-10} {rr[0]+30} {rr[1]-14} {rr[0]+34} {rr[1]-40} C{rr[0]+48} {rr[1]-22} {rr[0]+36} {rr[1]+12} {rr[0]+8} {rr[1]+12} L{rl[0]-8} {rl[1]+12} C{rl[0]-36} {rl[1]+12} {rl[0]-48} {rl[1]-22} {rl[0]-34} {rl[1]-40} Z"),'#8f2f25',4); p.ln([(rl[0]+6,rl[1]+1),(rr[0]-6,rr[1]+1)],3,(.02,.02))
    mx=(rl[0]+rr[0])/2; p.shape(ell(mx,rl[1]-20,19),'yellow',3.6); p.shape(ell(mx,rl[1]-20,9),'red',2.6)
    for s in(-1,1): p.shape(P(f"M{mx+s*24} {rl[1]-10} C{mx+s*40} {rl[1]-34} {mx+s*70} {rl[1]-34} {mx+s*84} {rl[1]-12} C{mx+s*66} {rl[1]-18} {mx+s*50} {rl[1]-14} {mx+s*40} {rl[1]-10} Z"),'yellow',3)
def haystack(p,x,y,s=1.):
    q=P(f"M{x-92*s} {y} C{x-104*s} {y-70*s} {x-56*s} {y-150*s} {x-8*s} {y-196*s} L{x+8*s} {y-196*s} C{x+56*s} {y-150*s} {x+104*s} {y-70*s} {x+92*s} {y} C{x+40*s} {y+12*s} {x-40*s} {y+12*s} {x-92*s} {y} Z"); p.shape(rect(x-5*s,y-226*s,10*s,40*s),'wood',3.4*s); p.shape(q,'yellow',4.4*s); r=np.random.default_rng(5)
    p.save(); p.clip(q)
    for j in range(6):
        yy=y-172*s+j*34*s; w=(26+j*16)*s
        for i in range(-int(w/(12*s)),int(w/(12*s))+1): a=i*12*s; p.ln([(x+a,yy),(x+a*1.13,yy+16*s),(x+a*1.24+r.uniform(-3,3),yy+30*s)],2.8*s,(.1,.8))
    p.restore(); q2=P(f"M{x-26*s} {y-176*s} C{x-20*s} {y-206*s} {x+20*s} {y-206*s} {x+26*s} {y-176*s} C{x+10*s} {y-168*s} {x-10*s} {y-168*s} {x-26*s} {y-176*s} Z"); p.shape(q2,'#c98b3a',3.4*s)
def waves(p,shape,x0,y0,x1,y1,s=44,col='#5f97a3',w=2.6):
    """Rows of ripple arcs."""
    p.save(); p.clip(shape); n=int((y1-y0)/(s*.42))+2
    for j in range(n):
        for i in range(-1,int((x1-x0)/s)+2):
            cx=x0+i*s+(j%2)*s/2; cy=y0+j*s*.42
            for k,rr in enumerate((.50,.33,.16)): p.c.drawPath(P(f"M{cx-s*rr:.1f} {cy:.1f} C{cx-s*rr:.1f} {cy-s*rr*1.0:.1f} {cx+s*rr:.1f} {cy-s*rr*1.0:.1f} {cx+s*rr:.1f} {cy:.1f}"),paint(col if k else '#cfe0cf',w=w))
    p.restore()
def lotus(p,x,y,s=1.): p.icon('sen',x-34*s,y-60*s,68*s,5)
def pad(p,x,y,s=1.,col='green'):
    q=ell(x,y,46*s,27*s); p.shape(q,col,3.6*s)
    for a in range(0,360,36): p.ln([(x,y),(x+math.cos(math.radians(a))*40*s,y+math.sin(math.radians(a))*23*s)],2.2*s,(0,.5))
    p.shape(ell(x,y,6*s,4*s),'lime',2*s)
def cloud(p,x,y,s=1.,col='white',fx=1):
    q=P("M0 60 C-30 60 -34 26 -6 22 C-4 -8 40 -14 54 10 C74 -8 108 4 104 30 C130 30 136 60 108 62 C80 66 30 64 0 60 Z"); m=skia.Matrix(); m.setTranslate(x,y); m.preScale(s*fx,s); q.transform(m); p.shape(q,col,4*s)
    for c in([(14,40),(4,26),(20,16),(32,28),(22,38)],[(66,44),(54,26),(72,10),(90,24),(78,38)]): p.ln([(x+a*s*fx,y+b*s) for a,b in c],3*s,(.1,.6))
def bamboo_clump(p,x,y,h,n=7,s=1.,seed=0,lean=1.):
    r=np.random.default_rng(seed); st=[]
    for i in range(n):
        x0=x+(i-n/2)*17*s; H_=h*r.uniform(.78,1.05); dx=(i-n/2+.5)*30*s*lean+r.uniform(-14,14)*s; st.append([(x0,y),(x0+dx*.10,y-H_*.45),(x0+dx*.55,y-H_*.85),(x0+dx*1.35,y-H_*.97)])
    order=sorted(range(n),key=lambda i:-abs(i-n/2))
    for i in order:
        P_=sample(spline(st[i]),4)[0][0]; w=[13*s,12*s,9*s,3*s]; q=brush(P_,w,(0,.1)); p.shape(q,['lime','leaf','lime'][i%3],3*s); d=np.gradient(np.array(P_),axis=0)
        for k in range(8,len(P_)-8,int(11*s)+1): a,b=P_[k]; L_=np.hypot(*d[k])+1e-6; nx,ny=-d[k][1]/L_,d[k][0]/L_; ww=np.interp(k/len(P_),[0,.33,.66,1],w)*.62; p.ln([(a-nx*ww,b-ny*ww),(a+nx*ww,b+ny*ww)],3.4*s,(0,0))
        for k in range(int(len(P_)*.42),len(P_),int(7)):
            a,b=P_[k]
            for t in range(3):
                g=r.uniform(-.5,3.6); l=r.uniform(26,44)*s; e=(a+math.cos(g)*l,b+math.sin(g)*l*.8+6*s); m=((a+e[0])/2+math.sin(g)*5*s,(b+e[1])/2-math.cos(g)*5*s); m2=((a+e[0])/2-math.sin(g)*5*s,(b+e[1])/2+math.cos(g)*5*s); q=P(f"M{a:.1f} {b:.1f} Q{m[0]:.1f} {m[1]:.1f} {e[0]:.1f} {e[1]:.1f} Q{m2[0]:.1f} {m2[1]:.1f} {a:.1f} {b:.1f} Z"); p.shape(q,['green','leaf','green','lime'][int(r.integers(4))],2.2*s)
def tree(p,x,y,s=1.,col=('green','leaf'),seed=0,fruit=None):
    r=np.random.default_rng(seed); p.shape(P(f"M{x-20*s} {y} C{x-10*s} {y-50*s} {x-14*s} {y-90*s} {x-30*s} {y-130*s} L{x+26*s} {y-130*s} C{x+12*s} {y-90*s} {x+10*s} {y-50*s} {x+24*s} {y} Z"),'brown',4*s); p.ln([(x-4*s,y-8*s),(x-2*s,y-60*s),(x-8*s,y-110*s)],3*s)
    cs=[(-78,-150,54),(74,-156,54),(-36,-120,44),(36,-124,44),(-52,-206,56),(50,-212,56),(0,-168,60),(0,-246,54)]
    for i,(a,b,c) in enumerate(cs):
        cx,cy,c=x+a*s,y+b*s,c*s; n=11; pts=[]
        for k in range(n): g=k*2*math.pi/n; pts.append((cx+math.cos(g)*c,cy+math.sin(g)*c*.86))
        q=skia.Path(); q.moveTo(*pts[0])
        for k in range(n):
            a0,a1=pts[k],pts[(k+1)%n]; m=((a0[0]+a1[0])/2,(a0[1]+a1[1])/2); d=(m[0]-cx,m[1]-cy); q.quadTo(cx+d[0]*1.34,cy+d[1]*1.34,*a1)
        q.close(); p.shape(q,col[i%2],3.8*s)
        for k in range(5): g=r.uniform(0,6.28); d=r.uniform(.15,.7)*c; u,v=cx+math.cos(g)*d,cy+math.sin(g)*d*.8; p.ln([(u-8*s,v),(u,v-6*s),(u+8*s,v)],2.6*s,(.3,.3))
        if fruit:
            for k in range(2): g=r.uniform(0,6.28); d=r.uniform(.2,.75)*c; q=ell(cx+math.cos(g)*d,cy+math.sin(g)*d*.8,10*s); p.shape(q,fruit,2.8*s)
@icon('a_trau')      # buffalo facing left, asp .8
def _(): return [F('navy-',"M70 44 L82 44 L82 78 L72 78 Z"),F('navy-',"M36 46 L46 46 L46 78 L37 78 Z"),
  F('navy',"M26 24 C40 12 78 12 92 24 C98 36 95 50 88 58 L36 58 C24 50 20 34 26 24 Z"),l('sage',"M46 24 C38 30 42 42 52 40 C60 38 58 28 50 30 M72 22 C64 28 68 42 80 40 C88 36 84 26 76 29 M58 50 C64 54 72 52 74 48",2.4),
  F('navy',"M78 52 L90 52 L90 80 L80 80 Z"),F('navy',"M28 52 L40 52 L40 80 L30 80 Z"),L('dark',"M92 26 C100 34 97 48 95 58",3),
  F('cream',"M22 18 C30 2 14 -6 2 0 C12 2 18 8 16 18 Z"),F('cream',"M30 16 C46 10 48 -6 36 -12 C40 -2 34 6 24 14 Z"),
  F('navy',"M14 16 C24 10 36 14 38 26 C38 36 30 42 26 48 C22 58 4 60 2 48 C2 40 8 26 14 16 Z"),F('stone',"M3 44 C10 40 22 44 25 50 C20 60 2 60 3 44 Z"),N('dark',union(ell(9,49,1.8),ell(16,51,1.8))),F('white',ell(20,28,4,3)),N('dark',ell(20,28,1.9)),F('navy-',"M36 18 C46 16 52 22 50 28 C44 30 38 28 34 24 Z")]
@icon('d_nongdan')   # farmer with shoulder pole and two watering buckets, facing left. Box 160 wide, asp by caller
def _():
    bk=lambda x:[L('dark',f"M{x} 50 L{x-9} 76 M{x} 50 L{x+9} 76",1.6),F('wood',f"M{x-13} 76 L{x+13} 76 L{x+10} 104 L{x-10} 104 Z"),l('wood-',f"M{x-12} 84 L{x+12} 84 M{x-11} 97 L{x+11} 97",2),F('blue+',ell(x,76,13,4))]
    return bk(20)+[F('copper',"M10 92 L-8 82 L-5 77 L10 84 Z"),F('copper+',ell(-8,79,3,5.5,25))]+bk(138)+[
      F('skin',"M66 104 L78 104 L76 138 L66 138 Z"),F('skin',"M84 104 L96 104 L98 138 L88 138 Z"),F('skin',"M58 138 L77 134 L77 143 L58 143 Z"),F('skin',"M82 138 L99 134 L99 143 L82 143 Z"),
      F('navy',"M62 88 L100 88 L100 116 L83 118 L81 104 L79 118 L62 116 Z"),F('brown',"M60 64 C64 56 74 54 82 54 C90 54 100 58 102 66 L102 94 L60 94 Z"),f('brown-',"M92 56 C98 58 101 62 102 66 L102 94 L92 94 Z"),F('red',"M60 88 L102 88 L102 95 L60 95 Z"),F('red',"M66 94 L72 94 L74 110 L66 108 Z"),
      L('bamboo',"M8 54 C40 46 116 44 150 52",4.4),F('brown',"M64 66 C54 60 48 54 46 46 L54 42 C60 48 66 52 72 56 Z"),F('skin',ell(49,44,5)),F('brown',"M98 64 C110 66 116 72 120 80 L112 86 C104 82 98 80 92 80 Z"),F('skin',ell(118,84,5)),
      F('skin',"M62 34 C62 22 72 18 81 18 C92 18 98 26 98 36 C98 48 90 54 80 54 C70 54 62 46 62 34 Z"),F('hair',"M88 18 C98 22 102 34 97 44 C94 38 90 34 88 28 Z"),
      L('dark',"M67 35 L72 34 M80 34 L85 35",2),L('dark',"M66 30 C68 28 71 28 73 29 M79 29 C82 28 85 28 87 30",1.5),L('red',"M72 45 C75 47 79 47 81 45",2),L('dark',"M75 37 L73 41 L76 41",1.3),
      F('yellow',"M44 28 C60 10 74 2 82 -2 C90 2 104 10 120 28 C100 34 64 34 44 28 Z"),l('gold-',"M56 20 C74 25 92 25 108 20 M68 10 C76 13 88 13 96 10 M82 -2 L70 31 M82 -2 L94 31",1.8)]
