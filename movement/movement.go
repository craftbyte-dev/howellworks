// Package movement lays out who plays which boards against whom in each round of a pairs
// event: the Mitchell, with its skip, and the Howell.
package movement

import (
	"fmt"
	"strconv"
	"strings"
)

// Line is the field a pair belongs to. In a Mitchell the north south and east west pairs are
// two fields numbered separately; in a Howell every pair is in one field.
type Line int8

// The fields a pair can be in.
const (
	Single Line = iota
	NSLine
	EWLine
)

// Pair names a pair by its field and number.
type Pair struct {
	Line   Line
	Number int
}

// String gives "7" for a Howell pair, "7NS" or "7EW" for a Mitchell one.
func (p Pair) String() string {
	switch p.Line {
	case NSLine:
		return strconv.Itoa(p.Number) + "NS"
	case EWLine:
		return strconv.Itoa(p.Number) + "EW"
	}
	return strconv.Itoa(p.Number)
}

// ParsePair reads a pair as String writes it, in any case.
func ParsePair(s string) (Pair, error) {
	t := strings.ToUpper(strings.TrimSpace(s))
	p := Pair{Line: Single}
	switch {
	case strings.HasSuffix(t, "NS"):
		p.Line, t = NSLine, strings.TrimSuffix(t, "NS")
	case strings.HasSuffix(t, "EW"):
		p.Line, t = EWLine, strings.TrimSuffix(t, "EW")
	}
	n, err := strconv.Atoi(t)
	if err != nil || n < 1 {
		return Pair{}, fmt.Errorf("not a pair: %q", s)
	}
	p.Number = n
	return p, nil
}

// Sitting is one table in one round: the pairs sitting north south and east west and the set
// of boards they play. Sets are numbered from 1.
type Sitting struct {
	Round, Table int
	NS, EW       Pair
	Set          int
	Switched     bool // an arrow switch round: the east west pair sits north south
}

// Movement is a complete plan of a session.
type Movement struct {
	Name           string
	Tables, Rounds int
	Sets           int
	BoardsPerRound int
	Sittings       []Sitting // ordered by round, then table
	Phantom        *Pair     // a pair that does not exist: whoever meets it sits out
	Shared         bool      // two tables may play the same set in a round, passing boards
}

// Boards is the first and last board number of a set.
func (m Movement) Boards(set int) (int, int) {
	first := (set-1)*m.BoardsPerRound + 1
	return first, first + m.BoardsPerRound - 1
}

// TotalBoards is the number of boards in play.
func (m Movement) TotalBoards() int { return m.Sets * m.BoardsPerRound }

// Round lists the sittings of one round.
func (m Movement) Round(r int) []Sitting {
	var out []Sitting
	for _, s := range m.Sittings {
		if s.Round == r {
			out = append(out, s)
		}
	}
	return out
}

// Pairs lists every pair in the movement, north south before east west, by number.
func (m Movement) Pairs() []Pair {
	seen := map[Pair]bool{}
	var out []Pair
	for _, line := range []Line{Single, NSLine, EWLine} {
		for n := 1; n <= 2*m.Tables; n++ {
			p := Pair{Line: line, Number: n}
			for _, s := range m.Sittings {
				if (s.NS == p || s.EW == p) && !seen[p] {
					seen[p] = true
					out = append(out, p)
				}
			}
		}
	}
	return out
}

// SitsOut reports whether a sitting is a sit out, one pair having the phantom as opponents.
func (m Movement) SitsOut(s Sitting) bool {
	return m.Phantom != nil && (s.NS == *m.Phantom || s.EW == *m.Phantom)
}

// mod is the remainder of a by n, never negative.
func mod(a, n int) int { return ((a % n) + n) % n }

// Mitchell is the movement for two fields: north south pairs stay at their tables, east west
// pairs move up a table each round and the boards move down one. With an even number of
// tables the east west pairs skip a table halfway through, or they would meet boards they
// have already played; played to the last round, each east west pair then misses one north
// south pair and meets another twice, on different boards.
func Mitchell(tables, rounds, boardsPerRound int) (Movement, error) {
	if tables < 3 {
		return Movement{}, fmt.Errorf("a Mitchell needs three tables or more, not %d", tables)
	}
	if rounds < 1 || rounds > tables {
		return Movement{}, fmt.Errorf("a Mitchell of %d tables has 1 to %d rounds, not %d", tables, tables, rounds)
	}
	if boardsPerRound < 1 {
		return Movement{}, fmt.Errorf("%d boards a round", boardsPerRound)
	}
	m := Movement{
		Name:   fmt.Sprintf("Mitchell, %d tables", tables),
		Tables: tables, Rounds: rounds, Sets: tables, BoardsPerRound: boardsPerRound,
	}
	skip := tables%2 == 0
	if skip {
		m.Name += " with a skip after round " + strconv.Itoa(tables/2)
	}
	for r := 0; r < rounds; r++ {
		shift := r
		if skip && r >= tables/2 {
			shift++
		}
		for t := 0; t < tables; t++ {
			m.Sittings = append(m.Sittings, Sitting{
				Round: r + 1, Table: t + 1,
				NS:  Pair{Line: NSLine, Number: t + 1},
				EW:  Pair{Line: EWLine, Number: mod(t-shift, tables) + 1},
				Set: mod(t+r, tables) + 1,
			})
		}
	}
	return m, nil
}

// WithPhantom marks a pair as missing, for a field one pair short: whoever is drawn against
// it sits the round out.
func (m Movement) WithPhantom(p Pair) (Movement, error) {
	for _, q := range m.Pairs() {
		if q == p {
			m.Phantom = &p
			m.Name += ", " + p.String() + " sitting out"
			return m, nil
		}
	}
	return m, fmt.Errorf("pair %s is not in the movement", p)
}

// ArrowSwitch turns the arrows in the given rounds of a Mitchell: the east west pair of each
// table sits north south and the north south pair east west, so that every pair plays some
// boards in each direction and both fields can be ranked as one. Switching the last round,
// or the last two, is usual.
func (m Movement) ArrowSwitch(rounds ...int) (Movement, error) {
	if len(m.Sittings) == 0 || m.Sittings[0].NS.Line != NSLine {
		return m, fmt.Errorf("only a Mitchell has arrows to switch")
	}
	out := m
	out.Sittings = append([]Sitting(nil), m.Sittings...)
	for _, r := range rounds {
		if r < 1 || r > m.Rounds {
			return m, fmt.Errorf("round %d: the movement has %d", r, m.Rounds)
		}
		for i := range out.Sittings {
			if s := &out.Sittings[i]; s.Round == r {
				s.NS, s.EW, s.Switched = s.EW, s.NS, true
			}
		}
	}
	out.Name += ", arrow switch in round " + joinInts(rounds)
	return out, nil
}

func joinInts(ns []int) string {
	parts := make([]string, len(ns))
	for i, n := range ns {
		parts[i] = strconv.Itoa(n)
	}
	return strings.Join(parts, " and ")
}
