"""Vector portrait -> pixel portrait: weighted colour vote per pixel, so edges stay crisp."""
from pix import *; import suong,badong
def portrait(lay,col,scale,w,h,dx=0,dy=0,ss=6,ow=3.0,boost=('ink','lash','lipD','skinD','hairD','sageD'),bw=1.7,ink='#33203a'):
    names=['none','ink']+list(dict.fromkeys(l[1] for l in lay)); ix={n:i for i,n in enumerate(names)}; S=w*ss,h*ss; lab=np.zeros((S[1],S[0]),np.uint8); m=skia.Matrix(); m.setScale(scale*ss,scale*ss); m.preTranslate(dx,dy); last=None; k=scale*ss
    def put(p,n,st=None):
        q=skia.Path(p); q.transform(m); a=mask(q,*S,aa=False,stroke=st)>0; return a
    for kd,r,p,ww in lay:
        if kd=='F':
            lw=(ow*(ww or 1))*k; a=put(p,r); lab[a]=ix[r]; last=a
            if ww>=0: lab[put(p,r,max(lw,ss*1.0))]=ix['ink']
        elif kd=='N': lab[put(p,r)]=ix[r]
        elif kd=='B': lab[put(p,r)]=ix[r]
        elif kd=='L': lab[put(p,r)]=ix[r]
        else: a=(put(p,r) if (kd=='f' or not ww) else put(p,r,max(ww*k,ss*.9)))&last&(lab!=ix['ink']); lab[a]=ix[r]
    n=len(names); B=lab.reshape(h,ss,w,ss).transpose(0,2,1,3).reshape(h,w,-1); cnt=np.stack([(B==i).sum(-1) for i in range(n)],-1).astype(float)
    for b in boost:
        if b in ix: cnt[...,ix[b]]*=bw
    win=cnt.argmax(-1); pal=np.array([[0,0,0],C(ink)]+[C(col[x]) for x in names[2:]],np.uint8); o=np.dstack([pal[win],np.where(win>0,255,0).astype(np.uint8)]); return o
def pal_a(): return dict(suong.COL,skin='#ffdcbc',skinS='#f2b092',skinD='#d9826f',blush='#f9bda4',hair='#3f2b47',hairL='#7a5a78',hairD='#2a1b36',iris='#8a4f36',irisL='#dc9a5c',irisD='#3b2230',sage='#a8d8a0',sageS='#74b08c',sageD='#4f8a74',hat='#f9e2a4',hatS='#e3bd77',hatD='#b98a50')
def pal_b(): return dict(badong.COLB,skin='#fbcda3',skinS='#e3a17d',blush='#f4ae90',plum='#a3579a',plumS='#6f3a78',plumL='#cf8cc0')
