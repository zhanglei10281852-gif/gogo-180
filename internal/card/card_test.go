package card

import (
	"strings"
	"testing"

	"loomcard/internal/draft"
	"loomcard/internal/library"
	"loomcard/internal/weave"
)

func read(t *testing.T, name string) *draft.Draft {
	t.Helper()
	d, err := library.Load(name)
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	return d
}

func TestCompileATwill(t *testing.T) {
	d := read(t, "twill22")
	deck, err := Compile(d)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if deck.Picks() != 8 || deck.Shafts() != 4 {
		t.Fatalf("%d picks by %d shafts", deck.Picks(), deck.Shafts())
	}
	if deck.Holes() != 16 {
		t.Fatalf("%d holes, want 16", deck.Holes())
	}
	want := []string{"OO..", ".OO.", "..OO", "O..O", "OO..", ".OO.", "..OO", "O..O"}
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
	if got := deck.Row(1); len(got) != 2 || got[0] != 1 || got[1] != 2 {
		t.Fatalf("pick 1 raises %v, want shafts 1 and 2", got)
	}
	if deck.Row(0) != nil || deck.Row(99) != nil {
		t.Fatalf("a pick that is not there came back as something")
	}
	if deck.Raises(0, 1) || deck.Raises(1, 0) || deck.Raises(1, 9) {
		t.Fatalf("Raises answers for a pick or shaft that is not there")
	}
	rendered := deck.Render()
	for _, want := range []string{
		"# name: 2/2 twill, four shafts",
		"# size: 8 picks by 4 shafts, 16 holes",
		"1      OO..",
		"4      O..O",
	} {
		if !strings.Contains(rendered, want) {
			t.Fatalf("the deck says nothing about %q:\n%s", want, rendered)
		}
	}
}

// TestTheDeckWeavesTheDraftedCloth covers the whole point of compiling: the plan
// the loom is driven by has to make the cloth the draft describes. Weaving the
// deck back on the same threading and comparing is the only check that catches a
// plan which is a perfectly good plan for some other cloth.
func TestTheDeckWeavesTheDraftedCloth(t *testing.T) {
	for _, name := range []string{"plain", "twill22", "satin5", "blocks8"} {
		d := read(t, name)
		drafted, err := weave.Drawdown(d)
		if err != nil {
			t.Fatalf("%s: Drawdown: %v", name, err)
		}
		deck, err := Compile(d)
		if err != nil {
			t.Fatalf("%s: Compile: %v", name, err)
		}
		woven, err := deck.Cloth(d.Threading())
		if err != nil {
			t.Fatalf("%s: Cloth: %v", name, err)
		}
		if !woven.Equal(drafted) {
			t.Fatalf("%s: the deck weaves a different cloth:\n%s\nagainst\n%s\n%v",
				name, woven.Grid(), drafted.Grid(), woven.Differences(drafted, 4))
		}
		if deck.Picks() != d.Picks() {
			t.Fatalf("%s: %d rows for %d picks", name, deck.Picks(), d.Picks())
		}
		if deck.Shafts() != d.Shafts() {
			t.Fatalf("%s: %d shafts wide for a %d shaft loom", name, deck.Shafts(), d.Shafts())
		}
	}
}

func TestADeckReadsBackAsItWasWritten(t *testing.T) {
	d := read(t, "blocks8")
	deck, err := Compile(d)
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	again, err := ParseString("reread", deck.Render())
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !again.Equal(deck) {
		t.Fatalf("the deck came back different:\n%s\n%s", deck.Render(), again.Render())
	}
	if again.Name != "Eight-shaft blocks" {
		t.Fatalf("the name came back as %q", again.Name)
	}
	if again.Picks() != 4 || again.Shafts() != 8 || again.Holes() != deck.Holes() {
		t.Fatalf("%d by %d with %d holes", again.Picks(), again.Shafts(), again.Holes())
	}
	if deck.Equal(nil) {
		t.Fatalf("a deck equals nothing")
	}
	other, err := Compile(read(t, "twill22"))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if deck.Equal(other) {
		t.Fatalf("two different decks compare equal")
	}
}

func TestParseRefusesBrokenDecks(t *testing.T) {
	cases := []struct {
		name string
		text string
		want string
	}{
		{"nothing at all", "# name: empty\n", "holds no rows"},
		{"a stray mark", "1  OX..\n", "neither a hole nor a blank"},
		{"a ragged deck", "1  OO..\n2  OO.\n", "3 shafts wide and the first row is 4"},
	}
	for _, c := range cases {
		_, err := ParseString("deck", c.text)
		if err == nil {
			t.Errorf("%s: no error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want it to mention %q", c.name, err, c.want)
		}
	}
	deck, err := ParseString("hand", "O.\n.O\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if deck.Picks() != 2 || deck.Shafts() != 2 || deck.Holes() != 2 {
		t.Fatalf("%d by %d with %d holes", deck.Picks(), deck.Shafts(), deck.Holes())
	}
}

func TestClothRefusesAThreadingItCannotBeWovenOn(t *testing.T) {
	deck, err := Compile(read(t, "twill22"))
	if err != nil {
		t.Fatalf("Compile: %v", err)
	}
	if _, err := deck.Cloth(nil); err == nil ||
		!strings.Contains(err.Error(), "no threading") {
		t.Fatalf("an empty threading gave %v", err)
	}
	if _, err := deck.Cloth([]int{1, 2, 9}); err == nil ||
		!strings.Contains(err.Error(), "threaded on shaft 9") {
		t.Fatalf("a threading past the deck gave %v", err)
	}
	// The same deck on a different threading makes a different cloth, which is why
	// the threading has to be passed in rather than assumed.
	straight, err := deck.Cloth([]int{1, 2, 3, 4, 1, 2, 3, 4})
	if err != nil {
		t.Fatalf("Cloth: %v", err)
	}
	point, err := deck.Cloth([]int{1, 2, 3, 4, 3, 2, 1, 2})
	if err != nil {
		t.Fatalf("Cloth: %v", err)
	}
	if straight.Equal(point) {
		t.Fatalf("a straight and a point threading gave the same cloth")
	}
}
