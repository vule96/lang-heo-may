package main

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
)

func init() { films["chang4"] = stage4 }

// stage4 shows the people: a present, a girl's story, the other man, the wedding, the family, the spring, the little folk,
// the board, the market, work by the day, and what the village builds together.
func stage4(f *film) {
	g := f.G
	g.Set.Words = 1
	f.Wait(120) // the title
	g.Begin("Vũ", "Heo May", 0, 7)
	s := g.S
	s.Money = 64000
	for i, p := range g.DB.Folk {
		if s.Rel(p.ID).Met = p.After == "" && p.Kind == ""; s.Rel(p.ID).Met {
			s.Rel(p.ID).Pts = 100 + i*37%500
		}
	}
	s.Count["met"] = 70
	press := func(wait int) {
		f.Press(scene.BOk)
		f.Quiet()
		f.Wait(wait)
	}
	face := func(id string) { // stand before somebody
		a := g.W.ByID[id]
		a.Away = false
		g.W.Me.Map, g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = a.Map, a.X, a.Y+17, world.Up
	}
	story := func(name, em, re string, talks int) { // so many talks of a scene, then away
		f.Cut()
		g.Peek("cut:" + name + ":" + em + ":" + re)
		f.Wait(3)
		f.Roll()
		f.watch(talks)
	}

	// a present that pleases
	s.Rel("man").Pts = 260
	s.Bag[6] = sim.Stack{ID: g.DB.People["man"].Likes[0], N: 3}
	f.at(12, 1830, "nang", "ben_thuyen", "ghe1")
	face("man")
	f.Label("Tặng quà đúng ý, tim đầy lên")
	f.Hold(s.Bag[6].ID)
	f.Wait(50)
	f.Press(scene.BAlt)
	f.watch(1)
	f.Wait(40)

	// her story, and the other man's
	f.Label("Sáu cô gái, mỗi cô một câu chuyện")
	story("man_2", "man", "", 11)
	story("phi_man_3", "man", "phi", 5)
	f.Label("Ai cũng có người khác để ý")
	f.Wait(60)

	// the betel tray and the wedding
	s.Count["nha"], s.Rel("man").Pts = 3, 1000
	for _, p := range g.DB.Projects {
		if p.ID == "nha2" || p.ID == "nha3" || p.ID == "nha4" {
			s.Raise(p)
		}
	}
	for _, id := range []string{"2", "4", "6", "8", "10"} {
		s.Count["canh:man_"+id] = 1
	}
	s.Bag[6] = sim.Stack{ID: "coi_trau", N: 1}
	f.at(100, 1200, "nang", "tap_hoa", "khach")
	face("man")
	g.W.Me.Y += 20
	f.Label("Cơi trầu đỏ để hỏi cưới")
	f.Hold("coi_trau")
	f.Wait(40)
	f.Press(scene.BAlt)
	f.watch(4)
	f.Cut()
	f.Hush(nil)
	s.Day = 107
	s.Fiancee = ""
	f.Roll()
	f.Label("Đám cưới ở đình làng")
	story("dam_cuoi", "man", "phi", 9)
	f.Wait(100)
	f.Cut()
	f.Hush(nil)

	// at home
	s.Wife = &sim.Wife{ID: "man", Day: 107, Mood: 92, Dish: "banh_quy"}
	s.Kids = []*sim.Kid{{Name: "Thóc", Mum: "man", Born: 226, Seen: 1}}
	f.at(230, 620, "nang", s.House(), "ruong")
	face("man")
	f.Label("Vợ về ở cùng, phụ việc nhà")
	f.Wait(50)
	f.Press(scene.BOk)
	f.watch(1)
	f.Wait(70)
	f.Label("Sinh con, con lớn dần")
	story("sinh_con", "man", "", 3)
	f.Cut()
	f.Hush(nil)
	s.Kids = []*sim.Kid{{Name: "Thóc", Mum: "man", Born: 320, Seen: 1}}
	f.at(400, 1500, "nang", s.House(), "tivi")
	f.Wait(100)
	s.Kids = []*sim.Kid{{Name: "Thóc", Mum: "man", Born: 260, Seen: 3}, {Name: "Na", Girl: true, Mum: "man", Born: 390}}
	f.at(400, 2230, "nang", s.House(), "tivi")
	f.Wait(150)
	s.Kids[0].Born = 100
	f.at(401, 1430, "nang", "nong_trai", "san3")
	face("con0")
	f.Wait(30)
	f.Press(scene.BOk)
	f.watch(1)

	// the lady of the spring
	s.Wife, s.Kids = nil, nil
	s.Rel("nang_nguon").Pts = 90
	s.Bag[6] = sim.Stack{ID: "dau_tay", N: 5}
	f.at(14, 1000, "nang", "rung", "suoi")
	f.Label("Thả quà xuống suối, chuyện lạ xảy ra")
	f.Hold("dau_tay")
	f.Wait(50)
	f.Press(scene.BOk)
	f.Wait(70)
	f.Press(scene.BOk)
	f.watch(8)
	f.Cut()
	f.Hush(nil)

	// the little folk
	f.at(40, 900, "nang", "rung", "nha_ti_hon")
	f.Label("Chín tí hon sống trong gốc cây")
	f.Hold("dau_tay")
	f.Lean(scene.BUp, 20)
	f.Wait(60)
	f.Press(scene.BOk)
	f.watch(1)
	f.at(40, 910, "nang", "nha_ti_hon", "cua")
	f.Wait(60)
	f.Lean(scene.BUp, 14)
	f.Wait(60)
	rows := []string{"dau_tay", "bap_cai", "ca_rot", "cu_cai"}
	for y := range sim.FieldH {
		for x := range sim.FieldW {
			t := s.At(sim.FieldX+x, sim.FieldY+y)
			if *t = (sim.Tile{}); y%4 != 3 && x%6 != 5 && x > 0 && y > 0 && y < 16 {
				c := g.DB.Crops[rows[(x/6+y/4)%len(rows)]]
				*t = sim.Tile{K: sim.Tilled, Crop: c.ID, Age: c.Days - (x+y*3)%3}
				t.Ripe = t.Age >= c.Days
			}
		}
	}
	s.Crew = []*sim.Hand{{ID: "thoc", Job: "tuoi", Till: 99}, {ID: "ke", Job: "gat", Till: 99}, {ID: "me", Job: "tuoi", Till: 99}, {ID: "trau_", Job: "gat", Till: 99}, {ID: "mam_", Job: "tuoi", Till: 99}, {ID: "do_", Job: "gat", Till: 99}}
	f.at(41, 800, "nang", "nong_trai", "san3")
	g.W.Me.X, g.W.Me.Y = float64(sim.FieldX*16+190), float64(sim.FieldY*16+100)
	f.Cut()
	f.Wait(200)
	f.Roll()
	f.Label("Thuê được: tưới, hái, chăm vật nuôi")
	f.Wait(330)
	s.Crew = nil

	// favours
	for _, id := range []string{"ba_dong", "thien", "nhep", "chu_xoan"} {
		for _, q := range g.DB.FavourL {
			if q.Who == id && (len(q.Seasons) == 0) && len(s.Board) < 4 {
				s.Board = append(s.Board, &sim.Asked{ID: q.ID, Till: 41 + q.Days})
				break
			}
		}
	}
	f.at(41, 1000, "nang", "lang_giua", "bang_tin")
	f.Label("Dân làng nhờ vả, có quà cảm ơn")
	f.Wait(40)
	f.Press(scene.BOk)
	f.Wait(70)
	f.Press(scene.BRight)
	f.Wait(40)
	f.Press(scene.BDown)
	f.Wait(40)
	f.Press(scene.BOk)
	f.Wait(70)
	f.Press(scene.BBack)

	// the market
	s.Bag[6], s.Bag[7] = sim.Stack{ID: "dau_tay", N: 20, Q: 1}, sim.Stack{ID: "trung", N: 12, Q: 2}
	s.Bag[8] = sim.Stack{ID: "mat_ong", N: 4}
	f.at(40, 800, "nang", "lang_giua", "sap_minh")
	f.Cut()
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	f.Wait(20)
	f.Roll()
	f.Label("Chợ phiên thứ Bảy: bày hàng, trả giá")
	for n := range 2 {
		for i := 0; i < 400 && g.Look().Screen != "talk"; i++ {
			f.Wait(1)
		}
		for i := 0; i < 400 && !g.Look().Ready; i++ {
			f.Wait(1)
		}
		f.Wait(40)
		for range 1 + n {
			f.Press(scene.BDown)
			f.Wait(16)
		}
		f.Press(scene.BOk)
		f.watch(1)
		f.Hush(func([]string) int { return 0 })
	}
	f.Wait(50)
	f.Cut()

	// a day's work
	for i, n := range []string{"catch:0", "catch:1", "catch:3"} {
		f.Cut()
		s.Day = []int{12, 42, 102}[i]
		g.Peek(n)
		f.Wait(500)
		f.Roll()
		if i == 0 {
			f.Label("Việc làm thêm, mỗi mùa một việc")
		}
		f.only(230, func() {
			for range 230 {
				switch q := g.Look(); {
				case q.Aim < q.Me-5:
					f.Lean(scene.BLeft, 1)
				case q.Aim > q.Me+5:
					f.Lean(scene.BRight, 1)
				default:
					f.Wait(1)
				}
			}
		})
	}

	// building together
	for range 4 {
		s.Store(s.Chest, "go", 99, 0)
		s.Store(s.Chest, "da", 99, 0)
	}
	f.at(43, 1000, "nang", "xom_nghe", "cau_gay")
	f.Label("Cả làng góp sức dựng lại cây cầu")
	f.Wait(60)
	press(50)
	f.Press(scene.BRight)
	f.Press(scene.BRight)
	for range 3 {
		f.Wait(26)
		f.Press(scene.BOk)
		f.Wait(26)
		if g.Look().Screen == "giving" {
			f.Press(scene.BDown)
		}
	}
	f.watch(1)
	s.Public, s.Count["lang:cau"] = nil, 40
	f.at(49, 1000, "nang", "xom_nghe", "cau_gay")
	f.only(96, func() { f.Travel("bai_dau", "") })
	f.at(49, 1000, "nang", "bai_dau", "tu_xom_nghe")
	f.Label("Bãi Dâu và những người mới dọn về")
	f.only(300, func() { f.Travel("bai_dau", "ghe") })
	s.Count["lang:ben"], s.Count["lang:dinh"] = 40, 40
	f.at(50, 1500, "nang", "dao_dua", "ben")
	f.Label("Đi đò ra Đảo Dừa, có ngọn hải đăng")
	f.only(330, func() { f.Travel("dao_dua", "nha_muoi") })

	// a lodge, the book, the family page, the evening
	for _, p := range g.DB.Projects {
		if p.ID == "nghi_nui" {
			s.Raise(p)
		}
	}
	f.at(51, 1730, "nang", "nui", "nghi_nui")
	f.Label("Nhà nghỉ trên núi, ngoài biển, đồi chè")
	f.Wait(150)
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met = true
	}
	s.Wife = &sim.Wife{ID: "man", Day: 8, Mood: 92}
	s.Kids = []*sim.Kid{{Name: "Thóc", Mum: "man", Born: -90}, {Name: "Na", Girl: true, Mum: "man", Born: -10}}
	f.Cut()
	g.Peek("folk")
	f.Wait(2)
	f.Roll()
	f.Label("Chín mươi bảy người trong sổ làng")
	f.Wait(60)
	for range 7 {
		f.Press(scene.BRight)
		f.Wait(22)
	}
	f.Press(scene.BNext)
	f.Press(scene.BNext)
	f.Wait(130)
	f.at(51, 1840, "nang", "nong_trai", "nha_minh")
	f.Wait(200)
}
