package scene

import (
	"cmp"
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/sim"
	"maps"
	"slices"
	"strings"
)

// mark is one line of a verdict.
type mark struct {
	name string
	icon gfx.Sprite
	n    int
	me   bool
}

// verdict shows how the judges have marked everybody: the bars grow while the drum rolls, then the places are known.
type verdict struct {
	title string
	unit  string
	most  int
	l     []mark
	t     int
	then  func(rank int)
}

const verdictTime = 130

// judge opens a verdict; the player's place goes to then.
func (g *Game) judge(title, unit string, most int, l []mark, then func(int)) {
	g.Snd.Play("trong_hoi")
	g.Push(&verdict{title: title, unit: unit, most: most, l: l, then: then})
}

func place(l []mark) int {
	n := 1
	for _, m := range l {
		if m.me {
			for _, o := range l {
				if !o.me && o.n > m.n {
					n++
				}
			}
		}
	}
	return n
}

func (q *verdict) Update(g *Game) {
	if q.t++; q.t == verdictTime {
		slices.SortStableFunc(q.l, func(a, b mark) int { return cmp.Or(cmp.Compare(b.n, a.n), cmp.Compare(b2i(b.me), b2i(a.me))) })
		g.Snd.Play("vo_tay")
	}
	if q.t > verdictTime+30 && (g.hit(BOk|BBack) || g.In.Click) {
		g.Pop()
		q.then(place(q.l))
	}
}

func (q *verdict) Draw(g *Game) {
	p := &g.P
	h := 74 + 34*len(q.l)
	x, y := 150, 186-h/2
	p.Shade(0, 0, 640, 360, night, 90)
	p.Board(x, y, 340, h)
	p.BigLeaf(320, y-14, q.title)
	for i, m := range q.l {
		ry := y + 28 + i*34
		if m.me {
			p.Fill(x+12, ry-3, 316, 31, gfx.RGB(0xffecb4))
		}
		if q.t >= verdictTime {
			p.Large(fmt.Sprint(i+1), x+26, ry+4, map[bool]gfx.Color{true: red, false: ink}[i == 0], shd, gfx.Center)
		}
		p.Fit(m.icon, x+42, ry, 26)
		p.T(m.name, x+76, ry+1, ink)
		k := min(1, float64(q.t)/verdictTime)
		k = 1 - (1-k)*(1-k)
		n := int(float64(m.n) * k)
		p.Fill(x+76, ry+15, 190, 8, edge)
		p.Fill(x+77, ry+16, 188, 6, fill)
		p.Fill(x+77, ry+16, 188*min(n, q.most)/q.most, 6, map[bool]gfx.Color{true: green, false: gfx.RGB(0xf0a83c)}[m.me])
		p.TR(fmt.Sprint(n)+q.unit, x+322, ry+13, ink)
	}
	if q.t > verdictTime+30 {
		w := p.Key(x+270, y+h-24, g.keyName(BOk))
		p.T("Tiếp", x+276+w, y+h-23, sub)
	}
}

func (g *Game) headOf(id string) gfx.Sprite { return g.A.Head(g.A.Row(g.DB.People[id]), 26) }

func (g *Game) myHead() gfx.Sprite {
	s, _ := g.A.Me(0, 0, Hatted)
	return crown(s, 26)
}

// marks puts the player's own mark among those of the others.
func (g *Game) marks(mine int, icon gfx.Sprite, who []string, n []int) []mark {
	l := []mark{{name: g.S.Name, icon: icon, n: mine, me: true}}
	for i, id := range who {
		l = append(l, mark{name: data.Upper(g.DB.People[id].Name), icon: g.headOf(id), n: n[i]})
	}
	slices.SortStableFunc(l, func(a, b mark) int { return cmp.Compare(a.name, b.name) })
	return l
}

// parade lets the player choose an animal for a show.
func (g *Game) parade(title, rule string, kinds []string, then func(b *sim.Beast)) {
	q := &chooser{title: title, rule: rule}
	var l []*sim.Beast
	for _, b := range g.S.Beasts {
		if slices.Contains(kinds, b.Kind) && g.S.Grown(b) && b.Sick == 0 {
			l = append(l, b)
			q.l = append(q.l, option{icon: g.portrait(g.S.Of(b), b.Coat, false), name: b.Name, note: fmt.Sprintf("%s, %d tim", g.DB.Kinds[b.Kind].Name, b.Hearts()), q: b.Grade()})
		}
	}
	if len(l) == 0 {
		names := data.Lower(g.DB.Kinds[kinds[0]].Name)
		g.Tell("Mình chưa có con "+names+" nào đủ lớn và khỏe để đem thi. Đứng xem người ta thi vậy, sang năm hẵng tính.", func() { then(nil) })
		return
	}
	q.then = func(i int) {
		if i < 0 {
			then(nil)
			return
		}
		then(l[i])
	}
	g.Push(q)
}

func init() {
	maps.Copy(contests, map[string]contest{
		"nau": func(g *Game, f *data.Feast, done func(int)) {
			dish := func(b sim.Stack) bool { return g.DB.Dish[b.ID] != nil }
			ok := g.fromBag("Món dự thi", f.Rule, dish, nil, func(k int) {
				if k < 0 {
					done(0)
					return
				}
				b := g.S.Bag[k]
				g.S.TakeAt(k, 1)
				who := []string{"te", "co_hong", "ba_sua", "thien"}
				g.judge("Chấm món", "", 100, g.marks(g.S.Taste(f, b), g.A.Item(g.itemOf(b)), who, g.S.Rivals(f, 72, 58, 44, 15)), done)
			})
			if !ok {
				g.Tell("Trong túi không có món nào tự nấu. Nhà có bếp thì nấu một món rồi hẵng tới, hội mở tới bốn giờ chiều.", func() { done(0) })
			}
		},
		"bo":  show("Chọn bò dự thi", []string{"bo"}, []string{"ong_nghe", "ba_sua", "chu_da", "ba_to"}, 74, 62, 46, 38),
		"cuu": show("Chọn cừu dự thi", []string{"cuu"}, []string{"ba_sua", "co_sim", "chi_tam", "kim"}, 72, 60, 48, 30),
		"cau": func(g *Game, f *data.Feast, done func(int)) {
			s := g.S
			if s.Count["thi_cau_ngay"] != s.Day+1 {
				g.Tell("Hôm nay mình chưa câu được con nào ở bến. Cầm cần ra mép nước thử đi, ông Chài đợi tới ba giờ chiều.", func() { done(0) })
				return
			}
			title, unit, most, word, n := "Đo cá", " cm", 150, "Con dài nhất của cháu hôm nay là %d phân. Chốt chưa?", s.Rivals(f, 56, 47, 40, 22)
			switch f.Knobs["cach"] {
			case "nhieu":
				title, unit, most, word, n = "Đếm loài", " loài", 9, "Cháu câu được %d loài. Chốt chưa?", []int{5, 4, 3, 2}
			case "tong":
				title, most, word, n = "Đo cả xâu", 400, "Nối cả xâu của cháu lại được %d phân. Chốt chưa?", s.Rivals(f, 178, 142, 110, 60)
			case "be": // the smaller the better: a mark for every centimetre under half a metre
				title, unit, most, word, n = "Đo cá", " điểm", 100, "Con bé nhất của cháu hôm nay là %d phân. Chốt chưa?", s.Rivals(f, 84, 77, 70, 58)
			}
			g.Ask(g.DB.People[f.Host], "", fmt.Sprintf(word, s.Count["thi_cau"]), []string{"Chốt ạ", "Để cháu câu thêm"}, func(i int) {
				if i != 0 {
					done(0)
					return
				}
				mine := s.Count["thi_cau"]
				if f.Knobs["cach"] == "be" {
					mine = max(0, 100-2*mine)
				}
				g.judge(title, unit, most, g.marks(mine, g.myHead(), []string{"chu_luoi", "long", "bac_rung", "cua"}, n), done)
			})
		},
		"ga_dep": show("Chọn gà dự thi", []string{"ga"}, []string{"nhep", "ri", "ba_ngan", "co_mo"}, 70, 60, 50, 40),
		"canh":   soup,
		"qua":    swap,
	})
}

// show is a judging of animals. The winner wears a medal, and what it gives is better from that day on.
func show(title string, kinds, who []string, base ...int) contest {
	return func(g *Game, f *data.Feast, done func(int)) {
		g.parade(title, f.Rule, kinds, func(b *sim.Beast) {
			if b == nil {
				done(0)
				return
			}
			g.judge("Chấm "+data.Lower(g.DB.Kinds[b.Kind].Name), "", 100, g.marks(g.S.Show(f, b), g.portrait(g.S.Of(b), b.Coat, false), who, g.S.Rivals(f, base...)), func(rank int) {
				b.Warm(30)
				if rank == 1 && !b.Medal {
					b.Medal = true
					g.Note(b.Name+" được đeo huy chương!", g.A.S("i/huy_chuong"))
				}
				done(rank)
			})
		})
	}
}

// soup is the common pot: everybody eats what one has thrown in.
func soup(g *Game, f *data.Feast, done func(int)) {
	s := g.S
	fits := func(b sim.Stack) bool { return !g.itemOf(b).Gear() && g.itemOf(b).Kind != "ky_vat" }
	ok := g.fromBag("Góp vào nồi", f.Rule, fits, nil, func(k int) {
		if k < 0 {
			done(0)
			return
		}
		b := s.Bag[k]
		it := g.itemOf(b)
		s.TakeAt(k, 1)
		s.Count["thi:"+f.ID] = s.Day + 1
		g.Snd.Play("nau")
		food := map[string]bool{"nong_san": true, "qua": true, "ca": true, "hai": true, "mon": true, "nau": true, "vat_nuoi": true}[it.Kind] && it.Heal >= 0
		key, all, mood := "vua", 10, "vui"
		if of := f.Knobs["loai"]; of != "" && !slices.Contains(strings.Split(of, ","), it.Kind) && food {
			key = "lac"
		}
		switch worth := s.Price(b.ID, b.Q); {
		case key == "lac": // good food, and not what the pot was to be this year
			all = 5
		case !food:
			key, all, mood = "hong", -30, "buon"
			s.Count["hong_canh"] = s.Day + 1
		case worth >= 150:
			key, all, mood = "ngon", 30, "cuoi"
			s.Count["ngon_canh"] = s.Day + 1
			s.Count["thang_hoi"]++
		}
		for _, a := range g.W.Here(f.Map) {
			s.Warm(a.P.ID, all)
		}
		l := g.DB.Texts["*canh_"+key]
		g.Tell(fmt.Sprintf("Mình thả %s vào nồi. Chú Ba Nồi khuấy ba vòng, múc cho mỗi người một tô.", data.Lower(it.Name)), func() {
			s.Min += float64(f.Takes)
			if key == "hong" {
				s.Heal(-40, 20)
				g.Snd.Play("ngat")
			} else {
				s.Heal(80, -30)
				g.cheer(f.Map)
				g.Snd.Play(map[string]string{"ngon": "thang_hoi", "vua": "vo_tay", "lac": "chuong"}[key])
			}
			g.Say(g.DB.People["chu_noi"], mood, l[s.Year()%len(l)].Text, nil)
		})
	})
	if !ok {
		g.Tell("Trong túi không có gì bỏ vào nồi được. Ông Thuận nháy mắt: tạp hóa bán bó rau cũng xong.", func() { done(0) })
	}
}

// swap is the night of the bonfire: one present goes into the heap, another comes out of it.
func swap(g *Game, f *data.Feast, done func(int)) {
	s := g.S
	fits := func(b sim.Stack) bool { return !g.itemOf(b).Gear() && g.itemOf(b).Kind != "ky_vat" }
	ok := g.fromBag("Quà của mình", f.Rule, fits, nil, func(k int) {
		if k < 0 {
			done(0)
			return
		}
		b := s.Bag[k]
		it := g.itemOf(b)
		s.TakeAt(k, 1)
		s.Count["thi:"+f.ID] = s.Day + 1
		here := g.W.Here(f.Map)
		r := s.Rand()
		p := here[r.IntN(len(here))].P // who draws the player's present
		warm, mood, key := 40, "vui", "vua"
		own := map[string]bool{"nong_san": true, "mon": true, "nau": true, "vat_nuoi": true, "do_u": true}[it.Kind]
		switch {
		case f.Knob("an", 0) > 0 && it.Heal <= 0 || f.Knob("tu_lam", 0) > 0 && !own:
			warm, mood, key = 5, "ngac", "la"
		case f.Knobs["an"]+f.Knobs["tu_lam"] != "" && b.Q > 0:
			warm, mood, key = 60+30*b.Q, "cuoi", "thich"
		case slices.Contains(p.Likes, b.ID) || s.Price(b.ID, b.Q) >= 200:
			warm, mood, key = 120, "cuoi", "thich"
		case slices.Contains(p.Hates, b.ID) || it.Kind == "vat_lieu" || it.Kind == "rac":
			warm, mood, key = -10, "ngac", "la"
		}
		s.Warm(p.ID, warm)
		l := g.DB.Texts["*boc_"+key]
		from := here[r.IntN(len(here))].P
		gift := g.DB.Texts["*qua_trai"][r.IntN(len(g.DB.Texts["*qua_trai"]))]
		s.Min += float64(f.Takes)
		g.Snd.Play("qua")
		g.Tell(fmt.Sprintf("%s bốc trúng %s của mình.", data.Upper(p.Name), data.Lower(it.Name)), func() {
			g.Say(p, mood, l[s.Day%len(l)].Text, func() {
				g.Tell(fmt.Sprintf("Tới lượt mình nhắm mắt, thò tay vào đống quà. Mảnh giấy ghi: “%s, %s.”", gift.Text, from.Name), func() {
					give, _ := data.Gives(strings.NewReplacer("=", ":", "+", " ").Replace(gift.Tags[0]))
					s.Warm(from.ID, 30)
					g.prize(give)
				})
			})
		})
	})
	if !ok {
		g.Tell("Túi trống trơn, chẳng có gì làm quà. Bác Rừng bảo: “Ngồi cho ấm cũng được, năm sau nhớ mang.”", func() { done(0) })
	}
}
