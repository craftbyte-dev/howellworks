package render

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/dds"
	"github.com/craftbyte-dev/howellworks/eval"
	"github.com/craftbyte-dev/howellworks/par"
)

// suitLines writes a hand as four lines, a suit to a line with its letter: "S AK65". A void
// is a dash.
func suitLines(h bridge.Hand) [4]string {
	var out [4]string
	for i, s := range bridge.Suits {
		var b strings.Builder
		b.WriteString(s.String())
		b.WriteByte(' ')
		ranks := h.Ranks(s)
		if len(ranks) == 0 {
			b.WriteByte('-')
		}
		for _, r := range ranks {
			b.WriteString(r.String())
		}
		out[i] = b.String()
	}
	return out
}

// Diagram draws a board as a hand record does: the board's particulars at the top left,
// North above, West and East either side and South below, with each hand's points.
func Diagram(b bridge.Board) string {
	const col = 20
	grid := make([][]byte, 14)
	put := func(row, at int, text string) {
		line := grid[row]
		for len(line) < at+len(text) {
			line = append(line, ' ')
		}
		copy(line[at:], text)
		grid[row] = line
	}
	put(0, 0, fmt.Sprintf("Board %d", b.Number))
	put(1, 0, "Dealer "+b.Dealer.Name())
	put(2, 0, "Vul "+b.Vulnerability.String())
	block := func(seat bridge.Seat, row, at int) {
		h := b.Deal[seat]
		put(row, at, fmt.Sprintf("%s %d", seat.Name(), eval.HCP(h)))
		for i, line := range suitLines(h) {
			put(row+1+i, at, line)
		}
	}
	block(bridge.North, 0, col)
	block(bridge.West, 5, 0)
	block(bridge.East, 5, 2*col)
	block(bridge.South, 9, col)
	var out strings.Builder
	for _, line := range grid {
		if len(line) == 0 {
			continue
		}
		out.WriteString(strings.TrimRight(string(line), " "))
		out.WriteByte('\n')
	}
	return out.String()
}

// Recap is the diagram with the double dummy table and par below it, when they are known.
func Recap(b bridge.Board, table *dds.Table, p *par.Result) string {
	var out strings.Builder
	out.WriteString(Diagram(b))
	if table != nil {
		out.WriteString("\nTricks double dummy\n")
		out.WriteString(table.String())
	}
	if p != nil {
		out.WriteString("\nPar " + p.String() + "\n")
	}
	return out.String()
}
