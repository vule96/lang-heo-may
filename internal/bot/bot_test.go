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

// Barns full to the last place: the herdsman gets to every corner and sees to everybody, day after day.
func TestHerdsman(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 4)
	s := g.S
	s.Count["bo_chi_dan"] = 1
	for i, kind := range []string{"ga", "ga", "ga", "ga", "vit", "vit", "vit", "vit", "bo", "bo", "bo", "de", "de", "cuu", "cuu", "trau"} {
		k := g.DB.Kinds[kind]
		s.Join(kind, k.CoatL[i%len(k.CoatL)], k.Names[i%len(k.Names)], k.Grow)
	}
	for _, m := range g.DB.Machines {
		s.Count["co:"+m.ID] = 1
	}
	for _, id := range []string{"ban_chai", "binh_sua", "keo_xen"} {
		s.Count["co:"+id] = 1
	}
	s.Grain, s.Fodder = 900, 900
	g.W.Morning()
	f := NewFarmer(New(g), 0)
	f.Hush(nil)
	for d := range 24 {
		for g.S.Tomorrow == "bao" { // no storms: they are another test's business
			g.S.Tomorrow = "nang"
		}
		f.Hush(nil)
		f.chores()
		for _, b := range s.Beasts {
			if !b.Petted {
				t.Errorf("day %d: nobody stroked %s the %s", d, b.Name, b.Kind)
			}
		}
		f.Travel("nong_trai", "")
		s.Min = 17 * 60
		f.bell(false)
		f.sleep()
	}
	for _, b := range f.Bad {
		t.Error(b)
	}
	if s.Count["may:pho_mai"] < 50 || s.Count["may:xot_trung"] < 60 || s.Count["may:len_cuon"] < 3 || s.Count["mat"] > 0 {
		t.Errorf("made too little: %v", s.Count)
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
				for _, k := range g.DB.KindL {
					for i := range 1 + r.IntN(4) {
						b := g.S.Join(k.ID, k.CoatL[r.IntN(len(k.CoatL))], k.Names[i], r.IntN(2*k.Grow))
						b.Pts, b.Wait, b.Sick, b.Out = r.IntN(1000), r.IntN(3), r.IntN(3)/2, r.IntN(3) == 0
					}
				}
				for _, id := range []string{"may_xot", "may_pho_mai", "may_len", "khung_cui", "ban_chai", "binh_sua", "keo_xen"} {
					g.S.Count["co:"+id] = r.IntN(2)
				}
				g.S.Hives = make([]sim.Hive, 1+r.IntN(4))
				g.S.Trays = make([]sim.Tray, 2)
				g.S.Rooms = append(g.S.Rooms, sim.Placed{ID: "nong_tam", X: 60, Y: 150}, sim.Placed{ID: "nong_tam", X: 90, Y: 170})
				for _, id := range []string{"coi", "dia", "trung", "sua_bo", "len_cuu", "ken_tam", "la_dau", "trung_tam", "thuoc_thu_y", "thuoc_giong", "banh_thuong", "bap"} {
					g.S.Add(id, 1+r.IntN(9), r.IntN(4))
				}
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
		if round >= 24 && round%5 == 2 { // among the animals: on horseback, behind the plough, in a barn
			at := g.W.Me.Map
			a := g.W.Of(g.S.Pet([2]string{"ngua", "trau"}[r.IntN(2)]))
			switch {
			case r.IntN(2) == 0:
				g.W.Place([5]string{g.S.Barn("chuong_ga"), g.S.Barn("chuong_bo"), "chuong_ngua", "nong_trai", "xom_nghe"}[r.IntN(5)], "cua")
			case a == nil: // sold, or dead of neglect
			case a.K.ID == "ngua" && g.W.Maps[at].Outdoor:
				a.Map = at
				g.W.Mount(a)
			case g.W.Maps[at].Outdoor:
				a.Map = at
				g.W.Harness(a, at == "nong_trai")
			}
			g.S.Bag[0], g.S.Bag[1] = sim.Stack{ID: "dia", N: 1}, sim.Stack{ID: "coi", N: 1}
			if d := g.W.Of(g.S.Pet("cho")); d != nil {
				d.B.Out, d.B.Age = true, 90
				g.W.Follow(d)
			}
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

// A rich farmer among his neighbours: the village builds all it can, the lodges go up, the boat sails, a wife moves in.
func TestNeighbour(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 9)
	f := NewFarmer(New(g), 2)
	f.Worker, f.Girl = true, "yen"
	f.Hush(nil)
	s := g.S
	s.Day, s.Money = 40, 2_000_000
	for _, id := range []string{"go", "da"} {
		s.Store(s.Chest, id, 99*18, 0)
	}
	for _, p := range g.DB.Folk {
		s.Rel(p.ID).Met = p.Kind == ""
	}
	g.W.Morning()
	for range 100 {
		for _, id := range []string{"go", "da"} { // the wood pile never ends
			if n := s.Stock(id); n < 800 {
				s.Store(s.Chest, id, 800-n, 0)
			}
		}
		f.Day()
	}
	for _, b := range f.Bad {
		t.Error(b)
	}
	for _, p := range g.DB.Publics {
		if !s.Stands(p.ID) {
			t.Errorf("%s is not built", p.ID)
		}
	}
	t.Logf("wife %+v, helped %d, hired %d, market %d, gigs %d, met %d, day %d, lodges %d %d %d", s.Wife, s.Count["giup"], s.Count["thue"], s.Count["ban_cho"], s.Count["lam_thue_tong"], s.Count["met"], s.Day, s.Count["xay:nghi_nui"], s.Count["xay:nghi_bien"], s.Count["xay:nghi_che"])
	if s.Wife == nil || s.Wife.ID != "yen" || s.Count["giup"] < 6 || s.Count["thue"] < 9 || s.Count["ban_cho"] < 5 || !s.Rel("ba_dau").Met || !s.Rel("chi_san").Met {
		t.Error("the farmer has been no good neighbour")
	}
}

// Sleeping in the lodge on the mountain, a storm on the wedding day, and a wife who has gone home and is fetched back.
func TestLodgeStormAndQuarrel(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 9)
	b := New(g)
	b.Hush(nil)
	s := g.S
	for _, p := range g.DB.Projects {
		s.Raise(p)
	}
	g.W.Morning()
	bed := func() {
		day := s.Day
		b.Press(scene.BOk)
		b.Hush(func([]string) int { return 0 })
		for i := 0; i < 900 && (g.Look().Screen != "play" || s.Day == day); i++ {
			b.Hush(nil)
			b.Press(scene.BOk)
			b.Wait(4)
		}
		b.Quiet()
		b.Hush(nil)
	}
	if !b.Travel("nghi_nui", "giuong") {
		t.Fatal(b.Bad)
	}
	s.Day, s.Fiancee, s.WedDay = 50, "cham", 51
	s.Rel("cham").Pts, s.Rel("cham").Met = 1000, true
	s.Tomorrow = "bao"
	bed()
	if g.W.Me.Map != "nghi_nui" || s.Wife != nil || s.WedDay != 52 {
		t.Fatalf("wakes at %s, wife %v, wedding on %d, day %d, %s", g.W.Me.Map, s.Wife, s.WedDay, s.Day, s.Weather)
	}
	if b.Travel("nui", "") || g.W.Me.Map != "nghi_nui" {
		t.Fatal("he walks out into the storm", g.W.Me.Map, s.Weather, s.Clock(), b.Bad)
	}
	b.Bad = nil
	b.Travel("nghi_nui", "giuong")
	s.Tomorrow = "nang"
	bed()
	if s.Wife == nil || s.Wife.ID != "cham" || g.W.Me.Map != s.House() || s.Clock() < 18*60 {
		t.Fatalf("wife %v, at %s, %d o'clock, day %d", s.Wife, g.W.Me.Map, s.Clock()/60, s.Day)
	}
	b.Travel(s.House(), "giuong")
	s.Wife.Gone, s.Tomorrow = s.Day, "nang"
	bed()
	for s.Clock() < 10*60 {
		b.Travel("nong_trai", "")
		b.Wait(60)
	}
	a := g.W.ByID["cham"]
	if a.Away || a.Map == s.House() || !b.Travel(a.Map, "") || !b.Greet("cham") || s.Wife.Gone > 0 {
		t.Errorf("she stays at %s: %+v %v", a.Map, s.Wife, b.Bad)
	}
}
