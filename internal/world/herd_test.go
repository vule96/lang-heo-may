package world

import (
	"heomay"
	"heomay/internal/data"
	"heomay/internal/sim"
	"testing"
)

// However often they are stroked on the way, and wherever they have been left, the animals of every kind go out and come home
// on dry land, round the pond and not first to the pasture, and arrive.
func TestHerdKeepsToTheLand(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []string{"ga", "vit", "bo", "de", "cuu", "trau"} {
		for _, stroke := range []int{0, 90, 400, 900} {
			for _, left := range []Pt{{}, {840, 260}, {700, 330}, {730, 470}} { // the last three: beside the road, before the pond, beyond it
				s := sim.New(db, "Thử", "Heo May", 3)
				s.Day, s.Min, s.Weather = 40, 600, "nang"
				s.Beasts = []*sim.Beast{{ID: 1, Kind: kind, Coat: db.Kinds[kind].CoatL[0], Name: "A", Age: 50, Pts: 300}}
				w := New(db, s)
				w.Place(yard, "san1")
				a, m, house := w.Herd[0], w.Maps[yard], db.Kinds[kind].House
				walk := func(what string) (far float64) {
					wet := 0
					for n := 0; n < 6000 && a.sent; n++ {
						if n == stroke && n > 0 {
							a.Rest(Standing, 60)
						}
						if w.stepHerd(); a.Map == yard {
							if g := m.GroundAt(int(a.X), int(a.Y)); g == 'w' && kind != "vit" {
								wet++
							}
							far = max(far, a.Y)
						}
					}
					if a.sent || wet > 0 {
						t.Errorf("%s stroked at %d, left at %v, %s: %d frames in the water, still on its way %v at %.0f,%.0f", kind, stroke, left, what, wet, a.sent, a.X, a.Y)
					}
					return far
				}
				if why := w.Ring(house); why != "" {
					t.Fatal(why)
				}
				walk("out")
				if !a.grazes(m) {
					t.Errorf("%s stroked at %d: ends at %.0f,%.0f", kind, stroke, a.X, a.Y)
				}
				if left != (Pt{}) {
					a.X, a.Y, a.Swim, a.way = left.X, left.Y, false, nil
				}
				if why := w.Ring(house); why != "" {
					t.Fatal(why)
				}
				if far := walk("home"); left != (Pt{}) && far > left.Y+60 {
					t.Errorf("%s left at %v goes down to %.0f first", kind, left, far)
				}
				if a.Map != s.Barn(house) {
					t.Errorf("%s is not home but on %s", kind, a.Map)
				}
			}
		}
	}
}
