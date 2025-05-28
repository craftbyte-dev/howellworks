package teams_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/teams"
)

const event = `team Harrogate
team Ripon
team York
team Leeds
team Selby
team Wetherby
# round 1
1 Harrogate Ripon 15 5
1 York Leeds 10.31 9.69
1 Selby Wetherby 4 16
`

func read(t *testing.T, text string) teams.Event {
	t.Helper()
	ev, err := teams.ReadEvent(strings.NewReader(text))
	if err != nil {
		t.Fatal(err)
	}
	return ev
}

func TestStandingsAfterARound(t *testing.T) {
	st := read(t, event).Standings()
	var got []string
	for _, s := range st {
		got = append(got, s.Rank+" "+s.Team)
	}
	want := "1 Wetherby|2 Harrogate|3 York|4 Leeds|5 Ripon|6 Selby"
	if strings.Join(got, "|") != want {
		t.Errorf("%s", strings.Join(got, "|"))
	}
	if st[0].VP != 16 || st[0].Matches != 1 {
		t.Errorf("%+v", st[0])
	}
}

func TestDrawPairsTopDownWithoutRematches(t *testing.T) {
	pairs, bye, err := read(t, event).Draw()
	if err != nil || bye != "" {
		t.Fatal(err, bye)
	}
	var got []string
	for _, p := range pairs {
		got = append(got, p.Home+"-"+p.Away)
	}
	if strings.Join(got, " ") != "Wetherby-Harrogate York-Ripon Leeds-Selby" {
		t.Errorf("%s", strings.Join(got, " "))
	}
}

func TestDrawGoesBackToAvoidARematch(t *testing.T) {
	// The order is A 20, B 15, D 9, C 6. Pairing A with B would leave D and C, who have met,
	// so the draw has to go back and pair A with D.
	text := "team A\nteam B\nteam C\nteam D\n1 A C 20 0\n1 B D 15 5\n2 C D 6 4\n"
	pairs, _, err := read(t, text).Draw()
	if err != nil {
		t.Fatal(err)
	}
	if len(pairs) != 2 || pairs[0] != (teams.Pairing{Home: "A", Away: "D"}) || pairs[1] != (teams.Pairing{Home: "B", Away: "C"}) {
		t.Errorf("%+v", pairs)
	}
	text += "3 A D 10 10\n3 B C 10 10\n"
	if _, _, err := read(t, text).Draw(); err == nil || !strings.Contains(err.Error(), "4 teams cannot all be paired without a rematch") {
		t.Errorf("C has met everyone: %v", err)
	}
}

func TestByeGoesToTheLowestTeamWithoutOne(t *testing.T) {
	text := "team A\nteam B\nteam C\n1 A B 15 5\n1 C bye\n"
	ev := read(t, text)
	st := ev.Standings()
	if st[0].Team != "A" || st[1].Team != "C" || st[1].VP != teams.ByeVP || st[1].Byes != 1 {
		t.Errorf("%+v", st)
	}
	pairs, bye, err := ev.Draw()
	if err != nil || bye != "B" || len(pairs) != 1 || pairs[0] != (teams.Pairing{Home: "A", Away: "C"}) {
		t.Errorf("%v %q %v", pairs, bye, err)
	}
	all := read(t, "team A\nteam B\nteam C\n1 A bye\n2 B bye\n3 C bye\n")
	if _, bye, _ := all.Draw(); bye != "C" {
		t.Errorf("when everyone has had a bye the last team gets another: %q", bye)
	}
}

func TestTiesShareARank(t *testing.T) {
	st := read(t, "team A\nteam B\n1 A B 10 10\n").Standings()
	if st[0].Rank != "1=" || st[1].Rank != "1=" || st[0].Team != "A" {
		t.Errorf("%+v", st)
	}
}

func TestEventErrors(t *testing.T) {
	cases := map[string]string{
		"team":                      "line 1: want team and one name",
		"team A\nteam A":            "line 2: team A listed twice",
		"team A\nfirst A B 1 2":     "neither a team nor a round",
		"team A\nteam B\n1 A B x 2": "\"x\" is not a score",
		"team A\nteam B\n1 A B 2 y": "\"y\" is not a score",
		"team A\nteam B\n1 A B 2":   "want a round",
		"team A\n1 A C 10 10":       "no team C",
		"team A\n1 A A 10 10":       "cannot play itself",
	}
	for text, want := range cases {
		if _, err := teams.ReadEvent(strings.NewReader(text)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}
