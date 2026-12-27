package sim

import (
	"compress/gzip"
	"encoding/json"
	"fmt"
	"heomay/internal/data"
	"os"
	"path/filepath"
	"time"
)

// Slots is the number of save files.
const Slots = 10

// Dir is where saves and settings live.
func Dir() string {
	d, err := os.UserConfigDir()
	if err != nil {
		d = "."
	}
	return filepath.Join(d, "LangHeoMay")
}

func slotPath(dir string, n int) string { return filepath.Join(dir, fmt.Sprintf("luu%d.json.gz", n+1)) }

// Save writes through a temporary file, so a power cut never leaves half a farm.
func (s *State) Save(dir string, slot int) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	p := slotPath(dir, slot)
	f, err := os.Create(p + ".tam")
	if err != nil {
		return err
	}
	z := gzip.NewWriter(f)
	err = json.NewEncoder(z).Encode(s)
	if e := z.Close(); err == nil {
		err = e
	}
	if e := f.Sync(); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	os.Rename(p, p+".cu") // the farm before this one stays as a spare
	return os.Rename(p+".tam", p)
}

// Load opens a slot; if the file is damaged the spare from the night before is tried.
func Load(db *data.DB, dir string, slot int) (*State, error) {
	p := slotPath(dir, slot)
	s, err := open(p)
	if err != nil {
		if t, e := open(p + ".cu"); e == nil {
			s, err = t, nil
		}
	}
	if err != nil {
		return nil, err
	}
	if s.Version > Version {
		return nil, fmt.Errorf("file lưu này của bản game mới hơn")
	}
	s.Attach(db)
	return s, nil
}

func open(p string) (*State, error) {
	f, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, err
	}
	s := new(State)
	return s, json.NewDecoder(z).Decode(s)
}

// Info is what the slot list shows.
type Info struct {
	Used  bool
	State *State
	When  time.Time
}

func List(db *data.DB, dir string) [Slots]Info {
	var o [Slots]Info
	for i := range o {
		if s, err := Load(db, dir, i); err == nil {
			o[i] = Info{Used: true, State: s}
			if st, err := os.Stat(slotPath(dir, i)); err == nil {
				o[i].When = st.ModTime()
			}
		}
	}
	return o
}

func Delete(dir string, slot int) {
	os.Remove(slotPath(dir, slot))
	os.Remove(slotPath(dir, slot) + ".cu")
}
