package scene

import (
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"
)

// CHO=1 lists every place of a scene where somebody would stand in a wall, in water or in a piece of furniture.
func TestPlacesOfScenes(t *testing.T) {
	if os.Getenv("CHO") == "" {
		t.Skip()
	}
	g := load(t)
	var names []string
	for n := range g.DB.Cuts {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, name := range names {
		m, fork := "", ""
		at := map[string][2]float64{}
		for i, l := range g.loadCut(name, map[string]string{"em": "man", "re": "phi", "ket": "them_nam"}) {
			a := strings.Fields(l)
			switch a[0] {
			case "an":
				if a[1] == "het" {
					at = map[string][2]float64{}
				}
				delete(at, a[1])
			case "chon":
				fork = m
			case "=1", "=2", "=3", "=4":
				m, at = fork, map[string][2]float64{}
			case "canh":
				m, at = a[1], map[string][2]float64{}
			case "ta", "dat", "di", "di&":
				k := 1
				if a[0] != "ta" {
					k = 2
				}
				if a[1] == "an" || m == "hoi" || m == "" {
					continue
				}
				ms := []string{m}
				if m == "nha" {
					ms = []string{"nha_minh", "nha_minh2", "nha_minh3", "nha_minh4"}
				}
				free := func(x, y float64) bool {
					for _, id := range ms {
						w := g.W.Maps[id]
						if q, n := g.place(id, a[k:]); n == 0 || w == nil {
							return false
						} else if !w.Free(q.X+x, q.Y+y) || !g.DB.Maps[id].Reached(int(q.X+x)/16, int(q.Y+y)/16) {
							return false
						}
					}
					return true
				}
				q, n := g.place(ms[len(ms)-1], a[k:])
				who := map[bool]string{true: "ta", false: a[1]}[a[0] == "ta"]
				at[who] = [2]float64{q.X, q.Y}
				for o, p := range at {
					if o != who && math.Abs(p[0]-q.X) < 14 && math.Abs(p[1]-q.Y) < 10 {
						fmt.Printf("CLOSE %s:%d %s: %s (%.1f, %.1f away)\n", name, i, l, o, (p[0]-q.X)/16, (p[1]-q.Y)/16)
					}
				}
				if n == 0 {
					fmt.Printf("NO %s:%d %s\n", name, i, l)
					continue
				}
				if free(0, 0) {
					if strings.HasPrefix(name, "bao_") || n == 0 {
						continue
					}
					id := ms[len(ms)-1]
					if h := g.hidden(id, q.X, q.Y); h > .45 {
						best, bx, by := 1e9, 0., 0.
						for y := -48.; y <= 48; y += 3.2 {
							for x := -48.; x <= 48; x += 3.2 {
								if d := math.Hypot(x, y*1.2); d < best && free(x, y) && g.hidden(id, q.X+x, q.Y+y) < .12 {
									best, bx, by = d, x, y
								}
							}
						}
						fmt.Printf("HID %s|%d|%s|%s|%.1f|%.1f| %d%%\n", name, i, m, l, bx/16, by/16, int(h*100))
					}
					continue
				}
				if s, _ := g.place(ms[0], []string{strings.Split(a[k], "+")[0]}); n == 1 && !g.W.Maps[ms[0]].Free(s.X, s.Y) && math.Hypot(s.X-q.X, s.Y-q.Y) < 14 {
					fmt.Printf("SEAT %s:%d %s\n", name, i, l)
					continue
				}
				best, bx, by := 1e9, 0., 0.
				for y := -48.; y <= 48; y += 1.6 {
					for x := -48.; x <= 48; x += 1.6 {
						if d := math.Hypot(x, y*1.2); d < best && free(x, y) {
							best, bx, by = d, x, y
						}
					}
				}
				fmt.Printf("%s|%d|%s|%s|%.1f|%.1f\n", name, i, m, l, bx/16, by/16)
			}
		}
	}
}

// hidden tells how much of somebody who stands there is covered by a tree, a house or a piece of furniture.
func (g *Game) hidden(id string, x, y float64) float64 {
	m, n := g.W.Maps[id], 0
	var seen [32][11]bool
	for _, t := range m.Things {
		if t.Flat || t.Y > int(y) || t.X > int(x)+5 || t.X < int(x)-260 {
			continue
		}
		s := g.A.S("p/" + t.Name)
		if m.Outdoor {
			s = g.A.In(t.Name, 0)
		}
		if !s.Ok() || t.Y+s.H <= int(y) {
			continue
		}
		for i := range seen {
			for j := range seen[i] {
				px, py := int(x)+j-5-t.X, int(y)+i-33-t.Y
				if !seen[i][j] && px >= 0 && py >= 0 && px < s.W && py < s.H && s.Img.Pix[(s.Y+py)*s.Img.W+s.X+px]>>24 > 0 {
					seen[i][j] = true
					n++
				}
			}
		}
	}
	return float64(n) / (32 * 11)
}
