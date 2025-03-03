package eval

import "github.com/craftbyte-dev/howellworks/bridge"

// QuickTricks counts the defensive tricks a hand can expect in the first two rounds of each
// suit: two for AK, one and a half for AQ, one for an ace or KQ, a half for a guarded king.
// The result is in halves so that it stays a whole number: 5 is two and a half.
func QuickTricks(h bridge.Hand) int {
	halves := 0
	for _, s := range bridge.Suits {
		halves += SuitQuickTricks(h, s)
	}
	return halves
}

// SuitQuickTricks counts quick tricks in one suit, in halves.
func SuitQuickTricks(h bridge.Hand, s bridge.Suit) int {
	a, k, q := has(h, s, bridge.Ace), has(h, s, bridge.King), has(h, s, bridge.Queen)
	switch {
	case a && k:
		return 4
	case a && q:
		return 3
	case a, k && q:
		return 2
	case k && h.SuitLen(s) >= 2:
		return 1
	}
	return 0
}

// LengthPoints adds a point for every card past the fourth in each suit.
func LengthPoints(h bridge.Hand) int {
	n := 0
	for _, s := range bridge.Suits {
		if l := h.SuitLen(s); l > 4 {
			n += l - 4
		}
	}
	return n
}

// ShortnessPoints values short suits for a hand that has found a trump fit: three for a void,
// two for a singleton and one for a doubleton, outside the trump suit.
func ShortnessPoints(h bridge.Hand, trumps bridge.Suit) int {
	n := 0
	for _, s := range bridge.Suits {
		if s == trumps {
			continue
		}
		switch h.SuitLen(s) {
		case 0:
			n += 3
		case 1:
			n += 2
		case 2:
			n++
		}
	}
	return n
}

// RuleOfTwenty reports whether the high card points and the lengths of the two longest suits
// add up to twenty or more, the usual test for opening a light hand.
func RuleOfTwenty(h bridge.Hand) bool {
	sh := ShapeOf(h).sorted()
	return HCP(h)+sh[0]+sh[1] >= 20
}

// SuitQuality is the length of a suit plus its top honours, the ace to the ten. A suit of
// quality ten or more is good enough to bid at the three level on its own.
func SuitQuality(h bridge.Hand, s bridge.Suit) int {
	n := h.SuitLen(s)
	for _, r := range []bridge.Rank{bridge.Ace, bridge.King, bridge.Queen, bridge.Jack, bridge.Ten} {
		if has(h, s, r) {
			n++
		}
	}
	return n
}

// Partnership is what two hands hold between them.
type Partnership struct {
	HCP     int
	Lengths [4]int // indexed by bridge.Suit
}

// Combine adds up two hands.
func Combine(a, b bridge.Hand) Partnership {
	p := Partnership{HCP: HCP(a) + HCP(b)}
	for _, s := range bridge.Suits {
		p.Lengths[s] = a.SuitLen(s) + b.SuitLen(s)
	}
	return p
}

// Fit reports the partnership's longest combined suit, preferring a major on a tie and the
// higher suit between two of a kind.
func (p Partnership) Fit() (bridge.Suit, int) {
	best, length := bridge.Spades, -1
	for _, s := range []bridge.Suit{bridge.Spades, bridge.Hearts, bridge.Diamonds, bridge.Clubs} {
		if p.Lengths[s] > length {
			best, length = s, p.Lengths[s]
		}
	}
	return best, length
}

// Sides measures both partnerships of a deal.
func Sides(d bridge.Deal) [2]Partnership {
	return [2]Partnership{
		Combine(d[bridge.North], d[bridge.South]),
		Combine(d[bridge.East], d[bridge.West]),
	}
}
