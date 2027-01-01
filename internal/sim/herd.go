package sim

import (
	"fmt"
	"heomay/internal/data"
	"maps"
	"math/rand/v2"
	"slices"
)

// Beast is one animal of the farm, from the hen to the horse.
type Beast struct {
	ID      int
	Kind    string
	Coat    string
	Name    string         `json:",omitempty"` // "" = still waits for one
	Age     int            // days
	Pts     int            // 0..1000, as with people
	Out     bool           `json:",omitempty"` // let out of its house; a dog or a cat: goes along with its master
	Since   int            `json:",omitempty"` // minute it was let out
	Ate     bool           `json:",omitempty"` // grass, today
	Petted  bool           `json:",omitempty"` // today
	Alone   int            `json:",omitempty"` // days since it was last stroked
	Brushed bool           `json:",omitempty"`
	Talked  bool           `json:",omitempty"`
	Lessons int            `json:",omitempty"` // today
	Wait    int            `json:",omitempty"` // days until the next egg, milking or shearing
	Hungry  int            `json:",omitempty"` // days without food
	Sick    int            `json:",omitempty"` // days
	Due     int            `json:",omitempty"` // days until it gives birth
	Tricks  map[string]int `json:",omitempty"` // practice so far; 100 = it knows
	Medal   bool           `json:",omitempty"` // has won a show
	Kin
	Calf *Unborn `json:",omitempty"` // what she carries
	Nest int     `json:",omitempty"` // sits on the eggs of this basket, counted from one
	Sold int     `json:",omitempty"` // the day it left the player for a neighbour
	Away bool    `json:",omitempty"` // lodges with ông Nghé: the stable holds one horse
}

// Hearts goes from none to ten.
func (b *Beast) Hearts() int { return b.Pts / 100 }

// Grade is the quality of what it gives.
func (b *Beast) Grade() int {
	if b.Medal { // proud of itself
		return min(3, b.grade()+1)
	}
	return b.grade()
}

func (b *Beast) grade() int {
	switch h := b.Hearts(); {
	case h >= 9:
		return 3
	case h >= 6:
		return 2
	case h >= 3:
		return 1
	}
	return 0
}

// Warm changes how it feels.
func (b *Beast) Warm(n int) { b.Pts = min(1000, max(0, b.Pts+n)) }

// Knows tells whether a dog has learnt something.
func (b *Beast) Knows(trick string) bool { return b.Tricks[trick] >= 100 }

// Egg lies in the straw until it is picked up.
type Egg struct {
	House string
	X, Y  int // pixels
	ID    string
	Q     int
}

// Nest is a brooding basket: a kind of bird and the days still to go.
type Nest struct {
	Kind string
	Days int
	Unborn
}

// News is what the morning tells about the animals.
type News struct {
	Text string
	Who  int  // the beast it is about, 0 = none
	Big  bool // told in a window of its own, not only noted
}

// Brood is the number of baskets in the hen-house.
const Brood = 3

// Of is the kind an animal belongs to.
func (s *State) Of(b *Beast) *data.Kind { return s.db.Kinds[b.Kind] }

func (s *State) Grown(b *Beast) bool { return b.Age >= s.Of(b).Grow }

// Owns tells whether a machine or a tool of the barn has been bought: they stay there and take no room in the bag.
func (s *State) Owns(id string) bool { return s.Count["co:"+id] > 0 }

// Ready tells whether there is milk or wool to be had now.
func (s *State) Ready(b *Beast) bool {
	k := s.Of(b)
	return k.Give != "" && k.How != "nhat" && s.Grown(b) && b.Wait == 0 && b.Sick == 0
}

// Beast finds an animal by its number.
func (s *State) Beast(id int) *Beast {
	for _, b := range s.Beasts {
		if b.ID == id {
			return b
		}
	}
	return nil
}

// Pet is the first animal of a kind that lives at home.
func (s *State) Pet(kind string) *Beast {
	for _, b := range s.Beasts {
		if b.Kind == kind && !b.Away {
			return b
		}
	}
	return nil
}

// Cap is how many mouths a barn can hold.
func (s *State) Cap(house string) int {
	switch {
	case house == "chuong_ngua":
		return min(1, s.Count["xay:chuong_ngua"])
	case house == "":
		return 99
	case s.Count["xay:"+house+"_lon"] > 0:
		return 16
	}
	return 8
}

// Herd lists who lives in a barn.
func (s *State) Herd(house string) (o []*Beast) {
	for _, b := range s.Beasts {
		if s.Of(b).House == house && !b.Away {
			o = append(o, b)
		}
	}
	return o
}

// Holds is how many portions the troughs of a barn hold: two days for a full house.
func (s *State) Holds(house string) int { return max(4, 2*s.Cap(house)) }

// Stalls is how many more a barn can take; the unborn have their place already.
func (s *State) Stalls(house string) int {
	n := s.Cap(house)
	for _, b := range s.Herd(house) {
		n--
		if b.Due > 0 {
			n--
		}
	}
	return n
}

// Barn is the map of a barn as it stands now.
func (s *State) Barn(house string) string {
	if s.Count["xay:"+house+"_lon"] > 0 {
		return house + "2"
	}
	return house
}

// Join adds an animal to the farm; nobody knows what runs in the line of one that comes from elsewhere.
func (s *State) Join(kind, coat, name string, age int) *Beast {
	s.Count["con"]++
	k := s.db.Kinds[kind]
	b := &Beast{ID: s.Count["con"], Kind: kind, Coat: coat, Name: name, Age: age, Pts: 60}
	b.Line = AnyCoat(k, s.Rand2(b.ID))
	b.Wait = k.Every
	s.Beasts = append(s.Beasts, b)
	s.Count["nuoi:"+kind]++
	s.Notice(kind, coat)
	return b
}

// Notice remembers a coat the player has had in his hands for the first time.
func (s *State) Notice(kind, coat string) {
	if n := "mau:" + kind + "." + coat; s.Count[n] == 0 {
		s.Count[n] = s.Day + 1
	}
}

// Noticed lists the coats of a kind he has met, the first ones first.
func (s *State) Noticed(k *data.Kind) (l []string) {
	for _, c := range k.CoatL {
		if s.Count["mau:"+k.ID+"."+c] > 0 {
			l = append(l, c)
		}
	}
	slices.SortStableFunc(l, func(a, b string) int { return s.Count["mau:"+k.ID+"."+a] - s.Count["mau:"+k.ID+"."+b] })
	return l
}

// AnyCoat picks a coat as common as the data say.
func AnyCoat(k *data.Kind, r *rand.Rand) string {
	n := 0
	for _, c := range k.CoatL {
		n += k.Coats[c]
	}
	n = r.IntN(n)
	for _, c := range k.CoatL {
		if n -= k.Coats[c]; n < 0 {
			return c
		}
	}
	return k.CoatL[0]
}

// Purchase brings a grown animal home. "" = done.
func (s *State) Purchase(kind, coat, name string) string {
	k := s.db.Kinds[kind]
	switch {
	case s.Money < k.Cost:
		return "Không đủ tiền."
	case s.Stalls(k.House) <= 0:
		return "Chuồng hết chỗ rồi."
	}
	s.Money -= k.Cost
	s.Join(kind, coat, name, k.Grow)
	return ""
}

// Worth is what a dealer pays: half the price for one nobody cared for, more than all of it for a friend.
func (s *State) Worth(b *Beast) int {
	v := s.Of(b).Cost * (50 + 7*b.Hearts()) / 100
	if !s.Grown(b) {
		v /= 2
	}
	if b.Sick > 0 {
		v /= 3
	}
	return v / 10 * 10
}

// SellBeast gives an animal to a neighbour for money: it lives with his from now on.
func (s *State) SellBeast(id int) {
	i := slices.IndexFunc(s.Beasts, func(b *Beast) bool { return b.ID == id })
	if i < 0 {
		return
	}
	b := s.Beasts[i]
	s.Money += s.Worth(b)
	s.Earned += s.Worth(b)
	s.Beasts = slices.Delete(s.Beasts, i, i+1)
	if _, key := s.Keeper(b.Kind); key != "" {
		b.Out, b.Nest, b.Sick, b.Hungry, b.Due, b.Calf, b.Sold = false, 0, 0, 0, 0, nil, max(1, s.Day)
		s.Flocks[key] = append(s.Flocks[key], b)
	}
}

// ---- the daily round

// store is where the food of a barn is kept.
func (s *State) store(house string) *int {
	if house == "chuong_ga" {
		return &s.Grain
	}
	return &s.Fodder
}

// Fed is what is left in the store of a barn.
func (s *State) Fed(house string) int { return *s.store(house) }

// Lasts is the food of a store: what lies in it, what is in the troughs already, and for how many nights that feeds
// everybody who eats of it while nobody grazes; -1 = nobody does. The horses eat of the same hay as the cattle.
func (s *State) Lasts(house string) (store, trough, days int) {
	store = s.Fed(house)
	barns := []string{house}
	if house != "chuong_ga" {
		barns = []string{"chuong_bo", "chuong_ngua"}
	}
	eat := 0
	for _, b := range barns {
		trough += s.Trough[b]
		eat += len(s.Herd(b))
	}
	if eat == 0 {
		return store, trough, -1
	}
	for left := store; ; days++ { // a trough feeds its own barn only
		for _, b := range barns {
			n := len(s.Herd(b))
			left -= max(0, (days+1)*n-s.Trough[b]) - max(0, days*n-s.Trough[b])
		}
		if left < 0 {
			return store, trough, days
		}
	}
}

// FillTrough carries food from the store to the trough and returns the portions carried.
func (s *State) FillTrough(house string) int {
	st := s.store(house)
	n := max(0, min(*st, s.Holds(house)-s.Trough[house]))
	*st -= n
	s.Trough[house] += n
	s.Count["do:"+house] += n
	return n
}

// Grazing tells whether the day is one for the meadow, and if not, why.
func (s *State) Grazing() string {
	switch {
	case s.Wet():
		return "Trời mưa, đàn vật ngó ra rồi rụt cổ vào."
	case s.Season() == 3 || s.Snow():
		return "Ngoài kia lạnh cóng, chẳng còn ngọn cỏ nào."
	case s.Clock() >= 18*60:
		return "Tối rồi, để chúng ngủ."
	}
	return ""
}

// Shut tells whether an animal is indoors and could be let out: one that sits on eggs does not leave them.
func (b *Beast) Shut() bool { return !b.Out && b.Nest == 0 }

// Drive lets everyone of a barn out, or calls them home.
func (s *State) Drive(house string, out bool) {
	for _, b := range s.Herd(house) {
		switch {
		case !out:
			s.bringIn(b)
		case b.Shut():
			b.Out, b.Since = true, s.Clock()
		}
	}
}

// bringIn fetches one home; whoever has had two hours of grass needs no hay tonight.
func (s *State) bringIn(b *Beast) {
	b.Ate = b.Ate || b.Out && s.Clock()-b.Since >= 120
	b.Out = false
}

// Stroke is the daily kindness: the first one counts.
func (s *State) Stroke(b *Beast) bool {
	if b.Petted {
		return false
	}
	b.Petted = true
	b.Warm(10)
	s.Count["vuot"]++
	return true
}

// Confide tells an animal how the day went; it listens once a day.
func (s *State) Confide(b *Beast) bool {
	if b.Talked {
		return false
	}
	b.Talked = true
	b.Warm(5)
	return true
}

// Comb brushes a coat, once a day.
func (s *State) Comb(b *Beast) bool {
	if b.Brushed {
		return false
	}
	b.Brushed = true
	b.Warm(10)
	return true
}

// Milk takes milk or wool. false = the bag is full.
func (s *State) Milk(b *Beast) (Stack, bool) {
	k := s.Of(b)
	st := Stack{ID: k.Give, N: 1, Q: b.Grade()}
	if s.Add(st.ID, st.N, st.Q) > 0 {
		return st, false
	}
	b.Wait = k.Every
	b.Warm(3)
	s.Count["lay:"+k.Give]++
	return st, true
}

// Cure gives a dose from the bag.
func (s *State) Cure(b *Beast) bool {
	if b.Sick == 0 || !s.Take("thuoc_thu_y", 1) {
		return false
	}
	b.Sick, b.Hungry = 0, 0
	b.Warm(15)
	return true
}

// Mate gives the potion: "" = a young one is on its way. father = one of the neighbours' animals, nil = whichever.
func (s *State) Mate(b, father *Beast) string {
	k := s.Of(b)
	switch {
	case k.Carry == 0:
		return "Liều này không dùng cho " + data.Lower(k.Name) + "."
	case !s.Grown(b):
		return b.Name + " còn nhỏ quá."
	case b.Due > 0:
		return b.Name + " đang mang thai rồi."
	case b.Sick > 0:
		return b.Name + " đang ốm, chữa khỏi đã."
	case s.Stalls(k.House) <= 0:
		return "Chuồng hết chỗ cho con non."
	}
	if !s.Take("thuoc_giong", 1) {
		return "Chưa có liều phối giống."
	}
	u := s.expect(b, father, s.Rand2(b.ID))
	b.Due, b.Calf = k.Carry, &u
	return ""
}

// Hatch lays an egg from the bag into a basket. With a bird to sit on it the young one is hers; nil = straw keeps it warm, and
// nobody knows whose it is.
func (s *State) Hatch(nest, slot int, hen *Beast) string {
	st := s.Bag[slot]
	for _, k := range s.db.KindL {
		if k.Hatch == 0 || k.Give != st.ID || st.N == 0 {
			continue
		}
		if s.Nests[nest].Days > 0 {
			return "Ổ này đang ấp rồi."
		}
		if hen != nil && hen.Kind != k.ID {
			return hen.Name + " không ấp trứng này."
		}
		s.TakeAt(slot, 1)
		r := s.Rand2(nest + 31)
		s.Nests[nest] = Nest{k.ID, k.Hatch, Unborn{AnyCoat(k, r), Kin{Line: AnyCoat(k, r)}}}
		if hen != nil {
			s.Nests[nest].Unborn = s.expect(hen, nil, r)
			s.bringIn(hen)
			hen.Nest = nest + 1
		}
		return ""
	}
	return "Trứng gà, trứng vịt mới ấp được."
}

// PickEgg takes an egg out of the straw.
func (s *State) PickEgg(e *Egg) (Stack, bool) {
	st := Stack{ID: e.ID, N: 1, Q: e.Q}
	if s.Add(st.ID, 1, st.Q) > 0 {
		return st, false
	}
	for i := range s.Eggs {
		if &s.Eggs[i] == e {
			s.Eggs = slices.Delete(s.Eggs, i, i+1)
			break
		}
	}
	s.Count["lay:"+st.ID]++
	return st, true
}

// Install pays for a machine; it stands in its barn from now on.
func (s *State) Install(m *data.Machine) string {
	switch {
	case s.Money < m.Cost:
		return "Không đủ tiền."
	case s.Stock(m.Ore) < m.N:
		return "Thiếu " + data.Lower(s.db.Items[m.Ore].Name) + "."
	}
	s.Money -= m.Cost
	s.Draw(m.Ore, m.N)
	s.Count["co:"+m.ID] = 1
	return ""
}

// Run puts all there is in the bag through a machine, each grade for itself, and tells what came out.
func (s *State) Run(m *data.Machine) (out []Stack) {
	for _, from := range slices.Sorted(maps.Keys(m.Makes)) {
		to, n := m.Turns(from)
		for q := 3; q >= 0; q-- {
			k := s.hasOf(from, q) / n
			if k == 0 {
				continue
			}
			s.TakeOf(from, q, k*n)
			if left := s.Add(to, k, q); left > 0 { // no room for what comes out: the rest goes back as it was
				s.Add(from, left*n, q)
				k -= left
			}
			if k > 0 {
				out = append(out, Stack{to, k, q})
				s.Count["may:"+to] += k
			}
		}
	}
	return out
}

func (s *State) hasOf(id string, q int) (n int) {
	for _, b := range s.Bag {
		if b.ID == id && b.Q == q {
			n += b.N
		}
	}
	return n
}

func (s *State) TakeOf(id string, q, n int) {
	for i, b := range s.Bag {
		if b.ID == id && b.Q == q && n > 0 {
			t := min(n, b.N)
			s.TakeAt(i, t)
			n -= t
		}
	}
}

// Furrow turns over the tiles the plough goes through: the buffalo does the work, the farmer only guides it.
func (s *State) Furrow(p *Plot, tiles ...[2]int) (done [][2]int) {
	for _, t := range tiles {
		if q := p.At(t[0], t[1]); q != nil && (q.K == Bare || q.K == Weed) {
			*q = Tile{K: Tilled}
			done = append(done, t)
		}
	}
	if len(done) > 0 {
		s.Spend(1)
		s.Count["till"] += len(done)
	}
	return done
}

// ---- the night

func (s *State) tell(big bool, who int, f string, a ...any) {
	s.News = append(s.News, News{fmt.Sprintf(f, a...), who, big})
}

// tend is what a night does to the animals, by what the day was like. It runs before the date changes.
func (s *State) tend() {
	r := rand.New(rand.NewPCG(s.Seed+977, uint64(s.Day)))
	s.News = nil
	s.raid(r)
	fine := !s.Wet() && !s.Snow() && s.Season() != 3 // where the farmer forgot them until tomorrow
	for _, b := range slices.Clone(s.Beasts) {
		k := s.Of(b)
		if k.House != "" && !b.Away {
			s.feed(b, k, b.Ate || b.Out && fine, r)
			if b.Out && !fine {
				bad := map[bool]int{false: 25, true: 60}[s.Storm()]
				b.Warm(-bad)
				if b.Sick == 0 && r.IntN(100) < bad {
					s.sicken(b)
				}
			}
			if b.Pts > 0 && !b.Petted {
				b.Warm(-4)
			}
		}
		if b.Sick > 0 {
			if b.Sick++; b.Sick > 6 && r.IntN(100) < (b.Sick-6)*20 {
				s.Beasts = slices.DeleteFunc(s.Beasts, func(c *Beast) bool { return c == b })
				s.Count["mat"]++
				s.tell(true, 0, "Đêm qua %s mất rồi. Nó ốm lâu quá mà không có thuốc.", b.Name)
				continue
			}
		}
		if n := s.Pct("dan"); b.Petted && n != 100 {
			b.Warm((n - 100) / 10)
		}
		if b.Alone++; b.Petted {
			b.Alone = 0
		}
		b.Petted, b.Brushed, b.Talked, b.Ate, b.Since, b.Lessons = false, false, false, false, 0, 0
		if b.Kind == "ngua" { // finds its way home by itself
			b.Out = false
		}
		if b.Age++; b.Age == k.Grow {
			s.grownUp(b, k)
		}
		if b.Due > 0 {
			if b.Due--; b.Due == 0 {
				if b.Calf == nil { // mated before fathers were known
					u := s.expect(b, nil, r)
					b.Calf = &u
				}
				s.born(b.Kind, *b.Calf, fmt.Sprintf("%s sinh rồi! Một chú %s con đứng còn chưa vững.", b.Name, data.Lower(k.Name)))
				b.Calf = nil
			}
		}
	}
	s.brood()
	s.years()
	s.Litters = slices.DeleteFunc(s.Litters, func(l *Litter) bool { return s.Day+1 >= l.Gone })
	s.pets(r)
	s.bees()
	s.worms()
}

func (s *State) sicken(b *Beast) {
	b.Sick = 1
	s.tell(false, b.ID, "%s ốm rồi, cần thuốc thú y.", b.Name)
}

func (s *State) grownUp(b *Beast, k *data.Kind) {
	switch k.House {
	case "chuong_ngua":
		s.tell(true, b.ID, "%s lớn phổng rồi. Từ hôm nay cưỡi được.", b.Name)
	case "":
		s.tell(false, b.ID, "%s lớn rồi.", b.Name)
	default:
		s.tell(false, b.ID, "%s lớn thành %s rồi.", b.Name, data.Lower(k.Name))
	}
}

// feed: an animal eats grass outdoors or a portion from the trough, and gives what it gives.
func (s *State) feed(b *Beast, k *data.Kind, grazed bool, r *rand.Rand) {
	if !grazed {
		if s.Trough[k.House] == 0 {
			b.Hungry++
			b.Warm(-20 * b.Hungry)
			if b.Sick == 0 && b.Hungry > 1 && r.IntN(100) < 30 {
				s.sicken(b)
			}
			return
		}
		s.Trough[k.House]--
	}
	b.Hungry = 0
	b.Warm(map[bool]int{true: 6, false: 1}[grazed])
	if k.Give == "" || !s.Grown(b) || b.Sick > 0 {
		return
	}
	if b.Nest > 0 { // whoever sits does not lay
		return
	}
	if b.Wait > 0 {
		b.Wait--
	}
	if k.How == "nhat" && b.Wait == 0 {
		b.Wait = k.Every
		m := s.db.Maps[s.Barn(k.House)]
		if len(s.Eggs) < 60 {
			x, y := straw(m, r)
			s.Eggs = append(s.Eggs, Egg{k.House, x, y, k.Give, b.Grade()})
		}
	}
}

// straw finds a place in the litter with room for a pair of feet below it: not in a bale, not behind a sack.
func straw(m *data.Map, r *rand.Rand) (x, y int) {
	for range 99 {
		x, y = 24+r.IntN(m.W*16-48), 142+r.IntN(m.H*16-166)
		if !barred(m, x, y) {
			break
		}
	}
	return
}

func barred(m *data.Map, x, y int) bool {
	for dy := 0; dy <= 12; dy += 4 {
		if l := m.Block[(y+dy)/8]; l[(x-7)/8] == '#' || l[(x+7)/8] == '#' {
			return true
		}
	}
	return false
}

func (s *State) brood() {
	for i := range s.Nests {
		n := &s.Nests[i]
		if n.Days == 0 || n.Days == 1 && s.Stalls("chuong_ga") <= 0 { // a full house: it waits in the shell
			continue
		}
		if n.Days--; n.Days == 0 {
			for _, h := range s.Beasts {
				if h.Nest == i+1 {
					h.Nest = 0
					h.Warm(20)
				}
			}
			s.born(n.Kind, n.Unborn, fmt.Sprintf("Trứng nở rồi! Một chú %s ướt nhẹp chui ra khỏi vỏ.", data.Lower(s.db.Kinds[n.Kind].Young)))
		}
	}
}

// raid: strays come to animals left out at night, unless a dog has learnt to bark at them.
func (s *State) raid(r *rand.Rand) {
	var out []*Beast
	for _, b := range s.Beasts {
		if b.Out && s.Of(b).House != "" && b.Kind != "ngua" {
			out = append(out, b)
		}
	}
	if len(out) == 0 || s.Count["rao_chuong"] > 0 || r.IntN(100) >= 25 {
		return
	}
	if d := s.Best("cho", "sua"); d != nil && r.IntN(100) < 20+d.Tricks["sua"] {
		d.Warm(20)
		s.Count["giu_dan"]++
		s.tell(true, d.ID, "Đêm qua chó hoang mò tới bãi cỏ, %s sủa một trận chúng chạy mất dạng.", d.Name)
		return
	}
	s.Count["cho_hoang"]++
	for i := range min(len(out), 1+r.IntN(3)) {
		j := i + r.IntN(len(out)-i)
		out[i], out[j] = out[j], out[i]
		out[i].Warm(-70)
		if out[i].Sick == 0 && r.IntN(100) < 40 {
			s.sicken(out[i])
		}
	}
	s.tell(true, out[0].ID, "Đêm qua chó hoang vào bãi cỏ, đàn vật chạy tán loạn. %s còn run.", out[0].Name)
}

// ---- dogs and cats

const lessonsADay = 4

// Teach is one lesson; a treat makes it stick. It returns the practice gained, 0 = no more today.
func (s *State) Teach(b *Beast, trick string) int {
	if b.Lessons >= lessonsADay || b.Knows(trick) {
		return 0
	}
	n := 7 + b.Hearts()
	if s.Take("banh_thuong", 1) {
		n += 10
	}
	if b.Tricks == nil {
		b.Tricks = map[string]int{}
	}
	b.Lessons++
	b.Tricks[trick] = min(100, b.Tricks[trick]+n)
	b.Warm(4)
	return n
}

// pets: mice come to the stores where there is no cat; a fond cat brings presents.
func (s *State) pets(r *rand.Rand) {
	for _, b := range s.Beasts {
		if s.Of(b).House == "" && b.Pts > 0 && s.Day%2 == 0 {
			b.Warm(-3)
		}
	}
	c := s.Best("meo", "")
	if s.Pet("meo") == nil {
		if n := min(3, s.Grain/6+s.Fodder/6); n > 0 && r.IntN(100) < 15 {
			had := s.Grain + s.Fodder
			s.Grain, s.Fodder = max(0, s.Grain-n), max(0, s.Fodder-n)
			s.tell(false, 0, "Đêm qua chuột ăn mất %d suất cám, cỏ trong kho. Nuôi mèo là hết.", had-s.Grain-s.Fodder)
		}
		return
	}
	if c != nil && c.Hearts() >= 3 && r.IntN(100) < 7 {
		id := []string{"ca_com", "tien_co", "ca_ro_dong", "chau_chau", "vo_so"}[r.IntN(5)]
		if s.Add(id, 1, 0) == 0 {
			s.tell(false, c.ID, "%s tha về cho bạn: %s.", c.Name, data.Lower(s.db.Items[id].Name))
		}
	}
}

// Gather is the hour a dog that has learnt herding brings everything home by itself.
const Gather = 17*60 + 30

// Herds tells whether there is a dog that does it.
func (s *State) Herds() *Beast {
	if d := s.Best("cho", "dan"); d != nil && d.Knows("dan") {
		return d
	}
	return nil
}
