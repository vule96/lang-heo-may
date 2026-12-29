package world

import (
	"heomay/internal/data"
	"heomay/internal/sim"
	"slices"
	"strings"
)

// What the village has agreed on stands in front of its houses: lanterns, flowers, brooms, cats, the trees of a New Year.

// Cat is the name of a cat that sits at a door; its number tells whose.
const Cat = "meo_ngoi"

// customs puts out what the customs in force ask for, and what older ones have left behind.
func (w *World) customs() {
	s := w.S
	for _, c := range w.DB.CustomL {
		if s.Law(c.ID) != nil {
			for _, o := range c.Put {
				w.put(o, 0)
			}
		}
		if since := s.Count["co_le:"+c.ID]; since > 0 && since <= s.Year() {
			for _, o := range c.Stay {
				w.put(o, s.Year()-since)
			}
		}
	}
}

// put sets one thing down where it belongs. old = years since it came: a tree has pictures of its own for that, 0 to 3.
func (w *World) put(o data.Deco, old int) {
	if o.Date > 0 && o.Date != w.S.Date() {
		return
	}
	set := func(m *Map, i int, x, foot float64) bool {
		n := o.Pics[i%len(o.Pics)]
		if n == "meo" {
			n = Cat + string(rune('0'+i%10))
		}
		size := w.sizeOf(n)
		if size[2] == 0 {
			for ; old > 0 && w.DB.Pics["v/"+n+string(rune('0'+old))+".0"][2] == 0; old-- {
			}
			n += string(rune('0' + old))
			size = w.sizeOf(n)
		}
		half := min(size[2]/2, 5+size[2]/5)
		b := Box{int(x) - half, int(foot) - 6, 2 * half, 6}
		if o.Map != "" { // it has been told where to stand
			flat := o.Date > 0
			if flat {
				b = Box{}
			}
			m.Stalls = append(m.Stalls, Stall{Thing{n, int(x) - size[2]/2, int(foot) - size[3], flat}, b})
			return true
		}
		if !m.vacant(b) {
			return false
		}
		m.Stalls = append(m.Stalls, Stall{Thing{n, int(x) - size[2]/2, int(foot) - size[3], false}, b})
		return true
	}
	if o.Map != "" {
		set(w.Maps[o.Map], 0, o.X*16, o.Y*16)
		return
	}
	homes := map[string]bool{"nha_minh": true}
	for _, p := range w.DB.Folk {
		homes[p.Home] = homes[p.Home] || p.Kind == "" && !p.Guest
	}
	i := 0
	for _, id := range outside {
		m := w.Maps[id]
		for _, d := range slices.Clone(m.Doors) {
			if !homes[d.To] {
				continue
			}
			i++
			x, y := float64(d.X+d.W/2), float64(d.Y+d.H)
			for _, q := range [...][2]float64{{o.X, 0}, {-o.X, 0}, {o.X * 1.3, .1}, {-o.X * 1.3, .1}, {o.X * 1.7, .6}, {-o.X * 1.7, .6}, {o.X, 1.1}, {-o.X, 1.1}, {o.X * 2.2, .4}, {-o.X * 2.2, .4}, {o.X * 1.6, 1.8}, {-o.X * 1.6, 1.8}} {
				if set(m, i, x+q[0]*16, y+(o.Y+q[1])*16) {
					break
				}
			}
		}
	}
}

var outside = []string{"lang_giua", "xom_tren", "xom_nghe", "doi_che", "ben_thuyen", "bai_dau", "rung", "dao_dua", yard}

// sizeOf is the place of a picture of the village in the atlas, whatever the season.
func (w *World) sizeOf(n string) [4]int {
	if strings.HasPrefix(n, Cat) {
		return [4]int{0, 0, 20, 28}
	}
	if q := w.DB.Pics["v/"+n]; q[2] > 0 {
		return q
	}
	return w.DB.Pics["v/"+n+".0"]
}

// vacant tells whether something small can stand there: on free ground, off everybody's spot, away from doors, and with
// room for the feet of those who go round it.
func (m *Map) vacant(b Box) bool {
	x0, y0, x1, y1 := b[0], b[1], b[0]+b[2], b[1]+b[3]
	if x0 < 16 || y0 < 16 || x1 > m.W*16-16 || y1 > m.H*16-16 {
		return false
	}
	for x := x0; x <= x1; x += 3 {
		for y := y0; y <= y1; y += 3 {
			if m.Solid(x, y) || m.GroundAt(x, y) == 'w' || m.GroundAt(x, y) == 'n' {
				return false
			}
		}
	}
	mid := float64(x0+x1) / 2
	if !m.Free(mid, float64(y1+9)) { // whoever comes along the wall has to get past
		return false
	}
	for _, q := range m.Places {
		if q.X > float64(x0-11) && q.X < float64(x1+11) && q.Y > float64(y0-7) && q.Y < float64(y1+12) {
			return false
		}
	}
	for _, d := range m.Doors {
		if x1 > d.X-5 && x0 < d.X+d.W+5 && y1 > d.Y-8 && y0 < d.Y+d.H+34 {
			return false
		}
	}
	return true
}

// curfew sends everybody home at ten where the village has agreed to put its lamps out.
func curfew(s *sim.State, l []data.Stop) []data.Stop {
	const ten = 22 * 60
	if s.Law("tat_den") == nil || s.Feast() != nil || len(l) < 2 || l[len(l)-1].Min <= ten || !leaving(l[len(l)-1].Spot) {
		return l
	}
	last := l[len(l)-1]
	last.Min = ten
	o := slices.Clone(l[:len(l)-1])
	for len(o) > 1 && o[len(o)-1].Min >= ten {
		o = o[:len(o)-1]
	}
	return append(o, last)
}
