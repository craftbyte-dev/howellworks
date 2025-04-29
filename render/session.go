package render

import (
	"strconv"

	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/score"
)

// FieldName names a field for a heading.
func FieldName(l movement.Line) string {
	switch l {
	case movement.NSLine:
		return "North south"
	case movement.EWLine:
		return "East west"
	}
	return "All pairs"
}

// Ranking is a field's placings: rank, pair, matchpoints, the top and the percentage.
func Ranking(field []score.Standing, names map[movement.Pair]string) string {
	t := Table{
		Head:  []string{"Rank", "Pair", "Names", "MPs", "Top", "Pct"},
		Right: []bool{true, true, false, true, true, true},
	}
	for _, st := range field {
		t.Add(st.Rank, st.Pair.String(), names[st.Pair], Number(st.MP), Number(st.Top), Fixed(st.Percent))
	}
	return t.Text()
}

// IMPRanking is a field's placings when it was scored at IMPs.
func IMPRanking(field []score.Standing, names map[movement.Pair]string) string {
	t := Table{
		Head:  []string{"Rank", "Pair", "Names", "IMPs", "Boards"},
		Right: []bool{true, true, false, true, true},
	}
	for _, st := range field {
		t.Add(st.Rank, st.Pair.String(), names[st.Pair], Signed(st.MP), strconv.Itoa(st.Boards))
	}
	return t.Text()
}

// Traveller lists every result on a board with the matchpoints each side scored, highest
// north south score first, as the travelling score slip reads once scored.
func Traveller(b score.Board) string {
	t := Table{
		Head:  []string{"NS", "EW", "Contract", "By", "Lead", "Result", "NS score", "EW score", "NS MPs", "EW MPs"},
		Right: []bool{true, true, false, false, false, false, true, true, true, true},
	}
	rows := append([]score.Scored(nil), b.Results...)
	sortScored(rows)
	for _, r := range rows {
		cells := []string{r.NS.String(), r.EW.String()}
		switch {
		case r.Adjusted != nil:
			cells = append(cells, "A"+strconv.Itoa(r.Adjusted.NS)+"/"+strconv.Itoa(r.Adjusted.EW), "", "", "", "", "")
		case r.Contract.Passed:
			cells = append(cells, "Pass", "", "", "", "", "")
		default:
			lead := ""
			if r.Lead != nil {
				lead = r.Lead.String()
			}
			ns, ew := "", ""
			if r.Score >= 0 {
				ns = strconv.Itoa(r.Score)
			} else {
				ew = strconv.Itoa(-r.Score)
			}
			cells = append(cells, r.Contract.Short(), r.Contract.Declarer.String(), lead,
				contract.Result(r.Contract, r.Tricks), ns, ew)
		}
		cells = append(cells, Number(r.NSMP), Number(r.EWMP))
		t.Add(cells...)
	}
	return "Board " + strconv.Itoa(b.Number) + "\n" + t.Text()
}

// sortScored orders results by north south score, best first, artificial scores last.
func sortScored(rows []score.Scored) {
	key := func(r score.Scored) (bool, int) { return r.Adjusted != nil, -r.Score }
	for i := 1; i < len(rows); i++ {
		for j := i; j > 0; j-- {
			a1, s1 := key(rows[j-1])
			a2, s2 := key(rows[j])
			if a1 && !a2 || a1 == a2 && s1 > s2 {
				rows[j-1], rows[j] = rows[j], rows[j-1]
			} else {
				break
			}
		}
	}
}
