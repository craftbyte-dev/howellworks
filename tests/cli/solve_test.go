package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/cli"
	"github.com/craftbyte-dev/howellworks/pbn"
	"github.com/craftbyte-dev/howellworks/version"
)

// One board where each hand holds a whole suit, which the solver settles at once, and one
// carrying its table already, which it need not solve.
const solvable = `[Board "1"]
[Deal "N:AKQJT98765432... .AKQJT98765432.. ..AKQJT98765432. ...AKQJT98765432"]

[Board "2"]
[Deal "N:AK65.Q874.K3.A52 QJ.AK3.QJ987.KJ6 T972.J962.A5.Q83 843.T5.T642.T974"]
[OptimumResultTable "Declarer;Denomination\2R;Result\2R"]
N NT 8
N S 10
N H 9
N D 5
N C 7
S NT 8
S S 10
S H 9
S D 5
S C 7
E NT 4
E S 3
E H 4
E D 8
E C 6
W NT 4
W S 3
W H 4
W D 8
W C 6
`

func TestSolveEveryBoard(t *testing.T) {
	r := run(solvable, "solve", "-")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.out, "Par NS 1510 7S by NS\n") {
		t.Errorf("board 1 par:\n%s", r.out)
	}
	if !strings.Contains(r.out, "Par NS 500 5DX by EW\n") {
		t.Errorf("board 2 par from its table:\n%s", r.out)
	}
	if strings.Count(r.out, "Tricks double dummy") != 2 {
		t.Errorf("%s", r.out)
	}
}

func TestSolveWritesTheTablesBack(t *testing.T) {
	out := filepath.Join(t.TempDir(), "records.pbn")
	r := run(solvable, "solve", "--board", "1", "--write", out, "-")
	if r.code != cli.OK || strings.Count(r.out, "Board ") != 1 {
		t.Fatalf("%+v", r)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	games, err := pbn.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	tab, ok, err := games[0].Table()
	if !ok || err != nil || tab.Tricks(0, 3) != 13 {
		t.Errorf("%v %v %v", ok, err, tab)
	}
	if games[0].Get("OptimumScore") != "NS 1510" || games[1].Get("ParContract") != "" {
		t.Errorf("%q %q", games[0].Get("OptimumScore"), games[1].Get("ParContract"))
	}
}

func TestSolveKeepsTheDealersName(t *testing.T) {
	out := filepath.Join(t.TempDir(), "records.pbn")
	dealt := run("", "deal", "--seed", "5", "--boards", "1").out
	// Each hand one suit is solved at once; keep the Generator the deal command wrote.
	dealt = strings.Replace(dealt, dealt[strings.Index(dealt, "[Deal "):strings.Index(dealt, "[Scoring ")],
		"[Deal \"N:AKQJT98765432... .AKQJT98765432.. ..AKQJT98765432. ...AKQJT98765432\"]\n", 1)
	if r := run(dealt, "solve", "--write", out, "-"); r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	data, _ := os.ReadFile(out)
	if !strings.Contains(string(data), "[Generator \""+version.Generator+" seed 5\"]") {
		t.Errorf("%s", data)
	}
	plain := filepath.Join(t.TempDir(), "plain.pbn")
	run(solvable, "solve", "--board", "1", "--write", plain, "-")
	data, _ = os.ReadFile(plain)
	if !strings.Contains(string(data), "[Generator \""+version.Generator+"\"]") {
		t.Errorf("%s", data)
	}
}

func TestSolveErrors(t *testing.T) {
	if r := run(solvable, "solve", "--board", "9", "-"); r.code != cli.Failed || !strings.Contains(r.err, "no board 9") {
		t.Errorf("%+v", r)
	}
	hard := "[Board \"3\"]\n[Deal \"N:AK65.Q874.K3.A52 QJ.AK3.QJ987.KJ6 T972.J962.A5.Q83 843.T5.T642.T974\"]\n"
	if r := run(hard, "solve", "--max-nodes", "1000", "-"); r.code != cli.Failed || !strings.Contains(r.err, "board 3:") || !strings.Contains(r.err, "node limit") {
		t.Errorf("%+v", r)
	}
	bad := "[Board \"4\"]\n[OptimumResultTable \"x\"]\nN NT 99\n"
	if r := run(bad, "solve", "-"); r.code != cli.Failed || !strings.Contains(r.err, "-:3:1: table") {
		t.Errorf("%+v", r)
	}
	for _, argv := range [][]string{{"solve"}, {"solve", "--board", "x", "-"}, {"solve", "--max-nodes", "0", "-"}} {
		if r := run("", argv...); r.code != cli.Usage {
			t.Errorf("%v: %+v", argv, r)
		}
	}
}

func TestEnding(t *testing.T) {
	r := run("", "ending", "--strain", "NT", "--leader", "S", "N:AQ.2.. 76.5.. 54.4.. K3.3..")
	if r.code != cli.OK || !strings.HasPrefix(r.out, "In NT with South on lead: North South 2, East West 1 (") {
		t.Errorf("%+v", r)
	}
	cases := [][]string{
		{"ending", "--leader", "S"},
		{"ending", "--strain", "Q", "--leader", "S", "N:A... K... Q... J..."},
		{"ending", "--leader", "middle", "N:A... K... Q... J..."},
		{"ending", "--leader", "S", "--max-nodes", "x", "N:A... K... Q... J..."},
		{"ending", "--leader", "S", "N:A..."},
	}
	for _, c := range cases {
		if r := run("", c...); r.code != cli.Usage {
			t.Errorf("%v: %+v", c, r)
		}
	}
	if r := run("", "ending", "--leader", "S", "N:AK... Q... J... T..."); r.code != cli.Failed || !strings.Contains(r.err, "same number") {
		t.Errorf("%+v", r)
	}
}

func TestSearchOptions(t *testing.T) {
	r := run(solvable, "solve", "--board", "1", "--workers", "1", "--max-table", "1000", "-")
	if r.code != cli.OK || !strings.Contains(r.out, "Par NS 1510 7S by NS\n") {
		t.Errorf("%+v", r)
	}
	r = run("", "ending", "--leader", "S", "--max-table", "10", "N:AQ.2.. 76.5.. 54.4.. K3.3..")
	if r.code != cli.OK || !strings.Contains(r.out, "North South 2") {
		t.Errorf("%+v", r)
	}
	for _, c := range [][]string{
		{"solve", "--workers", "-1", "-"},
		{"solve", "--max-table", "lots", "-"},
		{"solve", "--max-nodes", "0", "-"},
		{"ending", "--leader", "S", "--max-table", "x", "N:A... K... Q... J..."},
	} {
		if r := run(solvable, c...); r.code != cli.Usage || !strings.Contains(r.err, "must be a whole number") {
			t.Errorf("%v: %+v", c, r)
		}
	}
}
