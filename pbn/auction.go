package pbn

import (
	"strings"

	"github.com/craftbyte-dev/howellworks/auction"
	"github.com/craftbyte-dev/howellworks/bridge"
)

// Auction reads the game's Auction tag and section. The tag's value is the dealer; it
// reports false when the game has no auction.
func (g Game) Auction() (auction.Auction, bool, error) {
	t := g.find("Auction")
	if t == nil {
		return auction.Auction{}, false, nil
	}
	dealer, err := bridge.ParseSeat(t.Value)
	if err != nil {
		return auction.Auction{}, true, &SyntaxError{Line: t.Line, Col: 1, Msg: "auction: " + err.Error()}
	}
	a, err := auction.Parse(dealer, strings.Join(t.Section, " "))
	if err != nil {
		return a, true, &SyntaxError{Line: t.Line + 1, Col: 1, Msg: "auction: " + err.Error()}
	}
	return a, true, nil
}
