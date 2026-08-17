// Package draft holds a weaving draft: the four pieces of information that
// between them say exactly what a loom is to do.
//
// The threading says which shaft each warp end is drawn through. The tie-up says
// which shafts each treadle moves. The treadling says which treadle is used for
// each pick of weft. Those three, plus which way the shed opens, determine every
// crossing in the cloth; the colour orders are decoration on top and are
// optional, because a draft is about interlacement and plenty of drafts are
// written for undyed yarn.
//
// Which way the shed opens matters more than it looks. On a rising-shed loom the
// tie-up names the shafts that go up; on a sinking-shed loom it names the shafts
// that go down, and the same tie-up then stands for the opposite cloth. Drafts
// from books and from other weavers arrive written both ways, so a draft carries
// the convention it was written in and everything downstream has to respect it.
package draft

import (
	"fmt"
	"strconv"
	"strings"
)

// MaxShafts is as many shafts as this tool will read a draft for. It is well past
// any hand loom and past most dobbies.
const MaxShafts = 64

// Shed is which way a loom opens the shed.
type Shed int

// The two conventions a tie-up can be written in.
const (
	// Rising means the tie-up names the shafts that are lifted.
	Rising Shed = iota
	// Sinking means the tie-up names the shafts that are lowered, so the cloth is
	// the other way up from what the tie-up reads like.
	Sinking
)

// String names the convention.
func (s Shed) String() string {
	if s == Sinking {
		return "sinking"
	}
	return "rising"
}

// ColourOrder is a run-length written sequence of colours, as a weaver writes a
// warp: so many ends of one colour, so many of the next, repeating.
type ColourOrder struct {
	runs   []run
	length int
}

type run struct {
	count  int
	colour string
}

// Length is how many ends or picks the order covers before it repeats.
func (o ColourOrder) Length() int { return o.length }

// At is the colour of one end or pick. The order repeats, so it answers for any
// position at all.
func (o ColourOrder) At(i int) string {
	if o.length == 0 {
		return ""
	}
	at := ((i % o.length) + o.length) % o.length
	for _, r := range o.runs {
		if at < r.count {
			return r.colour
		}
		at -= r.count
	}
	return o.runs[len(o.runs)-1].colour
}

// Colours lists the colours the order uses, in the order it first uses them.
func (o ColourOrder) Colours() []string {
	var out []string
	seen := make(map[string]bool)
	for _, r := range o.runs {
		if !seen[r.colour] {
			seen[r.colour] = true
			out = append(out, r.colour)
		}
	}
	return out
}

// Render prints the order the way a weaver writes it.
func (o ColourOrder) Render() string {
	parts := make([]string, 0, len(o.runs))
	for _, r := range o.runs {
		parts = append(parts, fmt.Sprintf("%d %s", r.count, r.colour))
	}
	return strings.Join(parts, ", ")
}

// Draft is one weaving draft.
type Draft struct {
	Source string
	Name   string
	About  string

	shafts    int
	treadles  int
	shed      Shed
	threading []int
	treadling []int
	tieup     [][]int
	tieupLine []int

	warp *ColourOrder
	weft *ColourOrder
}

// Shafts is how many shafts the draft uses.
func (d *Draft) Shafts() int { return d.shafts }

// Treadles is how many treadles the draft uses.
func (d *Draft) Treadles() int { return d.treadles }

// Shed is the convention the tie-up is written in.
func (d *Draft) Shed() Shed { return d.shed }

// Ends is how many warp ends the threading covers before it repeats.
func (d *Draft) Ends() int { return len(d.threading) }

// Picks is how many picks of weft the treadling covers before it repeats.
func (d *Draft) Picks() int { return len(d.treadling) }

// Threading is the shaft each warp end is drawn through, one entry per end, in
// the caller's own copy.
func (d *Draft) Threading() []int {
	out := make([]int, len(d.threading))
	copy(out, d.threading)
	return out
}

// Treadling is the treadle used for each pick, in the caller's own copy.
func (d *Draft) Treadling() []int {
	out := make([]int, len(d.treadling))
	copy(out, d.treadling)
	return out
}

// TieUp is the shafts a treadle moves, in increasing order and in the caller's
// own copy. Whether moving means lifting or lowering is what the shed says.
func (d *Draft) TieUp(treadle int) []int {
	if treadle < 1 || treadle > len(d.tieup) {
		return nil
	}
	held := d.tieup[treadle-1]
	out := make([]int, len(held))
	copy(out, held)
	return out
}

// Moves reports whether a treadle moves a shaft.
func (d *Draft) Moves(treadle, shaft int) bool {
	for _, s := range d.TieUp(treadle) {
		if s == shaft {
			return true
		}
	}
	return false
}

// WarpColours is the colour order of the warp. It answers with nothing when the
// draft names none, which is ordinary: a structural draft says how the cloth
// interlaces and leaves the colour to whoever weaves it.
func (d *Draft) WarpColours() *ColourOrder { return d.warp }

// WeftColours is the colour order of the weft, or nothing when the draft names
// none.
func (d *Draft) WeftColours() *ColourOrder { return d.weft }

// Coloured reports whether the draft carries colour orders for both warp and
// weft, which is what drawing it in colour needs.
func (d *Draft) Coloured() bool { return d.warp != nil && d.weft != nil }

// Summary prints what the draft holds.
func (d *Draft) Summary() string {
	var b strings.Builder
	fmt.Fprintf(&b, "draft     %s\n", d.Name)
	if d.About != "" {
		fmt.Fprintf(&b, "about     %s\n", d.About)
	}
	fmt.Fprintf(&b, "source    %s\n", d.Source)
	fmt.Fprintf(&b, "loom      %d shafts, %d treadles, %s shed\n", d.shafts, d.treadles, d.shed)
	fmt.Fprintf(&b, "repeat    %d ends by %d picks\n", d.Ends(), d.Picks())
	fmt.Fprintf(&b, "threading %s\n", numbers(d.threading))
	for treadle := 1; treadle <= d.treadles; treadle++ {
		fmt.Fprintf(&b, "tieup %-3d %s\n", treadle, numbers(d.tieup[treadle-1]))
	}
	fmt.Fprintf(&b, "treadling %s\n", numbers(d.treadling))
	if d.warp != nil {
		fmt.Fprintf(&b, "warp      %s\n", d.warp.Render())
	} else {
		fmt.Fprintf(&b, "warp      no colour order given\n")
	}
	if d.weft != nil {
		fmt.Fprintf(&b, "weft      %s\n", d.weft.Render())
	} else {
		fmt.Fprintf(&b, "weft      no colour order given\n")
	}
	return b.String()
}

func numbers(values []int) string {
	parts := make([]string, 0, len(values))
	for _, v := range values {
		parts = append(parts, strconv.Itoa(v))
	}
	if len(parts) == 0 {
		return "(none)"
	}
	return strings.Join(parts, " ")
}
