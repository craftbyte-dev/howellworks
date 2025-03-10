package pbn

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/play"
)

// Play replays the game's Play section on its deal in the given contract. Each line of the
// section is a trick, its columns the seats in order from the opening leader whoever led to
// it; "-" is a card not recorded and "*" ends the record. It reports false when the game has
// no play section.
func (g Game) Play(d bridge.Deal, c contract.Contract) (*play.Play, bool, error) {
	t := g.find("Play")
	if t == nil {
		return nil, false, nil
	}
	first, err := bridge.ParseSeat(t.Value)
	if err != nil {
		return nil, true, &SyntaxError{Line: t.Line, Col: 1, Msg: "play: " + err.Error()}
	}
	if first != c.Declarer.Next() {
		return nil, true, &SyntaxError{Line: t.Line, Col: 1, Msg: fmt.Sprintf("play: %s leads but the opening lead is %s's", first.Name(), c.Declarer.Next().Name())}
	}
	p, err := play.New(d, c)
	if err != nil {
		return nil, true, &SyntaxError{Line: t.Line, Col: 1, Msg: "play: " + err.Error()}
	}
	for i, line := range t.Section {
		lineNo := t.Line + 1 + i
		fields := strings.Fields(line)
		if len(fields) > 0 && fields[0] == "*" {
			break
		}
		if len(fields) != 4 {
			return nil, true, &SyntaxError{Line: lineNo, Col: 1, Msg: fmt.Sprintf("play: want four cards, got %d", len(fields))}
		}
		var cards [4]string
		for col, f := range fields {
			cards[(int(first)+col)%4] = f
		}
		for k := 0; k < 4; k++ {
			text := cards[p.Turn()]
			if text == "-" {
				return p, true, nil
			}
			card, err := bridge.ParseCard(text)
			if err != nil {
				return nil, true, &SyntaxError{Line: lineNo, Col: 1, Msg: "play: " + err.Error()}
			}
			if err := p.Card(card); err != nil {
				return nil, true, &SyntaxError{Line: lineNo, Col: 1, Msg: "play: " + err.Error()}
			}
		}
	}
	return p, true, nil
}
