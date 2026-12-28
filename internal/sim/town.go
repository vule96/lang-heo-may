package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"strings"
)

// Lacks says how much of something a public work still needs: go, da or tien.
func (s *State) Lacks(p *data.Public, what string) int {
	need := map[string]int{"go": p.Wood, "da": p.Stone, "tien": p.Cost}[what]
	return max(0, need-s.Count["gop:"+p.ID+":"+what])
}

// Donate gives up to n; it returns how much was taken.
func (s *State) Donate(p *data.Public, what string, n int) int {
	if n = min(n, s.Lacks(p, what)); n <= 0 || s.Public != nil {
		return 0
	}
	if what == "tien" {
		n = min(n, s.Money)
		s.Money -= n
	} else {
		n = min(n, s.Stock(what))
		s.Draw(what, n)
	}
	s.Count["gop:"+p.ID+":"+what] += n
	if s.Lacks(p, "go")+s.Lacks(p, "da")+s.Lacks(p, "tien") == 0 {
		s.Public = &Job{p.ID, s.Day + p.Days}
	}
	return n
}

// Works are what the village can build together by now, and what it has built.
func (s *State) Works() (l []*data.Public) {
	for _, p := range s.db.Publics {
		if s.Fits(strings.Fields(p.After)...) || s.Stands(p.ID) {
			l = append(l, p)
		}
	}
	return l
}

// Stands tells whether a public work is done.
func (s *State) Stands(id string) bool { return s.Count["lang:"+id] > 0 }

// rebuild finishes a public work in the night.
func (s *State) rebuild() {
	if s.Public == nil || s.Day < s.Public.End {
		return
	}
	s.Count["lang:"+s.Public.ID] = s.Day + 1
	s.Morn = append(s.Morn, "xong:"+s.Public.ID)
	for _, p := range s.db.Folk { // everybody knows who gave the timber
		if !p.Tiny() && p.Kind == "" && s.Rel(p.ID).Met {
			s.Warm(p.ID, 25)
		}
	}
	s.Public = nil
}

// Hand is one of the little folk at work on the farm.
type Hand struct {
	ID   string
	Job  string // tuoi, gat, chan
	Till int    // last day
	X, Y int    // the map tile being worked, 0 = none
	Left float64
	Rest bool // nothing left to do today
}

// Wage of one of the little folk for a day: they roof their house with the coins.
const Wage = 100

// Crafts of the little folk.
var Crafts = []struct{ ID, Name string }{{"tuoi", "Tưới cây"}, {"gat", "Thu hoạch"}, {"chan", "Chăm vật nuôi"}}

// Skill of one of them in a craft, 0..100.
func (s *State) Skill(id, job string) int { return min(100, s.Count["nghe:"+id+":"+job]) }

// Working finds the contract of one of them.
func (s *State) Working(id string) *Hand {
	for _, h := range s.Crew {
		if h.ID == id && h.Till >= s.Day {
			return h
		}
	}
	return nil
}

// Engage hires one of them from tomorrow on. "" = agreed.
func (s *State) Engage(id, job string, days int) string {
	if s.Money < Wage*days {
		return "Không đủ xu lợp mái rồi."
	}
	s.Money -= Wage * days
	s.Crew = append(s.Crew, &Hand{ID: id, Job: job, Till: s.Day + days})
	s.Count["thue"]++
	return ""
}

// Hours the little folk work, in minutes after midnight.
const CrewFrom, CrewTo = 7 * 60, 17 * 60

// toil lets the hired ones work for some minutes of outdoor time.
func (s *State) toil(min float64) {
	if len(s.Crew) == 0 || s.Clock() < CrewFrom || s.Clock() >= CrewTo || s.Storm() {
		return
	}
	for _, h := range s.Crew {
		if h.Rest || h.Till < s.Day {
			continue
		}
		if h.Left -= min; h.Left > 0 {
			continue
		}
		if h.X > 0 || h.Job == "chan" && h.Left > -50 {
			s.stint(h)
		}
		h.X, h.Y = 0, 0
		if h.Rest = !s.next(h); !h.Rest {
			h.Left = 7 - float64(s.Skill(h.ID, h.Job))/20
		}
	}
}

// next finds the nearest thing to do.
func (s *State) next(h *Hand) bool {
	if h.Job == "chan" {
		for _, b := range s.Beasts {
			if k := s.Of(b); k.House != "" && !b.Petted && !b.Away {
				h.X, h.Y = 1, b.ID
				return true
			}
		}
		return false
	}
	best, bd := -1, 1<<30
	for i := range s.Tiles {
		t := &s.Tiles[i]
		if h.Job == "tuoi" && (t.K != Tilled || t.Crop == "" || t.Wet || t.Ripe || t.Dead) || h.Job == "gat" && !t.Ripe {
			continue
		}
		x, y := i%FieldW+FieldX, i/FieldW+FieldY
		if s.workedOn(x, y) {
			continue
		}
		if d := (x-h.X)*(x-h.X) + (y-h.Y)*(y-h.Y); d < bd {
			best, bd = i, d
		}
	}
	if best < 0 {
		return false
	}
	h.X, h.Y = best%FieldW+FieldX, best/FieldW+FieldY
	return true
}

func (s *State) workedOn(x, y int) bool {
	for _, h := range s.Crew {
		if h.X == x && h.Y == y && h.Job != "chan" {
			return true
		}
	}
	return false
}

// stint finishes what one of them was at.
func (s *State) stint(h *Hand) {
	k := "nghe:" + h.ID + ":" + h.Job
	did := false
	switch h.Job {
	case "tuoi":
		if t := s.At(h.X, h.Y); t != nil && t.K == Tilled && t.Crop != "" && !t.Wet {
			t.Wet, did = true, true
		}
	case "gat":
		if p := s.Plot("nong_trai"); p.At(h.X, h.Y) != nil && p.At(h.X, h.Y).Ripe {
			st, ok := s.reap(p.At(h.X, h.Y))
			if did = ok; ok {
				s.intoBin(st)
			}
		}
	case "chan":
		if b := s.Beast(h.Y); b != nil && !b.Petted {
			s.look(b)
			did = true
		}
	}
	if did {
		s.Count["cong_ti_hon"]++
		if s.Count[k+":x"]++; s.Count[k+":x"]%12 == 0 {
			s.Count[k] = min(100, s.Count[k]+1)
		}
	}
}

func (s *State) intoBin(st Stack) {
	for i := range s.Bin {
		if s.Bin[i].ID == st.ID && s.Bin[i].Q == st.Q {
			s.Bin[i].N += st.N
			return
		}
	}
	s.Bin = append(s.Bin, st)
}

// look after one animal: food in its trough, a pat, and what it gives goes into the bin.
func (s *State) look(b *Beast) {
	k := s.Of(b)
	s.FillTrough(k.House)
	s.Stroke(b)
	if k.Give != "" && k.Carry > 0 && s.Ready(b) && b.Sick == 0 {
		b.Wait = k.Every
		s.Count["lay:"+k.Give]++
		s.intoBin(Stack{k.Give, 1, b.Grade()})
	}
	for _, e := range s.Eggs {
		s.Count["lay:"+e.ID]++
		s.intoBin(Stack{e.ID, 1, e.Q})
	}
	s.Eggs = nil
}

// muster of the little folk each morning.
func (s *State) crew() {
	var l []*Hand
	for _, h := range s.Crew {
		if h.Till >= s.Day {
			h.X, h.Y, h.Left, h.Rest = 0, 0, 0, false
			l = append(l, h)
		} else if r := s.Rel(h.ID); r.Pts > 0 { // well paid, well treated
			s.Warm(h.ID, 15)
		}
	}
	s.Crew = l
}

// Offer drops one thing from a slot into the spring; the answer is the same as for a present, and now and then something
// happens: boon is what.
func (s *State) Offer(k int) (res, boon string) {
	p := s.db.People["nang_nguon"]
	id := s.Bag[k].ID
	it := s.db.Items[id]
	r := s.Rel(p.ID)
	res, pts := "qua", 25
	switch {
	case in(p.Likes, id):
		res, pts = "thich", 60
	case in(p.Hates, id) || it.Kind == "vat_lieu" || it.Heal < 0 || id == "co_dai":
		res, pts = "ghet", -40
	case it.Kind == "hoa" || it.Kind == "qua" || it.Kind == "nong_san" || it.Kind == "mon":
		pts = 35
	}
	s.TakeAt(k, 1)
	r.Gifted = true
	if s.Birthday(p) && res != "ghet" {
		res, pts = "sinh_nhat", pts*3
	}
	s.Warm(p.ID, pts)
	s.Count["tha_suoi"]++
	if res == "ghet" {
		return res, ""
	}
	if s.Count["tha_suoi"] >= 10 && s.Count["sao_mai_suoi"] == 0 { // the tenth present is answered
		s.Count["sao_mai_suoi"] = 1
		return res, "sao_mai"
	}
	n := rand.New(rand.NewPCG(s.Seed, uint64(s.Day)*31+5)).IntN(100)
	switch h := r.Hearts(); {
	case n < 14+h*2:
		s.Heal(s.StamMax, -60)
		return res, "khoe"
	case n < 24+h*3 && s.Tomorrow == "nang" && s.Season() != 3:
		s.Tomorrow = "mua"
		return res, "mua"
	case n < 30+h*4:
		s.quicken(20 + h*6)
		return res, "lon"
	}
	return res, ""
}

// quicken lets n growing fields gain a day.
func (s *State) quicken(n int) {
	for i := range s.Tiles {
		if n > 0 && s.ripen(&s.Tiles[i]) {
			n--
		}
	}
}

// ripen gives a growing plant one more day.
func (s *State) ripen(t *Tile) bool {
	if t == nil || t.K != Tilled || t.Crop == "" || t.Ripe || t.Dead {
		return false
	}
	t.Age++
	if c := s.db.Crops[t.Crop]; c != nil && !c.Grass && t.Age >= c.Days {
		t.Ripe = true
	}
	return true
}

// Task is one of the seven things the lady of the spring wants to see done.
type Task struct {
	Text       string
	Have, Need int
}

// Tasks counts how far the player has come.
func (s *State) Tasks() []Task {
	crops, dishes, fish, king, met, hearts := 0, 0, 0, 0, 0, 0
	for _, c := range s.db.CropL {
		if s.Count["ship:"+c.ID] > 0 {
			crops++
		}
	}
	for _, d := range s.db.Dishes {
		if s.Count["nau:"+d.ID] > 0 {
			dishes++
		}
	}
	for _, f := range s.db.FishL {
		if s.Count["bat:"+f.ID] > 0 {
			fish++
			if f.King {
				king++
			}
		}
	}
	for _, p := range s.db.Folk {
		if p.Kind == "" && s.Rel(p.ID).Met {
			met++
		}
	}
	for _, b := range s.Beasts {
		hearts = max(hearts, b.Hearts())
	}
	deep := max(s.Count["sau:mo_thac"], s.Count["sau:mo_ho"])
	return []Task{
		{"Gửi bán đủ 20 loại cây ruộng mình trồng", min(20, crops), 20},
		{"Câu được 25 loài cá", min(25, fish), 25},
		{"Có một con cá huyền thoại", min(1, king), 1},
		{"Xuống tới tầng 100 trong lòng núi", min(100, deep), 100},
		{"Nấu được 25 món khác nhau", min(25, dishes), 25},
		{"Quen mặt 60 người trong làng", min(60, met), 60},
		{"Có một con vật thương mình trọn mười tim", min(10, hearts), 10},
	}
}

// TasksDone tells whether all seven are done.
func (s *State) TasksDone() bool {
	for _, t := range s.Tasks() {
		if t.Have < t.Need {
			return false
		}
	}
	return true
}

// Appears is the meeting with the lady of the spring that is due now, nil for none.
func (s *State) Appears() *data.Tale {
	for _, t := range s.db.Tales {
		if t.Who == "nang_nguon" && t.By && !s.Seen(t.ID) {
			if s.Rel(t.Who).Hearts() >= t.Need {
				return t
			}
			return nil
		}
	}
	return nil
}
