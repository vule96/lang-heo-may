package data

import (
	"fmt"
	"io/fs"
	"strings"
)

// Chip is a household that gives something once the village builds together. data/gop_cong.txt
type Chip struct {
	Who       *Person
	What      string // go, da, tien; loi = nothing but advice
	Now, Then string // said in the week of the gift, and when the thing stands
}

func (d *DB) chips() error {
	b, err := fs.ReadFile(d.FS, "data/gop_cong.txt")
	if err != nil {
		return err
	}
	for n, l := range strings.Split(string(b), "\n") {
		if l = strings.TrimSpace(l); l == "" || l[0] == '#' {
			continue
		}
		q := strings.Split(l, "|")
		for i := range q {
			q[i] = strings.TrimSpace(q[i])
		}
		if len(q) != 4 || d.People[q[0]] == nil || !strings.Contains(" go da tien loi ", " "+q[1]+" ") || q[2] == "" || q[3] == "" {
			return fmt.Errorf("gop_cong.txt:%d: who | go da tien loi | words now | words later", n+1)
		}
		d.Chips = append(d.Chips, Chip{d.People[q[0]], q[1], q[2], q[3]})
	}
	return nil
}
