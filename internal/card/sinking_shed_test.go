package card

import (
	"strings"
	"testing"

	"loomcard/internal/library"
	"loomcard/internal/weave"
)

// TestCompilingASinkingShedDraft covers the draft written the other way round. On
// a sinking-shed loom the treadle pulls shafts down, so the tie-up records the
// shafts that go down; on a rising-shed head the shafts that have to be raised are
// all the others. Drafts arrive written both ways, out of books and out of other
// weavers' notebooks, and the convention is part of the draft rather than
// something the reader is expected to have applied already. Compiled without
// turning it over, the plan weaves the negative of the drafted cloth: every
// crossing is the wrong way up, a warp-faced twill comes out weft-faced, and there
// is nothing in the plan itself to say so.
func TestCompilingASinkingShedDraft(t *testing.T) {
	d, err := library.Load("twill13sink")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if d.Shed().String() != "sinking" {
		t.Fatalf("this draft is written for a sinking shed, got %s", d.Shed())
	}
	// The tie-up is one shaft per treadle: on a sinking-shed loom that one shaft is
	// the one that goes down.
	for treadle := 1; treadle <= d.Treadles(); treadle++ {
		if got := d.TieUp(treadle); len(got) != 1 || got[0] != treadle {
			t.Fatalf("treadle %d moves %v, want just shaft %d", treadle, got, treadle)
		}
	}

	deck, err := Compile(d)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if deck.Picks() != 8 || deck.Shafts() != 4 {
		t.Fatalf("%d picks by %d shafts", deck.Picks(), deck.Shafts())
	}
	// Three shafts of four are raised on every pick, not one.
	if deck.Holes() != 24 {
		t.Fatalf("the deck has %d holes, want 24: three shafts rise on each of eight picks",
			deck.Holes())
	}
	want := []string{".OOO", "O.OO", "OO.O", "OOO.", ".OOO", "O.OO", "OO.O", "OOO."}
	for pick, row := range want {
		var b strings.Builder
		for shaft := 1; shaft <= deck.Shafts(); shaft++ {
			if deck.Raises(pick+1, shaft) {
				b.WriteByte(Hole)
			} else {
				b.WriteByte(Blank)
			}
		}
		if b.String() != row {
			t.Fatalf("pick %d reads %q, want %q", pick+1, b.String(), row)
		}
	}
	if got := deck.Row(1); len(got) != 3 || got[0] != 2 || got[1] != 3 || got[2] != 4 {
		t.Fatalf("pick 1 raises %v, want shafts 2, 3 and 4", got)
	}

	// And the plan weaves the cloth the draft describes, which is the check that
	// matters: a three-quarter warp face, not a quarter.
	drafted, err := weave.Drawdown(d)
	if err != nil {
		t.Fatalf("Drawdown: %v", err)
	}
	woven, err := deck.Cloth(d.Threading())
	if err != nil {
		t.Fatalf("Cloth: %v", err)
	}
	if !woven.Equal(drafted) {
		t.Fatalf("the plan weaves a different cloth:\n%sagainst the draft\n%s%v",
			woven.Grid(), drafted.Grid(), woven.Differences(drafted, 6))
	}
	if got := woven.WarpFaced(); got != 0.75 {
		t.Fatalf("the woven cloth is %.4f warp, want three quarters", got)
	}
	if got, want := woven.Grid(), ".###.###\n#.###.##\n##.###.#\n###.###.\n"+
		".###.###\n#.###.##\n##.###.#\n###.###.\n"; got != want {
		t.Fatalf("the cloth came out as\n%swant\n%s", got, want)
	}

	// A rising-shed draft is compiled straight through, so the two conventions are
	// not simply swapped: the same tie-up read as rising gives the other deck.
	rising, err := library.Load("twill22")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	risingDeck, err := Compile(rising)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if risingDeck.Holes() != 16 {
		t.Fatalf("the rising deck has %d holes, want 16", risingDeck.Holes())
	}
	risingDrafted, err := weave.Drawdown(rising)
	if err != nil {
		t.Fatalf("Drawdown: %v", err)
	}
	risingWoven, err := risingDeck.Cloth(rising.Threading())
	if err != nil {
		t.Fatalf("Cloth: %v", err)
	}
	if !risingWoven.Equal(risingDrafted) {
		t.Fatalf("the rising-shed plan weaves a different cloth")
	}

	// Every draft on the shelf compiles to a plan that weaves it, whichever way its
	// tie-up was written.
	for _, name := range library.Names() {
		held, err := library.Load(name)
		if err != nil {
			continue
		}
		cloth, err := weave.Drawdown(held)
		if err != nil {
			t.Fatalf("%s: Drawdown: %v", name, err)
		}
		plan, err := Compile(held)
		if err != nil {
			t.Fatalf("%s: Compile: %v", name, err)
		}
		back, err := plan.Cloth(held.Threading())
		if err != nil {
			t.Fatalf("%s: Cloth: %v", name, err)
		}
		if !back.Equal(cloth) {
			t.Fatalf("%s (%s shed): the plan weaves a different cloth:\n%v",
				name, held.Shed(), back.Differences(cloth, 4))
		}
	}
}
