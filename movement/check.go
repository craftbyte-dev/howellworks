package movement

import (
	"fmt"
	"sort"
)

// Problem is something wrong with a movement, found by Check.
type Problem struct {
	Round int // 0 when the problem is not tied to one round
	Text  string
}

func (p Problem) String() string {
	if p.Round == 0 {
		return p.Text
	}
	return fmt.Sprintf("round %d: %s", p.Round, p.Text)
}

// Check looks for the mistakes a hand written movement can have: a pair in two places at
// once, a set at two tables that are not sharing, a pair meeting a set twice, or a pair
// facing the same opponents twice, which a skip Mitchell played to the last round does by
// design. Sets at two tables are allowed when the movement shares boards.
func Check(m Movement) []Problem {
	var out []Problem
	add := func(round int, format string, args ...any) {
		out = append(out, Problem{Round: round, Text: fmt.Sprintf(format, args...)})
	}
	played := map[Pair]map[int]int{}
	met := map[[2]Pair]int{}
	for r := 1; r <= m.Rounds; r++ {
		seated := map[Pair]int{}
		sets := map[int]int{}
		for _, s := range m.Round(r) {
			for _, p := range []Pair{s.NS, s.EW} {
				if t, ok := seated[p]; ok {
					add(r, "%s is at tables %d and %d", p, t, s.Table)
				}
				seated[p] = s.Table
			}
			if t, ok := sets[s.Set]; ok && !m.Shared {
				add(r, "set %d is at tables %d and %d", s.Set, t, s.Table)
			}
			sets[s.Set] = s.Table
			if s.Set < 1 || s.Set > m.Sets {
				add(r, "table %d plays set %d of %d", s.Table, s.Set, m.Sets)
			}
			if m.SitsOut(s) {
				continue
			}
			for _, p := range []Pair{s.NS, s.EW} {
				if played[p] == nil {
					played[p] = map[int]int{}
				}
				if first, ok := played[p][s.Set]; ok {
					add(r, "%s plays set %d again, first played in round %d", p, s.Set, first)
				} else {
					played[p][s.Set] = r
				}
			}
			met[meeting(s.NS, s.EW)]++
		}
	}
	keys := make([][2]Pair, 0, len(met))
	for k := range met {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return less(keys[i], keys[j]) })
	for _, k := range keys {
		if n := met[k]; n > 1 {
			add(0, "%s and %s meet %d times", k[0], k[1], n)
		}
	}
	return out
}

func meeting(a, b Pair) [2]Pair {
	if less([2]Pair{b, a}, [2]Pair{a, b}) {
		return [2]Pair{b, a}
	}
	return [2]Pair{a, b}
}

func less(a, b [2]Pair) bool {
	for i := 0; i < 2; i++ {
		if a[i].Line != b[i].Line {
			return a[i].Line < b[i].Line
		}
		if a[i].Number != b[i].Number {
			return a[i].Number < b[i].Number
		}
	}
	return false
}

// Balance measures how fairly a one field movement compares the pairs. Two pairs are
// compared on a board when both play it in the same direction, since their scores on it are
// then matchpointed against each other. In a perfectly balanced movement every two pairs
// are compared the same number of times.
type Balance struct {
	Pairs       []Pair
	Comparisons map[[2]Pair]int
	Min, Max    int
	Mean        float64
}

// Comparisons counts, for each two pairs, the boards on which they sit the same way. Each
// set counts as all its boards.
func Comparisons(m Movement) Balance {
	type seat struct {
		pair Pair
		ns   bool
	}
	bySet := map[int][]seat{}
	for _, s := range m.Sittings {
		if m.SitsOut(s) {
			continue
		}
		bySet[s.Set] = append(bySet[s.Set], seat{s.NS, true}, seat{s.EW, false})
	}
	b := Balance{Comparisons: map[[2]Pair]int{}}
	for _, seats := range bySet {
		for i := 0; i < len(seats); i++ {
			for j := i + 1; j < len(seats); j++ {
				if seats[i].ns == seats[j].ns && seats[i].pair != seats[j].pair {
					b.Comparisons[meeting(seats[i].pair, seats[j].pair)] += m.BoardsPerRound
				}
			}
		}
	}
	for _, p := range m.Pairs() {
		if m.Phantom == nil || p != *m.Phantom {
			b.Pairs = append(b.Pairs, p)
		}
	}
	total, n := 0, 0
	b.Min = -1
	for i := 0; i < len(b.Pairs); i++ {
		for j := i + 1; j < len(b.Pairs); j++ {
			if b.Pairs[i].Line != b.Pairs[j].Line && b.Pairs[i].Line != Single && b.Pairs[j].Line != Single {
				continue // a Mitchell never compares across the fields
			}
			c := b.Comparisons[meeting(b.Pairs[i], b.Pairs[j])]
			if b.Min < 0 || c < b.Min {
				b.Min = c
			}
			b.Max = max(b.Max, c)
			total += c
			n++
		}
	}
	if n > 0 {
		b.Mean = float64(total) / float64(n)
	}
	b.Min = max(b.Min, 0)
	return b
}

// Spread is the gap between the most and least compared pairs as a share of the mean:
// zero for a perfect movement.
func (b Balance) Spread() float64 {
	if b.Mean == 0 {
		return 0
	}
	return float64(b.Max-b.Min) / b.Mean
}
