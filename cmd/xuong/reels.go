package main

import (
	"fmt"
	"heomay/internal/bot"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"heomay/internal/world"
	"log"
	"math"
	"math/rand/v2"
	"slices"
)

// reels are the scenes of the trailer in their order. Together they are as long as the tune in trailer.txt, whose sections
// follow them bar by bar.
var reels = []reel{
	{"thu", 4, -2, oldLetter}, {"xe", 2, -2, homeward}, {"co", 2, 0, stones}, {"cuoc", 5, -1, toil}, {"ten", 2, 3, name},
	{"mua", 4, 0, road}, {"vat", 2, 0, greet}, {"ham", 1, 0, mine}, {"ca", 1, 0, fish}, {"mat", 3, 1, faces},
	{"hoi", 4, 2, fairs}, {"thuong", 4, -2, love}, {"nam", 4, 0, vintages}, {"tay", 2, 1, vote}, {"la", 3, 0, odd},
	{"tet", 4, 2, homecoming}, {"het", 3, 1, last},
}

// oldLetter: a rainy night in the city, and one line on a sheet of paper.
func oldLetter(t *trailer) {
	l := t.painted("thu_ong")
	t.ear.Ambient("mua_nha")
	t.near = 4
	t.say(1.4, 7.4, "Thư ông để lại chỉ có một dòng.").y = 70
	q := t.say(8, 15.6, "“Ruộng vẫn ở đó.\nLúc nào muốn về thì về.”")
	q.his, q.y = true, 70
	t.roll(16, func(k float64) {
		e := smooth(k)
		t.light = min(1, t.b()/2.4)
		t.still(l, 14, between(214, 196, e), between(78, 160, e), between(1.02, 1.42, e))
	})
}

// homeward: everybody leaves for the city, one bus goes the other way.
func homeward(t *trailer) {
	l := t.painted("xe_do")
	t.ear.Ambient("gio_nhe")
	t.near = 4
	t.say(.8, 7.7, "Ông ơi, cháu về rồi.")
	t.roll(8, func(k float64) {
		t.still(l, 8, between(150, 215, k), 116, between(1.3, 1.22, k))
	})
}

const farmY = 366 // the middle of the farm as the trailer sees it: the roof of the house above, the field below

// stones: the field is there. One only does not see it.
func stones(t *trailer) {
	l := t.painted("nha_hoang")
	t.ear.Ambient("gio")
	t.ear.Play("trong_hoi")
	t.say(.3, 3.9, "Ruộng vẫn ở đó thật.")
	t.roll(4, func(k float64) { t.still(l, 12, between(170, 190, k), between(118, 124, k), between(1.12, 1.2, k)) })
	g := t.farm(true).G
	g.S.Day, g.S.Min, g.S.Weather = 0, 9*60, "nang"
	g.S.Count["nha"] = 0
	g.W.Place("nong_trai", "")
	g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = 26*16, 23.2*16, world.Down
	g.W.Morning()
	t.say(4.3, 7.9, "Nằm dưới đống đá.")
	t.roll(8, func(k float64) {
		g.T++
		g.W.Step(false)
		t.wide(g.Wide("nong_trai", scene.Take{Net: "ngac"}), 512, farmY, 2)
	})
}

// wide shows a whole map from above.
func (t *trailer) wide(m *gfx.Image, x, y, k float64) { t.lens(m, x-sw/k/2, y-sh/k/2, k) }

// toil is years of work in ten seconds, seen from one place: stones go, rows of soil come, the seasons pass over them, and
// what the farm has earned is built at night, while it is dark.
func toil(t *trailer) {
	g := t.farm(false).G
	s := g.S
	s.Day, s.Min, s.Weather, s.Count["nha"] = 6, 9*60, "nang", 0
	r := rand.New(rand.NewPCG(3, 5))
	me := &g.W.Me
	g.W.Place("nong_trai", "")
	g.W.Morning()

	type job struct{ x, y, at int } // at a frame
	var clear, till []job
	for y := range sim.FieldH {
		for x := range sim.FieldW {
			if s.Tiles[y*sim.FieldW+x].K != sim.Bare {
				clear = append(clear, job{x, y, 4 + int(2.3*(float64(y)*3+r.Float64()*16))})
			}
		}
	}
	for i := range sim.FieldH * sim.FieldW {
		if x, y := i%sim.FieldW, i/sim.FieldW; x%5 < 4 && x < sim.FieldW-1 && y%4 < 3 {
			till = append(till, job{x, y, 150 + y/4*13 + x/5*6 + (y%4*4+x%5)*2 + r.IntN(6)})
		}
	}
	beds := [3][]string{{"cu_cai", "dau_tay", "bap_cai", "cuc_hoa_mi"}, {"ca_chua", "huong_duong", "ca_tim", "bi_do"}, {"lua_nep", "van_tho", "lua_nep", "ot_chuong", "lua_nep", "hong_do"}}
	plant := func(se, from, days int) { // what stands on the field at this frame
		for _, q := range till {
			p := &s.Tiles[q.y*sim.FieldW+q.x]
			if t.n < q.at {
				continue
			}
			*p = sim.Tile{K: sim.Tilled, Wet: (t.n-q.at)%90 > 12}
			c := t.db.Crops[beds[se][(q.x/5+q.y/4*3)%len(beds[se])]]
			if age := (t.n - max(from, q.at+26)) * c.Days / days; age >= 0 {
				p.Crop, p.Age = c.ID, min(age, c.Days)
				p.Ripe = p.Age >= c.Days
			}
		}
	}
	build := func(l ...string) {
		for _, p := range t.db.Projects {
			if slices.Contains(l, p.ID) {
				s.Raise(p)
			}
		}
	}
	days := []struct {
		from, to float64 // beats
		day      int
		dusk     func()
	}{
		{0, 4, 6, nil},
		{4, 8, 16, func() { herd(g, "ga", 3); herd(g, "cho", 1) }},
		{8, 14, 40, func() {
			build("nha2", "chuong_ga_lon", "guong", "chuong_bo_lon", "chuong_ngua")
			herd(g, "bo", 3)
			herd(g, "cuu", 2)
		}},
		{14, 20.1, 74, func() {
			build("nha3", "nha_kinh")
			herd(g, "ngua", 1)
			herd(g, "de", 1)
		}},
	}
	now := 0
	hours := func() int { // the light: a long day, a short night
		d := days[now]
		k := (t.b() - d.from) / (d.to - d.from)
		switch {
		case k < .1 && now > 0:
			return int(between(5*60, 6*60+50, k/.1))
		case k > .86 && now < len(days)-1:
			return int(between(17*60+20, 21*60, (k-.86)/.14))
		}
		return int(between(6*60+50, 17*60+20, max(0, min(1, (k-.1)/.76))))
	}
	t.say(.6, 7.2, "Cháu cuốc lại từng ô.")
	t.say(13.2, 19.7, "Đất tơi rồi, ông.")
	var puffs []job
	last, tool := job{12, 0, 0}, "cuoc"
	t.roll(20, func(float64) {
		if now+1 < len(days) && t.b() >= days[now+1].from {
			now++
			days[now].dusk()
			s.Day = days[now].day
			g.W.Morning()
		}
		for _, q := range clear {
			if q.at == t.n {
				p := &s.Tiles[q.y*sim.FieldW+q.x]
				if last, tool = q, p.Needs(); tool == "liem" {
					tool = "cuoc"
				}
				p.K = sim.Bare
				puffs = append(puffs, job{(sim.FieldX+q.x)*16 + 8, (sim.FieldY+q.y)*16 + 10, t.n})
			}
		}
		for _, q := range till {
			if q.at == t.n {
				last, tool = q, "cuoc"
			}
		}
		from := int(days[now].from * beat)
		switch now {
		case 0, 1:
			plant(0, 200, 90)
		case 2:
			plant(1, from-40, 150)
		default:
			plant(2, from-90, 150)
		}
		if t.n > 330 { // the watering can, once everything grows
			last, tool = till[(t.n/9*37)%len(till)], "tuoi"
		}
		g.T++
		g.W.Step(false)
		me.Map, me.Go = "nong_trai", false
		me.X, me.Y, me.Dir = float64((sim.FieldX+last.x)*16-6), float64((sim.FieldY+last.y)*16+12), world.Right
		pose := 3 + t.n/5%2
		if tool == "tuoi" {
			pose = 4
		}
		switch {
		case t.n < 190 && t.n%10 == 0:
			t.ear.Play([]string{"da", "riu", "cuoc"}[t.n/10%3])
		case t.n >= 190 && t.n < 330 && t.n%9 == 0:
			t.ear.Play("cuoc")
		case t.n >= 330 && t.n%18 == 0:
			t.ear.Play("tuoi")
		}
		o := g.Wide("nong_trai", scene.Take{Pose: pose, Tool: tool, Clock: hours()})
		for _, q := range puffs {
			if a := t.n - q.at; a < 12 {
				for i := range 5 {
					f := float64(i)*1.257 + float64(q.x)
					o.Oval(q.x+int(math.Cos(f)*float64(3+a)), q.y-a/2+int(math.Sin(f)*float64(2+a/2)), 4-a/4, 3-a/5, gfx.RGB(0xf4e8cc), uint32(210-a*16))
				}
			}
		}
		t.wide(o, 512, farmY, 2)
	})
}

// herd gives the farm animals that are fond of their master; the first young of them are still small.
func herd(g *scene.Game, kind string, n int, young ...int) {
	k := g.DB.Kinds[kind]
	for i := range n {
		q := g.S.Join(kind, k.CoatL[i%len(k.CoatL)], k.Names[i%len(k.Names)], k.Grow+5)
		q.Pts, q.Out = 950, true
		if len(young) > 0 && i < young[0] {
			q.Age = k.Grow / 3
		}
	}
}

// name: the wind that the village is called after.
func name(t *trailer) {
	g := t.farm(false).G
	g.Peek("logo")
	l := t.painted("tua_2")
	t.ear.Play("trong_hoi")
	t.ear.Play("chuong_dinh")
	t.roll(8, func(k float64) {
		t.white = max(0, 1-float64(t.n)/16)
		g.T++
		g.Draw()
		t.still(l, 12, between(172, 180, k), between(112, 104, k), between(1.14, 1.02, smooth(k)))
		drop := 1 - min(1, float64(t.n)/11)
		t.sign(g.UI, -24-420*drop*drop)
	})
}

// sign shows the name of the game on its leaf, larger than the game itself does.
func (t *trailer) sign(ui *gfx.Image, dy float64) {
	const k = 4
	for y := range sh {
		j := int((float64(y) - dy) / k)
		if j < 0 || j > 100 {
			continue
		}
		row := t.pic.Pix[y*sw : y*sw+sw]
		for x := range row {
			if c := ui.Pix[j*640+min(639, max(0, 320+(x-sw/2)/k))]; c>>24 > 0 {
				row[x] = gfx.Mix(row[x], c|0xff000000, c>>24)
			}
		}
	}
}

// road: one way through the village, and a season for every bar. He walks into each of them.
func road(t *trailer) {
	const speed = 1.35
	var l [4]*scene.Game
	for i := range l {
		g := t.farm(i == 0).G
		g.S.Day, g.S.Min, g.S.Weather = [4]int{10, 41, 70, 98}[i], 10*60, [4]string{"nang", "nang", "nang", "tuyet"}[i]
		herd(g, "cho", 1, 1-i/2)
		g.W.Place("lang_giua", "")
		g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = 21*16, 31.7*16, world.Right
		g.W.Morning()
		for range 260 {
			g.W.Step(false)
		}
		for _, a := range g.W.Herd {
			if a.B != nil && a.K.ID == "cho" {
				g.W.Follow(a)
			}
		}
		l[i] = g
	}
	t.ear.Ambient("chim")
	t.near = 2
	t.say(1, 14.6, "Một con đường, bốn mùa.")
	const pass = 17 // frames before and after the bar in which one season gives way to the next
	old := gfx.New(sw, sh)
	t.roll(16, func(k float64) {
		at := func(i int) {
			me := &l[i].W.Me
			l[i].Film(scene.Take{X: me.X + 26, Y: me.Y, Z: between(4.1, 4.4, k)})
			t.see(l[i], false)
		}
		for _, g := range l {
			me := &g.W.Me
			me.Go, me.Dir = true, world.Right
			me.X += speed
			me.Walk += speed
			g.T++
			g.W.Step(false)
		}
		if t.n%24 == 0 {
			t.ear.Play("dat")
		}
		i := t.n / bar
		d := t.n - (i+1)*bar // to the next one
		if d < -pass {
			d = t.n - i*bar
			i--
		}
		if i < 0 || i > 2 || d >= pass {
			at(max(0, min(3, i+1)))
			return
		}
		at(i)
		copy(old.Pix, t.pic.Pix)
		at(i + 1)
		x := int(sw * (.5 - .5*float64(d)/pass))
		for y := range sh {
			copy(t.pic.Pix[y*sw:y*sw+max(0, min(sw, x))], old.Pix[y*sw:])
			for q := range 14 { // a gust along the edge
				if p := x + q - 7; p >= 0 && p < sw {
					t.pic.Pix[y*sw+p] = gfx.Mix(t.pic.Pix[y*sw+p], gfx.RGB(0xffffff), uint32(150-20*max(q-7, 7-q)))
				}
			}
		}
	})
}

// greet: those he has been good to come running, and bring their young.
func greet(t *trailer) {
	g := t.farm(true).G
	g.S.Day, g.S.Min, g.S.Weather = 12, 9*60, "nang"
	herd(g, "bo", 3, 1)
	herd(g, "cuu", 3, 1)
	herd(g, "de", 2, 1)
	herd(g, "cho", 1, 1)
	g.W.Place("nong_trai", "")
	me := &g.W.Me
	me.X, me.Y, me.Dir = 878, 552, world.Down
	g.W.Morning()
	t.say(1.2, 7.7, "Thân rồi, con nào cũng chạy ra đón.")
	t.roll(8, func(k float64) {
		g.T++
		if me.Go = t.n < 58; me.Go {
			me.Y += 1.45
			me.Walk += 1.45
		}
		g.W.Step(false)
		switch t.n {
		case 40, 150:
			t.ear.Play("bo")
		case 75, 195:
			t.ear.Play("cuu")
		case 110:
			t.ear.Play("de")
		}
		g.Film(scene.Take{X: 878, Y: between(604, 628, smooth(k*1.6)), Z: between(4.8, 6, smooth(k*1.3))})
		t.see(g, false)
	})
}

// mine: under the ice of the lake.
func mine(t *trailer) {
	b := t.farm(true)
	g := b.G
	g.S.Day = 98
	g.S.Tools["bua"], g.S.Tools["riu"] = 2, 2
	g.W.Enter(g.S.Descend("mo_ho", 14))
	g.Peek("play")
	t.say(.2, 3.95, "Dưới hồ có hầm, sâu 255 tầng.")
	at := false
	b.Frame = func() {
		at = at || !g.Look().Ready // the first blow
		if at && t.n < t.long {
			g.Draw()
			t.see(g, false)
			t.put()
		}
	}
	for i := 0; t.n < t.long && i < 9; i++ {
		b.Break(func(item string) bool { return item != "" || i > 0 }, 0)
		if i > 0 {
			g.W.Enter(g.S.Descend("mo_ho", 14+i))
		}
	}
}

// fish: the line sings, and it is not clear who is pulling whom.
func fish(t *trailer) {
	b := t.farm(true)
	g := b.G
	s := g.S
	s.Add("can_cau", 1, 0)
	s.Tools["can_cau"] = 1
	s.Day, s.Min, s.Weather = 12, 9*60, "nang"
	g.Peek("play")
	g.W.Place("ben_thuyen", "mui_cau")
	g.W.Morning()
	t.say(.2, 3.95, "Cá ở đây khỏe hơn cháu.")
	pull := 0
	b.Frame = func() {
		if g.Look().Rod == "keo" {
			pull++
		}
		if pull > 58 && t.n < t.long {
			g.Draw()
			for _, q := range [4][4]int{{0, 0, 180, 56}, {520, 0, 120, 38}, {0, 325, 150, 35}, {150, 340, 490, 20}} { // the boards of every day
				g.UI.Fill(q[0], q[1], q[2], q[3], 0)
			}
			t.see(g, true)
			t.put()
		}
	}
	for t.n < t.long {
		b.Cast(70)
	}
}

// faces: the whole village on one wall, and then somebody tells a joke.
func faces(t *trailer) {
	const cols, rows, w, h = 15, 8, 168, 184
	n := len(t.db.Folk)
	if n+1 != cols*rows {
		log.Fatal("the wall has another number of places than the village people: ", n)
	}
	order := slices.Clone(t.db.Folk)
	r := rand.New(rand.NewPCG(4, 4))
	r.Shuffle(n, func(i, j int) { order[i], order[j] = order[j], order[i] })
	const mid, me = 3*cols + 7, cols*rows - 1 - 6 // in the middle; and where he has a place himself
	first := slices.IndexFunc(order, func(p *data.Person) bool { return p.ID == "man" })
	order[mid], order[first] = order[first], order[mid]
	order = slices.Insert(order, me, nil)
	tint := [6]uint32{0xf4d9a0, 0xbfe0c4, 0xf6c3b0, 0xb9d8ec, 0xe2c8ea, 0xf2e6b4}
	wall := gfx.New(cols*w, rows*h)
	put := func(i int, mood string) {
		p, x, y := order[i], i%cols*w, i/cols*h
		wall.Fill(x, y, w, h, gfx.RGB(tint[(i%cols+i/cols*2)%6]))
		if p == nil {
			s, _ := t.art.MeAs(world.Down, 0, 0, map[bool]string{true: "vui"}[mood != ""])
			s = t.art.Twice(t.art.Twice(s))
			wall.Draw(s, x+w/2-s.W/2, y+h-s.H+22)
		} else if s := t.art.Face(p.ID, mood); hidden(p) {
			wall.DrawTint(s, x, y+h-s.H, gfx.RGB(0x3a2a48), 255)
		} else {
			wall.Draw(s, x, y+h-s.H)
		}
		wall.Fill(x, y, w, 3, night)
		wall.Fill(x, y, 3, h, night)
	}
	for i := range order {
		put(i, "")
	}
	laughs := make([]bool, len(order))
	t.say(1, 6.4, "Làng mình đông lắm.")
	t.say(7, 11.8, "Không ai giống ai.")
	const cx, cy = float64(mid%cols*w + w/2), float64(mid/cols*h + h/2)
	t.roll(12, func(k float64) {
		e := smooth(min(1, k*1.25))
		z := 5.2 * math.Pow(sw/float64(cols*w)/5.2, e)
		if d := (t.b() - 8) * 700; d > 0 {
			for i := range order {
				if x, y := float64(i%cols*w+w/2)-cx, float64(i/cols*h+h/2)-cy; !laughs[i] && math.Hypot(x, y) < d {
					laughs[i] = true
					put(i, "cuoi")
				}
			}
		}
		if t.n == 8*beat {
			t.near = 2.5
			t.ear.Play("reo")
		}
		x, y := between(cx, cols*w/2, e), between(cy-10, float64(rows*h)/2, e)
		t.lens(wall, x-sw/z/2, y-sh/z/2, z)
	})
}

// hidden are those one should meet in the game and not here: the little folk, and who comes by boat.
func hidden(p *data.Person) bool {
	return p.Tiny() || slices.Contains([]string{"bay_beo", "khoi_", "ba_bac", "tavi_", "sau_cat", "ut_", "cuoi_", "ba_nui"}, p.ID)
}

// contest opens the game of a feast and lets it run unseen for some frames; lazy = he does not know what to press.
func (t *trailer) contest(b *bot.Bot, id string, unseen int, lazy bool) (step func()) {
	g := b.G
	step = func() {
		var k scene.Btn
		if !lazy {
			k, _ = g.Help()
		}
		b.Lean(k, 1)
		g.Draw()
	}
	if id == "dua" {
		g.S.Hold("dua_ngua", "", "", false)
		g.W.Morning()
		g.Peek("race:2")
	} else {
		q := g.S.Hold(id, "", "", false)
		g.W.Morning()
		g.W.Place(q.Map, "")
		g.W.Me.X, g.W.Me.Y, g.W.Me.Dir = q.X, q.Y+34, world.Up
		g.Peek("contest:" + id)
	}
	for range unseen {
		step()
	}
	t.hush()
	return step
}

// fairs: twenty feasts a year.
func fairs(t *trailer) {
	b := t.farm(true)
	t.near = 2
	t.say(.6, 7.6, "Hội nào cháu cũng đi.")
	t.say(9, 15.7, "Toàn thua, mà vui.")
	for i, q := range []struct {
		id     string
		unseen int
		lazy   bool
		y, k   float64
	}{{"nam_moi", 420, false, 0, 1.29}, {"xuong_dong", 420, false, 0, 1.2}, {"dua_thuyen", 520, false, 0, 1.2}, {"mua_roi", 640, false, 0, 1.2},
		{"dua", 420, true, 0, 1.2}, {"hoi_boi", 640, true, 0, 1.2}, {"nem_tuyet", 420, true, 180, 1.2}} {
		step := t.contest(b, q.id, q.unseen, q.lazy)
		t.roll(float64(i+1)*2, func(float64) {
			step()
			t.see(b.G, true)
			t.crop((sw-sw/q.k)/2, q.y, q.k) // without the row of keys at its foot
		})
	}
	g := b.G
	q := g.S.Hold("lua_trai", "", "", false)
	g.S.Min = 19*60 + 30
	g.W.Morning()
	t.play(g, "canh lang_giua "+spot(q.X, q.Y+20), "gio 1930", "ta "+spot(q.X, q.Y+36)+" xuong", "quanh", "sang", "vui_ca_lang", "cho 40", "vui_ca_lang", "cho 300")
	t.ear.Play("vo_tay")
	t.ear.Play("reo")
	t.roll(16, func(float64) {
		g.Update(scene.Input{})
		g.Draw()
		t.see(g, false)
	})
}

// spot writes a place as the scenes want it, in tiles.
func spot(x, y float64) string { return fmt.Sprintf("%.1f %.1f", x/16, y/16) }

// play puts a scene of the trailer's own on the stage and waits until its curtain is up.
func (t *trailer) play(g *scene.Game, l ...string) {
	g.DB.Cuts["trailer"] = l
	g.Peek("cut:trailer::")
	for range 40 {
		g.Update(scene.Input{})
	}
	t.hush()
}

// love: three pictures that need few words.
func love(t *trailer) {
	g := t.farm(true).G
	s := g.S
	stage := func(float64) {
		g.Update(scene.Input{})
		g.Draw()
		t.see(g, false)
		t.light = min(1, t.b())
	}
	t.say(2, 7.7, "Cháu có người thương rồi.")
	s.Day, s.Min = 53, 20*60+30
	g.W.Morning()
	g.T = 3740 // at this hour no rocket bursts just over the two of them
	t.play(g, "canh ben_thuyen 37 37.6", "gio 1910", "ta 36.3 40 xuong", "dat yen 37.9 40 xuong", "sang", "phao 900", "tieng phao", "cho 60", "tieng phao", "cho 60", "bong yen tim", "tieng phao", "cho 60", "tieng phao", "cho 400")
	t.roll(8, stage)
	s.Day, s.Min = 73, 9*60
	g.W.Morning()
	t.play(g, "canh dinh_lang 13 8.4", "gan", "gio 900", "ao ta cuoi", "ta khach+-0.8,0.2 xuong", "dat yen khach+0.8,0.2 xuong", "ao yen cuoi", "dat ong_thuan quay+0,0.4 xuong", "dat ba_hoa quay+2.4,0.6 xuong", "hang 6", "sang", "roi hoa", "tieng chuong", "vui_ca_lang", "cho 45", "vui_ca_lang", "cho 300")
	t.roll(12, stage)
	t.say(12.4, 15.9, "Ông có chắt rồi.")
	at := family(g, 75)
	at("", 380, 138, world.Up)
	at("yen", 402, 139, world.Left)
	at("con", 428, 156, world.Down)
	t.roll(16, func(k float64) {
		g.T++
		g.Film(scene.Take{X: 392, Y: 136, Z: between(5.6, 6.6, smooth(k))})
		t.see(g, false)
	})
}

// family is an evening at home some years later: the wife, a child, a baby in its cradle. at puts one of them somewhere,
// "" is himself.
func family(g *scene.Game, day int) (at func(id string, x, y float64, d world.Dir)) {
	s := g.S
	for _, p := range g.DB.Projects {
		if slices.Contains([]string{"nha2", "nha3", "nha4"}, p.ID) {
			s.Raise(p)
		}
	}
	s.Day, s.Min, s.Weather = 2*sim.YearDays+day, 18*60+40, "nang"
	s.Wife = &sim.Wife{ID: "yen", Day: s.Day - 300, Mood: 95}
	s.Rel("yen").Met, s.Rel("yen").Pts = true, 1000
	s.Kids = nil
	for i, n := range []int{230, 30} {
		s.Kids = append(s.Kids, &sim.Kid{Name: [2]string{"Thóc", "Na"}[i], Girl: i == 1, Mum: "yen", Born: s.Day - n, Seen: 3})
	}
	g.Farm(s)
	g.W.Place(s.House(), "")
	g.W.Morning()
	g.Peek("play")
	return func(id string, x, y float64, d world.Dir) {
		if id == "" {
			g.W.Me.X, g.W.Me.Y, g.W.Me.Dir, g.W.Me.Go = x, y, d, false
			return
		}
		for _, a := range g.W.Folk {
			if a.P.ID == id || a.P.Kind == id {
				a.Map, a.X, a.Y, a.Dir, a.Go, a.Away = g.W.Me.Map, x, y, d, false, false
				return
			}
		}
		log.Fatal("nobody at home: ", id)
	}
}

// vintages: the same street, and no year like the other.
func vintages(t *trailer) {
	g := t.farm(true).G
	s := g.S
	const year = sim.YearDays
	t.near = 4
	for i, q := range []struct {
		day   int
		clock int
		sky   string
		air   string
		is    string
		words string
	}{
		{44, 10 * 60, "nang", "ve", "han", "Có năm hạn."},
		{40, 10 * 60, "mua", "mua", "mua_dam", "Có năm mưa dầm."},
		{71, 7 * 60, "nang", "gio", "suong_mu", "Có năm sương mù."},
		{12, 10 * 60, "nang", "chim", "duoc_hoa", "Có năm hoa nở khắp làng."},
	} {
		t.ear.Ambient(q.air)
		s.Day = year + q.day
		s.SetYear(q.is)
		s.Count["uot"] = 0
		if q.sky == "mua" {
			s.Count["uot"] = s.Day
		}
		s.Min, s.Weather = float64(q.clock), q.sky
		g.Peek("play")
		g.W.Place("xom_tren", "")
		me := &g.W.Me
		me.X, me.Y, me.Dir = 200+float64(i)*146, 19.8*16, world.Right
		g.W.Morning()
		for range 240 {
			g.W.Step(false)
		}
		t.say(float64(i*4)+.2, float64(i*4)+3.9, q.words)
		t.roll(float64(i+1)*4, func(k float64) {
			g.T++
			g.W.Step(false)
			me.Go = true
			me.X += 1.2
			me.Walk += 1.2
			g.Film(scene.Take{X: me.X + 10, Y: me.Y, Z: 4.4})
			t.see(g, false)
		})
	}
}

// vote: what is hard is settled with raised hands.
func vote(t *trailer) {
	g := t.farm(true).G
	s := g.S
	s.Day, s.Min = 4*sim.YearDays-1, 19*60
	s.SetMotions("den_ngo", "nuoi_meo")
	g.W.Morning()
	t.play(g, "canh dinh_lang 13 9.6", "gio 1930", "ta 13 12.6 len", "dat ong_thuan 13 7.9 xuong", "dat ba_hoa 11.2 8.1 phai", "dat ong_hao 15.6 8.4 xuong", "hang 7 4 bac_nho ba_dong thay_nghien chu_xoan chu_tram mo_ ong_nghe ong_roi man nep nhep ri", "sang", "cho 30", "gio_tay", "cho 400")
	t.near = 2
	t.say(.5, 7.7, "Chuyện gì khó thì cả làng giơ tay.")
	t.roll(8, func(k float64) {
		g.Update(scene.Input{})
		g.Draw()
		t.see(g, false)
	})
}

// odd: things happen in that village. The pictures nearly get clear, and then the light goes out.
func odd(t *trailer) {
	t.say(.5, 7.6, "Có mấy chuyện lạ lắm.")
	small := gfx.New(1, 1)
	t.ear.Ambient("bao")
	t.ear.Play("sam")
	for i, n := range []string{"bao", "ho_ly", "trom", "hu_bau"} {
		l := t.painted(n)
		t.roll(float64(i+1)*2, func(k float64) {
			s := l[t.n/8%len(l)]
			w := []int{10, 13, 16, 20}[i] + int(k*5)
			if small.W != w {
				small = gfx.New(w, w*9/16+1)
			}
			q := float64(w) / float64(s.W)
			stretch(small, s, 0, float64(s.H)/2-float64(small.H)/q/2, q)
			t.lens(small, 0, 0, sw/float64(w))
		})
	}
	t.pic.Clear(0xff000000)
	c := t.say(9.2, 12, "Cháu không kể đâu.")
	c.y, c.bare = 127, true
	t.ear.Ambient("de")
	t.roll(12, func(float64) { t.pic.Clear(0xff000000) })
}

// homecoming: on the last evening of the year the dead are asked home.
func homecoming(t *trailer) {
	g := t.farm(true).G
	at := family(g, sim.YearDays-1)
	at("", 204, 106, world.Up)
	at("yen", 228, 107, world.Up)
	at("con", 250, 112, world.Up)
	t.ear.Play("chuong_dinh_xa")
	t.say(1.4, 7.8, "Tết này,")
	t.roll(8, func(k float64) {
		g.T++
		g.Film(scene.Take{X: 222, Y: between(104, 94, k), Z: between(5.2, 6, smooth(k))})
		t.see(g, false)
		t.light = min(1, t.b()/1.2)
	})
	s := g.S
	s.Hold("giao_thua", "", "", false)
	s.Min = 24*60 + 2
	g.W.Place("lang_giua", "")
	f, me := s.Feast(), &g.W.Me
	me.X, me.Y, me.Dir = f.X, f.Y+34, world.Up
	g.W.Morning()
	for range 120 {
		g.W.Step(false)
	}
	t.say(8.4, 15.4, "mời ông về.")
	t.roll(16, func(k float64) {
		g.T++
		g.W.Step(false)
		if t.n%23 == 0 {
			t.ear.Play("phao")
		}
		g.Film(scene.Take{X: f.X, Y: between(f.Y+20, f.Y, k), Z: between(4.6, 3.6, smooth(k)), Rockets: 3})
		t.see(g, false)
		t.light = min(1, (16-t.b())/.8)
	})
}

// last: the name once more, in spring.
func last(t *trailer) {
	g := t.farm(false).G
	g.Peek("logo")
	l := t.painted("tua_0")
	t.ear.Ambient("chim")
	t.roll(12, func(k float64) {
		g.T++
		g.Draw()
		t.still(l, 12, between(180, 176, k), between(100, 104, k), between(1.02, 1.08, smooth(k)))
		t.sign(g.UI, -24)
		t.light = min(1, t.b()/1.5) * min(1, (12-t.b())/2)
		if u := min(1, max(0, t.b()-1.5)); u > 0 {
			t.ink.Clear(0)
			p := scene.Pen{Image: t.ink, A: t.art}
			p.BigLeaf(t.ink.W/2, 74, "Chương một")
			t.lay(t.ink, nib, uint32(u*255))
		}
		if u := min(1, max(0, t.b()-3)); u > 0 {
			t.print("Windows và Mac", 1130, 800, 4, u)
			t.print("github.com/vule96/lang-heo-may", 1130, 910, 3, u)
		}
	})
}

// print writes a line around x, k screen pixels for one of its own.
func (t *trailer) print(s string, x, y, k int, u float64) {
	m := gfx.New(t.art.F.Width(s)*2+8, 48)
	m.Text(t.art.F, s, 4, 16, gfx.Style{Col: gfx.RGB(0xfff6dc), Outline: night, Big: true})
	for j := range m.H * k {
		for i := range m.W * k {
			if p := m.Pix[j/k*m.W+i/k]; p>>24 > 0 {
				o := (y+j)*sw + x - m.W*k/2 + i
				t.pic.Pix[o] = gfx.Mix(t.pic.Pix[o], p, uint32(u*255))
			}
		}
	}
}
