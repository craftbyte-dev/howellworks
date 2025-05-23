package imps_test

import (
	"math"
	"testing"

	"github.com/craftbyte-dev/howellworks/imps"
)

func TestBlitzMargins(t *testing.T) {
	if imps.Blitz(16) != 60 || math.Abs(imps.Blitz(10)-47.43) > 0.01 {
		t.Errorf("%v %v", imps.Blitz(16), imps.Blitz(10))
	}
}

// A third of the blitz is worth 15 to 5 exactly: tau to the power one, halfway between
// 10 and 20 on the scale's curve.
func TestVictoryPointsForSixteenBoards(t *testing.T) {
	cases := []struct {
		margin int
		winner float64
	}{
		{0, 10}, {1, 10.31}, {10, 12.8}, {20, 15}, {30, 16.73}, {59, 19.92}, {60, 20}, {150, 20},
	}
	for _, c := range cases {
		w, l, err := imps.VictoryPoints(c.margin, 16)
		if err != nil {
			t.Fatal(err)
		}
		if w != c.winner || math.Abs(w+l-20) > 1e-9 {
			t.Errorf("margin %d: %v-%v, want %v", c.margin, w, l, c.winner)
		}
		lw, ll, _ := imps.VictoryPoints(-c.margin, 16)
		if lw != w || ll != l {
			t.Errorf("a negative margin scores differently: %v %v", lw, ll)
		}
	}
}

func TestScaleRunsToTheBlitz(t *testing.T) {
	rows, err := imps.Scale(16)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 61 || rows[60].Winner != 20 || rows[59].Winner == 20 {
		t.Fatalf("%d rows", len(rows))
	}
	for i := 1; i < len(rows); i++ {
		if rows[i].Winner < rows[i-1].Winner {
			t.Errorf("the scale falls at %d", i)
		}
	}
	if _, err := imps.Scale(0); err == nil {
		t.Error("a match of no boards has a scale")
	}
	if _, _, err := imps.VictoryPoints(3, 0); err == nil {
		t.Error("a match of no boards has victory points")
	}
}

func TestForTeam(t *testing.T) {
	if vp, _ := imps.ForTeam(-20, 16); vp != 5 {
		t.Errorf("loser %v", vp)
	}
	if vp, _ := imps.ForTeam(30, 16); vp != 16.73 {
		t.Errorf("winner %v", vp)
	}
}
