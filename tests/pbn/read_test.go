package pbn_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/pbn"
)

const twoBoards = `% PBN 2.1
% EXPORT
[Event "Tuesday pairs"]
[Site "Harrogate"]
[Date "2025.03.04"]
[Board "1"]
[Dealer "N"]
[Vulnerable "None"]
[Deal "N:AK65.Q874.K3.A52 QJ.AK3.QJ987.KJ6 T972.J962.A5.Q83 843.T5.T642.T974"]
{ North has an easy
  one spade opening }
[Note "a \"quoted\" word and a \\ backslash"]

[Event "#"]
[Site "#"]
[Board "2"]
[Deal "E:AK65.Q874.K3.A52 QJ.AK3.QJ987.KJ6 T972.J962.A5.Q83 843.T5.T642.T974"]
; a comment to the end of the line
`

func TestReadTwoGames(t *testing.T) {
	games, err := pbn.Read(strings.NewReader(twoBoards))
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 2 {
		t.Fatalf("%d games", len(games))
	}
	g := games[0]
	if g.Get("Event") != "Tuesday pairs" || g.Get("Date") != "2025.03.04" {
		t.Errorf("tags %+v", g.Tags)
	}
	if got := g.Get("Note"); got != `a "quoted" word and a \ backslash` {
		t.Errorf("escapes %q", got)
	}
	if games[1].Get("Event") != "Tuesday pairs" || games[1].Get("Site") != "Harrogate" {
		t.Error("# did not repeat the earlier value")
	}
	if g.Has("Auction") || g.Get("Auction") != "" || g.Section("Auction") != nil {
		t.Error("a missing tag is present")
	}
}

func TestBoardsFromTags(t *testing.T) {
	games, err := pbn.Read(strings.NewReader(twoBoards))
	if err != nil {
		t.Fatal(err)
	}
	b, err := games[0].Board()
	if err != nil {
		t.Fatal(err)
	}
	if b.Number != 1 || b.Dealer != bridge.North || b.Vulnerability != bridge.NoneVul {
		t.Errorf("board %+v", b)
	}
	if err := b.Deal.Validate(); err != nil {
		t.Error(err)
	}
	b2, err := games[1].Board()
	if err != nil {
		t.Fatal(err)
	}
	if b2.Dealer != bridge.East || b2.Vulnerability != bridge.NSVul {
		t.Errorf("board 2 takes its dealer and vulnerability from its number: %+v", b2)
	}
	if b2.Deal[bridge.East].SuitLen(bridge.Spades) != 4 {
		t.Error("the deal of board 2 starts with East")
	}
}

func TestSectionsFollowTheirTag(t *testing.T) {
	text := "[Board \"3\"]\n[Auction \"S\"]\n1S Pass 2S Pass\n4S AP\n[Result \"10\"]\n"
	games, err := pbn.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	sec := games[0].Section("Auction")
	if len(sec) != 2 || sec[1] != "4S AP" {
		t.Errorf("section %q", sec)
	}
	if games[0].Get("Result") != "10" {
		t.Error("the tag after a section was lost")
	}
}

func TestSetReplacesOrAdds(t *testing.T) {
	var g pbn.Game
	g.Set("Board", "4")
	g.Set("Board", "5")
	g.Set("Dealer", "W")
	if len(g.Tags) != 2 || g.Get("Board") != "5" {
		t.Errorf("%+v", g.Tags)
	}
}

func TestSyntaxErrorsSayWhere(t *testing.T) {
	cases := map[string]string{
		"[Board 1]":                           "1:8: tag Board: want a quoted value",
		"[Board \"1\"]\n[Deal \"N:AK.. - - -": "2:20: tag Deal: value never closed",
		"[ \"x\"]":                            "1:3: a tag needs a name",
		"[Board \"1\" x":                      "1:12: tag Board: want ] after the value",
		"loose text":                          "1:1: text before the first tag",
		"[Event \"#\"]":                       "1:1: Event repeats a value no earlier game gave",
		"[Board \"1\"]\n{ never closed\n":     "2:1: commentary never closed",
		"[Board \"1\"]\n[Board \"2\"]":        "2:2: tag Board given again, first on line 1",
	}
	for in, want := range cases {
		_, err := pbn.Read(strings.NewReader(in))
		var se *pbn.SyntaxError
		if !errors.As(err, &se) || err.Error() != want {
			t.Errorf("Read(%q) = %v, want %s", in, err, want)
		}
	}
}

func TestBoardErrors(t *testing.T) {
	cases := map[string]string{
		"[Event \"x\"]":                        "no Board tag",
		"[Board \"zero\"]":                     "1:1: board \"zero\"",
		"[Board \"1\"]\n[Dealer \"Q\"]":        "2:1: not a seat",
		"[Board \"1\"]\n[Vulnerable \"Some\"]": "2:1: not a vulnerability",
		"[Board \"1\"]\n[Deal \"N:AK..\"]":     "2:1: deal",
	}
	for in, want := range cases {
		games, err := pbn.Read(strings.NewReader(in))
		if err != nil {
			t.Fatalf("%q: %v", in, err)
		}
		_, err = games[0].Board()
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Board of %q = %v, want %q", in, err, want)
		}
	}
}

func TestByteOrderMarkAndCarriageReturns(t *testing.T) {
	text := "\ufeff[Board \"9\"]\r\n[Dealer \"N\"]\r\n"
	games, err := pbn.Read(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	if games[0].Get("Board") != "9" || games[0].Get("Dealer") != "N" {
		t.Errorf("%+v", games[0].Tags)
	}
}
