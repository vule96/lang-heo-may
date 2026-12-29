package sim

import "heomay/internal/data"

// Hive gives a jar every few days outside winter; what it tastes of depends on the flowers nearby.
type Hive struct {
	Days  int // since the last jar
	Ready int // jars waiting
	Kind  string
}

const (
	MaxHives = 4
	MaxTrays = 3
	jarDays  = 4
	hatched  = 3  // day the silkworms come out
	spun     = 14 // day the cocoons are ready
)

// honeys: flower of the field -> honey.
var honeys = map[string]string{"cuc_hoa_mi": "mat_cuc", "van_tho": "mat_van_tho", "huong_duong": "mat_huong_duong", "hong_do": "mat_hong", "thuy_tien": "mat_thuy_tien", "hoa_lam": "mat_hoa_lam", "hoa_chuong": "mat_chuong"}

// blossom is the honey of the flower there is most of in the field, nine plants at least.
func (s *State) blossom() string {
	n := map[string]int{}
	for i := range s.Tiles {
		if t := &s.Tiles[i]; t.Crop != "" && !t.Dead && honeys[t.Crop] != "" {
			n[t.Crop]++
		}
	}
	best, id := 8, "mat_ong"
	for _, c := range s.db.CropL { // file order, so that a tie is always settled the same way
		if n[c.ID] > best {
			best, id = n[c.ID], honeys[c.ID]
		}
	}
	return id
}

func (s *State) bees() {
	if s.Season() == 3 || s.Storm() || len(s.Hives) == 0 {
		return
	}
	kind, more := s.blossom(), s.Pct("mat")
	for i := range s.Hives {
		if h := &s.Hives[i]; h.Ready < 3 {
			if h.Days += 1 + b2i(more > 100 && s.odds100(uint64(53+i)) < more-100); h.Days >= jarDays {
				h.Days, h.Kind = 0, kind
				h.Ready++
			}
		}
	}
}

// Honey empties a hive into the bag.
func (s *State) Honey(i int) (Stack, bool) {
	h := &s.Hives[i]
	st := Stack{ID: h.Kind, N: h.Ready}
	if st.N == 0 || s.Room(st.ID, 0) < st.N {
		return st, false
	}
	s.Add(st.ID, st.N, 0)
	h.Ready = 0
	s.Count["lay:"+st.ID] += st.N
	return st, true
}

// Tray is a flat basket of silkworms: eggs, then worms that eat day and night, then cocoons.
type Tray struct {
	On     bool
	Age    int
	Missed int // days without leaves
	Fed    bool
}

// Stage: 0 empty, 1 eggs, 2 worms, 3 cocoons.
func (t *Tray) Stage() int {
	switch {
	case !t.On:
		return 0
	case t.Age < hatched:
		return 1
	case t.Age < spun:
		return 2
	}
	return 3
}

// Leaves is what the worms eat today.
func (t *Tray) Leaves() int { return 1 + max(0, t.Age-hatched)/4 }

// Left is how many days remain until the cocoons.
func (t *Tray) Left() int { return max(0, spun-t.Age) }

func (s *State) worms() {
	for i := range s.Trays {
		t := &s.Trays[i]
		switch t.Stage() {
		case 1:
			t.Age++
			if t.Age == hatched {
				s.tell(false, 0, "Tằm nở rồi, nhỏ như sợi chỉ. Nhớ hái lá dâu.")
			}
		case 2:
			if !t.Fed {
				if t.Missed++; t.Missed > 5 {
					*t = Tray{}
					s.tell(false, 0, "Nong tằm chết đói mất rồi.")
				}
				continue
			}
			if t.Age++; t.Age == spun {
				s.tell(false, 0, "Tằm kéo kén rồi, vàng óng cả nong.")
			}
		}
		t.Fed = false
	}
}

// TrayWork does the next thing a tray needs: lay eggs, give leaves, gather cocoons. It returns what to say, and whether it was done.
func (s *State) TrayWork(i int) (string, bool) {
	t := &s.Trays[i]
	switch t.Stage() {
	case 0:
		if !s.Take("trung_tam", 1) {
			return "Chưa có trứng tằm. Chị Tằm ở nhà dệt có bán.", false
		}
		t.On = true
		return "Rải trứng tằm ra nong.", true
	case 1:
		return "Trứng chưa nở, cứ để yên.", false
	case 2:
		if t.Fed {
			return "Hôm nay tằm ăn đủ rồi.", false
		}
		if n := t.Leaves(); !s.Take("la_dau", n) {
			return "Cần " + number(n) + " lá dâu.", false
		}
		t.Fed = true
		return "Tằm ăn rào rào như mưa.", true
	}
	n := max(4, 14-2*t.Missed)
	if s.Room("ken_tam", 0) < n {
		return "Túi đồ đầy rồi.", false
	}
	s.Add("ken_tam", n, 0)
	s.Count["lay:ken_tam"] += n
	*t = Tray{}
	return "Gỡ được " + number(n) + " " + data.Lower(s.db.Items["ken_tam"].Name) + ".", true
}
