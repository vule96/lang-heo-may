package main

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"log"
	"slices"
)

// films are the scripts, by name.
var films = map[string]func(*film){"mo_dau": opening, "chang1": stage1, "chang2": stage2, "cau": angling}

// angling is a morning with the rod: to look at it.
func angling(f *film) {
	g := f.G
	g.Begin("Vũ", "Heo May", 0, 7)
	g.S.Add("can_cau", 1, 0)
	g.S.Tools["can_cau"] = 1
	f.at(12, 900, "nang", "ben_thuyen", "mui_cau")
	g.Set.Zoom = 2
	for range 4 {
		f.Cast(70)
		f.Wait(30)
	}
}

// opening is only the first scene: to look at it.
func opening(f *film) {
	f.G.Begin("Vũ", "Heo May", 0, 7)
	f.watch(1000)
	f.Wait(60)
}

// watch reads the talks of a scene at a comfortable pace, n of them at most.
func (f *film) watch(n int) {
	g := f.G
	for n > 0 && g.Look().Screen != "play" {
		if q := g.Look(); q.Screen == "talk" && q.Ready {
			f.Wait(46)
			f.Press(scene.BOk)
			n--
		} else {
			f.Wait(1)
		}
	}
}

// at jumps to a day, an hour and a place without showing the way there.
func (f *film) at(day, clock int, weather, m, spot string) {
	g := f.G
	g.S.Day, g.S.Min, g.S.Weather = day, float64(clock/100*60+clock%100), weather
	g.S.Count["bo_chi_dan"] = 1
	g.Peek("play")
	g.W.Place(m, spot)
	g.W.Morning()
	f.Cut()
	f.Wait(2)
	f.Roll()
}

// only keeps the first n pictures of what happens.
func (f *film) only(n int, do func()) {
	end, frame := f.n+n, f.Frame
	f.Frame = func() {
		if f.n < end {
			frame()
		}
	}
	do()
	f.Frame = frame
}

func stage1(f *film) {
	g := f.G
	g.Set.Words = 1
	f.Wait(230) // the title
	g.Begin("Vũ", "Heo May", 0, 7)
	f.watch(4)
	f.Cut()
	f.watch(4)
	f.Roll()
	f.watch(4)

	// a bed of turnips
	s := g.S
	for y := 0; y < 9; y++ {
		for x := 8; x < 24; x++ {
			s.At(sim.FieldX+x, sim.FieldY+y).K = sim.Bare
		}
	}
	x0, y0 := sim.FieldX+14, sim.FieldY+2
	f.at(0, 730, "nang", "nong_trai", "nha_minh")
	s.Count["bo_chi_dan"] = 0
	g.Set.Zoom = 1
	f.Label("Trồng trọt")
	g.W.Me.X, g.W.Me.Y = float64(x0*16+8), float64((y0-3)*16)
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			k := i
			if j == 0 {
				k = -i
			}
			f.Work(x0+k, y0+j, "cuoc")
		}
	}
	f.Work(x0, y0, "hat_cu_cai")
	f.Wait(20)
	f.Cut()
	f.Travel("nong_trai", "gieng")
	f.Hold("binh_tuoi")
	f.Roll()
	f.Wait(10)
	f.Press(scene.BOk)
	f.Wait(50)
	f.Cut()
	f.Reach(x0-1, y0-1)
	f.Roll()
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			k := i
			if j == 0 {
				k = -i
			}
			f.Work(x0+k, y0+j, "binh_tuoi")
		}
	}
	f.Wait(20)
	g.Set.Zoom = 0

	// the village
	f.at(2, 1505, "nang", "lang_giua", "nga_tu")
	f.Label("Làng Heo May, 70 người dân")
	f.Travel("lang_giua", "san6")
	f.Wait(10)
	f.Cut()
	f.at(5, 930, "nang", "lang_giua", "san5")
	f.Roll()
	f.talkTo("suong", "0 xuan")
	f.at(12, 1510, "nang", "lang_giua", "goc_da")
	f.talkTo("chu_tinh", "gap")
	f.at(1, 1000, "nang", "xom_nghe", "san_ga")
	f.talkTo("chu_co", "gap")

	// the shop
	f.at(3, 1010, "nang", "tap_hoa", "khach")
	g.S.Money = 1260
	f.Label("Mua hạt ở tạp hóa")
	f.Wait(30)
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	f.Wait(70)
	for g.Look().Picks[g.Look().Cur] != "hat_dau_tay" {
		if g.Look().Cur%2 == 0 {
			f.Press(scene.BRight)
		} else {
			f.Press(scene.BDown)
		}
		f.Wait(14)
	}
	f.Press(scene.BOk)
	for range 3 {
		f.Press(scene.BRight)
		f.Wait(10)
	}
	f.Wait(20)
	f.Press(scene.BOk)
	f.Wait(80)

	// menus
	f.at(3, 1100, "nang", "lang_giua", "san2")
	for i, p := range g.DB.Folk {
		if i%7 != 3 {
			g.S.Rel(p.ID).Met, g.S.Rel(p.ID).Pts = true, i*53%900
		}
	}
	f.Press(scene.BMap)
	f.Wait(150)
	f.Press(scene.BMap)
	f.Press(scene.BFolk)
	for range 7 {
		f.Wait(18)
		f.Press(scene.BRight)
	}
	f.Wait(20)
	f.Press(scene.BFolk)

	// a year in twenty seconds
	for _, q := range []struct {
		day, at    int
		w, m, a, b string
		label      string
		n          int
	}{
		{16, 1012, "mua", "lang_giua", "nga_tu", "san2", "Mưa xuân", 300},
		{36, 1300, "nang", "ben_thuyen", "tu_lang_giua", "cau_tau", "Mùa hạ", 340},
		{40, 1950, "nang", "lang_giua", "nga_tu", "san2", "Đêm hè", 280},
		{68, 1000, "nang", "rung", "tu_xom_tren", "suoi", "Mùa thu", 340},
		{97, 1030, "tuyet", "lang_giua", "goc_da", "san1", "Mùa đông", 380},
	} {
		f.at(q.day, q.at, q.w, q.m, q.a)
		f.Label(q.label)
		f.only(q.n, func() { f.Travel(q.m, q.b) })
	}

	// harvest and wages
	f.at(9, 1610, "nang", "nong_trai", "nha_minh")
	g.Set.Zoom = 1
	for k, c := range []string{"cu_cai", "dau_tay", "khoai_tay", "bap_cai"} {
		for j := -1; j <= 1; j++ {
			for i := -1; i <= 1; i++ {
				*s.At(x0+i+k*4-6, y0+j) = sim.Tile{K: sim.Tilled, Crop: c, Age: g.DB.Crops[c].Days, Ripe: true, Fert: 3, Care: 40, Wet: true}
			}
		}
	}
	g.W.Me.X, g.W.Me.Y = float64(x0*16-60), float64((y0-3)*16)
	f.Label("Thu hoạch")
	for i := -1; i <= 1; i++ {
		f.Reach(x0-6+i, y0-1)
		f.Press(scene.BOk)
		f.Wait(8)
	}
	for i := -1; i <= 1; i++ {
		f.Reach(x0-2+i, y0-1)
		f.Press(scene.BOk)
		f.Wait(8)
	}
	g.Set.Zoom = 0
	s.Add("cu_cai", 21, 1)
	s.Add("dau_tay", 14, 2)
	f.Cut()
	f.Travel("nong_trai", "thung")
	f.Roll()
	f.Press(scene.BOk)
	f.Wait(40)
	for i := range s.Bag {
		if b := s.Bag[i]; b.N > 0 && (b.ID == "cu_cai" || b.ID == "dau_tay") {
			for g.Look().Cur != i {
				if g.Look().Cur/6 < i/6 {
					f.Press(scene.BDown)
				} else if g.Look().Cur < i {
					f.Press(scene.BRight)
				} else {
					f.Press(scene.BLeft)
				}
				f.Wait(4)
			}
			f.Press(scene.BOk)
			f.Wait(22)
		}
	}
	f.Wait(30)
	f.Press(scene.BBack)
	s.Min = 1019
	g.W.Morning()
	f.Wait(130)

	// good night
	f.at(9, 2130, "nang", "nha_minh", "giuong")
	s.Sold = []sim.Sale{{Stack: sim.Stack{ID: "cu_cai", N: 24, Q: 1}, Xu: 600}, {Stack: sim.Stack{ID: "dau_tay", N: 17, Q: 2}, Xu: 612}}
	f.Wait(20)
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	f.Wait(110)
	f.Press(scene.BOk)
	for g.Look().Screen != "play" {
		f.Wait(1)
	}
	f.Wait(50)
}

// stage2 shows tools, the mines, the rod, the woods, the stove and the carpenters.
func stage2(f *film) {
	g := f.G
	g.Set.Words = 1
	f.Wait(150) // the title
	g.Begin("Vũ", "Heo May", 0, 7)
	s := g.S
	s.Money = 86000
	s.Count["day_mo"] = 1
	for len(s.Bag) < 24 {
		s.Bag = append(s.Bag, sim.Stack{})
	}
	empty := func() { // only the tools stay in the bag
		for i, b := range s.Bag {
			if b.N > 0 && g.DB.Items[b.ID].Kind != "dung_cu" {
				s.Bag[i] = sim.Stack{}
			}
		}
	}
	raise := func(ids ...string) {
		for _, p := range g.DB.Projects {
			if slices.Contains(ids, p.ID) {
				s.Raise(p)
			}
		}
	}

	// the smith makes a silver hoe golden
	for k, n := range map[string]int{"cuoc": 2, "riu": 2, "bua": 3, "binh_tuoi": 3, "can_cau": 3} {
		s.Tools[k] = n
	}
	s.Add("can_cau", 1, 0)
	s.Add("quang_vang", 16, 0)
	f.at(9, 1000, "nang", "lo_ren", "khach")
	f.Label("Nâng dụng cụ ở lò rèn")
	f.Wait(120)
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	f.Wait(100)
	f.Press(scene.BOk)
	f.Wait(100)
	f.Press(scene.BBack)
	f.Hush(nil)

	// wide strokes on the field
	s.Order = nil
	s.Tools["cuoc"] = 3
	if s.Has("cuoc") == 0 {
		s.Add("cuoc", 1, 0)
	}
	for y := 0; y < 12; y++ {
		for x := 6; x < 30; x++ {
			s.At(sim.FieldX+x, sim.FieldY+y).K = sim.Bare
		}
	}
	s.Water = 99
	x0, y0 := sim.FieldX+12, sim.FieldY+3
	s.At(x0+7, y0+1).K, s.At(x0+8, y0-1).K, s.At(x0+8, y0+3).K, s.At(x0+11, y0+1).K = sim.BigStump, sim.Rock, sim.Stump, sim.Boulder
	f.at(11, 730, "nang", "nong_trai", "nha_minh")
	g.Set.Zoom = 1
	f.Label("Giữ nút lâu, làm cả vùng")
	g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = float64(x0*16-8), float64(y0*16+12), world.Right
	for _, tool := range []string{"cuoc", "hat_cu_cai", "binh_tuoi"} {
		if tool != "cuoc" {
			f.Cut()
			f.Reach(x0+1, y0)
			g.W.Me.Dir = world.Right
			f.Roll()
		}
		if !f.Hold(tool) {
			log.Fatal("no ", tool)
		}
		f.Wait(14)
		if tool == "hat_cu_cai" {
			f.Press(scene.BOk)
			f.Quiet()
		} else {
			f.Swing(3)
		}
		f.Wait(26)
	}
	for _, q := range [][3]int{{x0 + 7, y0 + 1, 0}, {x0 + 11, y0 + 1, 1}} {
		f.Reach(q[0], q[1])
		f.Hold([2]string{"riu", "bua"}[q[2]])
		for i := 0; i < 9 && s.At(q[0], q[1]).K != sim.Bare; i++ {
			f.Swing(1)
		}
	}
	f.Wait(30)

	// down the old mine
	f.at(12, 1000, "nang", "mo_thac", "xuong")
	f.Label("Hai hầm mỏ, mỗi ngày mỗi khác")
	f.Wait(20)
	f.only(660, func() {
		f.Mine("mo_thac", 40, func(id string) bool { return id != "da" && id != "" })
	})
	for _, q := range []struct {
		mine string
		n    int
	}{{"mo_thac", 45}, {"mo_ho", 32}, {"mo_ho", 170}} {
		empty()
		f.at(98, 1100, "nang", q.mine, "xuong")
		s.Stam = s.StamMax
		f.Cut()
		g.W.Enter(s.Descend(q.mine, q.n))
		f.Wait(2)
		f.Roll()
		f.only(260, func() { f.Break(func(id string) bool { return id != "da" && id != "" }, 20) })
	}
	s.Count["sau:mo_ho"] = 170
	f.at(98, 1100, "nang", "mo_ho", "xuong")
	f.Label("Mỏ Hồ sâu 255 tầng")
	f.Wait(20)
	f.Press(scene.BOk)
	f.Quiet()
	f.Wait(110)

	// the rod
	g.Set.Zoom = 1
	for i, q := range []struct {
		day, at    int
		w, m, spot string
		hold       int
	}{{14, 1720, "nang", "ben_thuyen", "mui_cau2", 80}, {34, 900, "mua", "nui", "thac", 40}} {
		empty()
		s.Stam = s.StamMax
		f.at(q.day, q.at, q.w, q.m, q.spot)
		if i == 0 {
			f.Label("Câu cá: quăng, rồi giằng co")
		}
		f.Cast(q.hold)
		f.Wait(40)
	}

	// the woods
	empty()
	s.Add("vot", 1, 0)
	f.at(38, 900, "nang", "rung", "suoi")
	f.Label("Hái lượm trong rừng")
	f.only(420, func() { f.Forage() })
	for i := range s.Bag {
		if s.Bag[i].ID == "vot" && i > 7 {
			s.Bag[i], s.Bag[7] = s.Bag[7], s.Bag[i]
		}
	}
	f.at(38, 930, "nang", "doi_che", "ngam")
	f.Label("Rón rén bắt côn trùng")
	f.only(520, func() {
		for range 3 {
			f.Net()
		}
	})
	g.Set.Zoom = 0
	f.at(40, 1955, "nang", "rung", "nha_rung")
	f.only(230, func() { f.Travel("rung", "ghe") })

	// the stove
	raise("nha2")
	for _, d := range []string{"pho_nam", "canh_chua", "banh_xeo", "ca_kho", "goi_cuon"} {
		if g.DB.Dish[d] != nil {
			s.Learn(d)
		}
	}
	empty()
	for _, q := range []string{"gia_vi", "duong", "ot", "dua_thom", "ca_chua", "bun", "nam_rom", "bot", "gao", "ca_chep", "rau_muong", "trung"} {
		s.Store(s.Fridge, q, 3, 1)
	}
	f.at(45, 1810, "mua", s.House(), "giuong")
	f.Label("Vào bếp: 74 món")
	f.Travel(s.House(), "bep")
	f.Wait(90)
	f.Press(scene.BOk)
	f.Quiet()
	f.Wait(60)
	for _, k := range []scene.Btn{scene.BRight, scene.BDown} {
		f.Press(k)
		f.Wait(24)
	}
	f.Wait(30)
	f.Press(scene.BOk)
	f.Wait(230)
	f.Press(scene.BOk)
	f.Wait(30)
	f.Press(scene.BBack)
	f.Hush(nil)

	// the carpenters
	s.Job = &sim.Job{ID: "nha3", End: 60}
	f.at(50, 1420, "nang", "nong_trai", "nha_minh")
	f.Label("Thợ mộc xuống làm nhà")
	f.only(200, func() { f.Travel("nong_trai", "xay2") })
	s.Job = nil
	raise("nha3", "nha4", "phong_tam", "nha_kinh", "guong", "ao")
	s.Pond["ca_chep"], s.Pond["ca_me"] = 12, 9
	for k, c := range []string{"dua_hau", "ot", "ca_chua", "bap", "dua_thom"} {
		for j := -1; j <= 1; j++ {
			for i := -1; i <= 1; i++ {
				*s.At(sim.FieldX+12+k*4+i, sim.FieldY+3+j) = sim.Tile{K: sim.Tilled, Crop: c, Age: g.DB.Crops[c].Days, Ripe: true, Fert: 3, Care: 40, Wet: true}
			}
		}
	}
	f.at(55, 900, "nang", "nong_trai", "nha_kinh")
	f.Label("Nhà lớn, nhà kính, mương nước, ao cá")
	f.only(300, func() { f.Travel("nong_trai", "guong") })
	f.at(55, 930, "nang", "nong_trai", "tu_xom_nghe")
	f.only(320, func() { f.Travel("nong_trai", "ao") })
	f.Wait(30)

	// a table of one's own
	f.at(55, 1900, "nang", s.House(), "cua")
	f.Label("Tự bày biện trong nhà")
	g.W.Me.X, g.W.Me.Y = 372, 196
	f.Wait(40)
	for i, id := range []string{"ban_tra", "ghe_dua", "cay_canh"} {
		s.Rooms = append(s.Rooms, sim.Placed{ID: id, Out: true})
		g.Place(len(s.Rooms) - 1)
		for range [3]int{13, 11, 15}[i] {
			f.Press(scene.BUp)
			f.Wait(1)
		}
		for range [3]int{9, 21, 3}[i] {
			f.Press(scene.BRight)
			f.Wait(1)
		}
		f.Wait(16)
		f.Press(scene.BOk)
		f.Wait(24)
	}
	f.Wait(30)
	f.at(56, 1835, "nang", "nong_trai", "nha_minh")
	f.Wait(170)
}

// talkTo steps up to someone and lets him say a chosen line.
func (f *film) talkTo(id, tags string) {
	g := f.G
	a := g.W.ByID[id]
	f.Cut()
	m := g.W.Maps[a.Map]
	for _, o := range [4][2]float64{{-20, 10}, {20, 10}, {0, 22}, {-20, 0}} {
		if m.Free(a.X+o[0], a.Y+o[1]) {
			g.W.Me.Map, g.W.Me.X, g.W.Me.Y = a.Map, a.X+o[0], a.Y+o[1]
			break
		}
	}
	g.W.Me.Dir = world.Left
	if a.X > g.W.Me.X {
		g.W.Me.Dir = world.Right
	}
	f.Wait(2)
	f.Roll()
	f.Wait(26)
	for _, l := range a.P.Lines {
		if join(l.Tags) == tags {
			g.Say(a.P, l.Mood, l.Text, nil)
			break
		}
	}
	for g.Look().Screen != "play" {
		if g.Look().Ready {
			f.Wait(70)
			f.Press(scene.BOk)
		} else {
			f.Wait(1)
		}
	}
}

func join(t []string) (s string) {
	for i, x := range t {
		if i > 0 {
			s += " "
		}
		s += x
	}
	return s
}
