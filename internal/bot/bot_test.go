package bot

import (
	"heomay"
	"heomay/internal/data"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"math/rand/v2"
	"os"
	"path/filepath"
	"testing"
)

func game(t *testing.T) *scene.Game {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	a, err := scene.LoadArt(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	g := scene.NewGame(db, a, scene.Mute{}, t.TempDir())
	g.Set.Words = 2
	return g
}

// A season of honest work must earn money and meet no dead end.
func TestSeason(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 5)
	f := NewFarmer(New(g), 6)
	f.Hush(nil)
	for range sim.DaysInSeason {
		f.Day()
	}
	for _, b := range f.Bad {
		t.Error(b)
	}
	if g.S.Day != sim.DaysInSeason || g.S.Earned < 2500 || g.S.Count["met"] < 20 {
		t.Errorf("day %d, earned %d, met %d", g.S.Day, g.S.Earned, g.S.Count["met"])
	}
	s, err := sim.Load(g.DB, g.Dir, 0) // the farm on the disk is the farm in the game
	if err != nil || s.Money != g.S.Money || s.Day != g.S.Day || len(s.Tiles) != len(g.S.Tiles) {
		t.Errorf("the save differs: %v", err)
	}
}

// A year of mining, fishing, gathering and building must bring better tools and a bigger house.
func TestWorker(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 2)
	f := NewFarmer(New(g), 3)
	f.Worker = true
	f.Hush(nil)
	for range sim.DaysInSeason * 4 {
		f.Day()
	}
	for _, b := range f.Bad {
		t.Error(b)
	}
	s := g.S
	if s.Tools["bua"] < 1 || s.Count["nha"] < 1 || s.Count["cau"] < 50 || s.Count["hai"] < 100 || s.Count["sau:mo_thac"] < 5 {
		t.Errorf("tools %v, house %d, %d fish, %d things found, floor %d", s.Tools, s.Count["nha"], s.Count["cau"], s.Count["hai"], s.Count["sau:mo_thac"])
	}
}

// A farm saved by any earlier version opens, and its owner can go on with everything new.
func TestOldSaves(t *testing.T) {
	old, _ := filepath.Glob("testdata/ban_*.json.gz")
	if len(old) == 0 {
		t.Fatal("no old saves")
	}
	for _, p := range old {
		g := game(t)
		b, err := os.ReadFile(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(g.Dir, "luu1.json.gz"), b, 0o644); err != nil {
			t.Fatal(err)
		}
		s, err := sim.Load(g.DB, g.Dir, 0)
		if err != nil {
			t.Fatal(p, err)
		}
		day, earned := s.Day, s.Earned
		g.Farm(s)
		g.Peek("play")
		f := NewFarmer(New(g), 3)
		f.Worker = true
		f.Hush(nil)
		for range 60 {
			f.Day()
		}
		for _, b := range f.Bad {
			t.Error(p, b)
		}
		if g.S.Day != day+60 || g.S.Earned <= earned || g.S.Count["cau"] == 0 || g.S.Count["sau:mo_thac"] == 0 {
			t.Errorf("%s: day %d, earned %d, %v", p, g.S.Day, g.S.Earned-earned, g.S.Count)
		}
	}
}

// The stove: a known dish from the book, then a new one found by trying.
func TestStove(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 2)
	b := New(g)
	b.Hush(nil)
	s := g.S
	for _, p := range g.DB.Projects {
		if p.ID == "nha2" {
			s.Raise(p)
		}
	}
	s.Add("gao", 2, 0)
	s.Add("gia_vi", 1, 0)
	had := s.Has("com_nam")
	g.Peek("play")
	if !b.Travel(s.House(), "bep") {
		t.Fatal(b.Bad)
	}
	b.Press(scene.BOk)
	b.Press(scene.BOk)
	b.Wait(90)
	b.Press(scene.BOk)
	if s.Has("com_nam") != had+1 || s.Has("gao") != 1 {
		t.Fatalf("no rice ball: %v", s.Bag[:10])
	}
	b.Press(scene.BNext) // the other tab: everything there is goes into the pot
	b.do(scene.Input{Slot: 1})
	b.do(scene.Input{})
	for range 2 {
		b.Press(scene.BOk)
		b.Press(scene.BRight)
	}
	for i := 0; i < 9 && g.Look().Cur < 200; i++ {
		b.Press(scene.BRight)
	}
	b.Press(scene.BDown)
	b.Press(scene.BOk)
	b.Wait(90)
	if s.Has("gao")+s.Has("gia_vi") != 0 || s.Has("mon_hong") != 1 {
		t.Fatalf("the pot did not take what was put in: %v, %+v", s.Bag[:10], g.Look())
	}
}

// A monkey presses anything, in any weather, on any map. Nothing may panic.
func TestMonkey(t *testing.T) {
	g := game(t)
	r := rand.New(rand.NewPCG(3, 14))
	var maps []string
	for id := range g.W.Maps {
		maps = append(maps, id)
	}
	for round := range 60 {
		if round%6 == 0 {
			g.Begin("Khỉ", "Chuối", round/6, uint64(round))
			g.S.Money = 90000
			if round >= 24 { // a farm with everything on it
				for _, p := range g.DB.Projects {
					if !p.Given {
						g.S.Raise(p)
					}
				}
				for k := range g.S.Tools {
					g.S.Tools[k] = r.IntN(7)
				}
				for _, id := range []string{"can_cau", "vot", "chai_thu", "cam_ca", "ca_chep", "gao", "quang_dong", "nam_do"} {
					g.S.Add(id, 9, 0)
				}
				g.S.Tools["can_cau"] = r.IntN(5)
				g.S.Job = &sim.Job{ID: "nha_kinh", End: 400}
			}
		}
		g.S.Day = r.IntN(360)
		g.S.Weather = [5]string{"nang", "mua", "bao", "tuyet", "bao_tuyet"}[r.IntN(5)]
		g.S.Min = float64(360 + r.IntN(1200))
		g.W.Place(maps[r.IntN(len(maps))], "cua")
		g.W.Morning()
		if round%5 == 3 {
			g.W.Enter(g.S.Descend([2]string{"mo_thac", "mo_ho"}[r.IntN(2)], 1+r.IntN(100)))
		}
		if round >= 24 && round%5 == 1 {
			g.W.Place(g.S.House(), [4]string{"bep", "ruong", "tu_lanh", "giuong"}[r.IntN(4)])
		}
		held := scene.Btn(0)
		for i := range 1500 {
			if i%7 == 0 {
				held = 0
				if r.IntN(3) > 0 {
					held = 1 << r.IntN(16)
				}
			}
			in := scene.Input{Held: held, MX: r.IntN(640), MY: r.IntN(360), Moved: r.IntN(9) == 0, Pad: round%2 == 0}
			if r.IntN(25) == 0 {
				in.Click, in.Moved, in.Held = true, true, held|scene.BOk
			}
			if r.IntN(40) == 0 {
				in.Slot = 1 + r.IntN(8)
			}
			if r.IntN(60) == 0 {
				in.Text = []rune("ố")
			}
			g.Update(in)
			if i%5 == 0 {
				g.Draw()
			}
			if g.Quit {
				g.Quit = false
			}
		}
	}
}
