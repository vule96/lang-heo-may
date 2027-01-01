"""Trial faces for 1.5, not in the game yet: writes docs/phac-co-moi.png. Move the chosen hair, eyes and brows into toc.py and guong.py, then delete this file."""
import sys; sys.path[:0]=['.','lib']
import chan_dung as cd, guong, mat
from chan_dung import *
from xuat import lam_tron
from ca_lang import spec
from PIL import Image, ImageDraw, ImageFont
import json, numpy as np
O="#24142c"
guong.MAT.update(
 phuong_dai=(14.0,4.9,3.9,2.0,4.0,2.3,3,0.10,1),   # long elegant
 bup=(13.6,8.4,7.4,-0.8,5.6,2.2,3,0,1),            # doll
 mo_mang=(13.4,6.0,5.8,-2.0,4.7,2.1,3,0.10,1),     # drooping, dreamy
 khoi=(13.4,6.0,5.0,1.0,4.5,2.3,3,0.06,1),
 hep=(12.4,4.0,3.2,1.4,3.5,2.0,1,0.14,1),          # narrow, cool
 sac=(14.2,5.4,3.8,3.0,4.1,2.5,3,0.06,1),
 cuoi_ti=(11.6,5.0,4.2,0.8,4.0,2.0,2,0.04,1))
guong.MAY.update(la_lieu=(10.4,1.5,0.7,2.2,1.2,0.2), xech_nhe=(10.8,1.7,0.8,0.8,2.6,0.4), net_dam=(10.6,2.6,1.5,0.9,1.6,0.4), ngang_nhe=(10,1.6,1.4,0.1,-0.2,0))
guong.DAU.update(trai_xoan=(1,0.95,0.84,0.72,1.0,1.10,"xoan"), ma_bau=(1.04,1.13,1.08,0.90,0.97,0.94,"tron"), thon=(0.96,0.92,0.84,0.80,1.02,1.16,"dai"), go_ma=(1.0,1.04,0.94,0.86,1.0,1.05,"xoan"))
V0=cd.mieng_
def mieng2(v,k,sk,nu,f):
    x,y=54,74.2
    if k in("moi","moi_day"):
        w,t=(3.9,1) if k=="moi" else (5.0,1.5)
        c="#e07080" if sk[0]>"#f0" else "#c4505c"
        v.F(f"M{x-w},{y} Q{x-1.6},{y-1.9*t} {x},{y-1.0*t} Q{x+1.6},{y-1.9*t} {x+w},{y} Q{x+2},{y+3.0*t} {x},{y+3.0*t} Q{x-2},{y+3.0*t} {x-w},{y} Z",c,None)
        v.L(f"M{x-w-.6},{y-.3} Q{x},{y+1.4} {x+w+.6},{y-.3}","#9a3448",1.2)
        v.F(ell(x-1,y+1.9*t,1.1,.5),"#ffb8bc",None)
    else: V0(v,k,sk,nu,f)
cd.mieng_=mieng2
S0,T0=cd.toc_sau,cd.toc_truoc
def sau(v,s,h):
    if s=="song":   # long waves
        m=v.F("M28,36 Q14,48 18,62 Q22,70 15,80 Q8,92 16,102 Q20,108 16,120 L90,120 Q84,108 89,98 Q94,86 86,78 Q80,70 85,60 Q88,46 74,34 Z",h[2],O,2)
        for d in("M22,58 Q26,70 19,82 Q14,92 21,104 L20,118","M82,58 Q78,70 85,82 Q89,92 83,104"): v.L(d,h[1],3,m)
        v.L("M26,66 Q28,74 23,84",h[0],1.6,m)
    elif s=="xu_vai":  # big loose curls to the shoulder
        curls(v,h,[(24,46),(20,56),(20,67),(23,77),(29,85),(80,44),(84,55),(84,66),(81,76),(75,84)],7.6)
    elif s=="cao":  # high ponytail
        v.F("M52,22 Q50,12 68,10 Q90,10 95,32 Q99,54 90,76 Q88,66 83,70 Q86,46 76,32 Q66,20 58,24 Z",h[1],O,2)
        v.L("M70,10 Q88,16 91,40 Q92,54 89,64",h[0],2.2); v.L("M70,18 Q82,30 84,52",h[2],1.5)
        v.F(BACK["gay"],h[2],O,2)
    elif s=="ti_em":   # pixie
        v.F("M27,40 Q22,56 30,72 L38,74 L72,72 Q80,58 75,38 Z",h[2],O,2)
    elif s=="bui_lech":  # low side chignon
        v.F(BACK["gay"],h[2],O,2); bui(v,82,70,11.5,h)
    elif s=="cong_chua":  # hime: long with cheek locks
        S0(v,"dai",h)
    else: S0(v,s,h)
def truoc(v,s,h,mai=None,old=False):
    mp=dict(song=("vai",),xu_vai=None,cao="duoi",ti_em="tomboy",bui_lech="bui_thap",cong_chua="dai")
    if s=="xu_vai":
        curls(v,h,[(27,54),(25,45),(26,35),(31,26),(39,19.5),(49,16.5),(59,17),(68,21),(75,29),(79,39),(79,50),(36,36),(44,31),(53,29),(62,31),(70,37)],6.6); return
    if s=="song":
        m=v.F("M27,62 Q20,30 40,19 Q54,12 70,21 Q84,32 79,62 Q76,54 73,48 Q62,44 55,27 Q46,46 33,50 Q29,56 27,62 Z",h[1],O,2)
        soi(v,m,h,True,("M34,26 Q28,40 29,58","M46,20 Q40,34 36,46","M62,22 Q69,34 72,46")); 
        for d in("M33,48 Q24,62 31,74 Q36,84 27,98 L21,100 Q28,84 23,74 Q18,60 27,46 Z","M73,46 Q83,58 76,72 Q72,82 82,96 L87,96 Q80,82 84,72 Q90,58 79,42 Z"):
            q=v.F(d,h[1],O,1); v.f(d,h[1],q)
        v.f("M24,40 H37 V53 L24,57 Z",h[1],v.m("M28,40 L36,40 L33,52 L26,56 Z")); v.f("M70,38 H80 V54 L72,52 Z",h[1],v.m("M71,38 L79,38 L79.4,54 L74,50 Z")); v.L("M28,54 Q23,64 28,74 Q32,84 26,94",h[0],1.6); return
    if s=="ti_em":
        m=v.F("M28,58 Q20,30 40,18 Q56,10 72,22 Q82,34 76,58 L72,48 Q70,42 68,38 Q56,50 36,46 Q40,42 42,36 Q34,44 32,60 Z",h[1],O,2)
        soi(v,m,h,True,("M36,24 Q30,38 29,52","M48,19 Q44,34 38,44","M60,20 Q62,32 54,42","M70,26 Q74,38 73,48")); return
    T0(v,{"cao":"duoi","bui_lech":"bui_thap","cong_chua":"dai"}.get(s,s),h,mai)
    if s=="cong_chua":
        for d in("M25,50 L24,82 L34,82 L33,50 Z","M72,48 L72,80 L80,80 L79,48 Z"): v.F(d,h[1],O,2)
        v.L("M28,52 V80",h[0],1.6)
cd.toc_sau,cd.toc_truoc=sau,truoc
b=dict(sex="nu",mui="cham")
def hoa(v):
    for a in np.arange(5)*1.2566: v.F(ell(86+5.6*math.cos(a),60+5.6*math.sin(a),3.8,3.8),"#ffffff","#c86a8a",1)
    v.F(ell(86,60,2.6,2.6),"#ffd24d",None)
guong.MAT.update(
 diu=(12.6,6.4,6.2,-1.8,5.0,1.7,1,0,1),     # soft, outer corner down
 mo=(12.6,7.4,6.6,-1.0,5.3,1.6,1,0,1),      # wide and far away
 tinh=(12.6,5.2,4.6,0.2,4.3,1.8,1,0,1),     # level, calm
 rut=(12.0,7.0,6.6,-1.4,5.2,1.6,1,0,1))     # shy
guong.NET.update(
 n_diu=dict(tilt=-1.6,lift=1.0,look=(-0.3,0.5),rot=-5),
 n_ran=dict(eye="cuoi",lift=2.2,tilt=-0.4,rot=4),
 n_tinh=dict(tilt=0.2,lift=0.2,look=(0.9,0)),
 n_mo=dict(tilt=-1.4,lift=2.0,look=(0.7,-1.3),rot=6),
 n_nghich=dict(nhay=True,lift=1.8,tilt=0.6,rot=-8),
 n_rut=dict(tilt=-3.0,lift=1.4,look=(-1.0,0.7),rot=-7,dau=["ma_do"]))
V=[
("A","dịu dàng",dict(b,ao="ao_dai",c="#f2a0b0",c2="#fff0d0",toc="song",hair="den",iris="nau",skin="sang",dau="xoan",dang="om",mat="diu",may="manh",net="n_diu",mieng="mim_cuoi",vet=["ruoi_mat"])),
("B","rạng rỡ",dict(b,ao="co_tron",c="#ffb23c",c2="#fff4d8",toc="xu_vai",hair="nau",iris="nau",skin="ngam",dau="go_ma",dang="thuong",mat="cuoi_ti",may="thuong",net="n_ran",mieng="ha",mui="thuong")),
("C","điềm tĩnh, ít nói",dict(b,ao="so_mi",c="#5a8ab0",c2="#fff0d0",toc="ti_em",hair="den",iris="xam",skin="nhot",dau="xoan",dang="om",mat="tinh",may="manh",net="n_tinh",mieng="mim",mui="nho",hong=False,khuyen=True)),
("D","mơ mộng",dict(b,ao="yem",c="#3f8f86",c2="#ffe6c8",toc="bui_lech",mai="giua",hair="hat",iris="luc",skin="sang",dau="tim",dang="om",mat="mo",may="manh",net="n_mo",mieng="mim_cuoi",mui="cham",them=[hoa])),
("E","tinh nghịch",dict(b,ao="ca_ro",c="#bfe4a8",c2="#3f8f5a",toc="cao",mai="lech",hair="hung",iris="luc",skin="thuong",dau="tim",dang="om",mat="to",may="manh",net="n_nghich",mieng="luoi",vet=["tan_nhang"],mui="cham")),
("F","sắc sảo",dict(b,ao="the",c="#4a3a6a",c2="#ffd870",toc="bob",mai="lech",hair="den",iris="hophach",skin="nhot",dau="nhon",dang="om",mat="sac",may="xech_nhe",net="cuoi_nua",mieng="nhech",mui="nho",khuyen="to")),
("G","rụt rè, hay đỏ mặt",dict(b,ao="ba_ba",c="#cdb8ec",c2="#8a5ab8",toc="tet2",mai="giua",hair="nau",iris="tim",skin="sang",dau="go_ma",dang="om",mat="rut",may="manh",net="n_rut",mieng="mim",mui="cham")),
("H","ấm áp, chững chạc",dict(b,ao="ba_ba",c="#b86a4a",c2="#ffe0a0",toc="vai",mai="re",hair="den",iris="nau",skin="thuong",dau="ma_bau",dang="thuong",mat="tinh",may="thuong",net="diu",mieng="vui",mui="thuong")),
]
pv={p["id"]:spec(p) for p in json.load(open("../data/dan_lang.json"))}
ol=["man","suong","nhien","thu_","yen","cham","nep"]
L=json.load(open("../data/dan_lang.json")); ten={p["id"]:p["ten"] for p in L}
F_='/usr/share/fonts/truetype/dejavu/DejaVuSans'
fb=ImageFont.truetype(F_+'-Bold.ttf',26); g=ImageFont.truetype(F_+'.ttf',18); gb=ImageFont.truetype(F_+'-Bold.ttf',18)
im=lambda p,z: (lambda q:q.resize((q.width*z,q.height*z),0))(Image.fromarray(np.asarray(lam_tron(bust(p)))).convert("RGBA"))
W_=1390; o=Image.new("RGB",(W_,2*440+270),"#e8dcc0"); d=ImageDraw.Draw(o)
for k,(n,t,p) in enumerate(V):
    q=im(p,2); x,y=8+k%4*346,k//4*440; o.paste(q,(x,y),q)
    d.text((x+168,y+374),n,"#3c2838",fb,anchor="ma"); d.text((x+168,y+406),t,"#7a5a48",g,anchor="ma")
d.rectangle((0,884,W_,1150),fill="#d8c8a4"); d.text((W_//2,892),"Đang có trong làng, để so","#3c2838",gb,anchor="ma")
for k,i in enumerate(ol):
    q=im(pv[i],1); x=89+k*174; o.paste(q,(x,924),q); d.text((x+84,1114),ten[i],"#3c2838",gb,anchor="ma")
o.save("../docs/phac-co-moi.png")
