"""Final interface: bamboo frames and banana-leaf titles of version E on the wide 640x360 layout of version A."""

from f_env import *
import f_env
from chan_dung import bust,chen; import nguoi
def la2(p,cx,y,t):
    """Large title on a banana leaf."""
    w=pf.width(t)*2+58; h=27; x=cx-w//2; yy,xx=np.mgrid[0:h,0:w].astype(float); hh=12.6*np.minimum(1,np.minimum((np.maximum(xx-5,0)/14)**.6,(np.maximum(w-3-xx,0)/17)**.6)); q=np.abs(yy-13)<=hh; q[:,:5]=False
    a=np.zeros((h+2,w+2,4),np.uint8); m=np.zeros((h+2,w+2),bool); m[1:-1,1:-1]=q; Y,X=np.mgrid[0:h+2,0:w+2]
    put(a,m,'#3c9848'); put(a,m&(Y<14),'#54b04c'); put(a,m&(Y<5),'#74c85c'); v=((X+np.abs(Y-14)*.9).astype(int)%9==0)&((X<25)|(X>w-24)); put(a,m&v,'#2a7a42'); put(a,m&(Y==14)&((X<22)|(X>w-22)),'#d6f486')
    e=nb(m)&~m; put(a,e,'#1c5438'); a[14,0:6]=(*C('#1c5438'),255); a[15,0:6]=(*C('#1c5438'),255); p.shade(m,x+1,y+3,col='#2a2048',k=.35); p.blit(a,x-1,y-1); p.text(t,cx+1,y+7,'#ffffff',big=True,align='c',shadow='#1c5438')
def big(p,t,x,y,col=INKT,align='l',sd=SHD): return p.text(t,x,y,col,big=True,align=align,shadow=sd)
def o31(p,x,y,n=31,sel=False,empty=False,tint=None): o(p,x,y,n,sel,empty,tint)
def dem(p,x,y,t):
    w=pf.width(t)+4; p.rect(x-w,y,w,11,'#40283c'); p.text(t,x-2,y+2,'#ffffff',align='r')
def x2(a):
    """Double a sprite with EPX so its steps stay round."""
    h,w=a.shape[:2]; k=(a[...,0].astype(np.int64)<<24)|(a[...,1].astype(np.int64)<<16)|(a[...,2].astype(np.int64)<<8)|a[...,3]; k[a[...,3]==0]=0; P_=np.pad(k,1); C_=P_[1:-1,1:-1]; U=P_[:-2,1:-1]; D=P_[2:,1:-1]; L=P_[1:-1,:-2]; R=P_[1:-1,2:]; o_=np.repeat(np.repeat(C_,2,0),2,1)
    o_[0::2,0::2]=np.where((L==U)&(L!=D)&(U!=R),U,C_); o_[0::2,1::2]=np.where((U==R)&(U!=L)&(R!=D),R,C_); o_[1::2,0::2]=np.where((D==L)&(D!=R)&(L!=U),L,C_); o_[1::2,1::2]=np.where((R==D)&(R!=U)&(D!=L),D,C_)
    return np.stack([(o_>>24)&255,(o_>>16)&255,(o_>>8)&255,o_&255],-1).astype(np.uint8)
def tien(p,s,x=532,y=6):
    the(p,x,y,102,28); im(p,'xu',x+7,y+9); big(p,s,x+78,y+7,align='r'); tx(p,'xu',x+83,y+13,SUB)
def troi(p,t,x=560,y=39,w=74):
    the(p,x,y,w,19,'#8fb4e4',dk='#3f5a94'); p.blit(S['mua'],x+4,y+4); tx(p,t,x+w-6,y+7,align='r')
def ngay(p,gio,buoi,thu,mua='#f48eb0',dk='#8a3f68',x=6,y=6):
    the(p,x,y,152,46,mua,dk=dk); w,h=36,36; sk=Pix('#8fd8f8',w=w,h=h)
    for i,c in enumerate(('#7cc8f4','#9adcf8','#b4e6fc','#ccf0fc','#e6f8f4')): sk.rect(0,i*7,w,8,c)
    sk.blit(S['nang'],5,4)
    for i in range(w): a=int(8+3*math.sin(i*.22)); sk.rect(i,h-a,1,a,'#8fd860'); b=int(5+2*math.sin(i*.33+2)); sk.rect(i,h-b,1,b,'#58b04c')
    sk.blit(S['n_nha'] if 'n_nha' in S else S['mat_nd'],20,18); p.rect(x+4,y+4,w+2,h+2,dk); p.a[y+5:y+5+h,x+5:x+5+w]=sk.a; n=big(p,gio,x+48,y+7); tx(p,buoi,x+52+n,y+13,SUB); tx(p,thu,x+48,y+29)
def tim2(p,x,y,n,tot=10,gap=12):
    a,b=x2(S['tim']),x2(S['timtrong'])
    for i in range(tot): p.blit(a if i<n else b,x+i*gap,y)
def xuat3(p,f): a=p.a.astype(np.uint16)>>3; p.a[:]=((a<<3)|(a>>2)).astype(np.uint8); p.out(f,3)
FARMER=dict(sex='nam',hat='rom',khanco='#e0463c',ao='co_tron',c='#6f97e8',c2='#a8c4f8',quan='#e0c088',toc='ngan_nam')
SUONG=dict(sex='nu',ao='ba_ba',c='#7fd084',c2='#ffd870',toc='tet1',hat='non',quan='#8a62ac',them=(chen,))
BADONG=dict(sex='nu',ao='ba_ba',c='#8a4f98',toc='bui_cao',hair='muoi',face='gia',nhan=1,eye='cuoi',khanran=True)
