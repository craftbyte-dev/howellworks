package cli_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/cli"
)

// Three tables of a Mitchell, one board a round, board by board.
const threeTables = `1 1 1 4S N - = 420
1 3 2 4S N - +1 450
1 2 3 4S N - -1 -50
2 2 2 3NT S - = 600
2 1 3 3NT S - = 600
2 3 1 2NT S - +1 150
3 3 3 1NT W - -1 100
3 2 1 2H W - = -110
3 1 2 1NT W - = -90
`

func TestSessionRanksBothFields(t *testing.T) {
	r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--event", "Tuesday", "-")
	if r.code != cli.OK || r.err != "" {
		t.Fatalf("%+v", r)
	}
	want := `Tuesday
Mitchell, 3 tables

North south
Rank  Pair  Names  MPs  Top    Pct
   1   3NS           4    6  66.67
   2   1NS         3.5    6  58.33
   3   2NS         1.5    6  25.00

East west
Rank  Pair  Names  MPs  Top    Pct
   1   1EW           5    6  83.33
   2   3EW         2.5    6  41.67
   3   2EW         1.5    6  25.00
`
	if r.out != want {
		t.Errorf("got\n%s\nwant\n%s", r.out, want)
	}
}

func TestSessionWithNamesTravellersAndOverall(t *testing.T) {
	dir := t.TempDir()
	names := filepath.Join(dir, "names.txt")
	os.WriteFile(names, []byte("# pairs\n1NS Ayres and Brook\n1EW Cole and Dunn\n"), 0o644)
	r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--names", names, "--overall", "--travellers", "-")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if !strings.HasPrefix(r.out, "Overall\nRank  Pair  Names            MPs  Top    Pct\n   1   1EW  Cole and Dunn      5    6  83.33\n   2   3NS                     4    6  66.67\n   3   1NS  Ayres and Brook  3.5    6  58.33\n") {
		t.Errorf("%s", r.out)
	}
	if strings.Count(r.out, "\nBoard ") != 3 {
		t.Errorf("%s", r.out)
	}
}

func TestSessionAtIMPsAndAsData(t *testing.T) {
	r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--imps", "butler", "-")
	if r.code != cli.OK || !strings.HasPrefix(r.out, "Butler IMPs\nNorth south\n") || !strings.Contains(r.out, "   1   1NS           +6       3\n") {
		t.Errorf("%+v", r)
	}
	r = run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--imps", "cross", "-")
	if !strings.HasPrefix(r.out, "Cross IMPs\n") {
		t.Errorf("%+v", r)
	}
	r = run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--format", "csv", "-")
	if !strings.HasPrefix(r.out, "field,rank,pair,boards,matchpoints,top,percent\nNS,1,3NS,3,4,6,66.67\n") {
		t.Errorf("%+v", r)
	}
	r = run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--format", "json", "--event", "E", "-")
	var doc map[string]any
	if err := json.Unmarshal([]byte(r.out), &doc); err != nil || doc["event"] != "E" {
		t.Errorf("%v %v", err, doc)
	}
}

func TestSessionWarnsAboutTravellers(t *testing.T) {
	text := strings.Replace(threeTables, "3 1 2 1NT W - = -90\n", "", 1)
	r := run(text, "session", "--mitchell", "3", "--boards", "1", "-")
	if r.code != cli.Findings || r.err != "warning: board 3: no result for 1NS against 2EW (round 3, table 1)\n" {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(r.out, "North south") {
		t.Error("the session was not scored")
	}
}

func TestHowellSession(t *testing.T) {
	r := run("1 4 1 4S N - = 420\n1 3 2 4S N - = 420\n", "session", "--howell", "4", "--rounds", "1", "--boards", "1", "-")
	if !strings.HasPrefix(r.out, "All pairs\n") {
		t.Errorf("%+v", r)
	}
}

func TestSessionUsage(t *testing.T) {
	cases := map[string][]string{
		"one travellers file": {"session", "--mitchell", "3"},
		"--format":            {"session", "--mitchell", "3", "--format", "xml", "-"},
		"--imps":              {"session", "--mitchell", "3", "--imps", "swiss", "-"},
		"text only":           {"session", "--mitchell", "3", "--imps", "cross", "--format", "csv", "-"},
		"give one of":         {"session", "-"},
		"a Howell has one":    {"session", "--howell", "8", "--overall", "-"},
	}
	for want, argv := range cases {
		if r := run("", argv...); r.code != cli.Usage || !strings.Contains(r.err, want) {
			t.Errorf("%v: %+v", argv, r)
		}
	}
	if r := run("1 1 1 4S N - = 999\n", "session", "--mitchell", "3", "-"); r.code != cli.Failed || !strings.Contains(r.err, "-: line 1:") {
		t.Errorf("%+v", r)
	}
	if r := run("", "session", "--mitchell", "3", "--names", "/no/such", "-"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("bad pair name\n", "session", "--mitchell", "3", "--names", "-", "x"); r.code != cli.Failed || !strings.Contains(r.err, "line 1") {
		t.Errorf("%+v", r)
	}
	if r := run("", "session", "--mitchell", "3", "/no/such"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

func TestSessionAsAWebPage(t *testing.T) {
	dir := t.TempDir()
	pbnPath := filepath.Join(dir, "boards.pbn")
	boards := run("", "deal", "--seed", "1", "--boards", "1-3").out
	os.WriteFile(pbnPath, []byte(boards), 0o644)
	r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--format", "html", "--pbn", pbnPath, "--event", "Tuesday", "-")
	if r.code != cli.OK || !strings.Contains(r.out, "<h1>Tuesday</h1>") || strings.Count(r.out, `class="hand"`) != 3 {
		t.Errorf("%+v", r)
	}
	if r := run(threeTables, "session", "--mitchell", "3", "--pbn", pbnPath, "-"); r.code != cli.Usage || !strings.Contains(r.err, "html sheet") {
		t.Errorf("%+v", r)
	}
	if r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--format", "html", "--pbn", "/no/such", "-"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

func TestSessionPersonalCard(t *testing.T) {
	r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--card", "2ew", "-")
	if r.code != cli.OK || !strings.Contains(r.out, "\nPair 2EW\nBoard  Sat  Against") || strings.Count(r.out, "  EW  ") != 3 {
		t.Errorf("%+v", r)
	}
	if r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--card", "nobody", "-"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--card", "9NS", "-"); r.code != cli.Failed || !strings.Contains(r.err, "played no boards") {
		t.Errorf("%+v", r)
	}
}

func TestSessionFrequencies(t *testing.T) {
	r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--frequencies", "-")
	if r.code != cli.OK || strings.Count(r.out, "most often") != 3 || !strings.Contains(r.out, "Board 2, most often 3NT S (2 of 3)") {
		t.Errorf("%+v", r)
	}
}

func TestSessionWithCorrections(t *testing.T) {
	fixes := filepath.Join(t.TempDir(), "rulings.txt")
	os.WriteFile(fixes, []byte("# director's rulings\n1 3 2 4S N - =\n"), 0o644)
	r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--corrections", fixes, "--travellers", "-")
	if r.code != cli.OK || r.err != "corrected: board 1, 3NS against 2EW: 4S by N +1 now 4S by N =\n" {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(r.out, "3NS  2EW  4S        N         =            420") {
		t.Errorf("%s", r.out)
	}
	os.WriteFile(fixes, []byte("1 2 2 pass\n"), 0o644)
	if r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--corrections", fixes, "-"); r.code != cli.Failed || !strings.Contains(r.err, "no result for board 1, 2NS against 2EW") {
		t.Errorf("%+v", r)
	}
	os.WriteFile(fixes, []byte("1 2 x pass\n"), 0o644)
	if r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--corrections", fixes, "-"); r.code != cli.Failed || !strings.Contains(r.err, "line 1") {
		t.Errorf("%+v", r)
	}
	if r := run(threeTables, "session", "--mitchell", "3", "--boards", "1", "--corrections", "/no/such", "-"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
