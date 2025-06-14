package travel_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/travel"
)

const travellers = `# board 1, none vulnerable
1 1 3 4S N HK = 420
1 2 1 4S N - +1 450
1 3 2 3S S DA +1
1 4 4 pass
# board 2, north south vulnerable
2 1 3 3NTX E S5 -3 500
2 2 1 A60/40
`

func TestReadTravellers(t *testing.T) {
	rs, err := travel.Read(strings.NewReader(travellers), true)
	if err != nil {
		t.Fatal(err)
	}
	if len(rs) != 6 {
		t.Fatalf("%d results", len(rs))
	}
	first := rs[0]
	if first.Board != 1 || first.NS.String() != "1NS" || first.EW.String() != "3EW" || first.Score != 420 || first.Tricks != 10 {
		t.Errorf("%+v", first)
	}
	if first.Lead == nil || first.Lead.String() != "HK" || rs[1].Lead != nil {
		t.Error("leads are wrong")
	}
	if rs[2].Score != 170 || rs[2].Line != 4 {
		t.Errorf("3S+1 without a score: %+v", rs[2])
	}
	if !rs[3].Contract.Passed || rs[3].Score != 0 {
		t.Errorf("passed: %+v", rs[3])
	}
	if rs[4].Score != 500 || rs[4].Contract.String() != "3NTX by E" {
		t.Errorf("3NTX-3 by East, EW not vulnerable: %+v", rs[4])
	}
	if a := rs[5].Adjusted; a == nil || a.NS != 60 || a.EW != 40 {
		t.Errorf("adjusted %+v", rs[5])
	}
	byBoard := travel.ByBoard(rs)
	if len(byBoard[1]) != 4 || len(byBoard[2]) != 2 {
		t.Errorf("grouped %d %d", len(byBoard[1]), len(byBoard[2]))
	}
}

func TestHowellPairsAreOneField(t *testing.T) {
	rs, err := travel.Read(strings.NewReader("5 8 2 2H W C4 = -110"), false)
	if err != nil {
		t.Fatal(err)
	}
	if rs[0].NS.String() != "8" || rs[0].EW.String() != "2" || rs[0].Score != -110 {
		t.Errorf("%+v", rs[0])
	}
	if _, err := travel.Read(strings.NewReader("5 2 2 pass"), false); err == nil {
		t.Error("a pair played itself")
	}
}

func TestTravellerErrors(t *testing.T) {
	cases := map[string]string{
		"1 1 3":                     "got 3 fields",
		"x 1 3 pass":                "board \"x\"",
		"1 0 3 pass":                "pair \"0\"",
		"1 1 y pass":                "pair \"y\"",
		"1 1 3 A60":                 "artificial score",
		"1 1 3 A60/40 4S":           "nothing may follow",
		"1 1 3 A160/40":             "artificial score",
		"1 1 3 pass 50":             "scores 0, not 50",
		"1 1 3 4S N HK":             "want contract, declarer, lead and result",
		"1 1 3 4Q N HK =":           "not a strain",
		"1 1 3 4S N HZ =":           "lead",
		"1 1 3 4S N HK +4":          "cannot take",
		"1 1 3 4S N HK = 450":       "board 1, 4S by N = scores 420 to north south, not 450",
		"1 1 3 4S N HK = lots":      "score \"lots\"",
		"1 1 3 4S N HK = 420 extra": "1 fields after the score",
	}
	for line, want := range cases {
		_, err := travel.Read(strings.NewReader("# header\n"+line), true)
		var te *travel.Error
		if !errors.As(err, &te) || te.Line != 2 || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: %v, want %q", line, err, want)
		}
	}
}

func TestAdjustedText(t *testing.T) {
	if got := (travel.Adjusted{NS: 60, EW: 40}).String(); got != "A60/40" {
		t.Errorf("%s", got)
	}
}
