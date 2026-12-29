package sim

import (
	"fmt"
	"heomay/internal/data"
)

// Ground is what a tool can be swung at: ploughland or the floor of a mine.
type Ground interface {
	strike(s *State, tool string, power, x, y int) Work
}

// Work is what one stroke did: a sound, things to pick up, a remark.
type Work struct {
	Sound string
	Give  []Stack
	Say   string
	Hit   bool     // something broke or changed
	Cells [][2]int // where
	Fell  bool     // the floor gave way
	Stair bool     // a way down came to light
}

// cost of one plain stroke.
var cost = map[string]int{"cuoc": 2, "liem": 1, "riu": 2, "bua": 2, "binh_tuoi": 1, "can_cau": 3, "vot": 1}

// Item of the bag as it is now: a tool looks like its tier.
func (s *State) Item(id string) *data.Item {
	if l, ok := s.db.Tools[id]; ok {
		return l[min(s.Tools[id], len(l)-1)]
	}
	return s.db.Items[id]
}

// Reach is how far a tool can be charged.
func (s *State) Reach(tool string) int {
	if tool == "vot" || tool == "" {
		return 0
	}
	return min(5, s.Tools[tool]) // a holy tool covers what a cursed one does
}

// Area lists the tiles a stroke covers: straight ahead first, then wider and deeper squares.
func Area(level, x, y, dx, dy int) [][2]int {
	wide, deep := 0, 1
	switch level {
	case 0:
	case 1:
		deep = 3
	case 2:
		wide, deep = 1, 2
	case 3:
		wide, deep = 1, 3
	case 4:
		wide, deep = 2, 5
	default:
		wide, deep = 3, 7
	}
	var o [][2]int
	for d := 0; d < deep; d++ {
		for w := -wide; w <= wide; w++ {
			o = append(o, [2]int{x + dx*d + dy*w, y + dy*d + dx*w})
		}
	}
	return o
}

// ease is the share of strength a jewel in the bag saves, in per cent.
func (s *State) ease() int {
	best := 0
	for _, j := range s.db.JewelL {
		if j.Ease > best && s.Has(j.ID) > 0 {
			best = j.Ease
		}
	}
	if s.Count["dep_em"] > 0 { // Phi's sandals
		best += 6
	}
	if s.Count["xui"] > 0 { // the white fox bears a grudge
		best -= 20
	}
	return best
}

// Swing works every tile of an area with one motion. A longer charge costs more, but less for each tile.
func (s *State) Swing(g Ground, tool string, level, x, y, dx, dy int) Work {
	if tool == "binh_tuoi" && s.Water <= 0 {
		return Work{Sound: "can", Say: "Bình cạn rồi. Múc nước ở giếng hoặc ở ao."}
	}
	if g == nil {
		return Work{Sound: map[bool]string{true: "tuoi", false: "vung"}[tool == "binh_tuoi"]}
	}
	c := cost[tool] * (1 + level)
	if s.Tools[tool] == data.Cursed {
		c *= 4
		s.Count["nguyen:"+tool]++
	}
	stam, tired, today := s.Stam, s.Tired, s.Count["suc_ngay"]
	if !s.Spend(max(1, c*(100-s.ease())/100)) {
		return Work{Say: "Tay chân rã rời, không nhấc nổi nữa."}
	}
	all := Work{Sound: "vung"}
	if tool == "binh_tuoi" {
		all.Sound = "tuoi"
	}
	for _, t := range Area(level, x, y, dx, dy) {
		w := g.strike(s, tool, 1+s.Tools[tool]+level, t[0], t[1])
		if w.Hit {
			all.Hit, all.Sound = true, w.Sound
			all.Cells = append(all.Cells, t)
		} else if !all.Hit && w.Sound != "" {
			all.Sound = w.Sound
		}
		if all.Say == "" {
			all.Say = w.Say
		}
		all.Give = append(all.Give, w.Give...)
		all.Fell, all.Stair = all.Fell || w.Fell, all.Stair || w.Stair
	}
	if !all.Hit { // a stroke at nothing costs nothing
		s.Stam, s.Tired, s.Count["suc_ngay"] = stam, tired, today
	}
	return all
}

// Order is a tool left with the smith.
type Order struct {
	Tool string
	Tier int
	Day  int // ready from this morning on
}

// Upgrade hands a tool to the smith. "" = done, else why not.
func (s *State) Upgrade(tool string) string {
	t := s.Tools[tool] + 1
	switch {
	case s.Order != nil:
		return "Lò đang dở tay món kia. Lấy xong món đó đã."
	case t > data.Best:
		return "Cỡ này thì hết tay nghề của lò rồi."
	}
	q := s.db.Tiers[t]
	switch {
	case s.Has(tool) == 0:
		return "Phải mang theo món đồ cần nâng."
	case s.Stock(q.Ore) < q.N:
		return fmt.Sprintf("Cần %d %s.", q.N, data.Lower(s.db.Items[q.Ore].Name))
	case s.Money < s.Fee(t):
		return "Không đủ tiền công."
	}
	s.Money -= s.Fee(t)
	s.Draw(q.Ore, q.N)
	s.Take(tool, 1)
	s.Order = &Order{tool, t, s.Day + 2}
	return ""
}

// Fetch gives back a finished tool; false when it is not ready or the bag is full.
func (s *State) Fetch() (*data.Item, bool) {
	o := s.Order
	if o == nil || s.Day < o.Day || s.Room(o.Tool, 0) == 0 {
		return nil, false
	}
	s.Tools[o.Tool] = o.Tier
	s.Add(o.Tool, 1, 0)
	s.Order = nil
	s.Count["nang_do"]++
	return s.Item(o.Tool), true
}

// Curse is what happens when a cursed tool is picked up in the deep: it takes the place of the old one.
func (s *State) Curse(tool string) string {
	if s.Tools[tool] >= data.Cursed {
		return ""
	}
	if s.Has(tool) == 0 && (s.Tools[tool] > 0 || tool != "can_cau") {
		return "Có tiếng thì thầm từ trong rương: “Mang " + data.Lower(s.db.Items[tool].Name) + " của ngươi tới đây.”"
	}
	if s.Has(tool) == 0 && s.Add(tool, 1, 0) > 0 {
		return "Túi đồ đầy rồi."
	}
	s.Tools[tool] = data.Cursed
	return ""
}

// Atone is how many strokes a cursed tool wants before the temple can clean it.
const Atone = 60

// Bless turns a worked-off cursed tool into a holy one. It returns the tool, or how many strokes are missing from the first one.
func (s *State) Bless() (tool string, missing int) {
	for _, t := range []string{"cuoc", "liem", "riu", "bua", "binh_tuoi", "can_cau"} {
		if s.Tools[t] != data.Cursed || s.Has(t) == 0 {
			continue
		}
		if n := Atone - s.Count["nguyen:"+t]; n > 0 {
			tool, missing = t, n
			continue
		}
		s.Tools[t] = data.Holy
		return t, 0
	}
	return tool, missing
}

// Craft makes a jewel at once.
func (s *State) Craft(j *data.Jewel) string {
	for _, n := range j.Order {
		if s.Stock(n) < j.Needs[n] {
			return "Còn thiếu " + data.Lower(s.db.Items[n].Name) + "."
		}
	}
	switch {
	case s.Money < j.Fee:
		return "Không đủ tiền công."
	case s.Room(j.ID, 0) == 0:
		return "Túi đồ đầy rồi."
	}
	s.Money -= j.Fee
	for _, n := range j.Order {
		s.Draw(n, j.Needs[n])
	}
	s.Add(j.ID, 1, 0)
	s.Count["lam:"+j.ID]++
	return ""
}
