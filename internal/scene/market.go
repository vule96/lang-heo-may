package scene

import (
	"fmt"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/world"
	"math"
	"math/rand/v2"
)

// today tells which coats of a kind the dealer has: the common ones always, the rare ones now and then.
func (g *Game) today(k *data.Kind) (l []string) {
	r := rand.New(rand.NewPCG(g.S.Seed+uint64(k.Cost), uint64(g.S.Day)))
	best := 0
	for _, c := range k.CoatL {
		best = max(best, k.Coats[c])
	}
	for _, c := range k.CoatL {
		if n := k.Coats[c]; r.IntN(best) < n || n == best {
			l = append(l, c)
		}
	}
	return l
}

func (g *Game) berths(house string) string {
	if n := g.S.Stalls(house); n > 0 {
		return fmt.Sprintf("chuồng còn %d chỗ", n)
	}
	return "chuồng hết chỗ"
}

// beasts is the list of animals for sale.
func beasts(kinds ...string) func(*Game) []offer {
	return func(g *Game) (o []offer) {
		for _, id := range kinds {
			k := g.DB.Kinds[id]
			for _, c := range g.today(k) {
				pic := g.portrait(k, c, false)
				o = append(o, offer{icon: pic, pic: pic, name: k.Name + " " + k.Colour[c], note: g.berths(k.House), desc: k.Desc, cost: k.Cost, verb: "Mua",
					done: "Chiều nay {toi} dắt nó tới tận chuồng. Nhớ cho ăn với vuốt ve nhé.", do: func() string {
						if g.S.Money < k.Cost {
							return "Chưa đủ tiền rồi. {Toi} giữ nó cho, bữa khác quay lại."
						}
						if g.S.Stalls(k.House) <= 0 {
							return "Chuồng {ban} hết chỗ rồi. Nhờ xưởng mộc nới ra đã."
						}
						g.christen(k, c, false, "Con "+data.Lower(k.Name)+" này là của bạn rồi.", func(name string) {
							g.S.Purchase(id, c, name)
							g.W.Own(g.S.Beasts[len(g.S.Beasts)-1])
							if b, ok := g.Top().(*bench); ok {
								b.load(g)
							}
						})
						return ""
					}})
			}
		}
		return o
	}
}

// sales lists one's own animals of a barn with what the dealer gives for them.
func sales(house string) func(*Game) []offer {
	return func(g *Game) (o []offer) {
		for _, b := range g.S.Herd(house) {
			k := g.S.Of(b)
			pic := g.portrait(k, b.Coat, !g.S.Grown(b))
			o = append(o, offer{icon: pic, pic: pic, name: b.Name, note: fmt.Sprintf("%d tim", b.Hearts()), desc: fmt.Sprintf("Trả %s xu. Bán rồi thì nó về ở với đàn trong làng, ghé qua vẫn gặp.", Xu(g.S.Worth(b))), verb: "Bán", done: "{Toi} sẽ chăm nó tử tế, {ban} yên tâm.",
				do: func() string {
					g.Ask(nil, "", fmt.Sprintf("Bán %s lấy %s xu thật à?", b.Name, Xu(g.S.Worth(b))), []string{"Bán", "Không, giữ lại"}, func(i int) {
						if i != 0 {
							return
						}
						g.S.SellBeast(b.ID)
						g.W.Sold(b) // among the neighbour's from tomorrow
						g.Snd.Play("tien")
						if q, ok := g.Top().(*bench); ok {
							q.load(g)
						}
					})
					return ""
				}})
		}
		return o
	}
}

// machines are the smith's third trade.
func machines(g *Game) (o []offer) {
	for _, m := range g.DB.Machines {
		ore, pic := g.DB.Items[m.Ore], g.A.S("p/"+m.ID)
		q := offer{icon: pic, pic: pic, name: m.Name, desc: m.Desc, cost: m.Cost, verb: "Đặt làm", needs: []need{{g.A.Item(ore), ore.Name, g.S.Stock(m.Ore), m.N}},
			done: "Xong. Lát nữa {toi} cho người chở xuống, đặt tận trong chuồng.", do: func() string {
				why := g.S.Install(m)
				if why == "" {
					g.W.Fit()
				}
				return why
			}}
		if g.S.Owns(m.ID) {
			q.note, q.cost, q.needs, q.verb, q.do = "đã có", 0, nil, "", nil
		}
		o = append(o, q)
	}
	return o
}

var (
	henYard = []benchTab{{name: "Gà vịt", list: beasts("ga", "vit"), shelf: []string{"trung", "trung_vit", "cam_ga"}}, {name: "Đồ dùng", list: goods("cam_ga", "thuoc_thu_y")}, {name: "Bán bớt", list: sales("chuong_ga")}}
	cattle  = []benchTab{{name: "Gia súc", list: beasts("bo", "de", "cuu", "trau"), shelf: []string{"sua_bo", "len_cuu", "pho_mai", "sua_de", "co_kho"}}, {name: "Đồ dùng", list: goods("bo_co", "ban_chai", "binh_sua", "keo_xen", "thuoc_thu_y", "thuoc_giong")}, {name: "Bán bớt", list: sales("chuong_bo")}}
	apiary  = []benchTab{{name: "Nuôi ong", list: goods("thung_ong", "mat_ong"), shelf: []string{"mat_ong", "mat_cuc", "mat_hong", "mat_huong_duong"}}}
	silk    = []benchTab{{name: "Nuôi tằm", list: goods("nong_tre", "trung_tam"), shelf: []string{"lua", "ken_tam", "len_cuon", "lua"}}}
)

// dealer is a counter with animals: it opens on the first tab, or the keeper chats.
func dealer(tabs []benchTab, first string) func(g *Game, p *data.Person, hi string, chat, end func()) {
	return func(g *Game, p *data.Person, hi string, chat, end func()) {
		g.Ask(p, "", hi, []string{first, "Nói chuyện chút", "Để sau"}, func(i int) {
			switch i {
			case 0:
				g.S.Greet(p)
				g.Push(newBench(g, p, hi, end, 0, tabs...))
			case 1:
				chat()
			default:
				end()
			}
		})
	}
}

func init() {
	trades["trai_ga"] = dealer(henYard, "Xem gà vịt")
	trades["trai_bo"] = dealer(cattle, "Xem gia súc")
	trades["nha_ong"] = dealer(apiary, "Hỏi chuyện nuôi ong")
	trades["nha_det"] = dealer(silk, "Hỏi chuyện nuôi tằm")
}

// ---- hives and silkworms

// hive is the bee-house before the player, if there is one.
func (g *Game) hive(m *world.Map, x, y float64) hint {
	if m.ID != "nong_trai" {
		return hint{}
	}
	for i := range g.S.Hives {
		hx, hy := world.HiveAt(m, i)
		if math.Abs(float64(hx)-x) > 12 || math.Abs(float64(hy)-4-y) > 13 {
			continue
		}
		h := &g.S.Hives[i]
		return hint{key: BOk, text: map[bool]string{true: "Lấy mật", false: "Xem tổ ong"}[h.Ready > 0], x: float64(hx), y: float64(hy - 34), do: func() {
			if h.Ready == 0 {
				g.Note(map[bool]string{true: "Mùa đông, đàn ong ngủ.", false: "Đàn ong đang bận. Vài hôm nữa mới có mật."}[g.S.Season() == 3], g.A.S("v/to_ong"))
				return
			}
			st, ok := g.S.Honey(i)
			it := g.itemOf(st)
			if !ok {
				g.Snd.Play("sai")
				g.Note("Túi đồ đầy rồi.", g.A.Item(it))
				return
			}
			g.Snd.Play("hai")
			w := g.walker()
			w.lift, w.liftT = g.A.Item(it), 40
			g.Note(fmt.Sprintf("+%d %s", st.N, it.Name), g.A.Item(it))
		}}
	}
	return hint{}
}

// swarmFX is the coming and going of bees round their houses.
func (g *Game) swarmFX(m *world.Map, cx, cy int, add func(int, func())) {
	s := g.S
	if m.ID != "nong_trai" {
		return
	}
	home := s.Season() == 3 || s.Wet() || s.Clock() > 18*60 // the bees are; the honey is there all the same
	for i := range s.Hives {
		hx, hy := world.HiveAt(m, i)
		add(hy+1, func() {
			for k := range 4 {
				if home {
					break
				}
				t := float64(g.T)/23 + float64(k)*1.7 + float64(i)
				x, y := hx-cx+int(15*math.Sin(t)), hy-cy-12+int(9*math.Sin(t*1.6+1))
				g.View.Fill(x, y, 2, 1, gfx.RGB(0xf4c02c))
				g.View.Fill(x+1, y, 1, 1, dark)
				if g.T/2%2 == 0 {
					g.View.Fill(x, y-1, 1, 1, white)
				}
			}
			if s.Hives[i].Ready > 0 {
				x, y := hx-8-cx, hy-31-cy+int(1.5*math.Sin(float64(g.T)/12))
				g.View.Draw(g.A.S("u/b_cham"), x, y)
				g.View.Fill(x+2, y+2, 10, 7, white)
				jar := g.A.Small(g.A.Item(g.DB.Items[s.Hives[i].Kind]), 8)
				g.View.Draw(jar, x+7-jar.W/2, y+2)
			}
		})
	}
}

// tray finds which of the silkworm trays a piece of furniture is.
func (g *Game) tray(piece int) int {
	n := 0
	for i := range piece {
		if g.S.Rooms[i].ID == "nong_tam" {
			n++
		}
	}
	return n
}

// trayPic is the name of its picture: empty, eggs, worms or cocoons.
func (g *Game) trayPic(piece int) string {
	n := "p/nong_tam"
	if i := g.tray(piece); i < len(g.S.Trays) {
		if k := g.S.Trays[i].Stage(); k > 0 {
			n += fmt.Sprint(k)
		}
	}
	return n
}

func (g *Game) trayHint(piece int, h hint) hint {
	i := g.tray(piece)
	if i >= len(g.S.Trays) {
		return h
	}
	t := &g.S.Trays[i]
	h.text = [4]string{"Rải trứng tằm", "Xem nong tằm", "Cho tằm ăn", "Gỡ kén"}[t.Stage()]
	if t.Stage() == 2 && t.Fed {
		h.text = "Xem nong tằm"
	}
	h.do = func() {
		if t.Stage() == 1 || t.Stage() == 2 && t.Fed {
			g.Tell(fmt.Sprintf("%s Còn chừng %d ngày nữa là có kén.", map[bool]string{true: "Tằm nằm im, no căng.", false: "Trứng nhỏ như hạt vừng, chưa đứa nào chui ra."}[t.Stage() == 2], t.Left()), nil)
			return
		}
		word, ok := g.S.TrayWork(i)
		g.Snd.Play(map[bool]string{true: "gieo", false: "sai"}[ok])
		g.Note(word, g.A.S(g.trayPic(piece)))
	}
	return h
}
