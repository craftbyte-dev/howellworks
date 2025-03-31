package dds

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
)

// Table is the double dummy result of a deal for every declarer in every strain: the tricks
// declarer takes with the opening lead from their left.
type Table [5][4]int // [strain][declarer]

// Tricks is the number of tricks a declarer takes in a strain.
func (t Table) Tricks(declarer bridge.Seat, strain contract.Strain) int {
	return t[strain][declarer]
}

// Makes reports the highest level a declarer makes in a strain, zero if not even one.
func (t Table) Makes(declarer bridge.Seat, strain contract.Strain) int {
	return max(0, t[strain][declarer]-6)
}

// Best is the most tricks either member of a side takes in a strain, and the one who takes
// them, North or East on a tie.
func (t Table) Best(side bridge.Side, strain contract.Strain) (bridge.Seat, int) {
	seats := side.Seats()
	a, b := t[strain][seats[0]], t[strain][seats[1]]
	if b > a {
		return seats[1], b
	}
	return seats[0], a
}

// String lays the table out as a hand record prints it: a row for each declarer, the
// strains across from no trumps down to clubs.
func (t Table) String() string {
	var b strings.Builder
	b.WriteString("     NT  S  H  D  C\n")
	for _, seat := range []bridge.Seat{bridge.North, bridge.South, bridge.East, bridge.West} {
		fmt.Fprintf(&b, "%-3s", seat)
		for _, strain := range []contract.Strain{contract.NoTrump, contract.Spades, contract.Hearts, contract.Diamonds, contract.Clubs} {
			fmt.Fprintf(&b, " %2d", t[strain][seat])
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// SolveTable fills the table for a deal. The four searches in each strain share one table
// of positions, since what North and South can take from a position does not depend on who
// declared.
func SolveTable(d bridge.Deal, opt Options) (Table, int, error) {
	var t Table
	nodes := 0
	for _, strain := range contract.Strains {
		var s *solver
		for _, declarer := range bridge.Seats {
			p := Position{Hands: d, Strain: strain, Leader: declarer.Next()}
			fresh, total, err := newSolver(p)
			if err != nil {
				return Table{}, nodes, err
			}
			if s == nil {
				s = fresh
				s.limit = opt.MaxNodes
				if s.limit == 0 {
					s.limit = 10_000_000
				}
			} else {
				s.hands, s.leader, s.played = fresh.hands, fresh.leader, 0
			}
			ns, err := s.run(total)
			if err != nil {
				return Table{}, s.nodes + nodes, fmt.Errorf("%s by %s: %w", strain, declarer.Name(), err)
			}
			if declarer.Side() == bridge.NS {
				t[strain][declarer] = ns
			} else {
				t[strain][declarer] = total - ns
			}
		}
		nodes += s.nodes
	}
	return t, nodes, nil
}
