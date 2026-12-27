"""Paint the vector portraits as watercolour: wet washes for skin and cloth, pencil for features."""
from aqua import *; import suong,badong
WC=dict(skin='#fbdcc2',skinS='#eea98d',skinD='#c9745f',hair='#4b3d4e',hairL='#8a7a94',hairD='#372c3c',white='#fffdf8',iris='#8a5539',irisL='#d79a63',irisD='#3b2432',lash='#2f2130',lip='#dc6f63',lipD='#a8474a',blush='#f08f7c',hat='#f0d596',hatS='#cfa565',hatD='#a5814f',sage='#aed0a2',sageS='#7fae94',sageD='#4d7a66',apron='#9b6d52',apronS='#7a5048',ribbon='#d6565a',ribbonS='#a5404e',petal='#fffdf6',petalS='#dcd6d8',gold='#f0b63f',cup='#93c2b6',cupS='#6a9f9c',cupL='#e3f1e6',tea='#bf7d3a',leaf='#7db063',leafS='#4c8246',plum='#a56a9c',plumS='#744a78',plumL='#caa0c4',band='#4a3a58',bandL='#7a6a90',scarf='#f7f1e4',scarfS='#c9c0cc',check='#4a3d5a',jade='#6fb596')
WC2=dict(hair='#5a5a86',hat='#e8b974',sage='#c3d490',apron='#b0835c',skin='#fbd0b4',cup='#a9cbb0',ribbon='#e58055',plum='#b9789a')
def mt(x,y,s,flip=0,w=400): m=skia.Matrix(); m.setTranslate(x+(w*s if flip else 0),y); m.preScale(-s if flip else s,s); return m
def portrait(a,lay,x,y,s,col=WC,flip=0,line=2.4,skip=(),w=400,over={},over2={}):
    m=mt(x,y,s,flip,w); last=None; c_=dict(col,**over); C2_=dict(WC2,**over2)
    for kd,r,p,wd in lay:
        if r in skip: continue
        q=skia.Path(p); q.transform(m); c=c_[r]; b=q.getBounds(); big=max(b.width(),b.height()); wp=min(2.6,big/90.); 
        if kd=='F':
            a.reserve(q,.96,min(1.,wp*.4)); (a.reserve(q,.97,min(1.,wp*.4)) if r=='skin' else None); d=dict(skin=.62,hair=1.0,hairD=1.05,white=.15,petal=.12,cupL=.6,scarf=.3).get(r,.86); a.wash(q,c,d,edge=.45 if r!='skin' else .22,var=.75 if r in('hair','hat','sage','plum','apron') else .4,col2=C2_.get(r),warp=wp*.5,ew=2+s); last=q
            if wd>=0: a.edge(q,line*(wd or 1)**.6,.80)
        elif kd=='B': a.wash(q,c,.55,edge=0,wet=9*s*.6)
        elif kd=='N':
            if r in('white','petal'): a.body(q,'#fffefa',.96,.2)
            elif r in('gold',): a.body(q,c,.96,.3)
            else: a.wash(q,c,1.05 if r not in('skinS','skinD','lip') else .75,edge=.25,var=.2,warp=.25)
        elif kd=='f':
            if r in('hairL',): a.lift_in(q,last,.40)
            elif r.startswith('iris'): a.reserve_in(q,last); a.wash(q,c,.98,edge=.3,var=.25,warp=.1,clip=last)
            elif r in('skinS',): a.wash(q,c,.50,edge=.12,wet=2.2*s,var=.4,clip=last,warp=.6)
            elif r in('skinD',): a.wash(q,c,.55,edge=.1,var=.2,clip=last,warp=.1)
            elif r in('white',): a.body(inter(q,last) or q,'#fffefa',.95,.2)
            elif r=='plumL': a.lift_in(q,last,.35)
            else: a.wash(q,c,.62,edge=.35,wet=.8*s,var=.6,clip=last,warp=wp*.6)
        elif kd=='L': g=tube_(q,(wd or 4)*s); a.reserve(g,.9,.3); a.wash(g,c,.95,edge=.4,warp=.3); a.edge(g,line*.6,.6)
        else:
            if r in('hairL',): a.lift_in(tube_(q,2.4*s) if wd else q,last,.45)
            elif r in('hatS','hatD','check'):
                g=inter(tube_(q,(wd or 1.5)*s*.55),last); 
                if g is not None and not g.isEmpty(): a.wash(g,c,.75 if r!='check' else .95,edge=.2,var=.6,warp=.8)
            else: a.wash(q,c,.8,edge=.2,warp=.3,clip=last) if not wd else a.wash(tube_(q,wd*s*.7),c,.7,edge=.2,warp=.4,clip=last)
