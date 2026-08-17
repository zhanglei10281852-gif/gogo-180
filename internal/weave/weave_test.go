package weave

import (
	"math"
	"strings"
	"testing"

	"loomcard/internal/draft"
)

const twill = `# name: 2/2 twill
shafts 4
treadles 4
threading 1 2 3 4 1 2 3 4
tieup 1 1 2
tieup 2 2 3
tieup 3 3 4
tieup 4 1 4
treadling 1 2 3 4 1 2 3 4
`

// The same 1/3 twill written both ways round: the tie-up of the second names the
// shafts that go down, so it stands for the opposite cloth.
const risingTwill = `# name: 1/3 rising
shafts 4
treadles 4
threading 1 2 3 4
tieup 1 1
tieup 2 2
tieup 3 3
tieup 4 4
treadling 1 2 3 4
`

const sinkingTwill = `# name: 3/1 sinking
# shed: sinking
shafts 4
treadles 4
threading 1 2 3 4
tieup 1 1
tieup 2 2
tieup 3 3
tieup 4 4
treadling 1 2 3 4
`

func read(t *testing.T, name, text string) *draft.Draft {
	t.Helper()
	d, err := draft.ParseString(name, text)
	if err != nil {
		t.Fatalf("Parse %s: %v", name, err)
	}
	return d
}

func cloth(t *testing.T, name, text string) *Cloth {
	t.Helper()
	c, err := Drawdown(read(t, name, text))
	if err != nil {
		t.Fatalf("Drawdown %s: %v", name, err)
	}
	return c
}

func TestDrawdownOfATwill(t *testing.T) {
	c := cloth(t, "twill.wif", twill)
	if c.Picks() != 8 || c.Ends() != 8 {
		t.Fatalf("%d picks by %d ends", c.Picks(), c.Ends())
	}
	want := strings.Join([]string{
		"##..##..",
		".##..##.",
		"..##..##",
		"#..##..#",
		"##..##..",
		".##..##.",
		"..##..##",
		"#..##..#",
	}, "\n") + "\n"
	if got := c.Grid(); got != want {
		t.Fatalf("the twill came out as\n%swant\n%s", got, want)
	}
	if got := c.WarpFaced(); math.Abs(got-0.5) > 1e-12 {
		t.Fatalf("a balanced twill is %.4f warp, want a half", got)
	}
}

// TestEachPickHasItsOwnRow covers the drawdown row by row. Every pick has its own
// crossings, and the whole point of a drawdown is that they differ: a twill moves
// its line along by one end each pick, and a cloth in which every pick reads the
// same is not a twill at all.
func TestEachPickHasItsOwnRow(t *testing.T) {
	c := cloth(t, "twill.wif", twill)
	rows := make([]string, 0, c.Picks())
	for pick := 1; pick <= c.Picks(); pick++ {
		var b strings.Builder
		for _, up := range c.Row(pick) {
			if up {
				b.WriteByte('#')
			} else {
				b.WriteByte('.')
			}
		}
		rows = append(rows, b.String())
	}
	if rows[0] == rows[1] {
		t.Fatalf("picks 1 and 2 read the same: %q", rows[0])
	}
	distinct := map[string]bool{}
	for _, row := range rows {
		distinct[row] = true
	}
	if len(distinct) != 4 {
		t.Fatalf("the eight picks come to %d different rows, want 4: %v", len(distinct), rows)
	}
	// The line moves along by one end each pick and comes back after four.
	for pick := 1; pick <= c.Picks(); pick++ {
		for end := 1; end <= c.Ends(); end++ {
			if c.Up(pick, end) != c.Up(pick+1, end+1) {
				t.Fatalf("the twill line breaks between pick %d end %d and pick %d end %d",
					pick, end, pick+1, end+1)
			}
		}
	}
	// A row handed out belongs to the caller.
	row := c.Row(1)
	row[0] = !row[0]
	if c.Row(1)[0] == row[0] {
		t.Fatalf("writing into a row reached the cloth")
	}
	column := c.Column(1)
	column[0] = !column[0]
	if c.Column(1)[0] == column[0] {
		t.Fatalf("writing into a column reached the cloth")
	}
}

func TestASinkingShedTieUpMeansTheOppositeCloth(t *testing.T) {
	rising := cloth(t, "rising.wif", risingTwill)
	sinking := cloth(t, "sinking.wif", sinkingTwill)
	if got, want := rising.Grid(), "#...\n.#..\n..#.\n...#\n"; got != want {
		t.Fatalf("the rising draft came out as\n%swant\n%s", got, want)
	}
	if got, want := sinking.Grid(), ".###\n#.##\n##.#\n###.\n"; got != want {
		t.Fatalf("the sinking draft came out as\n%swant\n%s", got, want)
	}
	// The two are exact opposites, crossing by crossing.
	for pick := 1; pick <= 4; pick++ {
		for end := 1; end <= 4; end++ {
			if rising.Up(pick, end) == sinking.Up(pick, end) {
				t.Fatalf("pick %d end %d reads the same in both", pick, end)
			}
		}
	}
	if math.Abs(rising.WarpFaced()-0.25) > 1e-12 || math.Abs(sinking.WarpFaced()-0.75) > 1e-12 {
		t.Fatalf("faces are %.4f and %.4f, want a quarter and three quarters",
			rising.WarpFaced(), sinking.WarpFaced())
	}
}

func TestTheClothRepeatsInBothDirections(t *testing.T) {
	c := cloth(t, "twill.wif", twill)
	for pick := 1; pick <= c.Picks(); pick++ {
		for end := 1; end <= c.Ends(); end++ {
			if c.Up(pick, end) != c.Up(pick+c.Picks(), end) {
				t.Fatalf("pick %d does not repeat", pick)
			}
			if c.Up(pick, end) != c.Up(pick, end+c.Ends()) {
				t.Fatalf("end %d does not repeat", end)
			}
			if c.Up(pick, end) != c.Up(pick-c.Picks(), end-c.Ends()) {
				t.Fatalf("the cloth does not repeat backwards at pick %d end %d", pick, end)
			}
		}
	}
	if got := strings.Join(boolsToStrings(c.Row(1)), ""); got != strings.Join(boolsToStrings(c.Row(9)), "") {
		t.Fatalf("row 1 and row 9 differ")
	}
}

func boolsToStrings(values []bool) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = "."
		if v {
			out[i] = "#"
		}
	}
	return out
}

func TestEqualAndDifferences(t *testing.T) {
	c := cloth(t, "twill.wif", twill)
	same := cloth(t, "twill.wif", twill)
	if !c.Equal(same) {
		t.Fatalf("two drawdowns of the same draft differ")
	}
	if c.Equal(nil) {
		t.Fatalf("a cloth equals nothing")
	}
	if len(c.Differences(same, 4)) != 0 {
		t.Fatalf("identical cloths differ: %v", c.Differences(same, 4))
	}
	other := cloth(t, "rising.wif", risingTwill)
	if c.Equal(other) {
		t.Fatalf("a 2/2 twill equals a 1/3 twill")
	}
	differences := other.Differences(cloth(t, "sinking.wif", sinkingTwill), 4)
	if len(differences) != 5 {
		t.Fatalf("%d differences reported, want four and a note that there are more: %v",
			len(differences), differences)
	}
	if differences[len(differences)-1] != "... and more" {
		t.Fatalf("the list does not say it was cut short: %v", differences)
	}
	if !strings.Contains(differences[0], "pick 1 end 1") ||
		!strings.Contains(differences[0], "warp over") ||
		!strings.Contains(differences[0], "weft over") {
		t.Fatalf("the first difference reads %q", differences[0])
	}
	sized := c.Differences(other, 4)
	if len(sized) != 1 || !strings.Contains(sized[0], "8 picks by 8 ends") {
		t.Fatalf("cloths of different sizes gave %v", sized)
	}
	if got := c.Differences(nil, 4); len(got) != 1 {
		t.Fatalf("comparing with nothing gave %v", got)
	}
}

func TestFromRows(t *testing.T) {
	c, err := FromRows("hand", [][]bool{{true, false}, {false, true}})
	if err != nil {
		t.Fatalf("FromRows: %v", err)
	}
	if c.Picks() != 2 || c.Ends() != 2 || c.Grid() != "#.\n.#\n" {
		t.Fatalf("%d by %d:\n%s", c.Picks(), c.Ends(), c.Grid())
	}
	rows := [][]bool{{true, false}, {false, true}}
	c, err = FromRows("hand", rows)
	if err != nil {
		t.Fatalf("FromRows: %v", err)
	}
	rows[0][0] = false
	if !c.Up(1, 1) {
		t.Fatalf("FromRows kept the caller's rows instead of copying them")
	}
	for _, c := range []struct {
		name string
		rows [][]bool
	}{
		{"no picks", nil},
		{"no ends", [][]bool{{}}},
		{"ragged", [][]bool{{true, false}, {true}}},
	} {
		if _, err := FromRows("hand", c.rows); err == nil {
			t.Errorf("%s was accepted", c.name)
		}
	}
}
