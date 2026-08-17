// Package library holds the drafts that ship with the tool.
//
// They are the structures a four to eight shaft loom is usually dressed for,
// which between them cover every question this tool answers: a firm balanced
// cloth, a long-float one, a draft written for a sinking shed, a draft with no
// colour order at all, and one with a mistyped tie-up that has to be refused.
package library

import (
	"fmt"
	"sort"
	"strings"

	"loomcard/internal/draft"
)

// Entry is one draft in the library.
type Entry struct {
	Name  string
	About string
	Text  string
}

// Of looks a draft up by name, ignoring case and surrounding space. It answers
// with nothing when there is no such draft.
func Of(name string) *Entry {
	return shelf[strings.ToLower(strings.TrimSpace(name))]
}

// Names lists the drafts in alphabetical order.
func Names() []string {
	out := make([]string, 0, len(shelf))
	for name := range shelf {
		out = append(out, name)
	}
	sort.Strings(out)
	return out
}

// Load reads a draft out of the library.
func Load(name string) (*draft.Draft, error) {
	held := Of(name)
	if held == nil {
		return nil, fmt.Errorf("there is no draft called %q; the drafts are %s",
			name, strings.Join(Names(), ", "))
	}
	return draft.ParseString(held.Name+".wif", held.Text)
}

// Catalogue prints what the drafts are.
func Catalogue() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%-14s %s\n", "draft", "about")
	for _, name := range Names() {
		fmt.Fprintf(&b, "%-14s %s\n", name, shelf[name].About)
	}
	return b.String()
}

var shelf = map[string]*Entry{
	"plain": {
		Name:  "plain",
		About: "plain weave on two shafts, undyed, with no colour order given",
		Text: `# name: Plain weave, two shafts
# about: the firmest cloth there is and the one every other structure is judged against
# shed: rising
shafts 2
treadles 2
threading 1 2 1 2 1 2 1 2
tieup 1 1
tieup 2 2
treadling 1 2 1 2 1 2 1 2
`,
	},
	"twill22": {
		Name:  "twill22",
		About: "a balanced 2/2 twill on four shafts, navy and cream warp",
		Text: `# name: 2/2 twill, four shafts
# about: the workhorse of four-shaft weaving, balanced and firm
# shed: rising
shafts 4
treadles 4
threading 1 2 3 4 1 2 3 4
tieup 1 1 2
tieup 2 2 3
tieup 3 3 4
tieup 4 1 4
treadling 1 2 3 4 1 2 3 4
warp 4 navy 4 cream
weft 8 navy
`,
	},
	"satin5": {
		Name:  "satin5",
		About: "a five-end warp-faced satin, loose on purpose",
		Text: `# name: Five-end satin
# about: a warp-faced satin with a counter of two, sett close because of the floats
# shed: rising
shafts 5
treadles 5
threading 1 2 3 4 5 1 2 3 4 5
tieup 1 2 3 4 5
tieup 2 1 3 4 5
tieup 3 1 2 4 5
tieup 4 1 2 3 5
tieup 5 1 2 3 4
treadling 1 3 5 2 4 1 3 5 2 4
warp 10 wine
weft 10 gold
`,
	},
	"blocks8": {
		Name:  "blocks8",
		About: "an eight-shaft block structure off a sample blanket",
		Text: `# name: Eight-shaft blocks
# about: a block structure from a sample blanket, balanced but not everywhere firm
# shed: rising
shafts 8
treadles 4
threading 1 2 3 4 5 6 7 8
tieup 1 1 2 5 6
tieup 2 3 4 7 8
tieup 3 2 3 4 5
tieup 4 1 4 5 8
treadling 1 2 3 4
warp 8 slate
weft 4 flax
`,
	},
	"twill13sink": {
		Name:  "twill13sink",
		About: "a 3/1 twill as it was written for a sinking-shed loom",
		Text: `# name: 3/1 twill, written sinking
# about: copied out of a countermarch weaver's notebook, so the tie-up marks the shafts that go down
# shed: sinking
shafts 4
treadles 4
threading 1 2 3 4 1 2 3 4
tieup 1 1
tieup 2 2
tieup 3 3
tieup 4 4
treadling 1 2 3 4 1 2 3 4
warp 8 rust
weft 8 rust
`,
	},
	"twill22bad": {
		Name:  "twill22bad",
		About: "the 2/2 twill with one treadle mistyped, which has to be refused",
		Text: `# name: 2/2 twill with a mistyped tie-up
# about: treadle 3 was written down with every shaft on it
# shed: rising
shafts 4
treadles 4
threading 1 2 3 4 1 2 3 4
tieup 1 1 2
tieup 2 2 3
tieup 3 1 2 3 4
tieup 4 1 4
treadling 1 2 3 4 1 2 3 4
warp 4 navy 4 cream
weft 8 navy
`,
	},
}
