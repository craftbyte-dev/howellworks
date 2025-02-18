// Package contract reads contracts and results and scores them by the duplicate scoring table.
package contract

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
)

// Strain is a trump suit or no trumps, in bidding order.
type Strain int8

// The five strains. The four suits share their values with bridge.Suit.
const (
	Clubs           = Strain(bridge.Clubs)
	Diamonds        = Strain(bridge.Diamonds)
	Hearts          = Strain(bridge.Hearts)
	Spades          = Strain(bridge.Spades)
	NoTrump  Strain = 4
)

// Strains lists the strains in bidding order.
var Strains = [5]Strain{Clubs, Diamonds, Hearts, Spades, NoTrump}

// String gives C, D, H, S or NT.
func (s Strain) String() string {
	if s == NoTrump {
		return "NT"
	}
	if s >= Clubs && s <= Spades {
		return bridge.Suit(s).String()
	}
	return fmt.Sprintf("Strain(%d)", int(s))
}

// Suit is the trump suit, and false for no trumps.
func (s Strain) Suit() (bridge.Suit, bool) {
	if s == NoTrump {
		return 0, false
	}
	return bridge.Suit(s), true
}

// Major reports whether the strain is hearts or spades.
func (s Strain) Major() bool { return s == Hearts || s == Spades }

// Minor reports whether the strain is clubs or diamonds.
func (s Strain) Minor() bool { return s == Clubs || s == Diamonds }

// ParseStrain reads C, D, H, S, N or NT in any case.
func ParseStrain(s string) (Strain, error) {
	switch strings.ToUpper(s) {
	case "N", "NT":
		return NoTrump, nil
	}
	if len(s) == 1 {
		if suit, ok := bridge.ParseSuit(s[0]); ok {
			return Strain(suit), nil
		}
	}
	return 0, fmt.Errorf("not a strain: %q", s)
}

// Doubling is whether a contract was doubled or redoubled.
type Doubling int8

// The three states of a contract's doubling.
const (
	Undoubled Doubling = iota
	Doubled
	Redoubled
)

// String gives "", "X" or "XX".
func (d Doubling) String() string { return strings.Repeat("X", int(d)) }

// Contract is the final contract of a board, or a board passed out.
type Contract struct {
	Level    int // 1 to 7
	Strain   Strain
	Doubling Doubling
	Declarer bridge.Seat
	Passed   bool
}

// PassedOut is the contract of a board nobody opened.
var PassedOut = Contract{Passed: true}

// Tricks is the number of tricks the contract needs.
func (c Contract) Tricks() int { return c.Level + 6 }

// Short gives the contract without its declarer: "4HX", "3NT", or "Pass".
func (c Contract) Short() string {
	if c.Passed {
		return "Pass"
	}
	return strconv.Itoa(c.Level) + c.Strain.String() + c.Doubling.String()
}

// String gives the contract and its declarer: "4HX by S", or "Pass".
func (c Contract) String() string {
	if c.Passed {
		return "Pass"
	}
	return c.Short() + " by " + c.Declarer.String()
}

// Parse reads a contract as a scorer writes it on a traveller: a level, a strain, an
// optional X or XX, and the declarer, with or without spaces or "by" between them, as in
// "4S N", "3NTxS", "6HXX by West". A board passed out is "Pass", "P", "AP" or "PO".
func Parse(text string) (Contract, error) {
	s := strings.ToUpper(strings.Join(strings.Fields(text), ""))
	switch s {
	case "PASS", "P", "AP", "PO", "PASSED", "ALLPASS":
		return PassedOut, nil
	}
	if s == "" || s[0] < '1' || s[0] > '7' {
		return Contract{}, fmt.Errorf("contract %q: want a level from 1 to 7 first", text)
	}
	c := Contract{Level: int(s[0] - '0')}
	s = s[1:]
	switch {
	case strings.HasPrefix(s, "NT"):
		c.Strain, s = NoTrump, s[2:]
	case s != "":
		st, err := ParseStrain(s[:1])
		if err != nil {
			return Contract{}, fmt.Errorf("contract %q: %v", text, err)
		}
		c.Strain, s = st, s[1:]
	default:
		return Contract{}, fmt.Errorf("contract %q: no strain", text)
	}
	switch {
	case strings.HasPrefix(s, "XX"), strings.HasPrefix(s, "R"):
		c.Doubling = Redoubled
		s = strings.TrimPrefix(strings.TrimPrefix(s, "XX"), "R")
	case strings.HasPrefix(s, "X"), strings.HasPrefix(s, "*"):
		c.Doubling, s = Doubled, s[1:]
	}
	s = strings.TrimPrefix(s, "BY")
	if s == "" {
		return Contract{}, fmt.Errorf("contract %q: no declarer", text)
	}
	seat, err := bridge.ParseSeat(s)
	if err != nil {
		return Contract{}, fmt.Errorf("contract %q: %v", text, err)
	}
	c.Declarer = seat
	return c, nil
}

// ParseResult reads the result of a contract as tricks taken by declarer. It accepts "=",
// "+2", "-1", "M" for made, or the plain number of tricks.
func ParseResult(text string, c Contract) (int, error) {
	if c.Passed {
		return 0, nil
	}
	s := strings.ToUpper(strings.TrimSpace(text))
	switch s {
	case "=", "M", "MADE", "":
		return c.Tricks(), nil
	}
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0, fmt.Errorf("result %q: want =, +n, -n or tricks taken", text)
	}
	tricks := n
	if s[0] == '+' || s[0] == '-' {
		tricks = c.Tricks() + n
	}
	if tricks < 0 || tricks > 13 {
		return 0, fmt.Errorf("result %q: %s cannot take %d tricks", text, c.Short(), tricks)
	}
	return tricks, nil
}

// Result writes tricks taken against the contract as "=", "+1" or "-2".
func Result(c Contract, tricks int) string {
	d := tricks - c.Tricks()
	switch {
	case c.Passed:
		return ""
	case d == 0:
		return "="
	case d > 0:
		return "+" + strconv.Itoa(d)
	}
	return strconv.Itoa(d)
}
