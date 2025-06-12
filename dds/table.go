package dds

import (
	"fmt"
	"runtime"
	"strings"
	"sync"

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
// declared. The five strains share nothing, and are searched side by side by as many
// workers as the options allow.
func SolveTable(d bridge.Deal, opt Options) (Table, int, error) {
	type outcome struct {
		tricks [4]int
		nodes  int
		err    error
	}
	workers := opt.Workers
	if workers < 1 {
		workers = runtime.NumCPU()
	}
	results := make([]outcome, len(contract.Strains))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for w := 0; w < min(workers, len(contract.Strains)); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				r := &results[i]
				r.tricks, r.nodes, r.err = solveStrain(d, contract.Strains[i], opt)
			}
		}()
	}
	for i := range contract.Strains {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	var t Table
	nodes := 0
	for i, r := range results {
		nodes += r.nodes
		if r.err != nil {
			return Table{}, nodes, r.err
		}
		t[contract.Strains[i]] = r.tricks
	}
	return t, nodes, nil
}

// solveStrain finds every declarer's tricks in one strain.
func solveStrain(d bridge.Deal, strain contract.Strain, opt Options) ([4]int, int, error) {
	var out [4]int
	var s *solver
	for _, declarer := range bridge.Seats {
		p := Position{Hands: d, Strain: strain, Leader: declarer.Next()}
		fresh, total, err := newSolver(p)
		if err != nil {
			return out, 0, err
		}
		if s == nil {
			s = fresh
			s.configure(opt)
		} else {
			s.hands, s.leader, s.played = fresh.hands, fresh.leader, 0
		}
		// North and South take much the same in a strain whoever declares, so the result
		// for the partner already searched is the best first guess.
		guess := total / 2
		if partner := declarer.Partner(); partner < declarer {
			guess = out[partner]
		}
		if declarer.Side() == bridge.EW {
			guess = total - guess
		}
		ns, err := s.run(total, guess)
		if err != nil {
			return out, s.nodes, fmt.Errorf("%s by %s: %w", strain, declarer.Name(), err)
		}
		if declarer.Side() == bridge.NS {
			out[declarer] = ns
		} else {
			out[declarer] = total - ns
		}
	}
	return out, s.nodes, nil
}
