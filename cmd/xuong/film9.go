package main

import (
	"heomay/internal/data"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
)

func init() { films["hoi_moi"], films["cho_moi"] = feasts, markets }

// neighbourly is a farm of the second year on which everybody knows everybody and no love story comes in between.
func neighbourly(f *film) *sim.State {
	g := f.G
	g.Set.Words, g.Set.Dash = 1, false
	g.Begin("Vũ", "Heo May", 0, 7)
	s := g.S
	s.Count["mo_dau"], s.Count["biet_chay"], s.Count["nha"], s.Money = 1, 1, 3, 48000
	for i, p := range g.DB.Folk {
		s.Rel(p.ID).Met, s.Rel(p.ID).Pts = true, 250+i*53%500
	}
	for _, q := range g.DB.Tales {
		s.Count["canh:"+q.ID] = 1
	}
	for _, id := range []string{"cau", "dinh", "ben"} {
		s.Count["lang:"+id] = 40
	}
	return s
}

// meet walks up to somebody and hears what he has to say, n boards of it.
func (f *film) meet(id string, n int) {
	g := f.G
	f.Cut()
	if a := g.W.ByID[id]; a != nil && !a.Away && a.Map != g.W.Me.Map {
		g.W.Place(a.Map, "")
	}
	if a := g.W.ByID[id]; a != nil {
		g.W.Me.X, g.W.Me.Y = a.X+34, a.Y+18
	}
	f.Wait(2)
	f.Roll()
	f.Approach(id)
	f.Wait(12)
	f.Press(scene.BOk)
	f.watch(n)
}

// feasts shows how a feast changes from year to year: the talk before it, the board, the day itself, a visitor, a year later.
func feasts(f *film) {
	g := f.G
	s := neighbourly(f)
	game := func(id, words string, x, y, out, in int) {
		f.Cut()
		g.Peek("contest:" + id)
		play := func(n int) {
			for range n {
				k, _ := g.Help()
				f.Lean(k, 1)
			}
		}
		play(out)
		f.Roll()
		f.Hang(x, y, words)
		f.only(in, func() { play(in) })
	}
	come := func(q *data.Feast, clock, talks int) { // walks in, and hears who opens it
		s.Count["hoi:"+q.ID] = 0
		f.at(s.Day, clock, "nang", q.Map, "")
		g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = q.X, q.Y+34, world.Up
		f.Wait(130)
		f.watch(talks)
	}
	q := s.Hold("xuong_dong.lui", "", "", false)
	day := s.Day
	f.at(day-4, 1000, "nang", "xom_nghe", "")
	f.Label("Trước hội mấy ngày, làng đã bàn tán")
	f.meet("be_", 1)
	f.Cut()
	s.Day, s.Min = day-1, 9*60
	g.W.Place("lang_giua", "")
	g.Peek("notices")
	f.Wait(2)
	f.Roll()
	f.Hang(506, 200, "Bảng tin báo trước")
	f.Wait(220)
	s.Day = day
	come(q, 830, 2)
	game(q.ID, "Từ năm hai, mỗi năm một đề", 170, 36, 200, 330)
	q = s.Hold("hoi_boi.nguoc", "", "", false)
	come(q, 930, 1)
	game(q.ID, "Đổi đề là đổi luật chơi", 130, 82, 260, 330)
	q = s.Hold("nam_moi", "chu_chop", "", false)
	f.Cut()
	s.Count["hoi:"+q.ID] = s.Day + 1
	f.at(s.Day, 930, "nang", q.Map, "")
	g.W.Me.X, g.W.Me.Y = q.X, q.Y+34
	f.Cut()
	g.Peek("guest:chu_chop")
	f.Wait(2)
	f.Roll()
	f.Label("Có năm có khách lạ ghé")
	f.watch(3)
	f.Wait(60)
	s.Fairs["xuong_dong"] = &sim.Fair{Day: day, Rank: 1, Came: 500}
	q = s.Hold("xuong_dong", "", "", false)
	come(q, 830, 0)
	f.Hang(490, 150, "Năm sau người ta còn nhắc")
	f.watch(2)
	f.Wait(40)
}

// markets shows how the market grows: a rumour, a morning at the counter, the crowd, the new ground and its name.
func markets(f *film) {
	g := f.G
	s := neighbourly(f)
	pack := func() {
		for i := range s.Bag {
			s.Bag[i] = sim.Stack{}
		}
		for _, id := range []string{"gung", "banh_ran", "com_nam", "xoi_dau_xanh", "chao_hanh", "ca_kho"} {
			s.Add(id, 6, 1)
		}
	}
	sell := func(done func() bool) { // to one after the other, each at a fair price
		for n := 0; n < 30000 && g.Look().Screen != "play" && !done(); n++ {
			q := g.Look()
			switch {
			case q.Screen == "talk" && q.Ready && len(q.Picks) > 0:
				f.Wait(50)
				if len(q.Picks) == 5 {
					f.Press(scene.BDown)
					f.Wait(16)
				}
				f.Press(scene.BOk)
			case q.Screen == "talk" && q.Ready:
				f.Wait(40)
				f.Press(scene.BOk)
			default:
				f.Wait(1)
			}
		}
	}
	saturday := func(clock int, stands ...string) {
		pack()
		s.SetMarket("", stands, []string{"bai_thuoc"}, nil)
		s.Count["di_cho"], s.Count["cho_ngay"] = s.Day+1, 0
		f.at(s.Day, clock, "nang", "lang_giua", "san2")
	}
	leave := func() {
		for i := 0; i < 8 && g.Look().Screen != "play"; i++ {
			f.Press(scene.BBack)
		}
		f.Hush(nil)
	}
	// the old square
	s.Day = 184
	saturday(840, "ong_roi")
	day := s.Day
	f.Label("Chợ phiên, sáng thứ Bảy ở sân đình")
	g.W.Me.X, g.W.Me.Y = 560, 432
	f.Lean(scene.BRight, 170)
	f.Wait(20)
	f.at(day-2, 1000, "nang", "lang_giua", "san2")
	f.Cut()
	f.Approach("ba_voi") // first she has a dish to teach
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	f.meet("ba_voi", 0)
	f.Label("Trong tuần hay có người mách ai cần gì")
	f.watch(1)
	f.Cut()
	saturday(810, "ong_roi")
	q := g.W.Maps["lang_giua"].Places["sap_minh"]
	g.W.Me.X, g.W.Me.Y = q.X, q.Y+18
	s.Count["ban_cho"] = 1
	f.Cut()
	f.Face(world.Up)
	f.Press(scene.BOk)
	f.Hush(func(p []string) int { return 0 })
	hers := func() bool { return g.Look().Speaks == "co_cuc" }
	sell(hers)
	f.Roll()
	f.Label("Mang đúng món thì họ trả hơn giá")
	n := 0
	sell(func() bool { // hers, then the next one
		if !hers() && g.Look().Screen == "talk" {
			n++
		}
		return n > 130
	})
	// the crowd
	f.Cut()
	g.Peek("play")
	g.Peek("cut:cho_chat")
	f.Wait(3)
	f.Roll()
	f.Label("Bán đắt quá thì chợ chật")
	f.watch(1)
	f.Label("Góp gỗ, đá, tiền thì có bãi chợ mới")
	f.watch(1)
	f.Cut()
	s.Count["canh:cho_chat"], s.Money = s.Day+1, 48000
	g.Peek("play")
	g.Peek("giving:cho")
	f.Wait(2)
	f.Roll()
	f.labelT = 0
	f.Wait(130)
	// the new ground
	f.Cut()
	s.Count["lang:cho"], s.Trade = 1, map[string]float64{"an": 2400, "rau": 300}
	g.Peek("play")
	s.Day++
	pack()
	s.SetMarket("", []string{"nep", "ong_roi", "ba_phan", "co_men"}, nil, nil)
	f.at(s.Day, 830, "nang", "lang_giua", "")
	g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = world.Gate.X, world.Gate.Y+24, world.Down
	f.Wait(170)
	f.Label("Bán gì nhiều thì chợ mang tên ấy")
	f.watch(1)
	f.Lean(scene.BDown, 78)
	f.Label("Hàng xóm cũng ra mở sạp, ai cũng có cớ")
	f.Lean(scene.BLeft, 60)
	f.Lean(scene.BRight, 90)
	f.Approach("nep")
	f.Wait(10)
	f.Press(scene.BOk)
	f.watch(1)
	f.Wait(60)
	f.Press(scene.BOk)
	f.Wait(100)
	f.Cut()
	leave()
	g.Set.Far = 1
	g.W.Me.X, g.W.Me.Y = 1025, 676
	f.Wait(4)
	f.Roll()
	f.Lean(scene.BLeft, 40)
	f.Wait(130)
}
