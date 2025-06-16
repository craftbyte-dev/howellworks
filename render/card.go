package render

import (
	"fmt"
	"math"
	"strconv"

	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/score"
)

// PersonalCard is a pair's own record of the session: every board they played, which way
// they sat, against whom, the contract and their score and matchpoints, with the total at
// the foot. Scores are from the pair's side, so a good board is always a positive one.
func PersonalCard(s score.Session, p movement.Pair, name string) (string, error) {
	t := Table{
		Head:  []string{"Board", "Sat", "Against", "Contract", "By", "Result", "Score", "MPs", "Top", "Pct"},
		Right: []bool{true, false, true, false, false, false, true, true, true, true},
	}
	var mp, top float64
	boards := 0
	for _, b := range s.Boards {
		for _, r := range b.Results {
			var sat string
			var opp movement.Pair
			var mine float64
			sign := 1
			switch p {
			case r.NS:
				sat, opp, mine = "NS", r.EW, r.NSMP
			case r.EW:
				sat, opp, mine, sign = "EW", r.NS, r.EWMP, -1
			default:
				continue
			}
			d := describe(r)
			scoreText := ""
			if d.Played {
				scoreText = strconv.Itoa(sign * r.Score)
			}
			t.Add(strconv.Itoa(b.Number), sat, opp.String(), d.Contract, d.Declarer, d.Result,
				scoreText, Number(mine), Number(b.Top), Fixed(b.Percent(mine)))
			mp += mine
			top += b.Top
			boards++
		}
	}
	if boards == 0 {
		return "", fmt.Errorf("pair %s played no boards", p)
	}
	pct := 50.0
	if top > 0 {
		pct = 100 * mp / top
	}
	t.Add("", "", "", "", "", "", "Total", Number(math.Round(mp*100)/100), Number(top), Fixed(pct))
	heading := "Pair " + p.String()
	if name != "" {
		heading += ", " + name
	}
	return heading + "\n" + t.Text(), nil
}
