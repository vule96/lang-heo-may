package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"math"
	"strings"
)

// pond is the farm's own fish pond: what swims in it, what in the bag could, and the feeding.
type pond struct {
	cur  int
	hits hits
}

// mine lists the slots of the bag with fish in them.
func (q *pond) mine(g *Game) []int {
	var l []int
	for i, st := range g.S.Bag {
		if st.N > 0 && g.DB.Fish[st.ID] != nil {
			l = append(l, i)
		}
	}
	return l
}

func (q *pond) Update(g *Game) {
	l, in := q.mine(g), &g.In
	press := g.hit(BOk) && !in.Click
	if in.Moved {
		id := q.hits.at(in.MX, in.MY)
		if id >= 0 && id < 100 {
			q.cur = id
		}
		if in.Click {
			if press = id >= 0 && id < 100; id == 100 {
				q.feed(g)
				return
			}
		}
	}
	old := q.cur
	switch {
	case g.hit(BBack):
		g.Snd.Play("dong")
		g.Pop()
		return
	case g.hit(BAlt):
		q.feed(g)
		return
	case press && q.cur < len(l):
		i := g.itemOf(g.S.Bag[l[q.cur]])
		if why := g.S.Release(l[q.cur]); why != "" {
			g.Snd.Play("sai")
			g.Note(why, g.A.Item(i))
			return
		}
		g.Snd.Play("tom")
		g.Note("Thả "+data.Lower(i.Name)+" xuống ao.", g.A.Item(i))
	case g.rep(BLeft):
		q.cur--
	case g.rep(BRight):
		q.cur++
	case g.rep(BUp):
		q.cur -= pondCols
	case g.rep(BDown):
		q.cur += pondCols
	}
	q.cur = max(0, min(q.cur, len(q.mine(g))-1))
	if old != q.cur {
		g.Snd.Play("chon")
	}
}

const pondCols = 6

// pool shows the fish going round in the water, as many as there is room for.
func (q *pond) pool(g *Game, x, y, w, h int) {
	p := &g.P
	p.Fill(x, y, w, h, gfx.RGB(0x34588c))
	p.Fill(x+1, y+1, w-2, h-2, gfx.RGB(0x4ba2e2))
	for i := 0; i < 26; i++ {
		a, b := int(hash(i*3)*float64(w-24)), int(hash(i*7)*float64(h-12))
		p.Fill(x+6+a+int(3*math.Sin(float64(g.T)/40+float64(i))), y+6+b, 8, 1, gfx.RGB(0x8fd0f8))
	}
	k := 0
	for _, f := range g.DB.FishL {
		s := g.A.Item(g.DB.Items[f.ID])
		for j := 0; j < g.S.Pond[f.ID] && k < 60; j, k = j+1, k+1 {
			v := .35 + hash(k*11)*.5
			span := float64(w - 40)
			t := math.Mod(float64(g.T)*v+hash(k)*span*2, span*2)
			back := t > span
			if back {
				t = span*2 - t
			}
			fy := y + 10 + int(hash(k*5)*float64(h-34)) + int(3*math.Sin(float64(g.T)/30+float64(k)))
			p.Oval(x+20+int(t), fy+17, 6, 2, gfx.RGB(0x2c5c94), 90)
			p.DrawEx(s, x+12+int(t), fy, !back, 255)
		}
	}
	for i := 0; i < 4; i++ { // lily pads at the edge
		p.Draw(g.A.S("i/la_sen"), x+4+i%2*(w-24), y+4+i/2*(h-24))
	}
}

func (q *pond) feed(g *Game) {
	for k, st := range g.S.Bag {
		if st.ID != "cam_ca" || st.N == 0 {
			continue
		}
		if !g.S.Feed(k) {
			break
		}
		g.Snd.Play("gieo")
		g.Note(fmt.Sprintf("Rải cám, đủ cho cá ăn %d ngày.", g.S.PondFed), g.A.S("i/cam_ca"))
		return
	}
	g.Snd.Play("sai")
	switch {
	case g.S.InPond() == 0:
		g.Note("Ao chưa có con nào.", gfx.Sprite{})
	case g.S.Has("cam_ca") == 0:
		g.Note("Hết cám cá rồi. Ông Chài có bán.", gfx.Sprite{})
	default:
		g.Note("Cám còn nhiều, rải nữa đục nước.", gfx.Sprite{})
	}
}

func (q *pond) Draw(g *Game) {
	p, s := &g.P, g.S
	q.hits = q.hits[:0]
	p.Shade(0, 0, 640, 360, night, 120)
	p.Board(30, 44, 330, 300)
	p.BigLeaf(195, 30, "Ao cá nhà mình")
	p.T(fmt.Sprintf("%d/%d con", s.InPond(), s.PondSize()), 48, 68, ink)
	food := "đói, chưa có cám"
	if s.PondFed > 0 {
		food = fmt.Sprintf("còn cám %d ngày", s.PondFed)
	}
	p.TR(food, 344, 68, map[bool]gfx.Color{true: green, false: red}[s.PondFed > 0])
	q.pool(g, 46, 84, 298, 186)
	var words []string
	for _, f := range g.DB.FishL {
		if k := s.Pond[f.ID]; k > 0 {
			words = append(words, fmt.Sprintf("%d %s", k, data.Lower(f.Name)))
		}
	}
	text := strings.Join(words, ", ")
	if text == "" {
		text = "Chưa thả con nào. Câu ngay ở ao này hay ngoài sông, rồi thả vào đây. Cho ăn đều là cá đẻ."
	}
	for i, l := range g.A.F.Wrap(text, 290) {
		if i < 2 {
			p.T(l, 48, 280+i*14, sub)
		}
	}
	p.Board(372, 44, 238, 300)
	p.BigLeaf(491, 30, "Cá trong túi")
	l := q.mine(g)
	for i, k := range l {
		if i >= pondCols*6 {
			break
		}
		x, y := 390+i%pondCols*34, 68+i/pondCols*34
		st := s.Bag[k]
		p.Slot(x, y, 32, i == q.cur, false, 0)
		p.Mid(g.A.Item(g.itemOf(st)), x, y, 32)
		p.Star(x+3, y+3, st.Q)
		if st.N > 1 {
			p.Num(x+32, y+21, st.N)
		}
		q.hits.add(x, y, 34, 34, i)
	}
	if len(l) == 0 {
		p.TC("Trong túi không có con cá nào.", 491, 160, sub)
	} else {
		p.TC(g.itemOf(s.Bag[l[min(q.cur, len(l)-1)]]).Name, 491, 282, ink)
	}
	x := 388 + p.Key(388, 304, g.keyName(BOk)) + 4
	x += p.T("Thả một con", x, 305, sub) + 14
	x += p.Key(x, 304, g.keyName(BBack)) + 4
	p.T("Đóng", x, 305, sub)
	p.Button(48, 316, 130, 20, g.keyName(BAlt)+"  Rải cám cá", false)
	q.hits.add(48, 316, 130, 20, 100)
	p.TR(fmt.Sprintf("trong túi còn %d", s.Has("cam_ca")), 344, 322, sub)
}
