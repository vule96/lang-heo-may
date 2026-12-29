package data

import (
	"fmt"
	"strconv"
	"strings"
)

// Shard is one of the nine pieces of an old stone: the words on its face, and the single one on its back.
type Shard struct{ Face, Back string }

// readStone reads data/bia.txt: "number | face | back".
func (d *DB) readStone(text string) error {
	for n, l := range strings.Split(text, "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		q := strings.Split(l, "|")
		i, err := strconv.Atoi(strings.TrimSpace(q[0]))
		if err != nil || i < 1 || i > len(d.Stone) || len(q) != 3 {
			return fmt.Errorf("bia.txt:%d: number | face | back", n+1)
		}
		d.Stone[i-1] = Shard{strings.TrimSpace(q[1]), strings.TrimSpace(q[2])}
	}
	for i, q := range d.Stone {
		if q.Face == "" || q.Back == "" {
			return fmt.Errorf("bia.txt: nothing on piece %d", i+1)
		}
	}
	return nil
}
