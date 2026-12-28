package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
	"strings"
)

// The young ones that the player's dog, cat or horse has with one of the village's.

// friend is the player's own animal that goes along with him and could play with one of the village's.
func (g *Game) friend(a *world.Animal) *world.Animal {
	if a.Of == nil {
		return nil
	}
	for _, q := range g.W.Herd {
		if q.B != nil && q.B.Out && q.K == a.K && q.Map == a.Map && math.Hypot(q.X-a.X, q.Y-a.Y) < 120 {
			return q
		}
	}
	return nil
}

// romp lets the two have their hour.
func (g *Game) romp(a, own *world.Animal) {
	n := g.S.Romp(a.Of, own.B)
	own.Rest(world.Standing, 90)
	own.Tell("tim")
	l := g.DB.Texts["*choi_"+a.K.ID]
	g.Note(strings.NewReplacer("{thu}", own.B.Name, "{me}", a.Of.Name).Replace(l[min(n, len(l))-1].Text), g.portrait(own.K, own.Coat, own.Young))
}

// nursery is a neighbour with young ones, of which the player may have one: he hears of them once a day.
func (g *Game) nursery(p *data.Person, end func()) bool {
	s := g.S
	for _, l := range s.Litters {
		key := "lua_hoi:" + l.Kind
		if l.Host != p.ID || !l.Here(s) || s.Own(l.Kind) > 1 || s.Count[key] == s.Day+1 {
			continue
		}
		s.Count[key] = s.Day + 1
		s.Greet(p)
		k, q, foal := g.DB.Kinds[l.Kind], p.Says("lua_"+l.Kind), l.Kind == "ngua"
		g.Ask(p, q.Mood, l.About(q.Text), []string{map[bool]string{true: "Đặt tên cho nó", false: "Xem từng đứa"}[foal], "Để bữa khác"}, func(i int) {
			switch {
			case i != 0:
				end()
			case foal:
				g.name(p, l, 0, "Nó còn run chân, nhưng mắt sáng lắm.", end)
			default:
				g.Push(&litter{k: k, l: l.Pups, head: "Chọn " + data.Lower(k.Young), none: end, then: func(i int) {
					g.name(p, l, i, "Nó ngửi tay bạn, hắt hơi một cái rồi chui vào lòng.", end)
				}})
			}
		})
		return true
	}
	return false
}

// name gives one of a litter its name and brings it home.
func (g *Game) name(p *data.Person, l *sim.Litter, i int, word string, end func()) {
	k, coat, dad := g.DB.Kinds[l.Kind], l.Pups[i].Coat, l.Dad()
	g.christen(k, coat, true, word, func(name string) {
		if a := g.W.Pup(k.ID, coat); a != nil {
			g.W.Taken(a)
		}
		b := g.S.Keep(l, i, name)
		g.W.Own(b).Tell("tim")
		g.Snd.Play("vang")
		say := name + " hả? Tên hay lắm. Thỉnh thoảng {ban} dắt nó về thăm mẹ nó nhé."
		if b.Away {
			say = "Chuồng nhà cháu có " + dad + " rồi… thì con này ông nuôi cho. Muốn cưỡi con nào… cháu sang dắt con đó về."
		}
		g.Say(p, "cuoi", say, end)
	})
}

// swap leads the horse that lodges with ông Nghé home; the other one stays there instead.
func (p *play) swap(g *Game, a *world.Animal) {
	old := g.S.Pet("ngua")
	ask := "Dắt " + a.B.Name + " về chuồng nhà?"
	if old != nil {
		ask = fmt.Sprintf("Dắt %s về nhà, gửi %s lại cho ông Nghé nuôi?", a.B.Name, old.Name)
	}
	g.Ask(nil, "", ask, []string{"Dắt về", "Thôi"}, func(i int) {
		if i != 0 {
			return
		}
		g.Fade(func() {
			g.S.Swap(a.B)
			if old != nil {
				g.W.Home(g.W.Of(old))
			}
			if a.Young { // too small to be ridden: it walks beside him, out of sight
				g.W.Home(a)
				g.Note(a.B.Name+" theo bạn về tới chuồng.", g.portrait(a.K, a.Coat, true))
				return
			}
			p.mount(g, a)
		})
	})
}
