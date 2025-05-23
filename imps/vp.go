package imps

import (
	"fmt"
	"math"
)

// tau is the golden ratio's reciprocal, the base of the WBF's continuous scale.
var tau = (math.Sqrt(5) - 1) / 2

// Blitz is the IMP margin that wins a match of so many boards by 20 victory points to
// nothing on the WBF 2013 scale: fifteen times the square root of the number of boards.
func Blitz(boards int) float64 { return 15 * math.Sqrt(float64(boards)) }

// VictoryPoints converts a match's IMP margin to victory points on the WBF 2013 continuous
// 20 point scale, to two decimals, for the winner and the loser. The winner's share grows as
// 10 + 10 (1 - tau^(3M/B)) / (1 - tau^3) for a margin M and blitz B, and stops at 20.
func VictoryPoints(margin, boards int) (winner, loser float64, err error) {
	if boards < 1 {
		return 0, 0, fmt.Errorf("a match of %d boards", boards)
	}
	m := math.Abs(float64(margin))
	b := Blitz(boards)
	if m >= b {
		return 20, 0, nil
	}
	vp := 10 + 10*(1-math.Pow(tau, 3*m/b))/(1-math.Pow(tau, 3))
	winner = math.Round(vp*100) / 100
	return winner, math.Round((20-winner)*100) / 100, nil
}

// ScaleRow is one line of a printed victory point scale.
type ScaleRow struct {
	Margin        int
	Winner, Loser float64
}

// Scale lists the victory points for every margin from 0 up to the blitz, as a scale card
// prints them for a match length.
func Scale(boards int) ([]ScaleRow, error) {
	if boards < 1 {
		return nil, fmt.Errorf("a match of %d boards", boards)
	}
	var out []ScaleRow
	for m := 0; ; m++ {
		w, l, _ := VictoryPoints(m, boards)
		out = append(out, ScaleRow{Margin: m, Winner: w, Loser: l})
		if w == 20 {
			return out, nil
		}
	}
}

// ForTeam gives one team's victory points from its own margin, which is negative when it
// lost.
func ForTeam(margin, boards int) (float64, error) {
	w, l, err := VictoryPoints(margin, boards)
	if margin < 0 {
		return l, err
	}
	return w, err
}
