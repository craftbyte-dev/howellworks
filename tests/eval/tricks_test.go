package eval_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/eval"
)

func TestQuickTricksInHalves(t *testing.T) {
	cases := map[string]int{
		"AK32.AQ4.A87.K52": 4 + 3 + 2 + 1,
		"KQ32.K.QJ87.J852": 2,
		"5432.432.432.432": 0,
		"AKQ2.KQJ.T98.765": 6,
	}
	for s, want := range cases {
		if got := eval.QuickTricks(hand(t, s)); got != want {
			t.Errorf("%s: %d half tricks, want %d", s, got, want)
		}
	}
}

func TestSuitQuickTricks(t *testing.T) {
	h := hand(t, "K.K2.A.QJT987654")
	if eval.SuitQuickTricks(h, bridge.Spades) != 0 {
		t.Error("a singleton king is not a quick trick")
	}
	if eval.SuitQuickTricks(h, bridge.Hearts) != 1 {
		t.Error("a guarded king is half a trick")
	}
	if eval.SuitQuickTricks(h, bridge.Diamonds) != 2 {
		t.Error("an ace is a trick")
	}
	if eval.SuitQuickTricks(h, bridge.Clubs) != 0 {
		t.Error("QJ is no quick trick")
	}
}

func TestLengthAndShortnessPoints(t *testing.T) {
	h := hand(t, "AKJ65.Q8742.3.52")
	if eval.LengthPoints(h) != 2 {
		t.Errorf("length points %d", eval.LengthPoints(h))
	}
	if got := eval.ShortnessPoints(h, bridge.Spades); got != 3 {
		t.Errorf("shortness with spades %d", got)
	}
	if got := eval.ShortnessPoints(h, bridge.Clubs); got != 2 {
		t.Errorf("shortness with clubs as trumps %d", got)
	}
	if got := eval.ShortnessPoints(hand(t, "AK6.Q87.32.J765"), bridge.Hearts); got != 1 {
		t.Errorf("doubleton %d", got)
	}
}

func TestRuleOfTwenty(t *testing.T) {
	if !eval.RuleOfTwenty(hand(t, "AKJ65.Q8742.3.52")) {
		t.Error("10 points and two five card suits pass")
	}
	if eval.RuleOfTwenty(hand(t, "AQ3.K87.J632.743")) {
		t.Error("10 points and a flat hand fail")
	}
}

func TestSuitQuality(t *testing.T) {
	h := hand(t, "KQJ9876.A2.32.54")
	if got := eval.SuitQuality(h, bridge.Spades); got != 10 {
		t.Errorf("quality %d", got)
	}
	if got := eval.SuitQuality(h, bridge.Clubs); got != 2 {
		t.Errorf("quality %d", got)
	}
}

func TestPartnershipFit(t *testing.T) {
	d, err := bridge.ParseDeal("N:AK65.Q874.K3.A52 QJ.AK3.QJ987.KJ6 T972.J962.A5.Q83 843.T5.T642.T974")
	if err != nil {
		t.Fatal(err)
	}
	sides := eval.Sides(d)
	if sides[bridge.NS].HCP != 23 || sides[bridge.EW].HCP != 17 {
		t.Errorf("points %d %d", sides[bridge.NS].HCP, sides[bridge.EW].HCP)
	}
	suit, n := sides[bridge.NS].Fit()
	if suit != bridge.Spades || n != 8 {
		t.Errorf("NS fit %v %d", suit, n)
	}
	suit, n = sides[bridge.EW].Fit()
	if suit != bridge.Diamonds || n != 9 {
		t.Errorf("EW fit %v %d", suit, n)
	}
}
