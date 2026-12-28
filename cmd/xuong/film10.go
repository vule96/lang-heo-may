package main

import (
	"heomay/internal/data"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"slices"
	"strings"
)

func init() { films["ghe_moi"] = boats }

// boats shows those who come from far away and how each of them does business, without telling anybody's story.
func boats(f *film) {
	g := f.G
	s := neighbourly(f)
	for _, l := range g.DB.Lands { // they have been here before
		s.Count["ghe:"+l.ID], s.Count["dau:"+l.ID], s.Count["mien:"+l.ID] = 2, 1, 1
		for _, a := range l.Acts {
			s.Count["canh:"+a.Text] = 1
		}
	}
	come := func(day, clock int, lands ...string) {
		f.Cut()
		s.Boats = nil
		s.Day = day
		for _, l := range lands {
			s.SetBoat(l, "", "").Tale = true
		}
		f.at(day, clock, "nang", "ben_thuyen", "cau_tau")
	}
	// talks to somebody and takes the answers that begin with these words, one after the other; the rest is only read
	beside := func(id string) {
		a := g.W.ByID[id]
		f.Go(a.X+24, a.Y)
		f.Face(world.Left)
	}
	deal := func(id string, answers ...string) {
		beside(id)
		f.Wait(10)
		f.Press(scene.BOk)
		for n := 0; n < 4000 && len(answers) > 0; n++ {
			q := g.Look()
			if q.Screen == "choose" {
				f.Wait(110)
				f.Press(scene.BOk)
				continue
			}
			if q.Screen != "talk" || !q.Ready {
				f.Wait(1)
				continue
			}
			if len(q.Picks) == 0 {
				f.Wait(75)
				f.Press(scene.BOk)
				continue
			}
			i := slices.IndexFunc(q.Picks, func(p string) bool { return strings.HasPrefix(p, answers[0]) })
			f.Wait(40)
			for g.Look().Cur != max(0, i) {
				f.Press(scene.BDown)
				f.Wait(9)
			}
			f.Wait(26)
			f.Press(scene.BOk)
			answers = answers[1:]
		}
	}
	// the landing, and the first of them
	s.Count["beo:treo_gi"] = 0
	for _, q := range g.DB.Poles[1:] {
		s.Count["beo:"+q.ID] = 100
	}
	come(126, 700, "xeo_dua")
	f.Label("Bến tàu lớn xong thì ghe lạ tìm tới")
	g.W.Me.X, g.W.Me.Y = 592, 470
	f.Lean(scene.BDown, 100)
	f.Lean(scene.BLeft, 34)
	f.Label("Muốn biết bán gì thì ngó cây sào")
	deal("bay_beo", "Ngó cây bẹo", "Bí, khóm")
	f.watch(1)
	f.Wait(30)
	f.Cut()
	f.Hush(nil)
	// something goes along
	for i := range s.Bag {
		s.Bag[i] = sim.Stack{}
	}
	for _, id := range []string{"bi_do", "banh_ran", "cuc_hoa_mi", "trung"} {
		s.Add(id, 3, 1)
	}
	come(133, 900, "pho_den", "xeo_dua")
	f.Label("Gửi một món theo ghe đi xa")
	deal("ba_bac", "Gửi một món")
	f.Wait(130)
	f.Press(scene.BOk)
	f.Wait(100)
	f.Cut()
	f.Hush(nil)
	// and weeks later an answer
	s.Boats = nil
	s.Count["mien:pho_den"] = 6
	f.at(153, 610, "nang", s.House(), "giuong")
	f.Cut()
	s.Morn = nil
	a := g.DB.Answers[slices.IndexFunc(g.DB.Answers, func(a *data.Answer) bool { return a.ID == "pd_1" })]
	g.Tell(strings.NewReplacer("{Mon}", "Bí đỏ", "{mon}", "bí đỏ").Replace(a.Text), nil)
	f.Wait(2)
	f.Roll()
	f.Label("Vài tuần sau thì có hồi âm")
	f.watch(1)
	f.Cut()
	for i := 0; i < 6 && g.Look().Screen != "play"; i++ {
		f.Press(scene.BOk)
		f.Wait(40)
	}
	// a shelf nobody stands behind
	s.Day = 158
	s.SetBoat("ban_may", "", "")
	f.at(158, 1000, "nang", "nui", "")
	at := g.W.Maps["nui"].Places["ke_deo"]
	g.W.Me.X, g.W.Me.Y = at.X+110, at.Y+26
	f.Cut()
	f.Wait(2)
	f.Roll()
	f.Label("Có nơi bày hàng ven đường, không ai đứng bán")
	f.Lean(scene.BLeft, 96)
	f.Go(at.X, at.Y)
	f.Face(world.Up)
	f.Wait(30)
	f.Press(scene.BOk)
	f.Wait(150)
	f.Press(scene.BOk)
	f.Wait(110)
	f.Press(scene.BOk)
	f.Wait(170)
	f.Cut()
	f.Hush(nil)
	// chests nobody may open
	s.Count["mien:pho_den"] = 1
	come(165, 2045, "pho_den") // back from the inn
	f.Label("Có nơi đấu giá hòm khóa, không cho mở xem")
	g.W.Me.X, g.W.Me.Y = 592, 540
	f.Lean(scene.BDown, 60)
	f.Lean(scene.BLeft, 40)
	s.Boats[0].Ask = "chu_no"
	deal("ba_bac", "Đấu giá", "Nhấc", "Bắt đầu", "Trả")
	f.Wait(150)
	f.Cut()
	f.Hush(nil)
	// and one whom nobody understands
	come(190, 830, "tau_la", "cu_lao")
	g.Set.Far = 1
	f.Label("Có người nói thứ tiếng chưa ai nghe bao giờ")
	g.W.Me.X, g.W.Me.Y = 592, 520
	f.Lean(scene.BDown, 90)
	f.Lean(scene.BLeft, 30)
	g.Set.Far = 0
	beside("tavi_")
	f.Wait(10)
	f.Press(scene.BOk)
	f.Wait(200)
}
