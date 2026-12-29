package sim

import (
	"heomay"
	"heomay/internal/data"
	"strings"
	"testing"
)

// Forty farms of three years: every event must come sooner or later, and neither too often nor too seldom.
func TestOmensCome(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	met, all := map[string]int{}, 0
	const farms, days = 60, 360
	for seed := range farms {
		s := New(db, "Vũ", "Heo May", uint64(seed+1))
		s.Money, s.Fodder = 20000, 100
		for _, p := range db.Folk {
			s.Rel(p.ID).Met, s.Rel(p.ID).Pts = true, 300
		}
		for _, k := range []string{"ga", "ga", "bo", "cuu"} {
			s.Join(k, "", k, 60)
		}
		if seed%2 == 0 {
			s.Join("cho", "", "Vện", 60)
		}
		s.Count["sau:mo_thac"], s.Count["cuoc"] = 10, 1 // he has been down the mine, and has bet on an elder
		if seed%4 == 0 {                                // some have found most of the old stone
			for _, i := range []string{"6", "2", "3", "4", "5", "7"} {
				s.Do("manh", i)
			}
		}
		for i := range 3 {
			s.Laws = append(s.Laws, &Law{ID: db.CustomL[(seed+i*5)%len(db.CustomL)].ID})
		}
		for range days {
			for i := range s.Tiles { // whatever the storms and the seasons do, there is something in the field
				if i%5 == 0 && s.Season() < 3 {
					s.Tiles[i] = Tile{K: Tilled, Crop: "khoai_lang", Age: 1}
				}
			}
			s.Money = max(s.Money, 5000)
			for _, b := range s.Beasts {
				b.Ate, b.Hungry, b.Sick = true, 0, 0
			}
			s.Sleep(false)
			begin := func(id string) {
				o := db.Omen[id]
				s.Begin(o)
				play(s, id)
				if o.Weight > 0 {
					met[id]++
					all++
				}
			}
			for _, m := range s.Morn {
				if id, ok := strings.CutPrefix(m, "chuyen:"); ok {
					begin(id)
				}
			}
			if o := db.Omen[s.Omen]; o != nil {
				begin(s.Omen)
			}
		}
	}
	for _, o := range db.OmenL {
		if o.Weight > 0 {
			t.Logf("%-14s %3d", o.ID, met[o.ID])
			if met[o.ID] == 0 {
				t.Errorf("%s never comes", o.ID)
			}
		}
	}
	if n := all / farms; n < 25 || n > 60 {
		t.Errorf("%d events in three years", n)
	}
	t.Logf("%.1f events for a farm in three years", float64(all)/farms)
}

// What an event leaves behind: a price for some days, an order that is paid better, an animal that is lost and found.
func TestDeeds(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	s := New(db, "Vũ", "Heo May", 5)
	s.Do("gia", "cu_cai", "200", "3")
	if got, want := s.Price("cu_cai", 0), db.Items["cu_cai"].Price*2; got != want {
		t.Errorf("a turnip fetches %d, not %d", got, want)
	}
	s.Do("gia", "=", "50", "3")
	if got, want := s.Price("cu_cai", 0), db.Items["cu_cai"].Price/2; got != want || len(s.Trends) != 1 {
		t.Errorf("then a turnip fetches %d, not %d", got, want)
	}
	s.Trends = nil
	s.Bulk = &Bulk{"cu_cai", 5, s.Day + 4, 220}
	s.Bin = []Stack{{"cu_cai", 8, 0}}
	p := db.Items["cu_cai"].Price
	if got, want := s.Ship(), 8*p+5*p*120/100; got != want || s.Bulk != nil || len(s.Later) != 1 {
		t.Errorf("the order brought %d, not %d; left over: %v, %v", got, want, s.Bulk, s.Later)
	}
	s.Join("bo", "", "Vàng", 60)
	if s.Do("lac"); s.Lost == nil || len(s.Beasts) != 0 {
		t.Fatal("nobody is lost")
	}
	if s.Do("tim_thay", "50"); s.Lost != nil || len(s.Beasts) != 1 || s.Beasts[0].Pts < 50 {
		t.Error("nobody is found")
	}
	for name := range deeds { // none may stumble on an empty farm
		New(db, "Vũ", "Heo May", 5).Do(name, "1", "2", "3")
	}
}
