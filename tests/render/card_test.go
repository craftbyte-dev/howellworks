package render_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/render"
	"github.com/craftbyte-dev/howellworks/score"
	"github.com/craftbyte-dev/howellworks/travel"
)

func TestPersonalCardFromEitherSide(t *testing.T) {
	rs, err := travel.Read(strings.NewReader("1 1 1 4S N - = 420\n1 2 2 4S N - +1 450\n2 1 2 3NT W - -1 50\n2 2 1 3NT W - = -400\n"), true)
	if err != nil {
		t.Fatal(err)
	}
	s := score.Score(rs)
	got, err := render.PersonalCard(s, movement.Pair{Line: movement.EWLine, Number: 1}, "Cole and Dunn")
	if err != nil {
		t.Fatal(err)
	}
	want := `Pair 1EW, Cole and Dunn
Board  Sat  Against  Contract  By  Result  Score  MPs  Top     Pct
    1  EW       1NS  4S        N   =        -420    1    1  100.00
    2  EW       2NS  3NT       W   =         400    1    1  100.00
                                           Total    2    2  100.00
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	if _, err := render.PersonalCard(s, movement.Pair{Line: movement.NSLine, Number: 7}, ""); err == nil {
		t.Error("a pair with no boards has a card")
	}
}

func TestPersonalCardWithArtificialAndPassedBoards(t *testing.T) {
	rs, _ := travel.Read(strings.NewReader("1 1 1 pass\n1 2 2 A60/40\n"), true)
	got, err := render.PersonalCard(score.Score(rs), movement.Pair{Line: movement.NSLine, Number: 2}, "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got, "Pair 2NS\n") || !strings.Contains(got, "A60/40") {
		t.Errorf("got\n%s", got)
	}
	got, _ = render.PersonalCard(score.Score(rs), movement.Pair{Line: movement.NSLine, Number: 1}, "")
	if !strings.Contains(got, "Pass") || !strings.Contains(got, "  0    0    0  50.00\n") {
		t.Errorf("got\n%s", got)
	}
}
