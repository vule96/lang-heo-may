package world

import (
	"heomay/internal/sim"
	"strconv"
)

// Fit puts the troughs and the machines into the barns.
func (w *World) Fit() {
	for _, id := range []string{"chuong_ga", "chuong_ga2", "chuong_bo", "chuong_bo2", "chuong_ngua"} {
		m := w.Maps[id]
		m.Stalls = nil
		put := func(name, spot string, wide, high int) bool {
			q, ok := m.Places[spot]
			if x, y := int(q.X)-wide/2, int(q.Y)-4; ok {
				m.Stalls = append(m.Stalls, Stall{Thing{name, x, y - high, false}, Box{x, y - 7, wide, 7}})
			}
			return ok
		}
		pic := w.DB.Pics["p/mang_co"]
		for i := 1; put("mang"+strconv.Itoa(i), "mang"+strconv.Itoa(i), pic[2], pic[3]); i++ {
		}
		for _, k := range w.DB.Machines {
			if w.S.Owns(k.ID) {
				put(k.ID, k.ID, k.Size[0], k.Size[1])
			}
		}
	}
}

// HiveAt is the foot of the i-th hive.
func HiveAt(m *Map, i int) (x, y int) {
	q := m.Places["to_ong"]
	return int(q.X) - 36 + i*24, int(q.Y) - 6
}

// Full tells whether the i-th trough of a barn (from 1) has food in it.
func Full(s *sim.State, house string, i, troughs int) bool {
	return s.Trough[house]*troughs > (i-1)*s.Holds(house)
}
