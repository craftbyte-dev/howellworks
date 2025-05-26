package teams_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/teams"
)

const match = `# board, open room | closed room
1 4S N = | 4S N -1
2 3NT S = | 2NT S +1
3 4HX E -3 | 4H N =
4 pass | 1NT W =
`

func TestMatchBoardByBoard(t *testing.T) {
	boards, err := teams.ReadMatch(strings.NewReader(match))
	if err != nil {
		t.Fatal(err)
	}
	if len(boards) != 4 {
		t.Fatalf("%d boards", len(boards))
	}
	// Board 1: 420 in the open room, 50 to the home team's east west in the closed: 470, 10 IMPs.
	// Board 2: north south vulnerable, 600 against 150: 450, 10 IMPs.
	// Board 3: east west vulnerable, 800 against 420: 380, 9 IMPs.
	// Board 4: all vulnerable, 0 against -90: 90, 3 IMPs.
	want := [][2]int{{470, 10}, {450, 10}, {380, 9}, {90, 3}}
	for i, b := range boards {
		if b.Net != want[i][0] || b.IMPs != want[i][1] {
			t.Errorf("board %d: net %d, %d IMPs; want %v", b.Number, b.Net, b.IMPs, want[i])
		}
	}
	m := teams.Score("Harrogate", "Ripon", boards)
	if m.For != 32 || m.Against != 0 || m.Margin() != 32 {
		t.Errorf("%+v", m)
	}
	home, away, err := m.VictoryPoints()
	if err != nil || home != 20 || away != 0 {
		t.Errorf("%v %v %v", home, away, err)
	}
}

func TestALosingMatch(t *testing.T) {
	boards, err := teams.ReadMatch(strings.NewReader("1 4S N -1 | 4S N =\n2 3NT S = | 3NT S +1\n"))
	if err != nil {
		t.Fatal(err)
	}
	m := teams.Score("A", "B", boards)
	if m.For != 0 || m.Against != 11 || m.Margin() != -11 {
		t.Fatalf("%+v", m)
	}
	home, away, _ := m.VictoryPoints()
	if home >= 10 || away <= 10 || home+away != 20 {
		t.Errorf("%v %v", home, away)
	}
}

func TestMatchErrors(t *testing.T) {
	cases := map[string]string{
		"x 4S N = | 4S N =":            "line 1: board \"x\"",
		"1 4S N =":                     "separated by |",
		"1 4S N | 4S N =":              "open room: want a contract",
		"1 4S N = | 4Q N =":            "closed room: contract",
		"1 4S N = | 4S N +4":           "closed room: result",
		"1 4S N = | 4S":                "closed room: want",
		"1 pass | pass\n1 pass | pass": "line 2: board 1 already given on line 1",
	}
	for text, want := range cases {
		_, err := teams.ReadMatch(strings.NewReader(text))
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", text, err, want)
		}
	}
}
