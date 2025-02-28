// Package eval measures a hand the way a hand record prints it: points, controls, losers
// and shape.
package eval

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
)

func has(h bridge.Hand, s bridge.Suit, r bridge.Rank) bool {
	return h.Has(bridge.Card{Suit: s, Rank: r})
}

// HCP is the Milton Work count: four for an ace, three for a king, two for a queen and one
// for a jack.
func HCP(h bridge.Hand) int {
	n := 0
	for _, s := range bridge.Suits {
		n += SuitHCP(h, s)
	}
	return n
}

// SuitHCP is the Milton Work count of one suit.
func SuitHCP(h bridge.Hand, s bridge.Suit) int {
	n := 0
	for r, v := range map[bridge.Rank]int{bridge.Ace: 4, bridge.King: 3, bridge.Queen: 2, bridge.Jack: 1} {
		if has(h, s, r) {
			n += v
		}
	}
	return n
}

// Controls counts two for an ace and one for a king.
func Controls(h bridge.Hand) int {
	n := 0
	for _, s := range bridge.Suits {
		if has(h, s, bridge.Ace) {
			n += 2
		}
		if has(h, s, bridge.King) {
			n++
		}
	}
	return n
}

// Losers is the losing trick count: in each suit, the ace, king and queen missing from the
// first three cards, with a void losing nothing, a singleton at most one and a doubleton at
// most two.
func Losers(h bridge.Hand) int {
	n := 0
	for _, s := range bridge.Suits {
		n += SuitLosers(h, s)
	}
	return n
}

// SuitLosers is the losing trick count of one suit.
func SuitLosers(h bridge.Hand, s bridge.Suit) int {
	length := h.SuitLen(s)
	if length > 3 {
		length = 3
	}
	losers := length
	for i, r := range []bridge.Rank{bridge.Ace, bridge.King, bridge.Queen} {
		if i < length && has(h, s, r) {
			losers--
		}
	}
	return losers
}

// Shape is the suit lengths of a hand, spades first.
type Shape [4]int

// ShapeOf measures a hand's suit lengths.
func ShapeOf(h bridge.Hand) Shape {
	var sh Shape
	for i, s := range bridge.Suits {
		sh[i] = h.SuitLen(s)
	}
	return sh
}

// String gives the exact shape, spades first: "5=4=3=1".
func (sh Shape) String() string {
	parts := make([]string, 4)
	for i, n := range sh {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, "=")
}

// Pattern gives the lengths longest first, whatever the suits: "5-4-3-1".
func (sh Shape) Pattern() string {
	sorted := sh.sorted()
	return fmt.Sprintf("%d-%d-%d-%d", sorted[0], sorted[1], sorted[2], sorted[3])
}

func (sh Shape) sorted() [4]int {
	out := [4]int(sh)
	sort.Sort(sort.Reverse(sort.IntSlice(out[:])))
	return out
}

// Balanced reports a 4-3-3-3, 4-4-3-2 or 5-3-3-2 hand.
func (sh Shape) Balanced() bool {
	switch sh.Pattern() {
	case "4-3-3-3", "4-4-3-2", "5-3-3-2":
		return true
	}
	return false
}

// SemiBalanced reports a balanced hand or a 5-4-2-2 or 6-3-2-2 one: no singleton or void
// and at most one suit longer than four.
func (sh Shape) SemiBalanced() bool {
	switch sh.Pattern() {
	case "5-4-2-2", "6-3-2-2":
		return true
	}
	return sh.Balanced()
}

// Longest is the length of the longest suit.
func (sh Shape) Longest() int { return sh.sorted()[0] }

// Shortest is the length of the shortest suit.
func (sh Shape) Shortest() int { return sh.sorted()[3] }

// ParseShape reads an exact shape "5=4=3=1" or "5431", which must add up to thirteen.
func ParseShape(s string) (Shape, error) {
	digits := strings.ReplaceAll(strings.TrimSpace(s), "=", "")
	if len(digits) != 4 {
		return Shape{}, fmt.Errorf("shape %q: want four suit lengths", s)
	}
	var sh Shape
	total := 0
	for i := range sh {
		c := digits[i]
		if c < '0' || c > '9' {
			return Shape{}, fmt.Errorf("shape %q: %q is not a length", s, c)
		}
		sh[i] = int(c - '0')
		total += sh[i]
	}
	if total != 13 {
		return Shape{}, fmt.Errorf("shape %q adds up to %d, not 13", s, total)
	}
	return sh, nil
}
