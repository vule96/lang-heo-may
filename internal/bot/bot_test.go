package bot

import (
	"heomay"
	"heomay/internal/data"
	"heomay/internal/scene"
	"heomay/internal/sim"
	"math/rand/v2"
	"testing"
)

func game(t *testing.T) *scene.Game {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	a, err := scene.LoadArt(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	g := scene.NewGame(db, a, scene.Mute{}, t.TempDir())
	g.Set.Words = 2
	return g
}

// A season of honest work must earn money and meet no dead end.
func TestSeason(t *testing.T) {
	g := game(t)
	g.Begin("Vũ", "Heo May", 0, 5)
	f := NewFarmer(New(g), 6)
	f.Hush(nil)
	for range sim.DaysInSeason {
		f.Day()
	}
	for _, b := range f.Bad {
		t.Error(b)
	}
	if g.S.Day != sim.DaysInSeason || g.S.Earned < 2500 || g.S.Count["met"] < 20 {
		t.Errorf("day %d, earned %d, met %d", g.S.Day, g.S.Earned, g.S.Count["met"])
	}
	s, err := sim.Load(g.DB, g.Dir, 0) // the farm on the disk is the farm in the game
	if err != nil || s.Money != g.S.Money || s.Day != g.S.Day || len(s.Tiles) != len(g.S.Tiles) {
		t.Errorf("the save differs: %v", err)
	}
}

// A monkey presses anything, in any weather, on any map. Nothing may panic.
func TestMonkey(t *testing.T) {
	g := game(t)
	r := rand.New(rand.NewPCG(3, 14))
	var maps []string
	for id := range g.W.Maps {
		maps = append(maps, id)
	}
	for round := range 60 {
		if round%6 == 0 {
			g.Begin("Khỉ", "Chuối", round/6, uint64(round))
			g.S.Money = 90000
		}
		g.S.Day = r.IntN(360)
		g.S.Weather = [5]string{"nang", "mua", "bao", "tuyet", "bao_tuyet"}[r.IntN(5)]
		g.S.Min = float64(360 + r.IntN(1200))
		g.W.Place(maps[r.IntN(len(maps))], "cua")
		g.W.Morning()
		held := scene.Btn(0)
		for i := range 1500 {
			if i%7 == 0 {
				held = 0
				if r.IntN(3) > 0 {
					held = 1 << r.IntN(16)
				}
			}
			in := scene.Input{Held: held, MX: r.IntN(640), MY: r.IntN(360), Moved: r.IntN(9) == 0, Pad: round%2 == 0}
			if r.IntN(25) == 0 {
				in.Click, in.Moved, in.Held = true, true, held|scene.BOk
			}
			if r.IntN(40) == 0 {
				in.Slot = 1 + r.IntN(8)
			}
			if r.IntN(60) == 0 {
				in.Text = []rune("ố")
			}
			g.Update(in)
			if i%5 == 0 {
				g.Draw()
			}
			if g.Quit {
				g.Quit = false
			}
		}
	}
}
