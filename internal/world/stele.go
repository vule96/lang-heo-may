package world

import "heomay/internal/sim"

// stele puts up the old stone where the ways of the village cross: a wooden frame with what has been found, later the
// stone itself. The young one stands before the hall until it is known what is on its other side (data/bat_ngo/bia.txt).
func (w *World) stele() {
	s, m := w.S, w.Maps["lang_giua"]
	set := func(at string, dx, dy float64, pics ...string) {
		q := m.Places[at]
		for i, n := range pics {
			size := w.sizeOf(n)
			t := Stall{Thing: Thing{n, int(q.X+dx) - size[2]/2, int(q.Y+dy) - size[3], false}}
			if i == 0 {
				t.Box = Box{t.X + 3, t.Y + size[3] - 8, size[2] - 6, 7}
			}
			m.Stalls = append(m.Stalls, t)
		}
	}
	young := "bia_lang"
	if s.Mounted(1) {
		young = "bia_lang_trong"
	}
	set("bia_lang", 0, -10, young)
	if s.Count["ghep_bia"] == 0 {
		return
	}
	l := []string{"bia_khung"}
	if s.Pieces() >= sim.Here && s.Mounted(1) {
		l[0] = "bia_de"
	}
	for i := 1; i <= 9; i++ {
		if s.Mounted(i) {
			l = append(l, "bia_m"+string(rune('0'+i)))
		}
	}
	set("bia", 0, -10, l...)
}
