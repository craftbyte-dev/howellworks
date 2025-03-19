package deal_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/deal"
	"github.com/craftbyte-dev/howellworks/eval"
)

func TestDealAStrongNoTrumpOpposite(t *testing.T) {
	spec, err := deal.ParseSpec(`
# a 1NT opening and a transfer
north: hcp 15-17, balanced
south: hearts 5+, hcp 8-
`)
	if err != nil {
		t.Fatal(err)
	}
	s := deal.Shuffler{Seed: 42}
	for board := 1; board <= 20; board++ {
		d, tries, err := s.ToOrder(spec, board, 100000)
		if err != nil {
			t.Fatal(err)
		}
		if tries < 1 {
			t.Errorf("%d tries", tries)
		}
		n, so := d[bridge.North], d[bridge.South]
		if p := eval.HCP(n); p < 15 || p > 17 || !eval.ShapeOf(n).Balanced() {
			t.Errorf("north %s", n)
		}
		if so.SuitLen(bridge.Hearts) < 5 || eval.HCP(so) > 8 {
			t.Errorf("south %s", so)
		}
	}
}

func TestShapesLosersAndControls(t *testing.T) {
	spec, err := deal.ParseSpec("east: shape 4-4-4-1, controls 3+\nwest: losers 9+, unbalanced, clubs 0-2")
	if err != nil {
		t.Fatal(err)
	}
	d, _, err := deal.Shuffler{Seed: 5}.ToOrder(spec, 1, 200000)
	if err != nil {
		t.Fatal(err)
	}
	if eval.ShapeOf(d[bridge.East]).Pattern() != "4-4-4-1" || eval.Controls(d[bridge.East]) < 3 {
		t.Errorf("east %s", d[bridge.East])
	}
	w := d[bridge.West]
	if eval.Losers(w) < 9 || eval.ShapeOf(w).Balanced() || w.SuitLen(bridge.Clubs) > 2 {
		t.Errorf("west %s", w)
	}
}

func TestAnImpossibleSpecGivesUp(t *testing.T) {
	spec, _ := deal.ParseSpec("north: spades 13\nsouth: spades 1+")
	_, tries, err := deal.Shuffler{Seed: 1}.ToOrder(spec, 1, 500)
	if err == nil || tries != 500 || !strings.Contains(err.Error(), "500 tries") {
		t.Errorf("%d %v", tries, err)
	}
}

func TestSpecErrors(t *testing.T) {
	cases := map[string]string{
		"north hcp 12":                   "line 1: want a seat",
		"middle: hcp 12":                 "not a seat",
		"north: hcp 12\nnorth: balanced": "line 2: North given twice",
		"north: hcp":                     "needs a value",
		"north: hcp 12 14":               "want one value",
		"north: hcp 17-15":               "bad range",
		"north: hcp lots":                "hcp",
		"north: shape 4-4-4-2":           "adding up to 13",
		"north: shape 4-4-x-1":           "shape",
		"north: length 5":                "unknown term",
	}
	for text, want := range cases {
		_, err := deal.ParseSpec(text)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}

func TestRangesOpenAtEitherEnd(t *testing.T) {
	spec, err := deal.ParseSpec("north: hcp 20+, spades 2-, points 20-37")
	if err != nil {
		t.Fatal(err)
	}
	h, _ := bridge.ParseHand("AK.AKQ2.AKJ32.K2")
	var d bridge.Deal
	d[bridge.North] = h
	if !spec.Fits(d) {
		t.Errorf("%s should fit", h)
	}
	h, _ = bridge.ParseHand("AKQ.AKQ2.AKJ3.K2")
	d[bridge.North] = h
	if spec.Fits(d) {
		t.Errorf("%s has three spades", h)
	}
}
