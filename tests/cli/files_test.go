package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/cli"
)

func TestFilesGuide(t *testing.T) {
	r := run("", "help", "files")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	for _, section := range []string{"TRAVELLERS", "NAMES", "DEALING SPEC", "MATCH", "SWISS EVENT", "PBN"} {
		if !strings.Contains(r.out, "\n"+section+" (") {
			t.Errorf("no %s section", section)
		}
	}
	if r := run("", "help"); !strings.Contains(r.out, "howellworks help files\ndescribes every file") {
		t.Errorf("%+v", r)
	}
}

// Every example the guide gives must read as the guide says it does.
func TestTheGuidesExamplesRead(t *testing.T) {
	if r := run("7 3 5 4S N HK +1 650\n7 1 2 pass\n7 4 4 A60/40\n", "session", "--mitchell", "5", "--boards", "3", "-"); r.code == cli.Usage || r.code == cli.Failed {
		t.Errorf("travellers: %+v", r)
	}
	spec := "north: hcp 15-17, balanced\nsouth: hearts 5+, hcp 8-\neast: shape 4-4-4-1, controls 3+, losers 7-\n"
	if r := run(spec, "deal", "--seed", "1", "--boards", "1", "--spec", "-"); r.code != cli.OK {
		t.Errorf("spec: %+v", r)
	}
	if r := run("1  4S N =     |  4S N -1\n7  pass       |  1H S -1\n", "match", "-"); r.code != cli.OK {
		t.Errorf("match: %+v", r)
	}
	if r := run("team Harrogate\nteam Ripon\nteam York\n1 Harrogate Ripon 15.00 5.00\n1 York bye\n", "swiss", "-"); r.code != cli.OK {
		t.Errorf("swiss: %+v", r)
	}
}
