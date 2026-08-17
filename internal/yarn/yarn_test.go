package yarn

import (
	"math"
	"strings"
	"testing"
)

func TestRequirementUndoesItsOwnAllowances(t *testing.T) {
	plans := []Plan{
		{Length: 72, Width: 22, WarpSett: 24, WeftSett: 24, TakeUp: 0.08, Shrinkage: 0.05},
		{Length: 12, Width: 6, WarpSett: 30, WeftSett: 30, TakeUp: 0, Shrinkage: 0},
		{Length: 300, Width: 40, WarpSett: 12, WeftSett: 10, TakeUp: 0.15, Shrinkage: 0.12, Waste: 40},
		{Length: 1, Width: 1, WarpSett: 60, WeftSett: 60, TakeUp: 0.5, Shrinkage: 0.4, Waste: 1},
	}
	for _, plan := range plans {
		e, err := Requirement(plan)
		if err != nil {
			t.Fatalf("%+v: %v", plan, err)
		}
		if !e.Consistent() {
			t.Fatalf("%+v weaves %.6f inches and %.6f was asked for",
				plan, e.FinishedLength, plan.Length)
		}
		if math.Abs(e.FinishedLength-plan.Length) > Tolerance {
			t.Fatalf("%+v: finished length %.6f, want %.6f", plan, e.FinishedLength, plan.Length)
		}
		if e.WovenLength < plan.Length {
			t.Fatalf("%+v: the cloth on the loom is %.4f and the finished cloth %.4f",
				plan, e.WovenLength, plan.Length)
		}
		if e.Ends <= 0 || e.Picks <= 0 || e.WarpTotal <= 0 || e.WeftTotal <= 0 {
			t.Fatalf("%+v: %+v", plan, e)
		}
	}
}

func TestTheAllowancesAddThread(t *testing.T) {
	bare := Plan{Length: 72, Width: 22, WarpSett: 24, WeftSett: 24}
	plain, err := Requirement(bare)
	if err != nil {
		t.Fatalf("Requirement: %v", err)
	}
	// With no allowances at all, one warp end is the cloth plus the loom waste.
	if math.Abs(plain.WarpLength-(72+LoomWaste)) > 1e-9 {
		t.Fatalf("warp length %.6f, want %.6f", plain.WarpLength, 72+LoomWaste)
	}
	if math.Abs(plain.WeftLength-22) > 1e-9 {
		t.Fatalf("weft length %.6f, want 22", plain.WeftLength)
	}
	if plain.Ends != 528 || plain.Picks != 1728 {
		t.Fatalf("%d ends and %d picks, want 528 and 1728", plain.Ends, plain.Picks)
	}

	// Take-up and shrinkage each lengthen the warp, and both together lengthen it
	// more than either alone.
	takeUp := bare
	takeUp.TakeUp = 0.08
	shrink := bare
	shrink.Shrinkage = 0.05
	both := bare
	both.TakeUp, both.Shrinkage = 0.08, 0.05
	var lengths []float64
	for _, plan := range []Plan{bare, takeUp, shrink, both} {
		e, err := Requirement(plan)
		if err != nil {
			t.Fatalf("Requirement: %v", err)
		}
		lengths = append(lengths, e.WarpLength)
	}
	if !(lengths[0] < lengths[1] && lengths[0] < lengths[2] &&
		lengths[1] < lengths[3] && lengths[2] < lengths[3]) {
		t.Fatalf("the allowances do not each add thread: %v", lengths)
	}
	// An eight per cent take-up divides rather than multiplies, so it adds a little
	// over eight per cent.
	e, err := Requirement(takeUp)
	if err != nil {
		t.Fatalf("Requirement: %v", err)
	}
	if got := e.WarpLength - LoomWaste; math.Abs(got-72/0.92) > 1e-9 {
		t.Fatalf("the woven length is %.6f, want %.6f", got, 72/0.92)
	}
	if got := e.WarpLength - LoomWaste; got <= 72*1.08 {
		t.Fatalf("undoing an eight per cent take-up gave %.6f, no more than adding it would", got)
	}
}

func TestLoomWasteIsThreadThatIsNeverWoven(t *testing.T) {
	plan := Plan{Length: 72, Width: 22, WarpSett: 24, WeftSett: 24, TakeUp: 0.08, Shrinkage: 0.05}
	usual, err := Requirement(plan)
	if err != nil {
		t.Fatalf("Requirement: %v", err)
	}
	plan.Waste = 60
	longer, err := Requirement(plan)
	if err != nil {
		t.Fatalf("Requirement: %v", err)
	}
	if math.Abs(longer.WarpLength-usual.WarpLength-(60-LoomWaste)) > 1e-9 {
		t.Fatalf("the extra waste added %.6f, want %.6f",
			longer.WarpLength-usual.WarpLength, 60-LoomWaste)
	}
	// Waste lengthens the warp and changes nothing else.
	if longer.WeftLength != usual.WeftLength || longer.Ends != usual.Ends || longer.Picks != usual.Picks {
		t.Fatalf("the waste changed something it should not have")
	}
	if !longer.Consistent() || math.Abs(longer.WovenLength-usual.WovenLength) > 1e-9 {
		t.Fatalf("the waste changed how much cloth the warp makes")
	}
}

func TestRequirementRefusesPlansItCannotCost(t *testing.T) {
	sound := Plan{Length: 72, Width: 22, WarpSett: 24, WeftSett: 24}
	cases := []struct {
		name  string
		spoil func(Plan) Plan
		want  string
	}{
		{"no length", func(p Plan) Plan { p.Length = 0; return p }, "inches long"},
		{"no width", func(p Plan) Plan { p.Width = 0; return p }, "inches wide"},
		{"no sett", func(p Plan) Plan { p.WarpSett = 0; return p }, "ends and"},
		{"no picks", func(p Plan) Plan { p.WeftSett = -2; return p }, "picks per inch"},
		{"take-up of one", func(p Plan) Plan { p.TakeUp = 1; return p }, "take-up allowance"},
		{"negative take-up", func(p Plan) Plan { p.TakeUp = -0.1; return p }, "take-up allowance"},
		{"shrinkage of one", func(p Plan) Plan { p.Shrinkage = 1.2; return p }, "shrinkage allowance"},
		{"negative waste", func(p Plan) Plan { p.Waste = -5; return p }, "loom waste"},
	}
	for _, c := range cases {
		_, err := Requirement(c.spoil(sound))
		if err == nil {
			t.Errorf("%s was accepted", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want it to mention %q", c.name, err, c.want)
		}
	}
}

func TestRenderSaysWhatItWorkedOut(t *testing.T) {
	e, err := Requirement(Plan{
		Length: 72, Width: 22, WarpSett: 24, WeftSett: 24, TakeUp: 0.08, Shrinkage: 0.05,
	})
	if err != nil {
		t.Fatalf("Requirement: %v", err)
	}
	text := e.Render()
	for _, want := range []string{
		"cloth     72.0 by 22.0 inches finished",
		"sett      24.0 ends and 24.0 picks per inch",
		"allow     8.0% take-up, 5.0% shrinkage, 27.0 inches loom waste",
		"warp      528 ends of 109.38 inches = 1604.2 yards",
		"weft      1728 picks of 25.17 inches = 1208.2 yards",
		"total     2812.5 yards",
		"check     this warp weaves 75.79 inches, 72.00 inches once washed",
		"verdict   the estimate makes the cloth that was asked for",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("the estimate says nothing about %q:\n%s", want, text)
		}
	}
	// An estimate whose arithmetic does not come back to the cloth that was asked
	// for says so instead of passing.
	short := e
	short.FinishedLength = 60
	if short.Consistent() {
		t.Fatalf("a finished length of 60 against a plan of 72 was called consistent")
	}
	if !strings.Contains(short.Render(), "a shortfall of 16.7%") {
		t.Fatalf("the shortfall is not reported:\n%s", short.Render())
	}
}
