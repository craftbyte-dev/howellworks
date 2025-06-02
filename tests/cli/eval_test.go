package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/cli"
)

func TestEvalOneHand(t *testing.T) {
	r := run("", "eval", "AKJ65.Q8742.3.52")
	// Losers: one in spades, two in hearts, one in diamonds and two in clubs. Ten points
	// and two five card suits make twenty.
	want := `Hand  Cards             HCP  Controls  Losers  QT  Shape
Hand  AKJ65.Q8742.3.52   10         3       6   2  5=5=1=2
Passes the rule of twenty
`
	if r.code != cli.OK || r.out != want {
		t.Errorf("got\n%s\nwant\n%s", r.out, want)
	}
	r = run("", "eval", "AQ3.K87.J632.743")
	if !strings.Contains(r.out, "  3=3=4=3  balanced\n") || strings.Contains(r.out, "twenty") {
		t.Errorf("%s", r.out)
	}
	if r := run("", "eval", "AQ3.82.J632.7432"); !strings.Contains(r.out, "  1.5  3=2=4=4  balanced") {
		t.Errorf("%s", r.out)
	}
	if r := run("", "eval", "AQ32.K8.J6.75432"); !strings.Contains(r.out, "semi balanced") {
		t.Errorf("%s", r.out)
	}
}

func TestEvalADeal(t *testing.T) {
	r := run("", "eval", "--deal", "N:AK65.Q874.K3.A52 QJ.AK3.QJ987.KJ6 T972.J962.A5.Q83 843.T5.T642.T974")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, want := range []string{
		"North  AK65.Q874.K3.A52   16",
		"West   843.T5.T642.T974    0",
		"NS 23 points, longest fit 8 spades\n",
		"EW 17 points, longest fit 9 diamonds\n",
	} {
		if !strings.Contains(r.out, want) {
			t.Errorf("missing %q in\n%s", want, r.out)
		}
	}
}

func TestEvalAPBNFile(t *testing.T) {
	boards := run("", "deal", "--seed", "4", "--boards", "1-2").out
	r := run(boards, "eval", "--pbn", "-")
	if r.code != cli.OK || strings.Count(r.out, "Board ") != 2 || strings.Count(r.out, "longest fit") != 4 {
		t.Errorf("%+v", r)
	}
}

func TestEvalUsage(t *testing.T) {
	for _, c := range [][]string{
		{"eval"},
		{"eval", "AK.QJ.T9.8765432", "--deal", "N:- - - -"},
		{"eval", "AKQ.JT9"},
		{"eval", "--deal", "AK"},
	} {
		if r := run("", c...); r.code != cli.Usage {
			t.Errorf("%v: %+v", c, r)
		}
	}
	if r := run("", "eval", "--pbn", "/no/such"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
