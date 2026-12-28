package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math"
)

// flight is the contest with the disc on the winter beach: three throws, the longest one that the dog catches counts.
type flight struct {
	arcade
	b     *sim.Beast
	round int
	power int // frames the arm has been drawn back
	aim   int // 0..100
	wind  int // metres it gives or takes
	fly   int // frames since the throw, 0 = still in the hand
	last  int // frames of the whole flight
	far   float64
	leap  int
	took  bool
	best  int
	wait  int
	note  string
	goal  int     // metres to the flag, 0 = as far as he can
	sum   bool    // all three throws count
	gale  float64 // how strong the wind is
}

const metre = 13. // pixels

func newFlight(g *Game, f *data.Feast, b *sim.Beast, done func(int)) *flight {
	q := &flight{arcade: newArcade(g, f.Rule, "E, Cách hoặc chuột trái.", done), b: b, goal: int(f.Knob("moc", 0)), sum: f.Knobs["cach"] == "tong", gale: f.Knob("gio", 1)}
	q.wind = q.gust()
	return q
}

func (q *flight) gust() int { return int(float64(q.r.IntN(13)-4) * q.gale) }

// span is how many frames around the right one still do: a dog that knows the game helps.
func (q *flight) span() int { return 7 + q.b.Tricks["dia"]/16 + q.b.Hearts()/3 }

func (q *flight) Update(g *Game) {
	if !q.tick(g) {
		return
	}
	switch {
	case q.wait > 0:
		if q.wait--; q.wait == 0 {
			if q.round++; q.round == 3 {
				word := fmt.Sprintf("Lần xa nhất %s đớp được: %d mét.", q.b.Name, q.best)
				switch {
				case q.best == 0:
					word = q.b.Name + " nhặt đĩa dưới cát cả ba lần, mà vẫn vẫy đuôi."
				case q.goal > 0:
					word = fmt.Sprintf("Lần gần cờ nhất được %d điểm.", q.best)
				case q.sum:
					word = fmt.Sprintf("Cộng cả ba lần: %d mét.", q.best)
				}
				q.finish(g, 0, word)
				return
			}
			q.fly, q.power, q.leap, q.took, q.wind = 0, 0, 0, false, q.gust()
		}
	case q.fly == 0:
		if g.down(BOk) {
			q.power++
			k := q.power % 120
			q.aim = k * 100 / 60
			if k > 60 {
				q.aim = (120 - k) * 100 / 60
			}
		} else if q.power > 0 {
			q.far = 26 + .5*float64(q.aim) + float64(q.wind) + float64(q.b.Tricks["dia"])/20
			q.fly, q.last = 1, 96+int(q.far*1.4)
			g.Snd.Play("vung")
			g.Snd.Play("gau")
		}
	default:
		q.fly++
		if q.leap > 0 {
			q.leap++
		} else if g.hit(BOk) && q.fly > 40 {
			q.leap = 1
			g.Snd.Play("nem")
		}
		if d := q.fly - (q.last - 14); q.leap == 12 && abs(d) <= q.span() { // at the top of the leap, with the disc before its nose
			q.took = true
			q.wait, q.note = 100, fmt.Sprintf("%s đớp gọn! %d mét.", q.b.Name, int(q.far))
			switch {
			case q.goal > 0:
				n := max(5, 100-5*abs(int(q.far)-q.goal))
				q.best = max(q.best, n)
				q.note += fmt.Sprintf(" Cách cờ %d mét.", abs(int(q.far)-q.goal))
			case q.sum:
				q.best += int(q.far)
			default:
				q.best = max(q.best, int(q.far))
			}
			q.b.Warm(4)
			g.Snd.Play("thich")
			g.Snd.Play("vo_tay")
			return
		}
		if q.fly >= q.last {
			q.wait, q.note = 80, "Đĩa rơi xuống cát."
			g.Snd.Play("dat")
		}
	}
}

func (q *flight) help(g *Game) Btn {
	switch {
	case q.over > 0:
		return q.leave(g)
	case q.t < 0 || q.wait > 0:
		return 0
	case q.fly == 0:
		if q.goal > 0 { // let go when the arm points at the flag
			if q.power == 0 || 26+.5*float64(q.aim)+float64(q.wind)+float64(q.b.Tricks["dia"])/20 < float64(q.goal) && q.power < 60 {
				return BOk
			}
		} else if q.power < 52+int(8*hash(q.round+g.S.Day)) {
			return BOk
		}
	case q.leap == 0 && q.fly >= q.last-26+int(9*hash(q.round*7+g.S.Day)):
		return BOk
	}
	return 0
}

// where the disc is: metres from the thrower and pixels over the sand.
func (q *flight) disc() (x, z float64) {
	k := min(1, float64(q.fly)/float64(q.last))
	return q.far * (1 - (1-k)*(1-k)*.25 - (1-k)*.75), 58*(1-k) + 92*math.Sin(k*math.Pi)
}

func (q *flight) Draw(g *Game) {
	p := &g.P
	x, z := 0., 58.
	if q.fly > 0 {
		x, z = q.disc()
	}
	cam := max(0, x*metre-300)
	g.Still(gfx.RGB(0xb8d4ec))
	for y := range 22 {
		p.Fill(0, y*6, 640, 6, gfx.Mix(gfx.RGB(0xa8bcd8), gfx.RGB(0xe4ecf8), uint32(y*11)))
	}
	p.Fill(0, 128, 640, 54, gfx.RGB(0x5c94bc)) // the sea in winter
	for i := range 40 {
		a := int(hash(i)*700) - int(cam/4)%700
		if a < -30 {
			a += 700
		}
		p.Fill(a, 134+int(hash(i+60)*42), 18, 1, gfx.RGB(0xb8d8ec))
	}
	p.Fill(0, 180, 640, 180, gfx.RGB(0xf0e6cc))
	p.Fill(0, 180, 640, 3, white)
	for i := range 130 {
		a := math.Mod(hash(i)*900-cam, 900)
		if a < -20 {
			a += 900
		}
		p.Fill(int(a), 188+int(hash(i+200)*168), 4, 1, gfx.RGB([2]uint32{0xd8c8a0, 0xffffff}[i%2]))
	}
	for i := range 26 { // the villagers along the water
		a := i*62 - int(cam*.8)
		if a < -40 || a > 660 {
			continue
		}
		id := g.DB.Folk[(i*9+2)%70]
		s, _ := g.A.Folk(g.A.Row(id), 0, 0)
		p.Draw(s, a, 156-int(3*math.Abs(math.Sin(float64(g.T+i*11)/12))))
	}
	for m := 10; m <= 100; m += 10 { // the measure in the sand
		a := 80 + int(float64(m)*metre-cam)
		if a < -30 || a > 670 {
			continue
		}
		p.Fill(a, 232, 2, 84, gfx.RGB(0xd8b878))
		p.Text(g.A.F, fmt.Sprint(m), a+1, 320, gfx.Style{Col: sub, Al: gfx.Center})
	}
	me := 80 - int(cam)
	pose := 0
	if q.fly == 0 && q.power > 0 {
		pose = 3
	} else if q.fly > 0 && q.fly < 24 {
		pose = 4
	}
	if me > -60 {
		p.hero(g, me, 296, world.Right, pose)
	}
	// the dog runs under the disc
	dx := 0.
	if q.fly > 0 {
		dx = max(0, min(x-.4, float64(q.fly-12)*q.far/float64(q.last-26)))
	}
	up := 0.
	if q.leap > 0 && q.leap < 30 {
		up = 46 * math.Sin(min(1, float64(q.leap)/24)*math.Pi)
	}
	f := 0
	if q.fly > 12 && q.wait == 0 && q.leap == 0 {
		f = [4]int{1, 0, 2, 0}[q.fly/4%4]
	} else if q.leap > 0 && q.leap < 24 {
		f = 1
	}
	s := g.A.Twice(g.A.S(fmt.Sprintf("a/cho.%s.trai%d", q.b.Coat, f)))
	X := 80 + int(max(52, dx*metre)-cam) // it waits a step before its master
	p.Oval(X, 298, 22, 4, night, 60)
	p.DrawEx(s, X-s.W/2, 300-s.H-int(up), true, 255)
	d := g.A.Twice(g.A.S("p/dia_bay"))
	switch {
	case q.took:
		p.Draw(d, X+18, 300-s.H-int(up)+10)
	case q.fly > 0:
		Y := 296 - int(z*min(1, max(0, float64(q.last-q.fly)/12)))
		D := 80 + int(x*metre-cam)
		p.Oval(D, 298, 12, 3, night, 60)
		p.Draw(d, D-d.W/2, Y-d.H/2+g.T%4/2)
		if k := q.fly - (q.last - 26); k > -4 && k < 8 && q.leap == 0 {
			p.Key(X-6, 300-s.H-34, g.keyName(BOk))
		}
	default:
		p.Draw(d, me+14, 226)
	}
	if q.fly == 0 && q.t > 0 && q.over == 0 { // the arm
		p.Fill(30, 334, 204, 14, dark)
		p.Fill(32, 336, 200, 10, gfx.RGB(0x5a4a68))
		p.Fill(32, 336, 2*q.aim, 10, gfx.Mix(gfx.RGB(0x58c84c), gfx.RGB(0xee4e40), uint32(q.aim*255/100)))
	}
	if q.t > 0 {
		p.Plate(14, 10, 196, 30, plateRim, fill, plateDk)
		p.T(fmt.Sprintf("Lần %d trên 3", min(3, q.round+1)), 26, 20, ink)
		w := "Gió lặng"
		if q.wind > 0 {
			w = fmt.Sprintf("Gió xuôi %d m", q.wind)
		} else if q.wind < 0 {
			w = fmt.Sprintf("Gió ngược %d m", -q.wind)
		}
		p.TR(w, 200, 20, sub)
		p.Plate(480, 10, 146, 30, plateRim, fill, plateDk)
		p.T("Xa nhất", 492, 20, sub)
		p.TR(fmt.Sprintf("%d m", q.best), 616, 20, red)
	}
	if q.wait > 0 {
		p.BigLeaf(320, 60, q.note)
	}
	q.frame(g)
}

func init() {
	contests["dia"] = func(g *Game, f *data.Feast, done func(int)) {
		b := g.S.Best("cho", "dia")
		if b == nil {
			b = g.S.Pet("cho")
		}
		if b == nil || !g.S.Grown(b) || b.Sick > 0 {
			g.Tell(map[bool]string{true: "Nhà mình chưa nuôi chó. Đứng xem các bạn chó nhà người ta bay vậy.", false: "Chó nhà mình còn nhỏ hoặc đang mệt, để nó ở nhà cho khỏe."}[b == nil], func() { done(0) })
			return
		}
		g.Fade(func() {
			var q *flight
			q = newFlight(g, f, b, func(int) {
				who, unit, most, base := []string{"de_nho", "canh", "truc"}, " m", 90, []int{58, 47, 36}
				switch {
				case q.goal > 0:
					unit, most, base = " điểm", 100, []int{82, 66, 45}
				case q.sum:
					most, base = 240, []int{146, 118, 90}
				}
				g.judge("Ném đĩa", unit, most, g.marks(q.best, g.portrait(g.S.Of(b), b.Coat, false), who, g.S.Rivals(f, base...)), func(rank int) {
					if rank == 1 {
						b.Medal = true
					}
					done(rank)
				})
			})
			g.Push(q)
		})
	}
}
