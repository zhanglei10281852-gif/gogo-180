// Package stability measures the floats in a cloth.
//
// A float is a run of crossings where one thread passes over several of the other
// without being caught. Short floats give a firm cloth; long ones give a cloth
// that snags, slips and wears through at the floats, and past a few threads it
// will not hold its sett at all. Judging a draft comes down to finding the
// longest float in it.
//
// A drawdown is one repeat of a cloth that goes on repeating, so the floats do
// too. A run that reaches the last pick of the repeat carries straight on into
// the first pick of the next one, and a float measured only inside the rectangle
// is not the float that is in the cloth. Every run here is therefore measured
// round the repeat.
package stability

import (
	"fmt"
	"sort"
	"strings"

	"loomcard/internal/weave"
)

// Limit is the longest float this tool calls firm without comment. Three is the
// usual rule of thumb at a plain sett: a satin is deliberately looser and says so,
// but a structure that was meant to be firm and is not wants looking at.
const Limit = 3

// Kind is which thread is floating.
type Kind int

// The two directions a float can run in.
const (
	// Warp means a warp end passing over several picks.
	Warp Kind = iota
	// Weft means a pick passing over several warp ends.
	Weft
)

// String names the direction.
func (k Kind) String() string {
	if k == Weft {
		return "weft"
	}
	return "warp"
}

// Float is one run of uncaught crossings.
type Float struct {
	Kind Kind
	// Pick and End are where the run starts, counted from one.
	Pick   int
	End    int
	Length int
}

// String describes the float the way the report prints it.
func (f Float) String() string {
	if f.Kind == Warp {
		return fmt.Sprintf("warp float of %d picks on end %d, starting at pick %d",
			f.Length, f.End, f.Pick)
	}
	return fmt.Sprintf("weft float of %d ends on pick %d, starting at end %d",
		f.Length, f.Pick, f.End)
}

// All lists every float in the cloth: the warp floats end by end, then the weft
// floats pick by pick.
func All(c *weave.Cloth) []Float {
	var out []Float
	for end := 1; end <= c.Ends(); end++ {
		for _, r := range runs(c.Column(end), true) {
			out = append(out, Float{Kind: Warp, End: end, Pick: r.start + 1, Length: r.length})
		}
	}
	for pick := 1; pick <= c.Picks(); pick++ {
		for _, r := range runs(c.Row(pick), false) {
			out = append(out, Float{Kind: Weft, Pick: pick, End: r.start + 1, Length: r.length})
		}
	}
	return out
}

// Longest is the longest warp float and the longest weft float in a cloth.
func Longest(c *weave.Cloth) (warp, weft int) {
	for _, f := range All(c) {
		if f.Kind == Warp && f.Length > warp {
			warp = f.Length
		}
		if f.Kind == Weft && f.Length > weft {
			weft = f.Length
		}
	}
	return warp, weft
}

// Over lists the floats longer than a limit, longest first.
func Over(c *weave.Cloth, limit int) []Float {
	var out []Float
	for _, f := range All(c) {
		if f.Length > limit {
			out = append(out, f)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].Length != out[j].Length {
			return out[i].Length > out[j].Length
		}
		if out[i].Kind != out[j].Kind {
			return out[i].Kind < out[j].Kind
		}
		if out[i].Pick != out[j].Pick {
			return out[i].Pick < out[j].Pick
		}
		return out[i].End < out[j].End
	})
	return out
}

type span struct {
	start  int
	length int
}

// runs finds the runs of one value in a line of cloth.
//
// The cloth repeats, so the line is a ring rather than a row: a run begins where
// the crossing before it differs, wherever that is, and is then measured forward
// round the ring. That is what makes a run straddling the join between one repeat
// and the next come out whole instead of as two short pieces.
func runs(line []bool, want bool) []span {
	n := len(line)
	if n == 0 {
		return nil
	}
	// A line that never changes is one float all the way round, and no crossing in
	// it begins a run.
	same := true
	for i := 1; i < n; i++ {
		if line[i] != line[0] {
			same = false
			break
		}
	}
	if same {
		if line[0] == want {
			return []span{{start: 0, length: n}}
		}
		return nil
	}
	var out []span
	for at := 0; at < n; at++ {
		if line[at] != want || line[ring(at-1, n)] == want {
			continue
		}
		length := 0
		for length < n && line[ring(at+length, n)] == want {
			length++
		}
		out = append(out, span{start: at, length: length})
	}
	return out
}

func ring(i, n int) int {
	return ((i % n) + n) % n
}

// Count counts threads in words, so that a report reads like a sentence rather
// than like a template.
func Count(n int, thing string) string {
	if n == 1 {
		return fmt.Sprintf("1 %s", thing)
	}
	return fmt.Sprintf("%d %ss", n, thing)
}

// Running says how many floats run past a limit.
func Running(n int) string {
	if n == 1 {
		return "1 float runs"
	}
	return fmt.Sprintf("%d floats run", n)
}

// Report prints the floats a cloth has and what they mean for it.
func Report(c *weave.Cloth, limit int) string {
	warp, weft := Longest(c)
	over := Over(c, limit)
	var b strings.Builder
	fmt.Fprintf(&b, "cloth     %s\n", c.Name)
	fmt.Fprintf(&b, "repeat    %d picks by %d ends\n", c.Picks(), c.Ends())
	fmt.Fprintf(&b, "face      %.1f%% warp\n", 100*c.WarpFaced())
	fmt.Fprintf(&b, "longest   %s of warp float, %s of weft float\n",
		Count(warp, "pick"), Count(weft, "end"))
	fmt.Fprintf(&b, "limit     %d\n", limit)
	if len(over) == 0 {
		fmt.Fprintf(&b, "verdict   no float runs past the limit; the cloth will hold its sett\n")
		return b.String()
	}
	fmt.Fprintf(&b, "over      %s past the limit\n", Running(len(over)))
	shown := over
	if len(shown) > 12 {
		shown = shown[:12]
	}
	for _, f := range shown {
		fmt.Fprintf(&b, "          %s\n", f)
	}
	if len(over) > len(shown) {
		fmt.Fprintf(&b, "          ... and %d more\n", len(over)-len(shown))
	}
	longest := warp
	if weft > longest {
		longest = weft
	}
	fmt.Fprintf(&b, "verdict   the longest float is %d threads; sett the cloth closer or catch the floats\n",
		longest)
	return b.String()
}
