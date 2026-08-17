package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func run(args ...string) (string, string, int) {
	var out, errs bytes.Buffer
	code := Run(args, &out, &errs)
	return out.String(), errs.String(), code
}

func TestDraftsCommand(t *testing.T) {
	out, _, code := run("drafts")
	if code != ExitOK {
		t.Fatalf("exit %d", code)
	}
	for _, want := range []string{"plain", "twill22", "satin5", "blocks8", "twill13sink", "twill22bad"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the list says nothing about %q:\n%s", want, out)
		}
	}
	if _, _, code := run("drafts", "extra"); code != ExitUsage {
		t.Fatalf("an argument to drafts gave exit %d", code)
	}
}

func TestDraftCommand(t *testing.T) {
	out, _, code := run("draft", "-draft", "twill22")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"draft     2/2 twill, four shafts",
		"loom      4 shafts, 4 treadles, rising shed",
		"repeat    8 ends by 8 picks",
		"threading (shaft 4 at the top)",
		"tie-up (rising shed, shaft 4 at the top)",
		"treadling",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the draft report says nothing about %q:\n%s", want, out)
		}
	}
}

func TestClothCommand(t *testing.T) {
	out, _, code := run("cloth", "-draft", "twill22")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{"1  ##..##..", "4  #..##..#", "# warp over"} {
		if !strings.Contains(out, want) {
			t.Fatalf("the cloth says nothing about %q:\n%s", want, out)
		}
	}

	// In colour, the same cloth is drawn in the colours of whichever thread is on
	// top, which is a different picture from the structure.
	coloured, _, code := run("cloth", "-draft", "twill22", "-colour")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, coloured)
	}
	for _, want := range []string{"colours   a=cream b=navy", "1  bbbbaabb", "warp      4 navy, 4 cream"} {
		if !strings.Contains(coloured, want) {
			t.Fatalf("the coloured cloth says nothing about %q:\n%s", want, coloured)
		}
	}
	if strings.Contains(coloured, "##..") {
		t.Fatalf("the coloured drawing still shows the structure:\n%s", coloured)
	}
}

func TestFloatsCommand(t *testing.T) {
	out, _, code := run("floats", "-draft", "twill22")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"longest   2 picks of warp float, 2 ends of weft float",
		"no float runs past the limit",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the float report says nothing about %q:\n%s", want, out)
		}
	}

	// A satin is loose on purpose and is reported as such, which is a finding and
	// not a success.
	satin, _, code := run("floats", "-draft", "satin5")
	if code != ExitProblem {
		t.Fatalf("a satin gave exit %d: %s", code, satin)
	}
	for _, want := range []string{
		"face      80.0% warp",
		"longest   4 picks of warp float, 1 end of weft float",
		"20 floats run past the limit",
	} {
		if !strings.Contains(satin, want) {
			t.Fatalf("the satin report says nothing about %q:\n%s", want, satin)
		}
	}
	// Sett for a satin, and the same cloth passes.
	loose, _, code := run("floats", "-draft", "satin5", "-limit", "4")
	if code != ExitOK {
		t.Fatalf("a limit of four gave exit %d: %s", code, loose)
	}
	if !strings.Contains(loose, "no float runs past the limit") {
		t.Fatalf("a limit of four still complains:\n%s", loose)
	}
	if _, _, code := run("floats", "-draft", "satin5", "-limit", "0"); code != ExitUsage {
		t.Fatalf("a limit of nought gave exit %d", code)
	}
}

func TestCardsCommand(t *testing.T) {
	out, _, code := run("cards", "-draft", "twill22")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"# size: 8 picks by 4 shafts, 16 holes",
		"1      OO..",
		"3      ..OO",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the deck says nothing about %q:\n%s", want, out)
		}
	}
	wide, _, code := run("cards", "-draft", "blocks8")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, wide)
	}
	if !strings.Contains(wide, "# size: 4 picks by 8 shafts, 16 holes") {
		t.Fatalf("the wide deck reads wrong:\n%s", wide)
	}
}

func TestYarnCommand(t *testing.T) {
	out, _, code := run("yarn", "-draft", "twill22", "-length", "72", "-width", "22",
		"-sett", "24", "-picks", "24")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"draft     2/2 twill, four shafts",
		"cloth     72.0 by 22.0 inches finished",
		"warp      528 ends of 109.38 inches = 1604.2 yards",
		"total     2812.5 yards",
		"verdict   the estimate makes the cloth that was asked for",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the estimate says nothing about %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "taken from the structure") {
		t.Fatalf("a sett was given and should not have been guessed:\n%s", out)
	}

	// With no sett given, one is taken from the structure: a plain weave wants more
	// room between its threads than a long-float satin does.
	guessed, _, code := run("yarn", "-draft", "plain")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, guessed)
	}
	if !strings.Contains(guessed, "sett      taken from the structure, not given") {
		t.Fatalf("the guess is not reported:\n%s", guessed)
	}
	if !strings.Contains(guessed, "20.0 ends and 20.0 picks per inch") {
		t.Fatalf("a plain weave should be set at 20:\n%s", guessed)
	}
	satin, _, code := run("yarn", "-draft", "satin5")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, satin)
	}
	if !strings.Contains(satin, "30.0 ends and 30.0 picks per inch") {
		t.Fatalf("a satin should be set closer:\n%s", satin)
	}
	if _, _, code := run("yarn", "-draft", "twill22", "-length", "0"); code != ExitUsage {
		t.Fatalf("a cloth of no length gave exit %d", code)
	}
}

func TestCheckCommand(t *testing.T) {
	out, _, code := run("check", "-draft", "plain")
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	for _, want := range []string{
		"draft     Plain weave, two shafts",
		"1  #.#.#.#.",
		"longest   1 pick of warp float, 1 end of weft float",
		"# size: 8 picks by 2 shafts, 8 holes",
		"plan      the lift plan weaves the drafted cloth",
		"punch     the deck reads back as it was written",
		"verdict   the draft is sound, the cloth is firm and the lift plan matches it",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("the check says nothing about %q:\n%s", want, out)
		}
	}
	// The sections come in the order the work is done in.
	summary := strings.Index(out, "draft     Plain weave")
	floats := strings.Index(out, "longest   1 pick")
	plan := strings.Index(out, "plan      the lift plan")
	verdict := strings.Index(out, "verdict   the draft is sound")
	if !(summary < floats && floats < plan && plan < verdict) {
		t.Fatalf("the sections are out of order: %d %d %d %d", summary, floats, plan, verdict)
	}

	// A draft whose lift plan is right but whose cloth is not firm is a finding.
	blocks, _, code := run("check", "-draft", "blocks8")
	if code != ExitProblem {
		t.Fatalf("blocks8 gave exit %d: %s", code, blocks)
	}
	if !strings.Contains(blocks, "plan      the lift plan weaves the drafted cloth") {
		t.Fatalf("the lift plan should still match:\n%s", blocks)
	}
	if !strings.Contains(blocks, "verdict   the draft compiles but 1 float runs past 3 threads") {
		t.Fatalf("the verdict reads wrong:\n%s", blocks)
	}
	// Sett it closer and the same draft passes.
	closer, _, code := run("check", "-draft", "blocks8", "-limit", "4")
	if code != ExitOK {
		t.Fatalf("a limit of four gave exit %d: %s", code, closer)
	}
	if !strings.Contains(closer, "the draft is sound") {
		t.Fatalf("the verdict reads wrong:\n%s", closer)
	}
}

// TestAMistypedDraftIsRefusedAsADraft covers where the blame goes. A tie-up with
// every shaft on one treadle is a draft that cannot be woven, not a command line
// that cannot be read, so it is an answer rather than a usage error.
func TestAMistypedDraftIsRefusedAsADraft(t *testing.T) {
	for _, command := range []string{"draft", "cloth", "floats", "cards", "check"} {
		out, errs, code := run(command, "-draft", "twill22bad")
		if code != ExitProblem {
			t.Fatalf("%s gave exit %d\nout: %s\nerr: %s", command, code, out, errs)
		}
		if !strings.Contains(out, "treadle 3 moves all 4 shafts") {
			t.Fatalf("%s does not say what is wrong with the draft:\n%s", command, out)
		}
		if errs != "" {
			t.Fatalf("%s wrote to the error stream: %s", command, errs)
		}
	}
	// A draft that is not there is a different matter and is a usage error.
	out, errs, code := run("check", "-draft", "herringbone")
	if code != ExitUsage {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(errs, "there is no draft called") {
		t.Fatalf("the complaint reads %q", errs)
	}
}

func TestCommandsReadFilesToo(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "hand.wif")
	if err := os.WriteFile(path, []byte(
		"# name: Hand draft\nshafts 2\ntreadles 2\nthreading 1 2 1 2\n"+
			"tieup 1 1\ntieup 2 2\ntreadling 1 2\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	out, _, code := run("check", "-file", path)
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, out)
	}
	if !strings.Contains(out, "Hand draft") || !strings.Contains(out, "the draft is sound") {
		t.Fatalf("the hand-written draft did not check out:\n%s", out)
	}
	drawn, _, code := run("cloth", "-file", path)
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, drawn)
	}
	if !strings.Contains(drawn, "1  #.#.") {
		t.Fatalf("the cloth was not drawn:\n%s", drawn)
	}
	cards, _, code := run("cards", "-file", path)
	if code != ExitOK {
		t.Fatalf("exit %d: %s", code, cards)
	}
	if !strings.Contains(cards, "# size: 2 picks by 2 shafts, 2 holes") {
		t.Fatalf("the deck reads wrong:\n%s", cards)
	}

	broken := filepath.Join(dir, "broken.wif")
	if err := os.WriteFile(broken, []byte("shafts 2\ntreadles 2\n"), 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	out, _, code = run("draft", "-file", broken)
	if code != ExitProblem {
		t.Fatalf("a draft with no threading gave exit %d: %s", code, out)
	}
	if !strings.Contains(out, "no threading") {
		t.Fatalf("the complaint reads %q", out)
	}
}

func TestUsageErrors(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{"nothing at all", nil},
		{"an unknown command", []string{"weave"}},
		{"an unknown option", []string{"draft", "-drafts", "twill22"}},
		{"a stray argument", []string{"draft", "twill22"}},
		{"no source", []string{"draft"}},
		{"both sources", []string{"draft", "-draft", "twill22", "-file", "hand.wif"}},
		{"a file that is not there", []string{"draft", "-file", "no-such-file.wif"}},
		{"a draft that is not on the shelf", []string{"cloth", "-draft", "herringbone"}},
	}
	for _, c := range cases {
		out, errs, code := run(c.args...)
		if code != ExitUsage {
			t.Errorf("%s: exit %d\nout: %s\nerr: %s", c.name, code, out, errs)
		}
	}
	out, _, code := run("help")
	if code != ExitOK || !strings.Contains(out, "read a weaving draft") {
		t.Fatalf("help gave exit %d: %s", code, out)
	}
	if !strings.Contains(out, "the longest float to allow, 3 by default") {
		t.Fatalf("the help does not quote the default limit:\n%s", out)
	}
	for _, flag := range []string{"-h", "-help", "--help"} {
		if _, _, code := run(flag); code != ExitOK {
			t.Errorf("%s gave exit %d", flag, code)
		}
	}
}
