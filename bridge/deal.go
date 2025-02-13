package bridge

import (
	"fmt"
	"strings"
)

// ParseHand reads a hand in dot notation, spades first: "AKQ2.JT9.876.543". A void is an
// empty suit or a single "-", and "10" may stand for the ten.
func ParseHand(s string) (Hand, error) {
	parts := strings.Split(strings.TrimSpace(s), ".")
	if len(parts) != 4 {
		return Hand{}, fmt.Errorf("hand %q: want four suits separated by dots, got %d", s, len(parts))
	}
	var h Hand
	for i, part := range parts {
		suit := Suits[i]
		if part == "-" {
			continue
		}
		part = strings.ReplaceAll(part, "10", "T")
		for j := 0; j < len(part); j++ {
			r, ok := ParseRank(part[j])
			if !ok {
				return Hand{}, fmt.Errorf("hand %q: %q is not a rank in %s", s, part[j], suit.Name())
			}
			c := Card{Suit: suit, Rank: r}
			if h.Has(c) {
				return Hand{}, fmt.Errorf("hand %q: %s twice", s, c)
			}
			h = h.With(c)
		}
	}
	return h, nil
}

// Name gives the suit's name in the plural.
func (s Suit) Name() string {
	switch s {
	case Clubs:
		return "clubs"
	case Diamonds:
		return "diamonds"
	case Hearts:
		return "hearts"
	case Spades:
		return "spades"
	}
	return s.String()
}

// String writes the hand in dot notation, spades first, with a void left empty.
func (h Hand) String() string {
	var b strings.Builder
	for i, s := range Suits {
		if i > 0 {
			b.WriteByte('.')
		}
		for _, r := range h.Ranks(s) {
			b.WriteString(r.String())
		}
	}
	return b.String()
}

// Deal is the four hands of a board, indexed by seat. A hand not known is empty.
type Deal [4]Hand

// ParseDeal reads a deal as PBN writes it: the first seat, a colon, and four hands
// clockwise from it, as in "N:AKQ.... .... .... ....". A hand given as "-" is unknown.
func ParseDeal(s string) (Deal, error) {
	s = strings.TrimSpace(s)
	colon := strings.IndexByte(s, ':')
	if colon < 0 {
		return Deal{}, fmt.Errorf("deal %q: want a seat and a colon first", s)
	}
	first, err := ParseSeat(s[:colon])
	if err != nil {
		return Deal{}, fmt.Errorf("deal %q: %v", s, err)
	}
	hands := strings.Fields(s[colon+1:])
	if len(hands) != 4 {
		return Deal{}, fmt.Errorf("deal %q: want four hands, got %d", s, len(hands))
	}
	var d Deal
	seat := first
	for _, text := range hands {
		if text != "-" {
			h, err := ParseHand(text)
			if err != nil {
				return Deal{}, err
			}
			d[seat] = h
		}
		seat = seat.Next()
	}
	if err := d.check(false); err != nil {
		return Deal{}, err
	}
	return d, nil
}

// String writes the deal in PBN form starting from the given seat.
func (d Deal) String(first Seat) string {
	var b strings.Builder
	b.WriteString(first.String())
	b.WriteByte(':')
	seat := first
	for i := 0; i < 4; i++ {
		if i > 0 {
			b.WriteByte(' ')
		}
		if d[seat].Empty() {
			b.WriteByte('-')
		} else {
			b.WriteString(d[seat].String())
		}
		seat = seat.Next()
	}
	return b.String()
}

// Validate checks the deal is complete: thirteen cards in each hand and no card held twice.
func (d Deal) Validate() error { return d.check(true) }

func (d Deal) check(complete bool) error {
	var all Hand
	for _, seat := range Seats {
		h := d[seat]
		if complete && h.Len() != 13 {
			return fmt.Errorf("%s holds %d cards, not 13", seat.Name(), h.Len())
		}
		if !complete && h.Len() > 13 {
			return fmt.Errorf("%s holds %d cards, more than 13", seat.Name(), h.Len())
		}
		if both := all.Intersect(h); !both.Empty() {
			return fmt.Errorf("%s is dealt to two hands", both.Cards()[0])
		}
		all = all.Union(h)
	}
	return nil
}

// Owner finds the seat holding a card.
func (d Deal) Owner(c Card) (Seat, bool) {
	for _, seat := range Seats {
		if d[seat].Has(c) {
			return seat, true
		}
	}
	return 0, false
}
