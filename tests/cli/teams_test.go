package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/cli"
)

const matchFile = `1 4S N = | 4S N -1
2 3NT S = | 2NT S +1
3 4HX E -3 | 4H N =
4 pass | 1NT W =
`

func TestMatchCommand(t *testing.T) {
	r := run(matchFile, "match", "--home", "Harrogate", "--away", "Ripon", "-")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	want := `Board  Open room   NS  Closed room   NS  Net  Harrogate  Ripon
    1  4S N =     420  4S N -1      -50  470         10
    2  3NT S =    600  2NT S +1     150  450         10
    3  4HX E -3   800  4H N =       420  380          9
    4  Pass         0  1NT W =      -90   90          3

IMPs  Harrogate 32, Ripon 0
VPs   Harrogate 20.00, Ripon 0.00
`
	if r.out != want {
		t.Errorf("got\n%s\nwant\n%s", r.out, want)
	}
}

func TestMatchErrors(t *testing.T) {
	if r := run("1 4S N =\n", "match", "-"); r.code != cli.Failed || !strings.Contains(r.err, "-: line 1") {
		t.Errorf("%+v", r)
	}
	if r := run("# nothing\n", "match", "-"); r.code != cli.Failed || !strings.Contains(r.err, "no boards") {
		t.Errorf("%+v", r)
	}
	if r := run("", "match"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("", "match", "/no/such"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

func TestSwissCommand(t *testing.T) {
	text := "team A\nteam B\nteam C\n1 A B 15 5\n1 C bye\n"
	r := run(text, "swiss", "-")
	want := `Rank  Team  Matches    VPs
   1  A           1  15.00
   2  C           1  12.00
   3  B           1   5.00

Round 2
Table  Home  Away
    1  A     C
Bye: B
`
	if r.code != cli.OK || r.out != want {
		t.Errorf("got\n%s\nwant\n%s", r.out, want)
	}
	if r := run("team A\nteam B\n1 A B 10 10\n", "swiss", "-"); r.code != cli.Failed || !strings.Contains(r.err, "without a rematch") {
		t.Errorf("%+v", r)
	}
	if r := run("team A\n", "swiss", "-"); r.code != cli.Failed || !strings.Contains(r.err, "two teams") {
		t.Errorf("%+v", r)
	}
	if r := run("team\n", "swiss", "-"); r.code != cli.Failed || !strings.Contains(r.err, "-: line 1") {
		t.Errorf("%+v", r)
	}
	if r := run("", "swiss"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("", "swiss", "/no/such"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("", "swiss", "--round", "2", "-"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
}

func TestVPCommand(t *testing.T) {
	if r := run("", "vp", "--boards", "16", "20"); r.out != "15.00 to 5.00\n" {
		t.Errorf("%+v", r)
	}
	r := run("", "vp", "--boards", "4")
	lines := strings.Split(strings.TrimSpace(r.out), "\n")
	if lines[0] != "Margin  Winner  Loser" || lines[1] != "     0   10.00  10.00" || lines[len(lines)-1] != "   30+   20.00   0.00" {
		t.Errorf("%q", r.out)
	}
	for _, c := range [][]string{{"vp"}, {"vp", "--boards", "0"}, {"vp", "--boards", "8", "x"}, {"vp", "--boards", "8", "1", "2"}, {"vp", "--width", "3"}} {
		if r := run("", c...); r.code != cli.Usage {
			t.Errorf("%v: %+v", c, r)
		}
	}
}
