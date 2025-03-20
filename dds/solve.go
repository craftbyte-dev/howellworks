// Package dds finds how many tricks each side can take when every player can see all four
// hands and plays perfectly: the double dummy result.
package dds

import (
	"errors"
	"fmt"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
)

// ErrTooHard is returned when a search would visit more positions than its limit allows.
var ErrTooHard = errors.New("double dummy search went past its node limit")

// Position is a point in the play: the cards still held, the strain, the seat that led to
// the current trick and the cards already played to it.
type Position struct {
	Hands  bridge.Deal
	Strain contract.Strain
	Leader bridge.Seat
	Trick  []bridge.Card
}

// Options limits a search.
type Options struct {
	// MaxNodes stops a search that visits more positions; zero means ten million.
	MaxNodes int
}

// Result is the outcome of a search.
type Result struct {
	NS, EW int // tricks from this point on, the current trick included
	Nodes  int
}

type solver struct {
	hands  [4][4]uint16
	trumps int // -1 for no trumps
	leader int
	trick  [4]int // cards as suit*16+rank, in the order played
	played int
	nodes  int
	limit  int
}

// Solve searches a position to the end of the play.
func Solve(p Position, opt Options) (Result, error) {
	s, total, err := newSolver(p)
	if err != nil {
		return Result{}, err
	}
	s.limit = opt.MaxNodes
	if s.limit == 0 {
		s.limit = 10_000_000
	}
	ns, err := s.run(total)
	if err != nil {
		return Result{Nodes: s.nodes}, err
	}
	return Result{NS: ns, EW: total - ns, Nodes: s.nodes}, nil
}

func newSolver(p Position) (*solver, int, error) {
	s := &solver{trumps: -1, leader: int(p.Leader)}
	if suit, ok := p.Strain.Suit(); ok {
		s.trumps = int(suit)
	}
	if len(p.Trick) > 3 {
		return nil, 0, fmt.Errorf("a trick in progress holds at most three cards, not %d", len(p.Trick))
	}
	for _, seat := range bridge.Seats {
		for _, suit := range bridge.Suits {
			s.hands[seat][suit] = p.Hands[seat].Mask(suit)
		}
	}
	var seen bridge.Hand
	for _, seat := range bridge.Seats {
		if both := seen.Intersect(p.Hands[seat]); !both.Empty() {
			return nil, 0, fmt.Errorf("%s is in two hands", both.Cards()[0])
		}
		seen = seen.Union(p.Hands[seat])
	}
	lengths := [4]int{}
	for _, seat := range bridge.Seats {
		lengths[seat] = p.Hands[seat].Len()
	}
	for i, c := range p.Trick {
		if seen.Has(c) {
			return nil, 0, fmt.Errorf("%s is played and still held", c)
		}
		seen = seen.With(c)
		s.trick[i] = int(c.Suit)*16 + int(c.Rank)
		lengths[(s.leader+i)%4]++
	}
	s.played = len(p.Trick)
	for _, seat := range bridge.Seats {
		if lengths[seat] != lengths[0] {
			return nil, 0, fmt.Errorf("the hands do not hold the same number of cards")
		}
	}
	if s.played > 0 {
		led := s.trick[0] / 16
		for i := 1; i < s.played; i++ {
			seat := (s.leader + i) % 4
			if s.trick[i]/16 != led && s.hands[seat][led] != 0 {
				return nil, 0, fmt.Errorf("%s did not follow suit", bridge.Seat(seat).Name())
			}
		}
	}
	return s, lengths[0], nil
}

func (s *solver) run(total int) (int, error) {
	ns := s.search(-1, total+1)
	if s.nodes > s.limit {
		return 0, ErrTooHard
	}
	return ns, nil
}

// winner is the offset from the leader of the card winning a full trick.
func (s *solver) winner() int {
	best := 0
	for i := 1; i < 4; i++ {
		c, b := s.trick[i], s.trick[best]
		if c/16 == b/16 {
			if c > b {
				best = i
			}
		} else if c/16 == s.trumps {
			best = i
		}
	}
	return best
}

// search returns the tricks North and South take from here, searched within the window
// (alpha, beta): a result at or below alpha or at or above beta is only a bound.
func (s *solver) search(alpha, beta int) int {
	s.nodes++
	if s.nodes > s.limit {
		return 0
	}
	player := (s.leader + s.played) % 4
	maximising := player%2 == 0
	moves := s.moves(player)
	if len(moves) == 0 {
		return 0
	}
	best := 14
	if maximising {
		best = -1
	}
	for _, m := range moves {
		v := s.try(player, m, alpha, beta)
		if maximising {
			if v > best {
				best = v
			}
			if best > alpha {
				alpha = best
			}
		} else {
			if v < best {
				best = v
			}
			if best < beta {
				beta = best
			}
		}
		if alpha >= beta {
			break
		}
	}
	return best
}

func (s *solver) try(player, card, alpha, beta int) int {
	suit, rank := card/16, card%16
	s.hands[player][suit] &^= 1 << rank
	s.trick[s.played] = card
	s.played++
	var v int
	if s.played == 4 {
		leader := s.leader
		w := (leader + s.winner()) % 4
		bonus := 0
		if w%2 == 0 {
			bonus = 1
		}
		saved := s.trick
		s.leader, s.played = w, 0
		v = bonus + s.search(alpha-bonus, beta-bonus)
		s.leader, s.played, s.trick = leader, 4, saved
	} else {
		v = s.search(alpha, beta)
	}
	s.played--
	s.hands[player][suit] |= 1 << rank
	return v
}

// moves lists the cards a player may play: any card on lead, otherwise one of the suit led
// if they hold any.
func (s *solver) moves(player int) []int {
	var out []int
	add := func(suit int) {
		m := s.hands[player][suit]
		for r := 14; r >= 2; r-- {
			if m&(1<<r) != 0 {
				out = append(out, suit*16+r)
			}
		}
	}
	if s.played > 0 {
		led := s.trick[0] / 16
		if s.hands[player][led] != 0 {
			add(led)
			return out
		}
	}
	for suit := 3; suit >= 0; suit-- {
		add(suit)
	}
	return out
}
