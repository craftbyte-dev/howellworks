package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/movement"
)

func boardRange(m movement.Movement, set int) string {
	first, last := m.Boards(set)
	if first == last {
		return strconv.Itoa(first)
	}
	return fmt.Sprintf("%d-%d", first, last)
}

// TableCard is the card left on a table: for each round, the pairs who sit there and the
// boards they play.
func TableCard(m movement.Movement, table int) string {
	t := Table{Head: []string{"Round", "NS", "EW", "Boards"}, Right: []bool{true, true, true, false}}
	for _, s := range m.Sittings {
		if s.Table != table {
			continue
		}
		ns, ew := s.NS.String(), s.EW.String()
		if m.SitsOut(s) {
			if m.Phantom != nil && s.NS == *m.Phantom {
				ns = "out"
			} else {
				ew = "out"
			}
		}
		t.Add(strconv.Itoa(s.Round), ns, ew, boardRange(m, s.Set))
	}
	return fmt.Sprintf("Table %d\n%s", table, t.Text())
}

// PairCard is the card a pair carries round the room: where to sit each round, which way,
// whom they play and which boards.
func PairCard(m movement.Movement, p movement.Pair) string {
	t := Table{Head: []string{"Round", "Table", "Sit", "Against", "Boards"}, Right: []bool{true, true, false, true, false}}
	for _, s := range m.Sittings {
		var dir string
		var opp movement.Pair
		switch p {
		case s.NS:
			dir, opp = "NS", s.EW
		case s.EW:
			dir, opp = "EW", s.NS
		default:
			continue
		}
		against := opp.String()
		boards := boardRange(m, s.Set)
		if m.SitsOut(s) {
			dir, against, boards = "out", "", ""
		}
		t.Add(strconv.Itoa(s.Round), strconv.Itoa(s.Table), dir, against, boards)
	}
	return fmt.Sprintf("Pair %s\n%s", p, t.Text())
}

// Summary describes a movement in a few lines, and lists anything Check found wrong.
func Summary(m movement.Movement) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s\n", m.Name)
	fmt.Fprintf(&b, "%d tables, %d rounds of %d boards, %d boards in all\n", m.Tables, m.Rounds, m.BoardsPerRound, m.Rounds*m.BoardsPerRound)
	if m.Shared {
		b.WriteString("Tables share boards: pass them between the sharing tables during the round\n")
	}
	bal := movement.Comparisons(m)
	if bal.Mean > 0 {
		fmt.Fprintf(&b, "Comparisons between two pairs: %d to %d, %.1f on average\n", bal.Min, bal.Max, bal.Mean)
	}
	for _, p := range movement.Check(m) {
		fmt.Fprintf(&b, "Warning: %s\n", p)
	}
	return b.String()
}
