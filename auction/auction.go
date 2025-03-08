// Package auction checks a sequence of calls and finds the contract it ends in.
package auction

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
)

// Kind is what sort of call a call is.
type Kind int8

// The four kinds of call.
const (
	Pass Kind = iota
	Bid
	Double
	Redouble
)

// Call is one call of the auction.
type Call struct {
	Kind   Kind
	Level  int
	Strain contract.Strain
}

// String writes the call as PBN does: "Pass", "X", "XX" or a bid such as "3NT".
func (c Call) String() string {
	switch c.Kind {
	case Pass:
		return "Pass"
	case Double:
		return "X"
	case Redouble:
		return "XX"
	}
	return fmt.Sprintf("%d%s", c.Level, c.Strain)
}

// rank orders bids from 1C (0) to 7NT (34).
func (c Call) rank() int { return (c.Level-1)*5 + int(c.Strain) }

// ParseCall reads a call, ignoring the "!" a player adds to an alerted call.
func ParseCall(s string) (Call, error) {
	t := strings.ToUpper(strings.TrimRight(s, "!?"))
	switch t {
	case "P", "PASS":
		return Call{Kind: Pass}, nil
	case "X", "D", "DBL", "DOUBLE":
		return Call{Kind: Double}, nil
	case "XX", "R", "RDBL", "REDOUBLE":
		return Call{Kind: Redouble}, nil
	}
	if len(t) < 2 || t[0] < '1' || t[0] > '7' {
		return Call{}, fmt.Errorf("not a call: %q", s)
	}
	strain, err := contract.ParseStrain(t[1:])
	if err != nil {
		return Call{}, fmt.Errorf("not a call: %q", s)
	}
	return Call{Kind: Bid, Level: int(t[0] - '0'), Strain: strain}, nil
}

// Auction is the calls made in turn from the dealer.
type Auction struct {
	Dealer bridge.Seat
	Calls  []Call
}

// Turn is the seat due to make the next call.
func (a Auction) Turn() bridge.Seat {
	return bridge.Seat((int(a.Dealer) + len(a.Calls)) % 4)
}

// Done reports whether the auction is over: four passes, or three after any other call.
func (a Auction) Done() bool {
	n := len(a.Calls)
	if n < 4 {
		return false
	}
	for _, c := range a.Calls[n-3:] {
		if c.Kind != Pass {
			return false
		}
	}
	return true
}

// Add makes the next call, refusing one the laws do not allow.
func (a *Auction) Add(c Call) error {
	seat := a.Turn()
	if a.Done() {
		return fmt.Errorf("%s calls %s after the auction is over", seat.Name(), c)
	}
	last, lastBy, doubled := a.state()
	switch c.Kind {
	case Bid:
		if c.Level < 1 || c.Level > 7 {
			return fmt.Errorf("%s bids level %d", seat.Name(), c.Level)
		}
		if lastBy >= 0 && c.rank() <= last.rank() {
			return fmt.Errorf("%s bids %s, which is not higher than %s", seat.Name(), c, last)
		}
	case Double:
		if lastBy < 0 || bridge.Seat(lastBy).Side() == seat.Side() || doubled != contract.Undoubled {
			return fmt.Errorf("%s doubles with no opposing bid to double", seat.Name())
		}
	case Redouble:
		if lastBy < 0 || bridge.Seat(lastBy).Side() != seat.Side() || doubled != contract.Doubled {
			return fmt.Errorf("%s redoubles with no double of their own side's bid", seat.Name())
		}
	}
	a.Calls = append(a.Calls, c)
	return nil
}

// state is the last bid, the seat that made it (-1 for none yet) and how it stands doubled.
func (a Auction) state() (Call, int, contract.Doubling) {
	doubled := contract.Undoubled
	for i := len(a.Calls) - 1; i >= 0; i-- {
		c := a.Calls[i]
		switch c.Kind {
		case Bid:
			return c, (int(a.Dealer) + i) % 4, doubled
		case Double:
			if doubled == contract.Undoubled {
				doubled = contract.Doubled
			}
		case Redouble:
			doubled = contract.Redoubled
		}
	}
	return Call{}, -1, contract.Undoubled
}

// Contract is the contract the auction ended in. The declarer is the first player of the
// declaring side to name the strain.
func (a Auction) Contract() (contract.Contract, error) {
	if !a.Done() {
		return contract.Contract{}, fmt.Errorf("the auction is not over")
	}
	last, by, doubled := a.state()
	if by < 0 {
		return contract.PassedOut, nil
	}
	side := bridge.Seat(by).Side()
	declarer := bridge.Seat(by)
	for i, c := range a.Calls {
		seat := bridge.Seat((int(a.Dealer) + i) % 4)
		if c.Kind == Bid && c.Strain == last.Strain && seat.Side() == side {
			declarer = seat
			break
		}
	}
	return contract.Contract{Level: last.Level, Strain: last.Strain, Doubling: doubled, Declarer: declarer}, nil
}

// Parse reads an auction written as calls separated by spaces, as a PBN Auction section is.
// "AP" ends the auction with as many passes as it needs. Note references such as "=1=" and
// annotations starting with "$" are skipped.
func Parse(dealer bridge.Seat, text string) (Auction, error) {
	a := Auction{Dealer: dealer}
	for _, tok := range strings.Fields(text) {
		switch {
		case strings.HasPrefix(tok, "=") || strings.HasPrefix(tok, "$"):
			continue
		case strings.EqualFold(tok, "AP"):
			for !a.Done() {
				if err := a.Add(Call{Kind: Pass}); err != nil {
					return a, err
				}
			}
			continue
		}
		c, err := ParseCall(tok)
		if err != nil {
			return a, err
		}
		if err := a.Add(c); err != nil {
			return a, err
		}
	}
	return a, nil
}

// String writes the calls four to a line from the dealer, as PBN lays them out.
func (a Auction) String() string {
	var b strings.Builder
	for i, c := range a.Calls {
		switch {
		case i == 0:
		case i%4 == 0:
			b.WriteByte('\n')
		default:
			b.WriteByte(' ')
		}
		b.WriteString(c.String())
	}
	return b.String()
}
