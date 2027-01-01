package sim

import (
	"heomay/internal/data"
	"testing"
)

// fair tells whether the board may ask for what this favour wants.
func (s *State) fair(f *data.Favour) bool { return f.To != "" || s.InReach(f.Item, f.N, f.Days-1) }

// What he asked for himself: nobody wants plums and cabbages of somebody who has just arrived.
func TestBoardAsksForWhatCanBeHad(t *testing.T) {
	s := farm(t)
	s.Day, s.Money = 8, 1000
	s.scatter()
	for _, q := range []struct {
		id   string
		n    int
		days int
		want bool
	}{
		{"trai_man", 5, 5, false}, {"bap_cai", 3, 5, false}, {"mang", 4, 4, true}, {"trung", 6, 5, false}, {"len_cuu", 3, 7, false}, {"ca_chep", 2, 5, false},
		{"banh_ran", 2, 6, true}, {"mat_ong", 2, 6, true}, {"canh_chua", 1, 6, true}, {"quang_dong", 6, 6, true}, {"quang_vang", 1, 8, false}, {"nam_tuyet", 2, 5, false},
		{"giay_cu", 3, 6, false}, {"hoa_lam", 1, 8, false}, {"go", 40, 7, true}, {"lua", 1, 7, false}, {"co_kho", 8, 5, true}, {"ca_thu", 1, 6, false},
	} {
		if got := s.InReach(q.id, q.n, q.days); got != q.want {
			t.Errorf("%d %s in %d days: %v", q.n, q.id, q.days, got)
		}
	}
	s.Money = 0
	if s.InReach("banh_ran", 2, 6) {
		t.Error("two cakes without a coin")
	}
	s.Store(s.Chest, "trai_man", 5, 0)
	s.Add("can_cau", 1, 0)
	if !s.InReach("trai_man", 5, 5) || !s.InReach("ca_chep", 2, 5) {
		t.Error("plums in the chest, a rod in the bag")
	}
	f := s.Plot("nong_trai")
	for i := range 3 {
		*f.At(FieldX+i, FieldY) = Tile{K: Tilled, Crop: "bap_cai", Age: 9}
	}
	if !s.InReach("bap_cai", 3, 5) || s.InReach("bap_cai", 3, 4) || s.InReach("bap_cai", 4, 5) {
		t.Error("three cabbages that want five days")
	}
	s.Day = 27 // three days of spring are left
	if s.InReach("bap_cai", 3, 5) {
		t.Error("they wither before")
	}
	*f.At(FieldX+5, FieldY+5) = Tile{K: Sapling, Crop: "trai_dao", Age: 40}
	if s.Day = 125; !s.InReach("trai_dao", 3, 4) {
		t.Error("a peach tree in spring")
	}
	if s.Day = 155; s.InReach("trai_dao", 3, 4) {
		t.Error("and in summer")
	}
	s.Beasts = append(s.Beasts, &Beast{ID: 1, Kind: "ga", Age: 20, Wait: 1}, &Beast{ID: 2, Kind: "ga", Age: 20, Wait: 1})
	if !s.InReach("trung", 6, 3) || s.InReach("trung", 7, 3) {
		t.Error("two hens, three days")
	}
	for id := range s.db.Items { // and nothing goes round in a circle
		s.InReach(id, 1, 9)
	}
}

// A paper that can no longer be answered comes down; what has been promised stays. Through two years there is always something to do.
func TestBoardThroughTheYears(t *testing.T) {
	s := farm(t)
	for _, p := range s.db.Folk {
		s.Rel(p.ID).Met, s.Rel(p.ID).Pts = true, 500
	}
	var plum *data.Favour
	for _, f := range s.db.FavourL {
		if f.Item == "trai_man" {
			plum = f
		}
	}
	s.Day = 7
	s.Board, s.Taken = []*Asked{{ID: plum.ID, Till: 13}}, []*Asked{{ID: plum.ID, Till: 13}}
	s.Sleep(false)
	if len(s.Taken) != 1 || len(s.Board) > 0 && s.Board[0].ID == plum.ID {
		t.Errorf("board %v, promised %v", s.Board, s.Taken)
	}
	s.Taken = nil
	up, bare := 0, 0
	for s.Day < 240 {
		s.Sleep(false)
		bare += b2i(len(s.Board) == 0)
		for _, a := range s.Board {
			f := s.db.Favour[a.ID]
			if up += b2i(a.Till == s.Day+f.Days); a.Till == s.Day+f.Days && !s.fair(f) {
				t.Errorf("day %d: %s", s.Day, f.ID)
			}
		}
	}
	t.Logf("%d papers, %d days without one", up, bare)
	if up < 80 || bare > 60 {
		t.Errorf("only %d papers, %d days without one", up, bare)
	}
}

// Hay for a request comes out of the barn.
func TestHayFromTheBarn(t *testing.T) {
	s := farm(t)
	for _, f := range s.db.FavourL {
		if f.Item != "co_kho" {
			continue
		}
		s.Fodder = f.N + 3
		s.Add("co_kho", 1, 0)
		s.Taken = []*Asked{{ID: f.ID, Till: 50}}
		a, q := s.Owed(f.Who)
		if a == nil {
			t.Fatal("he does not take it")
		}
		s.Settle(a, q)
		if s.Fodder != 4 || s.Has("co_kho") != 0 {
			t.Errorf("%d left in the barn, %d in the bag", s.Fodder, s.Has("co_kho"))
		}
	}
}

func TestLasts(t *testing.T) {
	s := farm(t)
	if _, _, d := s.Lasts("chuong_bo"); d != -1 {
		t.Error("nobody eats")
	}
	s.Beasts = []*Beast{{ID: 1, Kind: "bo"}, {ID: 2, Kind: "cuu"}, {ID: 3, Kind: "ngua"}, {ID: 4, Kind: "ga"}, {ID: 5, Kind: "ngua", Away: true}}
	s.Trough["chuong_bo"], s.Trough["chuong_ngua"], s.Fodder, s.Grain = 4, 0, 5, 3
	if n, k, d := s.Lasts("chuong_bo"); n != 5 || k != 4 || d != 3 { // the horse eats three, the barn two more on the third night
		t.Error(n, k, d)
	}
	if _, _, d := s.Lasts("chuong_ga"); d != 3 {
		t.Error("one hen, three portions:", d)
	}
}

// What has withered is in the way until the sickle takes it, and the game says so.
func TestWithered(t *testing.T) {
	s := farm(t)
	f := s.Plot("nong_trai")
	x, y := FieldX+3, FieldY+3
	*f.At(x, y) = Tile{K: Tilled, Crop: "cu_cai", Dead: true}
	if w := f.strike(s, "cuoc", 1, x, y); w.Hit || w.Say != withered {
		t.Error("hoe:", w)
	}
	if _, why := s.Bed(f, "cu_cai", x, y); why != withered {
		t.Error("seed:", why)
	}
	if w := f.strike(s, "liem", 1, x, y); !w.Hit {
		t.Error("sickle:", w)
	}
	if n, _ := s.Sow(f, "cu_cai", x, y); n != 1 {
		t.Error("cannot be sown")
	}
}
