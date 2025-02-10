package bridge

import "math/bits"

// Hand is a set of cards held as one bit per rank in each suit. Bit r of a suit's mask is
// the card of rank r, so the two is bit 2 and the ace bit 14.
type Hand struct {
	suits [4]uint16
}

// HandOf collects the cards into a hand. A card given twice is held once.
func HandOf(cards ...Card) Hand {
	var h Hand
	for _, c := range cards {
		h = h.With(c)
	}
	return h
}

// Has reports whether the hand holds the card.
func (h Hand) Has(c Card) bool {
	return h.suits[c.Suit]&(1<<uint(c.Rank)) != 0
}

// With is the hand with the card added.
func (h Hand) With(c Card) Hand {
	h.suits[c.Suit] |= 1 << uint(c.Rank)
	return h
}

// Without is the hand with the card taken out.
func (h Hand) Without(c Card) Hand {
	h.suits[c.Suit] &^= 1 << uint(c.Rank)
	return h
}

// Mask is the hand's bits in one suit.
func (h Hand) Mask(s Suit) uint16 { return h.suits[s] }

// WithMask is the hand with one suit replaced by the given bits.
func (h Hand) WithMask(s Suit, mask uint16) Hand {
	h.suits[s] = mask & 0x7ffc
	return h
}

// Len is the number of cards in the hand.
func (h Hand) Len() int {
	n := 0
	for _, m := range h.suits {
		n += bits.OnesCount16(m)
	}
	return n
}

// SuitLen is the number of cards held in one suit.
func (h Hand) SuitLen(s Suit) int { return bits.OnesCount16(h.suits[s]) }

// Union is every card in either hand.
func (h Hand) Union(o Hand) Hand {
	for i := range h.suits {
		h.suits[i] |= o.suits[i]
	}
	return h
}

// Intersect is every card in both hands.
func (h Hand) Intersect(o Hand) Hand {
	for i := range h.suits {
		h.suits[i] &= o.suits[i]
	}
	return h
}

// Empty reports whether the hand holds no cards.
func (h Hand) Empty() bool {
	return h.suits == [4]uint16{}
}

// Ranks lists the ranks held in one suit, highest first.
func (h Hand) Ranks(s Suit) []Rank {
	var out []Rank
	for r := Ace; r >= Two; r-- {
		if h.suits[s]&(1<<uint(r)) != 0 {
			out = append(out, r)
		}
	}
	return out
}

// Cards lists the hand's cards, spades first and highest first within a suit.
func (h Hand) Cards() []Card {
	out := make([]Card, 0, h.Len())
	for _, s := range Suits {
		for _, r := range h.Ranks(s) {
			out = append(out, Card{Suit: s, Rank: r})
		}
	}
	return out
}

// Highest is the hand's highest card in a suit, and false when it holds none.
func (h Hand) Highest(s Suit) (Card, bool) {
	m := h.suits[s]
	if m == 0 {
		return Card{}, false
	}
	return Card{Suit: s, Rank: Rank(15 - bits.LeadingZeros16(m))}, true
}

// Lowest is the hand's lowest card in a suit, and false when it holds none.
func (h Hand) Lowest(s Suit) (Card, bool) {
	m := h.suits[s]
	if m == 0 {
		return Card{}, false
	}
	return Card{Suit: s, Rank: Rank(bits.TrailingZeros16(m))}, true
}
