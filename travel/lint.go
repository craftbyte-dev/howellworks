package travel

import (
	"fmt"
	"sort"

	"github.com/craftbyte-dev/howellworks/movement"
)

// Problem is a traveller line, or a missing one, that does not fit the movement.
type Problem struct {
	Line  int // 0 for a result that is missing
	Board int
	Text  string
}

func (p Problem) String() string {
	if p.Line == 0 {
		return fmt.Sprintf("board %d: %s", p.Board, p.Text)
	}
	return fmt.Sprintf("line %d: board %d: %s", p.Line, p.Board, p.Text)
}

type meeting struct {
	board  int
	ns, ew movement.Pair
}

// Lint checks a session's travellers against its movement: every board each table should
// have played has a result, no result is entered twice, and every result is between pairs
// who did meet on that board, sitting the way the movement put them. The problems come in
// board order, missing results after the board's other problems.
func Lint(results []Result, m movement.Movement) []Problem {
	expected := map[meeting]movement.Sitting{}
	for _, s := range m.Sittings {
		if m.SitsOut(s) {
			continue
		}
		first, last := m.Boards(s.Set)
		for b := first; b <= last; b++ {
			expected[meeting{b, s.NS, s.EW}] = s
		}
	}
	var out []Problem
	seen := map[meeting]int{}
	for _, r := range results {
		k := meeting{r.Board, r.NS, r.EW}
		if r.Board > m.TotalBoards() {
			out = append(out, Problem{r.Line, r.Board, fmt.Sprintf("the movement has %d boards", m.TotalBoards())})
			continue
		}
		if first, ok := seen[k]; ok {
			out = append(out, Problem{r.Line, r.Board, fmt.Sprintf("%s against %s entered again, first on line %d", r.NS, r.EW, first)})
			continue
		}
		seen[k] = r.Line
		if _, ok := expected[k]; ok {
			continue
		}
		if _, swapped := expected[meeting{r.Board, r.EW, r.NS}]; swapped {
			out = append(out, Problem{r.Line, r.Board, fmt.Sprintf("%s and %s are entered the wrong way round", r.NS, r.EW)})
			seen[meeting{r.Board, r.EW, r.NS}] = r.Line
			continue
		}
		out = append(out, Problem{r.Line, r.Board, fmt.Sprintf("%s does not play %s on this board", r.NS, r.EW)})
	}
	for k, s := range expected {
		if _, ok := seen[k]; !ok {
			out = append(out, Problem{0, k.board, fmt.Sprintf("no result for %s against %s (round %d, table %d)", k.ns, k.ew, s.Round, s.Table)})
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Board != b.Board {
			return a.Board < b.Board
		}
		if (a.Line == 0) != (b.Line == 0) {
			return b.Line == 0
		}
		if a.Line != b.Line {
			return a.Line < b.Line
		}
		return a.Text < b.Text
	})
	return out
}
