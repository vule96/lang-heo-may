package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
)

// The ploughland, in map tiles: art/ban_do.py draws the same rectangle.
const FieldX, FieldY, FieldW, FieldH = 7, 24, 35, 23

// What lies on a tile.
const (
	Bare uint8 = iota
	Weed
	Stone
	Branch
	Stump
	Rock     // needs a silver hammer
	BigStump // needs a silver axe
	Tilled
	Fence
	Sapling // a fruit tree, growing or grown
	StoneFence
	CaneFence
	Boulder // needs a golden hammer
)

// Plot is a piece of ploughland: the field of the farm, or the bed in the greenhouse.
type Plot struct {
	X, Y, W, H int // in map tiles
	T          []Tile
	Glass      bool // no season and no weather comes in
}

// GlassX and its fellows are the bed in the greenhouse: art/phong.py draws the same rectangle.
const GlassX, GlassY, GlassW, GlassH = 2, 6, 15, 8

// Plot of a map, nil where nothing can be ploughed.
func (s *State) Plot(m string) *Plot {
	switch {
	case m == "nong_trai":
		return &Plot{FieldX, FieldY, FieldW, FieldH, s.Tiles, false}
	case m == "nha_kinh" && len(s.Glass) > 0:
		return &Plot{GlassX, GlassY, GlassW, GlassH, s.Glass, true}
	}
	return nil
}

// At returns the tile under map tile x, y, or nil outside.
func (p *Plot) At(x, y int) *Tile {
	if p == nil {
		return nil
	}
	x, y = x-p.X, y-p.Y
	if x < 0 || y < 0 || x >= p.W || y >= p.H {
		return nil
	}
	return &p.T[y*p.W+x]
}

type Tile struct {
	K    uint8  `json:"k,omitempty"`
	Wet  bool   `json:"w,omitempty"`
	Fert uint8  `json:"f,omitempty"`
	Crop string `json:"c,omitempty"`
	Age  int    `json:"a,omitempty"` // days it has really grown
	Care int    `json:"q,omitempty"` // watered days, for quality
	Ripe bool   `json:"r,omitempty"`
	Dead bool   `json:"d,omitempty"`
	Hits uint8  `json:"h,omitempty"`
	Bug  bool   `json:"b,omitempty"` // caterpillars sit on it
}

// At is a tile of the farm's field.
func (s *State) At(x, y int) *Tile { return s.Plot("nong_trai").At(x, y) }

// Solid tiles stop the feet.
func (t *Tile) Solid() bool {
	switch t.K {
	case Stone, Stump, Rock, BigStump, Boulder, Sapling:
		return true
	}
	return t.Fenced() || t.Crop == "bap" && t.Age > 6
}

func (t *Tile) Fenced() bool { return t.K == Fence || t.K == StoneFence || t.K == CaneFence }

// fences by the thing they are built of.
var fences = map[string]uint8{"rao": Fence, "rao_da": StoneFence, "rao_tre": CaneFence}

// Build sets a fence on bare ground.
func (p *Plot) Build(id string, x, y int) bool {
	t := p.At(x, y)
	if t == nil || t.K != Bare || fences[id] == 0 {
		return false
	}
	t.K = fences[id]
	return true
}

func (s *State) wildField() {
	r := rand.New(rand.NewPCG(s.Seed, 1))
	s.Tiles = make([]Tile, FieldW*FieldH)
	for i := range s.Tiles {
		x, y := i%FieldW, i/FieldW
		n := r.IntN(100)
		if x > 11 && x < 19 && y < 5 { // a patch near the path is almost clear, enough for the first bags of seed
			n += 45
		}
		k := Bare
		switch {
		case n < 24:
			k = Weed
		case n < 34:
			k = Stone
		case n < 44:
			k = Branch
		case n < 48:
			k = Stump
		case n < 51:
			k = Rock
			if r.IntN(6) == 0 {
				k = Boulder
			}
		case n < 53:
			k = BigStump
		}
		s.Tiles[i].K = k
	}
}

// Needs is the tool that clears what stands on a tile, "" if nothing is in the way.
func (t *Tile) Needs() string {
	if t.Dead {
		return "liem"
	}
	switch t.K {
	case Weed:
		return "liem"
	case Branch, Stump, BigStump:
		return "riu"
	case Stone, Rock, Boulder:
		return "bua"
	}
	return ""
}

const withered = "Cây héo còn đó. Lấy liềm cắt đi là gieo lại được."

// strike works one tile with a tool.
func (p *Plot) strike(s *State, tool string, power, x, y int) Work {
	t := p.At(x, y)
	if tool == "binh_tuoi" {
		return s.pour(t)
	}
	if t == nil {
		return Work{}
	}
	switch tool {
	case "cuoc":
		if t.K == Bare {
			*t = Tile{K: Tilled}
			s.Count["till"]++
			return Work{Sound: "cuoc", Hit: true}
		}
		if t.K == Weed || t.K == Branch || t.K == Stone {
			return Work{Sound: "cham", Say: "Phải dọn chỗ này đã."}
		}
		if t.Dead {
			return Work{Sound: "cham", Say: withered}
		}
	case "liem":
		if t.K == Weed {
			t.K = Bare
			return Work{Sound: "liem", Hit: true, Give: []Stack{{"co_dai", 1, 0}}}
		}
		if c := s.db.Crops[t.Crop]; c != nil && (t.Dead || c.Grass) {
			if c.Grass && t.Ripe {
				t.Ripe, t.Age = false, c.Days-c.Again
				s.Fodder += 2
				s.Count["fodder"] += 2
				return Work{Sound: "liem", Hit: true}
			}
			if t.Dead {
				*t = Tile{K: Tilled}
				return Work{Sound: "liem", Hit: true}
			}
		}
	case "riu":
		switch t.K {
		case Branch:
			t.K = Bare
			return Work{Sound: "riu", Hit: true, Give: []Stack{{"go", 1, 0}}}
		case Stump:
			return t.chop("riu", power, 4, Stack{"go", 6, 0})
		case BigStump:
			if s.Tools["riu"] < data.Silver {
				return Work{Sound: "cham", Say: "Gốc này to quá. Chắc phải rìu bạc."}
			}
			return t.chop("riu", power, 6, Stack{"go", 14, 0})
		case Fence, CaneFence:
			give := "rao"
			if t.K == CaneFence {
				give = "rao_tre"
			}
			t.K = Bare
			return Work{Sound: "riu", Hit: true, Give: []Stack{{give, 1, 0}}}
		}
	case "bua":
		switch t.K {
		case Stone:
			t.K = Bare
			return Work{Sound: "bua", Hit: true, Give: []Stack{{"da", 1, 0}}}
		case Rock:
			if s.Tools["bua"] < data.Silver {
				return Work{Sound: "cham", Say: "Đá cứng quá, búa dội ngược lên. Chắc phải búa bạc."}
			}
			return t.chop("bua", power, 6, Stack{"da", 10, 0})
		case Boulder:
			if s.Tools["bua"] < data.Gold {
				return Work{Sound: "cham", Say: "Tảng này lì như ông Nghé. Phải búa vàng mới nứt."}
			}
			return t.chop("bua", power, 9, Stack{"da", 24, 0})
		case StoneFence:
			t.K = Bare
			return Work{Sound: "bua", Hit: true, Give: []Stack{{"rao_da", 1, 0}}}
		case Tilled:
			if t.Crop == "" {
				*t = Tile{}
				return Work{Sound: "bua", Hit: true}
			}
		}
	}
	return Work{}
}

// chop wears a stump or a rock down.
func (t *Tile) chop(snd string, power, hits int, give Stack) Work {
	t.Hits += uint8(power)
	if int(t.Hits) < hits {
		return Work{Sound: snd, Hit: true}
	}
	*t = Tile{}
	return Work{Sound: "vo_" + snd, Hit: true, Give: []Stack{give}}
}

// CanSize is how many tiles one filling waters.
func (s *State) CanSize() int {
	n := 20 + 15*s.Tools["binh_tuoi"]
	switch {
	case s.Count["gieng_sau"] > 0: // a deep well of his own
		n += 5
	case s.Count["han"] > s.Day:
		n /= 2
	}
	return n
}

func (s *State) pour(t *Tile) Work {
	if t == nil || s.Water <= 0 {
		return Work{Sound: "tuoi"}
	}
	s.Water--
	if (t.K == Tilled || t.K == Sapling) && !t.Wet {
		t.Wet = true
		s.Count["water"]++
		return Work{Sound: "tuoi", Hit: true}
	}
	return Work{Sound: "tuoi"}
}

// Bed lists the tiles that a bag thrown at the middle one would take on, of the three by three around it.
func (s *State) Bed(p *Plot, crop string, x, y int) (l [][2]int, why string) {
	c := s.db.Crops[crop]
	if !p.Glass && !s.Grows(c) {
		return nil, "Mùa này gieo " + lowerFirst(c.Name) + " không lên được."
	}
	for j := y - 1; j <= y+1; j++ {
		for i := x - 1; i <= x+1; i++ {
			if t := p.At(i, j); t != nil && t.K == Tilled && t.Crop == "" {
				l = append(l, [2]int{i, j})
			}
		}
	}
	if len(l) == 0 {
		if t := p.At(x, y); t != nil && t.Dead {
			return nil, withered
		}
		return nil, "Chưa có đất cuốc sẵn ở đây."
	}
	return l, ""
}

// Sow scatters a bag there. It returns how many tiles took.
func (s *State) Sow(p *Plot, crop string, x, y int) (n int, why string) {
	l, why := s.Bed(p, crop, x, y)
	for _, q := range l {
		t := p.At(q[0], q[1])
		t.Crop, t.Age, t.Care, t.Ripe, t.Dead = crop, 0, 0, false, false
	}
	s.Count["sow"] += len(l)
	return len(l), why
}

// Plant sets a sapling on bare or tilled ground with a free ring around it.
func (p *Plot) Plant(fruit string, x, y int) string {
	t := p.At(x, y)
	if t == nil || t.K != Bare && (t.K != Tilled || t.Crop != "") {
		return "Trồng cây ở chỗ đất trống trong ruộng."
	}
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			if q := p.At(x+i, y+j); q == nil || q.K == Sapling {
				return "Cây lớn cần một ô trống quanh gốc."
			}
		}
	}
	*t = Tile{K: Sapling, Crop: fruit}
	return ""
}

// Fertilize spreads one bag of compost.
func (p *Plot) Fertilize(x, y int) bool {
	t := p.At(x, y)
	if t == nil || t.K != Tilled && t.K != Sapling || t.Fert >= 3 {
		return false
	}
	t.Fert++
	return true
}

// Pick takes a ripe crop or fruit. ok is false when there is nothing to pick.
func (s *State) Pick(p *Plot, x, y int) (st Stack, ok bool) {
	t := p.At(x, y)
	if t == nil || !t.Ripe || t.Dead {
		return st, false
	}
	n := 1
	if t.K == Sapling {
		n = 3
	}
	if s.Room(t.Crop, s.quality(t)) < n {
		return st, false
	}
	if st, ok = s.reap(t); ok {
		s.Add(st.ID, st.N, st.Q)
	}
	return st, ok
}

// reap takes what is ripe off a tile.
func (s *State) reap(t *Tile) (st Stack, ok bool) {
	if t.K == Sapling {
		st = Stack{t.Crop, 3, s.quality(t)}
		t.Ripe = false
		s.Count["pick"] += st.N
		s.Count["gat:"+st.ID] += st.N
		return st, true
	}
	c := s.db.Crops[t.Crop]
	if c == nil || c.Grass {
		return st, false
	}
	st = Stack{t.Crop, 1, s.quality(t)}
	s.Count["pick"]++
	s.Count["gat:"+st.ID]++
	if c.Again > 0 {
		t.Ripe, t.Age = false, c.Days-c.Again
	} else {
		*t = Tile{K: Tilled, Wet: t.Wet}
	}
	return st, true
}

// quality rises with compost and with never missing a watering.
func (s *State) quality(t *Tile) int {
	p := int(t.Fert) * 22
	if s.boon("cay") {
		p += 14
	}
	if p += s.Sum("+ngot"); s.Sum("+ngot_qua") != 0 && (t.K == Sapling || s.db.Sort(t.Crop) == "qua") {
		p += s.Sum("+ngot_qua")
	}
	if t.Age > 0 {
		p += 25 * min(t.Care, t.Age) / t.Age
	}
	r := rand.New(rand.NewPCG(s.Seed+uint64(t.Age), uint64(s.Day)<<20+uint64(s.Count["pick"])))
	switch n := r.IntN(100); {
	case t.Fert >= 3 && n < p-78:
		return 3
	case t.Fert >= 2 && n < p-48:
		return 2
	case n < p-20:
		return 1
	}
	return 0
}

// Stage of growth for drawing: 0 seed, 1 sprout, 2 young, 3 full, 4 ripe.
func (s *State) Stage(t *Tile) int {
	c := s.db.Crops[t.Crop]
	if c == nil {
		return 0
	}
	switch {
	case t.Ripe:
		return 4
	case t.Age == 0:
		return 0
	case t.Age*4 < c.Days:
		return 1
	case t.Age*8 < c.Days*5:
		return 2
	}
	return 3
}

// A fruit tree grows for so many days and then bears again every so many.
const fruitDays, fruitRest = 25, 3

// Grown says whether a fruit tree has reached full size.
func (t *Tile) Grown() bool { return t.K == Sapling && t.Age >= fruitDays }

// grow is the night: watered plants get a day older, dry ones wait, weeds come back.
func (s *State) grow() {
	r := s.Rand()
	luck := rand.New(rand.NewPCG(s.Seed+61, uint64(s.Day))) // the year's own: an ordinary one must not change by it
	pace := map[string]int{"": s.Pct("lon") * s.Pct("lon_co") / 100}
	for _, g := range []string{"cu", "hat", "qua", "hoa"} {
		pace[g] = s.Pct("lon") * s.Pct("lon_"+g) / 100
	}
	frost, weeds := s.Frost(), 260*100/max(1, s.Pct("co"))
	for _, p := range []*Plot{s.Plot("nong_trai"), s.Plot("nha_kinh")} {
		if p == nil {
			continue
		}
		for i := range p.T {
			t := &p.T[i]
			switch {
			case t.K == Sapling:
				t.Age++
				if n := pace["qua"]; n > 100 && t.Age > fruitDays && !p.Glass && luck.IntN(100) < n-100 {
					t.Age++
				}
				t.Ripe = t.Age >= fruitDays && (p.Glass || s.db.Fruits[t.Crop].Season == s.Season()) && (t.Ripe || t.Age%fruitRest == 0)
			case t.Crop != "" && !t.Dead:
				c := s.db.Crops[t.Crop]
				if p.Glass && s.Count["kinh_vo"] > 0 && !c.Grows(s.Season()) {
					break // the season comes in through the broken panes: it waits for new glass
				}
				if t.Wet || c.Grass {
					n := pace[s.db.Sort(t.Crop)]
					if p.Glass {
						n = 100
					} else if frost && !c.Grows(3) {
						n = n * 2 / 3
					}
					switch k := luck.IntN(100); {
					case n > 100 && k < n-100:
						t.Age += 2
					case n < 100 && k >= n:
					default:
						t.Age++
					}
					if t.Wet {
						t.Care++
					}
				}
				t.Ripe = t.Age >= c.Days
			case p.Glass:
			case t.K == Bare && s.Season() != 3 && r.IntN(weeds) == 0:
				t.K = Weed
			case t.K == Bare && r.IntN(2200) == 0:
				t.K = Stone
			case t.K == Tilled && t.Crop == "" && !t.Wet && r.IntN(9) == 0:
				*t = Tile{} // unused soil settles again
			}
			t.Wet = false
		}
	}
}

// newSeason kills what does not belong in it.
func (s *State) newSeason() {
	for i := range s.Tiles {
		t := &s.Tiles[i]
		if c := s.db.Crops[t.Crop]; c != nil && !s.Grows(c) {
			if c.Grass {
				t.Ripe, t.Age = false, 0
			} else if !t.Dead {
				t.Dead, t.Ripe = true, false
			}
		}
		if s.Season() == 3 && t.K == Weed {
			t.K = Bare
		}
	}
}

// soak waters the field: all of it, or only the half that the ditch reaches.
func (s *State) soak(half bool) {
	for i := range s.Tiles {
		if t := &s.Tiles[i]; (t.K == Tilled || t.K == Sapling) && (!half || i%FieldW >= DitchX) {
			t.Wet = true
		}
	}
}

// DitchX is the first column of the field that the water wheel waters.
const DitchX = 18

// wreck is a storm night: some crops flattened, some fences down, branches everywhere.
func (s *State) wreck() {
	r := s.Rand()
	n := 0
	for i := range s.Tiles {
		t := &s.Tiles[i]
		switch {
		case t.K == Tilled && t.Crop != "" && !t.Dead && r.IntN(100) < 9:
			t.Dead, t.Ripe = true, false
			n++
		case t.K == Fence && r.IntN(100) < 25 || t.K == CaneFence && r.IntN(100) < 40:
			t.Age, t.K = int(t.K), Branch // what it was, for whoever puts it up again
			n++
		case t.K == Bare && r.IntN(100) < 6:
			t.Age, t.K = 0, Branch
		}
	}
	s.Count["wreck"] = n
	if len(s.Glass) > 0 && r.IntN(100) < 30 {
		s.Count["kinh_vo"] = s.Day + 1 // the morning it is seen
	}
}

func lowerFirst(s string) string {
	r := []rune(s)
	if len(r) > 0 && r[0] < 128 && r[0] >= 'A' && r[0] <= 'Z' {
		r[0] += 32
	} else if len(r) > 0 && r[0] == 'Đ' {
		r[0] = 'đ'
	}
	return string(r)
}
