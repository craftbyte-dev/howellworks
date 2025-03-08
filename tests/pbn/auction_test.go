package pbn_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/pbn"
)

func TestAuctionFromItsSection(t *testing.T) {
	text := "[Board \"5\"]\n[Auction \"N\"]\n1S Pass 2S Pass\n4S AP\n"
	games, err := pbn.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	a, ok, err := games[0].Auction()
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	c, err := a.Contract()
	if err != nil || c.String() != "4S by N" {
		t.Errorf("%v %v", c, err)
	}
}

func TestAuctionErrorsPointAtTheSection(t *testing.T) {
	for text, want := range map[string]string{
		"[Board \"5\"]\n[Auction \"Q\"]\nPass\n":          "2:1: auction: not a seat",
		"[Board \"5\"]\n[Auction \"N\"]\n1S 1H\n":         "3:1: auction: East bids 1H",
		"[Board \"5\"]\n[Auction \"E\"]\n1S Pass\nFive\n": "3:1: auction: not a call",
	} {
		games, err := pbn.Read(strings.NewReader(text))
		if err != nil {
			t.Fatal(err)
		}
		_, ok, err := games[0].Auction()
		if !ok || err == nil || !strings.HasPrefix(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
	games, _ := pbn.Read(strings.NewReader("[Board \"5\"]\n"))
	if _, ok, err := games[0].Auction(); ok || err != nil {
		t.Error("a game with no auction has one")
	}
}
