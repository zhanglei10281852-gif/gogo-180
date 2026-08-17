package stability

import (
	"strings"
	"testing"

	"loomcard/internal/library"
	"loomcard/internal/weave"
)

func cloth(t *testing.T, name string) *weave.Cloth {
	t.Helper()
	d, err := library.Load(name)
	if err != nil {
		t.Fatalf("load %s: %v", name, err)
	}
	c, err := weave.Drawdown(d)
	if err != nil {
		t.Fatalf("drawdown %s: %v", name, err)
	}
	return c
}

func TestLongestFloatsOfTheLibrary(t *testing.T) {
	cases := []struct {
		draft      string
		warp, weft int
	}{
		{"plain", 1, 1},
		{"twill22", 2, 2},
		{"satin5", 4, 1},
		{"twill13sink", 3, 1},
	}
	for _, c := range cases {
		warp, weft := Longest(cloth(t, c.draft))
		if warp != c.warp || weft != c.weft {
			t.Errorf("%s: longest floats are %d warp and %d weft, want %d and %d",
				c.draft, warp, weft, c.warp, c.weft)
		}
	}
}

// TestFloatsRunRoundTheRepeat covers the join between one repeat and the next. A
// drawdown is a rectangle but the cloth is not: the last end of the repeat is
// followed by the first end of the next one, so a run that reaches the edge
// carries on. Measured inside the rectangle only, the longest float in this
// structure comes out a thread short, which is exactly the difference between a
// cloth that holds its sett and one that does not.
func TestFloatsRunRoundTheRepeat(t *testing.T) {
	c := cloth(t, "blocks8")
	if c.Picks() != 4 || c.Ends() != 8 {
		t.Fatalf("%d picks by %d ends", c.Picks(), c.Ends())
	}
	// Pick 3 reads .####... : the weft is on top at ends 6, 7, 8 and again at end 1,
	// which is four ends in a row once the repeat is allowed to carry on.
	if got := strings.Join(row(c, 3), ""); got != ".####..." {
		t.Fatalf("pick 3 reads %q", got)
	}
	warp, weft := Longest(c)
	if weft != 4 {
		t.Fatalf("the longest weft float is %d ends, want 4", weft)
	}
	if warp != 3 {
		t.Fatalf("the longest warp float is %d picks, want 3", warp)
	}

	over := Over(c, 3)
	if len(over) != 1 {
		t.Fatalf("%d floats run past three threads, want 1: %v", len(over), over)
	}
	if over[0].Kind != Weft || over[0].Length != 4 || over[0].Pick != 3 || over[0].End != 6 {
		t.Fatalf("the float is %+v, want a weft float of 4 on pick 3 starting at end 6", over[0])
	}
	if got := over[0].String(); got != "weft float of 4 ends on pick 3, starting at end 6" {
		t.Fatalf("it reads %q", got)
	}

	// A warp float that wraps is found the same way: end 5 is up on picks 3, 4 and
	// 1, which is three picks running.
	if got := strings.Join(column(c, 5), ""); got != "#.##" {
		t.Fatalf("end 5 reads %q", got)
	}
	found := false
	for _, f := range All(c) {
		if f.Kind == Warp && f.End == 5 {
			if f.Length != 3 || f.Pick != 3 {
				t.Fatalf("end 5 has %+v, want a float of 3 starting at pick 3", f)
			}
			found = true
		}
	}
	if !found {
		t.Fatalf("no warp float was found on end 5")
	}

	report := Report(c, 3)
	for _, want := range []string{
		"longest   3 picks of warp float, 4 ends of weft float",
		"over      1 float runs past the limit",
		"weft float of 4 ends on pick 3, starting at end 6",
		"the longest float is 4 threads",
	} {
		if !strings.Contains(report, want) {
			t.Fatalf("the report says nothing about %q:\n%s", want, report)
		}
	}
	// A limit of four accepts the same cloth.
	if len(Over(c, 4)) != 0 {
		t.Fatalf("a limit of four flagged something: %v", Over(c, 4))
	}
	if !strings.Contains(Report(c, 4), "no float runs past the limit") {
		t.Fatalf("a limit of four still complains:\n%s", Report(c, 4))
	}
}

func TestAThreadThatNeverInterlacesIsOneFloatAllTheWayRound(t *testing.T) {
	// End 2 is up on every pick, so it is never caught at all, and picks 1 and 2
	// pass over three of the four ends once the repeat carries on.
	c, err := weave.FromRows("loose", [][]bool{
		{false, true, false, false},
		{false, true, false, false},
		{true, true, false, true},
	})
	if err != nil {
		t.Fatalf("FromRows: %v", err)
	}
	warp, weft := Longest(c)
	if warp != 3 {
		t.Fatalf("the longest warp float is %d, want the 3 picks of the end that never goes down", warp)
	}
	if weft != 3 {
		t.Fatalf("the longest weft float is %d, want 3", weft)
	}
	solid := 0
	for _, f := range All(c) {
		if f.Length == 3 {
			solid++
		}
	}
	if solid != 3 {
		t.Fatalf("%d floats run three threads, want 3", solid)
	}
	if len(Over(c, 2)) != 3 {
		t.Fatalf("%d floats run past two threads, want 3", len(Over(c, 2)))
	}
	// The end that never interlaces is one float all the way round, with no place
	// in the repeat where it starts.
	for _, f := range All(c) {
		if f.Kind == Warp && f.End == 2 {
			if f.Length != 3 || f.Pick != 1 {
				t.Fatalf("end 2 has %+v, want one float of 3 starting at pick 1", f)
			}
		}
	}
}

func TestFloatsAreSortedLongestFirst(t *testing.T) {
	c := cloth(t, "satin5")
	over := Over(c, 3)
	if len(over) != 20 {
		t.Fatalf("%d floats run past three threads, want 20", len(over))
	}
	for i := 1; i < len(over); i++ {
		if over[i].Length > over[i-1].Length {
			t.Fatalf("float %d is longer than the one before it", i)
		}
	}
	for _, f := range over {
		if f.Kind != Warp || f.Length != 4 {
			t.Fatalf("a satin should be over the limit on its warp floats only, got %+v", f)
		}
	}
	if Warp.String() != "warp" || Weft.String() != "weft" {
		t.Fatalf("the directions are named %q and %q", Warp.String(), Weft.String())
	}
	report := Report(c, 3)
	if !strings.Contains(report, "face      80.0% warp") {
		t.Fatalf("a warp-faced satin should say so:\n%s", report)
	}
	if !strings.Contains(report, "... and 8 more") {
		t.Fatalf("the report should say how many floats it left out:\n%s", report)
	}
}

func TestAFirmClothIsPassed(t *testing.T) {
	for _, name := range []string{"plain", "twill22", "twill13sink"} {
		c := cloth(t, name)
		if got := Over(c, Limit); len(got) != 0 {
			t.Errorf("%s was flagged: %v", name, got)
		}
		if !strings.Contains(Report(c, Limit), "will hold its sett") {
			t.Errorf("%s: the report does not pass it:\n%s", name, Report(c, Limit))
		}
	}
}

func row(c *weave.Cloth, pick int) []string {
	out := make([]string, 0, c.Ends())
	for end := 1; end <= c.Ends(); end++ {
		if c.Up(pick, end) {
			out = append(out, "#")
		} else {
			out = append(out, ".")
		}
	}
	return out
}

func column(c *weave.Cloth, end int) []string {
	out := make([]string, 0, c.Picks())
	for pick := 1; pick <= c.Picks(); pick++ {
		if c.Up(pick, end) {
			out = append(out, "#")
		} else {
			out = append(out, ".")
		}
	}
	return out
}
