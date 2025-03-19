package deal

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/eval"
)

// Span is a range of whole numbers, both ends included.
type Span struct{ Min, Max int }

func (s Span) holds(n int) bool { return n >= s.Min && n <= s.Max }

// parseSpan reads "15-17", "12+", "7-" (seven or fewer) or "4".
func parseSpan(s string, top int) (Span, error) {
	switch {
	case strings.HasSuffix(s, "+"):
		n, err := strconv.Atoi(strings.TrimSuffix(s, "+"))
		return Span{n, top}, err
	case strings.HasSuffix(s, "-"):
		n, err := strconv.Atoi(strings.TrimSuffix(s, "-"))
		return Span{0, n}, err
	case strings.Contains(s, "-"):
		lo, hi, _ := strings.Cut(s, "-")
		a, err1 := strconv.Atoi(lo)
		b, err2 := strconv.Atoi(hi)
		if err1 != nil || err2 != nil || a > b {
			return Span{}, fmt.Errorf("bad range %q", s)
		}
		return Span{a, b}, nil
	}
	n, err := strconv.Atoi(s)
	return Span{n, n}, err
}

// Hand is what one seat's hand must be. A nil field is not checked.
type Hand struct {
	HCP      *Span
	Lengths  [4]*Span // indexed by bridge.Suit
	Losers   *Span
	Controls *Span
	Balanced *bool
	Pattern  string // "4-4-4-1", lengths longest first
}

// Fits reports whether a hand meets every condition.
func (c Hand) Fits(h bridge.Hand) bool {
	if c.HCP != nil && !c.HCP.holds(eval.HCP(h)) {
		return false
	}
	for s, span := range c.Lengths {
		if span != nil && !span.holds(h.SuitLen(bridge.Suit(s))) {
			return false
		}
	}
	if c.Losers != nil && !c.Losers.holds(eval.Losers(h)) {
		return false
	}
	if c.Controls != nil && !c.Controls.holds(eval.Controls(h)) {
		return false
	}
	shape := eval.ShapeOf(h)
	if c.Balanced != nil && shape.Balanced() != *c.Balanced {
		return false
	}
	return c.Pattern == "" || shape.Pattern() == c.Pattern
}

// Spec is the conditions on each seat.
type Spec [4]*Hand

// Fits reports whether a deal meets the conditions on every seat.
func (s Spec) Fits(d bridge.Deal) bool {
	for seat, c := range s {
		if c != nil && !c.Fits(d[seat]) {
			return false
		}
	}
	return true
}

// ParseSpec reads conditions one seat to a line, the terms separated by commas:
//
//	north: hcp 15-17, balanced
//	south: spades 5+, hcp 8-
//	east: shape 4-4-4-1, controls 3+
//
// Lines starting with # are comments.
func ParseSpec(text string) (Spec, error) {
	var spec Spec
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fail := func(format string, args ...any) (Spec, error) {
			return Spec{}, fmt.Errorf("line %d: %s", i+1, fmt.Sprintf(format, args...))
		}
		name, terms, ok := strings.Cut(line, ":")
		if !ok {
			return fail("want a seat and a colon")
		}
		seat, err := bridge.ParseSeat(name)
		if err != nil {
			return fail("%v", err)
		}
		if spec[seat] != nil {
			return fail("%s given twice", seat.Name())
		}
		c := &Hand{}
		for _, term := range strings.Split(terms, ",") {
			words := strings.Fields(strings.ToLower(term))
			if len(words) == 0 {
				continue
			}
			if err := c.add(words); err != nil {
				return fail("%v", err)
			}
		}
		spec[seat] = c
	}
	return spec, nil
}

func (c *Hand) add(words []string) error {
	key := words[0]
	if len(words) == 1 {
		switch key {
		case "balanced", "unbalanced":
			b := key == "balanced"
			c.Balanced = &b
			return nil
		}
		return fmt.Errorf("%q needs a value", key)
	}
	if len(words) != 2 {
		return fmt.Errorf("%q: want one value", strings.Join(words, " "))
	}
	if key == "shape" {
		parts := strings.Split(words[1], "-")
		sum := 0
		for _, p := range parts {
			n, err := strconv.Atoi(p)
			if err != nil {
				return fmt.Errorf("shape %q", words[1])
			}
			sum += n
		}
		if len(parts) != 4 || sum != 13 {
			return fmt.Errorf("shape %q must be four lengths adding up to 13", words[1])
		}
		c.Pattern = words[1]
		return nil
	}
	top := map[string]int{"hcp": 37, "losers": 12, "controls": 12}[key]
	if top == 0 {
		top = 13
	}
	span, err := parseSpan(words[1], top)
	if err != nil {
		return fmt.Errorf("%s: %v", key, err)
	}
	switch key {
	case "hcp", "points":
		c.HCP = &span
	case "losers":
		c.Losers = &span
	case "controls":
		c.Controls = &span
	case "spades", "hearts", "diamonds", "clubs":
		suit, _ := bridge.ParseSuit(key[0])
		c.Lengths[suit] = &span
	default:
		return fmt.Errorf("unknown term %q", key)
	}
	return nil
}

// ToOrder deals shuffled boards until one meets the spec, giving up after the number of tries
// given, since a spec can ask for something rare or impossible.
func (s Shuffler) ToOrder(spec Spec, board, tries int) (bridge.Deal, int, error) {
	try := Shuffler{Seed: s.Seed ^ uint64(board)<<32}
	for i := 1; i <= tries; i++ {
		d := try.Deal(i)
		if spec.Fits(d) {
			return d, i, nil
		}
	}
	return bridge.Deal{}, tries, fmt.Errorf("no deal fitted in %d tries", tries)
}
