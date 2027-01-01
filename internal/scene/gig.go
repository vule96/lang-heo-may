package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
	"math/rand/v2"
)

// gig is a job by the day that only one season has. All four are the same game: catch what is good, let the bad fall.
type gig struct {
	Season, From, To int // dates
	Boss             string
	Poster, Offer    string
	Late             string // to whoever comes after four
	Rule             string
	Good, Bad        []string // pictures of what falls
	Prize            string   // something on top for a good hand
	Word             string   // what is counted
	Crew             []string // who else is at work there
}

var gigs = []gig{
	{0, 8, 22, "ba_bup", "Đồi chè cần người hái búp, ngày 8 tới 22 mùa xuân. Gặp bà Búp ban ngày.",
		"Chè ra búp rồi mà lưng {toi} thì già. {Ban} đeo gùi hái giùm một buổi nhé?", "Nắng xiên rồi, hái nữa búp nó héo. Mai {ban} tới trước bốn giờ chiều nghe.", "Hứng búp non, tránh cành khô.", []string{"i/bup_che", "i/bup_che", "i/hoa_che"}, []string{"v/canh"}, "tra_kho", "búp", []string{"ba_bup", "suong", "ong_tu"}},
	{1, 8, 22, "chu_luoi", "Bến thuyền cần người kéo lưới, ngày 8 tới 22 mùa hạ. Gặp chú Lưới ban ngày.",
		"Cá vào lưới nặng quá, thiếu tay kéo! {Ban} phụ {toi} một buổi nghen?", "Trễ rồi, lưới kéo lên hết trơn! Mai tới trước bốn giờ chiều nghen.", "Đỡ lấy cá nhảy ra khỏi lưới, tránh rong với giấy vụn.", []string{"i/ca_nuc", "i/ca_nuc", "i/ca_thu", "i/tom"}, []string{"i/rong_reu", "i/giay_cu"}, "ca_thu", "con cá", []string{"chu_luoi", "long", "cua"}},
	{2, 8, 22, "bac_nho", "Vườn quả cần người hái nho, ngày 8 tới 22 mùa thu. Gặp bác Nho ban ngày.",
		"Nho chín rộ, để thêm hai hôm là chim ăn hết. {Ban} hái giùm {toi} một buổi, công xá đàng hoàng.", "Hôm nay nghỉ tay rồi. Mai {ban} tới trước bốn giờ chiều, còn cả giàn đang đợi.", "Hứng chùm nho, tránh đá với cành rụng.", []string{"i/nho"}, []string{"v/danho", "v/canh"}, "ruou_nho", "chùm nho", []string{"bac_nho", "co_sim", "co_que"}},
	{3, 5, 24, "ong_thuan", "Đình làng cần người xúc tuyết trên mái, ngày 5 tới 24 mùa đông. Gặp ông Thuận ban ngày.",
		"Tuyết đọng trên mái đình dày cả gang tay, sập mái mất. {Ban} hứng giùm xuống xe đẩy được không?", "Chiều tối trơn lắm, {toi} không dám để ai leo. Mai {ban} tới trước bốn giờ chiều nhé.", "Hứng từng tảng tuyết, tránh thanh băng nhọn.", []string{"tuyet"}, []string{"bang"}, "khoai_nuong", "tảng tuyết", []string{"ong_thuan", "nhep", "thien"}},
}

// season is the gig that is on now, nil for none.
func (g *Game) season() *gig {
	for i := range gigs {
		if j := &gigs[i]; j.Season == g.S.Season() && g.S.Date() >= j.From && g.S.Date() <= j.To {
			return j
		}
	}
	return nil
}

// hiring: the boss of the season asks first; ok = he has asked. chat goes on with the ordinary talk.
func (g *Game) hiring(p *data.Person, chat, end func()) bool {
	j, s := g.season(), g.S
	if j == nil || j.Boss != p.ID || s.Count["lam_thue"] == s.Day+1 || s.Clock() < 8*60 || s.Storm() || !s.Rel(p.ID).Met {
		return false
	}
	if s.Clock() > 16*60 {
		if s.Date() == j.To || s.Count["tre_thue"] == s.Day+1 { // no tomorrow to speak of, or said already
			return false
		}
		s.Count["tre_thue"] = s.Day + 1
		g.Say(p, "", j.Late, chat)
		return true
	}
	g.Ask(p, "", j.Offer, []string{"Làm luôn", "Nói chuyện khác"}, func(i int) {
		if i != 0 {
			chat()
			return
		}
		s.Greet(p)
		s.Count["lam_thue"] = s.Day + 1
		end()
		g.Fade(func() { g.Push(newCatch(j, p, g.S.Seed+uint64(g.S.Day))) })
	})
	return true
}

type falling struct {
	x, y, v, sway float64
	pic           string
	bad, gone     bool
	t             int
}

const (
	catchTime = 32 * 60 // frames
	brink     = 264.    // where the basket is, on the board
)

// catching is the game itself, on the board of the menus.
type catching struct {
	j     *gig
	boss  *data.Person
	r     *rand.Rand
	t     int // counts up from -120
	x     float64
	dir   world.Dir
	walk  float64
	l     []falling
	got   int
	lost  int
	dizzy int
	flash int
	over  int
}

func newCatch(j *gig, boss *data.Person, seed uint64) *catching {
	return &catching{j: j, boss: boss, r: rand.New(rand.NewPCG(seed, 3)), t: -150, x: 320}
}

// aim is where a sensible hand would go now: under the nearest good thing.
func (c *catching) aim() float64 {
	best, y := c.x, 0.
	for _, f := range c.l {
		if !f.bad && !f.gone && f.y > y && math.Abs(f.x-c.x) < (brink-f.y)/f.v*3.4+20 {
			best, y = f.x, f.y
		}
	}
	return best
}

func (c *catching) Covers() bool { return true }

func (c *catching) Update(g *Game) {
	if g.Busy() {
		return
	}
	c.t++
	if c.over > 0 {
		if c.over++; c.over > 30 && (g.hit(BOk|BBack) || g.In.Click) {
			c.pay(g)
		}
		return
	}
	if c.t >= catchTime && len(c.l) == 0 {
		c.over = 1
		g.Snd.Play("chuong")
		return
	}
	move := 0.
	switch {
	case c.dizzy > 0:
		c.dizzy--
	case g.down(BLeft):
		move = -3.4
	case g.down(BRight):
		move = 3.4
	case g.In.Held == 0 && g.In.MX > 0 && math.Abs(float64(g.In.MX)-c.x) > 4 && g.In.Moved || g.In.Drag:
		move = max(-3.4, min(3.4, float64(g.In.MX)-c.x))
	}
	c.x = max(60, min(580, c.x+move))
	if move != 0 {
		c.walk += 2
		c.dir = world.Left
		if move > 0 {
			c.dir = world.Right
		}
	}
	if c.flash > 0 {
		c.flash--
	}
	if c.t > 0 && c.t < catchTime {
		every := 46 - 18*c.t/catchTime
		if c.t%every == 0 {
			f := falling{x: 70 + c.r.Float64()*500, y: 64, v: 1.5 + 1.1*float64(c.t)/catchTime + c.r.Float64()*.5, sway: c.r.Float64() * 1.2}
			f.bad = c.r.IntN(100) < 24
			l := c.j.Good
			if f.bad {
				l = c.j.Bad
			}
			f.pic = l[c.r.IntN(len(l))]
			c.l = append(c.l, f)
		}
	}
	for i := 0; i < len(c.l); i++ {
		f := &c.l[i]
		f.t++
		f.y += f.v
		f.x += math.Sin(float64(f.t)/16) * f.sway
		if f.y >= brink-6 && f.y < brink+8 && math.Abs(f.x-c.x) < 21 && !f.gone {
			f.gone = true
			if f.bad {
				c.lost++
				c.dizzy = 34
				g.Snd.Play("sai")
			} else {
				c.got++
				c.flash = 8
				g.Snd.Play("hai")
			}
		}
		if f.gone || f.y > 330 {
			c.l = append(c.l[:i], c.l[i+1:]...)
			i--
		}
	}
}

// wage is what the boss pays: by the piece, less what was broken.
func (c *catching) wage() int { return 150 + max(0, c.got*24-c.lost*20) }

func (c *catching) pay(g *Game) {
	s := g.S
	n := c.wage()
	good := c.got >= 30 && c.lost < 4
	g.Fade(func() {
		g.Pop()
		s.Money += n
		s.Earned += n
		s.Spend(12)
		s.Tick(150)
		s.Warm(c.boss.ID, 40)
		s.Count["lam_thue_tong"]++
		g.W.Shift()
		g.Snd.Play("tien")
		g.Note(fmt.Sprintf("+%s xu tiền công", Xu(n)), g.A.S("i/xu"))
		if good {
			it := g.DB.Items[c.j.Prize]
			if s.Add(it.ID, 1, 1) == 0 {
				g.Note("+1 "+it.Name, g.A.Item(it))
			}
			g.Say(c.boss, "cuoi", g.pickText("*lam_gioi"), nil)
			return
		}
		g.Say(c.boss, "vui", g.pickText("*lam_xong"), nil)
	})
}

func (c *catching) Draw(g *Game) {
	p := &g.P
	g.Still(gfx.RGB(0x1c1424))
	c.scenery(g)
	for i, id := range c.j.Crew { // the others at work, a little farther off
		q := g.DB.People[id]
		s, fl := g.A.Folk(g.A.Row(q), [3]world.Dir{world.Right, world.Down, world.Left}[i], [4]int{1, 0, 2, 0}[(g.T/14+i)%4])
		x := [3]int{70, 318, 566}[i]
		p.Oval(x, 306, 15, 3, night, 60)
		p.DrawEx(g.A.Twice(s), x-30, 306-80, fl, 255)
	}
	for _, f := range c.l {
		x, y := int(f.x), int(f.y)
		switch f.pic {
		case "tuyet":
			p.Oval(x, y, 11, 9, gfx.RGB(0x9cb4dc), 255)
			p.Oval(x-1, y-1, 10, 8, white, 255)
		case "bang":
			for i := range 20 {
				w := 5 - i/4
				p.Fill(x-w, y-10+i, 2*w, 1, gfx.RGB(0x4b8fd0))
				p.Fill(x-w+1, y-10+i, max(0, 2*w-2), 1, gfx.RGB(0xc8ecff))
			}
		default:
			s := g.A.Twice(g.A.S(f.pic))
			p.Draw(s, x-s.W/2, y-s.H/2)
		}
	}
	// the player, twice his size, with a basket over his head
	step := 0
	if c.walk > 0 && c.dizzy == 0 {
		step = [4]int{1, 0, 2, 0}[int(c.walk/9)%4]
	}
	d := c.dir
	if c.t < 0 || c.over > 0 {
		d, step = world.Down, 0
	}
	s, fl := g.A.Me(d, max(step, 3*b2i(step == 0)), Hatted)
	b := g.A.Twice(s)
	x := int(c.x)
	if c.dizzy > 0 {
		x += g.T % 4 / 2 * 2
	}
	p.Oval(x, 336, 18, 4, night, 70)
	p.DrawEx(b, x-30, 336-80-2, fl, 255)
	y := int(brink) - 36
	rim, face := gfx.RGB(0x8a5a2c), gfx.RGB(0xe0a860)
	for i := range 20 {
		w := 24 - i/3
		p.Fill(x-w, y+30+i, 2*w, 1, rim)
		p.Fill(x-w+2, y+30+i, 2*w-4, 1, [2]gfx.Color{face, gfx.RGB(0xc88a44)}[i/3%2])
	}
	p.Fill(x-25, y+28, 50, 4, rim)
	p.Fill(x-24, y+29, 48, 2, gfx.RGB(0xf4cc98))
	if c.flash > 0 {
		p.Text(g.A.F, "+1", x, y+8-(8-c.flash), gfx.Style{Col: gfx.RGB(0xffe48a), Outline: dark, Al: gfx.Center})
	}
	if c.dizzy > 0 {
		for i := range 3 {
			a := float64(g.T)/6 + float64(i)*2.1
			p.Draw(g.A.S("u/sao"), x-8+int(22*math.Cos(a)), y+4+int(5*math.Sin(a)))
		}
	}
	p.Plate(10, 8, 190, 40, plateRim, fill, plateDk)
	p.Large(fmt.Sprint(c.got), 20, 14, ink, shd, gfx.Left)
	p.T(c.j.Word, 62, 20, sub)
	if c.lost > 0 {
		p.T(fmt.Sprintf("hỏng %d", c.lost), 130, 20, red)
	}
	left := max(0, catchTime-max(0, c.t))
	p.Fill(20, 36, 170, 6, edge)
	p.Fill(21, 37, 168*left/catchTime, 4, gfx.RGB(0x58c84c))
	switch {
	case c.over > 0:
		p.Board(190, 108, 260, 128)
		p.BigLeaf(320, 94, "Hết buổi")
		p.TC(fmt.Sprintf("Hứng được %d %s, hỏng %d.", c.got, c.j.Word, c.lost), 320, 140, ink)
		p.Large(Xu(c.wage())+" xu", 320, 162, green, shd, gfx.Center)
		w := p.Key(262, 206, g.keyName(BOk))
		p.T("Nhận tiền công", 268+w, 207, sub)
	case c.t < 0:
		p.Board(170, 116, 300, 90)
		p.TC(c.j.Rule, 320, 140, ink)
		p.TC("Trái, phải hoặc chuột để chạy.", 320, 158, sub)
		p.Large(fmt.Sprint((-c.t+49)/50), 320, 176, red, shd, gfx.Center)
	}
}

func b2i(b bool) int {
	if b {
		return 1
	}
	return 0
}

// scenery is the place of work: hill, sea, vineyard, or the roof of the village hall in the snow.
func (c *catching) scenery(g *Game) {
	p := &g.P
	sky := [4][2]uint32{{0x9adcf8, 0xe6f8f4}, {0x7cc8f4, 0xd8f4fc}, {0xf8c888, 0xffeecc}, {0xa8bcd8, 0xe4ecf8}}[c.j.Season]
	for y := range 45 {
		p.Fill(0, y*6, 640, 6, gfx.Mix(gfx.RGB(sky[0]), gfx.RGB(sky[1]), uint32(y*255/45)))
	}
	hill := func(base, amp int, k, off float64, col uint32) {
		for x := range 320 {
			h := base + int(float64(amp)*math.Sin(float64(x)*k+off)+float64(amp)/2*math.Sin(float64(x)*k*2.3+off))
			p.Fill(x*2, h, 2, 360-h, gfx.RGB(col))
		}
	}
	switch c.j.Season {
	case 0:
		hill(150, 16, .02, 0, 0x8fd860)
		for r := range 6 {
			y := 168 + r*20
			for x := -10 + r%2*18; x < 640; x += 36 {
				p.Oval(x+10, y+3, 21, 8, gfx.RGB(0x2f7a40), 255)
				p.Oval(x+10, y, 19, 7, gfx.RGB(0x4aa84c), 255)
				p.Oval(x+7, y-2, 9, 3, gfx.RGB(0x7ed060), 255)
			}
		}
		p.Fill(0, 300, 640, 60, gfx.RGB(0x9cd870))
	case 1:
		p.Fill(0, 170, 640, 130, gfx.RGB(0x4ba2e2))
		for i := range 60 {
			x, y := int(hash(i)*640), 176+int(hash(i+90)*110)
			p.Fill((x+g.T/3)%640, y, 12, 1, gfx.RGB(0xa8dcff))
		}
		for x := range 640 { // the net, hauled up over their heads
			top := 34 + int(12*math.Sin(float64(x)/90+float64(g.T)/50))
			p.Fill(x, top, 1, 3, gfx.RGB(0xa8683e))
			for y := 3; y < 34; y++ {
				if (x+y)%9 == 0 || (x-y+900)%9 == 0 {
					p.Set(x, top+y, gfx.RGB(0xf4ecd8))
				}
			}
			if x%40 < 7 {
				p.Fill(x, top-3, 1, 7, gfx.RGB(0xf0924e))
			}
		}
		p.Fill(0, 300, 640, 60, gfx.RGB(0xd9985e))
		for x := 0; x < 640; x += 40 {
			p.Fill(x, 300, 1, 60, gfx.RGB(0x9a5f38))
		}
		p.Fill(0, 300, 640, 2, gfx.RGB(0xf4cc98))
	case 2:
		hill(170, 14, .015, 1, 0xe8c85c)
		hill(210, 10, .03, 2, 0xc09a3c)
		for x := 0; x < 640; x += 80 { // the trellis
			p.Fill(x+4, 40, 5, 262, gfx.RGB(0x8a5a2c))
		}
		p.Fill(0, 48, 640, 5, gfx.RGB(0xa8683e))
		for i := range 90 {
			x, y := int(hash(i)*640), 36+int(hash(i+50)*26)
			p.Oval(x, y, 12, 8, gfx.RGB([3]uint32{0x4a9a44, 0x6cb84c, 0xc8a83c}[i%3]), 255)
		}
		p.Fill(0, 300, 640, 60, gfx.RGB(0xd8b06c))
	case 3:
		hill(190, 16, .018, 2, 0xd4e2f4)
		for y := range 34 { // the roof
			p.Fill(20-y/2, 26+y, 600+y, 1, gfx.RGB([2]uint32{0xc84c3c, 0xa83c34}[y/4%2]))
		}
		for x := range 80 {
			h := 8 + int(4*math.Sin(float64(x)/3))
			p.Fill(8+x*8, 18, 8, h+6, white)
			p.Fill(8+x*8, 18+h+5, 8, 2, gfx.RGB(0xb8cce8))
		}
		p.Fill(0, 300, 640, 60, white)
		p.Fill(0, 300, 640, 2, gfx.RGB(0xb8cce8))
	}
}
