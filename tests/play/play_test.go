package play_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/play"
)

// Each hand a complete suit: North spades, East hearts, South diamonds, West clubs.
const sorted = "N:AKQJT98765432... .AKQJT98765432.. ..AKQJT98765432. ...AKQJT98765432"

func setup(t *testing.T, deal, k string) *play.Play {
	t.Helper()
	d, err := bridge.ParseDeal(deal)
	if err != nil {
		t.Fatal(err)
	}
	c, err := contract.Parse(k)
	if err != nil {
		t.Fatal(err)
	}
	p, err := play.New(d, c)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func mustCard(t *testing.T, s string) bridge.Card {
	t.Helper()
	c, err := bridge.ParseCard(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestTrickWinners(t *testing.T) {
	cards := func(s ...string) []bridge.Card {
		var out []bridge.Card
		for _, x := range s {
			out = append(out, mustCard(t, x))
		}
		return out
	}
	tr := play.Trick{Leader: bridge.West, Cards: cards("H4", "HK", "H2", "HA")}
	if w := tr.Winner(contract.NoTrump); w != bridge.South {
		t.Errorf("highest heart: %v", w)
	}
	tr = play.Trick{Leader: bridge.West, Cards: cards("H4", "HK", "S2", "HA")}
	if w := tr.Winner(contract.Spades); w != bridge.East {
		t.Errorf("ruff: %v", w)
	}
	if w := tr.Winner(contract.Clubs); w != bridge.South {
		t.Errorf("discard: %v", w)
	}
	tr = play.Trick{Leader: bridge.North, Cards: cards("D4", "S3", "S9", "C2")}
	if w := tr.Winner(contract.Spades); w != bridge.South {
		t.Errorf("overruff: %v", w)
	}
}

func TestEveryoneDiscardsWhenEachHoldsOneSuit(t *testing.T) {
	// 7NT by North, East leads hearts: nobody else has a heart, so East wins every trick.
	p := setup(t, sorted, "7NT N")
	if p.Turn() != bridge.East {
		t.Fatalf("opening lead from %v", p.Turn())
	}
	for i := 0; i < 13; i++ {
		ranks := "AKQJT98765432"
		for _, suit := range []string{"H", "D", "C", "S"} {
			if err := p.Card(mustCard(t, suit+string(ranks[i]))); err != nil {
				t.Fatal(err)
			}
		}
	}
	if !p.Done() || p.Won(bridge.EW) != 13 || p.DeclarerTricks() != 0 {
		t.Errorf("EW %d NS %d", p.Won(bridge.EW), p.Won(bridge.NS))
	}
	if err := p.Card(mustCard(t, "SA")); err == nil {
		t.Error("a card after the last trick")
	}
}

func TestFollowSuitAndHoldTheCard(t *testing.T) {
	p := setup(t, "N:AKQJ.AKQ.AKQ.AKQ T987.JT9.JT9.JT9 6543.876.876.876 2.5432.5432.5432", "4S N")
	if err := p.Card(mustCard(t, "SA")); err == nil || !strings.Contains(err.Error(), "East does not hold SA") {
		t.Errorf("%v", err)
	}
	if err := p.Card(mustCard(t, "HJ")); err != nil {
		t.Fatal(err)
	}
	if err := p.Card(mustCard(t, "S6")); err == nil || !strings.Contains(err.Error(), "South plays S6 holding hearts") {
		t.Errorf("%v", err)
	}
	for _, c := range []string{"H8", "H5", "HA"} {
		if err := p.Card(mustCard(t, c)); err != nil {
			t.Fatal(err)
		}
	}
	if p.Played() != 1 || p.DeclarerTricks() != 1 || p.Turn() != bridge.North {
		t.Errorf("after one trick: %d %d %v", p.Played(), p.DeclarerTricks(), p.Turn())
	}
	if p.Hand(bridge.North).Len() != 12 || len(p.Tricks()) != 2 {
		t.Error("cards or tricks not kept")
	}
	got, err := p.Claim(12)
	if err != nil || got != 13 {
		t.Errorf("claim %d %v", got, err)
	}
	if _, err := p.Claim(13); err == nil {
		t.Error("claimed more tricks than are left")
	}
}

func TestNoPlayForAPassedBoardOrABadDeal(t *testing.T) {
	d, _ := bridge.ParseDeal(sorted)
	if _, err := play.New(d, contract.PassedOut); err == nil {
		t.Error("a passed board has play")
	}
	if _, err := play.New(bridge.Deal{}, contract.Contract{Level: 1, Strain: contract.Clubs}); err == nil {
		t.Error("an empty deal has play")
	}
}
