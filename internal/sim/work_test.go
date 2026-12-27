package sim

import (
	"heomay/internal/data"
	"testing"
)

func TestSmithAndChargedStrokes(t *testing.T) {
	s := farm(t)
	if s.Upgrade("cuoc") == "" {
		t.Fatal("upgrade without ore")
	}
	s.Money = 5000
	s.Add("quang_dong", 5, 0)
	if why := s.Upgrade("cuoc"); why != "" || s.Has("cuoc") != 0 || s.Money != 4000 {
		t.Fatal(why, s.Money)
	}
	if _, ok := s.Fetch(); ok {
		t.Fatal("ready at once")
	}
	s.Sleep(false)
	s.Sleep(false)
	if i, ok := s.Fetch(); !ok || i.Name != "Cuốc đồng" || s.Reach("cuoc") != 1 {
		t.Fatal(i, ok)
	}
	f := s.Plot("nong_trai")
	for i := range f.T {
		f.T[i] = Tile{}
	}
	for level, want := range []int{1, 3, 6, 9, 25, 49} {
		if n := len(Area(level, 0, 0, 0, 1)); n != want {
			t.Errorf("level %d covers %d tiles, want %d", level, n, want)
		}
	}
	if w := s.Swing(f, "cuoc", 1, FieldX+3, FieldY+3, 1, 0); len(w.Cells) != 3 || f.At(FieldX+5, FieldY+3).K != Tilled {
		t.Fatal(w)
	}
}

func TestCurseIsWorkedOff(t *testing.T) {
	s := farm(t)
	s.Curse("bua")
	if _, left := s.Bless(); left != Atone {
		t.Fatal(left)
	}
	for i := 0; i < Atone; i++ {
		s.Stam, s.Tired = 100, 0
		s.Swing(s.Plot("nong_trai"), "bua", 0, FieldX, FieldY, 0, 1)
	}
	if x, left := s.Bless(); x != "bua" || left != 0 || s.Tools["bua"] != data.Holy {
		t.Fatal(x, left)
	}
}

// Every storey of both mines has a way down that feet and hoe can reach without a hammer.
func TestMinesCanAlwaysBeWalked(t *testing.T) {
	s := farm(t)
	for id, m := range s.db.Mines {
		ore := map[string]int{}
		for n := 1; n <= m.Floors*4; n++ {
			s.Seed, s.floors = uint64(n/m.Floors), nil
			f := s.Floor(id, 1+n%m.Floors)
			n := f.N
			seen, q := map[[2]int]bool{{f.X, f.Y}: true}, [][2]int{{f.X, f.Y}}
			found := f.Bottom
			for len(q) > 0 {
				c := q[0]
				q = q[1:]
				if f.At(c[0], c[1]).Item == "@thang" {
					found = true
				}
				for _, d := range [4][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
					p := [2]int{c[0] + d[0], c[1] + d[1]}
					if k := f.At(p[0], p[1]); k != nil && k.K != Wall && !seen[p] && k.K != HardRock && k.K != GreatRock && k.K != Lift && k.K != ShutChest {
						seen[p] = true
						q = append(q, p)
					}
				}
			}
			if !found {
				t.Errorf("%s %d: the way down is walled in", id, n)
			}
			for _, c := range f.Cells {
				ore[c.Item]++
			}
		}
		for _, l := range m.Ore {
			if ore[l.ID] == 0 {
				t.Errorf("%s has no %s", id, l.ID)
			}
		}
	}
}

func TestEveryFishBitesSomewhere(t *testing.T) {
	s := farm(t)
	s.Tools["can_cau"] = data.Best
	got := map[string]int{}
	for day := 0; day < 120; day++ {
		s.Day = day
		for _, w := range []string{"nang", "mua"} {
			s.Weather = w
			for h := 6; h < 26; h += 2 {
				s.Min = float64(h * 60)
				for _, p := range []string{"song", "ho", "ao", "thac", "bien"} {
					for i := 0; i < 4; i++ {
						c := s.Bite(p, 5)
						got[c.ID]++
						if c.Fish != nil && (c.Cm < c.Fish.Size[0] || c.Cm > c.Fish.Size[1]) {
							t.Fatal(c)
						}
					}
				}
			}
		}
	}
	for _, f := range s.db.FishL {
		if got[f.ID] == 0 {
			t.Errorf("nobody ever catches %s", f.ID)
		}
	}
}

func TestEveryDishCanBeCookedAndFoundByTrying(t *testing.T) {
	s := farm(t)
	s.Count["nha"], s.Count["bep:chao"], s.Count["bep:lo"], s.Count["bep:xay"] = 1, 1, 1, 1
	for _, d := range s.db.Dishes {
		for i := range s.Bag {
			s.Bag[i] = Stack{}
		}
		if _, why := s.Cook(d); why == "" {
			t.Fatal(d.ID, "out of nothing")
		}
		stock := func() (l []string) {
			for _, n := range d.Order {
				id := s.db.Fits(n)[0]
				s.Fridge[0], s.Fridge[1] = Stack{}, Stack{}
				s.Add(id, d.Needs[n], 0)
				for i := 0; i < d.Needs[n]; i++ {
					l = append(l, id)
				}
			}
			return l
		}
		stock()
		if st, why := s.Cook(d); why != "" || st.ID != d.ID || s.Has(d.ID) != 1 {
			t.Error(d.ID, why)
		}
		if q := s.Try(append([]string(nil), d.Tools...), stock()); q == nil || q.ID != d.ID {
			t.Errorf("trying for %s made %v", d.ID, q)
		}
	}
	if s.Try([]string{"noi"}, []string{"go"}) != nil || s.Has("mon_hong") != 1 {
		t.Error("boiled wood is a dish")
	}
}

func TestCarpentersAndJars(t *testing.T) {
	s := farm(t)
	p := s.Offers()[0]
	if s.Hire(p) == "" {
		t.Fatal("built for nothing")
	}
	s.Money = 9000
	s.Add("go", p.Wood, 0)
	if why := s.Hire(p); why != "" {
		t.Fatal(why)
	}
	for i := 0; i < p.Days; i++ {
		if s.Count["nha"] != 0 {
			t.Fatal("too early")
		}
		s.Sleep(false)
	}
	if s.Count["nha"] != 1 || s.Built != "nha2" || !s.Kitchen("noi") || s.Kitchen("lo") {
		t.Fatal(s.Count["nha"], s.Built)
	}
	s.Add("dau_tay", 9, 0)
	for _, b := range s.db.Brews {
		if b.To == "mut_dau" && s.Fill(&s.Jars[0], b) != 9 {
			t.Fatal("jar")
		}
	}
	if st := s.Empty(&s.Jars[0]); st.N != 0 {
		t.Fatal("jam in no time")
	}
	for i := 0; i < 14; i++ {
		s.Sleep(false)
	}
	if st := s.Empty(&s.Jars[0]); st.N != 9 || st.Q != 2 || s.Jars[0].N != 0 {
		t.Fatal(st)
	}
}

func TestPondBreedsWhenFed(t *testing.T) {
	s := farm(t)
	s.Add("ca_chep", 4, 0)
	s.Add("cam_ca", 10, 0)
	slot := func(id string) int {
		for k, b := range s.Bag {
			if b.ID == id {
				return k
			}
		}
		return -1
	}
	for i := 0; i < 4; i++ {
		if why := s.Release(slot("ca_chep")); why != "" {
			t.Fatal(why)
		}
	}
	for i := 0; i < 10; i++ {
		s.Feed(slot("cam_ca"))
	}
	for i := 0; i < 12; i++ {
		s.Sleep(false)
	}
	if n := s.InPond(); n <= 4 || n > s.PondSize() {
		t.Fatal(n)
	}
}

func TestThingsLieAboutInEverySeason(t *testing.T) {
	s := farm(t)
	seen := map[string]bool{}
	for d := 0; d < 240; d++ {
		s.Day = d
		s.Weather = map[bool]string{true: "mua", false: "nang"}[d%3 == 0]
		s.scatter()
		if len(s.Finds) < 25 {
			t.Fatalf("day %d: only %d things", d, len(s.Finds))
		}
		for _, f := range s.Finds {
			seen[f.ID] = true
		}
	}
	for _, f := range s.db.Forage {
		if !seen[f.ID] {
			t.Errorf("%s never grows", f.ID)
		}
	}
}

// Everything that comes with the house must find its place, whatever the order of building, and leave the ways free.
func TestRooms(t *testing.T) {
	db := farm(t).db
	project := func(id string) *data.Project {
		for _, p := range db.Projects {
			if p.ID == id {
				return p
			}
		}
		t.Fatal(id)
		return nil
	}
	for _, order := range [][]string{{"nha2", "nha3", "nha4", "phong_tam"}, {"nha2", "phong_tam", "nha3", "nha4"}} {
		s := New(db, "Vũ", "Thử", 1)
		for _, id := range append([]string{"nha1"}, order...) {
			if id != "nha1" {
				s.Raise(project(id))
			}
			for i, p := range s.Rooms {
				if p.Out {
					t.Errorf("%v: after %s the %s stays outside: %s", order, id, p.ID, s.CanStand(db.Furn[p.ID], p.X, p.Y, i))
				}
			}
		}
		if why := s.Put(1, 40, 64); why == "" {
			t.Error("a table stands in the wall")
		}
	}
	s := New(db, "Vũ", "Thử", 1)
	s.Rooms = nil
	n := 0
	for x := 12; x < 176; x += 26 { // stools across the whole room must be refused before they shut the way
		s.Rooms = append(s.Rooms, Placed{ID: "ban_vua", Out: true})
		if s.Put(len(s.Rooms)-1, x, 120) != "" {
			n++
		}
	}
	if n == 0 {
		t.Error("a wall of tables shuts the player off from his bed")
	}
}

// The woods keep their stumps out of everybody's way, give wood for blows, and grow back.
func TestWoods(t *testing.T) {
	s := farm(t)
	full := len(s.Logs)
	if full < 20 {
		t.Fatalf("only %d stumps and rocks", full)
	}
	s.Tools["riu"], s.Tools["bua"] = data.Gold, data.Gold
	for len(s.Logs) > 0 {
		l := s.Logs[0]
		s.Stam = 100
		w := Work{}
		for i := 0; i < 12 && len(w.Give) == 0; i++ {
			w = s.Swing(Woods{l.Map}, l.Tool(), 0, l.X, l.Y, 0, 1)
		}
		if len(w.Give) == 0 {
			t.Fatalf("%v does not break", l)
		}
	}
	for range 40 {
		s.Sleep(false)
	}
	if len(s.Logs) < full {
		t.Errorf("%d of %d grew back", len(s.Logs), full)
	}
}
