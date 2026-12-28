package world

import (
	"heomay"
	"heomay/internal/data"
	"heomay/internal/sim"
	"math"
	"testing"
)

// herdIn puts n grown cows into the barn of a farm and the player beside its door.
func herdIn(t *testing.T, n int) (*World, []*Animal) {
	t.Helper()
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	s := sim.New(db, "Vũ", "Heo May", 7)
	s.Day = 40
	s.Count["xay:chuong_bo"] = 1
	k := s.DB().Kinds["bo"]
	var l []*sim.Beast
	for i := range n {
		l = append(l, s.Join("bo", k.CoatL[i%len(k.CoatL)], k.Names[i], k.Grow+5))
	}
	w := New(s.DB(), s)
	var a []*Animal
	for _, b := range l {
		a = append(a, w.Of(b))
	}
	w.Me.Map = a[0].Map
	q := w.Maps[w.Me.Map]
	w.Me.X, w.Me.Y = float64(q.W*8), float64(q.H*16-30)
	return w, a
}

func run(w *World, n int) {
	for range n {
		w.stepHerd()
	}
}

// What an animal feels must be seen in what it does.
func TestTemper(t *testing.T) {
	w, l := herdIn(t, 4)
	a := l[0]
	if w.Temper(a) != Calm {
		t.Fatal("a cow that lacks nothing is not calm")
	}
	a.B.Sick = 1
	if run(w, 30); a.Pose != Lying || !a.Trembling(0) {
		t.Error("an ill cow does not lie down and shiver")
	}
	a.B.Sick, a.B.Hungry = 0, 1
	run(w, 2000)
	if q := w.Maps[a.Map].Places["mang1"]; math.Abs(a.Y-q.Y) > 12 {
		t.Errorf("a hungry cow stands at %.0f, the troughs are at %.0f", a.Y, q.Y)
	}
	a.B.Hungry = 0

	w.S.Weather = "bao"
	run(w, 1500)
	far := 0.
	for _, x := range l {
		for _, y := range l {
			far = max(far, math.Hypot(x.X-y.X, x.Y-y.Y))
		}
	}
	if far > 75 {
		t.Errorf("in a storm the herd is spread over %.0f pixels", far)
	}
	if w.Startle(); a.leap == 0 || !a.Trembling(0) {
		t.Error("nobody starts at the thunder")
	}
	w.S.Weather = "nang"
	run(w, 200)

	a.B.Alone, w.Me.X, w.Me.Y = 3, a.X-24, a.Y
	x := a.X
	if run(w, 90); a.Dir != Right || a.X <= x {
		t.Errorf("a cow left alone for days looks %d and has moved %.0f", a.Dir, a.X-x)
	}
	if x = a.X; w.Temper(a) != Sulky {
		t.Error("she has forgiven too soon")
	}
	if run(w, 200); a.X != x {
		t.Error("she walks off a second time")
	}
	w.S.Stroke(a.B)
	if w.Temper(a) != Calm {
		t.Error("a stroke does not make it good")
	}

	a.B.Petted, a.B.Alone, a.B.Pts = false, 0, 900
	w.Me.X, w.Me.Y = 60, a.Y
	d := math.Hypot(a.X-w.Me.X, a.Y-w.Me.Y)
	if run(w, 260); math.Hypot(a.X-w.Me.X, a.Y-w.Me.Y) > min(d-1, 60) && d > 60 {
		t.Errorf("a cow that loves him stays %.0f pixels away", math.Hypot(a.X-w.Me.X, a.Y-w.Me.Y))
	}
}

// A dog sits down beside a master who can hardly stand, and looks up at him.
func TestAnxiousDog(t *testing.T) {
	db, err := data.Load(heomay.FS)
	if err != nil {
		t.Fatal(err)
	}
	s := sim.New(db, "Vũ", "Heo May", 7)
	b := s.Join("cho", s.DB().Kinds["cho"].CoatL[0], "Vàng", 200)
	b.Out = true
	w := New(s.DB(), s)
	w.Place("nong_trai", "cho_cho")
	w.Me.Dir = Down
	a := w.Of(b)
	w.Weak = true
	if run(w, 200); a.Pose != Sitting || math.Abs(a.X-w.Me.X) > 28 || a.Dir < Left || (a.Dir == Left) != (a.X > w.Me.X) {
		t.Errorf("the dog is at %.0f,%.0f with pose %d looking %d; its master at %.0f,%.0f", a.X, a.Y, a.Pose, a.Dir, w.Me.X, w.Me.Y)
	}
}
