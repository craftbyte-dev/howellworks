package travel_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/travel"
)

func read(t *testing.T, text string) []travel.Result {
	t.Helper()
	rs, err := travel.Read(strings.NewReader(text), true)
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

func TestCorrectionsReplaceTheirResults(t *testing.T) {
	results := read(t, travellers)
	fixes := read(t, "# rulings\n1 3 2 3S S DA =\n2 2 1 A40/60\n1 4 4 2C W - -1\n")
	got, changes, err := travel.Correct(results, fixes)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != len(results) || len(changes) != 3 {
		t.Fatalf("%d results, %d changes", len(got), len(changes))
	}
	if got[2].Score != 140 || results[2].Score != 170 {
		t.Errorf("3S= is 140, and the original is left alone: %d %d", got[2].Score, results[2].Score)
	}
	if a := got[5].Adjusted; a == nil || a.NS != 40 {
		t.Errorf("%+v", got[5])
	}
	want := []string{
		"board 1, 3NS against 2EW: 3S by S +1 now 3S by S =",
		"board 2, 2NS against 1EW: A60/40 now A40/60",
		"board 1, 4NS against 4EW: passed out now 2C by W -1",
	}
	for i, c := range changes {
		if c.String() != want[i] {
			t.Errorf("change %d: %s, want %s", i, c, want[i])
		}
	}
}

func TestCorrectionsThatFitNothing(t *testing.T) {
	results := read(t, travellers)
	if _, _, err := travel.Correct(results, read(t, "9 1 1 pass\n")); err == nil || !strings.Contains(err.Error(), "line 1: no result for board 9, 1NS against 1EW") {
		t.Errorf("%v", err)
	}
	twice := read(t, "1 1 3 4S N - =\n1 1 3 4S N - +1\n")
	if _, _, err := travel.Correct(results, twice); err == nil || !strings.Contains(err.Error(), "line 2: board 1, 1NS against 3EW corrected again, first on line 1") {
		t.Errorf("%v", err)
	}
	same, changes, err := travel.Correct(results, nil)
	if err != nil || len(changes) != 0 || len(same) != len(results) {
		t.Errorf("no corrections changed something: %v", err)
	}
}
