package render

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/score"
)

// FrequencyTable is a board's scores as a frequency sheet prints them: each north south
// score with how often it was reached, the matchpoints it earned both ways and the
// contracts that scored it, under a line naming the most popular contract.
func FrequencyTable(b score.Board) string {
	t := Table{
		Head:  []string{"NS", "EW", "Times", "NS MPs", "EW MPs", "Contracts"},
		Right: []bool{true, true, true, true, true, false},
	}
	for _, f := range score.Frequencies(b) {
		ns, ew := "", ""
		if f.Score > 0 {
			ns = strconv.Itoa(f.Score)
		} else if f.Score < 0 {
			ew = strconv.Itoa(-f.Score)
		} else {
			ns, ew = "0", "0"
		}
		t.Add(ns, ew, strconv.Itoa(f.Count), Number(f.NSMP), Number(f.EWMP), strings.Join(f.Titles, ", "))
	}
	heading := fmt.Sprintf("Board %d", b.Number)
	if c, n := score.Popular(b); n > 0 {
		heading += fmt.Sprintf(", most often %s (%d of %d)", c, n, b.Played)
	}
	return heading + "\n" + t.Text()
}
