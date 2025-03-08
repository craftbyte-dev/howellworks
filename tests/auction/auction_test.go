package auction_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/auction"
	"github.com/craftbyte-dev/howellworks/bridge"
)

func TestDeclarerIsTheFirstToNameTheStrain(t *testing.T) {
	// South opens 1H, North raises, then North bids 4H: South still declares.
	a, err := auction.Parse(bridge.South, "1H Pass 2H Pass 4H AP")
	if err != nil {
		t.Fatal(err)
	}
	c, err := a.Contract()
	if err != nil {
		t.Fatal(err)
	}
	if c.String() != "4H by S" {
		t.Errorf("contract %s", c)
	}
	if len(a.Calls) != 8 {
		t.Errorf("AP gave %d calls", len(a.Calls))
	}
}

func TestDoublesAndRedoubles(t *testing.T) {
	a, err := auction.Parse(bridge.North, "1S X XX Pass Pass Pass")
	if err != nil {
		t.Fatal(err)
	}
	c, _ := a.Contract()
	if c.String() != "1SXX by N" {
		t.Errorf("contract %s", c)
	}
	a, err = auction.Parse(bridge.West, "1NT Pass Pass X Pass Pass Pass")
	if err != nil {
		t.Fatal(err)
	}
	if c, _ := a.Contract(); c.String() != "1NTX by W" {
		t.Errorf("balancing double: %s", c)
	}
	a, _ = auction.Parse(bridge.East, "1C X 1D Pass Pass Pass")
	if c, _ := a.Contract(); c.String() != "1D by W" {
		t.Errorf("a new bid clears the double: %s", c)
	}
}

func TestPassedOut(t *testing.T) {
	a, err := auction.Parse(bridge.East, "Pass Pass Pass Pass")
	if err != nil {
		t.Fatal(err)
	}
	c, err := a.Contract()
	if err != nil || !c.Passed {
		t.Errorf("%v %v", c, err)
	}
	a, _ = auction.Parse(bridge.East, "AP")
	if len(a.Calls) != 4 {
		t.Errorf("AP alone gave %d passes", len(a.Calls))
	}
}

func TestIllegalCalls(t *testing.T) {
	cases := map[string]string{
		"1S 1H":                  "not higher than 1S",
		"1S 1S":                  "not higher",
		"X":                      "no opposing bid",
		"1S Pass X":              "no opposing bid",
		"1S X X":                 "no opposing bid",
		"XX":                     "redoubles",
		"1S X Pass XX":           "redoubles",
		"1S X Pass Pass XX":      "",
		"1S Pass Pass XX":        "redoubles",
		"Pass Pass Pass Pass 1C": "after the auction is over",
		"1Z":                     "not a call",
		"8S":                     "not a call",
		"S":                      "not a call",
	}
	for text, want := range cases {
		_, err := auction.Parse(bridge.North, text)
		if want == "" {
			if err != nil {
				t.Errorf("%q: %v", text, err)
			}
			continue
		}
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}

func TestUnfinishedAuctionHasNoContract(t *testing.T) {
	a, _ := auction.Parse(bridge.North, "1S Pass 2S")
	if _, err := a.Contract(); err == nil {
		t.Error("an unfinished auction has a contract")
	}
	if a.Turn() != bridge.West || a.Done() {
		t.Errorf("turn %v", a.Turn())
	}
}

func TestCallsReadTheWaysPeopleWriteThem(t *testing.T) {
	for in, want := range map[string]string{"p": "Pass", "Dbl": "X", "rdbl": "XX", "3n": "3NT", "2C!": "2C", "7nt": "7NT"} {
		c, err := auction.ParseCall(in)
		if err != nil || c.String() != want {
			t.Errorf("ParseCall(%q) = %v %v", in, c, err)
		}
	}
}

func TestStringLaysOutFourToALine(t *testing.T) {
	a, _ := auction.Parse(bridge.North, "1C =1= 1H $2 1S 2D 2S Pass 4S AP")
	want := "1C 1H 1S 2D\n2S Pass 4S Pass\nPass Pass"
	if got := a.String(); got != want {
		t.Errorf("String\n%s\nwant\n%s", got, want)
	}
}
