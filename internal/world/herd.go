package world

import (
	"cmp"
	"heomay/internal/data"
	"heomay/internal/sim"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

// Pictures of an animal that is not walking: the numbers of the frames in art/thu.py.
const (
	Standing = 0
	Grazing  = 3
	Lying    = 4
	Sitting  = 5
)

// Animal is a beast in motion: one of the farm's, or one of the village's, which has no B.
type Animal struct {
	Body
	B      *sim.Beast
	K      *data.Kind
	Coat   string
	Young  bool
	Words  string         // what is told when one of the village's is stroked
	Of     *data.Resident // the line of the village's list it stands for, if it has a name there
	Pup    bool           // one of a litter that looks for a home
	Pose   int
	Z      float64 // how high it has leapt
	Swim   bool
	Hid    bool // still indoors, waiting for its turn at the door
	Bubble string
	BubT   int
	box    Box // where it ambles
	wait   int
	way    []Pt
	sent   bool // on an errand: goes straight on, whatever stands about
	late   int
	inside bool // the errand ends in the barn
	hand   int  // frames it is moved by the scene and not by itself
	leap   int  // frames left of its hops
	fright int  // frames it goes on trembling
	still  int  // frames it stands for whoever strokes or milks it
	huff   bool // has shown its back already
	met    int  // the day, plus one, on which it last ran to its master
	hurry  int  // frames it has been running to him, or standing at the trough
}

const yard = "nong_trai"

// The corners the herd turns at on its way out: inside the pasture gate, and the bank of the pond.
var gate, bank = Pt{878, 578}, Pt{790, 408}

// pet tells whether an animal has the run of the farm and may go along with its master.
func pet(k *data.Kind) bool { return k.House == "" }

func big(k *data.Kind) bool { return k.Size > 9 }

// muster puts every animal where a new morning finds it.
func (w *World) muster() {
	w.Ride, w.Team = nil, nil
	w.Herd = w.Herd[:0]
	for _, b := range w.S.Beasts {
		w.Own(b)
	}
	r := rand.New(rand.NewPCG(5, uint64(w.S.Day)))
	home := w.S.Wet() || w.S.Snow()
	for i := range w.DB.Residents {
		q := &w.DB.Residents[i]
		m, k := w.Maps[q.Map], w.DB.Kinds[q.Kind]
		if home {
			continue
		}
		var kept []*sim.Beast
		n := max(1, q.N)
		if q.Herd != "" {
			kept = w.S.Kept(q)
			n = len(kept)
		}
		for i := range n {
			a := &Animal{K: k, Coat: q.Coat, Young: q.Young, Words: q.Words}
			if kept != nil {
				a.Coat = kept[i].Coat
				if kept[i].Name != "" { // once the player's own
					a.Words = kept[i].Name + " nhận ra bạn, bước lại dụi đầu vào tay."
				}
			}
			if a.Coat == "" {
				a.Coat = sim.AnyCoat(k, r)
			}
			if q.Name != "" {
				a.Of = q
			}
			if v, ok := m.Areas[q.Area]; ok {
				a.box = ground(v)
				a.Swim = q.Area == "ao"
			} else {
				s := m.Places[q.Spot]
				a.box = Box{int(s.X) - q.Far, int(s.Y) - 4, 2 * q.Far, q.Far}
			}
			a.Map = q.Map
			w.Herd = append(w.Herd, a)
			w.drop(a)
			if l := w.S.Expecting(q.Kind); a.Of != nil && l != nil && l.Mom == q.Name {
				w.nursery(l, a.Map, a.box)
			}
		}
	}
	if l := w.S.Expecting("ngua"); l != nil && !home { // the mare stays with ông Nghé until the foal needs her no more
		a := &Animal{K: w.DB.Kinds["ngua"], Coat: l.Pups[0].Dam, Words: l.About(w.DB.Texts["*ngua_me"][map[bool]int{true: 1}[l.Here(w.S)]].Text), Body: Body{Map: lodge}, box: w.meadow()}
		w.Herd = append(w.Herd, a)
		w.drop(a)
		w.nursery(l, a.Map, a.box)
	}
}

const lodge = "xom_nghe" // where the horse stays that has no room at home

// ground is the part of an area where animals amble.
func ground(v [4]float64) Box {
	return Box{int(v[0]*16) + 10, int(v[1]*16) + 14, int(v[2]*16) - 20, int(v[3]*16) - 20}
}

func (w *World) meadow() Box { return ground(w.Maps[lodge].Areas["san_bo"]) }

// nursery puts the young ones of a litter by their mother's side, once they are born.
func (w *World) nursery(l *sim.Litter, m string, b Box) {
	for i, u := range l.Pups {
		if l.Here(w.S) {
			t := w.DB.Texts["*"+l.Kind+"_con"]
			a := &Animal{K: w.DB.Kinds[l.Kind], Coat: u.Coat, Young: true, Pup: true, Words: l.About(t[(i+w.S.Day)%len(t)].Text), Body: Body{Map: m}, box: b}
			w.Herd = append(w.Herd, a)
			w.drop(a)
		}
	}
}

// Own brings an animal of the farm into the world.
func (w *World) Own(b *sim.Beast) *Animal {
	a := &Animal{B: b, K: w.S.Of(b), Coat: b.Coat, Young: !w.S.Grown(b)}
	w.Herd = append(w.Herd, a)
	w.settle(a)
	return a
}

// Of finds the body of an animal.
func (w *World) Of(b *sim.Beast) *Animal {
	for _, a := range w.Herd {
		if a.B == b && b != nil { // the village's own have none
			return a
		}
	}
	return nil
}

// settle puts an animal where it belongs now, without walking.
func (w *World) settle(a *Animal) {
	a.way, a.sent, a.inside, a.Hid, a.late, a.Pose, a.Swim = nil, false, false, false, 0, Standing, false
	k, out := a.K, a.B.Out
	area := func(id string, in int) Box {
		v := w.Maps[yard].Areas[id]
		return Box{int(v[0]*16) + in, int(v[1]*16) + in, int(v[2]*16) - 2*in, int(v[3]*16) - 2*in}
	}
	a.Map = yard
	switch {
	case pet(k) && out:
		w.heelAt(a)
		return
	case pet(k) && (w.S.Wet() || w.S.Snow()): // nobody turns a dog out in such weather
		a.Map = w.S.House()
		a.box = Box{24, 120, w.Maps[a.Map].W*16 - 48, w.Maps[a.Map].H*16 - 140}
	case pet(k):
		a.box = Box{236, 200, 130, 40}
	case a.B.Away: // in bad weather it is indoors
		a.Map, a.box, a.Hid = lodge, w.meadow(), w.S.Wet() || w.S.Snow()
	case out && k.ID == "ngua": // stays where it was left
		a.box = Box{540, 352, 60, 22}
	case out && k.ID == "vit":
		a.Swim, a.box = true, area("ao", 18)
	case out && k.House == "chuong_ga":
		a.box = area("san_ga", 2)
	case out:
		a.box = area("bai_co", 20)
	default:
		a.Map = w.S.Barn(k.House)
		m := w.Maps[a.Map]
		if p, ok := m.Places["o"+strconv.Itoa(a.B.Nest)]; ok { // on her eggs
			a.X, a.Y, a.Dir, a.Pose, a.wait = p.X, p.Y-17, Down, Lying, 1<<30
			return
		}
		a.box = Box{18, 140, m.W*16 - 36, m.H*16 - 158}
	}
	w.drop(a)
}

// fits tells whether an animal may stand at a point.
func (w *World) fits(a *Animal, x, y float64) bool {
	m := w.Maps[a.Map]
	if a.Swim {
		return m.GroundAt(int(x)-9, int(y)-8) == 'w' && m.GroundAt(int(x)+9, int(y)-8) == 'w' && m.GroundAt(int(x), int(y)+6) == 'w'
	}
	half := float64(a.K.Size) * 1.6
	if a.Young {
		half *= .7
	}
	if !m.Outdoor && (x < 14+half || x > float64(m.W*16)-14-half) { // its head would be in the wall
		return false
	}
	return m.Free(x, y) && (!big(a.K) || m.Free(x-8, y) && m.Free(x+8, y))
}

// somewhere picks a free point of an animal's ground, away from the others if there is room.
func (w *World) somewhere(a *Animal) (p Pt, ok bool) {
	for try := range 40 {
		q := Pt{float64(a.box[0] + w.rng.IntN(max(1, a.box[2]))), float64(a.box[1] + w.rng.IntN(max(1, a.box[3])))}
		if w.fits(a, q.X, q.Y) && (try > 24 || !w.crowded(a, q)) {
			return q, true
		}
	}
	return Pt{float64(a.box[0] + a.box[2]/2), float64(a.box[1] + a.box[3]/2)}, false
}

func (w *World) crowded(a *Animal, p Pt) bool {
	for _, b := range w.Herd {
		if b == a || b.Map != a.Map || b.Hid {
			continue
		}
		q := Pt{b.X, b.Y}
		if len(b.way) > 0 {
			q = b.way[len(b.way)-1]
		}
		if r := float64(a.K.Size + b.K.Size); math.Abs(q.X-p.X) < r*1.6 && math.Abs(q.Y-p.Y) < r*.6 {
			return true
		}
	}
	return false
}

func (w *World) drop(a *Animal) {
	p, _ := w.somewhere(a)
	a.X, a.Y, a.Dir, a.wait = p.X, p.Y, w.turned(a), w.rng.IntN(200)
	a.Pose = []int{Standing, Grazing, Lying}[w.rng.IntN(3)]
}

// Ring opens the pasture to a barn, or calls everybody home. "" = done, else why not.
func (w *World) Ring(house string) string {
	s := w.S
	herd := s.Herd(house)
	if len(herd) == 0 {
		return "Chuồng còn trống, chưa có con nào."
	}
	for _, a := range w.Herd {
		if a.B != nil && a.sent && a.K.House == house && w.Me.Map == yard {
			return "Cả đàn còn đang đi, đợi chúng tới nơi đã."
		}
	}
	out, some := slices.ContainsFunc(herd, (*sim.Beast).Shut), slices.ContainsFunc(herd, func(b *sim.Beast) bool { return b.Out })
	if !out && !some {
		return "Con nào cũng đang ngồi ổ, để yên cho chúng ấp."
	}
	if why := s.Grazing(); out && why != "" {
		if !some {
			return why
		}
		out = false // some are still outside: at least those come in
	}
	was := map[*sim.Beast]bool{}
	for _, b := range herd {
		was[b] = b.Out
	}
	s.Drive(house, out)
	m := w.Maps[yard]
	q := m.Places[house]
	door := Pt{q.X, q.Y}
	ways := map[Pt][]Pt{} // the long way is looked for once and shared
	path := func(to Pt) []Pt {
		if ways[to] == nil {
			ways[to] = append([]Pt{door}, m.Path(door, to)...)
		}
		return ways[to]
	}
	n := 0
	for _, a := range w.Herd {
		if a.B == nil || a.K.House != house || was[a.B] == out {
			continue
		}
		if w.Me.Map != yard || a == w.Team {
			if a != w.Team {
				w.settle(a)
			}
			continue
		}
		corner, long := gate, true
		switch a.K.ID {
		case "vit":
			corner = bank
		case "ga":
			long = false
		}
		var way []Pt
		if long {
			way = slices.Clone(path(corner))
		}
		if out {
			w.settle(a)
			end := Pt{a.X, a.Y}
			a.X, a.Y, a.way = door.X, door.Y-6, append(way, end)
			a.late, a.Hid = 1+n*map[bool]int{true: 34, false: 14}[long], true
			a.inside = false
		} else {
			slices.Reverse(way)
			if own := m.Path(Pt{a.X, a.Y}, door); own != nil && !a.grazes(m) { // it was left elsewhere: not first to the pasture, straight across the pond
				way = own
			}
			a.way = append(way, door, Pt{door.X, door.Y - 12})
			a.late, a.inside = 1+w.rng.IntN(60), true
		}
		for i := range a.way[:len(a.way)-1] { // not one behind the other like beads
			a.way[i].X += float64(w.rng.IntN(9) - 4)
		}
		a.sent, a.Swim, a.Pose, a.wait = true, false, Standing, 0
		n++
	}
	return ""
}

// grazes tells whether an animal is on the ground its kind is let out to.
func (a *Animal) grazes(m *Map) bool {
	v := m.Areas["bai_co"]
	switch a.K.ID {
	case "ga":
		v = m.Areas["san_ga"]
	case "vit":
		v = m.Areas["ao"]
	}
	x, y := a.X/16-v[0], a.Y/16-v[1]
	return x >= 0 && y >= 0 && x <= v[2] && y <= v[3]
}

// toward takes a step to a point and reports the arrival.
func (a *Animal) toward(p Pt, sp float64) bool {
	dx, dy := p.X-a.X, p.Y-a.Y
	d := math.Hypot(dx, dy)
	if d <= sp {
		a.X, a.Y = p.X, p.Y
		return true
	}
	a.X, a.Y = a.X+dx/d*sp, a.Y+dy/d*sp
	a.Go, a.Pose = true, Standing
	a.Walk += sp
	a.face(dx, dy)
	return false
}

// turned is a way to look for an animal that has nothing to look at.
func (w *World) turned(a *Animal) Dir {
	if a.Swim {
		return Left + Dir(w.rng.IntN(2))
	}
	return Dir(w.rng.IntN(4))
}

func (a *Animal) face(dx, dy float64) {
	if a.Swim || math.Abs(dx) > math.Abs(dy)*.8 { // half of a duck from behind looks like nothing on earth
		a.Dir = Left
		if dx > 0 {
			a.Dir = Right
		}
	} else {
		a.Dir = Up
		if dy > 0 {
			a.Dir = Down
		}
	}
}

// stepHerd moves the animals one frame.
func (w *World) stepHerd() {
	w.track()
	n := 0
	for _, a := range w.Herd {
		if a.BubT > 0 {
			a.BubT--
		}
		a.fright, a.still = max(0, a.fright-1), max(0, a.still-1)
		if a.leap > 0 {
			a.leap--
			a.Z = map[bool]float64{true: 3, false: 6}[big(a.K)] * math.Abs(math.Sin(float64(a.leap)*math.Pi/14))
		}
		a.Go = false
		if a.hand > 0 {
			a.hand--
			continue
		}
		switch {
		case a == w.Ride:
			a.Body = w.Me
		case a == w.Team && w.Plough:
			w.lead(a)
		case a == w.Team:
			w.heel(a, 9)
			w.haul()
		case a.late > 0:
			if a.late--; a.late == 0 {
				a.Hid = false
			}
		case a.sent && a.still > 0: // it is being stroked, and goes on afterwards
			a.Pose = Standing
		case a.sent:
			w.errand(a)
		case a.B != nil && pet(a.K) && a.B.Out:
			w.heel(a, 6+n*6)
			n++
		case a.Map == w.Me.Map:
			w.amble(a)
		}
	}
}

func (w *World) errand(a *Animal) {
	if len(a.way) > 0 {
		if !a.toward(a.way[0], map[bool]float64{true: 2.7, false: max(1.05, a.K.Speed*2)}[a.K.ID == "ngua"]) {
			return
		}
		a.way = a.way[1:]
	}
	if len(a.way) == 0 {
		if a.sent = false; a.inside {
			w.settle(a)
		} else {
			if a.Swim = a.K.ID == "vit"; a.Swim {
				a.Dir = w.turned(a)
			}
		}
	}
}

// amble is what an animal does with its time.
func (w *World) amble(a *Animal) {
	if a.B != nil && a.B.Nest > 0 { // stays on her eggs, whoever has stroked her
		a.way, a.Pose = nil, Lying
		return
	}
	if len(a.way) == 0 && w.moody(a) {
		return
	}
	if len(a.way) > 0 {
		p := a.way[0]
		d := math.Hypot(p.X-a.X, p.Y-a.Y)
		x, y := a.X+(p.X-a.X)/max(1, d)*4, a.Y+(p.Y-a.Y)/max(1, d)*4
		if d > 4 && !w.fits(a, x, y) && w.fits(a, a.X, a.Y) || w.before(a, x, y) {
			a.way, a.wait = nil, 20+w.rng.IntN(60)
			return
		}
		if a.toward(p, a.K.Speed*map[bool]float64{true: 2.4, false: 1}[a.wait < 0]) {
			a.way, a.wait = nil, 30+w.rng.IntN(120)
		}
		if a.Swim {
			a.Pose = Lying
		}
		return
	}
	if a.wait--; a.wait > 0 {
		return
	}
	r, small := w.rng.IntN(100), !big(a.K)
	if w.S.Clock() >= 19*60 && r < 80 { // night: they sleep
		a.Pose, a.wait = Lying, 900
		return
	}
	switch {
	case r < 34 || a.Swim:
		far := 16 + w.rng.Float64()*float64(a.K.Size)*5
		t := w.rng.Float64() * 2 * math.Pi
		p := Pt{a.X + math.Cos(t)*far, a.Y + math.Sin(t)*far*.6}
		if a.box.has(int(p.X), int(p.Y)) && w.fits(a, p.X, p.Y) && !w.crowded(a, p) {
			a.way, a.wait = []Pt{p}, 1
		} else {
			a.wait = 20
		}
	case r < 50 && pet(a.K):
		a.Pose, a.wait = Sitting, 150+w.rng.IntN(400)
	case r < 72:
		a.Pose, a.wait = Grazing, 60+w.rng.IntN(map[bool]int{true: 120, false: 400}[small])
		if pet(a.K) {
			a.Pose = Standing
		}
	case r < 80:
		a.Pose, a.wait = Lying, 400+w.rng.IntN(900)
	default:
		a.Pose, a.wait, a.Dir = Standing, 50+w.rng.IntN(160), w.turned(a)
	}
}

// before tells whether an animal would walk into the player.
func (w *World) before(a *Animal, x, y float64) bool {
	return a.Map == w.Me.Map && math.Abs(x-w.Me.X) < float64(a.K.Size)+4 && math.Abs(y-w.Me.Y) < 8 &&
		math.Hypot(x-w.Me.X, y-w.Me.Y) < math.Hypot(a.X-w.Me.X, a.Y-w.Me.Y)
}

// shove makes an animal step out of the player's way.
func (w *World) shove(a *Animal) {
	if a.sent || len(a.way) > 0 || a.B != nil && a.B.Nest > 0 {
		return
	}
	for _, t := range [4]float64{0, .8, -.8, math.Pi} { // away from him, or past him
		d := math.Atan2(a.Y-w.Me.Y, a.X-w.Me.X) + t
		p := Pt{a.X + math.Cos(d)*26, a.Y + math.Sin(d)*20}
		if w.fits(a, p.X, p.Y) {
			a.way, a.wait, a.Pose = []Pt{p}, -1, Standing
			return
		}
	}
}

// ---- those that go along with the player

// track remembers where the player has walked; whoever follows him treads in his steps.
func (w *World) track() {
	p := Pt{w.Me.X, w.Me.Y}
	if n := len(w.trail); n == 0 || math.Hypot(p.X-w.trail[n-1].X, p.Y-w.trail[n-1].Y) >= 4 {
		w.trail = append(w.trail, p)
		if len(w.trail) > 80 {
			w.trail = append(w.trail[:0], w.trail[20:]...)
		}
	}
}

func (w *World) step(back int) Pt { return w.trail[max(0, len(w.trail)-1-back)] }

// company lays the steps behind a player who has just come through a door or over the edge of a map, and brings his company.
func (w *World) company() {
	w.trail = w.trail[:0]
	d := w.Me.Dir
	for k := 40; k >= 0; k-- {
		w.trail = append(w.trail, Pt{w.Me.X - DX[d]*4*float64(k), w.Me.Y - DY[d]*4*float64(k)})
	}
	m := w.Maps[w.Me.Map]
	ours := m.Outdoor || strings.HasPrefix(m.ID, "nha_minh") || strings.HasPrefix(m.ID, "chuong_")
	for _, a := range w.Herd {
		switch {
		case a.sent && a.Map != m.ID:
			w.settle(a)
		case a.B != nil && pet(a.K) && a.B.Out && ours:
			w.heelAt(a)
		}
	}
	if w.Team != nil && m.Outdoor && (!w.Plough || m.ID == yard) {
		w.heelAt(w.Team)
		w.Cart = Body{Map: m.ID, X: w.step(18).X, Y: w.step(18).Y, Dir: d}
	} else {
		w.Release()
	}
}

func (w *World) heelAt(a *Animal) {
	a.way, a.sent, a.Hid, a.late, a.Swim, a.Pose = nil, false, false, 0, false, Standing
	if len(w.trail) == 0 {
		w.track()
	}
	a.Map, a.X, a.Y, a.Dir = w.Me.Map, w.step(5).X, w.step(5).Y, w.Me.Dir
}

// heel follows the player some steps behind; when he rests, so does it.
func (w *World) heel(a *Animal, back int) {
	if a.Map != w.Me.Map { // waits at the door
		return
	}
	if w.anxious(a) {
		return
	}
	p := w.step(back)
	d := math.Hypot(p.X-a.X, p.Y-a.Y)
	if d > 300 {
		w.heelAt(a)
		return
	}
	if d < 3 || a.Pose != Standing && d < 26 {
		if a.wait++; !pet(a.K) {
			return
		}
		if a.wait == 110 {
			a.Pose = Sitting
		} else if a.wait == 900 {
			a.Pose = Lying
		}
		return
	}
	a.wait = 0
	a.toward(p, max(.9, min(4.2, d/11)))
}

// lead keeps the buffalo ahead of the ploughman.
func (w *World) lead(a *Animal) {
	d := w.Me.Dir
	p := Pt{w.Me.X + DX[d]*42, w.Me.Y + DY[d]*30 + math.Abs(DX[d])*2}
	a.X, a.Y = a.X+(p.X-a.X)*.3, a.Y+(p.Y-a.Y)*.3
	a.Map, a.Dir, a.Go, a.Walk, a.Pose = w.Me.Map, d, w.Me.Go, w.Me.Walk, Standing
}

// haul draws the cart after the buffalo.
func (w *World) haul() {
	a, c := w.Team, &w.Cart
	if a.Map != w.Me.Map {
		return
	}
	dx, dy := a.X-c.X, a.Y-c.Y
	d := math.Hypot(dx, dy*1.6) // from behind the two stand closer
	c.Map, c.Go = a.Map, false
	const pole = 52
	if d < pole {
		return
	}
	k := (d - pole) / d
	c.X, c.Y, c.Go = c.X+dx*k, c.Y+dy*k, true
	c.Walk += d - pole
	b := Animal{Body: *c}
	b.face(dx, dy)
	c.Dir = b.Dir
}

// Harness takes the buffalo by the rope, before the plough or the cart.
func (w *World) Harness(a *Animal, plough bool) {
	w.Team, w.Plough = a, plough
	a.B.Out = true
	a.way, a.sent, a.Swim = nil, false, false
	w.Cart = Body{Map: a.Map, X: a.X - 52, Y: a.Y, Dir: Right}
	if a.Dir == Left {
		w.Cart.X, w.Cart.Dir = a.X+52, Left
	}
}

// Release lets it go; it grazes where it is until the evening.
func (w *World) Release() {
	if a := w.Team; a != nil {
		w.Team = nil
		w.leave(a)
	}
}

func (w *World) leave(a *Animal) {
	a.box, a.wait, a.Pose = Box{int(a.X) - 30, int(a.Y) - 16, 60, 32}, 60, Standing
}

// Mount puts the player into the saddle.
func (w *World) Mount(a *Animal) {
	w.Release()
	w.Ride, a.B.Out = a, true
	a.way, a.sent = nil, false
	if w.Maps[a.Map].Free(a.X, a.Y) {
		w.Me.X, w.Me.Y = a.X, a.Y
	}
}

// Dismount leaves the horse standing and steps aside.
func (w *World) Dismount() {
	a := w.Ride
	if a == nil {
		return
	}
	w.Ride = nil
	a.Body = w.Me
	w.leave(a)
	m := w.Maps[w.Me.Map]
	for _, o := range [6][2]float64{{0, 11}, {20, 2}, {-20, 2}, {0, -12}, {14, 10}, {-14, 10}} {
		if x, y := a.X+o[0], a.Y+o[1]; m.Free(x, y) {
			w.Me.X, w.Me.Y = x, y
			break
		}
	}
	w.Me.Go = false
}

// Whistle calls the horse from wherever it is. "" = it is coming.
func (w *World) Whistle() string {
	b := w.S.Pet("ngua")
	m := w.Maps[w.Me.Map]
	switch {
	case b == nil:
		return "Thổi một hồi, chỉ có chim bay lên."
	case !m.Outdoor:
		return "Trong nhà thì ngựa vào sao được."
	case b.Sick > 0:
		return b.Name + " đang ốm, để nó nghỉ."
	}
	a := w.Of(b)
	if a.Map != m.ID {
		near := 1e9 // by the closest road
		for n, s := range m.Places {
			if d := math.Hypot(s.X-w.Me.X, s.Y-w.Me.Y); strings.HasPrefix(n, "tu_") && d < near || m.ID == yard && n == "chuong_ngua" {
				near = d
				a.X, a.Y = s.X, s.Y
				if n == "chuong_ngua" {
					near = -1
				}
			}
		}
	}
	a.Map, b.Out, a.Hid = m.ID, true, false
	way := m.Path(Pt{a.X, a.Y}, Pt{w.Me.X, w.Me.Y})
	if way == nil {
		return "Chỗ này ngựa không tới được."
	}
	a.way = way[:len(way)-1]
	if n := len(a.way); n > 0 { // stops a step short of him
		q := &a.way[n-1]
		if dx := q.X - w.Me.X; math.Abs(dx) < 24 {
			if x := w.Me.X + math.Copysign(26, dx); m.Free(x, w.Me.Y) {
				*q = Pt{x, w.Me.Y}
			}
		}
	}
	a.sent, a.inside, a.wait = true, false, 0
	a.box = Box{int(w.Me.X) - 40, int(w.Me.Y) - 20, 80, 40}
	return ""
}

// Near is an animal within reach: 0 = under the player's hands, 1 = just out of reach.
type Near struct {
	*Animal
	Off float64
}

// Beside lists the animals the player faces, the closest first.
func (w *World) Beside() (l []Near) {
	const reach = 17.
	fx, fy := w.Me.X+DX[w.Me.Dir]*12, w.Me.Y+DY[w.Me.Dir]*11
	for _, a := range w.Herd {
		if a.Map != w.Me.Map || a.Hid || a == w.Ride || a == w.Team && w.Plough {
			continue
		}
		dx, dy := max(0, math.Abs(a.X-fx)-float64(a.K.Size)*.8), (a.Y-2-fy)*1.1
		if d := math.Hypot(dx, dy) / reach; d < 1 {
			l = append(l, Near{a, d})
		}
	}
	slices.SortFunc(l, func(a, b Near) int { return cmp.Compare(a.Off, b.Off) })
	return l
}

// At finds the animal drawn under a point of the map.
func (w *World) At(x, y float64) *Animal {
	var best *Animal
	for _, a := range w.Herd {
		k := float64(a.K.Size)
		if a.Map == w.Me.Map && !a.Hid && a != w.Ride && math.Abs(a.X-x) < k*1.8 && y < a.Y+3 && y > a.Y-k*3 && (best == nil || a.Y > best.Y) {
			best = a
		}
	}
	return best
}

// Trot moves an animal by hand: a game with the player.
func (a *Animal) Trot(dx, dy float64) {
	a.Keep()
	a.X, a.Y = a.X+dx, a.Y+dy
	a.Go, a.Pose = true, Standing
	a.Walk += math.Hypot(dx, dy)
	a.face(dx, dy)
}

// Keep holds an animal still for the next frame, whatever it had in mind.
func (a *Animal) Keep() { a.way, a.sent, a.wait, a.hand = nil, false, 60, 2 }

// Taken removes one of a litter from where it played: it has found its home.
func (w *World) Taken(a *Animal) {
	w.Herd = slices.DeleteFunc(w.Herd, func(q *Animal) bool { return q == a })
}

// Pup finds one of a litter by its coat.
func (w *World) Pup(kind, coat string) *Animal {
	for _, a := range w.Herd {
		if a.Pup && a.K.ID == kind && a.Coat == coat {
			return a
		}
	}
	return nil
}

// Sold takes an animal out of the world.
func (w *World) Sold(b *sim.Beast) {
	w.Herd = slices.DeleteFunc(w.Herd, func(a *Animal) bool { return a.B == b })
}

// Follow sends a pet to its master's heels, or home, as its B says.
func (w *World) Follow(a *Animal) {
	if a.B.Out && a.Map == w.Me.Map {
		return // comes by itself
	}
	if a.B.Out {
		w.heelAt(a)
	} else if a.Map != yard {
		w.settle(a)
	} else {
		w.leave(a)
	}
}

// Tell puts a sign over an animal's head; one that is glad hops twice.
func (a *Animal) Tell(sign string) {
	a.Bubble, a.BubT = sign, 90
	if sign == "tim" {
		a.leap = 28
	}
}

// Rest makes an animal take a pose and keep it for a while.
func (a *Animal) Rest(pose, frames int) {
	if a.sent {
		a.still = frames
		return
	}
	a.way, a.Pose, a.wait, a.still = nil, pose, frames, frames
}

// Home puts an animal where it belongs now: a bird on her eggs, a horse in its stable.
func (w *World) Home(a *Animal) { w.settle(a) }
