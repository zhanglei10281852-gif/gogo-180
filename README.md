# Loomcard

Loomcard reads a weaving draft, works out the cloth it makes, says whether that
cloth will hold together, and compiles the lift plan a loom is actually driven by.
It is a command line tool written in Go with nothing outside the standard library,
and it does not touch the network.

A draft is four pieces of information. The **threading** says which shaft each
warp end is drawn through. The **tie-up** says which shafts each treadle moves.
The **treadling** says which treadle is used for each pick of weft. And the
**shed** says whether the tie-up names the shafts that go up or the shafts that go
down. Those four fix every crossing in the cloth.

## Building

```
go build ./cmd/loomcard
```

or, with Docker:

```
docker build -t loomcard .
docker run --rm loomcard check -draft twill22
```

The build stage checks the formatting, runs `go vet` and runs the tests, so a
successful image is a green one.

## Commands

```
loomcard draft   -draft twill22
loomcard cloth   -draft twill22 [-colour]
loomcard floats  -draft satin5 [-limit 4]
loomcard cards   -draft twill22
loomcard yarn    -draft twill22 -length 72 -width 22 [-sett 24] [-picks 24]
loomcard check   -draft blocks8 [-limit N]
loomcard drafts
loomcard help
```

A draft can come from a file instead of the shelf:

```
loomcard check -file mydraft.wif
```

Exit codes are worth reading: `0` means the command succeeded, `1` means it ran
and found something wrong with the draft or the cloth, and `2` means the command
line itself was not understood. A tie-up that cannot be woven is a `1`, not a `2`:
the draft is the answer, not the mistake.

## Draft format

Whitespace separated, one keyword per line. Lines starting with a hash carry the
name, the note and the shed convention.

```
# name: 2/2 twill, four shafts
# about: the workhorse of four-shaft weaving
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
```

`threading` and `treadling` may be split over as many lines as suits; they join up
in order. `tieup` takes a treadle and then the shafts it moves. `warp` and `weft`
are colour orders written the way a weaver writes them, so many ends of one colour
then so many of the next, and they repeat; both are optional, because a structural
draft is about interlacement and leaves the colour to whoever weaves it.

A draft is refused if a loom could not be dressed from it: an end on a shaft the
loom has not got, a shaft with nothing threaded on it, a treadle that is never
tied up, or a treadle that moves every shaft at once. That last one is the easiest
to mistype and the hardest to spot: on that pick the whole warp goes the same way,
so the weft is not caught by a single end and the cloth is not woven there.

## What the numbers mean

A **float** is a run of crossings where one thread passes over several of the
other without being caught. Short floats give a firm cloth; long ones snag, slip
and wear through. Three threads is the usual limit at a plain sett, and `-limit`
moves it. A satin is deliberately looser than that and is reported as such, which
is a finding rather than a failure.

Floats are measured round the repeat. A drawdown is a rectangle but the cloth is
not: the last end of the repeat is followed by the first end of the next one, so a
run that reaches the edge carries on. A float measured only inside the rectangle
comes out short, and that is exactly the difference between a cloth that holds its
sett and one that does not.

The **shed** convention is settled once, when the drawdown is worked out, so a
drawdown always shows the face of the finished cloth. The lift plan is a different
question: a rising-shed head raises shafts, so a tie-up written for a sinking-shed
loom has to be turned over before it is compiled, or the loom weaves the negative
of the drafted cloth. `check` compiles the plan, weaves it back on the same
threading and compares, which is the only way to catch a plan that is a perfectly
good plan for some other cloth.

**Take-up** is the thread that disappears into the crossings and **shrinkage** is
what the cloth does when it is washed. Both are quoted as shares of the finished
measurement, so both are undone by dividing rather than multiplying, and both are
undone before the loom waste is added, because loom waste is thread that is never
woven at all. The estimate runs its own arithmetic backwards and says how much
cloth the warp it has costed will actually make.

## Drafts on the shelf

- `plain` — plain weave on two shafts, undyed, with no colour order at all.
- `twill22` — a balanced 2/2 twill, navy and cream warp.
- `satin5` — a five-end warp-faced satin, loose on purpose.
- `blocks8` — an eight-shaft block structure with one long float in it.
- `twill13sink` — a 3/1 twill written for a sinking-shed loom.
- `twill22bad` — the 2/2 twill with one treadle mistyped, which has to be refused.

## Layout

```
cmd/loomcard         the command
internal/draft       reading a draft and refusing the ones that cannot be woven
internal/weave       working out the drawdown, shed convention included
internal/stability   floats, measured round the repeat
internal/card        compiling and reading back the lift plan
internal/render      drawing the draft and the cloth
internal/yarn        how much thread the cloth needs
internal/library     the drafts that ship with the tool
internal/cli         the command line
```

This is a study project. The drafts on the shelf are made up.
