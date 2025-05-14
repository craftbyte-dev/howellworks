package travel_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/travel"
)

// A three table Mitchell, one board a round, all nine results in, board by board.
const complete = `1 1 1 4S N - =
1 3 2 4S N - =
1 2 3 4S N - =
2 2 2 4S N - =
2 1 3 4S N - =
2 3 1 4S N - =
3 3 3 4S N - =
3 2 1 4S N - =
3 1 2 4S N - =
`

func lint(t *testing.T, text string) []string {
	t.Helper()
	rs, err := travel.Read(strings.NewReader(text), true)
	if err != nil {
		t.Fatal(err)
	}
	m, _ := movement.Mitchell(3, 3, 1)
	var out []string
	for _, p := range travel.Lint(rs, m) {
		out = append(out, p.String())
	}
	return out
}

func TestACompleteSessionIsClean(t *testing.T) {
	if got := lint(t, complete); len(got) != 0 {
		t.Errorf("%q", got)
	}
}

func TestLintFindsEveryKindOfMistake(t *testing.T) {
	text := strings.Replace(complete, "3 1 2 4S N - =\n", "", 1)            // missing
	text = strings.Replace(text, "2 1 3 4S N - =\n", "2 2 2 4S N - =\n", 1) // twice
	text += "1 1 1 4S N - +1 450\n"                                         // twice
	text += "9 1 1 pass\n"                                                  // no board 9
	text += "1 3 3 4S N - =\n"                                              // never met
	got := strings.Join(lint(t, text), "\n")
	want := `line 9: board 1: 1NS against 1EW entered again, first on line 1
line 11: board 1: 3NS does not play 3EW on this board
line 5: board 2: 2NS against 2EW entered again, first on line 4
board 2: no result for 1NS against 3EW (round 2, table 1)
board 3: no result for 1NS against 2EW (round 3, table 1)
line 10: board 9: the movement has 3 boards`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestPairsEnteredTheWrongWayRound(t *testing.T) {
	m, _ := movement.Howell(4, 3, 1)
	s := m.Round(1)[0]
	line := "1 " + s.EW.String() + " " + s.NS.String() + " pass\n"
	rs, err := travel.Read(strings.NewReader(line), false)
	if err != nil {
		t.Fatal(err)
	}
	problems := travel.Lint(rs, m)
	if len(problems) == 0 || !strings.Contains(problems[0].String(), "the wrong way round") {
		t.Errorf("%v", problems)
	}
	for _, p := range problems {
		if strings.Contains(p.String(), "no result for "+s.NS.String()+" against "+s.EW.String()) {
			t.Errorf("a swapped result also counted as missing: %s", p)
		}
	}
}

func TestSitOutsAreNotMissing(t *testing.T) {
	m, _ := movement.Mitchell(3, 3, 1)
	m, _ = m.WithPhantom(movement.Pair{Line: movement.EWLine, Number: 3})
	var kept []string
	for _, l := range strings.Split(strings.TrimSpace(complete), "\n") {
		if strings.Fields(l)[2] != "3" {
			kept = append(kept, l)
		}
	}
	rs, err := travel.Read(strings.NewReader(strings.Join(kept, "\n")), true)
	if err != nil || len(rs) != 6 {
		t.Fatalf("%d results: %v", len(rs), err)
	}
	var problems []string
	for _, p := range travel.Lint(rs, m) {
		problems = append(problems, p.String())
	}
	if len(problems) != 0 {
		t.Errorf("%q", problems)
	}
}
