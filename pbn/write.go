package pbn

import (
	"bufio"
	"io"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
)

// Roster is the mandatory tag set in the order an export file must give it. Every game
// written has all fifteen, empty where nothing is known.
var Roster = []string{
	"Event", "Site", "Date", "Board", "West", "North", "East", "South",
	"Dealer", "Vulnerable", "Deal", "Scoring", "Declarer", "Contract", "Result",
}

func inRoster(name string) bool {
	for _, r := range Roster {
		if r == name {
			return true
		}
	}
	return false
}

// Write writes games in export format: a header, the roster tags first in order, the rest
// in the order the game has them, and a blank line between games.
func Write(w io.Writer, games []Game) error {
	bw := bufio.NewWriter(w)
	bw.WriteString("% PBN 2.1\n% EXPORT\n")
	for i, g := range games {
		if i > 0 {
			bw.WriteByte('\n')
		}
		for _, name := range Roster {
			t := g.find(name)
			if t == nil {
				writeTag(bw, Tag{Name: name})
				continue
			}
			writeTag(bw, *t)
		}
		for _, t := range g.Tags {
			if !inRoster(t.Name) {
				writeTag(bw, t)
			}
		}
	}
	return bw.Flush()
}

func writeTag(w *bufio.Writer, t Tag) {
	w.WriteByte('[')
	w.WriteString(t.Name)
	w.WriteString(" \"")
	w.WriteString(escape(t.Value))
	w.WriteString("\"]\n")
	for _, line := range t.Section {
		w.WriteString(line)
		w.WriteByte('\n')
	}
}

// escape writes a value so that Read gives it back. A quote is always escaped; a backslash
// only where Read would take it as the start of an escape, before a quote, another
// backslash or the closing quote, so that the bare backslashes PBN tables carry in their
// headers, as in "Denomination\2R", are written the way other programs write them.
func escape(s string) string {
	if !strings.ContainsAny(s, "\"\\") {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '"':
			b.WriteByte('\\')
		case s[i] == '\\' && (i+1 == len(s) || s[i+1] == '"' || s[i+1] == '\\'):
			b.WriteByte('\\')
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// FromBoard makes a game for a board: its number, dealer, vulnerability and deal, written
// from the dealer as hand records usually are.
func FromBoard(b bridge.Board) Game {
	var g Game
	g.Set("Board", strconv.Itoa(b.Number))
	g.Set("Dealer", b.Dealer.String())
	g.Set("Vulnerable", b.Vulnerability.String())
	g.Set("Deal", b.Deal.String(b.Dealer))
	return g
}

// SetSection gives a tag a value and the lines that follow it, adding it when missing.
func (g *Game) SetSection(name, value string, lines []string) {
	g.Set(name, value)
	g.find(name).Section = lines
}

// Delete removes a tag, reporting whether the game had it.
func (g *Game) Delete(name string) bool {
	for i, t := range g.Tags {
		if t.Name == name {
			g.Tags = append(g.Tags[:i], g.Tags[i+1:]...)
			return true
		}
	}
	return false
}
