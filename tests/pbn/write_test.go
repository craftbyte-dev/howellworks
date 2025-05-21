package pbn_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/pbn"
)

func TestWriteGivesTheRosterInOrder(t *testing.T) {
	var g pbn.Game
	g.Set("Note", "kept after the roster")
	g.Set("Deal", "N:- - - -")
	g.Set("Board", "3")
	g.Set("Event", `Club "B" final \ heat \\ end\`)
	var out strings.Builder
	if err := pbn.Write(&out, []pbn.Game{g}); err != nil {
		t.Fatal(err)
	}
	want := `% PBN 2.1
% EXPORT
[Event "Club \"B\" final \ heat \\\ end\\"]
[Site ""]
[Date ""]
[Board "3"]
[West ""]
[North ""]
[East ""]
[South ""]
[Dealer ""]
[Vulnerable ""]
[Deal "N:- - - -"]
[Scoring ""]
[Declarer ""]
[Contract ""]
[Result ""]
[Note "kept after the roster"]
`
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
	back, err := pbn.Read(strings.NewReader(out.String()))
	if err != nil {
		t.Fatal(err)
	}
	if got := back[0].Get("Event"); got != g.Get("Event") {
		t.Errorf("read back %q, wrote %q", got, g.Get("Event"))
	}
}

func TestWriteThenReadRoundTrips(t *testing.T) {
	d, err := bridge.ParseDeal("N:AK65.Q874.K3.A52 QJ.AK3.QJ987.KJ6 T972.J962.A5.Q83 843.T5.T642.T974")
	if err != nil {
		t.Fatal(err)
	}
	var games []pbn.Game
	for n := 1; n <= 3; n++ {
		g := pbn.FromBoard(bridge.NewBoard(n, d))
		g.SetSection("Auction", bridge.Dealer(n).String(), []string{"1S Pass 2S Pass", "4S AP"})
		games = append(games, g)
	}
	var out strings.Builder
	if err := pbn.Write(&out, games); err != nil {
		t.Fatal(err)
	}
	back, err := pbn.Read(strings.NewReader(out.String()))
	if err != nil {
		t.Fatal(err)
	}
	if len(back) != 3 {
		t.Fatalf("%d games back", len(back))
	}
	for i, g := range back {
		b, err := g.Board()
		if err != nil {
			t.Fatal(err)
		}
		if b.Number != i+1 || !b.Standard() || b.Deal != d {
			t.Errorf("board %d came back as %+v", i+1, b)
		}
		if len(g.Section("Auction")) != 2 {
			t.Errorf("board %d auction %q", i+1, g.Section("Auction"))
		}
	}
	if got := back[2].Get("Deal"); !strings.HasPrefix(got, "S:T972.") {
		t.Errorf("board 3 is written from its dealer: %s", got)
	}
}

func TestDeleteATag(t *testing.T) {
	g := pbn.FromBoard(bridge.NewBoard(1, bridge.Deal{}))
	if !g.Delete("Dealer") || g.Delete("Dealer") || g.Has("Dealer") {
		t.Error("Delete is wrong")
	}
	if len(g.Tags) != 3 {
		t.Errorf("%d tags left", len(g.Tags))
	}
}

func TestEmptyRosterTagsLeaveTheStandardBoard(t *testing.T) {
	var g pbn.Game
	g.Set("Board", "4")
	var out strings.Builder
	if err := pbn.Write(&out, []pbn.Game{g}); err != nil {
		t.Fatal(err)
	}
	back, err := pbn.Read(strings.NewReader(out.String()))
	if err != nil {
		t.Fatal(err)
	}
	b, err := back[0].Board()
	if err != nil {
		t.Fatal(err)
	}
	if b.Dealer != bridge.West || b.Vulnerability != bridge.BothVul || !b.Deal[bridge.North].Empty() {
		t.Errorf("empty tags changed the board: %+v", b)
	}
}
