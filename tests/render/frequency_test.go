package render_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/render"
	"github.com/craftbyte-dev/howellworks/score"
	"github.com/craftbyte-dev/howellworks/travel"
)

func TestFrequencyTable(t *testing.T) {
	rs, err := travel.Read(strings.NewReader("1 1 1 4S N - = 420\n1 2 2 4S S - = 420\n1 3 3 5HX E - -2 300\n1 4 4 pass\n1 5 5 3NT W - = -400\n"), true)
	if err != nil {
		t.Fatal(err)
	}
	got := render.FrequencyTable(score.Score(rs).Boards[0])
	// Every contract was reached once, so the tie goes to the one that sorts first.
	want := `Board 1, most often 3NT W (1 of 5)
 NS   EW  Times  NS MPs  EW MPs  Contracts
420           2     3.5     0.5  4S N, 4S S
300           1       2       2  5HX E
  0    0      1       1       3  Pass
     400      1       0       4  3NT W
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}
