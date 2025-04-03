package par_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/dds"
	"github.com/craftbyte-dev/howellworks/par"
)

// flat is a table where every declarer takes the same number of tricks in every strain.
func flat(ns, ew int) dds.Table {
	var t dds.Table
	for _, s := range contract.Strains {
		t[s][bridge.North], t[s][bridge.South] = ns, ns
		t[s][bridge.East], t[s][bridge.West] = ew, ew
	}
	return t
}

func TestAGameMadeIsPar(t *testing.T) {
	tab := flat(6, 6)
	tab[contract.Spades][bridge.North], tab[contract.Spades][bridge.South] = 10, 10
	r := par.Of(tab, bridge.NoneVul, bridge.North)
	if r.Score != 420 || r.String() != "NS 420 4S by NS" || r.Tricks != 10 {
		t.Errorf("%s %+v", r, r)
	}
	// A game made with an overtrick by one declarer only.
	tab[contract.Spades][bridge.South] = 11
	r = par.Of(tab, bridge.NoneVul, bridge.East)
	if r.Score != 450 || r.String() != "NS 450 4S by S" {
		t.Errorf("%s", r)
	}
}

func TestASacrificeCheaperThanTheGame(t *testing.T) {
	tab := flat(6, 6)
	tab[contract.Spades][bridge.North], tab[contract.Spades][bridge.South] = 10, 10
	tab[contract.Hearts][bridge.East], tab[contract.Hearts][bridge.West] = 9, 9
	r := par.Of(tab, bridge.NSVul, bridge.North)
	if r.String() != "NS 300 5HX by EW" {
		t.Errorf("%s", r)
	}
	if r.Contract.Doubling != contract.Doubled || r.Tricks != 9 {
		t.Errorf("%+v", r)
	}
	// Vulnerable against not, the same sacrifice costs 500 against 620: still worth it.
	r = par.Of(tab, bridge.EWVul, bridge.North)
	if r.String() != "NS 420 4S by NS" {
		t.Errorf("unfavourable vulnerability: %s", r)
	}
}

func TestNobodyMakesAnything(t *testing.T) {
	r := par.Of(flat(6, 6), bridge.BothVul, bridge.West)
	if !r.Contract.Passed || r.Score != 0 || r.String() != "0 passed out" {
		t.Errorf("%s", r)
	}
}

func TestTheDealersSideBidsFirst(t *testing.T) {
	tab := flat(7, 7)
	for _, s := range []contract.Strain{contract.Clubs, contract.Diamonds, contract.Hearts, contract.Spades} {
		tab[s] = [4]int{6, 6, 6, 6}
	}
	if r := par.Of(tab, bridge.NoneVul, bridge.South); r.String() != "NS 90 1NT by NS" {
		t.Errorf("South deals: %s", r)
	}
	if r := par.Of(tab, bridge.NoneVul, bridge.West); r.String() != "EW 90 1NT by EW" {
		t.Errorf("West deals: %s", r)
	}
}

func TestParOfTheDealWithEachHandOneSuit(t *testing.T) {
	d, _ := bridge.ParseDeal("N:AKQJT98765432... .AKQJT98765432.. ..AKQJT98765432. ...AKQJT98765432")
	tab, _, err := dds.SolveTable(d, dds.Options{})
	if err != nil {
		t.Fatal(err)
	}
	for _, dealer := range bridge.Seats {
		r := par.Of(tab, bridge.NoneVul, dealer)
		if r.String() != "NS 1510 7S by NS" {
			t.Errorf("%s deals: %s", dealer.Name(), r)
		}
	}
}
