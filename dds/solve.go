// Package dds finds how many tricks each side can take when every player can see all four
// hands and plays perfectly: the double dummy result.
package dds

import (
	"errors"
	"fmt"
	"math/bits"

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
	// MaxNodes stops a search that visits more positions; zero means ten million. A table
	// gives each strain its own limit.
	MaxNodes int
	// Workers is how many strains of a table are searched at once; zero means one for each
	// processor.
	Workers int
	// MaxTable is how many positions a search remembers before it forgets them all and
	// starts again, which bounds its memory; zero means four million, a few hundred
	// megabytes.
	MaxTable int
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
	table  map[key]bounds
	cap    int
}

// key identifies a position at the start of a trick. The ranks in each suit are compressed
// to the cards still out, so that two positions differing only in which small cards have
// gone share one entry.
type key struct {
	hands  [4][4]uint16
	leader int8
}

// bounds is what is known of a position's value: lower <= NS tricks <= upper.
type bounds struct{ lower, upper int8 }

// Solve searches a position to the end of the play.
func Solve(p Position, opt Options) (Result, error) {
	s, total, err := newSolver(p)
	if err != nil {
		return Result{}, err
	}
	s.configure(opt)
	ns, err := s.run(total, total/2)
	if err != nil {
		return Result{Nodes: s.nodes}, err
	}
	return Result{NS: ns, EW: total - ns, Nodes: s.nodes}, nil
}

func newSolver(p Position) (*solver, int, error) {
	s := &solver{trumps: -1, leader: int(p.Leader), table: map[key]bounds{}}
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

// configure applies a search's limits.
func (s *solver) configure(opt Options) {
	s.limit = opt.MaxNodes
	if s.limit == 0 {
		s.limit = 10_000_000
	}
	s.cap = opt.MaxTable
	if s.cap == 0 {
		s.cap = 1 << 22
	}
}

// run finds the exact value by a series of null window searches, each asking only whether
// North and South can take at least so many tricks, starting from a guess. The table keeps
// what each one learns, so the later ones are cheap, and a good guess saves most of them.
func (s *solver) run(total, guess int) (int, error) {
	lower, upper := 0, total
	guess = min(max(guess, 0), total)
	for lower < upper {
		target := max(guess, lower+1)
		v := s.search(target-1, target)
		if s.nodes > s.limit {
			return 0, ErrTooHard
		}
		if v < target {
			upper = v
		} else {
			lower = v
		}
		guess = v
	}
	return lower, nil
}

// winner is the offset from the leader of the card winning a full trick.
func (s *solver) winner() int {
	best := 0
	for i := 1; i < 4; i++ {
		if s.beats(s.trick[i], s.trick[best]) {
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
	if moves.n == 0 {
		return 0
	}
	if s.played == 0 {
		return s.searchTrickStart(alpha, beta, player, maximising, &moves)
	}
	return s.searchMoves(alpha, beta, player, maximising, &moves)
}

// searchTrickStart looks a position up in the table before searching it, and records what
// the search found: an exact value inside the window, or a bound outside it.
func (s *solver) searchTrickStart(alpha, beta, player int, maximising bool, moves *moveList) int {
	k := s.key()
	b, ok := s.table[k]
	if !ok {
		b = bounds{0, int8(bitsLeft(s.hands[player]))}
	}
	if int(b.lower) >= beta || b.lower == b.upper {
		return int(b.lower)
	}
	if int(b.upper) <= alpha {
		return int(b.upper)
	}
	if q := s.quickTricks(player); q > 0 {
		if maximising && q >= beta {
			return q
		}
		if !maximising && bitsLeft(s.hands[player])-q <= alpha {
			return bitsLeft(s.hands[player]) - q
		}
	}
	v := s.searchMoves(alpha, beta, player, maximising, moves)
	switch {
	case v <= alpha:
		b.upper = min(b.upper, int8(v))
	case v >= beta:
		b.lower = max(b.lower, int8(v))
	default:
		b.lower, b.upper = int8(v), int8(v)
	}
	if s.nodes <= s.limit {
		if len(s.table) >= s.cap {
			s.table = make(map[key]bounds, s.cap/4)
		}
		s.table[k] = b
	}
	return v
}

// quickTricks counts the tricks the player on lead can cash at once: in each suit, the top
// cards they hold that nobody can beat. A side suit counts only when the opponents hold no
// trumps, or when both have at least as many cards in it as the winners being counted.
func (s *solver) quickTricks(player int) int {
	lho, rho := (player+1)%4, (player+3)%4
	oppTrumps := false
	if s.trumps >= 0 {
		oppTrumps = s.hands[lho][s.trumps]|s.hands[rho][s.trumps] != 0
	}
	n := 0
	for suit := 0; suit < 4; suit++ {
		mine := s.hands[player][suit]
		if mine == 0 {
			continue
		}
		var live uint16
		for p := 0; p < 4; p++ {
			live |= s.hands[p][suit]
		}
		top := 0
		for r := 14; r >= 2; r-- {
			bit := uint16(1) << r
			if live&bit == 0 {
				continue
			}
			if mine&bit == 0 {
				break
			}
			top++
		}
		if suit != s.trumps && oppTrumps {
			short := min(bitsOf(s.hands[lho][suit]), bitsOf(s.hands[rho][suit]))
			top = min(top, short)
		}
		n += top
	}
	return min(n, bitsLeft(s.hands[player]))
}

func bitsOf(m uint16) int {
	n := 0
	for ; m != 0; m &= m - 1 {
		n++
	}
	return n
}

func bitsLeft(hand [4]uint16) int {
	n := 0
	for _, m := range hand {
		for ; m != 0; m &= m - 1 {
			n++
		}
	}
	return n
}

// key compresses the ranks in each suit to the cards still held, highest first.
func (s *solver) key() key {
	k := key{leader: int8(s.leader)}
	for suit := 0; suit < 4; suit++ {
		h0, h1, h2, h3 := s.hands[0][suit], s.hands[1][suit], s.hands[2][suit], s.hands[3][suit]
		live := h0 | h1 | h2 | h3
		next := uint(14)
		for live != 0 {
			r := uint(15 - bits.LeadingZeros16(live))
			bit := uint16(1) << r
			to := uint16(1) << next
			switch {
			case h0&bit != 0:
				k.hands[0][suit] |= to
			case h1&bit != 0:
				k.hands[1][suit] |= to
			case h2&bit != 0:
				k.hands[2][suit] |= to
			default:
				k.hands[3][suit] |= to
			}
			live &^= bit
			next--
		}
	}
	return k
}

func (s *solver) searchMoves(alpha, beta, player int, maximising bool, moves *moveList) int {
	best := 14
	if maximising {
		best = -1
	}
	for _, m := range moves.cards[:moves.n] {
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

// moveList holds the cards a player may try, in the order to try them. It lives on the
// stack, which keeps the search from allocating at every node.
type moveList struct {
	n     int
	cards [13]int
}

func (l *moveList) push(c int) { l.cards[l.n] = c; l.n++ }

// moves lists the cards a player may play: any card on lead, otherwise one of the suit led
// if they hold any. Of a run of cards with no card of another hand between them only the
// highest is tried, since playing any one of them comes to the same.
//
// Leads come sure winners first and then from the lowest card up; a player following tries
// the cheapest card that wins the trick first, then the lowest, and plays low at once when
// partner is already winning.
func (s *solver) moves(player int) moveList {
	var live [4]uint16
	for suit := 0; suit < 4; suit++ {
		live[suit] = s.hands[0][suit] | s.hands[1][suit] | s.hands[2][suit] | s.hands[3][suit]
	}
	for i := 0; i < s.played; i++ {
		live[s.trick[i]/16] |= 1 << (s.trick[i] % 16)
	}
	var cand moveList
	collect := func(suit int) {
		mine := s.hands[player][suit]
		others := live[suit] &^ mine
		inRun := false
		for r := 14; r >= 2; r-- {
			bit := uint16(1) << r
			switch {
			case mine&bit != 0:
				if !inRun {
					cand.push(suit*16 + r)
				}
				inRun = true
			case others&bit != 0:
				inRun = false
			}
		}
	}
	following := s.played > 0 && s.hands[player][s.trick[0]/16] != 0
	if following {
		collect(s.trick[0] / 16)
	} else {
		for suit := 3; suit >= 0; suit-- {
			collect(suit)
		}
	}
	var out moveList
	if s.played == 0 {
		// Sure winners, highest suit first, then the rest lowest first.
		for i := 0; i < cand.n; i++ {
			c := cand.cards[i]
			if live[c/16]>>(c%16+1) == 0 {
				out.push(c)
			}
		}
		for i := cand.n - 1; i >= 0; i-- {
			c := cand.cards[i]
			if live[c/16]>>(c%16+1) != 0 {
				out.push(c)
			}
		}
		return out
	}
	best := 0
	for i := 1; i < s.played; i++ {
		if s.beats(s.trick[i], s.trick[best]) {
			best = i
		}
	}
	partnerWinning := (s.leader+best)%4 == (player+2)%4
	top := s.trick[best]
	// Candidates run from high to low: the winners, cheapest first, then the losers,
	// lowest first.
	if !partnerWinning {
		for i := cand.n - 1; i >= 0; i-- {
			if s.beats(cand.cards[i], top) {
				out.push(cand.cards[i])
			}
		}
	}
	for i := cand.n - 1; i >= 0; i-- {
		if partnerWinning || !s.beats(cand.cards[i], top) {
			out.push(cand.cards[i])
		}
	}
	return out
}

// beats reports whether card c beats card over in the current strain.
func (s *solver) beats(c, over int) bool {
	if c/16 == over/16 {
		return c > over
	}
	return c/16 == s.trumps
}
