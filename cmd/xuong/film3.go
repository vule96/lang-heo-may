package main

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"log"
)

func init() { films["chang3"], films["dia"] = stage3, disc }

// disc is an afternoon with the dog: to look at it.
func disc(f *film) {
	g := f.G
	g.Begin("Vũ", "Heo May", 0, 7)
	d := g.S.Join("cho", "corgi", "Leng", 60)
	d.Out, d.Petted, d.Tricks = true, true, map[string]int{"dia": 50}
	g.S.Bag[7] = sim.Stack{ID: "dia", N: 1}
	f.at(12, 900, "nang", "nong_trai", "xe")
	g.Set.Zoom = 2
	f.Hold("dia")
	for i, w := range []world.Dir{world.Right, world.Left, world.Down, world.Up} {
		f.play(w, i%2 == 0)
	}
}

// play throws the bamboo disc once; well = the dog is called in the right moment.
func (f *film) play(d world.Dir, well bool) {
	f.Face(d)
	f.Wait(12)
	f.Press(scene.BOk)
	for i := 0; i < 700 && !f.G.Look().Ready; i++ {
		if n := f.G.Disc(); n > 10 && n < 17 && well {
			f.Press(scene.BOk)
		}
		f.Wait(1)
	}
}

// stage3 shows the animals: poultry, cattle, pets, the horse, the buffalo, bees and silkworms.
func stage3(f *film) {
	g := f.G
	g.Set.Words = 1
	f.Wait(120) // the title
	g.Begin("Vũ", "Heo May", 0, 7)
	s := g.S
	s.Money, s.Grain, s.Fodder = 64000, 40, 60
	rows := []string{"dau_tay", "bap_cai", "huong_duong", "ca_chua", "bap", "ca_rot"}
	for y := range sim.FieldH {
		for x := range sim.FieldW { // a farm in good order
			t := s.At(sim.FieldX+x, sim.FieldY+y)
			if *t = (sim.Tile{}); y%4 != 3 && x%6 != 5 && x > 0 && y > 0 && y < 20 {
				c := g.DB.Crops[rows[(x/6+y/4)%len(rows)]]
				*t = sim.Tile{K: sim.Tilled, Crop: c.ID, Age: c.Days - (x+y*3)%3, Wet: true}
				t.Ripe = t.Age >= c.Days
			}
		}
	}
	join := func(kind, coat, name string, pts int) *sim.Beast {
		b := s.Join(kind, coat, name, g.DB.Kinds[kind].Grow+20)
		b.Pts, b.Wait = pts, 0
		return b
	}
	fresh := func() {
		for _, b := range s.Beasts {
			b.Petted, b.Brushed, b.Talked, b.Out = false, false, false, false
		}
	}
	press := func(hint string, wait int) { // the main button, when it does what the shot is about
		f.Wait(1)
		if h := g.Look().Hint; hint != "" && h != hint {
			f.Bad = append(f.Bad, "the hint is "+h+", not "+hint)
		}
		f.Press(scene.BOk)
		f.Quiet()
		f.Wait(wait)
	}
	to := func(a *world.Animal) {
		if !f.Near(a) {
			f.Bad = append(f.Bad, "cannot get near "+a.B.Name)
		}
	}

	// a hen from cô Mơ
	f.at(8, 1000, "nang", "trai_ga", "khach")
	f.Label("Mua gà vịt ở trại cô Mơ")
	f.Wait(80)
	f.Press(scene.BOk)
	f.Wait(60)
	f.Hush(func([]string) int { return 0 })
	f.Wait(50)
	f.Press(scene.BRight)
	f.Wait(40)
	f.Press(scene.BOk)
	f.Wait(50)
	f.Press(scene.BRight)
	f.Wait(40)
	f.Press(scene.BOk)
	f.Wait(40)
	f.Press(scene.BBack)
	f.Hush(nil)

	// the coop in the morning
	join("ga", "trang", "Bông", 700)
	join("ga", "ri", "Nhót", 650)
	join("ga", "hoa", "Cườm", 420)
	join("vit", "co", "Lạch", 500)
	join("vit", "trang", "Sen", 640)
	for i, q := range [][3]int{{70, 140, 2}, {104, 152, 1}, {150, 138, 3}, {176, 150, 0}} {
		s.Eggs = append(s.Eggs, sim.Egg{House: "chuong_ga", X: q[0], Y: q[1], ID: []string{"trung", "trung_vit"}[i%2], Q: q[2]})
	}
	s.Count["co:may_xot"] = 1
	f.at(9, 620, "nang", "chuong_ga", "cua")
	fresh()
	f.Label("Cho ăn, vuốt ve, nhặt trứng")
	f.only(780, func() {
		f.Travel("chuong_ga", "kho")
		press("", 30)
		f.Tend()
		f.Travel("chuong_ga", "may_xot")
		press("Đánh xốt", 100)
	})

	// the barn
	join("bo", "vang", "Gạo", 760)
	join("bo", "dom", "Vá", 700)
	join("de", "khoang", "Me", 540)
	join("cuu", "trang", "Mây", 820)
	bull := join("trau", "xam", "Mực", 600)
	for _, id := range []string{"ban_chai", "binh_sua", "keo_xen", "may_pho_mai", "may_len", "khung_cui"} {
		s.Count["co:"+id] = 1
	}
	s.Trough["chuong_bo"] = 14
	f.at(20, 630, "nang", "chuong_bo", "cua")
	fresh()
	f.Label("Vắt sữa, xén lông, chải lông")
	f.only(760, func() {
		for _, kind := range []string{"bo", "cuu", "de"} {
			a := g.W.Of(s.Pet(kind))
			to(a)
			for i := 0; i < 4 && (s.Ready(a.B) || !a.B.Petted || !a.B.Brushed); i++ {
				press("", 34)
			}
		}
	})

	// out to grass
	f.at(20, 740, "nang", "nong_trai", "chuong2")
	f.Label("Rung chuông, cả đàn ra đồng cỏ")
	f.Wait(20)
	press("Lùa ra đồng cỏ", 200)
	s.Drive("chuong_ga", true)
	f.Travel("nong_trai", "chuong3")
	f.Wait(150)
	f.at(20, 1010, "nang", "nong_trai", "ao")
	for _, b := range s.Beasts {
		b.Out = true
	}
	g.W.Morning()
	f.Wait(150)
	f.at(20, 1020, "nang", "nong_trai", "ra_co")
	f.Wait(120)

	// something hatches
	fresh()
	s.Nests[0] = sim.Nest{Kind: "ga", Days: 1, Unborn: sim.Unborn{Coat: "ri"}}
	f.at(21, 2120, "nang", s.House(), "giuong")
	f.only(30, func() { f.Wait(30) })
	f.Cut()
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	for i := 0; i < 900 && g.Look().Screen != "talk"; i++ {
		f.Press(scene.BOk)
		f.Wait(3)
	}
	f.Roll()
	f.Label("Ấp trứng, con non lớn dần")
	f.Wait(110)
	f.Press(scene.BOk)
	f.Wait(90)
	f.Press(scene.BOk)
	f.Hush(nil)

	// Thông and the puppies
	f.at(5, 940, "nang", "nong_trai", "cho_cho")
	a := g.W.ByID["thong"]
	g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = a.X, a.Y+16, world.Up
	f.Label("Chọn chó hoặc mèo, mỗi loài sáu giống")
	f.Wait(40)
	f.Press(scene.BOk)
	for i := 0; i < 400 && !g.Look().Ready; i++ {
		f.Wait(1)
	}
	f.Wait(60)
	f.Press(scene.BOk)
	for g.Look().Screen == "talk" {
		f.Wait(20)
		f.Press(scene.BOk)
	}
	for range 4 {
		f.Wait(26)
		f.Press(scene.BRight)
	}
	f.Wait(30)
	f.Press(scene.BLeft)
	f.Wait(30)
	f.Press(scene.BOk)
	f.Wait(70)
	f.Press(scene.BOk)
	f.Wait(60)
	f.Hush(nil)

	// lessons and the disc
	dog := s.Pet("cho")
	if dog == nil {
		log.Fatal("no dog")
	}
	dog.Age, dog.Pts, dog.Out, dog.Petted = 60, 700, true, true
	dog.Tricks = map[string]int{"ngoi": 100, "nam": 88, "sua": 100, "dan": 100, "dia": 60}
	s.Bag[6], s.Bag[7] = sim.Stack{ID: "coi", N: 1}, sim.Stack{ID: "dia", N: 1}
	f.at(66, 1530, "nang", "nong_trai", "xe")
	g.Set.Zoom = 1
	f.Label("Dạy chó, chơi ném đĩa")
	f.Hold("dia")
	for i, d := range []world.Dir{world.Right, world.Left, world.Right} {
		f.play(d, i != 1)
	}
	f.Wait(20)

	// the dog drives everybody home
	g.Set.Zoom = 0
	f.at(66, 1728, "nang", "nong_trai", "ra_co")
	for _, b := range s.Beasts {
		b.Out = true
	}
	s.Count["lua_dan"] = 0
	g.W.Morning()
	g.W.Place("nong_trai", "chuong3")
	f.Label("Chó lùa cả đàn về chuồng")
	f.Wait(420)

	// the horse
	horse := join("ngua", "nau", "Gió", 900)
	s.Count["xay:chuong_ngua"] = 1
	horse.Petted, horse.Brushed = true, true
	f.at(128, 700, "nang", "chuong_ngua", "cua")
	f.Label("Ngựa nuôi từ nhỏ, lớn thì cưỡi")
	to(g.W.Of(horse))
	press("Cưỡi", 10)
	f.only(200, func() { f.Travel("nong_trai", "tu_xom_tren") })
	for _, q := range [][3]string{{"lang_giua", "tu_xom_nghe", "nga_tu"}, {"doi_che", "tu_lang_giua", "san_che"}} {
		f.at(128, 730, "nang", q[0], q[1])
		h := g.W.Of(horse)
		h.Map, h.X, h.Y = q[0], g.W.Me.X, g.W.Me.Y
		g.W.Mount(h)
		f.only(210, func() { f.Travel(q[0], q[2]) })
	}

	// the buffalo
	for i := range s.Tiles {
		s.Tiles[i] = sim.Tile{}
	}
	f.at(129, 700, "nang", "nong_trai", "nha_minh")
	b := g.W.Of(bull)
	g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = float64((sim.FieldX+4)*16), float64((sim.FieldY+3)*16), world.Right
	b.Map, b.X, b.Y = "nong_trai", g.W.Me.X+40, g.W.Me.Y
	g.W.Harness(b, true)
	f.Label("Trâu cày một lượt ba luống")
	for _, k := range []struct {
		b scene.Btn
		n int
	}{{scene.BRight, 210}, {scene.BDown, 38}, {scene.BLeft, 150}} {
		f.Lean(k.b, k.n)
	}
	f.at(129, 900, "nang", "rung", "tu_xom_tren")
	b = g.W.Of(bull)
	b.Map, b.X, b.Y = "rung", g.W.Me.X, g.W.Me.Y
	g.W.Harness(b, false)
	g.W.Place("rung", "tu_xom_tren")
	f.Label("Kéo xe chở gỗ đá về nhà")
	f.only(330, func() { f.Travel("rung", "ghe") })

	// bees and silk
	s.Hives = []sim.Hive{{Ready: 2, Kind: "mat_huong_duong"}, {Ready: 1, Kind: "mat_huong_duong"}, {}}
	for k := range 6 {
		*s.At(sim.FieldX+4+k, sim.FieldY) = sim.Tile{K: sim.Tilled, Crop: "huong_duong", Age: 12, Ripe: true, Wet: true}
		*s.At(sim.FieldX+4+k, sim.FieldY+1) = sim.Tile{K: sim.Tilled, Crop: "huong_duong", Age: 12, Ripe: true, Wet: true}
	}
	g.Set.Zoom = 1
	f.at(46, 1000, "nang", "nong_trai", "to_ong")
	x, y := world.HiveAt(g.W.Maps["nong_trai"], 0)
	g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = float64(x), float64(y+11), world.Up
	f.Label("Nuôi ong: trồng hoa gì, mật ấy")
	f.Wait(60)
	press("Lấy mật", 80)
	g.Set.Zoom = 0
	s.Trays = []sim.Tray{{On: true, Age: 8}, {On: true, Age: 14}}
	s.Rooms = append(s.Rooms, sim.Placed{ID: "nong_tam", X: 76, Y: 150}, sim.Placed{ID: "nong_tam", X: 104, Y: 150})
	s.Add("la_dau", 9, 0)
	f.at(47, 630, "nang", s.House(), "cua")
	g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = 86, 160, world.Up
	f.Label("Nuôi tằm lấy kén, dệt lụa")
	f.Wait(50)
	press("Cho tằm ăn", 60)
	g.W.Me.X = 114
	press("Gỡ kén", 60)
	f.at(47, 700, "nang", "chuong_bo", "khung_cui")
	f.Wait(10)
	press("Dệt lụa", 110)

	// the book, and the evening
	g.Peek("stock:0")
	f.Label("Sổ vật nuôi: phím J")
	f.Wait(50)
	f.Press(scene.BBack)
	for range 5 {
		f.Press(scene.BRight)
		f.Wait(20)
	}
	f.Press(scene.BDown)
	f.Wait(50)
	fresh()
	dog.Out = false
	f.at(130, 1840, "nang", "nong_trai", "nha_minh")
	f.Wait(190)
}
