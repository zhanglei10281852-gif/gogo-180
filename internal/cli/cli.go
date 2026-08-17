// Package cli is the command line of the tool.
//
// The commands follow the order the work is done in: read the draft, look at the
// cloth it makes, judge whether that cloth will hold together, compile the plan
// the loom is driven by, and work out how much yarn to wind. Each can be run on
// its own, and check runs the lot and compares the compiled plan against the
// draft it came from.
//
// Three exit codes are used. Nought is success. One means the command was
// understood and carried out, and the answer is that something is wrong with the
// draft or the cloth. Two means the command line itself was not understood.
package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"loomcard/internal/card"
	"loomcard/internal/draft"
	"loomcard/internal/library"
	"loomcard/internal/render"
	"loomcard/internal/stability"
	"loomcard/internal/weave"
	"loomcard/internal/yarn"
)

// The exit codes the tool uses.
const (
	ExitOK      = 0
	ExitProblem = 1
	ExitUsage   = 2
)

const usage = `loomcard - read a weaving draft, judge the cloth, compile the lift plan

usage: loomcard <command> [options]

commands
  draft     describe a draft and draw the threading, tie-up and treadling
  cloth     draw the cloth the draft makes
  floats    measure the floats in the cloth and say whether it will hold its sett
  cards     compile the lift plan the loom is driven by
  yarn      work out how much yarn the cloth needs
  check     run the lot and check the lift plan against the draft
  drafts    list the drafts that ship with the tool
  help      print this text

where the draft comes from
  -draft NAME     use a draft that ships with the tool
  -file PATH      read a draft file

options
  -colour         draw the cloth in its own colours (cloth)
  -limit N        the longest float to allow, %d by default (floats, check)
  -length X       finished cloth length in inches (yarn)
  -width X        finished cloth width in inches (yarn)
  -sett N         warp ends per inch (yarn)
  -picks N        weft picks per inch (yarn)
  -takeup X       take-up as a share of the finished cloth (yarn)
  -shrink X       shrinkage as a share of the finished cloth (yarn)

exit codes
  0 the command succeeded
  1 the command ran and found something wrong with the draft or the cloth
  2 the command line was not understood
`

func usageText() string { return fmt.Sprintf(usage, stability.Limit) }

// Run carries out one command line and answers with the exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usageText())
		return ExitUsage
	}
	switch args[0] {
	case "draft":
		return draftCmd(args[1:], stdout, stderr)
	case "cloth":
		return clothCmd(args[1:], stdout, stderr)
	case "floats":
		return floatsCmd(args[1:], stdout, stderr)
	case "cards":
		return cardsCmd(args[1:], stdout, stderr)
	case "yarn":
		return yarnCmd(args[1:], stdout, stderr)
	case "check":
		return checkCmd(args[1:], stdout, stderr)
	case "drafts":
		if len(args) > 1 {
			fmt.Fprintf(stderr, "loomcard drafts takes no arguments\n")
			return ExitUsage
		}
		fmt.Fprint(stdout, library.Catalogue())
		return ExitOK
	case "help", "-h", "-help", "--help":
		fmt.Fprint(stdout, usageText())
		return ExitOK
	default:
		fmt.Fprintf(stderr, "loomcard: %s is not a command\n\n%s", args[0], usageText())
		return ExitUsage
	}
}

// source is where a command is to read its draft from.
type source struct {
	name string
	path string
}

func (s *source) register(fs *flag.FlagSet) {
	fs.StringVar(&s.name, "draft", "", "a draft that ships with the tool")
	fs.StringVar(&s.path, "file", "", "a draft file")
}

func (s *source) load() (*draft.Draft, error) {
	switch {
	case s.name != "" && s.path != "":
		return nil, usagef("give either -draft or -file, not both")
	case s.name != "":
		held := library.Of(s.name)
		if held == nil {
			return nil, usagef("there is no draft called %q; the drafts are %s",
				s.name, strings.Join(library.Names(), ", "))
		}
		return library.Load(s.name)
	case s.path != "":
		file, err := os.Open(s.path)
		if err != nil {
			return nil, usagef("%v", err)
		}
		defer file.Close()
		return draft.Parse(s.path, file)
	default:
		return nil, usagef("nothing to read: give -draft %s, or -file with a draft file",
			strings.Join(library.Names(), "|"))
	}
}

// usageError marks a complaint about the command line rather than about a draft.
// The two want different exit codes and a reader wants to be able to tell them
// apart: a draft that will not do is not a mistyped command.
type usageError struct{ err error }

func (u usageError) Error() string { return u.err.Error() }
func (u usageError) Unwrap() error { return u.err }

func usagef(format string, a ...any) error {
	return usageError{err: fmt.Errorf(format, a...)}
}

// fail reports an error and answers with the exit code that goes with it: a
// misread command line goes to the error stream and exits two, and a draft that
// will not do is an answer and goes to the output.
func fail(stdout, stderr io.Writer, command string, err error) int {
	var u usageError
	if errors.As(err, &u) {
		fmt.Fprintf(stderr, "loomcard %s: %v\n", command, err)
		return ExitUsage
	}
	fmt.Fprintf(stdout, "loomcard %s: %v\n", command, err)
	return ExitProblem
}

// parse runs a flag set and turns a parse failure into the usage exit code.
func parse(fs *flag.FlagSet, args []string, stderr io.Writer) (bool, int) {
	fs.SetOutput(stderr)
	if err := fs.Parse(args); err != nil {
		return false, ExitUsage
	}
	if fs.NArg() > 0 {
		fmt.Fprintf(stderr, "loomcard %s: %s is not an option\n", fs.Name(), fs.Arg(0))
		return false, ExitUsage
	}
	return true, ExitOK
}

// read loads the draft and works out the cloth, which is what every command but
// drafts and help starts by doing.
func read(src *source) (*draft.Draft, *weave.Cloth, error) {
	d, err := src.load()
	if err != nil {
		return nil, nil, err
	}
	c, err := weave.Drawdown(d)
	if err != nil {
		return nil, nil, err
	}
	return d, c, nil
}

func draftCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("draft", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	d, err := src.load()
	if err != nil {
		return fail(stdout, stderr, "draft", err)
	}
	fmt.Fprint(stdout, d.Summary())
	fmt.Fprintf(stdout, "\n")
	fmt.Fprint(stdout, render.Threading(d))
	return ExitOK
}

func clothCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cloth", flag.ContinueOnError)
	var src source
	src.register(fs)
	colour := fs.Bool("colour", false, "draw the cloth in its own colours")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	d, c, err := read(&src)
	if err != nil {
		return fail(stdout, stderr, "cloth", err)
	}
	if *colour {
		drawn, err := render.Coloured(c, d)
		if err != nil {
			fmt.Fprintf(stdout, "note      %v\n\n", err)
		} else {
			fmt.Fprint(stdout, drawn)
			return ExitOK
		}
	}
	fmt.Fprint(stdout, render.Structure(c))
	return ExitOK
}

func floatsCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("floats", flag.ContinueOnError)
	var src source
	src.register(fs)
	limit := fs.Int("limit", stability.Limit, "the longest float to allow")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	if *limit < 1 {
		fmt.Fprintf(stderr, "loomcard floats: the limit is %d; a float is at least one thread\n", *limit)
		return ExitUsage
	}
	_, c, err := read(&src)
	if err != nil {
		return fail(stdout, stderr, "floats", err)
	}
	fmt.Fprint(stdout, stability.Report(c, *limit))
	if len(stability.Over(c, *limit)) > 0 {
		return ExitProblem
	}
	return ExitOK
}

func cardsCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("cards", flag.ContinueOnError)
	var src source
	src.register(fs)
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	d, err := src.load()
	if err != nil {
		return fail(stdout, stderr, "cards", err)
	}
	deck, err := card.Compile(d)
	if err != nil {
		fmt.Fprintf(stdout, "loomcard cards: %v\n", err)
		return ExitProblem
	}
	fmt.Fprint(stdout, deck.Render())
	return ExitOK
}

func yarnCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("yarn", flag.ContinueOnError)
	var src source
	src.register(fs)
	length := fs.Float64("length", 60, "finished cloth length in inches")
	width := fs.Float64("width", 20, "finished cloth width in inches")
	sett := fs.Float64("sett", 0, "warp ends per inch")
	picks := fs.Float64("picks", 0, "weft picks per inch")
	takeup := fs.Float64("takeup", 0.08, "take-up as a share of the finished cloth")
	shrink := fs.Float64("shrink", 0.05, "shrinkage as a share of the finished cloth")
	waste := fs.Float64("waste", 0, "loom waste in inches")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	d, c, err := read(&src)
	if err != nil {
		return fail(stdout, stderr, "yarn", err)
	}
	// A sett that was not given is guessed from the structure: the more the cloth
	// interlaces, the more room the threads need.
	warpSett, weftSett := *sett, *picks
	if warpSett <= 0 {
		warpSett = suggestedSett(c)
	}
	if weftSett <= 0 {
		weftSett = warpSett
	}
	estimate, err := yarn.Requirement(yarn.Plan{
		Length:    *length,
		Width:     *width,
		WarpSett:  warpSett,
		WeftSett:  weftSett,
		TakeUp:    *takeup,
		Shrinkage: *shrink,
		Waste:     *waste,
	})
	if err != nil {
		fmt.Fprintf(stderr, "loomcard yarn: %v\n", err)
		return ExitUsage
	}
	fmt.Fprintf(stdout, "draft     %s\n", d.Name)
	if *sett <= 0 {
		fmt.Fprintf(stdout, "sett      taken from the structure, not given\n")
	}
	fmt.Fprint(stdout, estimate.Render())
	if !estimate.Consistent() {
		return ExitProblem
	}
	return ExitOK
}

// suggestedSett is a rough sett for a cloth: a plain weave wants the most room
// between its threads and a long-float structure the least.
func suggestedSett(c *weave.Cloth) float64 {
	warp, weft := stability.Longest(c)
	longest := warp
	if weft > longest {
		longest = weft
	}
	switch {
	case longest <= 1:
		return 20
	case longest == 2:
		return 24
	case longest == 3:
		return 27
	default:
		return 30
	}
}

func checkCmd(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("check", flag.ContinueOnError)
	var src source
	src.register(fs)
	limit := fs.Int("limit", stability.Limit, "the longest float to allow")
	if ok, code := parse(fs, args, stderr); !ok {
		return code
	}
	d, err := src.load()
	if err != nil {
		return fail(stdout, stderr, "check", err)
	}
	fmt.Fprint(stdout, d.Summary())
	fmt.Fprintf(stdout, "\n")

	c, err := weave.Drawdown(d)
	if err != nil {
		fmt.Fprintf(stdout, "loomcard check: %v\n", err)
		return ExitProblem
	}
	fmt.Fprint(stdout, render.Structure(c))
	fmt.Fprintf(stdout, "\n")
	fmt.Fprint(stdout, stability.Report(c, *limit))
	fmt.Fprintf(stdout, "\n")

	deck, err := card.Compile(d)
	if err != nil {
		fmt.Fprintf(stdout, "loomcard check: %v\n", err)
		return ExitProblem
	}
	fmt.Fprint(stdout, deck.Render())
	fmt.Fprintf(stdout, "\n")

	// The plan is only right if the cloth it would weave is the cloth that was
	// drafted, so it is woven back and compared.
	woven, err := deck.Cloth(d.Threading())
	if err != nil {
		fmt.Fprintf(stdout, "loomcard check: %v\n", err)
		return ExitProblem
	}
	problems := 0
	if woven.Equal(c) {
		fmt.Fprintf(stdout, "plan      the lift plan weaves the drafted cloth\n")
	} else {
		problems++
		differences := woven.Differences(c, 8)
		fmt.Fprintf(stdout, "plan      the lift plan does not weave the drafted cloth\n")
		for _, difference := range differences {
			fmt.Fprintf(stdout, "          %s\n", difference)
		}
	}
	// And the deck has to survive being written out and read back, or what is
	// punched is not what was compiled.
	written, err := card.ParseString(d.Name+" reread", deck.Render())
	if err != nil {
		problems++
		fmt.Fprintf(stdout, "punch     the deck does not read back: %v\n", err)
	} else if !written.Equal(deck) {
		problems++
		fmt.Fprintf(stdout, "punch     the deck does not read back as it was written\n")
	} else {
		fmt.Fprintf(stdout, "punch     the deck reads back as it was written\n")
	}

	over := stability.Over(c, *limit)
	if len(over) > 0 {
		problems++
	}
	fmt.Fprintf(stdout, "\n")
	switch {
	case problems == 0:
		fmt.Fprintf(stdout, "verdict   the draft is sound, the cloth is firm and the lift plan matches it\n")
		return ExitOK
	case len(over) > 0 && problems == 1:
		fmt.Fprintf(stdout, "verdict   the draft compiles but %s past %d threads\n",
			stability.Running(len(over)), *limit)
		return ExitProblem
	case problems == 1:
		fmt.Fprintf(stdout, "verdict   one thing is wrong with this draft\n")
		return ExitProblem
	default:
		fmt.Fprintf(stdout, "verdict   %d things are wrong with this draft\n", problems)
		return ExitProblem
	}
}
