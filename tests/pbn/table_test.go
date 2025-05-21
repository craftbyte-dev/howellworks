package pbn_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/dds"
	"github.com/craftbyte-dev/howellworks/par"
	"github.com/craftbyte-dev/howellworks/pbn"
)

func sampleTable() dds.Table {
	var t dds.Table
	for _, s := range contract.Strains {
		for _, seat := range bridge.Seats {
			t[s][seat] = 6
		}
	}
	t[contract.Spades][bridge.North], t[contract.Spades][bridge.South] = 10, 10
	t[contract.Spades][bridge.East], t[contract.Spades][bridge.West] = 3, 3
	return t
}

func TestTableRoundTripsThroughAFile(t *testing.T) {
	tab := sampleTable()
	p := par.Of(tab, bridge.NoneVul, bridge.North)
	g := pbn.FromBoard(bridge.NewBoard(1, bridge.Deal{}))
	g.SetTable(tab, p)
	var out strings.Builder
	if err := pbn.Write(&out, []pbn.Game{g}); err != nil {
		t.Fatal(err)
	}
	text := out.String()
	for _, want := range []string{
		"[OptimumResultTable \"Declarer;Denomination\\2R;Result\\2R\"]\nN NT 6\nN S 10\nN H 6\n",
		"W C 6\n",
		"[OptimumScore \"NS 420\"]\n",
		"[ParContract \"NS 4S\"]\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in\n%s", want, text)
		}
	}
	games, err := pbn.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	back, ok, err := games[0].Table()
	if err != nil || !ok || back != tab {
		t.Errorf("%v %v\n%s", ok, err, back)
	}
	if games[0].Get("OptimumResultTable") != `Declarer;Denomination\2R;Result\2R` {
		t.Errorf("header %q", games[0].Get("OptimumResultTable"))
	}
}

func TestParTagsForEastWestAndAPassOut(t *testing.T) {
	tab := sampleTable()
	tab[contract.Spades] = [4]int{3, 10, 3, 10}
	g := pbn.FromBoard(bridge.NewBoard(2, bridge.Deal{}))
	g.SetTable(tab, par.Of(tab, bridge.EWVul, bridge.East))
	if g.Get("OptimumScore") != "EW 620" || g.Get("ParContract") != "EW 4S" {
		t.Errorf("%s %s", g.Get("OptimumScore"), g.Get("ParContract"))
	}
	var flat dds.Table
	for _, s := range contract.Strains {
		flat[s] = [4]int{6, 6, 6, 6}
	}
	g.SetTable(flat, par.Of(flat, bridge.NoneVul, bridge.North))
	if g.Get("OptimumScore") != "NS 0" || g.Get("ParContract") != "Pass" {
		t.Errorf("%s %s", g.Get("OptimumScore"), g.Get("ParContract"))
	}
}

func TestTableErrors(t *testing.T) {
	head := "[Board \"1\"]\n[OptimumResultTable \"Declarer;Denomination\\\\2R;Result\\\\2R\"]\n"
	full := ""
	for _, seat := range []string{"N", "S", "E", "W"} {
		for _, s := range []string{"NT", "S", "H", "D", "C"} {
			full += seat + " " + s + " 6\n"
		}
	}
	cases := map[string]string{
		"N NT\n":           "3:1: table: want a declarer",
		"Q NT 6\n":         "not a seat",
		"N Z 6\n":          "not a strain",
		"N NT 14\n":        "not a number of tricks",
		"N NT 6\nN NT 7\n": "4:1: table: North in NT given twice",
		"N NT 6\n":         "2:1: table: 1 of the 20 results given",
		full:               "",
	}
	for rows, want := range cases {
		games, err := pbn.Read(strings.NewReader(head + rows))
		if err != nil {
			t.Fatal(err)
		}
		_, ok, err := games[0].Table()
		if want == "" {
			if err != nil || !ok {
				t.Errorf("a full table: %v", err)
			}
			continue
		}
		if !ok || err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", rows, err, want)
		}
	}
	games, _ := pbn.Read(strings.NewReader("[Board \"1\"]\n"))
	if _, ok, err := games[0].Table(); ok || err != nil {
		t.Error("a game with no table has one")
	}
}
