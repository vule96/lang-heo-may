package bot

import (
	"heomay/internal/scene"
	"heomay/internal/sim"
	"testing"
)

// The third year ends in the hall: for whoever comes to the square, for whoever stays at home, and for whoever gives up.
func TestMeeting(t *testing.T) {
	last := 3*4*sim.DaysInSeason - 1
	begin := func(day, at int) (*scene.Game, *Farmer) {
		g := game(t)
		g.Begin("Vũ", "Heo May", 0, 9)
		f := NewFarmer(New(g), 2)
		f.Hush(nil)
		g.S.Day, g.S.Min, g.S.Weather, g.S.Tomorrow = day, float64(at), "nang", "nang"
		g.W.Morning()
		return g, f
	}
	check := func(f *Farmer) {
		t.Helper()
		for _, e := range f.Bad {
			t.Error(e)
		}
	}

	g, f := begin(last, 17*60)
	g.S.Count["pick"], g.S.Count["nha"], g.S.Earned = 800, 2, 90000
	for _, p := range g.DB.Folk[:20] {
		g.S.Rel(p.ID).Met, g.S.Rel(p.ID).Pts = true, 600
	}
	f.feast()
	if g.S.Count["ket:them_nam"] != 1 || g.S.Count["hop_lang"] != 3 || g.S.Count["hoi:giao_thua"] != g.S.Day+1 {
		t.Errorf("the evening: %d %d %d", g.S.Count["ket:them_nam"], g.S.Count["hop_lang"], g.S.Count["hoi:giao_thua"])
	}
	check(f)

	g, f = begin(last, 20*60)
	f.sleep()
	f.Hush(nil)
	if g.S.Day != last+1 || g.S.Count["hop_lang"] != 3 || g.S.Count["su:ket.o_lai"] == 0 || g.Look().Screen != "play" {
		t.Errorf("the morning after: day %d, judged %d, %s", g.S.Day, g.S.Count["hop_lang"], g.Look().Screen)
	}
	check(f)

	for answer, screen := range []string{"play", "title"} { // an empty farm: to stay or to go
		g, f = begin(last, 18*60+5)
		g.W.Place("lang_giua", "san6")
		f.Wait(30)
		f.Hush(func([]string) int { return answer })
		f.Wait(120)
		if g.Look().Screen != screen {
			t.Errorf("answer %d ends at %s, not %s", answer+1, g.Look().Screen, screen)
		}
		check(f)
	}
}

// The book of finds is opened, turned and paid out with the buttons.
func TestClaim(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 9)
	f := NewFarmer(New(g), 2)
	f.Hush(nil)
	for _, l := range []int{0, 3, 6} {
		for _, id := range g.DB.Leaves[l].IDs {
			g.S.Count[map[int]string{0: "gat:", 3: "nau:", 6: "chuyen_lan:"}[l]+id] = 1
		}
	}
	f.claim()
	for _, l := range []int{0, 3, 6} {
		if g.S.Count["loc:"+g.DB.Leaves[l].ID] == 0 {
			t.Errorf("page %d is not paid", l)
		}
	}
	for _, e := range f.Bad {
		t.Error(e)
	}
	if g.Look().Screen != "play" {
		t.Errorf("the book stays open: %s", g.Look().Screen)
	}
}
