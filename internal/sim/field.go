package sim

import "math/rand/v2"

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
)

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
}

// At returns the tile under map tile x, y, or nil outside the field.
func (s *State) At(x, y int) *Tile {
	x, y = x-FieldX, y-FieldY
	if x < 0 || y < 0 || x >= FieldW || y >= FieldH {
		return nil
	}
	return &s.Tiles[y*FieldW+x]
}

// Solid tiles stop the feet.
func (t *Tile) Solid() bool {
	return t.K == Stone || t.K == Stump || t.K == Rock || t.K == BigStump || t.K == Fence || t.K == Sapling || t.Crop == "bap" && t.Age > 6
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
		case n < 53:
			k = BigStump
		}
		s.Tiles[i].K = k
	}
}

// Work is what one stroke did: a sound, things to pick up, a remark.
type Work struct {
	Sound string
	Give  []Stack
	Say   string
	Hit   bool // something broke or changed
}

// Use swings a tool at a tile. The caller has already played the motion.
func (s *State) Use(tool string, x, y int) Work {
	t := s.At(x, y)
	if tool == "binh_tuoi" {
		return s.pour(t)
	}
	if t == nil {
		return Work{Sound: "vung"}
	}
	cost := map[string]int{"cuoc": 2, "liem": 1, "riu": 2, "bua": 2}[tool]
	if !s.Spend(cost) {
		return Work{Say: "Tay chân rã rời, không nhấc nổi nữa."}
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
			return s.chop(t, "riu", 4, Stack{"go", 6, 0})
		case BigStump:
			if s.Tools["riu"] < 2 {
				return Work{Sound: "cham", Say: "Gốc này to quá. Chắc phải rìu bạc."}
			}
			return s.chop(t, "riu", 6, Stack{"go", 14, 0})
		case Fence:
			t.K = Bare
			return Work{Sound: "riu", Hit: true, Give: []Stack{{"rao", 1, 0}}}
		}
	case "bua":
		switch t.K {
		case Stone:
			t.K = Bare
			return Work{Sound: "bua", Hit: true, Give: []Stack{{"da", 1, 0}}}
		case Rock:
			if s.Tools["bua"] < 2 {
				return Work{Sound: "cham", Say: "Đá cứng quá, búa dội ngược lên. Chắc phải búa bạc."}
			}
			return s.chop(t, "bua", 6, Stack{"da", 10, 0})
		case Tilled:
			if t.Crop == "" {
				*t = Tile{}
				return Work{Sound: "bua", Hit: true}
			}
		}
	}
	return Work{Sound: "vung"}
}

func (s *State) chop(t *Tile, snd string, hits int, give Stack) Work {
	t.Hits += uint8(1 + s.Tools[snd])
	if int(t.Hits) < hits {
		return Work{Sound: snd, Hit: true}
	}
	*t = Tile{}
	return Work{Sound: "vo_" + snd, Hit: true, Give: []Stack{give}}
}

// CanSize is how many tiles one filling waters.
func (s *State) CanSize() int { return 20 + 15*s.Tools["binh_tuoi"] }

func (s *State) pour(t *Tile) Work {
	if s.Water <= 0 {
		return Work{Sound: "can", Say: "Bình cạn rồi. Múc nước ở giếng hoặc ở ao."}
	}
	if !s.Spend(1) {
		return Work{Say: "Tay chân rã rời, không nhấc nổi nữa."}
	}
	s.Water--
	if t != nil && (t.K == Tilled || t.K == Sapling) && !t.Wet {
		t.Wet = true
		s.Count["water"]++
		return Work{Sound: "tuoi", Hit: true}
	}
	return Work{Sound: "tuoi"}
}

// Sow scatters a bag over the three by three tiles around the middle one. It returns how many took.
func (s *State) Sow(crop string, x, y int) (n int, why string) {
	c := s.db.Crops[crop]
	if !c.Grows(s.Season()) {
		return 0, "Mùa này gieo " + lowerFirst(c.Name) + " không lên được."
	}
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			if t := s.At(x+i, y+j); t != nil && t.K == Tilled && t.Crop == "" {
				t.Crop, t.Age, t.Care, t.Ripe, t.Dead = crop, 0, 0, false, false
				n++
			}
		}
	}
	if n == 0 {
		return 0, "Chưa có đất cuốc sẵn ở đây."
	}
	s.Count["sow"] += n
	return n, ""
}

// Plant sets a sapling on bare or tilled ground with a free ring around it.
func (s *State) Plant(fruit string, x, y int) string {
	t := s.At(x, y)
	if t == nil || t.K != Bare && (t.K != Tilled || t.Crop != "") {
		return "Trồng cây ở chỗ đất trống trong ruộng."
	}
	for j := -1; j <= 1; j++ {
		for i := -1; i <= 1; i++ {
			if q := s.At(x+i, y+j); q == nil || q.K == Sapling {
				return "Cây lớn cần một ô trống quanh gốc."
			}
		}
	}
	*t = Tile{K: Sapling, Crop: fruit}
	return ""
}

// Fertilize spreads one bag of compost.
func (s *State) Fertilize(x, y int) bool {
	t := s.At(x, y)
	if t == nil || t.K != Tilled && t.K != Sapling || t.Fert >= 3 {
		return false
	}
	t.Fert++
	return true
}

// Pick takes a ripe crop or fruit. ok is false when there is nothing to pick.
func (s *State) Pick(x, y int) (st Stack, ok bool) {
	t := s.At(x, y)
	if t == nil || !t.Ripe || t.Dead {
		return st, false
	}
	if t.K == Sapling {
		st = Stack{t.Crop, 3, s.quality(t)}
		if s.Room(st.ID, st.Q) < st.N {
			return st, false
		}
		t.Ripe = false
		s.Add(st.ID, st.N, st.Q)
		s.Count["pick"] += st.N
		return st, true
	}
	c := s.db.Crops[t.Crop]
	if c == nil || c.Grass {
		return st, false
	}
	st = Stack{t.Crop, 1, s.quality(t)}
	if s.Room(st.ID, st.Q) < 1 {
		return st, false
	}
	s.Add(st.ID, 1, st.Q)
	s.Count["pick"]++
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

const fruitDays = 25

// Grown says whether a fruit tree has reached full size.
func (t *Tile) Grown() bool { return t.K == Sapling && t.Age >= fruitDays }

// grow is the night: watered plants get a day older, dry ones wait, weeds come back.
func (s *State) grow() {
	r := s.Rand()
	se := s.Season()
	for i := range s.Tiles {
		t := &s.Tiles[i]
		switch {
		case t.K == Sapling:
			t.Age++
			t.Ripe = t.Age >= fruitDays && s.db.Fruits[t.Crop].Season == se
		case t.Crop != "" && !t.Dead:
			c := s.db.Crops[t.Crop]
			if t.Wet || c.Grass {
				t.Age++
				if t.Wet {
					t.Care++
				}
			}
			t.Ripe = t.Age >= c.Days
		case t.K == Bare && se != 3 && r.IntN(260) == 0:
			t.K = Weed
		case t.K == Bare && r.IntN(2200) == 0:
			t.K = Stone
		case t.K == Tilled && t.Crop == "" && !t.Wet && r.IntN(9) == 0:
			*t = Tile{} // unused soil settles again
		}
		t.Wet = false
	}
}

// newSeason kills what does not belong in it.
func (s *State) newSeason() {
	for i := range s.Tiles {
		t := &s.Tiles[i]
		if c := s.db.Crops[t.Crop]; c != nil && !c.Grows(s.Season()) {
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

func (s *State) soak() {
	for i := range s.Tiles {
		if t := &s.Tiles[i]; t.K == Tilled || t.K == Sapling {
			t.Wet = true
		}
	}
}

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
		case t.K == Fence && r.IntN(100) < 25:
			t.K = Branch
			n++
		case t.K == Bare && r.IntN(100) < 6:
			t.K = Branch
		}
	}
	s.Count["wreck"] = n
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
