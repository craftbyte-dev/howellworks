package render

import (
	"sort"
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
		d := describe(r)
		ns, ew := "", ""
		switch {
		case r.Adjusted != nil || r.Contract.Passed:
		case r.Score >= 0:
			ns = d.Score
		default:
			ew = strconv.Itoa(-r.Score)
		}
		t.Add(r.NS.String(), r.EW.String(), d.Contract, d.Declarer, d.Lead, d.Result, ns, ew,
			Number(r.NSMP), Number(r.EWMP))
	}
	return "Board " + strconv.Itoa(b.Number) + "\n" + t.Text()
}

// sortScored orders results by north south score, best first, artificial scores last.
func sortScored(rows []score.Scored) {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if (a.Adjusted != nil) != (b.Adjusted != nil) {
			return b.Adjusted != nil
		}
		return a.Score > b.Score
	})
}

// described is a result as every output writes it, each part empty where it does not
// apply: an artificial score has only its contract column, a passed board its score.
type described struct {
	Contract, Declarer, Lead, Result string
	Score                            string // to north south
	Played                           bool
}

func describe(r score.Scored) described {
	switch {
	case r.Adjusted != nil:
		return described{Contract: r.Adjusted.String()}
	case r.Contract.Passed:
		return described{Contract: "Pass", Score: "0", Played: true}
	}
	d := described{
		Contract: r.Contract.Short(), Declarer: r.Contract.Declarer.String(),
		Result: contract.Result(r.Contract, r.Tricks), Score: strconv.Itoa(r.Score), Played: true,
	}
	if r.Lead != nil {
		d.Lead = r.Lead.String()
	}
	return d
}
