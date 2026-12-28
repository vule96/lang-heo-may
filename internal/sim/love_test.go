package sim

import (
	"testing"
)

// Left alone, the six other couples marry one after the other, between the first summer and the end of the second.
func TestOthersMarry(t *testing.T) {
	s := farm(t)
	n, last := 0, -9
	for s.Day < 330 {
		s.Sleep(false)
		if girl := s.Wedding(); girl != "" {
			t.Logf("day %d: %s and %s", s.Day, s.Suitor(girl), girl)
			if s.Day < 150 || s.Day == last {
				t.Errorf("a wedding on day %d", s.Day)
			}
			n, last = n+1, s.Day
		}
	}
	if n != 6 {
		t.Fatalf("%d weddings", n)
	}
	if s.Spouse("man") != "phi" || s.Spouse("phi") != "man" {
		t.Error("the couple does not know about itself")
	}
	s.Rel("man").Pts = 1000
	if why := s.Propose(s.db.People["man"]); why != "khac" {
		t.Errorf("a married woman answers %q", why)
	}
}

// From the first heart to the second child.
func TestCourtshipAndFamily(t *testing.T) {
	s := farm(t)
	p := s.db.People["suong"]
	s.Rel(p.ID).Met = true
	for s.Rel(p.ID).Pts < 399 {
		s.Warm(p.ID, 50)
	}
	if s.Warm(p.ID, 500); s.Rel(p.ID).Hearts() != 3 {
		t.Fatalf("%d hearts before the first scene", s.Rel(p.ID).Hearts())
	}
	for _, h := range []string{"2", "4", "6", "8", "10"} {
		q := s.Next(p)
		if q == nil || q.ID != "suong_"+h {
			t.Fatalf("no scene for %s hearts: %v", h, q)
		}
		s.Told(q)
		s.Warm(p.ID, 200)
	}
	if why := s.Propose(p); why != "nha" {
		t.Fatalf("in a small house she says %q", why)
	}
	s.Count["nha"] = 3
	s.Add("coi_trau", 1, 0)
	if why := s.Propose(p); why != "" || s.Has("coi_trau") > 0 {
		t.Fatalf("she says %q", why)
	}
	for s.Day < s.WedDay {
		s.Sleep(false)
	}
	s.Wed()
	born := 0
	for d := 0; d < 420 && born < 2; d++ {
		s.Rel(p.ID).Talked = true
		s.Rel(p.ID).Gifted = d%5 == 0 || s.Birthday(p)
		if n := s.Anniversary(); n > 0 {
			s.Wife.Kept = n
		}
		s.Sleep(false)
		for _, m := range s.Morn {
			if m == "sinh_con" {
				born++
				t.Logf("child %d on day %d after the wedding", born, s.Day-s.Wife.Day)
			}
		}
	}
	if born != 2 || s.Wife.Mood < 90 {
		t.Fatalf("%d children, mood %d", born, s.Wife.Mood)
	}
	if s.Growth(s.Kids[0]) < Totters || s.Growth(s.Kids[1]) != Cradle {
		t.Error("the children are of the wrong size")
	}
	for d := 0; d < 40 && s.Wife.Gone == 0; d++ { // nobody speaks to her
		s.Sleep(false)
	}
	if s.Wife.Gone == 0 {
		t.Fatal("she puts up with everything")
	}
	if s.Reconcile(50); !s.AtHome() || s.Wife.Mood != 50 {
		t.Error("she does not come back")
	}
}

// Every girl can be won by going where she is: a year of being kind, walking into her scenes when they are due.
func TestEveryGirlCanBeWon(t *testing.T) {
	for _, p := range farm(t).db.Folk {
		if !p.Love || p.Kind == "than" { // the lady of the spring has seven tasks instead of scenes
			continue
		}
		s := farm(t)
		s.Count["nha"] = 2
		s.Rel(p.ID).Met = true
		for s.Day < 200 && s.Propose(p) != "" {
			s.Warm(p.ID, 60)
			for m := range s.db.Maps {
				for s.Min = Morning; s.Min < PassOut; s.Min += 30 {
					if q := s.Story(m); q != nil && q.Who == p.ID && q.Suitor == "" {
						if q.ID == p.Scene(q.Need) && s.Next(p) != q {
							t.Errorf("%s: the book does not know of %s", p.ID, q.ID)
						}
						s.Told(q)
					}
				}
			}
			s.Min = 20 * 60
			s.Sleep(false)
		}
		if s.Fiancee != p.ID {
			t.Errorf("%s stays at %d hearts: %s", p.ID, s.Rel(p.ID).Hearts(), s.Propose(p))
		}
		t.Log(p.ID, s.Day)
	}
}

func TestFavoursAndWorks(t *testing.T) {
	s := farm(t)
	for _, p := range s.db.Folk {
		s.Rel(p.ID).Met, s.Rel(p.ID).Pts = true, 500
	}
	things, parcels := 0, 0
	for s.Day < 120 {
		s.Sleep(false)
		for len(s.Board) > 0 {
			f := s.db.Favour[s.Board[0].ID]
			if !s.Lives(s.db.People[f.Who]) {
				t.Fatalf("%s does not live here yet", f.Who)
			}
			if why := s.Accept(0); why != "" {
				t.Fatal(why)
			}
			who := f.To
			if who == "" {
				who = f.Who
				s.Add(f.Item, f.N, 1)
				things++
			} else {
				parcels++
			}
			money := s.Money
			a, g := s.Owed(who)
			if a == nil || g != f {
				t.Fatalf("%s: nothing owed", f.ID)
			}
			s.Settle(a, f)
			if s.Money != money+f.Pay || len(s.Taken) != 0 || s.Has("goi_do") > 0 {
				t.Fatalf("%s: badly settled", f.ID)
			}
			for k := 5; k < len(s.Bag); k++ {
				s.Bag[k] = Stack{}
			}
		}
	}
	if things < 30 || parcels < 4 {
		t.Errorf("only %d things and %d parcels in a year", things, parcels)
	}
	p := s.db.Publics[0]
	s.Money = 1e6
	for range 5 {
		s.Store(s.Chest, "go", 99, 0)
		s.Store(s.Chest, "da", 99, 0)
	}
	for _, k := range []string{"go", "da", "tien"} {
		s.Donate(p, k, 1<<30)
	}
	if s.Public == nil {
		t.Fatal("everything is there and nobody works")
	}
	for range p.Days {
		s.Sleep(false)
	}
	if !s.Stands(p.ID) || !s.Lives(s.db.People["ba_dau"]) {
		t.Error("the bridge does not stand")
	}
}

// Three of the little folk water, reap and look after the barn while the farmer is away.
func TestLittleFolkWork(t *testing.T) {
	s := farm(t)
	s.Money = 10000
	for i := range s.Tiles {
		s.Tiles[i] = Tile{}
		if i%FieldW < 10 && i/FieldW < 6 {
			s.Tiles[i] = Tile{K: Tilled, Crop: "cu_cai", Age: i % 4 / 3 * 50}
		}
	}
	s.Join("bo", "vang", "Bông", 60)
	s.Fodder = 40
	s.Engage("thoc", "tuoi", 3)
	s.Engage("ke", "gat", 3)
	s.Engage("me", "chan", 3)
	s.Sleep(false)
	for i := range s.Tiles {
		s.Tiles[i].Wet = false
	}
	ripe := func() (n int) {
		for i := range s.Tiles {
			if s.Tiles[i].Ripe {
				n++
			}
		}
		return
	}
	was := ripe()
	for s.Clock() < CrewTo {
		s.Tick(1)
	}
	wet := 0
	for i := range s.Tiles {
		if s.Tiles[i].Wet {
			wet++
		}
	}
	t.Logf("watered %d, reaped %d of %d, bin %v", wet, was-ripe(), was, s.Bin)
	if wet < 30 || was-ripe() < 8 || !s.Beasts[0].Petted || s.Skill("thoc", "tuoi") == 0 {
		t.Error("they have been lazy")
	}
}
