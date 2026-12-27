package scene

import (
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"strings"
)

// Peek opens any screen by name, without playing up to it: for pictures and tests.
//
//	play  title  bag  ship  chest  calendar  folk  pause  keys  sleep  tv  shop:tap_hoa  talk:suong:cuoi:words  cut:mo_dau
func (g *Game) Peek(what string) {
	name, arg, _ := strings.Cut(what, ":")
	if name == "title" {
		g.Reset(newTitle(g))
		return
	}
	g.Reset(newPlay())
	switch name {
	case "bag":
		g.Push(newBag(g, bagOnly))
	case "ship":
		g.Push(newBag(g, bagShip))
	case "chest":
		g.Push(newBag(g, bagChest))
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
	case "cut":
		g.Cut(arg, nil)
	}
}

// Glance says which screen is on top and what can be chosen there: the eyes of the bot.
type Glance struct {
	Screen string
	Picks  []string
	Cur    int
	Ready  bool // the words have all appeared
}

func (g *Game) Look() Glance {
	switch t := g.Top().(type) {
	case *title:
		return Glance{Screen: "title"}
	case *play:
		return Glance{Screen: "play", Cur: t.slot, Ready: t.act == 0 && !g.Busy()}
	case *talk:
		q := Glance{Screen: "talk", Cur: t.cur, Ready: int(t.shown) >= t.full()}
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
	case *bag:
		return Glance{Screen: "bag", Cur: t.cur, Ready: true}
	case *bed:
		return Glance{Screen: "sleep"}
	case *cut:
		return Glance{Screen: "cut"}
	}
	return Glance{Screen: "menu"}
}

// Farm puts another farm into the running game.
func (g *Game) Farm(s *sim.State) {
	g.S = s
	g.W = world.New(g.DB, s)
}

// Panorama paints a whole map with everybody in it, stitched from views.
func (g *Game) Panorama(id string) *gfx.Image {
	m := g.W.Maps[id]
	o := gfx.New(m.W*16, m.H*16)
	for y := 180; ; y += 360 {
		for x := 320; ; x += 640 {
			g.village(cast{Map: id, X: float64(x), Y: float64(y + 12), Folk: g.W.Here(id), Clock: -1, Zoom: g.Scale})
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
