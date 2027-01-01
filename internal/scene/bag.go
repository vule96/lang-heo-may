package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
)

type bagMode int

const (
	bagOnly bagMode = iota
	bagShip
	bagChest
	bagRack
	bagFridge
)

var stores = map[bagMode]string{bagChest: "Rương", bagRack: "Giá nông cụ", bagFridge: "Tủ lạnh"}

const (
	storeRows = 5 // rows of a chest shown at once
	binRows   = 9 // lines of the shipping bin: its board grows with what lies in it, and only then the list begins to scroll
	binStep   = 25
)

// bag is the pack on one side and, when it matters, the shipping bin or the chest on the other.
type bag struct {
	mode bagMode
	cur  int // slot under the cursor; 100+ is the other side
	hold int // slot picked up, -1 none
	hits hits
	top  int // first row shown of a long bin
}

func newBag(g *Game, m bagMode) *bag { return &bag{mode: m, hold: -1} }

func (b *bag) other(g *Game) *[]sim.Stack {
	switch b.mode {
	case bagShip:
		return &g.S.Bin
	case bagChest:
		return &g.S.Chest
	case bagRack:
		return &g.S.Rack
	case bagFridge:
		return &g.S.Fridge
	}
	return nil
}

func (b *bag) cols(side bool, g *Game) int {
	if !side && b.mode == bagOnly || side && b.mode != bagShip {
		return 8
	}
	if side {
		return 1
	}
	return 6
}

func (b *bag) Update(g *Game) {
	in := &g.In
	if g.hit(BBack | BBag) {
		g.Snd.Play("dong")
		if b.hold >= 0 {
			b.hold = -1
			return
		}
		g.Pop()
		return
	}
	if in.Moved {
		if i := b.hits.at(in.MX, in.MY); i >= 0 && i < 900 {
			b.cur = i
		} else if i >= 900 && in.Click {
			b.button(g, i)
			return
		} else if in.Click {
			return
		}
	}
	b.move(g)
	if i := in.Slot - 1; i >= 0 && i < 8 && b.cur < 100 && b.hold < 0 { // a number key brings the thing to that place
		s := g.S.Bag
		s[i], s[b.cur] = s[b.cur], s[i]
		g.Snd.Play("dat")
	}
	switch {
	case g.hit(BOk):
		b.press(g, in.Click)
	case g.hit(BAlt):
		b.one(g)
	case g.hit(BPrev) && (b.mode == bagChest || b.mode == bagRack):
		b.button(g, 902)
	case g.hit(BNext) && (b.mode == bagChest || b.mode == bagRack):
		b.button(g, 903)
	case g.hit(BPrev | BNext):
		b.button(g, 900)
	case in.Wheel != 0 && b.mode == bagShip:
		b.top = max(0, min(len(g.S.Bin)-binRows, b.top-in.Wheel))
	case in.Wheel != 0 && stores[b.mode] != "":
		b.top = max(0, min((len(*b.other(g))+7)/8-storeRows, b.top-in.Wheel))
	}
}

func (b *bag) move(g *Game) {
	side := b.cur >= 100
	i, n, c := b.cur, len(g.S.Bag), b.cols(side, g)
	o := b.other(g)
	if side {
		i, n = i-100, len(*o)
	}
	old := b.cur
	switch {
	case g.rep(BLeft):
		if i%c == 0 && side {
			b.cur = min(len(g.S.Bag)-1, i/c*6+5)
		} else if i > 0 {
			b.cur--
		}
	case g.rep(BRight):
		if i%c == c-1 || i == n-1 {
			if !side && o != nil && len(*o) > 0 {
				b.cur = 100 + min(len(*o)-1, i/c*b.cols(true, g))
			}
		} else {
			b.cur++
		}
	case g.rep(BUp):
		if i >= c {
			b.cur -= c
		}
	case g.rep(BDown):
		b.cur += lower(i, c, n) - i
	}
	if b.cur >= 100 && (o == nil || b.cur-100 >= len(*o)) {
		b.cur = 0
		if o != nil && len(*o) > 0 {
			b.cur = 100 + len(*o) - 1
		}
	}
	if old != b.cur {
		g.Snd.Play("chon")
		if r := b.cur - 100; r >= 0 && b.mode == bagShip {
			b.top = max(min(b.top, r), r-binRows+1)
		} else if r /= 8; b.cur >= 100 {
			b.top = max(min(b.top, r), r-storeRows+1)
		}
	}
}

func (b *bag) at(g *Game, i int) *sim.Stack {
	if i >= 100 {
		if o := b.other(g); o != nil && i-100 < len(*o) {
			return &(*o)[i-100]
		}
		return nil
	}
	if i < len(g.S.Bag) {
		return &g.S.Bag[i]
	}
	return nil
}

// press moves a whole stack: to the other side, or by picking up and putting down inside the bag.
func (b *bag) press(g *Game, click bool) {
	st := b.at(g, b.cur)
	if st == nil {
		return
	}
	if b.mode != bagOnly && b.hold < 0 {
		b.send(g, st.N)
		return
	}
	if b.hold < 0 {
		if st.N > 0 {
			b.hold = b.cur
			g.Snd.Play("chon")
		}
		return
	}
	h := b.at(g, b.hold)
	if h != st {
		if m := g.DB.Items[h.ID]; st.ID == h.ID && st.Q == h.Q && !m.Gear() {
			t := min(h.N, 99-st.N)
			st.N, h.N = st.N+t, h.N-t
			if h.N == 0 {
				*h = sim.Stack{}
			}
		} else {
			*h, *st = *st, *h
		}
	}
	b.hold = -1
	g.Snd.Play("dat")
}

// one sends a single thing across, or eats it when there is no other side.
func (b *bag) one(g *Game) {
	st := b.at(g, b.cur)
	if st == nil || st.N == 0 {
		return
	}
	if b.mode != bagOnly {
		b.send(g, 1)
		return
	}
	if g.itemOf(*st).Eat() {
		g.eat(b.cur)
		if st.N == 0 && b.hold == b.cur { // the last one went down while it was lifted off its place: nothing is left to put down
			b.hold = -1
		}
	}
}

func (b *bag) send(g *Game, n int) {
	st := b.at(g, b.cur)
	if st == nil || st.N == 0 {
		return
	}
	i := g.itemOf(*st)
	s := g.S
	if b.cur >= 100 { // back into the bag
		n -= s.Add(st.ID, n, st.Q)
		if n == 0 {
			g.Snd.Play("sai")
			return
		}
		st.N -= n
		if st.N == 0 {
			if b.mode == bagShip {
				k := b.cur - 100
				s.Bin = append(s.Bin[:k], s.Bin[k+1:]...)
			} else {
				*st = sim.Stack{}
			}
		}
		g.Snd.Play("dat")
		return
	}
	if b.mode == bagShip {
		if i.Price <= 0 || i.Gear() {
			g.Snd.Play("sai")
			g.Note("Thứ này Bưởi không lấy.", g.A.Item(i))
			return
		}
		done := false
		for k := range s.Bin {
			if q := &s.Bin[k]; q.ID == st.ID && q.Q == st.Q {
				q.N += n
				done = true
			}
		}
		if !done {
			s.Bin = append(s.Bin, sim.Stack{ID: st.ID, N: n, Q: st.Q})
		}
		s.TakeAt(b.cur, n)
		g.Snd.Play("tha")
		return
	}
	if b.mode == bagRack && !i.Gear() {
		g.Snd.Play("sai")
		g.Note("Giá này chỉ treo nông cụ.", g.A.Item(i))
		return
	}
	if i.Kind == "dung_cu" && s.Tools[i.ID] == data.Cursed {
		g.Snd.Play("nguyen")
		g.Note("Nó dính chặt vào tay, không bỏ ra được.", g.A.Item(i))
		return
	}
	left := s.Store(*b.other(g), st.ID, n, st.Q)
	if left == n {
		g.Snd.Play("sai")
		return
	}
	s.TakeAt(b.cur, n-left)
	g.Snd.Play("dat")
}

func (b *bag) button(g *Game, id int) {
	switch id {
	case 900:
		b.hold = -1
		g.S.Tidy()
		g.Snd.Play("dat")
	case 901:
		g.Snd.Play("dong")
		g.Pop()
	case 902:
		b.mode = bagChest + bagRack - b.mode
		b.cur, b.top = min(b.cur, 100), 0
		g.Snd.Play("chon")
	case 903:
		g.Snd.Play("mo")
		g.Push(&attic{})
	}
}

func (b *bag) Draw(g *Game) {
	p, s := &g.P, g.S
	p.Shade(0, 0, 640, 360, night, 110)
	b.hits = b.hits[:0]
	x, y := 14, 66
	cols, size := b.cols(false, g), 33
	if b.mode == bagOnly {
		x = 174
	}
	rows := (len(s.Bag) + cols - 1) / cols
	if b.mode != bagOnly {
		rows = max(4, rows)
	}
	w, h := cols*size+26, rows*size+50
	y = min(y, 295-h) // a bigger pack grows upwards: the strip below stays clear
	p.Board(x, y, w, h)
	p.BigLeaf(x+w/2, y-14, "Túi đồ")
	b.grid(g, s.Bag, x+13, y+18, cols, 0)
	used := 0
	for _, st := range s.Bag {
		if st.N > 0 {
			used++
		}
	}
	p.T(fmt.Sprintf("%d/%d ô", used, len(s.Bag)), x+14, y+h-21, ink)
	p.Button(x+w-78, y+h-26, 64, 17, "Xếp gọn", b.hits.at(g.In.MX, g.In.MY) == 900)
	b.hits.add(x+w-78, y+h-26, 64, 17, 900)
	switch b.mode {
	case bagShip:
		X, W := 250, 376
		h := max(h, min(binRows, len(s.Bin))*binStep+46)
		y := min(y, 295-h)
		p.Board(X, y, W, h)
		p.BigLeaf(X+W/2, y-14, "Thùng gửi bán")
		sum := 0
		b.top = max(0, min(b.top, len(s.Bin)-binRows))
		for i, st := range s.Bin {
			xu := s.Price(st.ID, st.Q) * st.N
			sum += xu
			if i < b.top || i >= b.top+binRows {
				continue
			}
			yy := y + 20 + (i-b.top)*binStep
			sel := b.cur == 100+i
			e, f := edge, paper
			if sel {
				e, f = gfx.RGB(0xe0862e), gold
			}
			p.Fill(X+12, yy, W-24, 24, e)
			p.Fill(X+13, yy+1, W-26, 22, f)
			it := g.itemOf(st)
			p.Mid(g.A.Item(it), X+15, yy+1, 22)
			p.Star(X+16, yy+3, st.Q)
			p.Flat(fmt.Sprintf("%s × %d", it.Name, st.N), X+44, yy+9, ink, gfx.Left)
			p.Flat(Xu(xu)+" xu", X+W-20, yy+9, green, gfx.Right)
			b.hits.add(X+12, yy, W-24, binStep, 100+i)
		}
		p.Scroll(X+W-10, y+20, binRows*binStep-1, b.top, binRows, len(s.Bin))
		if len(s.Bin) == 0 {
			p.TC("Bỏ nông sản vào đây. Năm giờ chiều Bưởi tới lấy và trả tiền.", X+W/2, y+66, sub)
		}
		when := "17:00 Bưởi tới lấy"
		if s.Clock() >= sim.Collect {
			when = "Bưởi đi rồi, sáng mai mới tính tiền"
		}
		p.T(when, X+14, y+h-20, sub)
		p.TR("Được "+Xu(sum)+" xu", X+W-14, y+h-20, green)
	case bagChest, bagRack, bagFridge:
		X, W, l := 314, 8*size+26, *b.other(g)
		h := max(h, min(storeRows, (len(l)+7)/8)*size+50)
		p.Board(X-14, y, W, h)
		p.BigLeaf(X-14+W/2, y-14, stores[b.mode])
		b.top = max(0, min(b.top, (len(l)+7)/8-storeRows))
		b.grid(g, l[b.top*8:min(len(l), (b.top+storeRows)*8)], X-1, y+18, 8, 100+b.top*8)
		if rows := (len(l) + 7) / 8; rows > storeRows {
			H := storeRows * size
			p.Fill(X+8*size+1, y+18, 3, H, line)
			p.Fill(X+8*size+1, y+18+H*b.top/rows, 3, H*storeRows/rows, gfx.RGB(0x4a9a44))
		}
		if b.mode != bagFridge {
			w := p.Key(X, y+h-20, g.keyName(BPrev))
			p.T(stores[bagChest+bagRack-b.mode], X+w+4, y+h-19, sub)
			b.hits.add(X, y+h-23, 110, 16, 902)
			w = p.Key(X+120, y+h-20, g.keyName(BNext))
			p.T("Kho nội thất", X+124+w, y+h-19, sub)
			b.hits.add(X+120, y+h-23, 130, 16, 903)
		}
	}
	b.info(g)
}

func (b *bag) grid(g *Game, l []sim.Stack, x, y, cols, base int) {
	p := &g.P
	for i, st := range l {
		X, Y := x+i%cols*33, y+i/cols*33
		sel := b.cur == base+i
		tint := gfx.Color(0)
		if st.N > 0 && g.itemOf(st).Kind == "dung_cu" {
			tint = gfx.RGB(0xd8ecc0)
		}
		p.Slot(X, Y, 32, sel, st.N == 0, tint)
		b.hits.add(X, Y, 33, 33, base+i)
		if st.N == 0 {
			continue
		}
		a := uint32(255)
		if b.hold == base+i {
			a = 90
		}
		ic := g.A.Item(g.itemOf(st))
		p.DrawEx(ic, X+(32-ic.W)/2, Y+(32-ic.H+1)/2, false, a)
		if st.N > 1 {
			p.Num(X+32, Y+21, st.N)
		}
		p.Star(X+3, Y+3, st.Q)
	}
	if b.hold >= base && b.hold < base+len(l) {
		h := b.at(g, b.hold)
		cx, cy := x+(b.cur-base)%cols*33+14, y+(b.cur-base)/cols*33-6
		p.Draw(g.A.Item(g.itemOf(*h)), cx, cy)
	}
	if k := b.cur - base; k >= 0 && k < len(l) {
		p.Draw(g.A.S("u/chuon"), x+k%cols*33-8, y+k/cols*33-6)
	}
}

// info is the strip at the bottom about the thing under the cursor.
func (b *bag) info(g *Game) {
	p := &g.P
	p.Board(8, 297, 624, 56)
	st := b.at(g, b.cur)
	if st == nil || st.N == 0 {
		p.T("Chọn một ô để xem.", 24, 322, sub)
		b.keys(g, "", "")
		return
	}
	i := g.itemOf(*st)
	p.Slot(18, 307, 36, false, false, 0)
	p.Mid(g.A.Big("big:"+i.ID, g.A.Item(i)), 18, 307, 36)
	n := p.Large(i.Name, 64, 309, ink, shd, gfx.Left)
	if st.Q > 0 {
		p.T([4]string{"", "ngon", "hảo hạng", "hạng vàng"}[st.Q], 70+n, 315, gfx.RGB(0xc8782c))
	}
	d := i.Desc
	p.T(d, 64, 333, sub)
	r := ""
	if i.Heal != 0 {
		r = fmt.Sprintf("Ăn: thể lực %+d", i.Heal)
	}
	p.TR(r, 620, 309, green)
	if i.Price > 0 {
		p.TR(fmt.Sprintf("Giá bán %s xu", Xu(g.S.Price(i.ID, st.Q))), 620, 322, ink)
	}
	switch {
	case b.mode == bagShip && b.cur < 100:
		b.keys(g, "Bỏ hết vào thùng", "Bỏ một")
	case b.mode == bagShip:
		b.keys(g, "Lấy lại hết", "Lấy một")
	case b.mode != bagOnly && b.cur < 100:
		b.keys(g, "Cất hết", "Cất một")
	case b.mode != bagOnly:
		b.keys(g, "Lấy hết", "Lấy một")
	case i.Eat():
		b.keys(g, "Dời chỗ", "Ăn")
	default:
		b.keys(g, "Dời chỗ", "")
	}
}

func (b *bag) keys(g *Game, ok, alt string) {
	p, x := &g.P, 620
	put := func(k Btn, s string) {
		if s != "" {
			x -= g.A.F.Width(s)
			p.T(s, x, 337, sub)
			w := g.A.F.Width(g.keyName(k)) + 5
			x -= w + 3
			p.Key(x, 336, g.keyName(k))
			x -= 10
		}
	}
	put(BBack, "Đóng")
	put(BAlt, alt)
	put(BOk, ok)
}
