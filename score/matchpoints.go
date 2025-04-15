// Package score turns travellers into matchpoints, percentages and placings.
package score

import (
	"math"

	"github.com/craftbyte-dev/howellworks/travel"
)

// Scored is one result on a board with the matchpoints each side earned.
type Scored struct {
	travel.Result
	NSMP, EWMP float64
}

// Board is one board's results matchpointed.
type Board struct {
	Number  int
	Top     float64 // the most a pair can score on it
	Results []Scored
	Played  int // results that were really played, artificial scores left out
}

// Matchpoints scores the results of one board. A pair scores one matchpoint for each pair
// in its direction it beat and a half for each it tied with, so the top is one less than the
// number of times the board was played. An artificial score is the given percentage of the
// top and takes no part in the comparison.
//
// When the board was played fewer times than the most any board was, given as expected,
// the scores are factored up by the Neuberg formula so that it carries the same weight as
// the other boards: (mp + 1/2) * expected / played - 1/2.
func Matchpoints(number int, results []travel.Result, expected int) Board {
	b := Board{Number: number}
	var played []int
	for _, r := range results {
		if r.Adjusted == nil {
			played = append(played, r.Score)
		}
	}
	b.Played = len(played)
	if expected < b.Played {
		expected = b.Played
	}
	b.Top = float64(max(expected-1, 0))
	for _, r := range results {
		s := Scored{Result: r}
		if r.Adjusted != nil {
			s.NSMP = b.Top * float64(r.Adjusted.NS) / 100
			s.EWMP = b.Top * float64(r.Adjusted.EW) / 100
			b.Results = append(b.Results, s)
			continue
		}
		mp := 0.0
		for _, other := range played {
			switch {
			case r.Score > other:
				mp++
			case r.Score == other:
				mp += 0.5
			}
		}
		mp -= 0.5 // the result tied with itself
		if b.Played < expected && b.Played > 0 {
			mp = (mp+0.5)*float64(expected)/float64(b.Played) - 0.5
		}
		s.NSMP = round2(mp)
		s.EWMP = round2(b.Top - mp)
		b.Results = append(b.Results, s)
	}
	return b
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

// Percent is a pair's matchpoints on a board as a percentage of the top.
func (b Board) Percent(mp float64) float64 {
	if b.Top == 0 {
		return 50
	}
	return 100 * mp / b.Top
}
