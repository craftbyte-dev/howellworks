package score_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/score"
)

const busyBoard = `1 1 1 4S N - = 420
1 2 2 4S S - = 420
1 3 3 4S N - = 420
1 4 4 4S N - +1 450
1 5 5 2S N - +2 170
1 6 6 5HX E - -2 300
1 7 7 A60/40
`

func TestFrequenciesBestFirst(t *testing.T) {
	b := score.Score(results(t, busyBoard)).Boards[0]
	fs := score.Frequencies(b)
	var got []string
	for _, f := range fs {
		got = append(got, strings.Join([]string{
			trim(float64(f.Score)), trim(float64(f.Count)), trim(f.NSMP), trim(f.EWMP), strings.Join(f.Titles, "/"),
		}, " "))
	}
	want := []string{
		"450 1 5 0 4S N",
		"420 3 3 2 4S N/4S S",
		"300 1 1 4 5HX E",
		"170 1 0 5 2S N",
	}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Errorf("got  %s\nwant %s", strings.Join(got, "|"), strings.Join(want, "|"))
	}
}

func TestPopularContract(t *testing.T) {
	b := score.Score(results(t, busyBoard)).Boards[0]
	if c, n := score.Popular(b); c != "4S N" || n != 3 {
		t.Errorf("%s %d", c, n)
	}
	tie := score.Score(results(t, "2 1 1 3NT S - = 600\n2 2 2 4H N - = 620\n2 3 3 pass\n")).Boards[0]
	if c, n := score.Popular(tie); c != "3NT S" || n != 1 {
		t.Errorf("a tie: %s %d", c, n)
	}
	if fs := score.Frequencies(tie); fs[2].Titles[0] != "Pass" {
		t.Errorf("%+v", fs)
	}
	none := score.Score(results(t, "3 1 1 A50/50\n")).Boards[0]
	if c, n := score.Popular(none); c != "" || n != 0 || len(score.Frequencies(none)) != 0 {
		t.Errorf("only an artificial score: %q %d", c, n)
	}
}
