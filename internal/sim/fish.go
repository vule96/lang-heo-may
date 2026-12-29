package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
)

// Catch is what hangs on the hook.
type Catch struct {
	ID    string
	Fish  *data.Fish // nil for old shoes and bottles
	Cm    int
	First bool // never caught before
	Best  bool // longer than any before
}

// Bite decides what takes the bait: place is song, ho, ao, thac or bien; far is how many tiles out the float lies.
func (s *State) Bite(place string, far int) Catch {
	r := s.Rand2(far)
	tier := min(s.Tools["can_cau"], data.Best)
	if place == "bien" && s.Count["bien_lanh"] > 0 { // the sea is grateful
		far = min(3, far+1)
	}
	far = min(3, far+s.Sum("+ca_xa")+b2i(s.Mist())) // fish trust the mist
	junk := 16 - 2*tier - far
	if s.boon("ca") {
		junk /= 3
	}
	if r.IntN(100) < junk {
		l := []string{"rong_reu", "rong_reu", "giay_cu", "vo_so"}
		if place != "bien" {
			l[3] = "da"
		}
		return Catch{ID: l[r.IntN(len(l))]}
	}
	switch k := r.IntN(100); {
	case k < 2:
		return Catch{ID: "chai_thu"}
	case k < 3+tier/2:
		return Catch{ID: "ruong_nho"}
	case k < 10 && place == "ho" && s.Count["cau"] >= 120 && s.Count["sao:ho"] == 0:
		return Catch{ID: "sao_mai"} // one of the ten, for a patient angler at the mountain lake
	}
	var l []*data.Fish
	sum := 0
	for _, f := range s.db.FishL {
		if !s.bites(f, place) || tier < f.Tier {
			continue
		}
		if f.King {
			if far >= 3 && r.IntN(100) < 6 {
				return s.sized(f, tier, far, r)
			}
			continue
		}
		l, sum = append(l, f), sum+odds(f, tier, far)
	}
	if sum == 0 {
		return Catch{ID: "rong_reu"}
	}
	k := r.IntN(sum)
	for _, f := range l {
		if k -= odds(f, tier, far); k < 0 {
			return s.sized(f, tier, far, r)
		}
	}
	return Catch{ID: "rong_reu"}
}

func (s *State) bites(f *data.Fish, place string) bool {
	for _, p := range f.Where {
		if p == place {
			return f.Now(s.Season(), s.Clock(), s.Wet()) && (!f.King || s.kingHere(f))
		}
	}
	return false
}

// kingHere: an old one bites once in a lifetime, and the moon ray only around the full moon.
func (s *State) kingHere(f *data.Fish) bool {
	if s.Count["vua:"+f.ID] > 0 {
		return false
	}
	return f.ID != "duoi_trang" || s.Date() >= 14 && s.Date() <= 16
}

// odds: a better rod and a longer cast bring up what is rare.
func odds(f *data.Fish, tier, far int) int {
	if f.Weight < 15 {
		return f.Weight * (4 + tier + far)
	}
	return f.Weight * 4
}

func (s *State) sized(f *data.Fish, tier, far int, r *rand.Rand) Catch {
	a, b := float64(f.Size[0]), float64(f.Size[1])
	u := r.Float64() * r.Float64() // small ones are many
	u = min(1, (u+.05*float64(tier)+.03*float64(far))*float64(s.Pct("ca_to"))/100)
	return Catch{ID: f.ID, Fish: f, Cm: int(a + (b-a)*u + .5)}
}

// Quality of a fish goes by its length.
func quality(f *data.Fish, cm int) int {
	if f.King || f.Size[1] == f.Size[0] {
		return 3
	}
	switch u := float64(cm-f.Size[0]) / float64(f.Size[1]-f.Size[0]); {
	case u > .9:
		return 3
	case u > .65:
		return 2
	case u > .35:
		return 1
	}
	return 0
}

// Land takes the catch home and writes the records.
func (s *State) Land(c *Catch) (Stack, bool) {
	st := Stack{ID: c.ID, N: 1}
	if c.Fish != nil {
		st.Q = quality(c.Fish, c.Cm)
	}
	if s.Add(st.ID, 1, st.Q) > 0 {
		return st, false
	}
	s.Count["cau"]++
	if c.ID == "sao_mai" {
		s.Count["sao:ho"] = 1
	}
	if c.Fish != nil {
		k := "dai:" + c.ID
		c.First, c.Best = s.Count[k] == 0, c.Cm > s.Count[k]
		s.Count[k] = max(s.Count[k], c.Cm)
		s.Count["bat:"+c.ID]++
		if c.Fish.King {
			s.Count["vua:"+c.ID] = 1
		}
	}
	return st, true
}

// Casket is what a small chest from the water holds.
func (s *State) Casket() Loot {
	s.Count["ruong_nho"]++
	r := s.Rand2(s.Count["ruong_nho"])
	l := []string{"ngoc_trai", "tien_co", "hoang_ngoc", "lam_ngoc", "hong_ngoc", "trong_dong", "san_ho", "quang_vang"}
	if k := r.IntN(2 * len(l)); k < len(l) {
		return Loot{Item: l[k]}
	}
	return Loot{Money: 200 + 100*r.IntN(12)}
}

// PondSize is how many fish the farm's pond feeds.
func (s *State) PondSize() int {
	if s.Count["xay:ao"] > 0 {
		return 90
	}
	return 30
}

func (s *State) InPond() int {
	n := 0
	for _, k := range s.Pond {
		n += k
	}
	return n
}

// Release puts one fish from a slot of the bag into the pond.
func (s *State) Release(k int) string {
	f := s.db.Fish[s.Bag[k].ID]
	switch {
	case f == nil || f.Group != "@ca" || f.King:
		return "Con này không thả ao được."
	case f.Where[0] == "bien":
		return "Cá biển thả ao là chết."
	case s.InPond() >= s.PondSize():
		return "Ao chật rồi, thả nữa cá ngộp."
	}
	if s.Pond == nil {
		s.Pond = map[string]int{}
	}
	s.Pond[f.ID]++
	s.TakeAt(k, 1)
	return ""
}

// Feed scatters a handful: the fish eat on it for a day.
func (s *State) Feed(k int) bool {
	if s.Bag[k].ID != "cam_ca" || s.PondFed >= 14 || s.InPond() == 0 {
		return false
	}
	s.TakeAt(k, 1)
	s.PondFed++
	return true
}

// spawn is the pond's night.
func (s *State) spawn(r *rand.Rand) {
	if s.PondFed == 0 {
		return
	}
	s.PondFed--
	for _, f := range s.db.FishL { // in file order, so that a night is the same every time it is played
		if n := s.Pond[f.ID]; n >= 2 && s.InPond() < s.PondSize() && r.IntN(100) < min(80, 14*n) {
			s.Pond[f.ID]++
		}
	}
}

// PondCatch takes a fish out of one's own pond, or says that there is none.
func (s *State) PondCatch(far int) (Catch, bool) {
	n := s.InPond()
	if n == 0 {
		return Catch{}, false
	}
	r := s.Rand2(far)
	k := r.IntN(n)
	for _, f := range s.db.FishL {
		if k -= s.Pond[f.ID]; k < 0 {
			if s.Pond[f.ID]--; s.Pond[f.ID] == 0 {
				delete(s.Pond, f.ID)
			}
			return s.sized(f, min(s.Tools["can_cau"], data.Best), 3, r), true
		}
	}
	return Catch{}, false
}
