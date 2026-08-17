package draft

import "fmt"

// validate refuses every draft that a loom could not actually be dressed from.
// It runs as part of reading one, because a draft that is wrong here is wrong in
// a way nothing downstream can detect: the drawdown, the cards and the yarn
// estimate would all be computed faithfully from nonsense.
func (d *Draft) validate() error {
	if d.shafts == 0 {
		return fmt.Errorf("%s: the draft does not say how many shafts the loom has", d.Source)
	}
	if d.treadles == 0 {
		return fmt.Errorf("%s: the draft does not say how many treadles the loom has", d.Source)
	}
	if len(d.threading) == 0 {
		return fmt.Errorf("%s: the draft has no threading, so there is no warp to weave", d.Source)
	}
	if len(d.treadling) == 0 {
		return fmt.Errorf("%s: the draft has no treadling, so there is no weft to weave", d.Source)
	}
	for end, shaft := range d.threading {
		if shaft > d.shafts {
			return fmt.Errorf("%s: the threading puts end %d on shaft %d, and the loom has %d shafts",
				d.Source, end+1, shaft, d.shafts)
		}
	}
	used := make([]bool, d.shafts+1)
	for _, shaft := range d.threading {
		used[shaft] = true
	}
	for shaft := 1; shaft <= d.shafts; shaft++ {
		if !used[shaft] {
			return fmt.Errorf("%s: no end is threaded on shaft %d, so the loom is dressed for %d shafts and the draft claims %d",
				d.Source, shaft, countUsed(used), d.shafts)
		}
	}
	for pick, treadle := range d.treadling {
		if treadle > d.treadles {
			return fmt.Errorf("%s: the treadling uses treadle %d on pick %d, and the loom has %d treadles",
				d.Source, treadle, pick+1, d.treadles)
		}
	}
	if len(d.tieup) < d.treadles {
		return fmt.Errorf("%s: treadle %d is never tied up, so pressing it would move nothing",
			d.Source, len(d.tieup)+1)
	}
	if len(d.tieup) > d.treadles {
		return fmt.Errorf("%s: treadle %d is tied up and the loom has %d treadles",
			d.Source, len(d.tieup), d.treadles)
	}
	for treadle := 1; treadle <= d.treadles; treadle++ {
		shafts := d.tieup[treadle-1]
		if len(shafts) == 0 {
			return fmt.Errorf("%s: treadle %d is never tied up, so pressing it would move nothing",
				d.Source, treadle)
		}
		for _, shaft := range shafts {
			if shaft > d.shafts {
				return fmt.Errorf("%s line %d: treadle %d moves shaft %d, and the loom has %d shafts",
					d.Source, d.tieupLine[treadle-1], treadle, shaft, d.shafts)
			}
		}
		if len(shafts) == d.shafts {
			return fmt.Errorf("%s line %d: treadle %d moves all %d shafts, so on that pick the whole warp goes the same way and the weft is not caught by a single end",
				d.Source, d.tieupLine[treadle-1], treadle, d.shafts)
		}
	}
	if d.warp != nil && d.warp.length == 0 {
		return fmt.Errorf("%s: the warp colour order covers no ends", d.Source)
	}
	if d.weft != nil && d.weft.length == 0 {
		return fmt.Errorf("%s: the weft colour order covers no picks", d.Source)
	}
	return nil
}

func countUsed(used []bool) int {
	n := 0
	for _, ok := range used[1:] {
		if ok {
			n++
		}
	}
	return n
}
