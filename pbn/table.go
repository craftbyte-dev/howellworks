package pbn

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/dds"
	"github.com/craftbyte-dev/howellworks/par"
)

// tableHeader is the column description PBN gives a table of double dummy results.
const tableHeader = `Declarer;Denomination\2R;Result\2R`

var tableStrains = []contract.Strain{contract.NoTrump, contract.Spades, contract.Hearts, contract.Diamonds, contract.Clubs}

// SetTable writes a double dummy table into the game as an OptimumResultTable, one row for
// each declarer and strain, and par as the OptimumScore and ParContract tags.
func (g *Game) SetTable(t dds.Table, p par.Result) {
	var rows []string
	for _, seat := range []bridge.Seat{bridge.North, bridge.South, bridge.East, bridge.West} {
		for _, s := range tableStrains {
			rows = append(rows, fmt.Sprintf("%s %s %d", seat, s, t.Tricks(seat, s)))
		}
	}
	g.SetSection("OptimumResultTable", tableHeader, rows)
	score := p.Score
	side := "NS"
	if score < 0 {
		side, score = "EW", -score
	}
	g.Set("OptimumScore", fmt.Sprintf("%s %d", side, score))
	if p.Contract.Passed {
		g.Set("ParContract", "Pass")
		return
	}
	var who strings.Builder
	for _, s := range p.Declarers {
		who.WriteString(s.String())
	}
	g.Set("ParContract", who.String()+" "+p.Contract.Short())
}

// Table reads a game's OptimumResultTable, reporting false when it has none. Every one of
// the twenty declarer and strain pairs must be given once.
func (g Game) Table() (dds.Table, bool, error) {
	t := g.find("OptimumResultTable")
	if t == nil {
		return dds.Table{}, false, nil
	}
	var out dds.Table
	seen := map[[2]int]bool{}
	for i, row := range t.Section {
		line := t.Line + 1 + i
		f := strings.Fields(row)
		if len(f) != 3 {
			return dds.Table{}, true, &SyntaxError{Line: line, Col: 1, Msg: "table: want a declarer, a strain and tricks"}
		}
		seat, err := bridge.ParseSeat(f[0])
		if err != nil {
			return dds.Table{}, true, &SyntaxError{Line: line, Col: 1, Msg: "table: " + err.Error()}
		}
		strain, err := contract.ParseStrain(f[1])
		if err != nil {
			return dds.Table{}, true, &SyntaxError{Line: line, Col: 1, Msg: "table: " + err.Error()}
		}
		n, err := strconv.Atoi(f[2])
		if err != nil || n < 0 || n > 13 {
			return dds.Table{}, true, &SyntaxError{Line: line, Col: 1, Msg: fmt.Sprintf("table: %q is not a number of tricks", f[2])}
		}
		k := [2]int{int(strain), int(seat)}
		if seen[k] {
			return dds.Table{}, true, &SyntaxError{Line: line, Col: 1, Msg: fmt.Sprintf("table: %s in %s given twice", seat.Name(), strain)}
		}
		seen[k] = true
		out[strain][seat] = n
	}
	if len(seen) != 20 {
		return dds.Table{}, true, &SyntaxError{Line: t.Line, Col: 1, Msg: fmt.Sprintf("table: %d of the 20 results given", len(seen))}
	}
	return out, true, nil
}
