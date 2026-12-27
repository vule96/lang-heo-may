package sim

import (
	"heomay"
	"heomay/internal/data"
	"testing"
)

func farm(t *testing.T) *State {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	return New(db, "Thử", "Heo May", 7)
}

func TestTurnipsFromSeedToMoney(t *testing.T) {
	s := farm(t)
	f, x, y := s.Plot("nong_trai"), FieldX+14, FieldY+2
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			s.At(x+i, y+j).K = Bare
			s.Swing(f, "cuoc", 0, x+i, y+j, 0, 1)
		}
	}
	if n, why := s.Sow(f, "cu_cai", x, y); n != 9 {
		t.Fatal(n, why)
	}
	if n, why := s.Sow(f, "ca_chua", x, y); n != 0 || why == "" {
		t.Fatal("tomatoes in spring")
	}
	for d := 0; d < 5; d++ {
		s.Water = 20
		for j := -1; j <= 1; j++ {
			for i := -1; i <= 1; i++ {
				s.Swing(f, "binh_tuoi", 0, x+i, y+j, 0, 1)
			}
		}
		s.Sleep(false)
	}
	got := 0
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			if _, ok := s.Pick(f, x+i, y+j); ok {
				got++
			}
		}
	}
	if got != 9 {
		t.Fatalf("picked %d of 9 after five watered days", got)
	}
	m := s.Money
	for k, b := range s.Bag {
		if b.ID == "cu_cai" {
			s.Bin = append(s.Bin, b)
			s.Bag[k] = Stack{}
		}
	}
	if paid := s.Ship(); paid < 180 || s.Money != m+paid {
		t.Fatal("paid", paid)
	}
}

func TestSeasonKillsAndSaveSurvives(t *testing.T) {
	s := farm(t)
	c := s.At(FieldX, FieldY)
	*c = Tile{K: Tilled, Crop: "cu_cai"}
	s.Day = DaysInSeason - 1
	s.Rel("man").Pts = 250
	s.Sleep(false)
	if !c.Dead || s.Season() != 1 {
		t.Fatal("spring turnip alive in summer")
	}
	dir := t.TempDir()
	if err := s.Save(dir, 3); err != nil {
		t.Fatal(err)
	}
	q, err := Load(s.db, dir, 3)
	if err != nil || q.Day != s.Day || q.Rel("man").Hearts() != 2 || !q.At(FieldX, FieldY).Dead {
		t.Fatal(err, q)
	}
	if l := List(s.db, dir); !l[3].Used || l[0].Used {
		t.Fatal("slot list")
	}
}

func TestBagLimits(t *testing.T) {
	s := farm(t)
	room := s.Room("go", 0)
	if left := s.Add("go", room+5, 0); left != 5 || s.Has("go") != room {
		t.Fatal(left, room)
	}
	if s.Take("go", room+1) || !s.Take("go", room) {
		t.Fatal("take")
	}
}
