// Package render writes results the way a scorer pins them on the wall: ranking lists,
// travellers, hand diagrams and guide cards, as plain text, CSV or JSON.
package render

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// Table is rows of text under a heading, each column padded to its widest cell.
type Table struct {
	Head  []string
	Rows  [][]string
	Right []bool // columns aligned to the right, as numbers are
}

// Add appends a row.
func (t *Table) Add(cells ...string) { t.Rows = append(t.Rows, cells) }

// Text lays the table out with two spaces between columns and no trailing spaces.
func (t Table) Text() string {
	widths := make([]int, len(t.Head))
	for i, h := range t.Head {
		widths[i] = utf8.RuneCountInString(h)
	}
	for _, row := range t.Rows {
		for i, c := range row {
			if i < len(widths) {
				widths[i] = max(widths[i], utf8.RuneCountInString(c))
			}
		}
	}
	var b strings.Builder
	line := func(cells []string) {
		var l strings.Builder
		for i := range widths {
			cell := ""
			if i < len(cells) {
				cell = cells[i]
			}
			pad := strings.Repeat(" ", widths[i]-utf8.RuneCountInString(cell))
			if i > 0 {
				l.WriteString("  ")
			}
			if i < len(t.Right) && t.Right[i] {
				l.WriteString(pad + cell)
			} else {
				l.WriteString(cell + pad)
			}
		}
		b.WriteString(strings.TrimRight(l.String(), " "))
		b.WriteByte('\n')
	}
	line(t.Head)
	for _, row := range t.Rows {
		line(row)
	}
	return b.String()
}

// Number writes a score with as many decimals as it needs, up to two: "4.5", "12", "0.17".
func Number(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}

// Fixed writes a number with exactly two decimals, as percentages are printed.
func Fixed(f float64) string {
	return strconv.FormatFloat(f, 'f', 2, 64)
}

// Signed writes a score with its sign, as IMPs are printed: "+3", "-0.5", "0".
func Signed(f float64) string {
	if f > 0 {
		return "+" + Number(f)
	}
	return Number(f)
}
