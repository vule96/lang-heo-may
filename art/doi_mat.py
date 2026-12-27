"""One-off: gives every villager a face, a build and a resting expression of their own (writes ../data/dan_lang.json)."""

import json

# id: (head, build, eyes, brows, nose, resting expression, other keys)
M = dict(
    ba_dong=("tron", "map", "gia", "bat", "to", "tuoi", dict(mieng="trau", vet=["nhan1", "ma_do"])),
    ong_dau=("hop", "om", "gia", "dai", "dai", "soi", dict(kinh="nua", rau="de", vet=["nhan2"])),
    man=("tron", "thuong", "to", "manh", "cham", "khoe", dict(mieng="khenh", vet=["tan_nhang"], look=[0.3, -0.2])),
    suong=("xoan", "om", "to_cup", "manh", "cham", "hien", dict(vet=["ruoi_mat"])),
    ba_bup=("co", "cong", "gia", "bat", "to", "diu", dict(mieng="mom", vet=["nhan3"], hair="bac")),
    chu_de=("vuong", "luc", "sau", "ram", "tet", "cau", dict(vet=["seo_ma"])),
    co_hong=("map", "map", "mot_mi", "thuong", "to", "khoe", dict(vet=["nhan1"], cum=0.88)),
    nhien=("tim", "thuong", "to_xech", "xech", "cham", "khoe", dict(mieng="toe", vet=["bang_ma", "lem"])),
    chu_xoan=("dai", "cao", "ti", "thuong", "cao", "hien", dict(rau="ghi_dong", cai="but", vet=["nhan1"])),
    co_lim=("nho", "lun", "mot_mi", "ngang", "thuong", "nghiem", dict(vet=["ruoi_mieng"])),
    kien=("vuong", "cao", "nam", "ngang", "thuong", "ngai", dict(toc="lua")),
    gu=("be_gay", "be_gay", "be", "cut", "cham", "mo", dict(tai="to", vet=["lem"], mieng="o")),
    co_mo=("tim", "om", "to_cup", "manh", "nhon", "mo", dict()),
    chu_co=("mom", "lun_map", "tron", "ram", "do", "tu_tin", dict()),
    nhep=("be_bu", "be", "to_cup", "thuong", "cham", "nghiem", dict(vet=["tan_nhang"])),
    ri=("be_gay", "be_gay", "be", "manh", "hech", "nghich", dict(vet=["tan_nhang", "bang_mui"])),
    ong_nghe=("dai", "luc", "ti", "ram", "cu", "hien", dict(mieng="co_lua", vet=["nhan2"], tai="to")),
    ba_sua=("bu", "beo", "cup", "beo", "cu", "tuoi", dict(vet=["nhan1", "ma_do"], cum=0.84)),
    be_=("be_bu", "be_bu", "hat", "beo", "hech", "ngo", dict(vet=["ma_do"])),
    truc=("dai", "be_gay", "cup", "manh", "thuong", "mo", dict(sex="nam")),
    chu_noi=("map", "beo", "ti", "beo", "to", "cuoi_lon", dict(rau="ghi_dong", cum=0.86)),
    co_vung=("dai", "om", "xech", "cong", "nhon", "soi", dict(vet=["ranh_mieng"], mieng="son")),
    nep=("tron", "lun", "to_tron", "manh", "cham", "khoe", dict(vet=["ma_do"])),
    te=("tron", "lun", "to_tron", "ngang", "cham", "lanh", dict(mieng="mim")),
    hoa_si=("nhon", "gay_cao", "cup", "bat", "cao", "mo", dict(rau="chom_cam")),
    ong_thuan=("vuong", "thuong", "gia", "dai", "to", "hien", dict(tai="dai", vet=["nhan2"])),
    ba_hoa=("xoan", "om", "gia", "cong", "thuong", "hien", dict(kinh="nua", vet=["nhan1"], cai="tram")),
    thu_=("nhon", "om", "to", "manh", "cham", "ngai", dict(look=[-0.6, 0.4])),
    thay_nghien=("tran", "om", "tron", "dai", "cao", "nghiem", dict(kinh="nua", vet=["nhan2"])),
    thien=("dai", "cao", "nam", "thuong", "cao", "met", dict(mieng="mim_cuoi")),
    co_cuc=("tron", "thuong", "phuong", "cong", "cham", "vui", dict(mieng="son", vet=["ruoi_mat"])),
    ba_gung=("hop", "cong", "sau", "ram", "khoam", "cau", dict(vet=["nhan3", "ruoi_to"], mieng="mom")),
    ong_chai=("le", "map", "ti", "ram", "cu", "cuoi_nua", dict(mieng="tau", vet=["nhan2"])),
    yen=("tim", "thuong", "to_xech", "thuong", "cham", "khoe", dict(mieng="toe", vet=["tan_nhang"], iris="hophach")),
    cua=("be_gay", "be_gay", "be", "cut", "tet", "cuoi_lon", dict(mieng="sun", vet=["bang_mui"])),
    chu_luoi=("mom", "luc", "sau", "ram", "tet", "huyt", dict(rau="lun")),
    long=("vuong", "luc", "phuong", "ram", "tet", "tu_tin", dict()),
    cham=(
        "dai",
        "gay_cao",
        "to_xech",
        "manh",
        "cham",
        "lanh",
        dict(mieng="mim", vet=["ruoi_mieng"], iris="tim", cum=0.96),
    ),
    ba_to=("nho", "cong", "gia", "bat", "nho", "diu", dict(vet=["nhan2"], kinh="tron")),
    co_lua=("xoan", "cao", "phuong", "cong", "nhon", "cuoi_nua", dict(mieng="son", khuyen="to")),
    chi_tam=("nhon", "om", "to_cup", "manh", "nho", "ngu", dict()),
    tung=("vuong", "luc", "nam", "ram", "to", "cuoi_nua", dict(vet=["lem"])),
    chu_da=("mom", "luc", "sau", "noi", "tet", "nghiem", dict(vet=["seo"])),
    phi=("nhon", "gay_cao", "tron", "cut", "dai", "khoe", dict(mieng="ho", tai="to")),
    chu_tram=("dai", "map", "loi", "thuong", "khoam", "nghiem", dict(rau="ghi_dong", kinh="nua")),
    chu_nung=("le", "lun_map", "cup", "thuong", "tet", "met", dict(vet=["lem", "nhan1"])),
    co_men=("tron", "lun", "to_cup", "cong", "to", "mo", dict(cai="but")),
    binh=("be", "be_lon", "mot_mi", "ngang", "cham", "lanh", dict(kinh="to")),
    vai_=("be_bu", "be_bu", "hat", "cut", "cham", "ngai", dict()),
    ong_mat=("tron", "lun_map", "ti", "bat", "cu", "tuoi", dict(vet=["nhan1", "bang_mui"])),
    ba_phan=(
        "map",
        "beo",
        "phuong",
        "cong",
        "to",
        "khoe",
        dict(vet=["son_ma", "nhan1"], mieng="son", cai="hoa", cum=0.86),
    ),
    bac_nho=("le", "beo", "cup", "beo", "do", "cuoi_nua", dict(vet=["ma_do"], cum=0.88)),
    co_sim=("hop", "om", "to_cup", "bat", "nhon", "lo", dict(vet=["nhan1"])),
    buoi=("bu", "beo", "hat", "beo", "to", "hien", dict(cum=0.84)),
    bac_rung=("mom", "cao", "sau", "ram", "cao", "lanh", dict(vet=["seo", "nhan1"])),
    thong=("dai", "cao", "phuong", "thuong", "thuong", "huyt", dict(toc="nhon")),
    de_nho=("tim", "om", "to_tron", "thuong", "hech", "nhay", dict()),
    ong_roi=("nho", "lun", "loi", "cut", "dai", "cuoi_lon", dict(tai="to", vet=["nhan1"], mieng="toe")),
    to_=("be", "be", "to_xech", "manh", "cham", "nghich", dict()),
    he_=("be_gay", "be_gay", "be", "bat", "cham", "lo", dict(iris="nau")),
    ong_tu=("mom", "cong", "gia", "dai", "thuong", "diu", dict(tai="dai", vet=["nhan3"])),
    canh=("vuong", "luc", "nam", "ram", "cao", "nghiem", dict(vet=["quang_tham", "seo_ma"])),
    mo_=("dai", "om", "tron", "cong", "hech", "khoe", dict(mieng="ho")),
    chu_keo=("nhon", "om", "ti_xech", "manh", "nhon", "kenh", dict(rau="ghi_dong", kinh="ram")),
    ba_voi=("co", "cong", "gia", "bat", "tet", "tuoi", dict(mieng="mom_cuoi", vet=["nhan3"], tai="dai")),
    co_que=("hop", "om", "xech", "cong", "khoam", "gian", dict(mieng="son", khuyen="to")),
    chu_tinh=("le", "map", "cup", "bat", "do", "say", dict()),
    ong_hao=(
        "hop",
        "gay_cao",
        "xech",
        "xech",
        "khoam",
        "gian",
        dict(rau="ca_tre", kinh="mot", vet=["nhan1", "ranh_mieng"], body=None),
    ),
    ba_ngan=(
        "map",
        "beo",
        "xech",
        "cong",
        "nhon",
        "kenh",
        dict(mieng="son", khuyen="to", cai="tram", vet=["son_ma"], cum=0.88),
    ),
    kim=("le", "map", "ti_xech", "cut", "hech", "kenh", dict(vet=["mun"])),
    lai_xa=("nhon", "thuong", "xech", "xech", "khoam", "nhay", dict(rau="ca_tre", mieng="vang", khuyen=True)),
    khue=("xoan", "cao", "to_xech", "cong", "cham", "kenh", dict(mieng="son", vet=["son_ma"], cai="bong_dau")),
    trong_=("tron", "luc", "tron", "ram", "tet", "cuoi_lon", dict()),
    cu_nhi=("hop", "om", "gia", "dai", "dai", "diu", dict(kinh="ram", vet=["nhan2"])),
    song_=("vuong", "luc", "nam", "ram", "to", "khoe", dict(chot=-1, mieng="vang")),
    ve_=("nho", "om", "loi", "cut", "nho", "ngo", dict(kinh="to", tai="to", vet=["mun"])),
    co_ngoan=("tim", "cao", "nam", "thuong", "nhon", "tu_tin", dict(vet=["tan_nhang"])),
    ong_lac=("hop", "cong", "xech", "dai", "khoam", "lanh", dict(vet=["nhan3"])),
)
f = "../data/dan_lang.json"
L = json.load(open(f))
ids = {p["id"] for p in L}
assert ids == set(M), ids ^ set(M)
for p in L:
    h = {k: v for k, v in p["hinh"].items() if k not in ("face", "nhan", "eye", "body", "mui", "tannhang")}
    d, b, m, br, n, e, x = M[p["id"]]
    h.update(dau=d, dang=b, mat=m, may=br, mui=n, net=e)
    h.update(x)
    if h.get("body", 0) is None:
        h.pop("body")
    p["hinh"] = h
seen = {}
for p in L:
    seen.setdefault(tuple(M[p["id"]][:6]), []).append(p["id"])
print([v for v in seen.values() if len(v) > 1])
json.dump(L, open(f, "w"), ensure_ascii=False, indent=0)
