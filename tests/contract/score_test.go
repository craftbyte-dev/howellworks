package contract_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
)

func mustParse(t *testing.T, s string) contract.Contract {
	t.Helper()
	c, err := contract.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// The figures every scoring table prints.
func TestScoresFromTheTable(t *testing.T) {
	cases := []struct {
		contract string
		vul      bool
		tricks   int
		want     int
	}{
		{"1C S", false, 7, 70},
		{"2S S", false, 9, 140},
		{"3NT S", false, 9, 400},
		{"3NT S", true, 9, 600},
		{"3NT S", true, 10, 630},
		{"4H S", false, 10, 420},
		{"4S S", true, 11, 650},
		{"5D S", false, 11, 400},
		{"5C S", true, 11, 600},
		{"1NT S", false, 8, 120},
		{"2NT S", false, 8, 120},
		{"6NT S", false, 12, 990},
		{"6S S", true, 12, 1430},
		{"7NT S", true, 13, 2220},
		{"7C S", false, 13, 1440},
		{"2HX S", false, 8, 470},
		{"1NTX S", true, 7, 180},
		{"1CX S", false, 7, 140},
		{"1CX S", false, 8, 240},
		{"1CXX S", false, 7, 230},
		{"2CX S", false, 8, 180},
		{"3SXX S", true, 9, 960},
		{"4SX S", true, 11, 990},
		{"4SXX S", true, 11, 1480},
		{"7NTXX S", true, 13, 2980},
	}
	for _, c := range cases {
		got := contract.Score(mustParse(t, c.contract), c.vul, c.tricks)
		if got != c.want {
			t.Errorf("%s vul=%v %d tricks: %d, want %d", c.contract, c.vul, c.tricks, got, c.want)
		}
	}
}

func TestUndertricks(t *testing.T) {
	cases := []struct {
		contract string
		vul      bool
		down     int
		want     int
	}{
		{"4S S", false, 1, -50},
		{"4S S", true, 2, -200},
		{"4SX S", false, 1, -100},
		{"4SX S", false, 2, -300},
		{"4SX S", false, 3, -500},
		{"4SX S", false, 4, -800},
		{"4SX S", false, 5, -1100},
		{"4SX S", true, 1, -200},
		{"4SX S", true, 2, -500},
		{"4SX S", true, 3, -800},
		{"4SXX S", false, 3, -1000},
		{"4SXX S", true, 2, -1000},
		{"7NTX S", true, 13, -3800},
	}
	for _, c := range cases {
		k := mustParse(t, c.contract)
		got := contract.Score(k, c.vul, k.Tricks()-c.down)
		if got != c.want {
			t.Errorf("%s vul=%v down %d: %d, want %d", c.contract, c.vul, c.down, got, c.want)
		}
	}
}

func TestContractPointsDecideGame(t *testing.T) {
	for s, want := range map[string]int{"3NT N": 100, "4H N": 120, "5C N": 100, "4D N": 80, "2HX N": 120, "1NTXX N": 160} {
		if got := contract.ContractPoints(mustParse(t, s)); got != want {
			t.Errorf("%s: %d, want %d", s, got, want)
		}
	}
	if contract.ContractPoints(contract.PassedOut) != 0 {
		t.Error("passed out has contract points")
	}
}

func TestNSScoreTakesTheSideAndItsVulnerability(t *testing.T) {
	south := mustParse(t, "4S S")
	west := mustParse(t, "4S W")
	if got := contract.NSScore(south, bridge.EWVul, 10); got != 420 {
		t.Errorf("NS not vulnerable: %d", got)
	}
	if got := contract.NSScore(west, bridge.EWVul, 10); got != -620 {
		t.Errorf("EW vulnerable: %d", got)
	}
	if got := contract.NSScore(west, bridge.NSVul, 9); got != 50 {
		t.Errorf("EW one down not vulnerable: %d", got)
	}
	if got := contract.NSScore(contract.PassedOut, bridge.BothVul, 0); got != 0 {
		t.Errorf("passed out: %d", got)
	}
	if contract.Score(contract.PassedOut, true, 0) != 0 {
		t.Error("passed out scores")
	}
}

func TestMakingLeavesRoomForOvertricks(t *testing.T) {
	if contract.Making(mustParse(t, "4S S")) != 3 || contract.Making(mustParse(t, "7NT S")) != 0 {
		t.Error("Making is wrong")
	}
}
