package main

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
)

func init() { films["dang_ve"] = bearings }

// bearings shows how people and animals carry themselves: the village at seven, a walk and a run, what the cows do when they
// are fond, cross, hungry or afraid, and a day on which the farmer does more than he can.
func bearings(f *film) {
	g := f.G
	g.Set.Words, g.Set.Dash = 1, false
	g.Begin("Vũ", "Heo May", 0, 7)
	s := g.S
	s.Money, s.Grain, s.Fodder = 9000, 40, 60
	s.Count["biet_chay"] = 1
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met, s.Rel(p.ID).Pts = true, 440
	}
	stand := func(m string, x, y float64, d world.Dir) { g.W.Me.Map, g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = m, x, y, d }

	f.at(37, 700, "nang", "lang_giua", "san2")
	f.Label("Cả làng vẽ lại, mỗi người một dáng")
	f.Lean(scene.BDown, 26)
	f.Lean(scene.BLeft, 150)
	f.Wait(30)
	f.at(37, 1930, "nang", "quan_ba_noi", "cua")
	f.Lean(scene.BUp, 60)
	f.Wait(90)

	f.at(38, 830, "nang", "nong_trai", "nha_minh")
	f.Label("Bình thường đi bộ")
	f.Lean(scene.BDown, 40)
	f.Lean(scene.BRight, 90)
	f.Label("Giữ Shift thì chạy")
	f.Lean(scene.BRight|scene.BRun, 110)
	f.Lean(scene.BLeft|scene.BRun, 60)

	// the barn
	s.Count["xay:chuong_bo"] = 1
	for i, c := range []string{"dom", "vang", "nau"} {
		b := s.Join("bo", c, []string{"Đốm", "Vàng", "Nâu"}[i], 60)
		b.Pts, b.Wait = 900, 1
	}
	sheep := s.Join("cuu", "trang", "Bông", 60)
	sheep.Pts, sheep.Wait = 900, 9
	herd := func(set func(b *sim.Beast)) {
		for _, b := range s.Beasts {
			b.Petted, b.Alone, b.Hungry, b.Sick = false, 0, 0, 0
			set(b)
		}
	}
	barn := func(clock int, weather, words string, set func(b *sim.Beast)) {
		herd(set)
		f.at(39, clock, weather, "chuong_bo", "cua")
		f.Label(words)
	}
	barn(630, "nang", "Quen hơi rồi thì chạy ra đón", func(*sim.Beast) {})
	f.Lean(scene.BUp, 34)
	f.Wait(190)

	barn(640, "nang", "Mấy hôm không ai vuốt thì quay lưng", func(b *sim.Beast) { b.Pts, b.Alone = 300, 4 })
	apart := func(at ...float64) { // every animal in its own place
		for i, b := range s.Beasts {
			if a := g.W.Of(b); i*2 < len(at) {
				a.X, a.Y = at[i*2], at[i*2+1]
				a.Rest(world.Standing, 30)
			}
		}
	}
	apart(50, 176, 236, 96, 236, 184, 128, 142)
	a := g.W.Of(sheep)
	stand("chuong_bo", 206, 146, world.Left)
	f.Wait(40)
	f.Lean(scene.BLeft, 24)
	f.Wait(70)
	f.Near(a)
	f.Press(scene.BOk)
	f.Wait(110)

	barn(650, "nang", "Đói thì đứng chờ bên máng", func(b *sim.Beast) { b.Hungry = 1 })
	f.Cut()
	stand("chuong_bo", 144, 176, world.Up)
	f.Wait(520)
	f.Roll()
	f.Wait(210)

	barn(700, "nang", "Ốm thì nằm run, lông xỉn đi", func(b *sim.Beast) {
		if b == sheep {
			b.Sick = 1
		}
	})
	apart(50, 176, 236, 96, 236, 184, 130, 150)
	stand("chuong_bo", 164, 154, world.Left)
	f.Wait(170)

	barn(1500, "bao", "Sấm nổ, cả đàn nép vào nhau", func(b *sim.Beast) { b.Petted = true })
	f.Cut()
	stand("chuong_bo", 66, 150, world.Right)
	f.Wait(500)
	for h := func(n int) float64 { v := math.Sin(float64(n)*127.1+31.7) * 43758.5453; return v - math.Floor(v) }; g.T%60 != 0 || h((g.T+60)/60*13) <= .985; { // a second before the next clap
		g.T++
	}
	f.Roll()
	f.Wait(230)

	// a day on which he does too much
	s.Beasts = nil
	dog := s.Join("cho", "vang", "Vàng", 90)
	dog.Pts, dog.Out, dog.Petted = 800, true, true
	for i := range s.Tiles {
		s.Tiles[i] = sim.Tile{}
	}
	s.Stam, s.Tired = 34, 40
	f.at(40, 1000, "nang", "nong_trai", "nha_minh")
	stand("nong_trai", float64((sim.FieldX+12)*16+8), float64((sim.FieldY+3)*16+10), world.Right)
	g.W.Of(dog).X, g.W.Of(dog).Y = g.W.Me.X-30, g.W.Me.Y
	f.Label("Sắp hết sức: mắt sụp, thở dốc")
	f.Hold("cuoc")
	dig := func(n int) {
		for range n {
			f.Press(scene.BOk)
			f.Wait(34)
			f.Lean(scene.BRight, 11)
		}
	}
	dig(5)
	f.Wait(60)
	s.Stam = 4
	f.Label("Hết sức: mặt xanh, chó lo")
	dig(2)
	f.Wait(200)
	dog.Out = false
	f.at(37, 1010, "nang", "lang_giua", "san2")
	s.Stam, s.Tired = 0, 96
	f.Label("Cố nữa thì ngất")
	f.Lean(scene.BDown, 50)
	f.Wait(20)
	g.Peek("swoon")
	f.Wait(700)
}
