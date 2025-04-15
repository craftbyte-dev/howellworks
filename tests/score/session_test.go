package score_test

import (
	"strconv"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/score"
	"github.com/craftbyte-dev/howellworks/travel"
)

// Three tables of a Mitchell, one board a round.
const threeTables = `1 1 1 4S N - = 420
1 2 3 4S N - +1 450
1 3 2 4S N - -1 -50
2 1 3 3NT S - = 600
2 2 2 3NT S - = 600
2 3 1 2NT S - +1 150
3 1 2 1NT W - -1 100
3 2 1 2H W - = -110
3 3 3 1NT W - = -90
`

func TestSessionTotalsInTwoFields(t *testing.T) {
	s := score.Score(results(t, threeTables))
	if len(s.Boards) != 3 || len(s.Fields) != 2 {
		t.Fatalf("%d boards, %d fields", len(s.Boards), len(s.Fields))
	}
	var got []string
	for _, line := range []movement.Line{movement.NSLine, movement.EWLine} {
		for _, st := range s.Fields[line] {
			got = append(got, st.Rank+" "+st.Pair.String()+" "+trim(st.MP)+" "+trim(st.Percent))
		}
	}
	want := []string{
		"1 1NS 4.5 75", "2 2NS 3.5 58.33", "3 3NS 1 16.67",
		"1 1EW 5 83.33", "2 2EW 2.5 41.67", "3 3EW 1.5 25",
	}
	if strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	st, ok := s.Standing(movement.Pair{Line: movement.EWLine, Number: 2})
	if !ok || st.Boards != 3 || st.Top != 6 {
		t.Errorf("%+v", st)
	}
	if _, ok := s.Standing(movement.Pair{Line: movement.EWLine, Number: 9}); ok {
		t.Error("a pair not in the session has a standing")
	}
}

func trim(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

func TestTiesShareAPlace(t *testing.T) {
	rs, err := travel.Read(strings.NewReader("1 1 2 4S N - = 420\n1 3 4 4S N - = 420\n"), false)
	if err != nil {
		t.Fatal(err)
	}
	s := score.Score(rs)
	field := s.Fields[movement.Single]
	if len(field) != 4 {
		t.Fatalf("%d pairs", len(field))
	}
	for _, st := range field {
		if st.Rank != "1=" || st.Percent != 50 {
			t.Errorf("%+v", st)
		}
	}
	if field[0].Pair.Number != 1 || field[3].Pair.Number != 4 {
		t.Error("tied pairs are not in number order")
	}
}
