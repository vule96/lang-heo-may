package sim

import (
	"heomay"
	"heomay/internal/data"
	"strings"
	"testing"
)

// Every ending can be reached, a title is not given twice while another is deserved, and the mayor comes by at the right mornings.
func TestVerdict(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	like := func(s *State, n, pts int, kind string) {
		for _, p := range db.Folk {
			if n > 0 && p.Kind == kind {
				s.Rel(p.ID).Met, s.Rel(p.ID).Pts = true, pts
				n--
			}
		}
	}
	fill := func(s *State, share float64) {
		for _, f := range db.Leaves {
			for i := range int(share * float64(f.Goal)) {
				s.Count[tallies[f.ID]+f.IDs[i]] = 1
			}
		}
	}
	build := func(s *State) {
		for _, p := range db.Publics {
			s.Count["lang:"+p.ID] = 1
		}
		s.Count["giup"], s.Count["lam_thue_tong"] = 30, 8
	}
	home := func(s *State) {
		s.Count["nha"], s.Wife, s.Kids = 3, &Wife{ID: "man", Mood: 80}, []*Kid{{Mum: "man"}}
		for i := range 10 {
			s.Rooms = append(s.Rooms, Placed{ID: "ghe", X: i})
		}
	}
	herd := func(s *State) {
		for range 10 {
			s.Join("bo", "", "Mực", 200).Pts = 700
		}
	}
	for end, f := range map[string]func(*State){
		"chia_tay":     func(*State) {},
		"them_nam":     func(s *State) { s.Count["pick"], s.Earned, s.Count["nha"] = 1200, 120000, 2; like(s, 12, 600, "") },
		"vua_cho":      func(s *State) { s.Earned = Rich },
		"mai_nha":      func(s *State) { home(s); herd(s) },
		"ban_cua_lang": func(s *State) { like(s, 40, 500, "") },
		"tay_san":      func(s *State) { fill(s, .8) },
		"dung_lai":     build,
		"giu_suoi":     func(s *State) { like(s, 9, 500, "ti_hon"); like(s, 1, 800, "than") },
		"nguoi_cua_lang": func(s *State) {
			home(s)
			herd(s)
			build(s)
			fill(s, .8)
			like(s, 40, 500, "")
			s.Earned, s.Count["pick"], s.Count["di_hoi"], s.Count["thang_hoi"] = Rich, 1500, 40, 16
		},
	} {
		s := New(db, "Vũ", "Heo May", 5)
		s.Day = 3*4*DaysInSeason - 1
		f(s)
		if !s.Meets() {
			t.Fatal("no meeting at the end of the third year")
		}
		if e := s.Judge(); e.ID != end {
			t.Errorf("%s instead of %s: %v", e.ID, end, marks(s))
		}
		if s.Meets() || s.Count["hop_lang"] != 3 {
			t.Error("the village meets twice in an evening")
		}
		if end == "nguoi_cua_lang" { // a year later another title is due
			if s.Day += 4 * DaysInSeason; !s.Meets() || s.Judge().ID == end {
				t.Error("the same title again")
			}
		}
	}
	came := map[string][]int{}
	s := New(db, "Vũ", "Heo May", 5)
	for s.Day < 500 {
		s.Sleep(false)
		for _, m := range s.Morn {
			if m == "ghe_tham" || m == "nhac_hop" || strings.HasPrefix(m, "hop_lang") {
				came[m] = append(came[m], s.Day)
			}
		}
		if s.Day == 360 {
			s.Judge()
		}
	}
	if v := came["ghe_tham"]; len(v) != 2 || v[0] != 118 || v[1] != 238 || len(came["nhac_hop"]) != 1 || came["nhac_hop"][0] != 358 || len(came["hop_lang_muon"]) != 1 || came["hop_lang_muon"][0] != 360 {
		t.Errorf("visits on the wrong days: %v", came)
	}
	if s.Count["hop_lang"] != 3 {
		t.Errorf("judged for year %d", s.Count["hop_lang"])
	}
}

func marks(s *State) map[string]int {
	m := map[string]int{}
	for _, q := range s.db.Sides {
		m[q.ID] = s.Mark(q.ID)
	}
	return m
}

// A page pays when it is half full and when it is full, and leaves something for ever; an old farm finds its past in the book.
func TestAlbum(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range db.Leaves {
		s := New(db, "Vũ", "Heo May", 5)
		half := (f.Goal + 1) / 2
		for i, id := range f.IDs[:f.Goal] {
			s.Count[tallies[f.ID]+id]++
			if want := map[bool]int{true: 1}[i+1 == half] + 2*map[bool]int{true: 1}[i+1 == f.Goal]; s.Due(f) != want {
				t.Errorf("%s: %d due with %d of %d", f.ID, s.Due(f), i+1, f.Goal)
			}
			had := s.Money
			if s.Due(f) > 0 && (len(s.Claim(f)) == 0 || s.Money == had || s.Due(f) > 0) {
				t.Errorf("%s: nothing for %d of %d", f.ID, i+1, f.Goal)
			}
		}
		if !s.boon(f.ID) {
			t.Errorf("%s: a full page leaves nothing", f.ID)
		}
	}
	s := New(db, "Vũ", "Heo May", 5)
	s.Money = 0
	for _, id := range db.Leaves[0].IDs { // the whole page at once pays twice
		s.Count["gat:"+id] = 1
	}
	if s.Claim(db.Leaves[0]); s.Money != 6500 {
		t.Errorf("%d for a page filled at once", s.Money)
	}
	s = New(db, "Vũ", "Heo May", 5)
	delete(s.Count, "so_suu_tam")
	s.Count["ship:cu_cai"] = 12
	s.Store(s.Chest, "quang_vang", 3, 0)
	s.Attach(db)
	if s.Found(db.Leaves[0], "cu_cai") != 12 || s.Found(db.Leaves[2], "quang_vang") == 0 {
		t.Error("an old farm forgets what it has grown and dug")
	}
	if s.Add("kim_cuong", 1, 0); s.Found(db.Leaves[2], "kim_cuong") == 0 {
		t.Error("a diamond that is not in the book")
	}
}
