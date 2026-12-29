package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"strconv"
	"strings"
)

// What a cell of a mine holds.
const (
	Wall uint8 = iota
	Earth
	Dug       // earth turned over with a hoe
	Pebble    // any hammer
	HardRock  // silver hammer
	GreatRock // golden hammer
	Ladder    // the way down, once found
	Crack     // the floor gives way under the feet
	ShutChest
	OpenChest
	Lift // stop of the elevator
	Rope // back to daylight
)

type Cell struct {
	K    uint8
	Hits uint8
	Item string // what lies in the rock or under the earth; "@thang" = the way down
	N    int
}

// Floor is one storey of a mine as it is today.
type Floor struct {
	Mine   string
	N      int
	W, H   int
	Cells  []Cell
	X, Y   int // where one arrives
	Bats   int
	Look   string
	Bottom bool
}

func (f *Floor) At(x, y int) *Cell {
	if x < 0 || y < 0 || x >= f.W || y >= f.H {
		return nil
	}
	return &f.Cells[y*f.W+x]
}

func (c *Cell) Solid() bool {
	switch c.K {
	case Wall, Pebble, HardRock, GreatRock, ShutChest, OpenChest, Lift:
		return true
	}
	return false
}

// Stop is every how many floors the elevator halts.
const Stop = 5

// Floor returns a storey; it stays as it was left until the night, then the mine shifts.
func (s *State) Floor(mine string, n int) *Floor {
	k := mine + strconv.Itoa(n)
	if f := s.floors[k]; f != nil {
		return f
	}
	f := dig(s, mine, n)
	if s.floors == nil {
		s.floors = map[string]*Floor{}
	}
	s.floors[k] = f
	return f
}

// Descend enters a storey and remembers how deep one has been.
func (s *State) Descend(mine string, n int) *Floor {
	m := s.db.Mines[mine]
	n = min(n, m.Floors)
	if n > s.Count["sau:"+mine] {
		s.Count["sau:"+mine] = n
	}
	return s.Floor(mine, n)
}

// Stops lists the floors the elevator of a mine reaches now.
func (s *State) Stops(mine string) []int {
	var o []int
	for n := Stop; n <= s.Count["sau:"+mine]; n += Stop {
		o = append(o, n)
	}
	return o
}

func pick(r *rand.Rand, l []data.Lode, n int) string {
	sum := 0
	for _, q := range l {
		if n >= q.From && n <= q.To {
			sum += q.Weight
		}
	}
	if sum == 0 {
		return ""
	}
	k := r.IntN(sum)
	for _, q := range l {
		if n >= q.From && n <= q.To {
			if k -= q.Weight; k < 0 {
				return q.ID
			}
		}
	}
	return ""
}

// dig lays out a storey: a few caves joined by passages, rocks with something in them, a way down under the earth.
func dig(s *State, mine string, n int) *Floor {
	m := s.db.Mines[mine]
	seed := uint64(n)
	for _, c := range mine {
		seed = seed*131 + uint64(c)
	}
	r := rand.New(rand.NewPCG(s.Seed^seed, uint64(s.Day)*2654435761+7))
	f := &Floor{Mine: mine, N: n, W: 30 + r.IntN(7), H: 17 + r.IntN(4), Look: m.Look(n), Bottom: n >= m.Floors, Bats: 1 + r.IntN(2) + n/40}
	f.Cells = make([]Cell, f.W*f.H)
	hole := func(cx, cy, rx, ry float64) {
		for y := 3; y < f.H-1; y++ {
			for x := 1; x < f.W-1; x++ {
				if dx, dy := (float64(x)-cx)/rx, (float64(y)-cy)/ry; dx*dx+dy*dy <= 1 {
					f.At(x, y).K = Earth
				}
			}
		}
	}
	var at [][2]float64
	for i, k := 0, 5+r.IntN(4); i < k; i++ {
		c := [2]float64{4 + r.Float64()*float64(f.W-8), 6 + r.Float64()*float64(f.H-9)}
		hole(c[0], c[1], 3+r.Float64()*3.4, 2.2+r.Float64()*2.4)
		if i > 0 {
			p := at[i-1]
			for t := 0.; t <= 1; t += .02 {
				hole(p[0]+(c[0]-p[0])*t, p[1]+(c[1]-p[1])*t, 1.5, 1.5)
			}
		}
		at = append(at, c)
	}
	// a wall needs a face two tiles high: fill slits
	for y := 1; y < f.H-2; y++ {
		for x := 0; x < f.W; x++ {
			if f.At(x, y).K == Earth && f.At(x, y+1).K == Wall && f.At(x, y+2).K == Earth {
				f.At(x, y+1).K = Earth
			}
		}
	}
	var free [][2]int
	for y := 0; y < f.H; y++ {
		for x := 0; x < f.W; x++ {
			if f.At(x, y).K == Earth {
				free = append(free, [2]int{x, y})
			}
		}
	}
	r.Shuffle(len(free), func(i, j int) { free[i], free[j] = free[j], free[i] })
	f.X, f.Y = free[0][0], free[0][1]
	for _, c := range free { // arrive under a wall, where the rope can hang
		if f.At(c[0], c[1]-1).K == Wall && f.At(c[0]-1, c[1]).K == Earth && f.At(c[0]+1, c[1]).K == Earth && f.At(c[0], c[1]+1).K == Earth {
			f.X, f.Y = c[0], c[1]
			break
		}
	}
	f.At(f.X, f.Y).K = Rope
	far := func(c [2]int) int { return max(abs(c[0]-f.X), abs(c[1]-f.Y)) }
	take := func(least int) *Cell {
		for i, c := range free {
			if q := f.At(c[0], c[1]); q.K == Earth && q.Item == "" && far(c) >= least {
				free = append(free[:i], free[i+1:]...)
				return q
			}
		}
		return &Cell{}
	}
	if n%Stop == 0 {
		q := take(3)
		q.K = Lift
	}
	chest := m.Chests[strconv.Itoa(n)]
	if chest != "" && s.Count["ruong:"+mine+":"+strconv.Itoa(n)] == 0 || r.IntN(100) < 5 {
		*take(6) = Cell{K: ShutChest}
	}
	for i := 0; i < 1+r.IntN(3) && !f.Bottom; i++ {
		take(3).K = Crack
	}
	for i, k := 0, len(free)*(20+r.IntN(12))/100; i < k; i++ {
		q := take(2)
		q.K, q.N = Pebble, 1
		if r.IntN(100) < 30*s.Pct("quang")/100 {
			q.Item = pick(r, m.Ore, n)
		}
		if x := r.IntN(100); n > 45 && x < 14 {
			q.K, q.N = GreatRock, 2+r.IntN(2)
		} else if n > 12 && x < 32 {
			q.K, q.N = HardRock, 1+r.IntN(2)
		}
		if q.Item == "" {
			q.Item = "da"
		}
	}
	for i, k := 0, len(free)*7/100; i < k; i++ {
		take(1).Item = pick(r, m.Earth, n)
	}
	if !f.Bottom {
		f.hide(r)
	}
	return f
}

// hide puts the way down under a patch of earth that one can walk to without breaking anything.
func (f *Floor) hide(r *rand.Rand) {
	step := map[[2]int]int{{f.X, f.Y}: 0}
	q := [][2]int{{f.X, f.Y}}
	for i := 0; i < len(q); i++ {
		for _, d := range [4][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}} {
			p := [2]int{q[i][0] + d[0], q[i][1] + d[1]}
			if c := f.At(p[0], p[1]); c != nil && c.K == Earth {
				if _, ok := step[p]; !ok {
					step[p] = step[q[i]] + 1
					q = append(q, p)
				}
			}
		}
	}
	far := q[min(len(q)-1, max(1, len(q)/2)):] // the farther half, in order of distance
	p := far[r.IntN(len(far))]
	f.At(p[0], p[1]).Item = "@thang"
}

func abs(v int) int { return max(v, -v) }

// strike works a cell of the mine: the hoe finds what lies under the earth, the hammer what sits in the rock.
func (f *Floor) strike(s *State, tool string, power, x, y int) Work {
	c := f.At(x, y)
	if c == nil {
		return Work{}
	}
	switch {
	case tool == "cuoc" && c.K == Crack:
		return Work{Sound: "sut", Hit: true, Say: "Đất rỗng! Chỗ này bước vào là sụt."}
	case tool == "cuoc" && c.K == Earth:
		it := c.Item
		*c = Cell{K: Dug}
		s.Count["dao"]++
		switch it {
		case "":
			return Work{Sound: "cuoc", Hit: true}
		case "@thang":
			c.K = Ladder
			return Work{Sound: "thang", Hit: true, Stair: true}
		}
		return Work{Sound: "cuoc", Hit: true, Give: []Stack{{it, 1, 0}}}
	case tool == "cuoc" && (c.K == Pebble || c.K == HardRock || c.K == GreatRock):
		return Work{Sound: "cham"}
	case tool == "bua":
		hits := uint8(1)
		switch c.K {
		case Pebble:
		case HardRock:
			if hits = 5; s.Tools["bua"] < data.Silver {
				return Work{Sound: "cham", Say: "Đá cứng quá. Chắc phải búa bạc."}
			}
		case GreatRock:
			if hits = 9; s.Tools["bua"] < data.Gold {
				return Work{Sound: "cham", Say: "Tảng này phải búa vàng mới nứt."}
			}
		default:
			return Work{}
		}
		if c.Hits += uint8(power); c.Hits < hits {
			return Work{Sound: "bua", Hit: true}
		}
		give := Stack{c.Item, c.N, 0}
		if s.boon("khoang") && s.Rand2(s.Count["dap"]).IntN(100) < 18 {
			give.N *= 2
		}
		*c = Cell{K: Earth}
		s.Count["dap"]++
		return Work{Sound: "vo_bua", Hit: true, Give: []Stack{give}}
	}
	return Work{}
}

// Fall drops the player through a crack and says to which floor.
func (s *State) Fall(f *Floor) int {
	n := 2 + s.Rand2(f.N).IntN(4)
	hurt := 4 + 2*n
	if s.Count["mo_on"] > 0 { // Tùng has shown him how to land
		hurt /= 2
	}
	s.Heal(-hurt, 3)
	s.Count["sut"]++
	return min(s.db.Mines[f.Mine].Floors, f.N+n)
}

// Rand2 is a day's dice with one more thing to depend on, so that repeating the same act on the same day has other luck.
func (s *State) Rand2(salt int) *rand.Rand {
	s.Count["xuc_xac"]++
	return rand.New(rand.NewPCG(s.Seed+uint64(salt)*7919, uint64(s.Day)<<24+uint64(s.Count["xuc_xac"])))
}

// Loot is what a chest gave.
type Loot struct {
	Money int
	Item  string
	Dish  *data.Dish
	Curse string // a cursed tool
	Say   string // why it stays shut
}

// OpenChest takes what is in a chest; the ones that belong to a floor are full only once.
func (s *State) OpenChest(f *Floor, c *Cell) Loot {
	key := "ruong:" + f.Mine + ":" + strconv.Itoa(f.N)
	what, r := s.db.Mines[f.Mine].Chests[strconv.Itoa(f.N)], s.Rand2(f.N)
	if s.Count[key] > 0 {
		what = ""
	}
	if what == "" { // an ordinary one
		switch x := r.IntN(100); {
		case x < 45:
			what = "xu:" + strconv.Itoa((60+r.IntN(140))*(1+f.N/12))
		case x < 60:
			what = "mon"
		default:
			what = pick(r, s.db.Mines[f.Mine].Ore, min(s.db.Mines[f.Mine].Floors, f.N+20))
		}
	} else {
		defer func() {
			if c.K == OpenChest {
				s.Count[key] = 1
			}
		}()
	}
	a, b, _ := strings.Cut(what, ":")
	l := Loot{}
	switch a {
	case "xu":
		l.Money, _ = strconv.Atoi(b)
		s.Money += l.Money
	case "nguyen":
		if l.Say = s.Curse(b); l.Say != "" {
			return l
		}
		l.Curse = b
	case "mon":
		if l.Dish = s.Secret(); l.Dish == nil {
			l.Money = 300 + 40*f.N
			s.Money += l.Money
		}
	default:
		if s.Add(a, 1, 0) > 0 {
			l.Say = "Túi đồ đầy rồi."
			return l
		}
		l.Item = a
	}
	c.K = OpenChest
	s.Count["ruong"]++
	return l
}

// Secret writes a recipe in the book that is not there yet; nil when all are known.
func (s *State) Secret() *data.Dish {
	var l []*data.Dish
	for _, d := range s.db.Dishes {
		if !s.Knows(d.ID) {
			l = append(l, d)
		}
	}
	if len(l) == 0 {
		return nil
	}
	d := l[s.Rand2(len(l)).IntN(len(l))]
	s.Learn(d.ID)
	return d
}
