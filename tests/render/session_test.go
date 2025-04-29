package render_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/render"
	"github.com/craftbyte-dev/howellworks/score"
	"github.com/craftbyte-dev/howellworks/travel"
)

func TestTableAlignsColumns(t *testing.T) {
	tab := render.Table{Head: []string{"Pair", "Pct"}, Right: []bool{false, true}}
	tab.Add("1NS", "62.50")
	tab.Add("12EW", "8.00")
	tab.Add("3")
	want := "Pair    Pct\n1NS   62.50\n12EW   8.00\n3\n"
	if got := tab.Text(); got != want {
		t.Errorf("got\n%q\nwant\n%q", got, want)
	}
}

func TestNumbers(t *testing.T) {
	if render.Number(4.5) != "4.5" || render.Number(12) != "12" || render.Fixed(8) != "8.00" {
		t.Error("Number or Fixed")
	}
	if render.Signed(3) != "+3" || render.Signed(-0.5) != "-0.5" || render.Signed(0) != "0" {
		t.Error("Signed")
	}
	if render.FieldName(movement.NSLine) != "North south" || render.FieldName(movement.Single) != "All pairs" || render.FieldName(movement.EWLine) != "East west" {
		t.Error("field names")
	}
}

const board = `1 1 1 4S N HK = 420
1 2 2 4S N - +1 450
1 3 3 4S N S2 -1 -50
1 4 4 pass
1 5 5 A60/40
`

func scored(t *testing.T) score.Session {
	t.Helper()
	rs, err := travel.Read(strings.NewReader(board), true)
	if err != nil {
		t.Fatal(err)
	}
	return score.Score(rs)
}

func TestTravellerReadsBestFirst(t *testing.T) {
	got := render.Traveller(scored(t).Boards[0])
	want := `Board 1
 NS   EW  Contract  By  Lead  Result  NS score  EW score  NS MPs  EW MPs
2NS  2EW  4S        N         +1           450                 3       0
1NS  1EW  4S        N   HK    =            420                 2       1
4NS  4EW  Pass                                                 1       2
3NS  3EW  4S        N   S2    -1                      50       0       3
5NS  5EW  A60/40                                             1.8     1.2
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestRankingTables(t *testing.T) {
	s := scored(t)
	names := map[movement.Pair]string{{Line: movement.NSLine, Number: 2}: "Ayres and Brook"}
	got := render.Ranking(s.Fields[movement.NSLine], names)
	if !strings.HasPrefix(got, "Rank  Pair  Names            MPs  Top     Pct\n   1   2NS  Ayres and Brook    3    3  100.00\n") {
		t.Errorf("got\n%s", got)
	}
	imp := score.ScoreSessionIMPs(mustRead(t), score.Butler)
	got = render.IMPRanking(imp.Fields[movement.EWLine], nil)
	if !strings.Contains(got, "Rank  Pair  Names  IMPs  Boards\n") || !strings.Contains(got, "3EW") {
		t.Errorf("got\n%s", got)
	}
}

func mustRead(t *testing.T) []travel.Result {
	rs, err := travel.Read(strings.NewReader(board), true)
	if err != nil {
		t.Fatal(err)
	}
	return rs
}
