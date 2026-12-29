package sim

import (
	"fmt"
	"heomay/internal/data"
)

// Placed is a piece of furniture in one's own house: X, Y is its lower left corner in pixels. Out = in the store room.
type Placed struct {
	ID   string `json:"i"`
	X, Y int
	Out  bool `json:"o,omitempty"`
}

// House is the map of the player's own house: it grows.
func (s *State) House() string {
	if n := s.Count["nha"]; n > 0 {
		return fmt.Sprintf("nha_minh%d", n+1)
	}
	return "nha_minh"
}

const (
	wallFoot = 64 // where the back wall of every own house ends
	deep     = 11 // how much floor a standing piece takes
)

type box struct{ x, y, w, h int }

func (a box) hits(b box) bool {
	return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
}

// foot is the floor under a standing piece.
func foot(f *data.Furniture, x, y int) box { return box{x + 2, y - deep - 1, f.W - 4, deep} }

// Furnished tells whether a pixel of the player's house is under something he has put there.
func (s *State) Furnished(x, y int) bool {
	for _, p := range s.Rooms {
		if f := s.db.Furn[p.ID]; !p.Out && f != nil && f.Kind == "" && foot(f, p.X, p.Y).hits(box{x, y, 1, 1}) {
			return true
		}
	}
	return false
}

// CanStand says why a piece may not go to x, y; "" = it may. skip is its own number in the list, -1 for none.
func (s *State) CanStand(f *data.Furniture, x, y, skip int) string {
	m := s.db.Maps[s.House()]
	W, H := m.W*16, m.H*16
	all := box{x, y - f.H, f.W, f.H}
	if x < 9 || x+f.W > W-9 || y > H-9 {
		return "Ngoài nhà mất rồi."
	}
	others := func(kind string, touch func(box) bool) bool {
		for i, p := range s.Rooms {
			q := s.db.Furn[p.ID]
			if i == skip || p.Out || q == nil || q.Kind != kind {
				continue
			}
			b := foot(q, p.X, p.Y)
			if kind != "" {
				b = box{p.X, p.Y - q.H, q.W, q.H}
			}
			if touch(b) {
				return true
			}
		}
		return false
	}
	switch f.Kind {
	case "tham":
		if all.y < wallFoot {
			return "Thảm thì trải dưới sàn."
		}
		return ""
	case "tuong":
		if all.y < 12 || y > wallFoot-8 {
			return "Món này treo trên tường."
		}
		for _, t := range m.Things {
			if len(t) > 3 { // windows and the calendar
				tx, _ := t[1].(float64)
				ty, _ := t[2].(float64)
				n, _ := t[0].(string)
				if pic := s.db.Pics["p/"+n]; all.hits(box{int(tx), int(ty), pic[2], pic[3]}) {
					return "Vướng cái đang treo ở đó."
				}
			}
		}
		if others("tuong", all.hits) {
			return "Vướng cái đang treo ở đó."
		}
		return ""
	}
	me := foot(f, x, y)
	if me.y < wallFoot-2 {
		return "Món này đặt dưới sàn."
	}
	for cy := me.y >> 3; cy <= (me.y+me.h-1)>>3; cy++ {
		for cx := me.x >> 3; cx <= (me.x+me.w-1)>>3; cx++ {
			if m.Block[cy][cx] == '#' {
				return "Chỗ này vướng."
			}
		}
	}
	if others("", me.hits) {
		return "Chỗ này vướng."
	}
	for _, q := range m.Spots {
		sx, _ := q[0].(float64)
		sy, _ := q[1].(float64)
		if me.hits(box{int(sx) - 7, int(sy) - 7, 14, 8}) {
			return "Phải chừa chỗ đứng ở đây."
		}
	}
	if !s.open(m, others, me) {
		return "Đặt đây thì nghẽn lối đi."
	}
	return ""
}

// open tells whether one can still walk from the door to every spot of the room with one more piece in it.
func (s *State) open(m *data.Map, others func(string, func(box) bool) bool, me box) bool {
	w, h := m.W*2, m.H*2
	shut := make([]bool, w*h)
	for i := range shut {
		c := box{i%w*8 + 4, i/w*8 + 4, 1, 1}
		shut[i] = m.Block[i/w][i%w] == '#' || me.hits(c) || others("", c.hits)
	}
	seen := make([]bool, w*h)
	at := func(q [3]any) int {
		x, _ := q[0].(float64)
		y, _ := q[1].(float64)
		return int(y)/8*w + (int(x)-4)/8
	}
	q := []int{at(m.Spots["cua"])}
	seen[q[0]] = true
	for len(q) > 0 {
		c := q[0]
		q = q[1:]
		for _, d := range [4]int{1, -1, w, -w} {
			if t := c + d; t >= 0 && t < len(shut)-1 && !seen[t] && !shut[t] && !shut[t+1] {
				seen[t] = true
				q = append(q, t)
			}
		}
	}
	for _, p := range m.Spots {
		if c := at(p); !seen[c] && !seen[c-1] && !seen[c+w] && !seen[c-w] && !seen[c+1] {
			return false
		}
	}
	return true
}

// Put sets a piece out, or moves it. "" = done.
func (s *State) Put(i, x, y int) string {
	p := &s.Rooms[i]
	if why := s.CanStand(s.db.Furn[p.ID], x, y, i); why != "" {
		return why
	}
	p.X, p.Y, p.Out = x, y, false
	return ""
}

// rearrange fits the furniture of an older farm to rooms with higher walls and to larger pieces: everything goes down by a tile
// once, and what stands badly now waits in the store room.
func (s *State) rearrange() {
	if s.Count["tuong_cao"] == 0 {
		s.Count["tuong_cao"] = 1
		for i := range s.Rooms {
			s.Rooms[i].Y += 16
		}
	}
	for i := range s.Rooms {
		if q := &s.Rooms[i]; !q.Out && (s.db.Furn[q.ID] == nil || s.CanStand(s.db.Furn[q.ID], q.X, q.Y, i) != "") {
			q.Out = true
		}
	}
}

// furnish brings in what comes with a new part of the house; what finds no room waits in the store room.
func (s *State) furnish(p *data.Project) {
	for i := range s.Rooms { // the walls have moved: what is in the way now goes out
		if q := &s.Rooms[i]; !q.Out && s.CanStand(s.db.Furn[q.ID], q.X, q.Y, i) != "" {
			q.Out = true
		}
	}
	for _, q := range p.Set {
		f := s.db.Furn[q.ID]
		x, y := int(q.X*16)-f.W/2, int(q.Y*16)
		s.Rooms = append(s.Rooms, Placed{q.ID, x, y, s.CanStand(f, x, y, -1) != ""})
	}
}

// BuyFurniture pays for a piece and leaves it in the store room.
func (s *State) BuyFurniture(f *data.Furniture) string {
	if s.Money < f.Cost {
		return "Không đủ tiền."
	}
	s.Money -= f.Cost
	s.Rooms = append(s.Rooms, Placed{ID: f.ID, Out: true})
	s.Count["noi_that"]++
	return ""
}

// Coat paints the walls (0), the floor (1) or the roof (2).
func (s *State) Coat(kind, i int) string {
	c := s.db.Coats[data.CoatKinds[kind]][i]
	if s.Money < c.Cost {
		return "Không đủ tiền công thợ."
	}
	s.Money -= c.Cost
	s.Paint[kind] = i
	return ""
}
