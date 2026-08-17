package draft

import (
	"strings"
	"testing"
)

const twill = `# name: 2/2 twill
# about: balanced and firm
# shed: rising
shafts 4
treadles 4
threading 1 2 3 4
threading 1 2 3 4
tieup 1 1 2
tieup 2 2 3
tieup 3 3 4
tieup 4 4 1
treadling 1 2 3 4 1 2 3 4
warp 4 navy 4 cream
weft 8 navy
`

func TestParseReadsADraft(t *testing.T) {
	d, err := ParseString("twill.wif", twill)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if d.Name != "2/2 twill" || d.About != "balanced and firm" || d.Source != "twill.wif" {
		t.Fatalf("name=%q about=%q source=%q", d.Name, d.About, d.Source)
	}
	if d.Shafts() != 4 || d.Treadles() != 4 {
		t.Fatalf("%d shafts, %d treadles", d.Shafts(), d.Treadles())
	}
	if d.Shed() != Rising || d.Shed().String() != "rising" {
		t.Fatalf("shed=%v", d.Shed())
	}
	if d.Ends() != 8 || d.Picks() != 8 {
		t.Fatalf("%d ends, %d picks; the two threading lines should join up", d.Ends(), d.Picks())
	}
	if got := numbers(d.Threading()); got != "1 2 3 4 1 2 3 4" {
		t.Fatalf("threading=%q", got)
	}
	if got := numbers(d.Treadling()); got != "1 2 3 4 1 2 3 4" {
		t.Fatalf("treadling=%q", got)
	}
	// The tie-up comes back in increasing order however it was written.
	for treadle, want := range map[int]string{1: "1 2", 2: "2 3", 3: "3 4", 4: "1 4"} {
		if got := numbers(d.TieUp(treadle)); got != want {
			t.Fatalf("treadle %d moves %q, want %q", treadle, got, want)
		}
	}
	if d.TieUp(0) != nil || d.TieUp(5) != nil {
		t.Fatalf("a treadle that is not there came back as something")
	}
	if !d.Moves(1, 2) || d.Moves(1, 3) || d.Moves(9, 1) {
		t.Fatalf("Moves is wrong")
	}
	if !d.Coloured() {
		t.Fatalf("the draft carries both colour orders")
	}

	// What is handed out belongs to the caller.
	threading := d.Threading()
	threading[0] = 99
	if d.Threading()[0] != 1 {
		t.Fatalf("writing into the threading reached the draft")
	}
	treadling := d.Treadling()
	treadling[0] = 99
	if d.Treadling()[0] != 1 {
		t.Fatalf("writing into the treadling reached the draft")
	}
	tieup := d.TieUp(1)
	tieup[0] = 99
	if d.TieUp(1)[0] != 1 {
		t.Fatalf("writing into the tie-up reached the draft")
	}

	summary := d.Summary()
	for _, want := range []string{
		"draft     2/2 twill",
		"loom      4 shafts, 4 treadles, rising shed",
		"repeat    8 ends by 8 picks",
		"threading 1 2 3 4 1 2 3 4",
		"tieup 1   1 2",
		"warp      4 navy, 4 cream",
		"weft      8 navy",
	} {
		if !strings.Contains(summary, want) {
			t.Fatalf("the summary says nothing about %q:\n%s", want, summary)
		}
	}
}

func TestADraftWithNoColourOrder(t *testing.T) {
	d, err := ParseString("plain.wif",
		"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if d.WarpColours() != nil || d.WeftColours() != nil {
		t.Fatalf("a draft with no colour lines should carry no colour order")
	}
	if d.Coloured() {
		t.Fatalf("Coloured should be false")
	}
	if d.Name != "plain.wif" {
		t.Fatalf("a draft with no name should be called after its source, got %q", d.Name)
	}
	summary := d.Summary()
	if strings.Count(summary, "no colour order given") != 2 {
		t.Fatalf("the summary should say so twice:\n%s", summary)
	}
}

func TestOneSidedColourOrder(t *testing.T) {
	d, err := ParseString("half.wif",
		"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\nwarp 2 red\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if d.WarpColours() == nil {
		t.Fatalf("the warp colour order was not read")
	}
	if d.WeftColours() != nil {
		t.Fatalf("the weft has no colour order and should come back as nothing")
	}
	if d.Coloured() {
		t.Fatalf("a draft needs both colour orders to be drawn in colour")
	}
}

func TestColourOrderRepeats(t *testing.T) {
	d, err := ParseString("stripes.wif",
		"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n"+
			"warp 2 red 1 white 3 blue\nweft 1 white\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	warp := d.WarpColours()
	if warp.Length() != 6 {
		t.Fatalf("length=%d, want 6", warp.Length())
	}
	want := []string{"red", "red", "white", "blue", "blue", "blue"}
	for i, colour := range want {
		if got := warp.At(i); got != colour {
			t.Fatalf("end %d is %q, want %q", i+1, got, colour)
		}
		// The order repeats in both directions.
		if got := warp.At(i + 6); got != colour {
			t.Fatalf("end %d of the next repeat is %q, want %q", i+1, got, colour)
		}
		if got := warp.At(i - 6); got != colour {
			t.Fatalf("end %d of the repeat before is %q, want %q", i+1, got, colour)
		}
	}
	if got := strings.Join(warp.Colours(), ","); got != "red,white,blue" {
		t.Fatalf("colours=%q, want them in the order they are first used", got)
	}
	if got := warp.Render(); got != "2 red, 1 white, 3 blue" {
		t.Fatalf("render=%q", got)
	}
	if got := d.WeftColours().At(3); got != "white" {
		t.Fatalf("a one-colour weft gives %q at every pick", got)
	}
}

func TestSinkingShed(t *testing.T) {
	d, err := ParseString("sink.wif",
		"# shed: sinking\nshafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if d.Shed() != Sinking || d.Shed().String() != "sinking" {
		t.Fatalf("shed=%v", d.Shed())
	}
	if !strings.Contains(d.Summary(), "sinking shed") {
		t.Fatalf("the summary does not say which way the shed opens:\n%s", d.Summary())
	}
}

func TestParseRefusesDraftsNoLoomCouldBeDressedFrom(t *testing.T) {
	const good = "shafts 4\ntreadles 4\nthreading 1 2 3 4\ntieup 1 1 2\ntieup 2 2 3\n" +
		"tieup 3 3 4\ntieup 4 1 4\ntreadling 1 2 3 4\n"
	if _, err := ParseString("good.wif", good); err != nil {
		t.Fatalf("the sound draft was refused: %v", err)
	}
	cases := []struct {
		name string
		text string
		want string
	}{
		{"no shafts", "treadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n",
			"does not say how many shafts"},
		{"no treadles", "shafts 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n",
			"does not say how many treadles"},
		{"no threading", "shafts 2\ntreadles 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n",
			"no threading"},
		{"no treadling", "shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\n",
			"no treadling"},
		{"end on a shaft that is not there",
			"shafts 2\ntreadles 2\nthreading 1 2 3\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n",
			"end 3 on shaft 3"},
		{"a shaft with nothing on it",
			"shafts 4\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n",
			"no end is threaded on shaft 3"},
		{"treadle that is not there",
			"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 3\n",
			"treadle 3 on pick 2"},
		{"treadle never tied up",
			"shafts 2\ntreadles 3\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n",
			"treadle 3 is never tied up"},
		{"a gap in the tie-up",
			"shafts 2\ntreadles 3\nthreading 1 2\ntieup 1 1\ntieup 3 2\ntreadling 1 2\n",
			"treadle 2 is never tied up"},
		{"more tie-ups than treadles",
			"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 2\ntieup 3 1\ntreadling 1 2\n",
			"treadle 3 is tied up and the loom has 2 treadles"},
		{"tie-up on a shaft that is not there",
			"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 2 3\ntreadling 1 2\n",
			"treadle 2 moves shaft 3"},
		{"a treadle that moves every shaft",
			"shafts 4\ntreadles 4\nthreading 1 2 3 4\ntieup 1 1 2\ntieup 2 2 3\n" +
				"tieup 3 1 2 3 4\ntieup 4 1 4\ntreadling 1 2 3 4\n",
			"treadle 3 moves all 4 shafts"},
		{"the same shaft twice on one treadle",
			"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1 1\ntieup 2 2\ntreadling 1 2\n",
			"names shaft 1 twice"},
		{"a treadle tied up twice",
			"shafts 2\ntreadles 2\nthreading 1 2\ntieup 1 1\ntieup 1 2\ntieup 2 2\ntreadling 1 2\n",
			"already tied up on line 4"},
		{"a shed that is neither", "# shed: floating\nshafts 2\ntreadles 2\n", "rising or sinking"},
		{"an unknown keyword", "sheds 2\n", "not a draft keyword"},
		{"shafts twice", "shafts 2\nshafts 4\n", "shafts is given twice"},
		{"one shaft", "shafts 1\n", "at least two"},
		{"far too many shafts", "shafts 400\n", "past the 64"},
		{"shafts not a number", "shafts four\n", "not a whole number"},
		{"a threading of nothing", "shafts 2\nthreading\n", "threading names nothing"},
		{"a shaft counted from nought",
			"shafts 2\ntreadles 2\nthreading 0 1\ntieup 1 1\ntieup 2 2\ntreadling 1 2\n",
			"counted from one"},
		{"a tie-up with no shafts", "shafts 2\ntreadles 2\ntieup 1\n", "takes a treadle and the shafts"},
		{"odd colour fields", "shafts 2\ntreadles 2\nwarp 4 navy 4\n", "pairs of a count and a colour"},
		{"a colour run of nothing", "shafts 2\ntreadles 2\nwarp 0 navy\n", "a run has to be at least one"},
	}
	for _, c := range cases {
		_, err := ParseString("broken.wif", c.text)
		if err == nil {
			t.Errorf("%s: no error", c.name)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want it to mention %q", c.name, err, c.want)
		}
	}
}
