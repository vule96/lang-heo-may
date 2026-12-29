// Package world is the village in motion: places, walls, and seventy-odd people going about their day.
package world

import (
	"container/heap"
	"heomay/internal/data"
	"heomay/internal/sim"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
)

type Dir int

const (
	Down Dir = iota
	Up
	Left
	Right
)

var DX, DY = [4]float64{0, 0, -1, 1}, [4]float64{1, -1, 0, 0}

func dirOf(s any) Dir {
	switch s {
	case "len":
		return Up
	case "trai":
		return Left
	case "phai":
		return Right
	}
	return Down
}

type Thing struct {
	Name string
	X, Y int
	Flat bool // hangs on a wall or lies on the floor: drawn before the people
}

type Door struct {
	X, Y, W, H int
	To, Spot   string
	Edge       bool // the border of a map, not a real door
}

type Spot struct {
	X, Y float64
	Dir  Dir
}

// Map is a place ready to walk in: 8-pixel cells say where feet may go.
type Map struct {
	*data.Map
	CW, CH int
	block  []bool
	Things []Thing
	full   []Thing // as the map has them
	Doors  []Door
	Places map[string]Spot
	Extra  func(x, y int) bool // moving obstacles in pixels: the field, things the player built
	Stalls []Stall             // put up by hand: market stands, what the carpenters have built
	Decks  []Box               // planks over water
	Clear  *Box                // where the trees have been felled
	folk   []Pt                // people standing still, for a path that leads round them
}

// Stall is a thing put up during the game: a picture, if it has one, and the ground it covers.
type Stall struct {
	Thing
	Box Box
}

func num(v any) int { f, _ := v.(float64); return int(f) }

func open(m *data.Map) *Map {
	q := &Map{Map: m, CW: m.W * 2, CH: m.H * 2, Places: map[string]Spot{}}
	q.block = make([]bool, q.CW*q.CH)
	for y, r := range m.Block {
		for x := range r {
			q.block[y*q.CW+x] = r[x] == '#'
		}
	}
	for _, t := range m.Things {
		q.Things = append(q.Things, Thing{t[0].(string), num(t[1]), num(t[2]), len(t) > 3})
	}
	q.full = q.Things
	for _, d := range m.Doors {
		q.Doors = append(q.Doors, Door{num(d[0]), num(d[1]), num(d[2]), num(d[3]), d[4].(string), d[5].(string), num(d[6]) == 1})
	}
	for k, s := range m.Spots {
		q.Places[k] = Spot{float64(num(s[0])), float64(num(s[1])), dirOf(s[2])}
	}
	return q
}

// Freeze opens or closes the ice of a lake (area "bang" of the map).
func (m *Map) Freeze(on bool) {
	a, ok := m.Areas["bang"]
	if !ok {
		return
	}
	for y := int(a[1]) * 2; y < int(a[1]+a[3])*2; y++ {
		for x := int(a[0]) * 2; x < int(a[0]+a[2])*2; x++ {
			if m.Ground[y/2][x/2] == 'w' {
				m.block[y*m.CW+x] = !on
			}
		}
	}
}

// Solid tells whether the pixel is inside something.
func (m *Map) Solid(x, y int) bool {
	cx, cy := x>>3, y>>3
	if cx < 0 || cy < 0 || cx >= m.CW || cy >= m.CH || m.block[cy*m.CW+cx] && !m.deck(x, y) {
		return true
	}
	return m.moving(x, y)
}

func (m *Map) deck(x, y int) bool {
	if m.Clear != nil && m.Clear.has(x, y) {
		return true
	}
	for _, d := range m.Decks {
		if d.has(x, y) {
			return true
		}
	}
	return false
}

func (m *Map) moving(x, y int) bool {
	for _, s := range m.Stalls {
		if s.Box.has(x, y) {
			return true
		}
	}
	return m.Extra != nil && m.Extra(x, y)
}

// Free tells whether a pair of feet fits with its middle at x, y.
func (m *Map) Free(x, y float64) bool {
	a, b, c := int(x)-5, int(x)+4, int(y)
	return !m.Solid(a, c) && !m.Solid(b, c) && !m.Solid(a, c-5) && !m.Solid(b, c-5)
}

// GroundAt is the letter of the ground under a pixel.
func (m *Map) GroundAt(x, y int) byte {
	if m.Clear != nil && m.Clear.has(x, y) {
		return 'p'
	}
	if m.deck(x, y) {
		return 'v'
	}
	x, y = x>>4, y>>4
	if x < 0 || y < 0 || x >= m.W || y >= m.H {
		return ' '
	}
	return m.Ground[y][x]
}

// DoorAt finds the way out under a pixel.
func (m *Map) DoorAt(x, y float64) *Door {
	for i := range m.Doors {
		d := &m.Doors[i]
		if int(x) >= d.X && int(x) < d.X+d.W && int(y) >= d.Y && int(y) < d.Y+d.H {
			return d
		}
	}
	return nil
}

// DoorSeen finds the door whose picture is at a point: its leaves stand above the step, and at the border of a map only a strip shows.
func (m *Map) DoorSeen(x, y float64) *Door {
	for i := range m.Doors {
		d := &m.Doors[i]
		up := 28
		if d.Edge {
			up = 6
		}
		if (Box{d.X - 6, d.Y - up, d.W + 12, d.H + up + 12}).has(int(x), int(y)) {
			return d
		}
	}
	return nil
}

type Pt struct{ X, Y float64 }

type node struct {
	at, f int
}
type queue []node

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].f < q[j].f }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(v any)        { *q = append(*q, v.(node)) }
func (q *queue) Pop() any          { o := *q; v := o[len(o)-1]; *q = o[:len(o)-1]; return v }

// Path walks from a to b over free cells, on roads when there are any. nil = no way.
func (m *Map) Path(a, b Pt) []Pt { return m.path(a, b, false) }

// path may stop short: when b is water or a wall and the free cell next to it lies on the wrong side, take the next best that can be reached.
func (m *Map) path(a, b Pt, short bool) []Pt {
	cell := func(p Pt) int {
		return min(m.CH-1, max(0, int(p.Y)>>3))*m.CW + min(m.CW-2, max(0, (int(p.X)-4)>>3))
	}
	goal := m.DoorAt(b.X, b.Y)
	var shut []Box // nobody walks through a door on his way past it
	for i := range m.Doors {
		if d := &m.Doors[i]; d != goal {
			shut = append(shut, Box{d.X - 6, d.Y, d.W + 12, d.H})
		}
	}
	ok := func(i int) bool {
		x, y := i%m.CW, i/m.CW
		if x+1 >= m.CW || (m.block[i] || m.block[i+1]) && !m.deck(x*8+8, y*8+4) {
			return false
		}
		for _, d := range shut {
			if d.has(x*8+8, y*8+6) {
				return false
			}
		}
		for _, p := range m.folk {
			if math.Abs(p.X-float64(x*8+8)) < 10 && math.Abs(p.Y-float64(y*8+6)) < 7 {
				return false
			}
		}
		l, r, t, b := x*8+3, x*8+12, y*8+1, y*8+6 // where the feet are when they stand on this node
		return !m.moving(l, b) && !m.moving(r, b) && !m.moving(l, t) && !m.moving(r, t)
	}
	s, g := m.near(cell(a), ok), m.near(cell(b), ok)
	if short { // the player cannot step through what he stands against
		if q := m.near(cell(a), func(i int) bool {
			return ok(i) && m.open(a, Pt{float64(i%m.CW)*8 + 8, float64(i/m.CW)*8 + 6})
		}); q >= 0 {
			s = q
		}
	}
	if s < 0 || g < 0 {
		return nil
	}
	n := m.CW * m.CH
	cost, from := make([]int32, n), make([]int32, n)
	gx, gy := g%m.CW, g/m.CW
	h := func(i int) int { return 2 * (abs(i%m.CW-gx) + abs(i/m.CW-gy)) }
	q := &queue{{s, h(s)}}
	cost[s], from[s] = 1, int32(s)
	for q.Len() > 0 {
		c := heap.Pop(q).(node)
		if c.at == g {
			break
		}
		x := c.at % m.CW
		for k, d := range [4]int{1, -1, m.CW, -m.CW} {
			t := c.at + d
			if t < 0 || t >= n || k == 0 && x == m.CW-1 || k == 1 && x == 0 || !ok(t) {
				continue
			}
			w := int32(3)
			switch m.Ground[t/m.CW/2][t%m.CW/2] {
			case 'p', 'v', 'f':
				w = 2
			}
			if p := int(from[c.at]); p != c.at && c.at-p != d { // a turn costs a little: straight walks look human
				w++
			}
			if v := cost[c.at] + w; cost[t] == 0 || v < cost[t] {
				cost[t], from[t] = v, int32(c.at)
				heap.Push(q, node{t, int(v) + h(t)})
			}
		}
	}
	if cost[g] == 0 && short && !ok(cell(b)) {
		g = m.near(cell(b), func(i int) bool { return cost[i] > 0 })
	}
	if g < 0 || cost[g] == 0 {
		return nil
	}
	pt := func(i int) Pt { return Pt{float64(i%m.CW)*8 + 8, float64(i/m.CW)*8 + 6} }
	var o []Pt
	for i, last := g, 0; ; {
		p := int(from[i])
		if d := i - p; d != last || i == g {
			o = append(o, pt(i))
			last = d
		}
		if p == i {
			break
		}
		i = p
	}
	o = append(o, pt(s))
	for i, j := 0, len(o)-1; i < j; i, j = i+1, j-1 {
		o[i], o[j] = o[j], o[i]
	}
	return append(o, b)
}

// Way is the player's path to a point of the present map: it goes round people who stand still.
func (w *World) Way(x, y float64) []Pt {
	m := w.Maps[w.Me.Map]
	for _, a := range w.Folk {
		if !a.Away && !a.Go && a.Hand == nil && a.Map == w.Me.Map && !w.Abed(a) && (math.Abs(a.X-w.Me.X) >= 10 || math.Abs(a.Y-w.Me.Y) >= 7) {
			m.folk = append(m.folk, Pt{a.X, a.Y})
		}
	}
	p := m.path(Pt{w.Me.X, w.Me.Y}, Pt{x, y}, true)
	m.folk = m.folk[:0]
	if p == nil { // they fill the whole passage: walk up to them and squeeze past
		p = m.path(Pt{w.Me.X, w.Me.Y}, Pt{x, y}, true)
	}
	return p
}

// open tells whether one can walk straight from a to b.
func (m *Map) open(a, b Pt) bool {
	n := int(max(math.Abs(b.X-a.X), math.Abs(b.Y-a.Y)))/2 + 1
	for i := 1; i <= n; i++ {
		k := float64(i) / float64(n)
		if !m.Free(a.X+(b.X-a.X)*k, a.Y+(b.Y-a.Y)*k) {
			return false
		}
	}
	return true
}

// near finds the closest free cell when the wanted one is taken; of two as close, the one in front, for people stand behind counters.
func (m *Map) near(i int, ok func(int) bool) int {
	if ok(i) {
		return i
	}
	x, y := i%m.CW, i/m.CW
	best, bd := -1, 1<<30
	for dy := 5; dy >= -5; dy-- {
		for dx := -5; dx <= 5; dx++ {
			if a, b, d := x+dx, y+dy, dx*dx+dy*dy; d < bd && a >= 0 && b >= 0 && a < m.CW-1 && b < m.CH && ok(b*m.CW+a) {
				best, bd = b*m.CW+a, d
			}
		}
	}
	return best
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// Body is anything with feet and a direction.
type Body struct {
	Map  string
	X, Y float64
	Dir  Dir
	Walk float64 // distance walked, drives the steps
	Go   bool    // moving this frame
}

// Actor is a villager on the move.
type Actor struct {
	Body
	P      *data.Person
	Away   bool // not to be seen: asleep, in the back room or out of the village
	Goal   data.Stop
	off    float64
	path   []Pt
	next   *Door // where the present walk leaves the map
	think  bool  // waits for its turn to look for a way
	stuck  int
	Face   int // frames left looking at the player
	Speed  float64
	Bubble string // little sign over the head
	BubT   int
	Hop    int    // frames left of a leap for joy
	Net    string // what shows on the face, for so many frames
	NetT   int
	Hand   *sim.Hand // at work on the farm: one of the little folk
}

type World struct {
	DB     *data.DB
	Floor  *sim.Floor // the storey of a mine that the map "ham" shows
	Bats   []*Bat
	S      *sim.State
	Maps   map[string]*Map
	Me     Body
	Folk   []*Actor
	ByID   map[string]*Actor
	routes map[[2]string][]string
	turn   int
	days   [][]data.Stop     // where everybody goes today
	push   int               // frames the player has been pushing against somebody
	Weak   bool              // he can hardly stand, and his dog sees it
	seats  map[string]string // where people stand at today's feast
	Booths []Booth           // the stands of today's market
	stroll map[string][]data.Stop

	Herd   []*Animal
	Ride   *Animal // the horse under the player
	Team   *Animal // the buffalo on its rope,
	Plough bool    // before the plough and not the cart
	Cart   Body
	trail  []Pt // where the player has walked
	rng    *rand.Rand
}

func New(db *data.DB, s *sim.State) *World {
	w := &World{DB: db, S: s, Maps: map[string]*Map{}, ByID: map[string]*Actor{}, routes: map[[2]string][]string{}, days: make([][]data.Stop, len(db.Folk)), rng: rand.New(rand.NewPCG(3, 9))}
	for id, m := range db.Maps {
		w.Maps[id] = open(m)
	}
	for _, id := range []string{"nong_trai", "nha_kinh"} {
		w.Maps[id].Extra = func(x, y int) bool {
			t := s.Plot(id).At(x>>4, y>>4)
			if t == nil || !t.Solid() {
				return false
			}
			return t.K != sim.Sapling || abs(x&15-8) < 6 // only the trunk
		}
	}
	for _, id := range []string{"nha_minh", "nha_minh2", "nha_minh3", "nha_minh4"} {
		w.Maps[id].Extra = s.Furnished
	}
	for _, id := range []string{"rung", "nui", "xom_tren", "doi_che"} {
		w.Maps[id].Extra = func(x, y int) bool { return s.LogAt(id, x>>4, y>>4) != nil }
	}
	for _, p := range db.Folk {
		a := &Actor{P: p, Speed: 1}
		if p.Age >= 60 {
			a.Speed = .72
		} else if p.Age < 14 {
			a.Speed = 1.25
		}
		w.Folk = append(w.Folk, a)
		w.ByID[p.ID] = a
	}
	w.Morning()
	w.Place(s.House(), "giuong")
	return w
}

// Place moves the player to a spot.
func (w *World) Place(m, spot string) {
	s, ok := w.Maps[m].Places[spot]
	if !ok { // the bigger houses all open on the same doorstep
		s, ok = w.Maps[m].Places[strings.TrimRight(spot, "0123456789")]
	}
	if !ok {
		s = w.Maps[m].Places["cua"]
	}
	w.Me.Map, w.Me.X, w.Me.Y, w.Me.Dir = m, s.X, s.Y, s.Dir
	w.company()
}

// today works out the stops of a person's day: the most particular plan that fits, with the extra outings laid over it.
func (w *World) today(p *data.Person) []data.Stop {
	if !w.S.Lives(p) || w.S.Working(p.ID) != nil {
		return nil
	}
	if w.S.Storm() {
		l, _ := w.indoors(p)
		return l
	}
	if w.S.Count["cum"] > w.S.Day && p.Index%2 == w.S.Day%2 && p.Kind == "" && w.S.Feast() == nil && !w.DB.Keeps(p.ID) { // the flu: half the village stays in bed, shopkeepers drag themselves to the counter
		if w.S.AtHome() && w.S.Wife.ID == p.ID {
			l, _ := w.indoors(p)
			return l
		}
		return nil
	}
	wife := w.S.AtHome() && w.S.Wife.ID == p.ID
	wed := wife || w.S.Spouse(p.ID) != ""
	now := map[string]bool{data.SeasonID[w.S.Season()]: true, data.DayKeys[w.S.Weekday()]: true, "mua": w.S.Wet() || w.S.Snow(),
		"vo": wife, "cuoi": wed && !wife, "o_lai": w.S.Fits("o_lai:" + p.ID), "bia": w.S.Count["ghep_bia"] > 0, "bia_do": w.S.Count["ghep_bia"] > 0 && w.S.Count["bia_xong"] == 0}
	if wife && w.S.Wife.Due > 0 && w.S.Wife.Due-w.S.Day < 20 { // near her time she stays at home
		now["mua"] = true
	}
	if w.S.Weekday() == 2 && w.S.Law("cho_hai") != nil { // it is the day of the second market
		now["t7"] = true
	}
	fits := func(when []string) (n int, ok bool) {
		days := 0
		for _, c := range when {
			from, to, dates := span(c)
			switch d := w.S.Date(); {
			case isDay(c) || dates: // several days in one line mean any of them
				days++
				if now[c] || dates && d >= from && d <= to {
					n, days = n+1, -99
				}
			case (c == "vo" || c == "cuoi") && now[c]: // a new life comes before every old habit
				n += 10
			case now[c] || c[0] == '-' && !now[c[1:]]:
				n++
			default:
				return 0, false
			}
		}
		return n, days <= 0
	}
	var best []data.Stop
	score := -1
	for _, pl := range p.Plans {
		if n, ok := fits(pl.When); ok && !pl.More && n >= score {
			best, score = pl.Stops, n
		}
	}
	for _, pl := range p.Plans {
		if _, ok := fits(pl.When); ok && pl.More && best != nil && !wife {
			best = lay(best, pl.Stops, p.Home)
		}
	}
	if l := w.builders(p.ID); l != nil && w.S.Weekday() != 2 {
		best = lay(best, l, p.Home)
	}
	if l := w.visiting(p); l != nil {
		best = l
	}
	for _, l := range [2][]data.Stop{w.trading(p), w.outing(p)} { // the market first, then a feast somewhere else
		if l == nil {
			continue
		}
		if best == nil { // a stranger comes for the day and goes away after it
			road := data.Stop{Map: l[0].Map, Spot: w.road(l[0].Map)}
			best = []data.Stop{road}
			l[len(l)-1].Map, l[len(l)-1].Spot = road.Map, road.Spot
		}
		best = lay(best, l, p.Home)
	}
	out := slices.Clone(curfew(w.S, best))
	for i := range out {
		out[i].Map = w.Real(out[i].Map)
	}
	return out
}

// lay puts an outing over an ordinary day.
func lay(day, out []data.Stop, home string) []data.Stop {
	first, last := out[0].Min, out[len(out)-1]
	var o []data.Stop
	back := data.Stop{Map: home, Spot: "trong"}
	for _, s := range day {
		if s.Min < first {
			o = append(o, s)
		}
		if s.Min <= last.Min {
			back = s
		}
	}
	o = append(o, out...)
	if last.Map == "" { // the outing is over: go on with the ordinary day
		o[len(o)-1] = data.Stop{Min: last.Min, Map: back.Map, Spot: back.Spot}
		for _, s := range day {
			if s.Min > last.Min {
				o = append(o, s)
			}
		}
	}
	return o
}

// span reads a condition like d12-14: those days of any season.
func span(c string) (from, to int, ok bool) {
	a, b, dash := strings.Cut(strings.TrimPrefix(c, "d"), "-")
	from, e1 := strconv.Atoi(a)
	to, e2 := strconv.Atoi(b)
	return from, to, dash && c[0] == 'd' && e1 == nil && e2 == nil
}

func isDay(c string) bool {
	for _, k := range data.DayKeys {
		if k == c {
			return true
		}
	}
	return false
}

// Where says which stop a person should be at now. ok = false: at home, out of sight.
func (w *World) Where(p *data.Person) (st data.Stop, ok bool) {
	for _, s := range w.days[p.Index] {
		if s.Min <= w.S.Clock() {
			st, ok = s, true
		}
	}
	return st, ok && !leaving(st.Spot)
}

// leaving marks the last stop of a day: into the back room, or for guests the road out of the village.
func leaving(spot string) bool { return spot == "trong" || strings.HasPrefix(spot, "tu_") }

// Morning sets the scene for a new day.
func (w *World) Morning() {
	w.Maps["nui"].Freeze(w.S.Season() == 3)
	clear(w.routes) // houses and bridges come and go
	w.raise()
	w.raiseTown()
	w.customs()
	w.stele()
	w.gather()
	w.Fit()
	w.children()
	w.muster()
	w.Shift()
}

// Shift puts all the people where the hour wants them, without walking.
func (w *World) Shift() {
	for _, a := range w.Folk {
		w.days[a.P.Index] = w.today(a.P)
		if a.Hand = w.S.Working(a.P.ID); a.Hand != nil {
			a.Away = true
		}
	}
	for _, a := range w.Folk {
		if a.Hand != nil {
			continue
		}
		st, ok := w.Where(a.P)
		a.Away, a.Goal, a.path, a.next, a.think, a.Go = !ok, st, nil, nil, false, false
		if ok {
			s := w.seat(a, st)
			a.Map, a.X, a.Y, a.Dir = st.Map, s.X, s.Y, s.Dir
		} else if a.P.Home != "" && w.Maps[a.P.Home] != nil {
			s := w.Maps[a.P.Home].Places["trong"]
			a.Map, a.X, a.Y = a.P.Home, s.X, s.Y
		}
	}
}

// seat shifts a person sideways when the spot is already somebody's.
func (w *World) seat(a *Actor, st data.Stop) Spot {
	s := w.Maps[st.Map].Places[st.Spot]
	n := 0
	for _, b := range w.Folk {
		if b != a && !b.Away && b.Goal.Map == st.Map && b.Goal.Spot == st.Spot {
			n++
		}
	}
	for k := 0; k < n*2; k++ {
		o := float64((k/2+1)*16) * float64(1-k%2*2)
		if w.Maps[st.Map].Free(s.X+o, s.Y) {
			n--
			if n <= 0 {
				s.X += o
				return s
			}
		}
	}
	return s
}

// Route lists the maps from a to b.
func (w *World) Route(a, b string) []string {
	k := [2]string{a, b}
	if r, ok := w.routes[k]; ok {
		return r
	}
	from, q := map[string]string{a: a}, []string{a}
	for len(q) > 0 && from[b] == "" {
		m := q[0]
		q = q[1:]
		for _, d := range w.Maps[m].Doors {
			if to := w.Real(d.To); to != "" && from[to] == "" && !w.flooded(m, to) && (to == b || w.Maps[to].Outdoor) {
				from[to] = m
				q = append(q, to)
			}
		}
	}
	var r []string
	if from[b] != "" {
		for m := b; m != a; m = from[m] {
			r = append([]string{m}, r...)
		}
	}
	w.routes[k] = r
	return r
}

// Step moves the villagers one frame. clock = outdoor time is running; otherwise only the room of the player lives.
func (w *World) Step(clock bool) {
	if clock {
		w.crew()
		for _, a := range w.Folk {
			if a.Hand != nil {
				continue
			}
			st, ok := w.Where(a.P)
			if !ok && st.Spot == "" { // before the first stop, or a stormy day
				if !a.Away {
					st, ok = data.Stop{Map: a.P.Home, Spot: "trong"}, a.P.Home != ""
				} else {
					continue
				}
			}
			if st != a.Goal && (ok || leaving(st.Spot) && !a.Away) {
				a.Goal, a.think = st, true
				if a.Away && a.P.Home == "" { // a guest comes in by the road
					w.enter(a, st.Map)
				}
				a.Away = false
			}
		}
	}
	for i := range w.Folk { // one search for a way per frame keeps every frame short
		a := w.Folk[(w.turn+i)%len(w.Folk)]
		if a.think {
			w.turn += i + 1
			w.plan(a)
			break
		}
	}
	for _, a := range w.Folk {
		if a.NetT > 0 {
			a.NetT--
		}
		if a.BubT > 0 {
			a.BubT--
		}
		if a.Hand != nil {
			continue
		}
		a.Go = false
		if a.Away || !clock && a.Map != w.Me.Map {
			continue
		}
		if a.Face > 0 {
			a.Face--
			continue
		}
		w.walk(a)
	}
	w.stepHerd()
}

func (w *World) plan(a *Actor) {
	a.think, a.path, a.next, a.stuck = false, nil, nil, 0
	m := w.Maps[a.Map]
	if m == nil || w.Maps[a.Goal.Map] == nil {
		return
	}
	if a.Map == a.Goal.Map {
		s := w.seat(a, a.Goal)
		a.path = m.Path(Pt{a.X, a.Y}, Pt{s.X, s.Y})
		if a.path == nil {
			a.X, a.Y, a.Dir = s.X, s.Y, s.Dir
			w.arrive(a)
		}
		return
	}
	r := w.Route(a.Map, a.Goal.Map)
	if len(r) == 0 {
		return
	}
	for i := range m.Doors {
		if d := &m.Doors[i]; w.Real(d.To) == r[0] {
			a.next = d
			a.path = m.Path(Pt{a.X, a.Y}, Pt{float64(d.X + d.W/2), float64(d.Y + d.H/2)})
			if a.path == nil {
				w.through(a)
			}
			return
		}
	}
}

func (w *World) through(a *Actor) {
	d := a.next
	to := w.Real(d.To)
	s, ok := w.Maps[to].Places[d.Spot]
	if !ok {
		s = w.Maps[to].Places["cua"]
	}
	a.Map, a.X, a.Y, a.Dir, a.next, a.think = to, s.X, s.Y, s.Dir, nil, true
}

// road is the first spot of a map where a way leads out of it.
func (w *World) road(m string) (o string) {
	for s := range w.Maps[m].Places {
		if strings.HasPrefix(s, "tu_") && (o == "" || s < o) {
			o = s
		}
	}
	return o
}

// enter puts a guest at the edge of a map.
func (w *World) enter(a *Actor, m string) {
	for _, d := range w.Maps[m].Doors {
		if s, ok := w.Maps[m].Places["tu_"+d.To]; ok && d.Edge {
			a.Map, a.X, a.Y = m, s.X, s.Y
			return
		}
	}
}

func (w *World) arrive(a *Actor) {
	if leaving(a.Goal.Spot) {
		a.Away = true
	}
	a.Dir = w.Maps[a.Goal.Map].Places[a.Goal.Spot].Dir
}

func (w *World) walk(a *Actor) {
	if len(a.path) == 0 {
		return
	}
	if a.Map == w.Me.Map { // wait a moment for the player to step aside, then squeeze past, unless this is the very place to get to
		on := func(p Pt) bool { return math.Abs(p.X-w.Me.X) < 9 && math.Abs(p.Y-w.Me.Y) < 7 }
		if on(Pt{a.X + DX[a.Dir]*8, a.Y + DY[a.Dir]*6}) && (a.stuck < 40 || a.next == nil && on(a.path[len(a.path)-1])) {
			a.stuck++
			return
		}
	}
	p := a.path[0]
	dx, dy := p.X-a.X, p.Y-a.Y
	if math.Abs(dx) <= a.Speed && math.Abs(dy) <= a.Speed {
		a.X, a.Y = p.X, p.Y
		if a.path = a.path[1:]; len(a.path) == 0 {
			if a.next != nil {
				w.through(a)
			} else {
				a.stuck = 0
				w.arrive(a)
			}
		}
		return
	}
	a.Go = true
	a.Walk += a.Speed
	if math.Abs(dx) > a.Speed {
		a.X += math.Copysign(a.Speed, dx)
		a.Dir = Left
		if dx > 0 {
			a.Dir = Right
		}
	} else {
		a.Y += math.Copysign(a.Speed, dy)
		a.Dir = Up
		if dy > 0 {
			a.Dir = Down
		}
	}
}

// Here lists the visible people of a map.
func (w *World) Here(m string) []*Actor {
	var o []*Actor
	for _, a := range w.Folk {
		if !a.Away && a.Map == m {
			o = append(o, a)
		}
	}
	return o
}

// Someone finds the person the player faces.
func (w *World) Someone(reach float64) *Actor {
	var best *Actor
	bd := reach * reach
	fx, fy := w.Me.X+DX[w.Me.Dir]*13, w.Me.Y+DY[w.Me.Dir]*13
	for _, a := range w.Here(w.Me.Map) {
		if w.Abed(a) {
			continue
		}
		dx, dy := a.X-fx, (a.Y-fy)*1.2
		if d := dx*dx + dy*dy; d < bd {
			best, bd = a, d
		}
		// a counter keeps people apart: look one tile further across it
		dx, dy = a.X-w.Me.X-DX[w.Me.Dir]*36, (a.Y-w.Me.Y-DY[w.Me.Dir]*36)*1.2
		if d := dx*dx + dy*dy; d < bd && (w.Maps[w.Me.Map].Solid(int(fx), int(fy)) || w.Maps[w.Me.Map].Solid(int(fx+DX[w.Me.Dir]*9), int(fy+DY[w.Me.Dir]*9))) {
			best, bd = a, d
		}
	}
	return best
}

// Near finds the closest person standing within reach on any side, with no wall between.
func (w *World) Near(reach float64) *Actor {
	var best *Actor
	bd := reach * reach
	for _, a := range w.Here(w.Me.Map) {
		dx, dy := a.X-w.Me.X, (a.Y-w.Me.Y)*1.2
		if d := dx*dx + dy*dy; d < bd && a.Hand == nil && !w.Abed(a) && !w.Maps[w.Me.Map].Solid(int(a.X+w.Me.X)/2, int(a.Y+w.Me.Y)/2) {
			best, bd = a, d
		}
	}
	return best
}

// Move walks the player, sliding along walls and slipping round corners. It reports whether the feet moved.
func (w *World) Move(dx, dy float64) bool {
	m, b, met, beast := w.Maps[w.Me.Map], &w.Me, false, false
	blocked := func(x, y float64) bool {
		if !m.Free(x, y) {
			return true
		}
		for _, a := range w.Folk {
			if a.Away || a.Go || a.Map != b.Map || a.Hand != nil || w.Abed(a) {
				continue
			}
			if math.Abs(a.X-x) < 10 && math.Abs(a.Y-y) < 7 && (math.Abs(a.X-b.X) >= 10 || math.Abs(a.Y-b.Y) >= 7) {
				met = true
				return w.push < 24 // nobody can shut the player in: after a moment he slips past
			}
		}
		for _, a := range w.Herd {
			if a.Map != b.Map || a.Go || a.Hid || a.Swim || a == w.Ride || a == w.Team || a.B != nil && pet(a.K) && a.B.Out {
				continue
			}
			r := float64(a.K.Size) + 4
			if math.Abs(a.X-x) < r && math.Abs(a.Y-y) < 7 && (math.Abs(a.X-b.X) >= r || math.Abs(a.Y-b.Y) >= 7) {
				w.shove(a)
				if big(a.K) {
					met, beast = true, true
				}
				return big(a.K) && w.push < 14
			}
		}
		return false
	}
	ox, oy := b.X, b.Y
	// slip looks for an opening a few pixels to either side and says which way it is, 0 = none
	slip := func(open func(off float64) bool) float64 {
		for k := 1.; k <= 9; k++ {
			for _, s := range [2]float64{-1, 1} {
				if open(s * k) {
					return s
				}
			}
		}
		return 0
	}
	if dx != 0 && !blocked(b.X+dx, b.Y) {
		b.X += dx
	} else if dx != 0 && dy == 0 && !beast { // round a corner or a person; an animal steps aside by itself
		if s := slip(func(o float64) bool { return !blocked(b.X+dx, b.Y+o) }); s != 0 && !blocked(b.X, b.Y+s) {
			b.Y += s
		}
	}
	if dy != 0 && !blocked(b.X, b.Y+dy) {
		b.Y += dy
	} else if dy != 0 && dx == 0 && !beast {
		if s := slip(func(o float64) bool { return !blocked(b.X+o, b.Y+dy) }); s != 0 && !blocked(b.X+s, b.Y) {
			b.X += s
		}
	}
	if met {
		w.push++
	} else {
		w.push = 0
	}
	d := math.Hypot(b.X-ox, b.Y-oy)
	b.Walk += d
	b.Go = d > .01
	return b.Go
}

// Water names what one fishes in at a pixel: song, ho, ao, thac, bien, or "" on dry land.
func (m *Map) Water(x, y int) string {
	in := func(a string) bool {
		r, ok := m.Areas[a]
		return ok && float64(x) >= r[0]*16 && float64(x) < (r[0]+r[2])*16 && float64(y) >= r[1]*16 && float64(y) < (r[1]+r[3])*16
	}
	switch m.GroundAt(x, y) {
	case 'n':
		return "bien"
	case 'w':
		switch {
		case m.ID == "nong_trai" || in("ho_sen") || in("ao"):
			return "ao"
		case in("thac"):
			return "thac"
		case in("ho"):
			return "ho"
		}
		return "song"
	}
	return ""
}
