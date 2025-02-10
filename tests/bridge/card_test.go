package bridge_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
)

func TestCardIndexRoundTripsTheWholePack(t *testing.T) {
	seen := map[bridge.Card]bool{}
	for i := 0; i < 52; i++ {
		c := bridge.CardAt(i)
		if c.Index() != i {
			t.Fatalf("CardAt(%d).Index() = %d", i, c.Index())
		}
		if seen[c] {
			t.Fatalf("card %v twice", c)
		}
		seen[c] = true
	}
	if got := bridge.CardAt(0).String(); got != "C2" {
		t.Errorf("first card %s, want C2", got)
	}
	if got := bridge.CardAt(51).String(); got != "SA" {
		t.Errorf("last card %s, want SA", got)
	}
}

func TestParseCardEitherWayRound(t *testing.T) {
	cases := map[string]string{
		"SA": "SA", "AS": "SA", "h10": "HT", "dt": "DT", "Kc": "CK", "2d": "D2",
	}
	for in, want := range cases {
		c, err := bridge.ParseCard(in)
		if err != nil {
			t.Errorf("ParseCard(%q): %v", in, err)
			continue
		}
		if c.String() != want {
			t.Errorf("ParseCard(%q) = %s, want %s", in, c, want)
		}
	}
	for _, bad := range []string{"", "S", "S1", "X5", "SAK", "11"} {
		if _, err := bridge.ParseCard(bad); err == nil {
			t.Errorf("ParseCard(%q) accepted", bad)
		}
	}
}

func TestSuitAndRankNamesOutsideTheirRange(t *testing.T) {
	if got := bridge.Suit(7).String(); got != "Suit(7)" {
		t.Errorf("got %s", got)
	}
	if got := bridge.Rank(1).String(); got != "Rank(1)" {
		t.Errorf("got %s", got)
	}
	if _, ok := bridge.ParseSuit('x'); ok {
		t.Error("x read as a suit")
	}
	if _, ok := bridge.ParseRank('1'); ok {
		t.Error("1 read as a rank")
	}
}

func TestSeatsGoClockwise(t *testing.T) {
	if bridge.North.Next() != bridge.East || bridge.West.Next() != bridge.North {
		t.Error("Next does not go clockwise")
	}
	if bridge.East.Prev() != bridge.North || bridge.North.Prev() != bridge.West {
		t.Error("Prev does not go anticlockwise")
	}
	if bridge.South.Partner() != bridge.North || bridge.West.Partner() != bridge.East {
		t.Error("Partner is not opposite")
	}
	if bridge.South.Side() != bridge.NS || bridge.West.Side() != bridge.EW {
		t.Error("Side is wrong")
	}
	if bridge.EW.Other() != bridge.NS || bridge.NS.Seats() != [2]bridge.Seat{bridge.North, bridge.South} {
		t.Error("Side helpers are wrong")
	}
	if bridge.West.Name() != "West" || bridge.Seat(9).Name() != "Seat(9)" {
		t.Error("names are wrong")
	}
}

func TestParseSeatAndSide(t *testing.T) {
	for in, want := range map[string]bridge.Seat{"n": bridge.North, "EAST": bridge.East, " s ": bridge.South, "West": bridge.West} {
		got, err := bridge.ParseSeat(in)
		if err != nil || got != want {
			t.Errorf("ParseSeat(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := bridge.ParseSeat("nw"); err == nil {
		t.Error("nw accepted as a seat")
	}
	for in, want := range map[string]bridge.Side{"ns": bridge.NS, "E-W": bridge.EW, "N-S": bridge.NS} {
		got, err := bridge.ParseSide(in)
		if err != nil || got != want {
			t.Errorf("ParseSide(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := bridge.ParseSide("NE"); err == nil {
		t.Error("NE accepted as a side")
	}
}
