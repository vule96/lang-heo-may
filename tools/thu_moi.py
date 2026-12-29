"""Mỗi năm người chơi còn gặp bao nhiêu thứ mới? Cho máy chơi từ đầu tới hết từng năm rồi so các sổ.
thu_moi.py so_nam hat_giong      (6 năm mất chừng 2 phút)"""
import glob, gzip, json, subprocess, sys, tempfile

years, seed = int(sys.argv[1]), sys.argv[2]
kinds = ("gat:", "bat:", "dao:", "nau:", "gap:", "chuyen_lan:", "de:", "khach:", "hong:", "phien:", "sap:", "can:", "quen_xong:", "thu_cu:", "beo:", "hom:", "hoi_am:", "chu:", "mien:", "canh:ghe_", "co_le:", "manh:")  # six books, what the feasts, the market and the boats have been, village rules, the old stone
seen = set()
for y in range(1, years + 1):
    with tempfile.TemporaryDirectory() as d:
        subprocess.run(["go", "run", "./cmd/xuong", "choi", f"ngay={y * 120}", "luong=4", f"seed={seed}", "tho=1", f"luu={d}", "o=1"], check=True, stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)
        s = json.load(gzip.open(glob.glob(d + "/*.gz")[0]))
    now = {k for k, n in s["Count"].items() if n and k.startswith(kinds)}
    now |= {"net:" + t for q in s.get("Years") or [] if q["N"] <= y for t in q["Is"]}  # what the years have been like
    print(f"năm {y}: {len(now - seen)} thứ mới, tổng {len(now | seen)}, còn {s['Money']} xu")
    seen |= now
