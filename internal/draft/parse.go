package draft

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// Parse reads a draft. Lines starting with a hash carry the name, the note and
// the shed convention; every other line starts with a keyword.
func Parse(source string, r io.Reader) (*Draft, error) {
	d := &Draft{Source: source, shed: Rising}
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 0, 32*1024), 1024*1024)
	line := 0
	var warp, weft []run
	for scanner.Scan() {
		line++
		text := strings.TrimSpace(scanner.Text())
		if text == "" {
			continue
		}
		if strings.HasPrefix(text, "#") {
			if err := d.header(line, strings.TrimSpace(strings.TrimPrefix(text, "#"))); err != nil {
				return nil, err
			}
			continue
		}
		fields := strings.Fields(text)
		keyword := strings.ToLower(fields[0])
		rest := fields[1:]
		switch keyword {
		case "shafts":
			if err := d.readCount(line, keyword, rest, &d.shafts); err != nil {
				return nil, err
			}
		case "treadles":
			if err := d.readCount(line, keyword, rest, &d.treadles); err != nil {
				return nil, err
			}
		case "threading":
			values, err := d.readNumbers(line, keyword, rest)
			if err != nil {
				return nil, err
			}
			d.threading = append(d.threading, values...)
		case "treadling":
			values, err := d.readNumbers(line, keyword, rest)
			if err != nil {
				return nil, err
			}
			d.treadling = append(d.treadling, values...)
		case "tieup":
			if err := d.readTieUp(line, rest); err != nil {
				return nil, err
			}
		case "warp":
			runs, err := d.readColours(line, keyword, rest)
			if err != nil {
				return nil, err
			}
			warp = append(warp, runs...)
		case "weft":
			runs, err := d.readColours(line, keyword, rest)
			if err != nil {
				return nil, err
			}
			weft = append(weft, runs...)
		default:
			return nil, fmt.Errorf("%s line %d: %s is not a draft keyword; the keywords are "+
				"shafts, treadles, threading, tieup, treadling, warp, weft", source, line, fields[0])
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("%s: %v", source, err)
	}
	if d.Name == "" {
		d.Name = source
	}
	d.warp = order(warp)
	d.weft = order(weft)
	if err := d.validate(); err != nil {
		return nil, err
	}
	return d, nil
}

// ParseString reads a draft held in a string.
func ParseString(source, text string) (*Draft, error) {
	return Parse(source, strings.NewReader(text))
}

func order(runs []run) *ColourOrder {
	if len(runs) == 0 {
		return nil
	}
	total := 0
	for _, r := range runs {
		total += r.count
	}
	return &ColourOrder{runs: runs, length: total}
}

func (d *Draft) header(line int, text string) error {
	cut := strings.Index(text, ":")
	if cut < 0 {
		return nil
	}
	key := strings.ToLower(strings.TrimSpace(text[:cut]))
	value := strings.TrimSpace(text[cut+1:])
	switch key {
	case "name":
		d.Name = value
	case "about":
		d.About = value
	case "shed":
		switch strings.ToLower(value) {
		case "rising":
			d.shed = Rising
		case "sinking":
			d.shed = Sinking
		default:
			return fmt.Errorf("%s line %d: the shed reads %q; it has to be rising or sinking",
				d.Source, line, value)
		}
	}
	return nil
}

func (d *Draft) readCount(line int, keyword string, fields []string, into *int) error {
	if len(fields) != 1 {
		return fmt.Errorf("%s line %d: %s takes one number, got %d",
			d.Source, line, keyword, len(fields))
	}
	value, err := strconv.Atoi(fields[0])
	if err != nil {
		return fmt.Errorf("%s line %d: %s reads %q, which is not a whole number",
			d.Source, line, keyword, fields[0])
	}
	if *into != 0 {
		return fmt.Errorf("%s line %d: %s is given twice", d.Source, line, keyword)
	}
	if value < 2 {
		return fmt.Errorf("%s line %d: %s is %d; a loom needs at least two to weave anything",
			d.Source, line, keyword, value)
	}
	if value > MaxShafts {
		return fmt.Errorf("%s line %d: %s is %d, past the %d this tool reads",
			d.Source, line, keyword, value, MaxShafts)
	}
	*into = value
	return nil
}

func (d *Draft) readNumbers(line int, keyword string, fields []string) ([]int, error) {
	if len(fields) == 0 {
		return nil, fmt.Errorf("%s line %d: %s names nothing", d.Source, line, keyword)
	}
	out := make([]int, 0, len(fields))
	for _, field := range fields {
		value, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %s reads %q, which is not a whole number",
				d.Source, line, keyword, field)
		}
		if value < 1 {
			return nil, fmt.Errorf("%s line %d: %s reads %d; they are counted from one",
				d.Source, line, keyword, value)
		}
		out = append(out, value)
	}
	return out, nil
}

func (d *Draft) readTieUp(line int, fields []string) error {
	if len(fields) < 2 {
		return fmt.Errorf("%s line %d: tieup takes a treadle and the shafts it moves",
			d.Source, line)
	}
	treadle, err := strconv.Atoi(fields[0])
	if err != nil {
		return fmt.Errorf("%s line %d: the treadle reads %q, which is not a whole number",
			d.Source, line, fields[0])
	}
	if treadle < 1 {
		return fmt.Errorf("%s line %d: the treadle is %d; treadles are counted from one",
			d.Source, line, treadle)
	}
	shafts, err := d.readNumbers(line, "tieup", fields[1:])
	if err != nil {
		return err
	}
	sort.Ints(shafts)
	for i := 1; i < len(shafts); i++ {
		if shafts[i] == shafts[i-1] {
			return fmt.Errorf("%s line %d: treadle %d names shaft %d twice",
				d.Source, line, treadle, shafts[i])
		}
	}
	for len(d.tieup) < treadle {
		d.tieup = append(d.tieup, nil)
		d.tieupLine = append(d.tieupLine, 0)
	}
	if d.tieupLine[treadle-1] != 0 {
		return fmt.Errorf("%s line %d: treadle %d is already tied up on line %d",
			d.Source, line, treadle, d.tieupLine[treadle-1])
	}
	d.tieup[treadle-1] = shafts
	d.tieupLine[treadle-1] = line
	return nil
}

func (d *Draft) readColours(line int, keyword string, fields []string) ([]run, error) {
	if len(fields) == 0 || len(fields)%2 != 0 {
		return nil, fmt.Errorf("%s line %d: %s takes pairs of a count and a colour, got %d fields",
			d.Source, line, keyword, len(fields))
	}
	out := make([]run, 0, len(fields)/2)
	for i := 0; i < len(fields); i += 2 {
		count, err := strconv.Atoi(fields[i])
		if err != nil {
			return nil, fmt.Errorf("%s line %d: %s reads %q where a count belongs",
				d.Source, line, keyword, fields[i])
		}
		if count < 1 {
			return nil, fmt.Errorf("%s line %d: %s has a run of %d %s; a run has to be at least one",
				d.Source, line, keyword, count, fields[i+1])
		}
		out = append(out, run{count: count, colour: fields[i+1]})
	}
	return out, nil
}
