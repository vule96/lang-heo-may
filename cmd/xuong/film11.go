package main

import (
	"heomay/internal/scene"
	"heomay/internal/world"
)

func init() { films["lang_dep"] = pretty }

// pretty walks through what has been drawn anew: the farm, the village by day, through the year and at night, water, caves,
// rooms, the map, the bed. Nothing of the surprises is shown.
func pretty(f *film) {
	g := f.G
	g.Set.Words = 1
	f.Wait(210) // the title
	g.Begin("Vũ", "Heo May", 0, 7)
	f.watch(4)
	f.Wait(60)
	f.Cut()
	s := g.S
	s.Count["mo_dau"], s.Count["bo_chi_dan"] = 1, 1
	for _, id := range []string{"chuong_ga", "chuong_bo", "chuong_cho"} {
		s.Count["xay:"+id] = 1
	}
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met = p.Kind == ""
	}
	s.Morn = nil
	still := func(day, clock int, m, spot string, x, y float64, n int) { // somebody stands and looks
		f.at(day, clock, "nang", m, spot)
		if x > 0 {
			g.W.Me.X, g.W.Me.Y = x*16, y*16
			f.Cut()
			f.Wait(3)
			f.Roll()
		}
		f.Wait(n)
	}
	// the farm
	d := s.Join("cho", "vang", "Leng", 60)
	d.Out = true
	still(12, 900, "nong_trai", "", 12, 15.4, 30)
	f.Label("Nông trại vẽ lại hết")
	f.Lean(scene.BRight, 150)
	f.Go(39*16, 15.2*16)
	f.Lean(scene.BRight, 130)
	f.Wait(20)
	f.Cut()
	demoField(g.DB, s)
	still(16, 930, "nong_trai", "", 16, 30.6, 10)
	f.Label("Đất cuốc xong liền thành luống")
	f.Lean(scene.BRight, 120)
	f.Cut()
	// the village
	g.Set.Far = 1
	still(9, 1000, "lang_giua", "", 5, 30.2, 10)
	f.Label("Mỗi nhà một kiểu")
	f.Lean(scene.BRight, 210)
	f.Cut()
	still(10, 1000, "lang_giua", "", 62, 18.4, 10)
	f.Lean(scene.BRight, 170)
	f.Cut()
	still(11, 1500, "lang_giua", "", 16, 58, 10)
	f.Lean(scene.BRight, 170)
	f.Cut()
	f.Label("Đủ bốn mùa")
	for i := range 4 {
		still([4]int{11, 38, 71, 101}[i], 1000, "lang_giua", "", 70, 30.4, 0)
		f.labelT = max(f.labelT, 30)
		f.Lean(scene.BRight, 100)
		f.Cut()
	}
	still(42, 2000, "lang_giua", "", 5, 30.2, 10)
	f.Label("Tối đến, cửa sổ sáng đèn")
	f.Lean(scene.BRight, 200)
	f.Cut()
	// water
	still(12, 900, "nui", "", 15.6, 21, 20)
	f.Label("Suối, thác, hồ")
	f.Wait(110)
	f.Cut()
	still(12, 1000, "rung", "", 14, 25, 120)
	f.Cut()
	still(12, 1000, "ben_thuyen", "", 37, 27, 10)
	f.Lean(scene.BDown, 150)
	f.Cut()
	g.Set.Far = 0
	// caves
	still(20, 1000, "mo_thac", "", 0, 0, 100)
	f.Label("Hang động ra hang động")
	f.Wait(60)
	f.Cut()
	for i, n := range []int{8, 34, 71} {
		s.Tools["bua"] = 3
		g.W.Enter(s.Descend("mo_thac", n))
		if i == 0 {
			f.labelT = 60
		}
		f.Wait(3)
		f.Roll()
		f.Lean([]scene.Btn{scene.BLeft, scene.BRight, scene.BDown}[i], 100)
		f.Cut()
	}
	// rooms
	f.Label("Phòng nào cũng đầy đặn")
	for i, m := range []string{"tap_hoa", "nha_che", "lo_ren", "thu_vien", "quan_ba_noi", "nha_que"} {
		still(12, 1000+i%2*900, m, "", 0, 0, 0)
		f.labelT = max(f.labelT, 20)
		f.Lean(scene.BUp, 30)
		f.Wait(75)
		f.Cut()
	}
	// the map
	still(66, 1000, "lang_giua", "", 49, 30, 20)
	f.Press(scene.BMap)
	f.Label("Bản đồ mới, cái ghim đi theo mình")
	f.place = [2]int{186, 336}
	f.Wait(200)
	f.Press(scene.BMap)
	f.Cut()
	// to bed
	s.Count["nha"] = 0
	still(66, 2140, "nha_minh", "giuong", 0, 0, 30)
	f.Label("Đi ngủ là nhảy lên giường")
	g.Peek("abed")
	f.Wait(300)
	f.Cut()
	s.Day, s.Min = 67, 360
	g.Peek("rising")
	f.Wait(2)
	f.Roll()
	f.Wait(190)
	f.Cut()
	still(100, 1000, "nong_trai", "", 14.4, 15, 20)
	f.Face(world.Down)
	f.Label("Làng Heo May 1.3.0")
	f.Wait(200)
}
