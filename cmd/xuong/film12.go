package main

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
)

func init() { films["nam_moi"] = years }

// years shows what 1.4 brings: years that are not alike, the elders who guess them, the village that votes for its own
// rules and lives by them, the book of the years. What has been hidden stays hidden.
func years(f *film) {
	g := f.G
	g.Set.Words = 1
	f.Wait(190) // the title
	f.Cut()
	g.Begin("Vũ", "Heo May", 0, 7)
	s := g.S
	s.Count["mo_dau"], s.Count["bo_chi_dan"], s.Count["nha"], s.Count["mo"] = 1, 1, 2, 1
	for _, id := range []string{"chuong_ga", "chuong_bo", "chuong_cho"} {
		s.Count["xay:"+id] = 1
	}
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met, s.Rel(p.ID).Pts = p.Kind == "", 320
	}
	s.Morn = nil
	const year = sim.YearDays
	pages := func(n int) { // reads on without being seen
		for i := 0; n > 0 && g.Look().Screen != "play" && i < 9000; i++ {
			q := g.Look()
			switch {
			case q.Screen != "talk" || !q.Ready:
				f.Wait(1)
			case len(q.Picks) > 0 && q.Cur > 0:
				f.Press(scene.BUp)
			default:
				f.Press(scene.BOk)
				n--
			}
		}
	}
	shot := func(day, clock int, sky, m string, x, y float64, is ...string) {
		s.Day = day
		s.SetYear(is...)
		f.at(day, clock, sky, m, "")
		g.W.Me.X, g.W.Me.Y = x*16, y*16
		f.Cut()
		f.Wait(3)
		f.Roll()
	}
	walk := func(b scene.Btn, n int) {
		f.Lean(b, n)
		f.Cut()
	}
	// the elders and their pot of tea
	s.Day = year + 2
	s.SetYear("mua_dam", "duoc_cu", "ham_vui")
	f.at(year+2, 1000, "nang", "lang_giua", "goc_da")
	f.Cut()
	g.Peek("cut:doan_nam::")
	f.Wait(30)
	f.Roll()
	f.Label("Từ năm hai, mỗi năm một tính nết")
	f.watch(2)
	f.Wait(20)
	f.Cut()
	pages(1)
	f.Roll()
	f.Label("Tết nào ba cụ cũng ngồi đoán năm")
	f.watch(3)
	f.Cut()
	pages(40)
	// the same village, other years
	g.Set.Far = 1
	shot(year+44, 1000, "nang", "lang_giua", 40, 30.4, "han")
	f.Label("Năm hạn")
	walk(scene.BRight, 120)
	s.Count["uot"] = year + 40
	shot(year+40, 1000, "mua", "lang_giua", 40, 30.4, "mua_dam")
	f.Label("Năm mưa dầm")
	walk(scene.BRight, 120)
	shot(year+71, 700, "nang", "lang_giua", 40, 30.4, "suong_mu")
	f.Label("Năm sương mù")
	walk(scene.BRight, 120)
	shot(year+12, 1000, "nang", "xom_tren", 26, 27, "ret_som", "duoc_hoa")
	f.Label("Năm được mùa hoa")
	walk(scene.BRight, 120)
	shot(year+100, 1000, "nang", "lang_giua", 40, 30.4, "dong_am")
	f.Label("Năm đông ấm")
	walk(scene.BRight, 120)
	shot(year+44, 2130, "nang", "lang_giua", 40, 30.4, "trang_sang")
	f.Label("Năm trăng sáng")
	walk(scene.BRight, 120)
	// the vote
	g.Set.Far = 0
	f.at(4*year-1, 1810, "nang", "lang_giua", "san2")
	f.Cut()
	g.Peek("assembly:den_ngo:nuoi_meo")
	pages(6)
	f.Roll()
	f.Label("Cuối năm, cả làng giơ tay bầu lệ")
	f.watch(5)
	f.Wait(40)
	f.Cut()
	pages(400)
	// and what comes of it
	s.Laws = []*sim.Law{{ID: "den_ngo", By: "canh", Since: 1}, {ID: "nuoi_meo", By: "ong_chai", Since: 1}}
	s.Count["co_le:den_ngo"], s.Count["co_le:nuoi_meo"] = 1, 1
	g.Set.Far = 1
	shot(year+44, 2010, "nang", "lang_giua", 8, 30.4, "ret_som", "ca_day", "hoa_thuan")
	f.Label("Lệ thắp đèn trước ngõ")
	walk(scene.BRight, 170)
	shot(year+14, 900, "nang", "lang_giua", 13, 58, "ret_som", "ca_day", "hoa_thuan")
	f.Label("Lệ nhà nào cũng nuôi mèo")
	walk(scene.BRight, 150)
	s.Laws = []*sim.Law{{ID: "luong_hoa", By: "chi_sa", Since: 1}, {ID: "quet_duong", By: "ong_tu", Since: 1}}
	s.Count["co_le:luong_hoa"], s.Count["co_le:quet_duong"] = 1, 1
	shot(year+15, 1000, "nang", "lang_giua", 60, 18.4, "ret_som", "ca_day", "hoa_thuan")
	f.Label("Lệ trồng hoa, lệ quét đường")
	walk(scene.BRight, 150)
	g.Set.Far = 0
	// the book of the years
	for n, is := range [][]string{{"mua_dam", "ca_day", "hoa_thuan"}, {"trang_sang", "duoc_hoa", "hay_hat"}, {"suong_mu", "rung_tot", "nho_xua"}} {
		s.Day = (n+2)*year - 1
		s.SetYear(is...)
		if n < 2 {
			s.Christen(n + 2)
		}
	}
	shot(3*year+45, 1000, "nang", "nong_trai", 14.4, 15)
	f.Cut()
	g.Peek("years")
	f.Wait(4)
	f.Roll()
	f.Low("Sổ làng ghi tên từng năm")
	f.Wait(200)
	f.Cut()
	g.Peek("play")
	// more to say
	for i, id := range []string{"bac_rung", "co_lim", "truc"} {
		p := g.DB.People[id]
		shot(2*year+[3]int{70, 33, 12}[i], [3]int{1500, 1000, 1000}[i], "nang", "lang_giua", 48.8, 30.4, "han", "duoc_qua", "nho_xua")
		f.Cut()
		a := g.W.ByID[id] // where he really is at that hour
		for _, d := range [][2]float64{{-20, 0}, {20, 0}, {0, 20}, {-20, 8}, {20, 8}} {
			if x, y := a.X+d[0], a.Y+d[1]; !a.Away && g.W.Maps[a.Map].Free(x, y) {
				g.W.Me.Map, g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = a.Map, x, y, world.Up
				if a.Dir = world.Down; d[0] < 0 {
					g.W.Me.Dir, a.Dir = world.Right, world.Left
				} else if d[0] > 0 {
					g.W.Me.Dir, a.Dir = world.Left, world.Right
				}
				break
			}
		}
		a.Face = 9999
		f.Wait(3)
		g.Say(p, "", "", nil)
		f.Press(scene.BOk)
		l := g.Words(p)
		g.Say(p, l.Mood, l.Text, nil)
		f.Wait(3)
		f.Roll()
		if i == 0 {
			f.Label("Hơn một nghìn câu thoại mới")
		}
		f.watch(1)
		f.Cut()
	}
	shot(year+15, 1000, "nang", "nong_trai", 14.4, 15)
	f.Face(world.Down)
	f.Label("Làng Heo May 1.4.0")
	f.Wait(200)
}
