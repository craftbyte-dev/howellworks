package eval_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/eval"
)

func hand(t *testing.T, s string) bridge.Hand {
	t.Helper()
	h, err := bridge.ParseHand(s)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

func TestHighCardPoints(t *testing.T) {
	cases := map[string]int{
		"AKQJ.AKQJ.AKQ.AK": 36,
		"432.432.5432.432": 0,
		"AQ93.KJ4.T87.Q52": 12,
		"KJT.Q9874.A.J632": 11,
	}
	for s, want := range cases {
		if got := eval.HCP(hand(t, s)); got != want {
			t.Errorf("%s: %d HCP, want %d", s, got, want)
		}
	}
	if eval.SuitHCP(hand(t, "AQ93.KJ4.T87.Q52"), bridge.Spades) != 6 {
		t.Error("spade points")
	}
}

func TestControls(t *testing.T) {
	if got := eval.Controls(hand(t, "AK32.K54.A87.Q52")); got != 6 {
		t.Errorf("controls %d", got)
	}
	if got := eval.Controls(hand(t, "QJ32.QJ4.QJ7.Q52")); got != 0 {
		t.Errorf("controls %d", got)
	}
}

func TestLosingTrickCount(t *testing.T) {
	cases := map[string]int{
		"AKQ2.AKQ.AKQ.AKQ": 0,
		"AQ93.KJ4.T87.Q52": 8,
		"KQJT987.-.A2.K32": 4,
		"A.K.Q.JT98765432": 5,
		"...AKQJT98765432": 0,
	}
	for s, want := range cases {
		if got := eval.Losers(hand(t, s)); got != want {
			t.Errorf("%s: %d losers, want %d", s, got, want)
		}
	}
	h := hand(t, "Q.KJ4.T87.AQ5432")
	if eval.SuitLosers(h, bridge.Spades) != 1 || eval.SuitLosers(h, bridge.Clubs) != 1 || eval.SuitLosers(h, bridge.Diamonds) != 3 {
		t.Error("suit losers")
	}
}

func TestShapeAndPattern(t *testing.T) {
	sh := eval.ShapeOf(hand(t, "AQ93.KJ4.T8765.2"))
	if sh.String() != "4=3=5=1" || sh.Pattern() != "5-4-3-1" {
		t.Errorf("shape %s pattern %s", sh, sh.Pattern())
	}
	if sh.Balanced() || sh.SemiBalanced() || sh.Longest() != 5 || sh.Shortest() != 1 {
		t.Error("5-4-3-1 classed wrongly")
	}
}

func TestBalancedHands(t *testing.T) {
	balanced := []string{"4=3=3=3", "3=4=2=4", "2=3=5=3"}
	semi := []string{"5=4=2=2", "2=2=3=6"}
	unbalanced := []string{"5=5=2=1", "4=4=4=1", "7=2=2=2", "6=4=2=1"}
	for _, s := range balanced {
		sh, _ := eval.ParseShape(s)
		if !sh.Balanced() || !sh.SemiBalanced() {
			t.Errorf("%s should be balanced", s)
		}
	}
	for _, s := range semi {
		sh, _ := eval.ParseShape(s)
		if sh.Balanced() || !sh.SemiBalanced() {
			t.Errorf("%s should be semi balanced", s)
		}
	}
	for _, s := range unbalanced {
		sh, _ := eval.ParseShape(s)
		if sh.SemiBalanced() {
			t.Errorf("%s should be unbalanced", s)
		}
	}
}

func TestParseShape(t *testing.T) {
	sh, err := eval.ParseShape("5431")
	if err != nil || sh != (eval.Shape{5, 4, 3, 1}) {
		t.Errorf("%v %v", sh, err)
	}
	for in, want := range map[string]string{"5=4=3": "four", "5=4=3=2": "adds up to 14", "5=4=x=1": "not a length"} {
		_, err := eval.ParseShape(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParseShape(%q) = %v", in, err)
		}
	}
}
