package score

import (
	"fmt"
	"math"
	"sort"

	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/travel"
)

// Standing is one pair's total over a session.
type Standing struct {
	Pair    movement.Pair
	MP, Top float64 // matchpoints scored and the most that could have been
	Boards  int
	Percent float64
	Rank    string // "1", or "2=" for a tie
}

// Session is a session scored: the boards and the standings in each field.
type Session struct {
	Boards []Board
	Fields map[movement.Line][]Standing
}

// Score matchpoints every board, factoring boards played fewer times than the most any
// board was, and totals each pair. A Mitchell has two fields, the north south and the east
// west pairs, each ranked on its own; a Howell has one.
func Score(results []travel.Result) Session {
	byBoard := travel.ByBoard(results)
	numbers := make([]int, 0, len(byBoard))
	expected := 0
	for n, rs := range byBoard {
		numbers = append(numbers, n)
		played := 0
		for _, r := range rs {
			if r.Adjusted == nil {
				played++
			}
		}
		expected = max(expected, played)
	}
	sort.Ints(numbers)
	s := Session{Fields: map[movement.Line][]Standing{}}
	totals := map[movement.Pair]*Standing{}
	add := func(p movement.Pair, mp, top float64) {
		st := totals[p]
		if st == nil {
			st = &Standing{Pair: p}
			totals[p] = st
		}
		st.MP += mp
		st.Top += top
		st.Boards++
	}
	for _, n := range numbers {
		b := Matchpoints(n, byBoard[n], expected)
		s.Boards = append(s.Boards, b)
		for _, r := range b.Results {
			add(r.NS, r.NSMP, b.Top)
			add(r.EW, r.EWMP, b.Top)
		}
	}
	for _, st := range totals {
		st.MP = round2(st.MP)
		if st.Top > 0 {
			st.Percent = math.Round(10000*st.MP/st.Top) / 100
		}
		s.Fields[st.Pair.Line] = append(s.Fields[st.Pair.Line], *st)
	}
	for line, field := range s.Fields {
		rank(field)
		s.Fields[line] = field
	}
	return s
}

// rank orders a field by percentage, best first, and gives tied pairs the same place
// marked with "=".
func rank(field []Standing) {
	sort.Slice(field, func(i, j int) bool {
		if field[i].Percent != field[j].Percent {
			return field[i].Percent > field[j].Percent
		}
		if field[i].Pair.Line != field[j].Pair.Line {
			return field[i].Pair.Line < field[j].Pair.Line
		}
		return field[i].Pair.Number < field[j].Pair.Number
	})
	for i := 0; i < len(field); {
		j := i
		for j < len(field) && field[j].Percent == field[i].Percent {
			j++
		}
		place := fmt.Sprint(i + 1)
		if j-i > 1 {
			place += "="
		}
		for k := i; k < j; k++ {
			field[k].Rank = place
		}
		i = j
	}
}

// Standing finds a pair's total in the session.
func (s Session) Standing(p movement.Pair) (Standing, bool) {
	for _, st := range s.Fields[p.Line] {
		if st.Pair == p {
			return st, true
		}
	}
	return Standing{}, false
}

// Overall ranks every pair of the session as one field, as an arrow switched Mitchell is
// ranked: on percentage, whichever field the pair started in.
func (s Session) Overall() []Standing {
	var all []Standing
	for _, field := range s.Fields {
		all = append(all, field...)
	}
	sort.SliceStable(all, func(i, j int) bool {
		if all[i].Pair.Line != all[j].Pair.Line {
			return all[i].Pair.Line < all[j].Pair.Line
		}
		return all[i].Pair.Number < all[j].Pair.Number
	})
	rank(all)
	return all
}
