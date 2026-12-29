package scene

import (
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"slices"
	"strconv"
	"strings"
)

// Peek opens any screen by name, without playing up to it: for pictures and tests.
//
//	play  swoon  title  logo  bag  ship  chest  rack  fridge  calendar  folk  pause  keys  sleep  tv  shop:tap_hoa  talk:suong:cuoi:words  cut:mo_dau
//	stock:2  litter:cho  naming:bo  trai_ga:0  trai_bo:1  nha_ong  nha_det  ride  plough  cart
//	guest:chu_chop:lai  flash  notices  giving:cau  family  promises  market  catch:2  contest:nam_moi  race:2  bets  exchange
//	album:2 (the third leaf)  album:2:5 (a thing on it)  years  finale:vua_cho  assembly  parade
//	smith:0  carpenter:1  cook  try  served:pho_nam  jars  attic  placing:3  pond  records  lift:mo_ho
func (g *Game) Peek(what string) {
	name, arg, _ := strings.Cut(what, ":")
	if name == "title" || name == "logo" {
		t := newTitle(g)
		t.mode = -b2i(name == "logo")
		g.Reset(t)
		return
	}
	g.Reset(newPlay())
	switch name {
	case "wake":
		g.wake()
	case "swoon": // swoon, or swoon:ngu at two in the morning
		g.S.Tired = map[bool]int{true: 60, false: 100}[arg == "ngu"]
		g.faint()
	case "bag":
		g.Push(newBag(g, bagOnly))
	case "ship":
		g.Push(newBag(g, bagShip))
	case "chest":
		g.Push(newBag(g, bagChest))
	case "rack":
		g.Push(newBag(g, bagRack))
	case "fridge":
		g.Push(newBag(g, bagFridge))
	case "calendar":
		g.Push(newCalendar(g))
	case "folk":
		g.Push(newFolk(g))
	case "pause":
		g.Push(newPause(g))
	case "keys":
		g.Push(&keys{})
	case "sleep":
		g.Push(newSleep(g))
	case "abed":
		g.Push(turnIn(g))
	case "rising":
		g.Push(&rising{})
	case "morning":
		g.Push(&bed{stage: 2})
	case "tv":
		g.telly()
	case "shop":
		sh := g.DB.Shops[arg]
		g.Push(newShop(g, sh, g.DB.People[sh.Staff[0]], nil))
	case "talk":
		a := strings.SplitN(arg, ":", 3)
		g.Say(g.DB.People[a[0]], a[1], a[2], nil)
	case "cut": // cut:dam_cuoi:man:phi, cut:ket_vua_cho:man: (an ending is told in the hall)
		a := append(strings.Split(arg, ":"), "", "")
		v := g.advice()
		v["em"], v["re"], v["ket"], v["may_nam"] = a[1], a[2], "them_nam", "ba năm"
		if end, ok := strings.CutPrefix(a[0], "ket_"); ok {
			l := g.DB.Cuts["hop_lang"]
			a[0], v["ket"] = "@"+a[0], end
			g.DB.Cuts[a[0]] = append(slices.Clone(l[:slices.Index(l, "sang")+1]), "chen ket_$ket")
		}
		g.CutWith(a[0], v, nil)
	case "guest": // guest:chu_chop, guest:chu_chop:lai = he has been here before
		id, again, _ := strings.Cut(arg, ":")
		visitors[id](g, g.DB.People[id], again != "", nil)
	case "flash":
		g.flash = 34
	case "notices":
		g.Push(&notices{})
	case "giving":
		g.civic(arg)
	case "family":
		g.Push(&household{})
	case "promises":
		g.Push(&promises{})
	case "album":
		q := &album{top: true}
		leaf, cur, one := strings.Cut(arg, ":")
		q.leaf, _ = strconv.Atoi(leaf)
		if one {
			q.cur, _ = strconv.Atoi(cur)
			q.top = false
		}
		g.Push(q)
	case "years":
		g.Push(&years{})
	case "finale":
		g.S.Count["hop_lang"] = g.S.Year()
		g.S.Count["ket:"+arg]++
		g.Push(&finale{end: g.DB.End(arg), t: 200, then: func() {}})
	case "parade":
		g.Push(newParade(g, func() {}))
	case "assembly": // assembly:den_ngo:nuoi_meo = what is asked for tonight
		if a := strings.Split(arg, ":"); arg != "" {
			g.S.SetMotions(a...)
		}
		g.assembly("hop_lang", func() {})
	case "market":
		q := g.W.Maps["lang_giua"].Places["dung_ban"]
		g.W.Me.Map, g.W.Me.X, g.W.Me.Y = "lang_giua", q.X, q.Y
		g.Push(newStall(g))
	case "race": // race:2 = he rides in the third lane, race:-1 = he watches
		n, _ := strconv.Atoi(arg)
		r := g.S.Rand()
		h, _ := field(r, g.S.Fair() != nil && g.S.Fair().Visitor == rider.who)
		if n >= 0 {
			h[n].name = "Gió"
		}
		f := g.S.Feast()
		if f == nil {
			f = &data.Feast{}
		}
		g.Push(newRace(g, f, h, n, "Vòng 3", r, func(int) {}))
	case "bets":
		h, odds := field(g.S.Rand(), false)
		g.Push(&bets{h: h, odds: odds, title: "Vòng 1", then: func([5]int, bool) {}})
	case "exchange":
		g.Push(&exchange{})
	case "contest": // contest:hoi_boi
		f := g.S.Feast() // as it is held this year
		for _, q := range g.DB.Feasts {
			if q.ID == arg && (f == nil || f.ID != arg) {
				f = q
			}
		}
		contests[f.Game](g, f, func(int) {})
	case "catch":
		n, _ := strconv.Atoi(arg)
		c := newCatch(&gigs[n], g.DB.People[gigs[n].Boss], 7)
		c.t = 1
		g.Push(c)
	case "smith", "carpenter":
		n, _ := strconv.Atoi(arg)
		q := map[string]struct {
			who  string
			tabs []benchTab
		}{"smith": {"chu_de", forge}, "carpenter": {"chu_xoan", joinery}}[name]
		g.Push(newBench(g, g.DB.People[q.who], "Lò đang đỏ. Có quặng thì đưa đây, có chuyện thì nói lẹ.", nil, n, q.tabs...))
	case "cook":
		cookbook(g)
	case "try":
		g.Push(newTrial(g))
	case "served":
		cookbook(g)
		g.Push(&served{id: arg, q: 2, tools: g.DB.Dish[arg].Tools, t: 60})
	case "jars":
		g.Push(&jars{})
	case "attic":
		g.Push(&attic{})
	case "placing":
		n, _ := strconv.Atoi(arg)
		g.Push(newPlacing(g, n))
	case "pond":
		g.Push(&pond{})
	case "records":
		g.Push(&records{})
	case "lift":
		g.shaft(arg)
	case "stock":
		n, _ := strconv.Atoi(arg)
		q := newStock(g, nil)
		q.cur, q.act = n, map[bool]int{true: 0, false: -1}[arg != ""]
		g.Push(q)
	case "litter":
		g.adopt(arg, "Chọn "+data.Lower(g.DB.Kinds[arg].Young), "", func(*sim.Beast) {})
	case "naming":
		k := g.DB.Kinds[arg]
		g.christen(k, k.CoatL[0], true, "Trứng nở rồi. Đặt cho nó một cái tên.", func(string) {})
	case "trai_ga", "trai_bo", "nha_ong", "nha_det":
		n, _ := strconv.Atoi(arg)
		sh := g.DB.Shops[name]
		tabs := map[string][]benchTab{"trai_ga": henYard, "trai_bo": cattle, "nha_ong": apiary, "nha_det": silk}[name]
		g.Push(newBench(g, g.DB.People[sh.Staff[0]], sh.Hello[0], nil, n, tabs...))
	case "ride", "plough", "cart":
		if a := g.W.Of(g.S.Pet(map[bool]string{true: "ngua", false: "trau"}[name == "ride"])); name == "ride" {
			a.Map = g.W.Me.Map
			a.X, a.Y = g.W.Me.X, g.W.Me.Y
			g.W.Mount(a)
		} else {
			g.W.Harness(a, name == "plough")
			g.W.Place(g.W.Me.Map, arg)
		}
	}
}

// Glance says which screen is on top and what can be chosen there: the eyes of the bot.
type Glance struct {
	Screen string
	Picks  []string
	Cur    int
	Ready  bool          // the words have all appeared
	Story  bool          // a scene asks, not somebody on the road
	Rod    string        // while fishing: nem, doi (waiting), can (a bite), keo (the fight), xong
	Hint   string        // what the main button would do
	Who    *world.Animal // and to which animal
	Speaks string        // whose words are on the board, "" = nobody's
	Line   float64       // tension of the line, and the middle of its safe zone
	Safe   float64
	Me     float64 // in a job of the season: where the basket is, and where it should be
	Aim    float64
}

func (g *Game) Look() Glance {
	switch t := g.Top().(type) {
	case *title:
		return Glance{Screen: "title"}
	case *play:
		q := Glance{Screen: "play", Cur: t.slot, Hint: t.hint.text, Who: t.hint.who, Ready: t.act == 0 && t.hold == 0 && t.rod == nil && t.disc == nil && !g.Busy()}
		if r := t.rod; r != nil {
			q.Rod = [6]string{"nem", "nem", "doi", "can", "keo", "xong"}[r.stage]
			if r.stage == fighting {
				lo, hi := r.zone(min(g.S.Tools["can_cau"], data.Best))
				q.Line, q.Safe = r.line, (lo+hi)/2
			}
		}
		return q
	case *talk:
		q := Glance{Screen: "talk", Cur: t.cur, Ready: int(t.shown) >= t.full()}
		if n := len(g.stack); n > 1 {
			_, q.Story = g.stack[n-2].(*cut)
		}
		if t.who != nil {
			q.Speaks = t.who.ID
		}
		if t.page == len(t.pages)-1 {
			q.Picks = t.picks
		}
		return q
	case *shop:
		q := Glance{Screen: "shop", Cur: t.cur, Ready: true}
		for _, i := range t.goods {
			q.Picks = append(q.Picks, i.Item.ID)
		}
		return q
	case *trial:
		return Glance{Screen: "trial", Cur: t.cur, Ready: true}
	case *bench:
		q := Glance{Screen: "bench", Cur: t.cur, Ready: true}
		for _, o := range t.all {
			q.Picks = append(q.Picks, o.name)
		}
		return q
	case *bag:
		return Glance{Screen: "bag", Cur: t.cur, Ready: true}
	case *bed, *rising:
		return Glance{Screen: "sleep"}
	case *cut:
		return Glance{Screen: "cut"}
	case *naming:
		return Glance{Screen: "naming", Ready: true}
	case *notices:
		q := Glance{Screen: "notices", Cur: t.cur, Ready: true}
		for _, a := range g.S.Board {
			q.Picks = append(q.Picks, a.ID)
		}
		return q
	case *giving:
		return Glance{Screen: "giving", Cur: t.row*3 + t.step, Ready: true}
	case *stall:
		return Glance{Screen: "stall", Ready: t.stage == 0}
	case *catching:
		return Glance{Screen: "catch", Ready: t.over > 30, Me: t.x, Aim: t.aim()}
	case *litter:
		return Glance{Screen: "litter", Ready: true}
	case *chooser:
		q := Glance{Screen: "choose", Cur: t.cur, Ready: true}
		for _, o := range t.l {
			q.Picks = append(q.Picks, o.name)
		}
		return q
	case *exchange:
		return Glance{Screen: "exchange", Cur: t.cur, Ready: true}
	case *finale:
		return Glance{Screen: "finale", Ready: t.t > 70}
	case *parade:
		return Glance{Screen: "parade"}
	case *album: // every leaf a present waits on is a thing to pick
		q := Glance{Screen: "album", Cur: t.leaf, Ready: t.top}
		for _, f := range g.DB.Leaves {
			q.Picks = append(q.Picks, map[bool]string{true: f.ID}[g.S.Due(f) > 0])
		}
		return q
	case sport: // Help knows what to press
		return Glance{Screen: "contest"}
	}
	return Glance{Screen: "menu"}
}

// Disc tells how many frames the bamboo disc still flies, 0 when it does not.
func (g *Game) Disc() int {
	if d := g.walker().disc; d != nil && d.stage == 0 {
		return d.last - d.t
	}
	return 0
}

// Place takes a piece of furniture up to be set down.
func (g *Game) Place(i int) { g.Push(newPlacing(g, i)) }

// Farm puts another farm into the running game.
func (g *Game) Farm(s *sim.State) {
	g.S = s
	g.W = world.New(g.DB, s)
}

// Take is how a film sees the village: no boards, the camera at any point between two pixels.
type Take struct {
	X, Y, Z float64 // it looks there; screen pixels for one of the village
	Pose    int     // of the player: 3 = he raises the tool, 4 = he swings it
	Tool    string
	Net     string // the face he makes
	Out     bool   // he is not in the picture
	Clock   int    // the light of that minute, 0 = as late as it is
	Rockets int    // more fireworks than one after the other
}

func (t Take) cast(g *Game, m string) cast {
	c := cast{Map: m, Folk: g.W.Here(m), Clock: -1, Pose: t.Pose, Tool: t.Tool, Net: t.Net}
	if t.Clock > 0 {
		c.Clock = t.Clock
	}
	if me := &g.W.Me; me.Map == m && !t.Out {
		c.Me = me
	}
	return c
}

// Film paints the place where the player is, on the village's canvas.
func (g *Game) Film(t Take) {
	c := t.cast(g, g.W.Me.Map)
	c.X, c.Y, c.Eye = t.X, t.Y, &eye{x: t.X, y: t.Y, z: t.Z}
	g.village(c)
	now := g.T
	for i := range t.Rockets {
		g.T = now + 1711*(i+1) + i*13
		g.fireworks()
	}
	g.T = now
	g.UI.Clear(0)
}

// Panorama paints a whole map with everybody in it.
func (g *Game) Panorama(id string) *gfx.Image { return g.Wide(id, Take{Out: true}) }

// Wide is a whole map at once, stitched from views.
func (g *Game) Wide(id string, t Take) *gfx.Image {
	m := g.W.Maps[id]
	o := gfx.New(m.W*16, m.H*16)
	for y := 180; ; y += 360 {
		for x := 320; ; x += 640 {
			c := t.cast(g, id)
			c.X, c.Y, c.Zoom = float64(x), float64(y+12), g.Scale
			g.village(c)
			for j := range g.View.H {
				for i := range g.View.W {
					if u, v := i+int(g.cam[0]), j+int(g.cam[1]); u >= 0 && v >= 0 && u < o.W && v < o.H {
						o.Pix[v*o.W+u] = g.View.Pix[j*g.View.W+i]
					}
				}
			}
			if x+320 >= o.W {
				break
			}
		}
		if y+180 >= o.H {
			return o
		}
	}
}
