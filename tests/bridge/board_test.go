package bridge_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
)

func TestDealerGoesRoundTheTable(t *testing.T) {
	want := []bridge.Seat{bridge.North, bridge.East, bridge.South, bridge.West, bridge.North}
	for i, seat := range want {
		if got := bridge.Dealer(i + 1); got != seat {
			t.Errorf("board %d dealer %v, want %v", i+1, got, seat)
		}
	}
	if bridge.Dealer(36) != bridge.West {
		t.Error("board 36 is dealt by West")
	}
}

func TestVulnerabilityFollowsTheSixteenBoardCycle(t *testing.T) {
	// As printed on every duplicate board.
	want := "None NS EW All NS EW All None EW All None NS All None NS EW"
	got := ""
	for b := 1; b <= 16; b++ {
		if b > 1 {
			got += " "
		}
		got += bridge.VulnerabilityOf(b).String()
	}
	if got != want {
		t.Errorf("cycle\n got %s\nwant %s", got, want)
	}
	for b := 1; b <= 16; b++ {
		if bridge.VulnerabilityOf(b) != bridge.VulnerabilityOf(b+16) {
			t.Errorf("board %d and %d differ", b, b+16)
		}
	}
}

func TestVulnerableBySide(t *testing.T) {
	cases := []struct {
		v      bridge.Vulnerability
		ns, ew bool
	}{
		{bridge.NoneVul, false, false},
		{bridge.NSVul, true, false},
		{bridge.EWVul, false, true},
		{bridge.BothVul, true, true},
	}
	for _, c := range cases {
		if c.v.Vulnerable(bridge.NS) != c.ns || c.v.Vulnerable(bridge.EW) != c.ew {
			t.Errorf("%v wrong", c.v)
		}
	}
	if bridge.Vulnerability(9).String() != "Vulnerability(9)" {
		t.Error("out of range name")
	}
}

func TestParseVulnerabilityAcceptsClubNames(t *testing.T) {
	for in, want := range map[string]bridge.Vulnerability{
		"None": bridge.NoneVul, "love": bridge.NoneVul, "-": bridge.NoneVul,
		"N-S": bridge.NSVul, "ns": bridge.NSVul, "E-W": bridge.EWVul,
		"Both": bridge.BothVul, "ALL": bridge.BothVul,
	} {
		got, err := bridge.ParseVulnerability(in)
		if err != nil || got != want {
			t.Errorf("ParseVulnerability(%q) = %v, %v", in, got, err)
		}
	}
	if _, err := bridge.ParseVulnerability("game"); err == nil {
		t.Error("game accepted")
	}
}

func TestNewBoardIsStandard(t *testing.T) {
	b := bridge.NewBoard(7, bridge.Deal{})
	if b.Dealer != bridge.South || b.Vulnerability != bridge.BothVul || !b.Standard() {
		t.Errorf("board 7: %+v", b)
	}
	b.Vulnerability = bridge.NoneVul
	if b.Standard() {
		t.Error("a board with the wrong vulnerability is standard")
	}
	if (bridge.Board{}).Standard() {
		t.Error("board 0 is standard")
	}
}

func TestBoardZeroPanics(t *testing.T) {
	for _, f := range []func(){func() { bridge.Dealer(0) }, func() { bridge.VulnerabilityOf(-1) }} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("no panic")
				}
			}()
			f()
		}()
	}
}
