"""Other looks of the same people: wedding clothes, and the children the player can have with each of the seven."""

import json

DO, VANG = "#d8342f", "#ffd870"
CO_DAU = ("man", "suong", "nhien", "thu_", "yen", "cham", "nang_nguon")
CHU_RE = dict(phi="#3a66b8", kien="#4a7a5a", tung="#5a4a7a", thien="#2f5a7a", long="#2a7a8a", hoa_si="#7a4a8a")
# what a child takes from its mother besides hair, eyes and skin: (boy, girl) cut of hair, face, resting look
NET_ME = dict(
    man=(dict(toc="nhon", dau="be_bu", mat="to_tron", net="khoe", vet=["tan_nhang"]), dict(toc="tet2", mai="lua", dau="be_bu", mat="to_tron", net="khoe", mieng="khenh", vet=["tan_nhang"])),
    suong=(dict(toc="ngo", dau="be_gay", mat="to_cup", net="hien"), dict(toc="tet1", mai="lech", dau="be", mat="to_cup", net="hien", vet=["ruoi_mat"])),
    nhien=(dict(toc="xu", dau="be", mat="to_xech", may="xech", net="tu_tin"), dict(toc="tomboy", dau="be", mat="to_xech", may="xech", net="khoe", vet=["bang_mui"])),
    thu_=(dict(toc="ngo", dau="be_gay", mat="to", net="ngo", kinh="tron"), dict(toc="ngo_nu", dau="be_gay", mat="to", net="ngai", cai="no")),
    yen=(dict(toc="dinh", dau="be", mat="to_xech", net="cuoi_lon", mieng="sun"), dict(toc="duoi", mai="lech", dau="be", mat="to_xech", net="khoe", vet=["tan_nhang"])),
    cham=(dict(toc="lua", dau="be_gay", mat="to_xech", net="lanh"), dict(toc="bob", mai="ngang", dau="be_gay", mat="to_xech", net="mo", vet=["ruoi_mieng"])),
    nang_nguon=(dict(toc="nam_dai", dau="be", mat="phuong", net="mo"), dict(toc="dai", mai="giua", dau="be", mat="phuong", net="diu", cai="sen")),
)


def bien_dang(L, spec):
    """[(name, spec)]: <bride or groom>.cuoi, con_trai.<mother>.nho|lon, con_gai.<mother>.nho|lon, and .nho2|lon2 for a second
    boy or a second girl: the same mother, but nobody takes one for the other."""
    P = {p["id"]: spec(p) for p in L}
    o = []
    for i in CO_DAU:
        q = dict(P[i], ao="ao_dai", c=DO, c2=VANG, quan="#fff4e8", hat="dong", hat_args=(DO,), net="tuoi")
        q["vet"] = [v for v in q.get("vet", ()) if v not in ("lem", "bang_ma")]
        q.pop("khanco", None)
        if i == "nang_nguon":
            q.update(c="#f4fbff", c2="#a8dcf0", net="hien")
            q.pop("hat"), q.pop("hat_args")
        o.append((i + ".cuoi", q))
    for i, c in CHU_RE.items():
        q = dict(P[i], ao="the", c=c, c2=VANG, quan="#fff4e8", hat="dong", hat_args=(c,), net="tuoi")
        q["vet"] = [v for v in q.get("vet", ()) if v != "lem"]
        q.pop("khanco", None)
        o.append((i + ".cuoi", q))
    for i in CO_DAU:
        me = P[i]
        for k, sex in enumerate(("nam", "nu")):
            for nho in (True, False):
                q = dict(dict(sex=sex, age="tre", hair=me.get("hair", "den"), iris=me.get("iris", "nau"), skin=me.get("skin", "sang"), mui="cham", may="manh"), **NET_ME[i][k])
                if nho:  # two years old: everybody is rounder
                    q.update(dang="be_ti", dau="be_bu", ao="yem_jean", c=("#6aa8e8", "#f48eb0")[k], c2="#fff4d8", toc=("chom", "bui_doi")[k])
                    q.pop("kinh", None)
                else:
                    q.update(dang="be", ao=("co_tron", "ca_ro")[k], c=("#5cae8c", "#ffc4d8")[k], c2=("#ffe07a", "#e0507a")[k])
                name = f"{('con_trai', 'con_gai')[k]}.{i}.{('lon', 'nho')[nho]}"
                o.append((name, q))
                other = NET_ME[CO_DAU[(CO_DAU.index(i) + 3) % 7]][k]  # another cut of hair, another temper, other clothes
                q = dict({a: b for a, b in q.items() if a not in ("mai", "cai", "vet", "kinh", "mieng")}, net=other["net"])
                if nho:
                    q.update(toc=("dinh", "bob")[k], c=("#f0b04c", "#a88ce0")[k])
                else:
                    q.update({a: other[a] for a in ("toc", "mai", "cai") if a in other}, dau=("be_bu", "be")[q["dau"] == "be_bu"])
                    q.update(c=("#e8964c", "#8cc8ec")[k], c2=("#f4f0d8", "#3c78b8")[k])
                o.append((name + "2", q))
    for p in json.load(open("../data/nguoi_la.json")):  # those who only come by in a story
        o.append((p["id"], spec(p)))
    return o
