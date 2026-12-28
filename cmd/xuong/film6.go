package main

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"strings"
)

func init() { films["dong_giong"] = bloodlines }

// bloodlines shows whose young is whose: the herds of the village, the hen on the nest, a coat of long ago, the choice of a
// father, and one that has been sold and is met again.
func bloodlines(f *film) {
	g := f.G
	g.Set.Words = 1
	g.Begin("Vũ", "Heo May", 0, 7)
	s := g.S
	s.Money, s.Grain, s.Fodder = 9000, 40, 60
	s.Rel("ong_nghe").Met, s.Rel("ong_nghe").Pts = true, 540
	join := func(kind, coat, name string, pts int) *sim.Beast {
		b := s.Join(kind, coat, name, g.DB.Kinds[kind].Grow+20)
		b.Pts, b.Wait = pts, 1
		return b
	}
	press := func(hint string, wait int) {
		f.Wait(1)
		if h := g.Look().Hint; h != hint {
			f.Bad = append(f.Bad, "the hint is "+h+", not "+hint)
		}
		f.Press(scene.BOk)
		f.Wait(wait)
	}
	find := func(ok func(a *world.Animal) bool) *world.Animal {
		for _, a := range g.W.Herd {
			if ok(a) {
				return a
			}
		}
		return nil
	}
	near := func(a *world.Animal) {
		if a == nil || !f.Near(a) {
			f.Bad = append(f.Bad, "nobody to stroke")
		}
	}
	morning := func(label string) { // to bed, and what the night has brought
		f.at(s.Day, 2120, "nang", s.House(), "giuong")
		f.Cut()
		f.Press(scene.BOk)
		f.Hush(func([]string) int { return 0 })
		for i := 0; i < 900 && g.Look().Screen != "talk"; i++ {
			f.Press(scene.BOk)
			f.Wait(3)
		}
		f.Roll()
		f.Label(label)
		f.Wait(230)
		f.Press(scene.BOk)
		f.Wait(80)
		f.Press(scene.BOk)
		f.Wait(20)
		f.Cut()
		f.Hush(nil)
		f.Quiet()
	}

	// the cattle of ông Nghé
	f.at(40, 930, "nang", "xom_nghe", "trai_bo")
	f.Label("Đàn của làng giờ là đàn thật")
	f.only(400, func() {
		near(find(func(a *world.Animal) bool { return a.B == nil && a.K.ID == "bo" && a.Young }))
		f.Press(scene.BOk)
		f.Wait(200)
	})
	f.Quiet()

	// the hen on her nest
	mo := join("ga", "hoa", "Mơ", 720)
	mo.Kin = sim.Kin{Mom: "Bông", Dam: "trang", Line: "trang"}
	join("ga", "ri", "Nhót", 540)
	join("ga", "ac", "Cườm", 300)
	for _, b := range s.Beasts {
		b.Petted = true
	}
	s.Add("trung", 2, 1)
	f.at(41, 940, "nang", "chuong_ga", "o3")
	f.Label("Chọn con mái ngồi ổ")
	f.Travel("chuong_ga", "o2")
	press("Ấp trứng", 50)
	for _, k := range []scene.Btn{scene.BRight, scene.BRight, scene.BLeft, scene.BLeft} {
		f.Press(k)
		f.Wait(26)
	}
	f.Press(scene.BOk)
	f.Wait(20)
	f.Go(g.W.Me.X+26, g.W.Me.Y+20)
	f.Face(world.Left)
	f.Wait(110)

	// a coat of long ago comes back
	if n := &s.Nests[1]; n.Mom != "Mơ" {
		f.Bad = append(f.Bad, "Mơ does not sit")
	} else {
		n.Days, n.Unborn = 1, sim.Unborn{Coat: "trang", Kin: sim.Kin{Mom: "Mơ", Gran: "Bông", Dam: "hoa", Line: "hoa", Like: "Bông"}}
	}
	morning("Có nét vài đời sau mới lộ")
	g.Peek("stock:3")
	f.Wait(2)
	f.Roll()
	f.Low("Thẻ ghi tên mẹ, tên bà")
	f.Wait(190)

	// a friend lets him choose the father
	join("bo", "vang", "Gạo", 760)
	khoai := join("bo", "nau", "Khoai", 640)
	s.Beasts[4].Petted, s.Beasts[4].Brushed = true, true
	s.Bag[1] = sim.Stack{ID: "thuoc_giong", N: 1}
	f.at(44, 1000, "nang", "chuong_bo", "cua")
	f.Label("Thân với ông Nghé thì được chọn bố")
	f.Hold("thuoc_giong")
	near(g.W.Of(s.Beasts[4]))
	press("Phối giống", 60)
	for range 2 {
		f.Press(scene.BRight)
		f.Wait(34)
	}
	f.Press(scene.BOk)
	f.Wait(120)
	if s.Beasts[4].Calf == nil {
		f.Bad = append(f.Bad, "no calf is on its way")
	}

	// sold, and met again
	f.at(45, 1000, "nang", "trai_bo", "khach")
	f.Press(scene.BOk)
	f.Hush(func([]string) int { return 0 })
	f.Wait(20)
	f.Press(scene.BNext)
	f.Wait(20)
	f.Press(scene.BNext)
	f.Low("Bán rồi thì nó về ở với đàn trong làng")
	f.Wait(40)
	f.Press(scene.BRight)
	f.Wait(90)
	f.Press(scene.BOk)
	f.Wait(70)
	f.Hush(func([]string) int { return 0 })
	f.Wait(40)
	f.Cut()
	for range 4 {
		f.Press(scene.BBack)
		f.Hush(nil)
	}
	if khoai.Sold == 0 {
		f.Bad = append(f.Bad, "Khoai is not sold")
	}
	f.at(47, 1510, "nang", "xom_nghe", "trai_bo")
	f.Label("Ghé qua vẫn gặp lại")
	near(find(func(a *world.Animal) bool { return a.B == nil && strings.HasPrefix(a.Words, "Khoai") }))
	f.Press(scene.BOk)
	f.Wait(260)
}
