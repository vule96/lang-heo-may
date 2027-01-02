// Package sim holds the rules of the farm: pure state and arithmetic, no drawing, so a program can play it too.
package sim

import (
	"heomay/internal/data"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

func number(n int) string { return strconv.Itoa(n) }

// Version of the save format. Raise it when a field changes meaning and add a step to migrate.
const Version = 1

const (
	DaysInSeason = 30
	Morning      = 6 * 60
	PassOut      = 26 * 60 // two in the morning
	Collect      = 17 * 60
)

type Stack struct {
	ID string `json:"i"`
	N  int    `json:"n"`
	Q  int    `json:"q,omitempty"` // 0 plain, 1 good, 2 fine, 3 gold
}

// Rel is how one villager stands with the player. 100 points make a heart, ten hearts at most.
type Rel struct {
	Pts    int  `json:"p,omitempty"`
	Met    bool `json:"m,omitempty"`
	Talked bool `json:"t,omitempty"` // today
	Gifted bool `json:"g,omitempty"` // today
}

func (r *Rel) Hearts() int { return r.Pts / 100 }

type State struct {
	Version  int
	Name     string
	Farm     string
	Seed     uint64
	Day      int // days since the first of spring, year one
	Min      float64
	Weather  string // nang, mua, bao, tuyet, bao_tuyet
	Tomorrow string
	Money    int
	Stam     int
	StamMax  int
	Tired    int // 0..100, hidden; the face and a hint show it
	Eaten    int `json:",omitempty"` // strength that food has given today
	Bag      []Stack
	Chest    []Stack
	Bin      []Stack
	Water    int            // left in the can
	Tools    map[string]int // tool -> tier
	Fodder   int
	Tiles    []Tile
	Rels     map[string]*Rel
	Count    map[string]int // everything worth counting: tilled, shipped:cu_cai, day events, answers given
	Sold     []Sale         // today's shipments, shown before sleeping
	Earned   int            // over all time
	TV       int            // instalment of the serial already seen

	Order   *Order         // a tool at the smith's
	Job     *Job           // what the carpenters build
	Built   string         // finished last night, told in the morning
	Fridge  []Stack        // comes with the kitchen
	Rack    []Stack        // tools only
	Jars    []Jar          // for pickles, wine, jam and tea
	Logs    []Log          // stumps and rocks in the woods and on the mountain
	Glass   []Tile         // the bed in the greenhouse
	Finds   []Find         // what lies about in the open today
	Pond    map[string]int // fish in the farm's pond
	PondFed int            // days of food left in it
	Rooms   []Placed       // furniture
	Paint   [3]int         // colours of walls, floor and roof
	Beasts  []*Beast
	Eggs    []Egg          // in the straw
	Nests   [Brood]Nest    // being hatched
	Trough  map[string]int // portions in the troughs of a barn
	Grain   int            // portions of poultry feed in store; Fodder is the hay
	News    []News         // of the animals, for this morning
	Hives   []Hive
	Trays   []Tray // of silkworms

	Wife    *Wife               `json:",omitempty"`
	Kids    []*Kid              `json:",omitempty"`
	Fiancee string              `json:",omitempty"` // who has taken the betel tray
	WedDay  int                 `json:",omitempty"`
	Duyen   map[string]int      // girl -> how far she and the other man have come, 0..1000
	Board   []*Asked            // favours that hang in the square
	Taken   []*Asked            // favours the player has promised
	Public  *Job                // what the village builds together
	Crew    []*Hand             // little folk hired for the farm
	Morn    []string            // what happened in the night among people: the morning tells it in this order
	Escort  *Escort             `json:",omitempty"`
	Omen    string              `json:",omitempty"` // an event that waits somewhere today
	Tries   int                 `json:",omitempty"` // and for how many days it has waited
	Later   []Later             `json:",omitempty"`
	Diary   []Entry             `json:",omitempty"`
	Bulk    *Bulk               `json:",omitempty"`
	Trends  []Trend             `json:",omitempty"`
	Lost    *Beast              `json:",omitempty"` // has run away
	Flocks  map[string][]*Beast `json:",omitempty"` // the neighbours' animals
	Litters []*Litter           `json:",omitempty"` // of theirs and the player's own
	Dig     *Treasure           `json:",omitempty"`
	Fairs   map[string]*Fair    `json:",omitempty"` // the feasts of this year and of the last one
	Bazaar  *Bazaar             `json:",omitempty"` // the next market
	Trade   map[string]float64  `json:",omitempty"` // what his own stand has brought lately, by kind of goods
	Sign    string              `json:",omitempty"` // the kind of goods the board over the market gate speaks of
	Boats   []*Voyage           `json:",omitempty"` // traders on their way here, or here
	Parcels []*Parcel           `json:",omitempty"` // what they have taken along
	Years   []*Year             `json:",omitempty"` // from the second on
	Laws    []*Law              `json:",omitempty"` // customs in force, the oldest first
	Motions []Motion            `json:",omitempty"` // customs somebody asks for this winter
	held    map[string]*data.Feast
	floors  map[string]*Floor

	db *data.DB
}

type Sale struct {
	Stack
	Xu int
}

// New starts a farm nobody has touched for years.
func New(db *data.DB, name, farm string, seed uint64) *State {
	s := &State{Version: Version, Name: name, Farm: farm, Seed: seed, Min: Morning, Weather: "nang", Money: 500, Stam: Fit, StamMax: Fit, Bag: make([]Stack, 24), Chest: make([]Stack, 40),
		Tools: map[string]int{"cuoc": 0, "liem": 0, "riu": 0, "bua": 0, "binh_tuoi": 0}, Rels: map[string]*Rel{}, Count: map[string]int{"suc_moi": 1}, db: db}
	for i, t := range []string{"cuoc", "liem", "riu", "bua", "binh_tuoi"} {
		s.Bag[i] = Stack{ID: t, N: 1}
	}
	s.Add("hat_cu_cai", 2, 0)
	s.Tomorrow = "nang"
	s.wildField()
	s.Attach(db)
	s.scatter()
	return s
}

// Attach gives a loaded state its data and repairs what older versions did not have.
func (s *State) Attach(db *data.DB) {
	s.db = db
	if s.Rels == nil {
		s.Rels = map[string]*Rel{}
	}
	if s.Count == nil {
		s.Count = map[string]int{}
	}
	if s.Count["suc_moi"] == 0 { // farms from before 1.4.1 began with a hundred
		s.Count["suc_moi"] = 1
		s.Stam, s.StamMax = s.Stam+Fit-100, s.StamMax+Fit-100
	}
	if s.Pond == nil {
		s.Pond = map[string]int{}
	}
	if s.Trough == nil {
		s.Trough = map[string]int{}
	}
	if s.Duyen == nil {
		s.Duyen = map[string]int{}
	}
	if s.Wife != nil && db.People[s.Wife.ID] == nil {
		s.Wife = nil
	}
	s.Beasts = slices.DeleteFunc(s.Beasts, func(b *Beast) bool { return db.Kinds[b.Kind] == nil })
	s.settleHerds()
	for _, b := range s.Beasts { // from before coats were noticed
		s.Notice(b.Kind, b.Coat)
	}
	for l, n := range map[*[]Stack]int{&s.Fridge: 24, &s.Rack: 16} { // both came with the second version of the game
		if len(*l) == 0 {
			*l = make([]Stack, n)
		}
	}
	if len(s.Jars) == 0 {
		s.Jars = make([]Jar, 1)
	}
	// the maps have been laid anew since some of these were saved: nothing may lie where a wall or a pond is now
	all := len(s.Logs)
	s.Logs = slices.DeleteFunc(s.Logs, func(l Log) bool {
		m := db.Maps[l.Map]
		return m == nil || !m.Reached(l.X, l.Y) || !clear(m, l.X, l.Y)
	})
	if s.Logs == nil || len(s.Logs) < all {
		s.regrow(rand.New(rand.NewPCG(s.Seed, 77)), true)
	}
	s.Finds = slices.DeleteFunc(s.Finds, func(f Find) bool {
		m := db.Maps[f.Map]
		return m == nil || f.ID != "sao_mai" && (!m.Reached(f.X/16, f.Y/16) || !open2(m, f.X/16, f.Y/16))
	})
	for i := range s.Eggs {
		if e := &s.Eggs[i]; barred(db.Maps[s.Barn(e.House)], e.X, e.Y) {
			e.X, e.Y = straw(db.Maps[s.Barn(e.House)], rand.New(rand.NewPCG(s.Seed, uint64(i))))
		}
	}
	s.rearrange()
	for _, p := range db.Projects {
		if p.Given && s.Count["xay:"+p.ID] == 0 {
			s.Raise(p)
		}
	}
	if len(s.Tiles) != FieldW*FieldH {
		t := make([]Tile, FieldW*FieldH)
		copy(t, s.Tiles)
		s.Tiles = t
	}
	for _, l := range [][]Stack{s.Bag, s.Chest, s.Fridge, s.Rack} {
		for k := range l { // things that no longer exist become empty slots
			if l[k].N > 0 && db.Items[l[k].ID] == nil {
				l[k] = Stack{}
			}
		}
	}
	s.recall()
	s.settleYears()
	s.fairs()
	s.Boats = slices.DeleteFunc(s.Boats, func(v *Voyage) bool { return db.Land(v.Land) == nil })
	s.Parcels = slices.DeleteFunc(s.Parcels, func(p *Parcel) bool {
		if scene, ok := strings.CutPrefix(p.ID, "@"); ok {
			return db.Cuts[scene] == nil
		}
		return db.Land(p.Land) == nil || db.Items[p.ID] == nil
	})
	s.bazaar()
	s.Version = Version
}

func (s *State) DB() *data.DB     { return s.db }
func (s *State) Year() int        { return s.Day/(DaysInSeason*4) + 1 }
func (s *State) Season() int      { return s.Day / DaysInSeason % 4 }
func (s *State) Date() int        { return s.Day%DaysInSeason + 1 }
func (s *State) Weekday() int     { return s.Day % 7 }
func (s *State) Wet() bool        { return s.Weather == "mua" || s.Weather == "bao" }
func (s *State) Storm() bool      { return s.Weather == "bao" || s.Weather == "bao_tuyet" }
func (s *State) Snow() bool       { return s.Weather == "tuyet" || s.Weather == "bao_tuyet" }
func (s *State) Clock() int       { return int(s.Min) }
func (s *State) Rand() *rand.Rand { return rand.New(rand.NewPCG(s.Seed, uint64(s.Day)*7919+17)) }

// Rel of a person, created on first use.
func (s *State) Rel(id string) *Rel {
	r := s.Rels[id]
	if r == nil {
		r = &Rel{}
		s.Rels[id] = r
	}
	return r
}

// Warm changes how someone feels, between nothing and ten hearts. A girl's heart waits for the next step of her story.
func (s *State) Warm(id string, pts int) {
	r, top := s.Rel(id), Won
	if pts > 0 {
		pts = max(1, pts*s.Pct("than")/100)
	}
	if p := s.db.People[id]; p != nil && p.Love {
		top = max(r.Pts, s.Ceiling(p))
	}
	r.Pts = min(top, max(0, r.Pts+pts))
}

func maxStack(i *data.Item) int {
	if i.Gear() {
		return 1
	}
	return 99
}

// Room says how many of a thing would still fit.
func (s *State) Room(id string, q int) int {
	i := s.db.Items[id]
	if i == nil {
		return 0
	}
	if i.Kind == "do_nha" {
		return 99
	}
	m, n := maxStack(i), 0
	for _, b := range s.Bag {
		if b.N == 0 {
			n += m
		} else if b.ID == id && b.Q == q {
			n += m - b.N
		}
	}
	return n
}

// Add puts things in the bag and returns how many did not fit.
func (s *State) Add(id string, n, q int) int {
	switch i := s.db.Items[id]; {
	case i == nil:
	case i.Mineral():
		s.Count["dao:"+id] = 1
	case i.Kind == "do_nha": // furniture is carried straight to the attic
		for range n {
			s.Rooms = append(s.Rooms, Placed{ID: id, Out: true})
		}
		s.Count["noi_that"] += n
		return 0
	}
	return put(s.db, s.Bag, id, n, q)
}

// Store puts things in the chest, the fridge or the rack and returns how many did not fit.
func (s *State) Store(l []Stack, id string, n, q int) int { return put(s.db, l, id, n, q) }

func put(db *data.DB, bag []Stack, id string, n, q int) int {
	i := db.Items[id]
	if i == nil {
		return n
	}
	m := maxStack(i)
	for k := range bag {
		if b := &bag[k]; b.N > 0 && b.ID == id && b.Q == q && b.N < m {
			t := min(n, m-b.N)
			b.N, n = b.N+t, n-t
		}
	}
	for k := range bag {
		if b := &bag[k]; b.N == 0 && n > 0 {
			t := min(n, m)
			*b, n = Stack{id, t, q}, n-t
		}
	}
	return n
}

// Has counts a thing over all qualities.
func (s *State) Has(id string) int {
	n := 0
	for _, b := range s.Bag {
		if b.ID == id {
			n += b.N
		}
	}
	return n
}

// Take removes n of a thing, the plainest first; false and nothing happens when there are too few.
func (s *State) Take(id string, n int) bool {
	if s.Has(id) < n {
		return false
	}
	for q := 0; q < 4 && n > 0; q++ {
		for k := range s.Bag {
			if b := &s.Bag[k]; b.ID == id && b.Q == q && n > 0 {
				t := min(n, b.N)
				n -= t
				s.TakeAt(k, t)
			}
		}
	}
	return true
}

// Stock counts a thing in the bag and in the chest at home: craftsmen send a boy to fetch what lies there.
func (s *State) Stock(id string) int {
	n := s.Has(id)
	for _, b := range s.Chest {
		if b.ID == id {
			n += b.N
		}
	}
	return n
}

// Draw takes n of a thing out of the bag, then out of the chest.
func (s *State) Draw(id string, n int) {
	k := min(n, s.Has(id))
	s.Take(id, k)
	n -= k
	for i := range s.Chest {
		if b := &s.Chest[i]; b.ID == id && n > 0 {
			t := min(n, b.N)
			if n, b.N = n-t, b.N-t; b.N == 0 {
				*b = Stack{}
			}
		}
	}
}

// TakeAt removes n things from one slot.
func (s *State) TakeAt(k, n int) {
	b := &s.Bag[k]
	if b.N -= n; b.N <= 0 {
		*b = Stack{}
	}
}

// Tidy sorts everything after the first eight slots: tools, seeds, then the rest by kind and name.
func (s *State) Tidy() {
	old := append([]Stack{}, s.Bag[8:]...)
	for k := 8; k < len(s.Bag); k++ {
		s.Bag[k] = Stack{}
	}
	for _, kinds := range [][]string{{"dung_cu"}, {"do_nghe"}, {"hat", "cay_giong"}, nil} {
		for len(old) > 0 {
			best := -1
			for i, b := range old {
				if b.N == 0 || kinds != nil && !in(kinds, s.db.Items[b.ID].Kind) {
					continue
				}
				if best < 0 || less(s.db, b, old[best]) {
					best = i
				}
			}
			if best < 0 {
				break
			}
			put(s.db, s.Bag[8:], old[best].ID, old[best].N, old[best].Q)
			old = append(old[:best], old[best+1:]...)
		}
	}
}

func in(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func less(db *data.DB, a, b Stack) bool {
	x, y := db.Items[a.ID], db.Items[b.ID]
	if x.Kind != y.Kind {
		return x.Kind < y.Kind
	}
	if x.ID != y.ID {
		return x.ID < y.ID
	}
	return a.Q > b.Q
}

// Price of one thing when sold. Better quality is worth a quarter, a half, twice as much.
func (s *State) Price(id string, q int) int {
	i := s.db.Items[id]
	if i == nil {
		return 0
	}
	p := i.Price * [4]int{100, 125, 150, 200}[q] / 100 * s.trend(id) / 100
	if g := s.sort(i); g != "" {
		p = p * s.Pct("gia_"+g) / 100
	}
	if s.boon("con_trung") && s.db.Bugs[id] != nil {
		p *= 2
	}
	return p
}

// Spend uses strength. When none is left the work goes into tiredness instead. False = too worn out to lift a tool.
func (s *State) Spend(n int) bool {
	n = s.part("suc", n, s.Pct("suc"))
	s.Count["suc_ngay"] += n
	if s.Stam >= n {
		s.Stam -= n
		return true
	}
	s.Tired = min(100, s.Tired+(n-s.Stam)*3)
	s.Stam = 0
	return s.Tired < 100
}

// Fit is the strength of a newcomer. Ten berries add a hundred to it, days of hard work up to Hardy.
const Fit, Hardy = 150, 50

// harden makes him stronger after every eighth day of real work.
func (s *State) harden() {
	if s.Count["suc_ngay"] >= 60 {
		if s.Count["ngay_lam"]++; s.Count["ngay_lam"]%8 == 0 && s.Count["ngay_lam"]/8*5 <= Hardy {
			s.StamMax += 5
			s.Stam += 5
			s.Morn = append(s.Morn, "khoe_ra")
		}
	}
	delete(s.Count, "suc_ngay")
}

// Full is the strength that food gives in one day; what is eaten beyond that hardly helps any more.
const Full = 220

// Eat something from a slot; gain is the strength it gave.
func (s *State) Eat(k int) (gain int, ok bool) {
	i := s.db.Items[s.Bag[k].ID]
	if s.Bag[k].N == 0 || i == nil || !i.Eat() {
		return 0, false
	}
	gain = i.Heal
	if s.boon("mon") && s.db.Dish[i.ID] != nil {
		gain = gain * 5 / 4
	}
	if gain > 0 && i.Kind != "thuoc" {
		good := min(gain, max(0, Full-s.Eaten))
		s.Eaten += gain
		gain = good + (gain-good)/4
	}
	s.Heal(gain, i.Tire)
	if i.ID == "sao_mai" {
		s.StamMax = min(Fit+100+Hardy, s.StamMax+10)
		s.Stam = s.StamMax
	}
	s.Count["eat"]++
	s.TakeAt(k, 1)
	return gain, true
}

// Heal adds strength and changes tiredness (negative = rest).
func (s *State) Heal(stam, tired int) {
	s.Stam = min(s.StamMax, max(0, s.Stam+stam))
	s.Tired = min(100, max(0, s.Tired+tired))
}

// Tick lets outdoor time pass and reports the moments the world must answer to.
func (s *State) Tick(minutes float64) (collect, collapse bool) {
	was := s.Min
	s.Min += minutes
	s.toil(minutes)
	if was < Collect && s.Min >= Collect {
		collect = true
	}
	if f := s.Feast(); s.Min >= 24*60 && int(was)/30 != int(s.Min)/30 && (f == nil || f.To < 24*60) { // every half hour past midnight costs, but not on the night when nobody sleeps
		s.Heal(-2, 4)
	}
	if s.Wet() && int(was)/60 != int(s.Min)/60 {
		s.Tired = min(100, s.Tired+1)
	}
	return collect, s.Min >= PassOut || s.Tired >= 100
}

// Ship empties the bin and pays.
func (s *State) Ship() int {
	sum := 0
	for _, b := range s.Bin {
		if b.N == 0 {
			continue
		}
		x := s.Price(b.ID, b.Q) * b.N
		if o := s.Bulk; o != nil && o.Item == b.ID { // part of the great order
			n := min(b.N, o.Left)
			x += s.Price(b.ID, b.Q) * n * (o.Pct - 100) / 100
			if o.Left -= n; o.Left == 0 {
				s.Bulk = nil
				s.After(1, "don_hang.xong")
			}
		}
		s.Sold = append(s.Sold, Sale{b, x})
		s.Count["ship:"+b.ID] += b.N
		sum += x
	}
	s.Bin = s.Bin[:0]
	s.Money += sum
	s.Earned += sum
	return sum
}

// Open tells whether a shop is open now.
func (s *State) Open(sh *data.Shop) bool {
	for _, d := range sh.Rest {
		if d == s.Weekday() {
			return false
		}
	}
	m, f := s.Clock(), func(v int) int { return v/100*60 + v%100 }
	if q := s.Feast(); q != nil && m >= q.From-30 && m < q.To && s.db.People[sh.ID] == nil { // everybody is at the feast; a pedlar has his shop with him
		return false
	}
	if from, to := s.MarketHours(); s.Shut(sh.ID) || len(sh.Staff) == 1 && m >= from && m < to && s.StandOf(sh.Staff[0]) != nil && s.Trading(sh.Staff[0]) != "" { // or its only keeper is at the market
		return false
	}
	shut := f(sh.Open[1])
	if s.Law("tat_den") != nil {
		shut = min(shut, 22*60)
	}
	return !s.Storm() && m >= f(sh.Open[0]) && m < shut
}

// Good is one line of a shop's list today.
type Good struct {
	Item *data.Item
	Cost int
}

// Goods lists what a shelf offers today: "@hat" stands for this season's seeds, "@hat_sau" for the next one's,
// "@cay" for saplings.
func (s *State) Goods(list []string) []Good {
	var o []Good
	add := func(id string) {
		if i := s.db.Items[id]; i != nil && s.canBuy(id) {
			c := i.Buy
			if c == 0 { // what no shop has: a stand at the market asks twice what the thing would bring
				c = i.Price * 2
			}
			o = append(o, Good{i, c})
		}
	}
	for _, g := range list {
		switch g {
		case "@hat":
			for _, c := range s.db.CropL {
				if c.Grows(s.Season()) && !c.Rare {
					add("hat_" + c.ID)
				}
			}
			if s.Season() == 3 { // nothing grows in winter but people like to look ahead
				for _, c := range s.db.CropL {
					if c.Grows(0) && !c.Rare {
						add("hat_" + c.ID)
					}
				}
			}
		case "@hat_sau": // a season early, and dearer
			for _, c := range s.db.CropL {
				if se := s.Season(); c.Grows((se+1)%4) && !c.Grows(se) && !c.Rare {
					i := s.db.Items["hat_"+c.ID]
					o = append(o, Good{i, i.Buy * 5 / 4})
				}
			}
		case "@cay":
			for _, f := range s.db.FruitL {
				add("cay_" + f.ID)
			}
		default:
			add(g)
		}
	}
	return o
}

func (s *State) canBuy(id string) bool {
	switch id {
	case "gui_may":
		return len(s.Bag) < 32
	case "gui_song":
		return len(s.Bag) == 32
	case "ruong_lim":
		return len(s.Chest) < 120
	case "tu_lanh_lon":
		return s.Count["nha"] > 0 && len(s.Fridge) < 72
	case "kho_do":
		return len(s.Rack) < 32
	case "chum_sanh":
		return len(s.Jars) < 6
	case "bep_chao", "bep_lo", "bep_xay":
		return s.Count["nha"] > 0 && s.Count["bep:"+id[4:]] == 0
	case "vot", "coi", "dia":
		return s.Has(id) == 0
	case "ban_chai", "binh_sua", "keo_xen":
		return !s.Owns(id)
	case "coi_trau":
		return s.Has(id) == 0 && s.Courts()
	case "nong_tre":
		return len(s.Trays) < MaxTrays
	case "thung_ong":
		return len(s.Hives) < MaxHives
	case "sao_mai": // there is only one to be had for money
		return s.Count["mua:sao_mai"] == 0
	}
	return true
}

// Shelf lists the goods of a shop; some keepers take less from whoever has stood by them.
func (s *State) Shelf(sh *data.Shop, tab int) []Good {
	l := s.Goods(sh.Groups[tab].Goods)
	for i := range l {
		l[i].Cost -= l[i].Cost * s.Count["giam:"+sh.ID] / 100
		l[i].Cost = l[i].Cost * s.Pct("gia_mua") / 100
	}
	return l
}

// Buy pays for n things. Upgrades act at once instead of going into the bag.
func (s *State) Buy(g Good, n int) string {
	if s.Money < g.Cost*n {
		return "Không đủ tiền."
	}
	if g.Item.Kind == "nang_cap" {
		s.Money -= g.Cost
		s.upgrade(g.Item.ID)
		s.Count["mua:"+g.Item.ID]++
		return ""
	}
	if s.Room(g.Item.ID, 0) < n {
		return "Túi đồ đầy rồi."
	}
	s.Money -= g.Cost * n
	s.Add(g.Item.ID, n, 0)
	s.Count["buy"] += n
	s.Count["mua:"+g.Item.ID] += n
	return ""
}

// Gift gives one thing from a slot. The answer is thich, ghet, thuong or, on a birthday, sinh_nhat.
func (s *State) Gift(p *data.Person, k int) string {
	id, r := s.Bag[k].ID, s.Rel(p.ID)
	s.TakeAt(k, 1)
	r.Gifted = true
	res, pts := "qua", 25
	switch {
	case in(p.Likes, id):
		res, pts = "thich", 70
	case in(p.Hates, id):
		res, pts = "ghet", -40
	case s.db.Items[id].Kind == "vat_lieu" || id == "co_dai" || s.db.Items[id].Heal < 0:
		res, pts = "ghet", -25
	}
	if s.Birthday(p) && res != "ghet" {
		res, pts = "sinh_nhat", pts*3
	}
	s.Warm(p.ID, pts)
	s.Count["gift"]++
	if w := s.Wife; w != nil && w.ID == p.ID {
		s.Please(map[string]int{"thich": 16, "qua": 9, "ghet": -10, "sinh_nhat": 35}[res])
		w.Kept = max(w.Kept, s.Anniversary())
	} else if w != nil && p.Love { // a village has eyes
		s.Please(-10)
	}
	return res
}

func (s *State) Birthday(p *data.Person) bool {
	return p.Birth[0] == s.Season() && p.Birth[1] == s.Date()
}

// Greet counts the first talk of the day.
func (s *State) Greet(p *data.Person) (first bool) {
	r := s.Rel(p.ID)
	first = !r.Met
	r.Met = true
	if !r.Talked {
		r.Talked = true
		n := 10
		if s.boon("chuyen") { // he has something to tell
			n = 15
		}
		s.Warm(p.ID, n)
		s.Count["talk"]++
		if first {
			s.Count["met"]++
		}
	}
	return first
}

// chance of rain, storm per season; snow in winter.
var sky = [4][2]int{{22, 0}, {14, 6}, {20, 0}, {33, 7}}

func (s *State) roll(day int) string {
	r := rand.New(rand.NewPCG(s.Seed^0x5eed, uint64(day)))
	if day < 3 || day%DaysInSeason == 0 {
		return "nang"
	}
	se, n := day/DaysInSeason%4, r.IntN(100)
	if s.FeastOn(day) != nil { // the village has never had to call off a feast
		if se == 3 && n < 35*s.pctOn("tuyet", day)/100 {
			return "tuyet"
		}
		return "nang"
	}
	p := sky[se]
	p[1] = p[1]*s.pctOn("bao", day)/100 + s.sumOn("+bao", day)
	p[0] = p[0] * s.pctOn(map[bool]string{true: "tuyet", false: "mua"}[se == 3], day) / 100
	if n := s.sumOn("+ret_som", day); n > 0 && se == 2 && day%DaysInSeason >= DaysInSeason-n && r.IntN(100) < 40 {
		return "tuyet"
	}
	switch {
	case n < p[1]:
		if se == 3 {
			return "bao_tuyet"
		}
		return "bao"
	case n < p[0]+p[1]:
		if se == 3 {
			return "tuyet"
		}
		return "mua"
	}
	return "nang"
}

// Sleep ends the day: the later to bed, the less it helps. faint = carried to the clinic.
func (s *State) Sleep(faint bool) {
	if s.Min < Collect || len(s.Bin) > 0 {
		s.Ship() // things put in after the cart left are fetched at dawn, before the day is counted
	}
	late := max(0, int(s.Min)-22*60) / 60
	switch {
	case faint:
		s.Stam, s.Tired = s.StamMax/2, 40
		s.Money -= min(s.Money, s.Money/10)
		s.Count["faint"]++
		s.Count["faint_day"] = s.Day + 1
	default:
		s.Stam = min(s.StamMax, s.Stam+s.StamMax*max(30, 100-15*late)/100)
		s.Tired = max(0, s.Tired-max(5, 45-10*late))
	}
	s.grow()
	s.pests(rand.New(rand.NewPCG(s.Seed+67, uint64(s.Day))))
	s.tend()
	s.Built, s.Morn, s.Eaten = "", nil, 0
	s.harden()
	s.evening(faint)
	s.stood()
	if s.Day%YearDays == YearDays-1 {
		s.Christen(s.Year())
	}
	s.Day++
	s.temper()
	r := s.Rand()
	s.night(r)
	s.fairs()
	s.voyages()
	s.bazaar()
	s.Min = Morning
	if s.Wet() {
		s.Count["uot"] = s.Day // it rained yesterday
	}
	if s.Snow() {
		s.Count["tuyet_roi"] = s.Day
	}
	s.Weather, s.Tomorrow = s.Tomorrow, s.roll(s.Day+1)
	if s.Feast() != nil && (s.Storm() || s.Wet()) { // forecast by an older version of the game
		s.Weather = "nang"
	}
	if s.Date() == 1 || s.Season() == 3 && s.Date() == s.Sum("+dong_am")+1 {
		s.newSeason()
	}
	if s.Wet() {
		s.soak(false)
	} else if s.Count["xay:guong"] > 0 && s.Season() != 3 {
		s.soak(true)
	}
	if !s.Wet() && s.Season() != 3 && s.odds100(47) < s.Sum("+mua_dem") {
		s.soak(false)
		s.Count["mua_dem"] = s.Day
	}
	s.motions()
	s.thanks()
	s.scatter()
	if s.Storm() {
		s.wreck()
		s.Count["wreck_day"] = s.Day + 1
	}
	s.rebuild()
	s.chipIn()
	s.court()
	s.crew()
	s.pin(r)
	s.dawn(r)
	s.omens(r)
	s.visit()
	cool := s.Pct("nguoi")
	for id, r := range s.Rels {
		if !r.Talked && r.Pts > 0 && r.Pts < 1000 && s.db.People[id] != nil && s.Day*cool/300 != (s.Day-1)*cool/300 {
			r.Pts-- // friendships cool slowly
		}
		r.Talked, r.Gifted = false, false
	}
	s.Sold = nil
}
