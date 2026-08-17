package render

import (
	"strconv"
	"strings"
	"testing"

	"loomcard/internal/draft"
	"loomcard/internal/library"
	"loomcard/internal/weave"
)

func read(t *testing.T, name string) (*draft.Draft, *weave.Cloth) {
	t.Helper()
	d, err := library.Load(name)
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	c, err := weave.Drawdown(d)
	if err != nil {
		t.Fatalf("drawdown %s: %v", name, err)
	}
	return d, c
}

func TestStructureDrawsTheInterlacement(t *testing.T) {
	_, c := read(t, "twill22")
	drawn := Structure(c)
	for _, want := range []string{
		"cloth     2/2 twill, four shafts",
		"repeat    8 picks by 8 ends (# warp over, . weft over)",
		"1  ##..##..",
		"2  .##..##.",
		"3  ..##..##",
		"4  #..##..#",
		"8  #..##..#",
	} {
		if !strings.Contains(drawn, want) {
			t.Fatalf("the drawing says nothing about %q:\n%s", want, drawn)
		}
	}
	// The pick numbers are lined up, which for ten picks means two columns.
	_, satin := read(t, "satin5")
	drawn = Structure(satin)
	if !strings.Contains(drawn, "\n 1  ") || !strings.Contains(drawn, "\n10  ") {
		t.Fatalf("the pick numbers are not lined up:\n%s", drawn)
	}
}

func TestThreadingDrawsTheDraftOnPaper(t *testing.T) {
	d, _ := read(t, "twill22")
	drawn := Threading(d)
	for _, want := range []string{
		"threading (shaft 4 at the top)",
		"   4  ---x---x",
		"   1  x---x---",
		"tie-up (rising shed, shaft 4 at the top)",
		"   4  --xx",
		"   1  x--x",
		"treadling",
		"   1  x---",
		"   8  ---x",
	} {
		if !strings.Contains(drawn, want) {
			t.Fatalf("the drawing says nothing about %q:\n%s", want, drawn)
		}
	}
	// A sinking-shed draft says so where the tie-up is drawn, because that is where
	// it changes what the reader is looking at.
	sink, _ := read(t, "twill13sink")
	if !strings.Contains(Threading(sink), "tie-up (sinking shed") {
		t.Fatalf("the tie-up does not say which way the shed opens:\n%s", Threading(sink))
	}
}

func TestColouredDrawsWhicheverThreadIsOnTop(t *testing.T) {
	d, c := read(t, "twill22")
	drawn, err := Coloured(c, d)
	if err != nil {
		t.Fatalf("Coloured: %v", err)
	}
	for _, want := range []string{
		"warp      4 navy, 4 cream",
		"weft      8 navy",
		"colours   a=cream b=navy",
		"1  bbbbaabb",
		"3  bbbbbbaa",
	} {
		if !strings.Contains(drawn, want) {
			t.Fatalf("the drawing says nothing about %q:\n%s", want, drawn)
		}
	}
	// Every crossing is drawn in the colour of the thread on top: the first four
	// ends are navy warp on navy weft, so nothing shows there whatever the
	// structure does, and the cream shows only where the warp is up.
	grid := drawnRows(drawn)
	if len(grid) != c.Picks() {
		t.Fatalf("%d rows drawn for %d picks:\n%s", len(grid), c.Picks(), drawn)
	}
	for pick := 1; pick <= c.Picks(); pick++ {
		body := grid[pick-1]
		for end := 1; end <= c.Ends(); end++ {
			cream := body[end-1] == 'a'
			wantCream := end > 4 && c.Up(pick, end)
			if cream != wantCream {
				t.Fatalf("pick %d end %d is drawn %q; up=%v",
					pick, end, string(body[end-1]), c.Up(pick, end))
			}
		}
	}
}

func TestColouredUsesADifferentLetterForEachColour(t *testing.T) {
	d, err := draft.ParseString("many.wif",
		"shafts 2\ntreadles 2\nthreading 1 2 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n"+
			"warp 1 red 1 white 1 blue 1 green\nweft 1 black 1 yellow\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	c, err := weave.Drawdown(d)
	if err != nil {
		t.Fatalf("Drawdown: %v", err)
	}
	drawn, err := Coloured(c, d)
	if err != nil {
		t.Fatalf("Coloured: %v", err)
	}
	// The key is in alphabetical order so that it is stable from run to run.
	if !strings.Contains(drawn, "colours   a=black b=blue c=green d=red e=white f=yellow") {
		t.Fatalf("the key reads wrong:\n%s", drawn)
	}
	marks := map[byte]bool{}
	for _, row := range drawnRows(drawn) {
		for _, mark := range []byte(row) {
			marks[mark] = true
		}
	}
	if len(marks) < 4 {
		t.Fatalf("only %d colours were drawn:\n%s", len(marks), drawn)
	}
}

// drawnRows pulls the numbered rows out of a drawing and hands back just the
// cells, so that a test can read the picture the way an eye does.
func drawnRows(drawn string) []string {
	var out []string
	for _, line := range strings.Split(drawn, "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			continue
		}
		if _, err := strconv.Atoi(fields[0]); err != nil {
			continue
		}
		out = append(out, fields[1])
	}
	return out
}
