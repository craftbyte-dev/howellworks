package score_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/score"
	"github.com/craftbyte-dev/howellworks/travel"
)

func TestArrowSwitchedTravellersRankAsOneField(t *testing.T) {
	// Board 3 is played in an arrow switch round: the east west pairs sit north south.
	text := strings.Replace(threeTables, "3 1 2 1NT W - -1 100\n3 2 1 2H W - = -110\n3 3 3 1NT W - = -90\n",
		"3 2EW 1NS 1NT W - -1 100\n3 1EW 2NS 2H W - = -110\n3 3EW 3NS 1NT W - = -90\n", 1)
	rs, err := travel.Read(strings.NewReader(text), true)
	if err != nil {
		t.Fatal(err)
	}
	if rs[6].NS.String() != "2EW" || rs[6].EW.String() != "1NS" {
		t.Fatalf("%+v", rs[6])
	}
	s := score.Score(rs)
	all := s.Overall()
	if len(all) != 6 {
		t.Fatalf("%d pairs", len(all))
	}
	var got []string
	for _, st := range all {
		got = append(got, st.Rank+" "+st.Pair.String()+" "+trim(st.Percent))
	}
	// Board 3 switched: 2EW scores the top sitting north south, and 2NS east west.
	want := "1 2NS 91.67|2 2EW 75|3 1EW 50|4 1NS 41.67|5 3EW 25|6 3NS 16.67"
	if g := strings.Join(got, "|"); g != want {
		t.Errorf("got  %s\nwant %s", g, want)
	}
}

func TestFieldSuffixOnlyInAMitchell(t *testing.T) {
	if _, err := travel.Read(strings.NewReader("1 2EW 1 pass"), false); err == nil {
		t.Error("a Howell traveller took a field suffix")
	}
	if _, err := travel.Read(strings.NewReader("1 2XY 1 pass"), true); err == nil {
		t.Error("a bad suffix was accepted")
	}
}
