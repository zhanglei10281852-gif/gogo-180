// Package yarn works out how much thread a piece of cloth needs.
//
// Two allowances make this less obvious than it looks. Take-up is the thread that
// disappears into the crossings: the warp goes over and under the weft, so a yard
// of cloth eats more than a yard of warp. Shrinkage is what the cloth does when it
// comes off the loom and is washed. Both are quoted as a share of the finished
// measurement, so both are undone by dividing rather than by multiplying, and both
// have to be undone before the loom waste is added, because loom waste is thread
// that is never woven at all.
package yarn

import (
	"fmt"
	"math"
	"strings"
)

// LoomWaste is the length of warp taken up by the knots at either end, the
// threading and the last few inches that cannot be woven. It is a length, not a
// share, because it depends on the loom and not on the cloth.
const LoomWaste = 27.0

// Plan is the cloth that is wanted.
type Plan struct {
	// Length and Width are the finished cloth, in inches.
	Length float64
	Width  float64
	// WarpSett is warp ends per inch, WeftSett picks per inch, both in the
	// finished cloth.
	WarpSett float64
	WeftSett float64
	// TakeUp and Shrinkage are shares of the finished measurement.
	TakeUp    float64
	Shrinkage float64
	// Waste is the loom waste in inches. Zero means the usual allowance.
	Waste float64
}

// Estimate is what the plan needs.
type Estimate struct {
	Plan Plan

	// Ends is how many warp ends to wind, Picks how many to weave.
	Ends  int
	Picks int
	// WarpLength is the length of one warp end on the loom, in inches, waste
	// included. WeftLength is the length of one pick, in inches.
	WarpLength float64
	WeftLength float64
	// WarpTotal and WeftTotal are the whole requirement in yards.
	WarpTotal float64
	WeftTotal float64
	// WovenLength is how much cloth the warp will actually make once the waste is
	// taken off, and FinishedLength is what that comes to after washing. The
	// second of those has to come back to the length that was asked for.
	WovenLength    float64
	FinishedLength float64
}

// Tolerance is how far the finished length may fall from the length asked for
// before the estimate has contradicted itself. It is a thousandth of an inch.
const Tolerance = 1e-3

// Consistent reports whether the estimate makes the cloth that was asked for.
func (e Estimate) Consistent() bool {
	return math.Abs(e.FinishedLength-e.Plan.Length) <= Tolerance
}

// Requirement works out what a plan needs.
func Requirement(plan Plan) (Estimate, error) {
	if plan.Length <= 0 {
		return Estimate{}, fmt.Errorf("the cloth is %g inches long", plan.Length)
	}
	if plan.Width <= 0 {
		return Estimate{}, fmt.Errorf("the cloth is %g inches wide", plan.Width)
	}
	if plan.WarpSett <= 0 || plan.WeftSett <= 0 {
		return Estimate{}, fmt.Errorf("the sett is %g ends and %g picks per inch",
			plan.WarpSett, plan.WeftSett)
	}
	for name, share := range map[string]float64{"take-up": plan.TakeUp, "shrinkage": plan.Shrinkage} {
		if share < 0 || share >= 1 {
			return Estimate{}, fmt.Errorf("the %s allowance is %g; it is a share of the finished cloth and has to be under one",
				name, share)
		}
	}
	if plan.Waste < 0 {
		return Estimate{}, fmt.Errorf("the loom waste is %g inches", plan.Waste)
	}
	waste := plan.Waste
	if waste == 0 {
		waste = LoomWaste
	}

	e := Estimate{Plan: plan}
	// The sett is quoted on the finished cloth, so the thread counts come straight
	// off the finished measurements.
	e.Ends = int(math.Ceil(plan.Width * plan.WarpSett))
	e.Picks = int(math.Ceil(plan.Length * plan.WeftSett))
	// The cloth on the loom is wider and longer than the finished cloth by the
	// shrinkage, and each thread is longer again by the take-up.
	loomWidth := plan.Width / (1 - plan.Shrinkage)
	loomLength := plan.Length / (1 - plan.Shrinkage)
	e.WarpLength = loomLength/(1-plan.TakeUp) + waste
	e.WeftLength = loomWidth / (1 - plan.TakeUp)
	e.WarpTotal = float64(e.Ends) * e.WarpLength / 36
	e.WeftTotal = float64(e.Picks) * e.WeftLength / 36

	// The same arithmetic run backwards: this is the cloth the warp will make.
	e.WovenLength = (e.WarpLength - waste) * (1 - plan.TakeUp)
	e.FinishedLength = e.WovenLength * (1 - plan.Shrinkage)
	return e, nil
}

// Render prints the estimate.
func (e Estimate) Render() string {
	waste := e.Plan.Waste
	if waste == 0 {
		waste = LoomWaste
	}
	var b strings.Builder
	fmt.Fprintf(&b, "cloth     %.1f by %.1f inches finished\n", e.Plan.Length, e.Plan.Width)
	fmt.Fprintf(&b, "sett      %.1f ends and %.1f picks per inch\n", e.Plan.WarpSett, e.Plan.WeftSett)
	fmt.Fprintf(&b, "allow     %.1f%% take-up, %.1f%% shrinkage, %.1f inches loom waste\n",
		100*e.Plan.TakeUp, 100*e.Plan.Shrinkage, waste)
	fmt.Fprintf(&b, "warp      %d ends of %.2f inches = %.1f yards\n", e.Ends, e.WarpLength, e.WarpTotal)
	fmt.Fprintf(&b, "weft      %d picks of %.2f inches = %.1f yards\n", e.Picks, e.WeftLength, e.WeftTotal)
	fmt.Fprintf(&b, "total     %.1f yards\n", e.WarpTotal+e.WeftTotal)
	fmt.Fprintf(&b, "check     this warp weaves %.2f inches, %.2f inches once washed\n",
		e.WovenLength, e.FinishedLength)
	if e.Consistent() {
		fmt.Fprintf(&b, "verdict   the estimate makes the cloth that was asked for\n")
	} else {
		fmt.Fprintf(&b, "verdict   the estimate makes %.2f inches of cloth and %.2f was asked for, a shortfall of %.1f%%\n",
			e.FinishedLength, e.Plan.Length, 100*(e.Plan.Length-e.FinishedLength)/e.Plan.Length)
	}
	return b.String()
}
