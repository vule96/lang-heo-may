package main

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
)

func init() { films["chang5"] = stage5 }

// stage5 shows a year of feasts, things that happen out of the blue, the meeting after three years and the book of finds.
func stage5(f *film) {
	g := f.G
	g.Set.Words = 1
	f.Wait(130) // the title
	g.Begin("Vũ", "Heo May", 0, 7)
	s := g.S
	s.Count["nha"], s.Count["mo_dau"], s.Money = 3, 1, 48000
	for i, p := range g.DB.Folk {
		if s.Rel(p.ID).Met = p.Kind == ""; s.Rel(p.ID).Met {
			s.Rel(p.ID).Pts = 300 + i*53%600
		}
	}
	for _, k := range []string{"ga", "vit", "bo", "cuu", "cho", "ngua"} {
		q := g.DB.Kinds[k]
		s.Join(k, q.CoatL[0], q.Names[0], q.Grow+20).Pts = 860
	}
	for _, p := range g.DB.Publics {
		s.Count["lang:"+p.ID] = 40
	}
	for _, q := range g.DB.Tales { // no love story begins in the middle of a feast
		s.Count["canh:"+q.ID] = 1
	}
	s.Bag[6] = sim.Stack{ID: "banh_xeo", N: 3, Q: 3}

	// game plays the game of a feast by itself: so many pictures are left out, so many are shown
	game := func(id string, out, in int) {
		f.Cut()
		for _, q := range g.DB.Feasts {
			if q.ID == id {
				s.Day, s.Min, s.Weather = q.Season*sim.DaysInSeason+q.Date-1, float64(q.From+60), "nang"
				g.W.Morning()
				g.W.Place(q.Map, "")
				g.W.Me.X, g.W.Me.Y = q.X, q.Y+30
			}
		}
		g.Peek("contest:" + id)
		play := func(n int) {
			for range n {
				k, _ := g.Help()
				f.Lean(k, 1)
			}
		}
		play(out)
		f.Roll()
		f.only(in, func() { play(in) })
	}
	story := func(name string, talks int) { // so many talks of a scene, then away
		f.Cut()
		g.Peek("cut:" + name)
		f.Wait(3)
		f.Roll()
		f.watch(talks)
	}
	feast := func(day, clock int, m string, x, y float64, n int) {
		for _, q := range g.DB.Feasts {
			s.Count["hoi:"+q.ID] = day + 1
		}
		f.at(day, clock, map[bool]string{true: "nang", false: "tuyet"}[day%120 < 90], m, "")
		g.W.Me.X, g.W.Me.Y = x*16, y*16
		f.Wait(n)
	}

	feast(0, 930, "lang_giua", 48.75, 27, 110)
	f.Label("20 lễ hội mỗi năm")
	f.Wait(120)
	game("nam_moi", 260, 280)
	game("xuong_dong", 300, 240)
	f.Label("Hội nào cũng có trò chơi, có thi đấu")
	f.Wait(1)
	f.Cut()
	s.Day, s.Min = 20, 600
	g.W.Place("xom_nghe", "")
	g.Peek("bets")
	f.Wait(4)
	f.Roll()
	f.Label("Đua ngựa: mua phiếu, hoặc tự cưỡi")
	f.Wait(130)
	f.Cut()
	g.Peek("race:2")
	for range 330 {
		k, _ := g.Help()
		f.Lean(k, 1)
	}
	f.Roll()
	f.only(370, func() {
		for range 370 {
			k, _ := g.Help()
			f.Lean(k, 1)
		}
	})
	game("thi_ga", 300, 270)
	game("hoi_boi", 330, 260)
	game("dua_thuyen", 330, 260)
	game("mua_roi", 400, 250)
	game("nau_an", 60, 200)
	feast(74, 1930, "lang_giua", 48.75, 27, 4)
	f.Label("Rằm trông trăng, cả làng rước đèn")
	f.Wait(190)
	game("nem_tuyet", 330, 270)
	game("nem_dia", 300, 230)
	f.Label("Rủ cô ấy đi xem pháo hoa")
	s.Day, s.Min, s.Weather = 53, 20*60+30, "nang"
	g.W.Morning()
	story("cap_phao_hoa:man:", 3)
	f.Wait(110)

	// out of the blue
	rows := []string{"dau_tay", "bap_cai", "khoai_tay", "cu_cai"}
	field := func() {
		for y := range sim.FieldH {
			for x := range sim.FieldW {
				t := s.At(sim.FieldX+x, sim.FieldY+y)
				if *t = (sim.Tile{}); y%4 != 3 && x%6 != 5 && x > 0 && y > 0 && y < 18 {
					c := g.DB.Crops[rows[(x/6+y/4)%len(rows)]]
					*t = sim.Tile{K: sim.Tilled, Crop: c.ID, Age: c.Days - (x+y*3)%3, Wet: true}
					t.Ripe = t.Age >= c.Days
				}
			}
		}
	}
	field()
	s.Day, s.Min = 14, 600
	g.W.Place("nong_trai", "nha_minh")
	g.W.Morning()
	f.Cut()
	f.Label("34 chuyện bất ngờ")
	story("cho_hoang", 2)
	f.Wait(60) // the question
	f.Cut()
	s.Day, s.Weather = 40, "mua"
	g.W.Morning()
	story("lu_cuon_cau", 2)
	f.Cut()
	f.Label("Chuyện nào cũng có vài cách xử lý")
	s.Day, s.Weather = 14, "nang"
	g.W.Morning()
	story("cay_khong_lo", 2)
	f.Wait(40)
	s.Min = 330
	story("thien_thach", 1)
	f.Wait(80)
	s.Min = 25 * 60
	g.W.Place("ben_thuyen", "mui_cau")
	story("thuyen_ma", 2)
	f.Cut()
	f.Label("Có chuyện vài năm mới gặp một lần")
	g.W.Place("rung", "sau1")
	story("ho_ly", 1)
	f.Wait(50)
	s.Min = 600
	g.W.Place("nong_trai", "nha_minh")
	story("cau_vong", 1)
	f.Wait(90)

	// three years are over
	s.Count["pick"], s.Earned, s.Count["di_hoi"], s.Count["thang_hoi"], s.Count["giup"], s.Count["lam_thue_tong"] = 1640, 436000, 52, 14, 27, 6
	s.Wife = &sim.Wife{ID: "man", Day: 107, Mood: 92}
	s.Kids = []*sim.Kid{{Name: "Tôm", Mum: "man", Born: 160, Seen: 3}}
	for i := range 9 {
		s.Rooms = append(s.Rooms, sim.Placed{ID: "ghe", X: i})
	}
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met = true
		s.Rel(p.ID).Pts = 480 + p.Index*37%400
	}
	for _, k := range []string{"bo", "bo", "cuu", "de", "ga", "ga"} {
		s.Join(k, g.DB.Kinds[k].CoatL[0], "Nâu", 90).Pts = 900
	}
	for _, l := range g.DB.Leaves {
		for i, id := range l.IDs {
			if i*7%10 < 8 {
				s.Count[map[string]string{"cay": "gat:", "ca": "bat:", "khoang": "dao:", "mon": "nau:", "con_trung": "bat:", "hai_luom": "gap:", "chuyen": "chuyen_lan:"}[l.ID]+id] = map[bool]int{true: 1 + i%2, false: 4 + i%9}[l.ID == "chuyen"]
			}
		}
	}
	for _, c := range g.DB.FishL {
		s.Count["dai:"+c.ID] = c.Size[1] * 9 / 10
	}
	for i, l := range g.DB.Leaves {
		if i != 1 {
			s.Count["qua_trang:"+l.ID] = 1
		}
	}
	s.Diary = append(s.Diary, sim.Entry{Day: 251, ID: "cho_hoang.thuan", Text: "Chó hoang vào chuồng. Mình ném cho nó miếng thịt, từ đó nó nằm canh cổng."})
	s.Day, s.Min, s.Weather = 238, 390, "nang"
	g.W.Place(s.House(), "giuong")
	g.W.Morning()
	f.Cut()
	f.Label("Cuối mỗi năm ông Thuận ghé xem")
	story("ghe_tham", 3)
	f.Cut()
	g.Peek("album:1")
	f.Wait(3)
	f.Roll()
	f.Label("Sổ sưu tầm bảy trang")
	f.Wait(70)
	f.Press(scene.BOk)
	f.Wait(70)
	f.Press(scene.BDown)
	for range 5 {
		f.Wait(18)
		f.Press(scene.BRight)
	}
	f.Wait(50)
	f.Cut()
	g.Peek("album:6:9")
	f.Wait(3)
	f.Roll()
	f.Wait(110)
	f.Press(scene.BNext)
	f.Wait(120)
	s.Day, s.Min = 359, 18*60
	g.W.Place("lang_giua", "san6")
	g.W.Morning()
	f.Cut()
	f.Label("Hết ba năm, cả làng họp ở đình")
	g.Peek("assembly")
	f.Wait(3)
	f.Roll()
	f.watch(4)
	for n := 0; n < 8; { // eight people, a little faster
		if q := g.Look(); q.Screen == "talk" && q.Ready {
			f.Wait(16)
			f.Press(scene.BOk)
			n++
		} else {
			f.Wait(1)
		}
	}
	f.watch(4)
	f.Label("Chín kết cục")
	for i := 0; i < 6000 && g.Look().Screen != "finale"; i++ {
		if q := g.Look(); q.Screen == "talk" && q.Ready {
			f.Wait(46)
			f.Press(scene.BOk)
		} else {
			f.Wait(1)
		}
	}
	f.Wait(230)
	f.Press(scene.BOk)
	f.Label("Rồi cả làng đi ngang qua")
	f.Wait(950)
	f.Cut()
	f.Wait(1400)
	f.Roll()
	f.Wait(520)
}
