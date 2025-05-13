package cli_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/cli"
)

func TestMitchellTableCards(t *testing.T) {
	r := run("", "movement", "--mitchell", "5", "--boards", "4")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if !strings.HasPrefix(r.out, "Mitchell, 5 tables\n5 tables, 5 rounds of 4 boards, 20 boards in all\n") {
		t.Errorf("%s", r.out)
	}
	if strings.Count(r.out, "\nTable ") != 5 || strings.Contains(r.out, "\nPair ") {
		t.Errorf("%s", r.out)
	}
	if !strings.Contains(r.out, "Table 1\nRound   NS   EW  Boards\n    1  1NS  1EW  1-4\n    2  1NS  5EW  5-8\n") {
		t.Errorf("%s", r.out)
	}
}

func TestHowellPairCards(t *testing.T) {
	r := run("", "movement", "--howell", "8", "--rounds", "7", "--boards", "3", "--cards", "pairs")
	if r.code != cli.OK || strings.Count(r.out, "\nPair ") != 8 || strings.Contains(r.out, "\nTable ") {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(r.out, "Comparisons between two pairs:") {
		t.Errorf("%s", r.out)
	}
}

func TestSitOutAndArrowSwitch(t *testing.T) {
	r := run("", "movement", "--mitchell", "4", "--rounds", "3", "--phantom", "4EW", "--arrow-switch", "3", "--cards", "all")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	if !strings.Contains(r.out, "Mitchell, 4 tables with a skip after round 2, arrow switch in round 3, 4EW sitting out\n") {
		t.Errorf("%s", r.out)
	}
	if strings.Count(r.out, "\nPair ") != 7 || strings.Count(r.out, "\nTable ") != 4 {
		t.Errorf("%s", r.out)
	}
	if !strings.Contains(r.out, " out") {
		t.Errorf("no sit out shown:\n%s", r.out)
	}
}

func TestMovementUsage(t *testing.T) {
	cases := map[string][]string{
		"give one of":     {"movement"},
		"give one of ":    {"movement", "--mitchell", "3", "--howell", "8"},
		"three tables":    {"movement", "--mitchell", "2"},
		"even number":     {"movement", "--howell", "7"},
		"--rounds":        {"movement", "--mitchell", "3", "--rounds", "x"},
		"--boards":        {"movement", "--mitchell", "3", "--boards", "x"},
		"--mitchell":      {"movement", "--mitchell", "x"},
		"--howell":        {"movement", "--howell", "x"},
		"Howell of 8":     {"movement", "--howell", "8", "--rounds", "9"},
		"want round":      {"movement", "--mitchell", "5", "--arrow-switch", "last"},
		"only a Mitchell": {"movement", "--howell", "8", "--arrow-switch", "7"},
		"not a pair":      {"movement", "--mitchell", "5", "--phantom", "nobody"},
		"not in the":      {"movement", "--mitchell", "5", "--phantom", "9EW"},
		"--cards":         {"movement", "--mitchell", "5", "--cards", "some"},
		"only options":    {"movement", "--mitchell", "5", "extra"},
		"unknown option":  {"movement", "--tables", "5"},
	}
	for want, argv := range cases {
		r := run("", argv...)
		if r.code != cli.Usage || !strings.Contains(r.err, strings.TrimSpace(want)) {
			t.Errorf("%v: %+v", argv, r)
		}
	}
}
