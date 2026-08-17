// Package render draws a draft and the cloth it makes.
//
// Two drawings are useful and they answer different questions. The structural one
// shows the interlacement and nothing else, which is what tells you whether the
// cloth will hold together. The coloured one shows what will come off the loom,
// which is a different thing entirely: a colour-and-weave effect can turn a plain
// weave into a check that looks nothing like its structure.
//
// The coloured drawing needs colour orders for both warp and weft, and plenty of
// drafts carry neither. That is not a fault in the draft; a structural draft is
// about interlacement and leaves the colour to whoever weaves it.
package render

import (
	"fmt"
	"sort"
	"strings"

	"loomcard/internal/draft"
	"loomcard/internal/weave"
)

// Warp and Weft are how a structural drawing marks a crossing.
const (
	WarpMark = '#'
	WeftMark = '.'
)

// Structure draws the interlacement, first pick at the top, first end on the
// left.
func Structure(c *weave.Cloth) string {
	var b strings.Builder
	fmt.Fprintf(&b, "cloth     %s\n", c.Name)
	fmt.Fprintf(&b, "repeat    %d picks by %d ends (%c warp over, %c weft over)\n",
		c.Picks(), c.Ends(), WarpMark, WeftMark)
	width := len(fmt.Sprintf("%d", c.Picks()))
	for pick := 1; pick <= c.Picks(); pick++ {
		fmt.Fprintf(&b, "%*d  ", width, pick)
		for end := 1; end <= c.Ends(); end++ {
			if c.Up(pick, end) {
				b.WriteByte(WarpMark)
			} else {
				b.WriteByte(WeftMark)
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// Threading draws the threading, the tie-up and the treadling the way a draft is
// written on paper: the threading along the top, the tie-up at the corner and the
// treadling down the side.
func Threading(d *draft.Draft) string {
	var b strings.Builder
	threading := d.Threading()
	treadling := d.Treadling()
	fmt.Fprintf(&b, "threading (shaft %d at the top)\n", d.Shafts())
	for shaft := d.Shafts(); shaft >= 1; shaft-- {
		fmt.Fprintf(&b, "  %2d  ", shaft)
		for _, on := range threading {
			if on == shaft {
				b.WriteByte('x')
			} else {
				b.WriteByte('-')
			}
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "tie-up (%s shed, shaft %d at the top)\n", d.Shed(), d.Shafts())
	for shaft := d.Shafts(); shaft >= 1; shaft-- {
		fmt.Fprintf(&b, "  %2d  ", shaft)
		for treadle := 1; treadle <= d.Treadles(); treadle++ {
			if d.Moves(treadle, shaft) {
				b.WriteByte('x')
			} else {
				b.WriteByte('-')
			}
		}
		b.WriteByte('\n')
	}
	fmt.Fprintf(&b, "treadling\n")
	for pick, treadle := range treadling {
		fmt.Fprintf(&b, "  %2d  ", pick+1)
		for t := 1; t <= d.Treadles(); t++ {
			if t == treadle {
				b.WriteByte('x')
			} else {
				b.WriteByte('-')
			}
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// Coloured draws what comes off the loom: at each crossing, the colour of
// whichever thread is on top. It needs colour orders for both warp and weft and
// says so when the draft has none.
func Coloured(c *weave.Cloth, d *draft.Draft) (string, error) {
	warp, weft := d.WarpColours(), d.WeftColours()
	if warp == nil || weft == nil {
		return "", fmt.Errorf("%s names no colour order, so it can only be drawn as structure", d.Name)
	}
	marks, legend := palette(append(warp.Colours(), weft.Colours()...))
	var b strings.Builder
	fmt.Fprintf(&b, "cloth     %s\n", c.Name)
	fmt.Fprintf(&b, "repeat    %d picks by %d ends\n", c.Picks(), c.Ends())
	fmt.Fprintf(&b, "warp      %s\n", warp.Render())
	fmt.Fprintf(&b, "weft      %s\n", weft.Render())
	fmt.Fprintf(&b, "colours   %s\n", legend)
	width := len(fmt.Sprintf("%d", c.Picks()))
	for pick := 1; pick <= c.Picks(); pick++ {
		fmt.Fprintf(&b, "%*d  ", width, pick)
		for end := 1; end <= c.Ends(); end++ {
			colour := weft.At(pick - 1)
			if c.Up(pick, end) {
				colour = warp.At(end - 1)
			}
			b.WriteByte(marks[colour])
		}
		b.WriteByte('\n')
	}
	return b.String(), nil
}

// palette gives each colour a letter to be drawn with, and prints the key.
func palette(colours []string) (map[string]byte, string) {
	seen := make(map[string]bool)
	var names []string
	for _, colour := range colours {
		if !seen[colour] {
			seen[colour] = true
			names = append(names, colour)
		}
	}
	sort.Strings(names)
	marks := make(map[string]byte, len(names))
	parts := make([]string, 0, len(names))
	for i, name := range names {
		mark := byte('?')
		if i < len(letters) {
			mark = letters[i]
		}
		marks[name] = mark
		parts = append(parts, fmt.Sprintf("%c=%s", mark, name))
	}
	return marks, strings.Join(parts, " ")
}

const letters = "abcdefghijklmnopqrstuvwxyz"
