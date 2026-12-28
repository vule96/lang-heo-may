package sim

import (
	"slices"
	"strings"
	"testing"
)

func rested(s *State) { // a night after which the weather is fine
	s.Sleep(false)
	s.Weather, s.Tomorrow = "nang", "nang"
}

func TestHen(t *testing.T) {
	s := farm(t)
	s.Money, s.Grain = 9999, 400
	if why := s.Purchase("ga", "ri", "Mơ"); why != "" {
		t.Fatal(why)
	}
	h := s.Pet("ga")
	for range 30 {
		s.FillTrough("chuong_ga")
		s.Stroke(h)
		rested(s)
	}
	if n := len(s.Eggs); n < 28 || n > 30 {
		t.Errorf("a fed hen laid %d eggs in 30 days", n)
	}
	if h.Hearts() < 3 || s.Eggs[len(s.Eggs)-1].Q == 0 {
		t.Errorf("a month of care: %d hearts, last egg of grade %d", h.Hearts(), s.Eggs[len(s.Eggs)-1].Q)
	}
	s.Trough["chuong_ga"], s.Grain = 0, 0
	for n := 0; h.Sick == 0; n++ {
		if rested(s); n > 30 {
			t.Fatal("a starving hen never falls ill")
		}
	}
	s.Add("thuoc_thu_y", 1, 0)
	if !s.Cure(h) || h.Sick > 0 {
		t.Error("the medicine does not help")
	}
	for n := 0; len(s.Beasts) > 0; n++ {
		if rested(s); n > 60 {
			t.Fatal("a hen lives on nothing for two months")
		}
	}
}

func TestCalf(t *testing.T) {
	s := farm(t)
	s.Money, s.Fodder = 99999, 999
	s.Purchase("bo", "vang", "Nâu")
	c := s.Pet("bo")
	s.Add("thuoc_giong", 1, 0)
	if why := s.Mate(c, nil); why != "" {
		t.Fatal(why)
	}
	for range s.Of(c).Carry {
		s.Drive("chuong_bo", true)
		s.Min += 180
		s.Drive("chuong_bo", false) // grass is enough: the trough stays empty
		rested(s)
	}
	if len(s.Beasts) != 2 || s.Beasts[1].Name != "" || c.Hungry > 0 {
		t.Fatalf("after the time of a cow: %d head, hungry %d", len(s.Beasts), c.Hungry)
	}
	k := s.Beasts[1]
	for range s.Of(k).Grow + 1 {
		s.FillTrough("chuong_bo")
		rested(s)
	}
	if !s.Ready(k) {
		t.Fatal("a grown calf gives no milk")
	}
	if _, ok := s.Milk(k); !ok || s.Has("sua_bo") != 1 || s.Ready(k) {
		t.Error("milking failed")
	}
}

func TestMachine(t *testing.T) {
	s := farm(t)
	s.Money = 99999
	for _, m := range s.db.Machines {
		s.Add(m.Ore, m.N, 0)
		if why := s.Install(m); why != "" || s.Has(m.Ore) > 0 {
			t.Fatal(m.ID, why)
		}
		for from := range m.Makes {
			to, n := m.Turns(from)
			s.Add(from, 3*n+n/2, 2)
			s.Run(m)
			if s.hasOf(to, 2) != 3 || s.Has(from) != n/2 {
				t.Errorf("%s: %d of %s left, %d of %s made", m.ID, s.Has(from), from, s.Has(to), to)
			}
		}
	}
}

func TestSilk(t *testing.T) {
	s := farm(t)
	s.Trays = []Tray{{}}
	s.Add("trung_tam", 1, 0)
	s.Add("la_dau", 99, 0)
	for n := 0; s.Has("ken_tam") == 0; n++ {
		s.TrayWork(0)
		if rested(s); n > 20 {
			t.Fatal("no cocoons after three weeks")
		}
	}
	if s.Has("ken_tam") != 14 {
		t.Errorf("%d cocoons from a well-fed tray", s.Has("ken_tam"))
	}
}

func TestHoney(t *testing.T) {
	s := farm(t)
	s.Hives = []Hive{{}}
	for i := range 12 {
		s.Tiles[i] = Tile{K: Tilled, Crop: "van_tho"}
	}
	for range jarDays {
		rested(s)
	}
	if st, ok := s.Honey(0); !ok || st.ID != "mat_van_tho" || st.N != 1 {
		t.Errorf("honey after %d days: %v", jarDays, st)
	}
}

// The neighbours keep the same animals from day to day, have young of their own, never too few or too many, and not all of one coat.
func TestFlocks(t *testing.T) {
	s := farm(t)
	if len(s.Flocks) < 6 {
		t.Fatalf("only %d herds in the village", len(s.Flocks))
	}
	_, key := s.Keeper("bo")
	was := s.Flocks[key][0]
	rested(s)
	if s.Flocks[key][0] != was {
		t.Error("another cow stands there in the morning")
	}
	born, mixed := 0, 0
	for range 10 * 120 {
		before := map[string]int{}
		for k, l := range s.Flocks {
			before[k] = len(l)
		}
		s.years()
		s.Day++
		for k, l := range s.Flocks {
			_, grown, young := s.wants(k)
			old := 0
			for _, b := range l {
				if s.Grown(b) {
					old++
				}
				if b.Coat == "" {
					t.Fatalf("%s: an animal without a coat", k)
				}
			}
			if old == 0 || old > grown+guests+1 || len(l) > grown+young+guests+2 {
				t.Fatalf("day %d, %s: %d head, %d grown, the data want %d and %d", s.Day, k, len(l), old, grown, young)
			}
			born += max(0, len(l)-before[k])
		}
		if l := s.Flocks[key]; slices.ContainsFunc(l, func(b *Beast) bool { return b.Coat != l[0].Coat }) {
			mixed++
		}
	}
	if mixed < 700 {
		t.Errorf("the cows are of several coats on only %d days of ten years", mixed)
	}
	if born < 100 {
		t.Errorf("%d young in ten years", born)
	}
}

// What is sold lives on with a neighbour; a chick takes after the hen that sat on the egg, and she lays nothing meanwhile.
func TestKin(t *testing.T) {
	s := farm(t)
	s.Money, s.Grain = 99999, 900
	s.Purchase("ga", "ac", "Mơ")
	s.Purchase("ga", "trang", "Tép")
	h, eggs, hers := s.Beasts[0], 0, 0
	h.Mom = "Bông"
	for n := range 60 {
		s.Add("trung", 1, 0)
		slot := 0
		for i := range s.Bag {
			if s.Bag[i].ID == "trung" {
				slot = i
			}
		}
		if why := s.Hatch(n%Brood, slot, h); why != "" || h.Nest != n%Brood+1 || len(s.Sitters("ga")) != 1 {
			t.Fatalf("%s, nest %d, %d other hens", why, h.Nest, len(s.Sitters("ga")))
		}
		s.Eggs = nil
		for range 3 {
			s.FillTrough("chuong_ga")
			rested(s)
		}
		eggs += len(s.Eggs)
		c := s.Beasts[len(s.Beasts)-1]
		if len(s.Beasts) != 3 || c.Age != 0 || c.Mom != "Mơ" || c.Gran != "Bông" || h.Nest != 0 {
			t.Fatalf("no chick of hers: %d birds, %+v", len(s.Beasts), c)
		}
		if c.Coat == "ac" {
			hers++
		}
		c.Name = "Con"
		s.SellBeast(c.ID)
	}
	if hers < 15 {
		t.Errorf("%d chicks of 60 have their mother's coat", hers)
	}
	if eggs > 60*3 {
		t.Errorf("%d eggs in the straw: the sitting hen lays too", eggs)
	}
	_, key := s.Keeper("ga")
	known := 0
	for _, b := range s.Flocks[key] {
		if b.Name == "Con" {
			known++
		}
	}
	if known == 0 {
		t.Error("nobody sees again what he has sold")
	}
}

// A friend lets the player choose the father; a stranger does not. A calf wears its mother's or its father's coat, now and then
// one that has only run in their lines, and what does not show goes on to its own young.
func TestFathers(t *testing.T) {
	s := farm(t)
	if _, l := s.Fathers("bo"); l != nil {
		t.Error("a stranger may choose")
	}
	s.Rel("ong_nghe").Pts = 500
	_, key := s.Keeper("bo")
	s.Flocks[key] = []*Beast{{Kind: "bo", Coat: "dom", Age: 200}, {Kind: "bo", Coat: "nau", Age: 200}, {Kind: "bo", Coat: "nau", Age: 300}, {Kind: "bo", Coat: "vang", Age: 1}}
	_, l := s.Fathers("bo")
	if len(l) != 2 {
		t.Fatalf("%d to choose from", len(l))
	}
	coats, like, unseen := map[string]int{}, 0, 0
	const n = 800
	for range n {
		c := s.Join("bo", "vang", "Nâu", 200)
		c.Kin = Kin{Mom: "Vá", Dam: "dom", Line: "dom"}
		s.Add("thuoc_giong", 1, 0)
		if why := s.Mate(c, l[1]); why != "" || c.Calf == nil {
			t.Fatal(why)
		}
		c.Due = 1
		s.tend()
		b := s.Beasts[len(s.Beasts)-1]
		if coats[b.Coat]++; b.Mom != "Nâu" || b.Gran != "Vá" || b.Dam != "vang" || c.Calf != nil {
			t.Fatalf("%+v", b)
		}
		if b.Like != "" {
			like++
		}
		if (b.Coat == "dom") != (b.Like == "Vá") || (b.Like != "") != strings.Contains(s.News[len(s.News)-1].Text, "giống hệt bà nó, con Vá") {
			t.Fatalf("%+v: %s", b.Kin, s.News[len(s.News)-1].Text)
		}
		if b.Line == "dom" {
			unseen++
		}
		s.Beasts, s.Day = nil, s.Day+1
	}
	for c, want := range map[string]int{"vang": n * 3 / 8, "nau": n / 2, "dom": n / 8} {
		if got := coats[c]; got < want*3/4 || got > want*5/4 {
			t.Errorf("%d calves of %d are %s, about %d were to be", got, n, c, want)
		}
	}
	if like != coats["dom"] || unseen < n/12 || unseen > n/6 {
		t.Errorf("%d like their grandmother, %d carry her coat unseen", like, unseen)
	}
}

// Every dog and cat of the village can become the friend of the player's own; then there are young ones, one of them his very
// picture, and he may keep one. A third of a kind there never is.
func TestLitters(t *testing.T) {
	seen := map[string]bool{}
	for i := range farm(t).db.Residents {
		s := farm(t)
		r := &s.db.Residents[i]
		if r.Name == "" {
			continue
		}
		if seen[r.Name] {
			t.Errorf("two are called %s", r.Name)
		}
		seen[r.Name] = true
		k := s.db.Kinds[r.Kind]
		small := s.Join(r.Kind, k.CoatL[0], "Bé", 2)
		small.Pts = 900
		for range 5 {
			s.Romp(r, small)
			s.Day++
		}
		if len(s.Litters) > 0 {
			t.Fatalf("%s: young ones of a young one", r.Name)
		}
		s.Beasts = nil
		b := s.Join(r.Kind, k.CoatL[i%len(k.CoatL)], "Ki", 90)
		b.Pts = 100 * liking
		s.Count["choi:"+r.Name] = 0
		for n := 1; n <= romps; n++ {
			if got := s.Romp(r, b); got != n || s.Romp(r, b) != n || (len(s.Litters) > 0) != (n == romps) {
				t.Fatalf("%s: they have met on %d days, not %d, %d litters", r.Name, got, n, len(s.Litters))
			}
			s.Day++
		}
		l := s.Expecting(r.Kind)
		if l.Here(s) || l.Host != r.Owner || l.Dad() != "Ki" || len(l.Pups) < 3 || !slices.ContainsFunc(l.Pups, func(u Unborn) bool { return u.Coat == b.Coat }) {
			t.Fatalf("%+v", l)
		}
		for !l.Here(s) {
			s.tend()
			s.Day++
		}
		n, coat := len(l.Pups), l.Pups[1].Coat
		c := s.Keep(l, 1, "Tí")
		if c.Coat != coat || c.Mom != r.Name || c.Dad != "Ki" || c.Age != 0 || len(l.Pups) != n-1 || s.Own(r.Kind) != 2 {
			t.Fatalf("%+v, %d left of %d", c, len(l.Pups), n)
		}
		for range suckle {
			s.tend()
			s.Day++
		}
		for range 9 {
			s.Romp(r, b)
			s.Day++
		}
		if len(s.Litters) > 0 {
			t.Errorf("%s: a third one is on its way", r.Name)
		}
	}
	if len(seen) != 11 {
		t.Errorf("%d dogs and cats with a name", len(seen))
	}
}

// A second horse lodges elsewhere: it eats nothing of the farm's and forgets nobody. One of the two is at home at a time.
func TestTwoHorses(t *testing.T) {
	s := farm(t)
	s.Count["xay:chuong_ngua"] = 1
	a := s.Join("ngua", "den", "Gió", 200)
	a.Pts = 500
	if !s.Pairs(a) {
		t.Fatal("no foal for him")
	}
	s.Breed(a, &Beast{Kind: "ngua", Coat: "trang", Name: "Mây"}, "ong_nghe", 40, 90)
	l := s.Expecting("ngua")
	if s.Pairs(a) || len(l.Pups) != 1 || l.Host != "ong_nghe" {
		t.Fatalf("%+v", l)
	}
	for !l.Here(s) {
		s.Trough["chuong_ngua"] = 2
		s.tend()
		s.Day++
	}
	s.Day += 3
	b := s.Keep(l, 0, "Chớp")
	if !b.Away || b.Age != 3 || b.Mom != "Mây" || b.Dad != "Gió" || len(s.Litters) != 0 || len(s.Herd("chuong_ngua")) != 1 || s.Pet("ngua") != a || s.Pairs(a) {
		t.Fatalf("%+v", b)
	}
	pts := b.Pts
	for range 9 {
		s.Trough["chuong_ngua"] = 1 // enough for one
		s.tend()
		s.Day++
	}
	if a.Hungry+b.Hungry > 0 || b.Pts != pts || b.Age != 12 {
		t.Errorf("home %+v, away %+v", a, b)
	}
	s.Swap(b)
	if b.Away || !a.Away || s.Pet("ngua") != b || len(s.Herd("chuong_ngua")) != 1 {
		t.Error("they have not changed places")
	}
}
