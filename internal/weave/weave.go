// Package weave works out the cloth a draft produces.
//
// The result is a drawdown: one row per pick of weft, one column per warp end,
// and in each cell whether the warp end lies over the weft or under it. That is
// the whole of the cloth's structure, and everything else this tool says about a
// draft is read off it.
//
// The shed convention is settled here and nowhere else. A drawdown always says
// what the finished cloth looks like from the face, so a sinking-shed tie-up is
// turned the right way up on the way in; anything that wants the shafts a loom
// must actually move has to ask for a lift plan instead.
package weave

import (
	"fmt"
	"strings"

	"loomcard/internal/draft"
)

// Cloth is the cloth one repeat of a draft produces.
type Cloth struct {
	Name string

	picks int
	ends  int
	up    [][]bool
}

// Picks is how many picks of weft the repeat holds.
func (c *Cloth) Picks() int { return c.picks }

// Ends is how many warp ends the repeat holds.
func (c *Cloth) Ends() int { return c.ends }

// Up reports whether the warp end lies over the weft at one crossing. Positions
// are counted from one and wrap, because the cloth repeats in both directions.
func (c *Cloth) Up(pick, end int) bool {
	return c.up[wrap(pick-1, c.picks)][wrap(end-1, c.ends)]
}

// Row is the crossings of one pick, from the first end to the last, in the
// caller's own copy.
func (c *Cloth) Row(pick int) []bool {
	held := c.up[wrap(pick-1, c.picks)]
	out := make([]bool, len(held))
	copy(out, held)
	return out
}

// Column is the crossings of one warp end, from the first pick to the last, in
// the caller's own copy.
func (c *Cloth) Column(end int) []bool {
	at := wrap(end-1, c.ends)
	out := make([]bool, c.picks)
	for pick := range c.up {
		out[pick] = c.up[pick][at]
	}
	return out
}

// WarpFaced is the share of crossings where the warp lies on top. A balanced
// cloth sits at a half; a warp-faced satin sits well above it.
func (c *Cloth) WarpFaced() float64 {
	if c.picks == 0 || c.ends == 0 {
		return 0
	}
	over := 0
	for _, row := range c.up {
		for _, up := range row {
			if up {
				over++
			}
		}
	}
	return float64(over) / float64(c.picks*c.ends)
}

// Equal reports whether two cloths interlace identically.
func (c *Cloth) Equal(other *Cloth) bool {
	if other == nil || c.picks != other.picks || c.ends != other.ends {
		return false
	}
	for pick := range c.up {
		for end := range c.up[pick] {
			if c.up[pick][end] != other.up[pick][end] {
				return false
			}
		}
	}
	return true
}

// Differences lists the crossings where two cloths disagree, at most a handful of
// them, so that a mismatch can be reported rather than merely announced.
func (c *Cloth) Differences(other *Cloth, most int) []string {
	if other == nil {
		return []string{"there is no cloth to compare with"}
	}
	if c.picks != other.picks || c.ends != other.ends {
		return []string{fmt.Sprintf("one cloth is %d picks by %d ends and the other is %d by %d",
			c.picks, c.ends, other.picks, other.ends)}
	}
	var out []string
	for pick := range c.up {
		for end := range c.up[pick] {
			if c.up[pick][end] == other.up[pick][end] {
				continue
			}
			if len(out) == most {
				out = append(out, "... and more")
				return out
			}
			out = append(out, fmt.Sprintf("pick %d end %d: %s against %s",
				pick+1, end+1, face(c.up[pick][end]), face(other.up[pick][end])))
		}
	}
	return out
}

func face(up bool) string {
	if up {
		return "warp over"
	}
	return "weft over"
}

// Drawdown works out the cloth a draft produces.
func Drawdown(d *draft.Draft) (*Cloth, error) {
	ends, picks := d.Ends(), d.Picks()
	if ends == 0 || picks == 0 {
		return nil, fmt.Errorf("%s has %d ends and %d picks, so there is no cloth", d.Name, ends, picks)
	}
	threading := d.Threading()
	treadling := d.Treadling()

	// The tie-up is turned into a lookup on shafts once, and turned the right way
	// up here if it was written for a sinking shed, so that the rest of this reads
	// the same either way.
	moved := make([][]bool, d.Treadles()+1)
	for treadle := 1; treadle <= d.Treadles(); treadle++ {
		row := make([]bool, d.Shafts()+1)
		for _, shaft := range d.TieUp(treadle) {
			if shaft > d.Shafts() {
				return nil, fmt.Errorf("%s: treadle %d moves shaft %d, and the loom has %d shafts",
					d.Name, treadle, shaft, d.Shafts())
			}
			row[shaft] = true
		}
		if d.Shed() == draft.Sinking {
			for shaft := 1; shaft <= d.Shafts(); shaft++ {
				row[shaft] = !row[shaft]
			}
		}
		moved[treadle] = row
	}

	c := &Cloth{Name: d.Name, picks: picks, ends: ends}
	for pick := 0; pick < picks; pick++ {
		treadle := treadling[pick]
		if treadle < 1 || treadle > d.Treadles() {
			return nil, fmt.Errorf("%s: pick %d uses treadle %d, and the loom has %d treadles",
				d.Name, pick+1, treadle, d.Treadles())
		}
		lifted := moved[treadle]
		row := make([]bool, ends)
		for end := 0; end < ends; end++ {
			row[end] = lifted[threading[end]]
		}
		c.up = append(c.up, row)
	}
	return c, nil
}

// FromRows builds a cloth from crossings already worked out, which is how the
// cloth a deck of cards would weave is put together.
func FromRows(name string, rows [][]bool) (*Cloth, error) {
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s has no picks", name)
	}
	ends := len(rows[0])
	if ends == 0 {
		return nil, fmt.Errorf("%s has no ends", name)
	}
	c := &Cloth{Name: name, picks: len(rows), ends: ends}
	for pick, held := range rows {
		if len(held) != ends {
			return nil, fmt.Errorf("%s: pick %d has %d ends and pick 1 has %d",
				name, pick+1, len(held), ends)
		}
		row := make([]bool, ends)
		copy(row, held)
		c.up = append(c.up, row)
	}
	return c, nil
}

// Grid prints the crossings, warp over as a filled cell and weft over as an empty
// one, with the first pick at the top.
func (c *Cloth) Grid() string {
	var b strings.Builder
	for pick := 1; pick <= c.picks; pick++ {
		for end := 1; end <= c.ends; end++ {
			if c.Up(pick, end) {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

func wrap(i, n int) int {
	if n <= 0 {
		return 0
	}
	return ((i % n) + n) % n
}
