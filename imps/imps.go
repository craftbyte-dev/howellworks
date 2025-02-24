// Package imps converts score differences to international match points and match totals to
// victory points.
package imps

import (
	"fmt"
	"math"
)

// upper is the largest difference worth each number of IMPs, from 0 up to 23. Anything over
// 3990 is worth 24.
var upper = [24]int{
	10, 40, 80, 120, 160, 210, 260, 310, 360, 420, 490, 590,
	740, 890, 1090, 1290, 1490, 1740, 1990, 2240, 2490, 2990, 3490, 3990,
}

// Max is the most IMPs a single board can be worth.
const Max = 24

// FromDifference converts a difference in total points to IMPs, keeping its sign.
func FromDifference(diff int) int {
	sign := 1
	if diff < 0 {
		sign, diff = -1, -diff
	}
	for imps, top := range upper {
		if diff <= top {
			return sign * imps
		}
	}
	return sign * Max
}

// FromDifferenceFloat converts a difference that is not a multiple of ten, as one against a
// datum or an average of scores is, by rounding it to the nearest ten first, halves away
// from zero, so that the bands meet halfway between the figures the scale prints.
func FromDifferenceFloat(diff float64) int {
	return FromDifference(10 * int(math.Round(diff/10)))
}

// Range is the band of differences one number of IMPs covers.
type Range struct {
	IMPs     int
	From, To int // To is -1 for the open top band
}

// Table lists the whole IMP scale, band by band.
func Table() []Range {
	out := make([]Range, 0, Max+1)
	from := 0
	for imps, top := range upper {
		out = append(out, Range{IMPs: imps, From: from, To: top})
		from = top + 10
	}
	return append(out, Range{IMPs: Max, From: from, To: -1})
}

// String writes a band as a scale card does: "0-10", "4000+".
func (r Range) String() string {
	if r.To < 0 {
		return fmt.Sprintf("%d+", r.From)
	}
	return fmt.Sprintf("%d-%d", r.From, r.To)
}

// Match totals the IMPs of a teams match board by board, from the first team's side.
type Match struct {
	For, Against int
}

// Add scores one board: the first team's net score at both tables, which is its NS score at
// one table plus its EW score at the other.
func (m *Match) Add(net int) int {
	imps := FromDifference(net)
	if imps > 0 {
		m.For += imps
	} else {
		m.Against -= imps
	}
	return imps
}

// Margin is the first team's lead in IMPs, negative when it trails.
func (m Match) Margin() int { return m.For - m.Against }
