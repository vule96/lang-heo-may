// Xuong is the workshop: pictures of the game made without a window.
//
//	xuong anh out.png map=lang_giua spot=san2 day=35 at=1015 w=nang zoom=0 k=2 scene=play frames=5
//	xuong anh out.png scene=toan map=rung day=60                              the whole map
//	          suc=0 moi=90                                                                   strength left, tiredness
//	          tien=5000 xay=nha2+nha_kinh tho=guong bac=cuoc:3 ren=riu:2 dem=nha:1 ham=mo_thac:30 cat=tu   what the farm has come to
//	          nuoi=ga:5+bo:2+cho:1 non=bo:1 ra=1 tim=6 may=may_xot:1 ong=3 tam=2 trung=6   animals, young ones, all let out, their hearts
//	          om=1 doi=1 hon=3                                                               ill, hungry, days without a stroke
//	          di=phai:60+len:20                                                              walk before the picture is taken
//	          chuot=320,180                                                                  the mouse has been moved there
//	          luu=dir o=2                                                                    keep that farm as save 2
//	          phien=cho_dem sap=nep+gu can=bo_om quen=khuy                                   a market day of that kind, who sells, who needs, who comes
//	xuong phim out.mp4|out.png chang1 [khung=30]                              a film, or a contact sheet of every 30th frame
//	xuong trailer out.mp4 [canh=cuoc+hoi]                                     the trailer; with canh only these scenes are filmed again
//	xuong trailer out.png khung=30 [canh=cuoc] [cols=4] | hinh=200 canh=cuoc   a contact sheet of it, or one frame of a scene
//	xuong choi ngay=360 luong=6 seed=1 [tho=1] [giong=1] [lieu=1] [luu=dir o=2]          the bot farms for so many days; tho = he also mines, fishes, builds; giong = his animals have young; luu = keep the farm as save o
//	xuong nhac out.wav xuan 60 [chim]                                          a tune, with the air of a place
//	xuong tieng out.wav bo de_con gau_xa                                       noises, two seconds each
//	xuong luoi out.png scene=play day=0,30,60,90 map=nong_trai,rung ...   a contact sheet of every combination
package main

import (
	"cmp"
	"encoding/binary"
	"fmt"
	"heomay"
	"heomay/internal/audio"
	"heomay/internal/bot"
	"heomay/internal/data"
	"heomay/internal/gfx"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"log"
	"maps"
	"math"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	log.SetFlags(0)
	if len(os.Args) < 3 { // the first word says what to make
		log.Fatal("xuong anh|luoi out.png key=value ...")
	}
	if f := map[string]func(string, []string) error{"nhac": tune, "tieng": noise}[os.Args[1]]; f != nil {
		if err := f(os.Args[2], os.Args[3:]); err != nil {
			log.Fatal(err)
		}
		return
	}
	db, err := data.Load(heomay.FS)
	if err != nil {
		log.Fatal(err)
	}
	art, err := scene.LoadArt(heomay.FS)
	if err != nil {
		log.Fatal(err)
	}
	if os.Args[1] == "phim" {
		n := 0
		if len(os.Args) > 4 {
			fmt.Sscanf(os.Args[4], "khung=%d", &n)
		}
		f := newFilm(db, art, os.Args[2], n)
		films[os.Args[3]](f)
		f.finish()
		return
	}
	if os.Args[1] == "trailer" {
		m := map[string]string{}
		for _, a := range os.Args[3:] {
			k, v, _ := strings.Cut(a, "=")
			m[k] = v
		}
		letter(db, art, os.Args[2], m)
		return
	}
	if os.Args[1] == "canh" { // canh out.png scene... : every scene in three pictures, three scenes to a line
		var l []*gfx.Image
		small, names := 2, os.Args[3:]
		if names[0] == "to" { // canh out.png to scene...: two large pictures to a line
			small, names = 1, names[1:]
		}
		for _, n := range names {
			l = append(l, stage(db, art, n, small, 0)...)
		}
		save(os.Args[2], grid(l, small*(small+1)))
		return
	}
	if os.Args[1] == "dai" { // dai out.png 30 6 scene: a picture every thirty frames, six to a line
		every, _ := strconv.Atoi(os.Args[3])
		cols, _ := strconv.Atoi(os.Args[4])
		for _, a := range os.Args[6:] { // nam=han+hoa_thuan le=den_ngo: the farm on which it plays
			k, v, _ := strings.Cut(a, "=")
			home[k] = v
		}
		save(os.Args[2], grid(stage(db, art, os.Args[5], 1, every), cols))
		return
	}
	if os.Args[1] == "choi" {
		play(db, art, os.Args[2:])
		return
	}
	sets := []map[string]string{{}}
	for _, a := range os.Args[3:] {
		k, v, _ := strings.Cut(a, "=")
		var next []map[string]string
		vs := []string{v}
		if os.Args[1] == "luoi" && k != "scene" {
			vs = strings.Split(v, ",")
		}
		for _, m := range sets {
			for _, x := range vs {
				n := map[string]string{k: x}
				for a, b := range m {
					n[a] = b
				}
				next = append(next, n)
			}
		}
		sets = next
	}
	var shots []*gfx.Image
	for _, m := range sets {
		shots = append(shots, shot(db, art, m))
	}
	save(os.Args[2], grid(shots, num(sets[0], "cols", 2)))
}

func grid(shots []*gfx.Image, cols int) *gfx.Image {
	if len(shots) == 1 {
		return shots[0]
	}
	w, h := shots[0].W, shots[0].H
	o := gfx.New(w*cols, h*((len(shots)+cols-1)/cols))
	for i, s := range shots {
		o.Copy(s, -(i % cols * w), -(i / cols * h))
	}
	return o
}

func save(name string, o *gfx.Image) {
	f, err := os.Create(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := o.PNG(f); err != nil {
		log.Fatal(err)
	}
	fmt.Println(name, o.W, o.H)
}

func bits(v float32) uint32     { return math.Float32bits(v) }
func frombits(v uint32) float32 { return math.Float32frombits(v) }

func num(m map[string]string, k string, d int) int {
	if n, err := strconv.Atoi(m[k]); err == nil {
		return n
	}
	return d
}

func shot(db *data.DB, art *scene.Art, m map[string]string) *gfx.Image {
	dir, _ := os.MkdirTemp("", "xuong")
	defer os.RemoveAll(dir)
	g := scene.NewGame(db, art, scene.Mute{}, dir)
	s := sim.New(db, "Vũ", "Heo May", uint64(num(m, "seed", 7)))
	if m["tu"] != "" { // a farm that has been played: tu=dir, in its first slot
		old, err := sim.Load(db, m["tu"], num(m, "o", 1)-1)
		if err != nil {
			log.Fatal(err)
		}
		s = old
	}
	s.Day = num(m, "day", s.Day)
	at := num(m, "at", 900)
	s.Min = float64(at/100*60 + at%100)
	if v, ok := m["phien"]; ok { // a market day as it can be: phien=cho_dem sap=nep+gu can=mat_men quen=khuy
		l := func(k string) []string { return strings.FieldsFunc(m[k], func(r rune) bool { return r == '+' }) }
		s.SetMarket(v, l("sap"), l("can"), l("quen"))
	}
	if m["hoi_nam"] != "" { // a feast as it can be: hoi_nam=thi_bo.sua ghe=ba_nghiem hong=hong_xong lai=1
		s.Hold(m["hoi_nam"], m["ghe"], m["hong"], m["lai"] != "")
		if m["at"] != "" {
			s.Min = float64(at/100*60 + at%100)
		}
	}
	if m["w"] != "" {
		s.Weather = m["w"]
	}
	s.Count["mo_dau"] = 1
	for _, p := range db.Folk {
		if num(m, "met", 0) > 0 {
			s.Rel(p.ID).Met, s.Rel(p.ID).Pts = true, len(p.Name)*37%900
		}
	}
	if n := num(m, "o", 0) - len(s.Bag); n > 0 { // a bigger pack: o=40
		s.Bag = append(s.Bag, make([]sim.Stack, n)...)
	}
	if m["bag"] != "" {
		for _, i := range strings.Split(m["bag"], "+") {
			id, n, _ := strings.Cut(i, "*")
			k, _ := strconv.Atoi(n)
			s.Add(id, max(1, k), k%4)
		}
	}
	if m["cat"] != "" { // put the bag away: into the chest, the rack or the fridge
		to := map[string][]sim.Stack{"ruong": s.Chest, "gia": s.Rack, "tu": s.Fridge}[m["cat"]]
		for i, b := range s.Bag {
			s.TakeAt(i, b.N-s.Store(to, b.ID, b.N, b.Q))
		}
	}
	if m["field"] != "" {
		demoField(db, s)
	}
	pairs := func(k string, f func(id string, n int)) { // key=a:1+b:2
		for _, q := range strings.FieldsFunc(m[k], func(r rune) bool { return r == '+' }) {
			i := strings.LastIndex(q, ":")
			n, err := strconv.Atoi(q[i+1:])
			if err != nil {
				log.Fatal(k, ": ", q)
			}
			f(q[:i], n)
		}
	}
	s.Money = num(m, "tien", s.Money)
	s.Stam, s.Tired = num(m, "suc", s.Stam), num(m, "moi", s.Tired)
	pairs("dem", func(id string, n int) { s.Count[id] = n })
	pairs("bac", func(id string, n int) { s.Tools[id] = n })
	pairs("ren", func(id string, n int) { s.Order = &sim.Order{Tool: id, Tier: n, Day: s.Day} })
	pairs("ao", func(id string, n int) { s.Pond[id] = n })
	for _, id := range strings.Fields(strings.ReplaceAll(m["xay"], "+", " ")) {
		for _, p := range db.Projects {
			if p.ID == id {
				s.Raise(p)
			}
		}
	}
	herd := func(young bool) func(string, int) {
		return func(id string, n int) {
			k := db.Kinds[id]
			for i := range n {
				b := s.Join(id, k.CoatL[(i*3+len(s.Beasts))%len(k.CoatL)], k.Names[len(s.Beasts)%len(k.Names)], k.Grow+5)
				if young {
					b.Age = k.Grow / 2
				}
				b.Pts, b.Out, b.Wait = num(m, "tim", 5)*100, m["ra"] != "", i%2
				b.Sick, b.Hungry, b.Alone = num(m, "om", 0), num(m, "doi", 0), num(m, "hon", 0)
			}
		}
	}
	pairs("nuoi", herd(false))
	pairs("non", herd(true))
	pairs("may", func(id string, n int) { s.Count["co:"+id] = n })
	pairs("mang", func(id string, n int) { s.Trough[id] = n })
	for range num(m, "ong", 0) {
		s.Hives = append(s.Hives, sim.Hive{Ready: len(s.Hives) % 3, Kind: "mat_ong"})
	}
	for i := range num(m, "tam", 0) {
		s.Trays = append(s.Trays, sim.Tray{On: i > 0, Age: i * 5})
		s.Rooms = append(s.Rooms, sim.Placed{ID: "nong_tam", X: 60 + i*34, Y: 150})
	}
	for i := range num(m, "trung", 0) {
		s.Eggs = append(s.Eggs, sim.Egg{House: "chuong_ga", X: 40 + i*53%150, Y: 128 + i*29%36, ID: []string{"trung", "trung_vit"}[i%3/2], Q: i % 4})
	}
	if m["tho"] != "" {
		s.Job = &sim.Job{ID: m["tho"], End: s.Day + 3}
	}
	household(db, s, m)
	g.Farm(s)
	g.Set.Far = num(m, "xa", 0)
	if m["map"] != "" {
		g.W.Place(m["map"], m["spot"])
		if x, ok := m["x"]; ok {
			v, _ := strconv.ParseFloat(x, 64)
			g.W.Me.X = v * 16
			g.W.Me.Y = float64(num(m, "y", 10) * 16)
		}
	}
	if mine, n, ok := strings.Cut(m["ham"], ":"); ok {
		k, _ := strconv.Atoi(n)
		g.W.Enter(s.Descend(mine, k))
	}
	if m["scene"] == "" {
		m["scene"] = "play"
	}
	if m["scene"] == "toan" {
		return g.Panorama(m["map"])
	}
	keep(s, m)
	g.Peek(m["scene"])
	pairs("di", func(id string, n int) { // walk first: di=phai:60+len:20
		for range n {
			g.Update(scene.Input{Held: map[string]scene.Btn{"len": scene.BUp, "xuong": scene.BDown, "trai": scene.BLeft, "phai": scene.BRight, "lam": scene.BOk}[id]})
			g.Draw()
		}
	})
	n := num(m, "frames", 30)
	for i := 0; i < n; i++ {
		k, _ := g.Help() // a game of a feast is played on by itself
		in := scene.Input{Held: k}
		if x, y, ok := strings.Cut(m["chuot"], ","); ok { // the mouse is there
			in.Moved = true
			in.MX, _ = strconv.Atoi(x)
			in.MY, _ = strconv.Atoi(y)
		}
		g.Update(in)
		g.Draw()
	}
	return g.Shot(num(m, "k", 2))
}

// household gives the farm a wife (vo=man), children by their age in days (con=130+30), what the village has built
// (lang=cau+dinh), hired little folk (thue=thoc:tuoi), a full board (bang=1), a wedding today (hoi=man) and boats at the
// landing (thuyen=xeo_dua:nham:cu_lao+pho_den, do=treo_gi: the riddle or the chest). nam=han+duoc_hoa+hay_hat: the temper of the
// year, le=: customs in force, rao=1: it rained in the night.
func household(db *data.DB, s *sim.State, m map[string]string) {
	if is := strings.FieldsFunc(m["nam"], func(r rune) bool { return r == '+' }); len(is) > 0 {
		s.SetYear(is...)
	}
	for _, id := range strings.FieldsFunc(m["le"], func(r rune) bool { return r == '+' }) { // customs in force
		s.Laws = append(s.Laws, &sim.Law{ID: id, By: "ong_thuan", Since: s.Year()})
		s.Count["co_le:"+id] = s.Year()
	}
	for _, i := range strings.FieldsFunc(m["bia"], func(r rune) bool { return r == '+' }) { // pieces of the old stone
		s.Do("manh", i)
	}
	s.Do("ghep_bia")
	if m["rao"] != "" { // it rained in the night
		s.Count["uot"] = s.Day
	}
	if w := m["vo"]; w != "" {
		s.Wife = &sim.Wife{ID: w, Day: max(0, s.Day-60), Mood: num(m, "long", 85), Due: num(m, "bau", 0)}
		s.Rel(w).Met, s.Rel(w).Pts = true, 1000
	}
	for i, a := range strings.FieldsFunc(m["con"], func(r rune) bool { return r == '+' }) {
		n, _ := strconv.Atoi(a)
		s.Kids = append(s.Kids, &sim.Kid{Name: [2]string{"Thóc", "Na"}[i%2], Girl: i%2 == 1, Mum: s.Wife.ID, Born: s.Day - n, Seen: 3})
	}
	for _, id := range strings.FieldsFunc(m["lang"], func(r rune) bool { return r == '+' }) {
		s.Count["lang:"+id] = 1
	}
	for _, a := range strings.FieldsFunc(m["thue"], func(r rune) bool { return r == '+' }) {
		id, job, _ := strings.Cut(a, ":")
		s.Count["quen_ti_hon"], s.Rel(id).Met = 1, true
		s.Crew = append(s.Crew, &sim.Hand{ID: id, Job: job, Till: s.Day + 3})
	}
	for _, a := range strings.FieldsFunc(m["thuyen"], func(r rune) bool { return r == '+' }) {
		q := append(strings.Split(a, ":"), "", "")
		v := s.SetBoat(q[0], q[1], q[2])
		if m["do"] != "" {
			v.Ask = m["do"]
		}
	}
	if m["bang"] != "" {
		for i := 0; i < 5; i++ {
			f := db.FavourL[(i*13+num(m, "bang", 1))%len(db.FavourL)]
			s.Rel(f.Who).Met = true
			a := &sim.Asked{ID: f.ID, Till: s.Day + f.Days}
			if i < 4 {
				s.Board = append(s.Board, a)
			}
			if i > 2 {
				s.Taken = append(s.Taken, a)
			}
		}
	}
	if w := m["hoi"]; w != "" { // today is the wedding
		s.Fiancee, s.WedDay = w, s.Day
		s.Rel(w).Met, s.Rel(w).Pts = true, 1000
	}
	if j := m["cong"]; j != "" {
		s.Public = &sim.Job{ID: j, End: s.Day + 3}
	}
}

// stage plays a scene and photographs it at its first, middle and last words; bao_quat#3 = with the third answer, and six
// pictures of it.
// home is what else is true of the farm on which stage plays a scene (household).
var home = map[string]string{}

func stage(db *data.DB, art *scene.Art, name string, small, strip int) []*gfx.Image {
	id, re := "man", "phi"
	day, at, answer, count := 40, 1000, 0, 3
	if n, k, ok := strings.Cut(name, "#"); ok {
		answer, _ = strconv.Atoi(k)
		name, count = n, 6
	}
	if n, when, ok := strings.Cut(name, "@"); ok { // cap_lua_trai@113:1930 = on that day, at that hour
		name = n
		d, h, _ := strings.Cut(when, ":")
		day, _ = strconv.Atoi(d)
		at, _ = strconv.Atoi(h)
		at = at/100*60 + at%100
	}
	for _, t := range db.Tales {
		if t.ID == name {
			id, re = t.Who, t.Suitor
		}
	}
	council := strings.HasPrefix(name, "assembly") // the meeting begins with a verdict, not only with a scene
	if a := strings.Split(name, ":"); len(a) == 3 && !council {
		name, id, re = a[0], a[1], a[2]
	}
	feast := ""
	for _, q := range db.Mishaps { // hong_den or hong_den:hoi_hat
		if n, f, _ := strings.Cut(name, ":"); n == q.ID {
			name, feast = n, cmp.Or(f, q.Feasts[0])
		}
	}
	dir, _ := os.MkdirTemp("", "xuong")
	defer os.RemoveAll(dir)
	g := scene.NewGame(db, art, scene.Mute{}, dir)
	g.Set.Words = 2
	s := sim.New(db, "Vũ", "Heo May", 7)
	s.Day, s.Min, s.Count["mo_dau"], s.Count["nha"] = day, float64(at), 1, 3
	if feast != "" {
		s.Hold(feast, "", name, false)
	}
	s.Wife = &sim.Wife{ID: id, Day: 1, Mood: 85}
	s.Kids = []*sim.Kid{{Name: "Thóc", Mum: id, Born: -100}}
	for _, p := range db.Folk {
		s.Rel(p.ID).Met = true
	}
	for _, l := range db.Lands { // with his boat at the landing
		if slices.ContainsFunc(l.Acts, func(a data.Line) bool { return a.Text == name }) || name == map[string]string{"pho_den": "tim_ut", "tau_la": "tau_em", "ban_may": "cuoi_ra"}[l.ID] {
			s.SetBoat(l.ID, "", "")
		}
	}
	if name == "cuoi_xuong" {
		s.SetMarket("", []string{"nep", "chu_tram"}, nil, nil)
	}
	if db.Omen[strings.SplitN(name, "@", 2)[0]] != nil {
		demoField(db, s)
		s.Money, s.Stam, s.Fodder = 90000, s.StamMax, 60
		s.Do("gia", "?", "200", "5")
		s.Do("dat_hang", "12")
		for i, k := range []string{"ga", "ga", "bo", "cuu", "de"} {
			q := db.Kinds[k]
			s.Join(k, q.CoatL[i%len(q.CoatL)], q.Names[i], q.Grow+5)
		}
		for _, k := range []string{"go", "thit_heo", "gung", "quang_dong", "ruou_nep", "com_nam", "trong_dong"} {
			s.Add(k, 40, 0)
		}
		s.Do("lac")
	}
	household(db, s, home)
	g.Farm(s)
	g.W.Place(s.House(), "tivi")
	if council {
		g.Peek(name)
	} else {
		g.Peek("cut:" + name + ":" + id + ":" + re)
	}
	if strip > 0 { // every so many frames, read at leisure
		var l []*gfx.Image
		for n, read := 0, 0; n < 20000 && g.Look().Screen != "play"; n++ {
			in := scene.Input{}
			if q := g.Look(); q.Screen == "talk" && q.Ready {
				if read++; read > 50 && n%2 == 0 {
					in.Held = scene.BOk
					if len(q.Picks) > 0 && q.Cur < min(answer, len(q.Picks))-1 {
						in.Held = scene.BDown
					}
				}
			} else {
				read = 0
			}
			g.Update(in)
			if n%strip == 0 {
				g.Draw()
				l = append(l, half(g.Shot(1)))
			}
		}
		return l
	}
	var all []*gfx.Image
	for n := 0; n < 20000 && g.Look().Screen != "play"; n++ {
		in := scene.Input{}
		if q := g.Look(); q.Screen == "talk" && q.Ready && n%2 == 0 && len(q.Picks) > 0 && q.Cur < min(answer, len(q.Picks))-1 {
			in.Held = scene.BDown
		} else if q.Screen == "talk" && q.Ready && n%2 == 0 {
			g.Draw()
			all = append(all, g.Shot(1))
			in.Held = scene.BOk
		} else if q.Screen == "naming" && n%30 == 0 {
			in.Held = scene.BOk
		}
		g.Update(in)
	}
	if len(all) == 0 {
		log.Fatal(name, ": nothing is said")
	}
	var o []*gfx.Image
	for i := range count {
		k := i * (len(all) - 1) / (count - 1)
		h := gfx.New(640/small, 360/small)
		for y := range h.H {
			for x := range h.W {
				h.Pix[y*h.W+x] = all[k].Pix[y*small*all[k].W+x*small]
			}
		}
		o = append(o, h)
	}
	return o
}

// demoField shows every crop of the season in beds of three by three, a stage a bed.
func demoField(db *data.DB, s *sim.State) {
	for i := range s.Tiles {
		s.Tiles[i] = sim.Tile{}
	}
	var l []*data.Crop
	for _, c := range db.CropL {
		if c.Grows(s.Season()) {
			l = append(l, c)
		}
	}
	for y := range 20 {
		for x := 1; x < sim.FieldW-1; x++ {
			if x%4 == 0 || y%4 == 3 || len(l) == 0 {
				continue
			}
			c, k := l[(x/4+y/4*3)%len(l)], (x/4*2+y/4*3)%7
			t := &s.Tiles[(y+1)*sim.FieldW+x]
			*t = sim.Tile{K: sim.Tilled, Wet: (x/4+y/4)%3 > 0}
			if k > 0 {
				t.Crop, t.Age = c.ID, c.Days*(k-1)/5
				t.Ripe = t.Age >= c.Days
			}
		}
	}
}

// tune writes seconds of music to a wave file.
func tune(out string, a []string) error {
	m, err := audio.New(heomay.FS)
	if err != nil {
		return err
	}
	m.Wait()
	if err := m.Learn("thu_gui_ong", letterTune); err != nil { // that of the trailer
		return err
	}
	m.Music(a[0])
	if len(a) > 2 {
		m.Ambient(a[2])
	}
	sec, err := strconv.Atoi(a[1])
	if err != nil {
		return err
	}
	b := make([]byte, sec*audio.Rate*8)
	m.Read(b)
	return os.WriteFile(out, wave(b), 0o644)
}

// noise writes some noises one after the other.
func noise(out string, names []string) error {
	m, err := audio.New(heomay.FS)
	if err != nil {
		return err
	}
	m.Wait()
	var all []byte
	for _, n := range names {
		m.Play(n)
		b := make([]byte, 2*audio.Rate*8)
		m.Read(b)
		all = append(all, b...)
	}
	return os.WriteFile(out, wave(all), 0o644)
}

// wave wraps float samples as a 16-bit stereo wave file.
func wave(b []byte) []byte {
	n := len(b) / 2
	o := append([]byte("RIFF"), 0, 0, 0, 0)
	o = append(o, "WAVEfmt \x10\x00\x00\x00\x01\x00\x02\x00"...)
	o = binary.LittleEndian.AppendUint32(o, audio.Rate)
	o = binary.LittleEndian.AppendUint32(o, audio.Rate*4)
	o = append(o, "\x04\x00\x10\x00data"...)
	o = binary.LittleEndian.AppendUint32(o, uint32(n))
	binary.LittleEndian.PutUint32(o[4:], uint32(n+36))
	for i := 0; i < len(b); i += 4 {
		v := math.Float32frombits(binary.LittleEndian.Uint32(b[i:]))
		o = binary.LittleEndian.AppendUint16(o, uint16(int16(v*32767)))
	}
	return o
}

// play lets the bot live on a farm and reports money and trouble.
func play(db *data.DB, art *scene.Art, args []string) {
	m := map[string]string{}
	for _, a := range args {
		k, v, _ := strings.Cut(a, "=")
		m[k] = v
	}
	dir, _ := os.MkdirTemp("", "xuong")
	defer os.RemoveAll(dir)
	g := scene.NewGame(db, art, scene.Mute{}, dir)
	g.Set.Words = 2
	g.Begin("Vũ", "Heo May", 0, uint64(num(m, "seed", 1)))
	f := bot.NewFarmer(bot.New(g), num(m, "luong", 6))
	f.Reckless, f.Worker, f.Breeder = m["lieu"] != "", m["tho"] != "", m["giong"] != ""
	f.Girl = [7]string{"man", "suong", "nhien", "thu_", "yen", "cham", "nang_nguon"}[(num(m, "seed", 1)-1)%7]
	if m["ai"] != "" {
		f.Girl = m["ai"]
	}
	for _, id := range strings.FieldsFunc(m["lang"], func(r rune) bool { return r == '+' }) { // the village has built that already
		g.S.Count["lang:"+id] = 1
	}
	if m["anh"] != "" { // a picture of every kind of trouble: anh=/tmp/x -> /tmp/x0.png ...
		f.Seen = func() {
			g.Draw()
			save(fmt.Sprintf("%s%d.png", m["anh"], len(f.Bad)), g.Shot(1))
		}
	}
	f.Hush(nil)
	n := num(m, "ngay", 120)
	for d := 0; d < n; d++ {
		f.Day()
		if s := g.S; s.Date() == 1 || s.Date() == 16 {
			fmt.Printf("year %d season %d date %2d  money %7d  earned %7d  met %2d  talks %4d  strength %d/%d  fainted %d", s.Year(), s.Season(), s.Date(), s.Money, s.Earned, s.Count["met"], s.Count["talk"], s.Stam, s.StamMax, s.Count["faint"])
			if f.Worker {
				fmt.Printf("  tools %v  floor %d  fish %d  found %d  insects %d  cooked %d  house %d", []int{s.Tools["cuoc"], s.Tools["liem"], s.Tools["riu"], s.Tools["bua"], s.Tools["binh_tuoi"], s.Tools["can_cau"]}, s.Count["sau:mo_thac"], s.Count["cau"], s.Count["hai"], s.Count["con_trung"], s.Count["nau"], s.Count["nha"])
				kinds, sick := map[string]int{}, 0
				for _, b := range s.Beasts {
					kinds[b.Kind]++
					if b.Sick > 0 {
						sick++
					}
				}
				fmt.Printf("  animals %v, %d ill, %d lost", kinds, sick, s.Count["mat"])
				wife, hearts, works := "-", 0, ""
				if f.Girl != "" {
					hearts = s.Rel(f.Girl).Hearts()
				}
				if s.Wife != nil {
					wife = fmt.Sprintf("%s since %d mood %d", s.Wife.ID, s.Wife.Day, s.Wife.Mood)
				}
				for _, p := range db.Publics {
					if s.Stands(p.ID) {
						works += " " + p.ID
					}
				}
				fmt.Printf("  wood %d stone %d", s.Stock("go"), s.Stock("da"))
				fmt.Printf("  courts %s (%d)  wife %s  children %d  helped %d  built%s  market %d  gigs %d  hired %d", f.Girl, hearts, wife, len(s.Kids), s.Count["giup"], works, s.Count["ban_cho"], s.Count["lam_thue_tong"], s.Count["thue"])
			}
			fmt.Println()
		}
	}
	sum := map[string]int{} // where the money came from
	for id, i := range db.Items {
		if n := g.S.Count["ship:"+id]; n > 0 {
			sum[i.Kind] += n * i.Price
			sum[id] += n * i.Price
		}
	}
	keys := slices.SortedFunc(maps.Keys(sum), func(a, b string) int { return sum[b] - sum[a] })
	for _, k := range keys[:min(26, len(keys))] {
		fmt.Printf("  %s %d", k, sum[k])
	}
	fmt.Println()
	fmt.Println("bag", g.S.Bag)
	fmt.Print("  built")
	for _, p := range db.Projects {
		if g.S.Count["xay:"+p.ID] > 0 {
			fmt.Print(" ", p.ID)
		}
	}
	fmt.Print("\n  marks")
	for _, q := range db.Sides {
		fmt.Print(" ", q.ID, " ", g.S.Mark(q.ID))
	}
	fmt.Print("\n  pages")
	for _, q := range db.Leaves {
		fmt.Printf(" %s %d/%d", q.ID, g.S.Filled(q), q.Goal)
	}
	fmt.Printf("\n  own stand: %d market days, %d coins for goods worth %d; the market leans to %q", f.Stall[0], f.Stall[1], f.Stall[2], g.S.Lean())
	fmt.Print("\n  boats:")
	for _, l := range db.Lands { // met, things sent there, how far their story has come
		fmt.Printf(" %s %d/%d/%d", l.ID, g.S.Count["ghe:"+l.ID], g.S.Count["gui:"+l.ID], g.S.Reached(l.ID))
	}
	fmt.Printf("; %d stories told, %d chests, %d white pebbles", g.S.Count["ke_chuyen"], g.S.Count["mua_hom"], g.S.Count["cuoi_trang"])
	fmt.Printf("\n  market %d, dug %d, broke %d, ate %d\n", g.S.Count["ban_cho"], g.S.Count["dao"], g.S.Count["dap"], g.S.Count["eat"])
	for _, e := range g.S.Diary {
		fmt.Printf("  day %d %s: %s\n", e.Day, e.ID, e.Text)
	}
	fmt.Println(f.Frames, "frames")
	for i, b := range f.Bad {
		if i < 25 {
			fmt.Println("  !", b)
		}
	}
	fmt.Println(len(f.Bad), "kinds of trouble")
	keep(g.S, m)
}

// keep writes the farm as a save file, to go on with by hand.
func keep(s *sim.State, m map[string]string) {
	if m["luu"] == "" {
		return
	}
	if err := s.Save(m["luu"], num(m, "o", 1)-1); err != nil {
		log.Fatal(err)
	}
}

// half shrinks a picture to a quarter of its size.
func half(m *gfx.Image) *gfx.Image {
	o := gfx.New(m.W/2, m.H/2)
	for y := range o.H {
		for x := range o.W {
			var r, g, b uint32
			for _, c := range [4]gfx.Color{m.Pix[y*2*m.W+x*2], m.Pix[y*2*m.W+x*2+1], m.Pix[(y*2+1)*m.W+x*2], m.Pix[(y*2+1)*m.W+x*2+1]} {
				r, g, b = r+c&255, g+c>>8&255, b+c>>16&255
			}
			o.Pix[y*o.W+x] = r/4 | g/4<<8 | b/4<<16 | 0xff000000
		}
	}
	return o
}
