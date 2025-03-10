// Package play follows the cards of a board trick by trick and counts the tricks each side
// takes.
package play

import (
	"fmt"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
)

// Trick is up to four cards played in turn from the leader.
type Trick struct {
	Leader bridge.Seat
	Cards  []bridge.Card
}

// Complete reports whether all four players have played to the trick.
func (t Trick) Complete() bool { return len(t.Cards) == 4 }

// Winner is the seat whose card wins a complete trick: the highest trump, or the highest
// card of the suit led.
func (t Trick) Winner(strain contract.Strain) bridge.Seat {
	trumps, hasTrumps := strain.Suit()
	best := 0
	for i := 1; i < len(t.Cards); i++ {
		if beats(t.Cards[i], t.Cards[best], trumps, hasTrumps) {
			best = i
		}
	}
	return bridge.Seat((int(t.Leader) + best) % 4)
}

func beats(c, over bridge.Card, trumps bridge.Suit, hasTrumps bool) bool {
	if c.Suit == over.Suit {
		return c.Rank > over.Rank
	}
	return hasTrumps && c.Suit == trumps
}

// Play is the play of one board in progress.
type Play struct {
	Contract contract.Contract
	hands    bridge.Deal
	tricks   []Trick
	won      [2]int // tricks won by NS and EW
}

// New starts the play of a deal in a contract, with the opening lead due from declarer's
// left.
func New(d bridge.Deal, c contract.Contract) (*Play, error) {
	if c.Passed {
		return nil, fmt.Errorf("a board passed out has no play")
	}
	if err := d.Validate(); err != nil {
		return nil, err
	}
	p := &Play{Contract: c, hands: d}
	p.tricks = []Trick{{Leader: c.Declarer.Next()}}
	return p, nil
}

// Turn is the seat due to play next.
func (p *Play) Turn() bridge.Seat {
	t := p.current()
	return bridge.Seat((int(t.Leader) + len(t.Cards)) % 4)
}

func (p *Play) current() *Trick { return &p.tricks[len(p.tricks)-1] }

// Hand is what a seat still holds.
func (p *Play) Hand(s bridge.Seat) bridge.Hand { return p.hands[s] }

// Done reports whether all thirteen tricks have been played.
func (p *Play) Done() bool { return p.Played() == 13 }

// Played is the number of complete tricks.
func (p *Play) Played() int { return p.won[0] + p.won[1] }

// Card plays the next card, from whoever is due to play, checking that they hold it and that
// they follow suit if they can.
func (p *Play) Card(c bridge.Card) error {
	if p.Done() {
		return fmt.Errorf("%s played after the last trick", c)
	}
	seat := p.Turn()
	h := p.hands[seat]
	if !h.Has(c) {
		return fmt.Errorf("trick %d: %s does not hold %s", p.Played()+1, seat.Name(), c)
	}
	t := p.current()
	if len(t.Cards) > 0 {
		led := t.Cards[0].Suit
		if c.Suit != led && h.SuitLen(led) > 0 {
			return fmt.Errorf("trick %d: %s plays %s holding %s", p.Played()+1, seat.Name(), c, led.Name())
		}
	}
	p.hands[seat] = h.Without(c)
	t.Cards = append(t.Cards, c)
	if t.Complete() {
		w := t.Winner(p.Contract.Strain)
		p.won[w.Side()]++
		if !p.Done() {
			p.tricks = append(p.tricks, Trick{Leader: w})
		}
	}
	return nil
}

// Tricks lists the tricks played so far, the last perhaps incomplete.
func (p *Play) Tricks() []Trick {
	out := make([]Trick, len(p.tricks))
	copy(out, p.tricks)
	return out
}

// Won is the number of tricks a side has taken.
func (p *Play) Won(s bridge.Side) int { return p.won[s] }

// DeclarerTricks is the number of tricks the declaring side has taken.
func (p *Play) DeclarerTricks() int { return p.won[p.Contract.Declarer.Side()] }

// Claim ends the play with the declaring side taking the given number of the remaining
// tricks, as a claim or concession does.
func (p *Play) Claim(declarerTricks int) (int, error) {
	left := 13 - p.Played()
	if declarerTricks < 0 || declarerTricks > left {
		return 0, fmt.Errorf("claim of %d with %d tricks left", declarerTricks, left)
	}
	return p.DeclarerTricks() + declarerTricks, nil
}
