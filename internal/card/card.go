// Package card compiles a draft into the plan a loom is actually driven by.
//
// A dobby or a jacquard head does not know about treadles or about tie-ups. It is
// fed one row per pick saying which shafts to raise, and it raises them. Turning
// a draft into that list is the last step before weaving, and it is the step where
// the shed convention has to be paid for: a tie-up written for a sinking-shed loom
// names the shafts that go down, so the shafts a rising-shed head must raise are
// the other ones. Get that backwards and the loom weaves the negative of the
// drafted cloth, which is a different cloth and usually a worse one.
//
// The rows are also what a punched card holds, one hole per shaft to be raised,
// which is where the format below comes from.
package card

import (
	"bufio"
	"fmt"
	"io"
	"strings"

	"loomcard/internal/draft"
	"loomcard/internal/weave"
)

// Hole and Blank are how a row is written: a hole raises its shaft.
const (
	Hole  = 'O'
	Blank = '.'
)

// Deck is a lift plan: one row per pick, one column per shaft.
type Deck struct {
	Name   string
	Source string

	shafts int
	rows   [][]bool
}

// Picks is how many rows the deck holds.
func (k *Deck) Picks() int { return len(k.rows) }

// Shafts is how wide the deck is.
func (k *Deck) Shafts() int { return k.shafts }

// Raises reports whether a row raises a shaft. Both are counted from one.
func (k *Deck) Raises(pick, shaft int) bool {
	if pick < 1 || pick > len(k.rows) || shaft < 1 || shaft > k.shafts {
		return false
	}
	return k.rows[pick-1][shaft-1]
}

// Row is the shafts one row raises, in increasing order.
func (k *Deck) Row(pick int) []int {
	if pick < 1 || pick > len(k.rows) {
		return nil
	}
	var out []int
	for shaft, up := range k.rows[pick-1] {
		if up {
			out = append(out, shaft+1)
		}
	}
	return out
}

// Holes is how many holes the whole deck has, which is what a card puncher wants
// to know before it starts.
func (k *Deck) Holes() int {
	total := 0
	for _, row := range k.rows {
		for _, up := range row {
			if up {
				total++
			}
		}
	}
	return total
}

// Equal reports whether two decks raise the same shafts on the same picks.
func (k *Deck) Equal(other *Deck) bool {
	if other == nil || k.shafts != other.shafts || len(k.rows) != len(other.rows) {
		return false
	}
	for pick := range k.rows {
		for shaft := range k.rows[pick] {
			if k.rows[pick][shaft] != other.rows[pick][shaft] {
				return false
			}
		}
	}
	return true
}

// Compile turns a draft into the lift plan for a rising-shed head.
func Compile(d *draft.Draft) (*Deck, error) {
	if d.Picks() == 0 {
		return nil, fmt.Errorf("%s has no picks to compile", d.Name)
	}
	k := &Deck{Name: d.Name, Source: d.Source, shafts: d.Shafts()}
	for pick, treadle := range d.Treadling() {
		if treadle < 1 || treadle > d.Treadles() {
			return nil, fmt.Errorf("%s: pick %d uses treadle %d, and the loom has %d treadles",
				d.Name, pick+1, treadle, d.Treadles())
		}
		row := make([]bool, d.Shafts())
		for _, shaft := range d.TieUp(treadle) {
			if shaft > d.Shafts() {
				return nil, fmt.Errorf("%s: treadle %d moves shaft %d, and the loom has %d shafts",
					d.Name, treadle, shaft, d.Shafts())
			}
			row[shaft-1] = true
		}
		// A sinking-shed tie-up names the shafts that go down. The head raises the
		// others, or it weaves the negative of the drafted cloth.
		if d.Shed() == draft.Sinking {
			for shaft := range row {
				row[shaft] = !row[shaft]
			}
		}
		k.rows = append(k.rows, row)
	}
	return k, nil
}

// Cloth is the cloth this deck would weave on a warp with the given threading. It
// is how a deck is checked against the draft it came from.
func (k *Deck) Cloth(threading []int) (*weave.Cloth, error) {
	if len(threading) == 0 {
		return nil, fmt.Errorf("%s: there is no threading to weave the deck on", k.Name)
	}
	rows := make([][]bool, 0, len(k.rows))
	for _, lifted := range k.rows {
		row := make([]bool, len(threading))
		for end, shaft := range threading {
			if shaft < 1 || shaft > k.shafts {
				return nil, fmt.Errorf("%s: end %d is threaded on shaft %d, and the deck is %d shafts wide",
					k.Name, end+1, shaft, k.shafts)
			}
			row[end] = lifted[shaft-1]
		}
		rows = append(rows, row)
	}
	return weave.FromRows(k.Name+" as punched", rows)
}

// Render prints the deck, one line per pick with a hole for every shaft to be
// raised, shaft one on the left.
func (k *Deck) Render() string {
	var b strings.Builder
	fmt.Fprintf(&b, "# name: %s\n", k.Name)
	fmt.Fprintf(&b, "# size: %d picks by %d shafts, %d holes\n", len(k.rows), k.shafts, k.Holes())
	fmt.Fprintf(&b, "# rows: a hole raises its shaft, shaft one on the left\n")
	for pick, row := range k.rows {
		fmt.Fprintf(&b, "%-6d ", pick+1)
		for _, up := range row {
			if up {
				b.WriteByte(Hole)
			} else {
				b.WriteByte(Blank)
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// Parse reads a deck back from the rows Render wrote, so that a punched deck can
// be checked against the draft it was meant to come from.
func Parse(source string, r io.Reader) (*Deck, error) {
	k := &Deck{Source: source, Name: source}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 32*1024), 1024*1024)
	line := 0
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		if strings.HasPrefix(text, "#") {
			cut := strings.Index(text, ":")
			if cut > 0 && strings.EqualFold(strings.TrimSpace(text[1:cut]), "name") {
				k.Name = strings.TrimSpace(text[cut+1:])
			}
			continue
		}
		fields := strings.Fields(text)
		pattern := fields[len(fields)-1]
		row := make([]bool, 0, len(pattern))
		for _, c := range pattern {
			switch c {
			case Hole:
				row = append(row, true)
			case Blank:
				row = append(row, false)
			default:
				return nil, fmt.Errorf("%s line %d: %q is neither a hole nor a blank",
					source, line, string(c))
			}
		}
		if k.shafts == 0 {
			k.shafts = len(row)
		}
		if len(row) != k.shafts {
			return nil, fmt.Errorf("%s line %d: the row is %d shafts wide and the first row is %d",
				source, line, len(row), k.shafts)
		}
		k.rows = append(k.rows, row)
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %v", source, err)
	}
	if len(k.rows) == 0 {
		return nil, fmt.Errorf("%s: the deck holds no rows", source)
	}
	return k, nil
}

// ParseString reads a deck held in a string.
func ParseString(source, text string) (*Deck, error) {
	return Parse(source, strings.NewReader(text))
}
