package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/cli"
	"github.com/craftbyte-dev/howellworks/version"
)

type result struct {
	code     int
	out, err string
}

func run(stdin string, argv ...string) result {
	var out, errOut strings.Builder
	code := cli.Run(argv, strings.NewReader(stdin), &out, &errOut)
	return result{code, out.String(), errOut.String()}
}

func TestVersionAndHelp(t *testing.T) {
	if r := run("", "--version"); r.code != cli.OK || r.out != version.Generator+"\n" || cli.Version != version.Number {
		t.Errorf("%+v", r)
	}
	r := run("", "help")
	if r.code != cli.OK || !strings.Contains(r.out, "  imps ") || !strings.Contains(r.out, "  score ") {
		t.Errorf("%+v", r)
	}
	r = run("", "help", "score")
	if r.code != cli.OK || !strings.Contains(r.out, "usage: howellworks score CONTRACT DECLARER RESULT") {
		t.Errorf("%+v", r)
	}
	if r := run("", "help", "nothing"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run(""); r.code != cli.Usage || !strings.Contains(r.err, "commands:") {
		t.Errorf("%+v", r)
	}
	if r := run("", "dance"); r.code != cli.Usage || !strings.Contains(r.err, `no command "dance"`) {
		t.Errorf("%+v", r)
	}
}

func TestScoreCommand(t *testing.T) {
	r := run("", "score", "4SX", "E", "-2", "--board", "2")
	want := "4SX by E -2, not vulnerable: -300 to EW\nNS 300  EW -300\n"
	if r.code != cli.OK || r.out != want {
		t.Errorf("%+v", r)
	}
	r = run("", "score", "3NT", "S", "+1", "--vul=All")
	if r.out != "3NT by S +1, vulnerable: 630 to NS\nNS 630  EW -630\n" {
		t.Errorf("%+v", r)
	}
	r = run("", "score", "1C", "N", "7")
	if r.out != "1C by N =, not vulnerable: 70 to NS\nNS 70  EW -70\n" {
		t.Errorf("%+v", r)
	}
}

func TestScoreUsageErrors(t *testing.T) {
	cases := [][]string{
		{"score", "4S", "N"},
		{"score", "4Q", "N", "="},
		{"score", "4S", "N", "+5"},
		{"score", "4S", "N", "=", "--board", "x"},
		{"score", "4S", "N", "=", "--board", "-3"},
		{"score", "4S", "N", "=", "--board", "3", "--vul", "NS"},
		{"score", "4S", "N", "=", "--vul", "some"},
		{"score", "4S", "N", "=", "--colour", "red"},
		{"score", "4S", "N", "=", "--board"},
	}
	for _, c := range cases {
		if r := run("", c...); r.code != cli.Usage || !strings.Contains(r.err, "usage:") {
			t.Errorf("%v: %+v", c, r)
		}
	}
}

func TestImpsCommand(t *testing.T) {
	if r := run("", "imps", "450"); r.out != "10\n" {
		t.Errorf("%+v", r)
	}
	if r := run("", "imps", "170", "620"); r.out != "-10\n" {
		t.Errorf("%+v", r)
	}
	r := run("", "imps", "--table")
	if !strings.HasPrefix(r.out, "Difference  IMPs\n      0-10     0\n") || !strings.HasSuffix(r.out, "     4000+    24\n") {
		t.Errorf("%q", r.out)
	}
	for _, c := range [][]string{{"imps"}, {"imps", "1", "2", "3"}, {"imps", "lots"}, {"imps", "--table", "40"}, {"imps", "--table=yes"}} {
		if r := run("", c...); r.code != cli.Usage {
			t.Errorf("%v: %+v", c, r)
		}
	}
	if r := run("", "imps", "--", "-450"); r.out != "-10\n" {
		t.Errorf("after --: %+v", r)
	}
}
