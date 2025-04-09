package movement_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
)

func problems(m movement.Movement) string {
	var out []string
	for _, p := range movement.Check(m) {
		out = append(out, p.String())
	}
	return strings.Join(out, "\n")
}

func TestGeneratedMovementsAreClean(t *testing.T) {
	for tables := 3; tables <= 13; tables += 2 {
		m, _ := movement.Mitchell(tables, tables, 3)
		if got := problems(m); got != "" {
			t.Errorf("%s:\n%s", m.Name, got)
		}
	}
	for pairs := 4; pairs <= 20; pairs += 2 {
		m, _ := movement.Howell(pairs, pairs-1, 2)
		if got := problems(m); got != "" {
			t.Errorf("%s:\n%s", m.Name, got)
		}
	}
}

func TestASkipMitchellRepeatsOneMeeting(t *testing.T) {
	m, _ := movement.Mitchell(4, 4, 3)
	got := problems(m)
	if strings.Count(got, "meet 2 times") != 4 || strings.Contains(got, "set") {
		t.Errorf("%s", got)
	}
	short, _ := movement.Mitchell(4, 3, 3)
	if got := problems(short); got != "" {
		t.Errorf("three rounds of four tables: %s", got)
	}
}

func TestCheckFindsHandWrittenMistakes(t *testing.T) {
	m, _ := movement.Mitchell(3, 3, 2)
	m.Sittings[1].NS = m.Sittings[0].NS   // 1NS at tables 1 and 2 in round 1
	m.Sittings[4].Set = m.Sittings[3].Set // round 2, tables 1 and 2 on one set
	m.Sittings[8].Set = 9                 // a set that does not exist
	got := problems(m)
	for _, want := range []string{
		"round 1: 1NS is at tables 1 and 2",
		"round 2: set 2 is at tables 1 and 2",
		"round 3: table 3 plays set 9 of 3",
		"plays set 2 again, first played in round 1",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
}

func TestComparisonBalanceOfAHowell(t *testing.T) {
	m, _ := movement.Howell(8, 7, 3)
	b := movement.Comparisons(m)
	if len(b.Pairs) != 8 {
		t.Fatalf("%d pairs", len(b.Pairs))
	}
	// Each board is played by four pairs each way, so it compares 2 * 6 couples; over 21
	// boards that is 252 comparisons shared among 28 couples, 9 on average.
	if b.Mean != 9 {
		t.Errorf("mean %.2f", b.Mean)
	}
	if b.Min > 9 || b.Max < 9 || b.Spread() < 0 {
		t.Errorf("min %d max %d", b.Min, b.Max)
	}
}

func TestMitchellComparesOnlyWithinAField(t *testing.T) {
	m, _ := movement.Mitchell(5, 5, 3)
	b := movement.Comparisons(m)
	// Every north south pair plays every board, so each two are compared on all 15.
	if b.Min != 15 || b.Max != 15 || b.Spread() != 0 {
		t.Errorf("min %d max %d", b.Min, b.Max)
	}
	ghost, _ := movement.ParsePair("5EW")
	m, _ = m.WithPhantom(ghost)
	b = movement.Comparisons(m)
	// Each north south pair sits out a different set, so two of them share only 9 boards.
	if len(b.Pairs) != 9 || b.Min != 9 {
		t.Errorf("with a sit out: %d pairs, min %d", len(b.Pairs), b.Min)
	}
	if (movement.Balance{}).Spread() != 0 {
		t.Error("an empty balance has a spread")
	}
}
