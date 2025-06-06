package dds_test

import (
	"errors"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/dds"
)

func TestTableOfTheSortedDeal(t *testing.T) {
	d, _ := bridge.ParseDeal("N:AKQJT98765432... .AKQJT98765432.. ..AKQJT98765432. ...AKQJT98765432")
	table, _, err := dds.SolveTable(d, dds.Options{})
	if err != nil {
		t.Fatal(err)
	}
	// In no trumps the opening leader runs their suit: North declaring has East lead hearts.
	if table.Tricks(bridge.North, contract.NoTrump) != 0 {
		t.Errorf("1NT by North: %d", table.Tricks(bridge.North, contract.NoTrump))
	}
	// West declaring has North lead spades.
	if table.Tricks(bridge.West, contract.NoTrump) != 0 {
		t.Errorf("by West: %d", table.Tricks(bridge.West, contract.NoTrump))
	}
	// In spades North draws nothing and makes all thirteen: every other card is a loser.
	if table.Tricks(bridge.North, contract.Spades) != 13 || table.Makes(bridge.North, contract.Spades) != 7 {
		t.Errorf("spades by North: %d", table.Tricks(bridge.North, contract.Spades))
	}
	// In clubs West is the only one with trumps.
	if table.Tricks(bridge.West, contract.Clubs) != 13 || table.Tricks(bridge.North, contract.Clubs) != 0 {
		t.Errorf("clubs: %d %d", table.Tricks(bridge.West, contract.Clubs), table.Tricks(bridge.North, contract.Clubs))
	}
	if table.Makes(bridge.North, contract.Clubs) != 0 {
		t.Error("North makes nothing in clubs")
	}
}

func TestTableAgreesWithSingleSolves(t *testing.T) {
	rng := rand.New(rand.NewPCG(19, 19))
	for i := 0; i < 15; i++ {
		d := ending(rng, 5)
		table, _, err := dds.SolveTable(d, dds.Options{})
		if err != nil {
			t.Fatal(err)
		}
		for _, strain := range contract.Strains {
			for _, declarer := range bridge.Seats {
				r := solve(t, dds.Position{Hands: d, Strain: strain, Leader: declarer.Next()})
				want := r.NS
				if declarer.Side() == bridge.EW {
					want = r.EW
				}
				if got := table.Tricks(declarer, strain); got != want {
					t.Fatalf("%s by %s: table %d, alone %d", strain, declarer.Name(), got, want)
				}
			}
		}
	}
}

func TestBestOfASide(t *testing.T) {
	var table dds.Table
	table[contract.Hearts][bridge.North] = 9
	table[contract.Hearts][bridge.South] = 10
	table[contract.Hearts][bridge.East] = 3
	table[contract.Hearts][bridge.West] = 3
	if seat, n := table.Best(bridge.NS, contract.Hearts); seat != bridge.South || n != 10 {
		t.Errorf("%v %d", seat, n)
	}
	if seat, n := table.Best(bridge.EW, contract.Hearts); seat != bridge.East || n != 3 {
		t.Errorf("%v %d", seat, n)
	}
}

func TestTableLayout(t *testing.T) {
	var table dds.Table
	for _, s := range contract.Strains {
		for _, seat := range bridge.Seats {
			table[s][seat] = int(s) + 2*int(seat)
		}
	}
	want := "     NT  S  H  D  C\nN    4  3  2  1  0\nS    8  7  6  5  4\nE    6  5  4  3  2\nW   10  9  8  7  6\n"
	if got := table.String(); got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestTableErrors(t *testing.T) {
	d, _ := bridge.ParseDeal("N:AK... Q... J... T...")
	if _, _, err := dds.SolveTable(d, dds.Options{}); err == nil {
		t.Error("an uneven deal was solved")
	}
	rng := rand.New(rand.NewPCG(1, 1))
	_, _, err := dds.SolveTable(ending(rng, 6), dds.Options{MaxNodes: 10})
	if !errors.Is(err, dds.ErrTooHard) || !strings.Contains(err.Error(), "NT by North") && !strings.Contains(err.Error(), "C by North") {
		t.Errorf("%v", err)
	}
}

func TestWorkersDoNotChangeTheTable(t *testing.T) {
	rng := rand.New(rand.NewPCG(46, 46))
	for i := 0; i < 5; i++ {
		d := ending(rng, 6)
		one, n1, err := dds.SolveTable(d, dds.Options{Workers: 1})
		if err != nil {
			t.Fatal(err)
		}
		many, n2, err := dds.SolveTable(d, dds.Options{Workers: 5})
		if err != nil {
			t.Fatal(err)
		}
		if one != many || n1 != n2 {
			t.Errorf("one worker %v (%d nodes), five %v (%d)", one, n1, many, n2)
		}
	}
}
