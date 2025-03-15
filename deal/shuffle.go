// Package deal makes deals for a session: shuffled from a seed, numbered so that any deal
// can be written as one number, or dealt to order.
package deal

import (
	"fmt"
	"math/rand/v2"

	"github.com/craftbyte-dev/howellworks/bridge"
)

// Shuffler deals boards from a seed. The same seed and board number always give the same
// deal, so a set of boards can be dealt again from the seed alone, and dealing board 7 does
// not need boards 1 to 6 to be dealt first.
type Shuffler struct {
	Seed uint64
}

// Deal shuffles the pack for one board and deals it out thirteen to each hand.
func (s Shuffler) Deal(board int) bridge.Deal {
	rng := rand.New(rand.NewPCG(s.Seed, uint64(board)))
	var pack [52]int
	for i := range pack {
		pack[i] = i
	}
	rng.Shuffle(len(pack), func(i, j int) { pack[i], pack[j] = pack[j], pack[i] })
	var d bridge.Deal
	for i, c := range pack {
		seat := bridge.Seat(i / 13)
		d[seat] = d[seat].With(bridge.CardAt(c))
	}
	return d
}

// Boards deals a set of boards numbered from first to last, with the dealer and
// vulnerability each number gives.
func (s Shuffler) Boards(first, last int) ([]bridge.Board, error) {
	if first < 1 || last < first {
		return nil, fmt.Errorf("boards %d to %d: want a range starting at 1 or more", first, last)
	}
	if last-first >= 1000 {
		return nil, fmt.Errorf("boards %d to %d: at most 1000 boards in a set", first, last)
	}
	out := make([]bridge.Board, 0, last-first+1)
	for n := first; n <= last; n++ {
		out = append(out, bridge.NewBoard(n, s.Deal(n)))
	}
	return out, nil
}

// Rotate turns a deal round the table by a number of seats clockwise, so that what North
// held goes to East when turns is one. Some clubs rotate a set of boards so that a pair who
// played them in the afternoon can play them again in the evening without knowing them.
func Rotate(d bridge.Deal, turns int) bridge.Deal {
	var out bridge.Deal
	for _, seat := range bridge.Seats {
		to := bridge.Seat(((int(seat)+turns)%4 + 4) % 4)
		out[to] = d[seat]
	}
	return out
}

// Duplicates finds pairs of boards in a set holding the same deal, which a set dealt from a
// seed should never have but a set keyed in by hand sometimes does.
func Duplicates(boards []bridge.Board) [][2]int {
	var out [][2]int
	seen := map[bridge.Deal]int{}
	for _, b := range boards {
		if first, ok := seen[b.Deal]; ok {
			out = append(out, [2]int{first, b.Number})
			continue
		}
		seen[b.Deal] = b.Number
	}
	return out
}
