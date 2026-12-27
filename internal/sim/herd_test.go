package sim

import (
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
	if why := s.Mate(c); why != "" {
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
