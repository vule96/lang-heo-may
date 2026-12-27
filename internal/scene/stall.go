package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"heomay/internal/world"
	"math/rand/v2"
	"slices"
	"strings"
)

// stall is a Saturday morning behind one's own stand: people come one by one, ask for something and haggle.
type stall struct {
	r     *rand.Rand
	who   []*data.Person
	buyer *world.Actor
	stage int // 0 the next one comes, 1 talks, 2 leaves
	sold  int
	sum   int
	shown []sim.Stack // what lies on the counter
}

const callers = 8 // on one market day

// goods are the things in the bag that can be sold over a counter.
func (g *Game) wares() (o []sim.Stack) {
	for _, st := range g.S.Bag {
		if i := g.itemOf(st); st.N > 0 && !i.Gear() && i.Kind != "ky_vat" && i.Kind != "hat" && i.Kind != "vat_lieu" && i.Kind != "dat" && g.S.Price(st.ID, st.Q) >= 20 {
			o = append(o, st)
		}
	}
	return o
}

func newStall(g *Game) *stall {
	q := &stall{r: rand.New(rand.NewPCG(g.S.Seed+5, uint64(g.S.Day)))}
	for _, p := range g.DB.Folk {
		if p.Kind == "" && !p.Guest && p.Age > 7 && g.S.Lives(p) && !g.S.Mine(p.ID) && g.W.ByID[p.ID].Hand == nil {
			q.who = append(q.who, p)
		}
	}
	q.r.Shuffle(len(q.who), func(i, j int) { q.who[i], q.who[j] = q.who[j], q.who[i] })
	q.who = q.who[:callers]
	q.shown = g.wares()
	return q
}

// open starts the morning at the stand.
func (g *Game) market() {
	s := g.S
	switch m := s.Clock(); {
	case s.Count["cho_ngay"] == s.Day+1:
		g.Tell("Hàng dọn rồi. Thứ Bảy tuần sau lại có chợ.", nil)
	case m < world.MarketFrom || m >= world.MarketTo-30:
		g.Tell("Chợ họp từ bảy giờ sáng tới trưa.", nil)
	case len(g.wares()) == 0:
		g.Tell("Sạp trống cho ai cần thì dùng. Mà trong túi chẳng có gì bày ra được.", nil)
	default:
		g.Ask(nil, "", "Sạp trống, ai có hàng thì bày. Bán ở đây được giá hơn bỏ thùng, mà phải đứng tới trưa. Bày hàng trong túi ra?", []string{"Bày ra bán", "Thôi"}, func(i int) {
			if i == 0 {
				s.Count["cho_ngay"] = s.Day + 1
				g.Fade(func() {
					q := g.W.Maps["lang_giua"].Places["sap_minh"]
					g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = q.X, q.Y, world.Down
					g.Push(newStall(g))
				})
			}
		})
	}
}

func (q *stall) Covers() bool { return true }

func (q *stall) Update(g *Game) {
	if g.Busy() {
		return
	}
	post := g.W.Maps["lang_giua"].Places["khach_cho"]
	if b := q.buyer; b != nil && q.stage != 1 {
		to := post.X
		if q.stage == 2 {
			to = post.X - 120
		}
		if d := to - b.X; d > 1.5 || d < -1.5 {
			b.Go, b.Dir = true, world.Left
			if d > 0 {
				b.Dir = world.Right
			}
			b.X += max(-1.5, min(1.5, d))
			b.Walk += 1.5
			if g.hit(BOk) || g.In.Click { // no need to watch everybody walk
				b.X = to
			}
			return
		}
		b.Go = false
		if q.stage == 2 {
			q.buyer = nil
			return
		}
		b.Dir, q.stage = world.Up, 1
		q.serve(g, b.P)
		return
	}
	if q.stage == 1 {
		return
	}
	left := g.wares()
	if g.hit(BBack) || len(q.who) == 0 || len(left) == 0 || g.S.Clock() >= world.MarketTo-10 {
		q.close(g)
		return
	}
	p := q.who[0]
	q.who = q.who[1:]
	q.buyer, q.stage = &world.Actor{P: p, Body: world.Body{Map: "lang_giua", X: post.X + 130, Y: post.Y, Dir: world.Left}}, 0
}

// serve is the talk with one buyer. Everybody has a price he will still pay: the friendlier, the higher.
func (q *stall) serve(g *Game, p *data.Person) {
	s := g.S
	l := g.wares()
	st := l[q.r.IntN(len(l))]
	for _, w := range l { // his favourite things first
		if slices.Contains(p.Likes, w.ID) {
			st = w
		}
	}
	it, one := g.itemOf(st), s.Price(st.ID, st.Q)
	n := max(1, min(st.N, 1+q.r.IntN(4), 2400/one+1))
	base := one * n
	most := base * (135 + q.r.IntN(75) + s.Rel(p.ID).Hearts()*4) / 100
	if slices.Contains(p.Likes, st.ID) {
		most = most * 5 / 4
	}
	round := func(v int) int { return max(5, (v+2)/5*5) }
	what := data.Lower(it.Name)
	if n > 1 {
		what = fmt.Sprintf("%d %s", n, what)
	}
	leave := func() { q.stage = 2; s.Tick(26) }
	sell := func(xu int, word string) {
		s.TakeOf(st.ID, st.Q, n)
		s.Money += xu
		s.Earned += xu
		s.Count["ship:"+st.ID] += n
		q.sold, q.sum = q.sold+n, q.sum+xu
		g.Snd.Play("tien")
		g.Note(fmt.Sprintf("+%s xu", Xu(xu)), g.A.S("i/xu"))
		q.buyer.Bubble, q.buyer.BubT = "tim", 90
		s.Rel(p.ID).Met = true
		s.Warm(p.ID, 8)
		g.Say(p, "cuoi", word, leave)
	}
	asks := [4]int{round(base * 11 / 10), round(base * 14 / 10), round(base * 175 / 100), round(base * 23 / 10)}
	var picks []string
	for i, v := range asks {
		picks = append(picks, fmt.Sprintf("%s xu (%s)", Xu(v), [4]string{"bán rẻ lấy khách", "giá phải chăng", "giá cao", "nói thách"}[i]))
	}
	g.Ask(p, "", strings.ReplaceAll(g.pickText("*cho_hoi"), "{mon}", what), append(picks, "Món này không bán"), func(i int) {
		if i >= len(asks) {
			g.Say(p, "", "Tiếc quá. Thôi để bữa khác vậy.", leave)
			return
		}
		switch xu, bid := asks[i], round(most); {
		case xu <= most:
			sell(xu, g.pickText([4]string{"*cho_re", "*cho_mua", "*cho_mua", "*cho_mua"}[i]))
		case xu*10 <= most*15: // too dear, but worth a try
			g.Ask(p, "ngac", strings.ReplaceAll(g.pickText("*cho_mac_ca"), "{gia}", Xu(bid)), []string{"Bán: " + Xu(bid) + " xu", "Giữ giá " + Xu(xu) + " xu"}, func(k int) {
				switch {
				case k == 0:
					sell(bid, g.pickText("*cho_mua"))
				case q.r.IntN(100) < 30+s.Rel(p.ID).Hearts()*4:
					sell(xu, "Thôi được rồi, chịu {ban} luôn! Lần này thôi đó nha.")
				default:
					g.Say(p, "buon", g.pickText("*cho_di"), leave)
				}
			})
		default:
			g.Say(p, "ngac", g.pickText("*cho_di"), leave)
		}
	})
}

func (q *stall) close(g *Game) {
	g.Fade(func() {
		g.Pop()
		s := g.S
		s.Min = max(s.Min, float64(min(world.MarketTo, s.Clock()+20)))
		if q.sold > 0 {
			s.Count["ban_cho"]++
		}
		g.W.Shift()
		g.Tell(fmt.Sprintf("Dọn hàng. Sáng nay bán được %d món, cầm về %s xu.", q.sold, Xu(q.sum)), nil)
	})
}

func (q *stall) Draw(g *Game) {
	me := g.W.Me
	me.Go, me.Dir = false, world.Down
	c := cast{Map: "lang_giua", X: me.X, Y: me.Y + 24, Folk: g.W.Here("lang_giua"), Me: &me, Clock: -1}
	if q.buyer != nil {
		c.Folk = append(slices.DeleteFunc(slices.Clone(c.Folk), func(a *world.Actor) bool { return a.P == q.buyer.P }), q.buyer)
		if q.buyer.BubT > 0 {
			q.buyer.BubT--
		}
	}
	g.village(c)
	x, y := int(me.X-g.cam[0]), int(me.Y-g.cam[1])
	for i, st := range q.shown[:min(4, len(q.shown))] { // on the counter
		if g.S.Has(st.ID) > 0 {
			ic := g.A.Item(g.itemOf(st))
			g.View.Draw(ic, x-28+i*13, y-22)
		}
	}
	p := &g.P
	p.Plate(6, 6, 196, 40, plateRim, fill, plateDk)
	t, part := ClockText(g.S.Clock())
	n := p.Large(t, 16, 12, ink, shd, gfx.Left)
	p.T(part, 20+n, 18, sub)
	p.T(fmt.Sprintf("Bán %d món, được %s xu", q.sold, Xu(q.sum)), 16, 33, ink)
	if g.Top() == Scene(q) {
		w := p.Key(520, 338, g.keyName(BBack))
		p.Text(g.A.F, "Dọn hàng", 524+w, 339, gfx.Style{Col: white, Outline: dark})
	}
}
