package pbn_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/pbn"
)

const played = `[Board "1"]
[Deal "N:AKQJ.AKQ.AKQ.AKQ T987.JT9.JT9.JT9 6543.876.876.876 2.5432.5432.5432"]
[Contract "4S"]
[Declarer "N"]
[Play "E"]
HJ H8 H5 HA
D9 D8 D5 DA
CT C8 C5 CK
- - - -
*
`

func game(t *testing.T, text string) pbn.Game {
	t.Helper()
	games, err := pbn.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return games[0]
}

func TestPlayRecordFollowsTheLeader(t *testing.T) {
	g := game(t, played)
	b, _ := g.Board()
	c, _ := contract.Parse("4S N")
	p, ok, err := g.Play(b.Deal, c)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	if p.Played() != 3 || p.DeclarerTricks() != 3 {
		t.Errorf("played %d declarer %d", p.Played(), p.DeclarerTricks())
	}
	if p.Turn() != bridge.North {
		t.Errorf("North won the last trick, but %v is to play", p.Turn())
	}
}

func TestPlayErrors(t *testing.T) {
	c, _ := contract.Parse("4S N")
	cases := map[string]string{
		"[Play \"Q\"]\n":              "play: not a seat",
		"[Play \"S\"]\n":              "South leads but the opening lead is East's",
		"[Play \"E\"]\nHJ H8 H5\n":    "want four cards, got 3",
		"[Play \"E\"]\nHJ H8 H5 HZ\n": "not a card",
		"[Play \"E\"]\nHJ S6 H5 HA\n": "South plays S6 holding hearts",
	}
	for tail, want := range cases {
		text := "[Board \"1\"]\n[Deal \"N:AKQJ.AKQ.AKQ.AKQ T987.JT9.JT9.JT9 6543.876.876.876 2.5432.5432.5432\"]\n" + tail
		g := game(t, text)
		b, _ := g.Board()
		_, _, err := g.Play(b.Deal, c)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", tail, err, want)
		}
	}
	g := game(t, "[Board \"1\"]\n[Play \"E\"]\n")
	if _, _, err := g.Play(bridge.Deal{}, c); err == nil || !strings.Contains(err.Error(), "holds 0 cards") {
		t.Errorf("no deal: %v", err)
	}
	g = game(t, "[Board \"1\"]\n")
	if p, ok, err := g.Play(bridge.Deal{}, c); p != nil || ok || err != nil {
		t.Error("a game with no play section has play")
	}
}
