// Package bridge holds the cards, seats and hands every other package works with.
package bridge

import "fmt"

// Suit is one of the four suits, in bidding order from clubs up.
type Suit int8

// The suits in bidding order.
const (
	Clubs Suit = iota
	Diamonds
	Hearts
	Spades
)

// Suits lists the suits from spades down, the order a hand is written in.
var Suits = [4]Suit{Spades, Hearts, Diamonds, Clubs}

var suitLetters = [4]byte{'C', 'D', 'H', 'S'}

// String gives the suit's letter.
func (s Suit) String() string {
	if s < Clubs || s > Spades {
		return fmt.Sprintf("Suit(%d)", int(s))
	}
	return string(suitLetters[s])
}

// ParseSuit reads a suit letter in either case.
func ParseSuit(b byte) (Suit, bool) {
	switch b {
	case 'C', 'c':
		return Clubs, true
	case 'D', 'd':
		return Diamonds, true
	case 'H', 'h':
		return Hearts, true
	case 'S', 's':
		return Spades, true
	}
	return 0, false
}

// Rank is a card's rank, from Two (2) to Ace (14).
type Rank int8

// The ranks.
const (
	Two Rank = iota + 2
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
	Ten
	Jack
	Queen
	King
	Ace
)

const rankLetters = "23456789TJQKA"

// String gives the rank's character, with T for the ten.
func (r Rank) String() string {
	if r < Two || r > Ace {
		return fmt.Sprintf("Rank(%d)", int(r))
	}
	return string(rankLetters[r-Two])
}

// ParseRank reads a rank character. Both T and 10 are tens, but only T is a single byte;
// callers that accept "10" handle it themselves.
func ParseRank(b byte) (Rank, bool) {
	for i := 0; i < len(rankLetters); i++ {
		if rankLetters[i] == b || (b >= 'a' && b <= 'z' && rankLetters[i] == b-'a'+'A') {
			return Two + Rank(i), true
		}
	}
	return 0, false
}

// Card is one card of the pack.
type Card struct {
	Suit Suit
	Rank Rank
}

// String gives the card as suit then rank, as in "SA" or "HT".
func (c Card) String() string {
	return c.Suit.String() + c.Rank.String()
}

// Index numbers the card from 0 (club two) to 51 (spade ace).
func (c Card) Index() int {
	return int(c.Suit)*13 + int(c.Rank-Two)
}

// CardAt is the inverse of Index.
func CardAt(i int) Card {
	return Card{Suit: Suit(i / 13), Rank: Two + Rank(i%13)}
}

// ParseCard reads a card written suit first ("SA", "h10") or rank first ("AS").
func ParseCard(s string) (Card, error) {
	if len(s) == 3 && s[1] == '1' && s[2] == '0' {
		if suit, ok := ParseSuit(s[0]); ok {
			return Card{Suit: suit, Rank: Ten}, nil
		}
	}
	if len(s) == 2 {
		if suit, ok := ParseSuit(s[0]); ok {
			if rank, ok := ParseRank(s[1]); ok {
				return Card{Suit: suit, Rank: rank}, nil
			}
		}
		if rank, ok := ParseRank(s[0]); ok {
			if suit, ok := ParseSuit(s[1]); ok {
				return Card{Suit: suit, Rank: rank}, nil
			}
		}
	}
	return Card{}, fmt.Errorf("not a card: %q", s)
}
