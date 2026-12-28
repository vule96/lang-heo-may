package main

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
)

func init() { films["lua_con"] = friends }

// friends shows what the animals have of friends of their own: an afternoon with a neighbour's dog, the puppies, the foal that
// comes of a race, and the corner of the book.
func friends(f *film) {
	g := f.G
	g.Set.Words = 1
	g.Begin("Vũ", "Heo May", 0, 7)
	s := g.S
	s.Money, s.Grain, s.Fodder = 9000, 40, 60
	for _, id := range []string{"ba_dong", "ong_nghe", "thong"} {
		s.Rel(id).Met, s.Rel(id).Pts = true, 540
	}
	want := func(ok bool, what string) {
		if !ok {
			f.Bad = append(f.Bad, what)
		}
	}
	find := func(ok func(a *world.Animal) bool) *world.Animal {
		for _, a := range g.W.Herd {
			if ok(a) {
				return a
			}
		}
		return nil
	}
	talk := func(read int) { // lets everything that is said be read
		for i := 0; i < 1500 && g.Look().Screen == "talk"; i++ {
			if g.Look().Ready {
				f.Wait(read)
				f.Press(scene.BOk)
				f.Wait(12)
			} else {
				f.Wait(1)
			}
		}
	}

	// an afternoon with a friend
	ki := s.Join("cho", "corgi", "Ki", 90)
	ki.Pts, ki.Out, ki.Petted, ki.Mom = 700, true, true, ""
	named := func(a *world.Animal) bool { return a.Of != nil && a.Of.Name == "Vện" }
	f.at(30, 930, "nang", "lang_giua", "tap_hoa")
	f.Label("Dắt chó nhà mình đi chơi với con Vện")
	f.Wait(40)
	want(f.Near(find(named)), "Vện cannot be reached")
	f.Press(scene.BOk)
	f.Wait(210)
	r := find(named).Of
	for s.Expecting("cho") == nil {
		s.Day++
		s.Romp(r, ki)
	}

	// puppies
	l := s.Expecting("cho")
	day := l.Born
	for day%7 == 6 || day%7 == 5 { // she rests on Sundays, and there is a market on Saturdays
		day++
	}
	f.at(day, 930, "nang", "lang_giua", "tap_hoa")
	f.Label("Chừng một tháng sau")
	f.Wait(60)
	if a := find(func(a *world.Animal) bool { return a.Pup }); a != nil && f.Near(a) {
		f.Press(scene.BOk)
	} else {
		want(false, "no puppy to stroke")
	}
	f.Wait(200)
	f.at(day, 1000, "nang", "tap_hoa", "khach")
	f.Label("Xin một đứa về nuôi")
	f.Wait(20)
	f.Press(scene.BOk)
	for i := 0; i < 900 && !g.Look().Ready; i++ {
		f.Wait(1)
	}
	f.Wait(70)
	f.Press(scene.BOk)
	f.Wait(40)
	want(g.Look().Screen == "litter", "no litter to choose from")
	for range 3 {
		f.Press(scene.BRight)
		f.Wait(30)
	}
	f.Press(scene.BLeft)
	f.Wait(40)
	f.Press(scene.BOk)
	f.Wait(70)
	f.Press(scene.BOk)
	f.Wait(10)
	talk(70)
	want(s.Own("cho") == 2, "no second dog")

	// the two of them
	pup := s.Beasts[len(s.Beasts)-1]
	pup.Age, pup.Out, pup.Petted, pup.Pts = 40, true, true, 400
	ki.Petted = true
	f.at(day+40, 930, "nang", "nong_trai", "xe")
	f.Label("Mỗi loài nuôi được hai con")
	f.only(200, func() { f.Travel("nong_trai", "chuong1") })

	// a race, and what comes of it
	s.Count["xay:chuong_ngua"] = 1
	gio := s.Join("ngua", "nau", "Gió", 200)
	gio.Pts = 640
	f.at(140, 930, "nang", "xom_nghe", "dua")
	f.Cut()
	g.Peek("race:2")
	f.Wait(100)
	f.Roll()
	f.Label("Ngựa nhà mình đua xong thì có bạn")
	f.Lean(scene.BRight, 330)
	s.Breed(gio, &sim.Beast{Kind: "ngua", Coat: "trang", Name: "Mây"}, "ong_nghe", 40, 90)
	born := s.Expecting("ngua").Born
	f.at(born, 930, "nang", "xom_nghe", "trai_bo")
	g.W.Me.X, g.W.Me.Y = 520, 744
	f.Label("Ngựa con ra đời ở trại ông Nghé")
	mare := find(func(a *world.Animal) bool { return a.B == nil && a.K.ID == "ngua" && !a.Young })
	want(mare != nil && f.Near(mare), "the mare cannot be reached")
	f.Press(scene.BOk)
	f.Wait(210)
	khoi := s.Keep(s.Expecting("ngua"), 0, "Khói")
	khoi.Age, khoi.Pts, khoi.Petted, khoi.Brushed = 130, 600, true, true
	f.at(born+130, 930, "nang", "xom_nghe", "trai_bo")
	a := g.W.Of(khoi)
	g.W.Me.X, g.W.Me.Y = a.X+30, a.Y+30
	f.Label("Muốn cưỡi con nào thì dắt con đó về")
	want(f.Near(a), "Khói cannot be reached")
	f.Wait(20)
	want(g.Look().Hint == "Dắt về", "the hint is "+g.Look().Hint)
	f.Press(scene.BOk)
	talk(80)
	f.Quiet()
	f.Wait(20)
	want(g.W.Ride != nil, "he does not ride")
	f.only(230, func() { f.Travel("xom_nghe", "trai_ga") })
	if g.W.Ride != nil {
		g.W.Dismount()
	}

	// the corner of the book
	for _, c := range []string{"vang", "dom", "muc", "xu"} {
		s.Notice("cho", c)
	}
	f.Cut()
	g.Peek("stock:1")
	f.Wait(2)
	f.Roll()
	f.Low("Góc nhỏ ghi những màu đã gặp")
	f.Wait(230)
}
