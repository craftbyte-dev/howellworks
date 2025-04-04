package movement_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
)

func TestSevenTableMitchellRoundTwo(t *testing.T) {
	m, err := movement.Mitchell(7, 7, 3)
	if err != nil {
		t.Fatal(err)
	}
	if m.Name != "Mitchell, 7 tables" || m.TotalBoards() != 21 {
		t.Errorf("%s, %d boards", m.Name, m.TotalBoards())
	}
	round := m.Round(2)
	if len(round) != 7 {
		t.Fatalf("%d tables in round 2", len(round))
	}
	// In round 2 east west pair 1 has moved up to table 2 and the set from table 2 has
	// moved down to table 1.
	if round[1].EW.String() != "1EW" || round[0].Set != 2 || round[0].NS.String() != "1NS" {
		t.Errorf("%+v %+v", round[0], round[1])
	}
	if round[0].EW.String() != "7EW" || round[6].Set != 1 {
		t.Errorf("table 1 meets 7EW and table 7 plays set 1: %+v %+v", round[0], round[6])
	}
}

func playedSets(m movement.Movement) map[movement.Pair]map[int]int {
	out := map[movement.Pair]map[int]int{}
	for _, s := range m.Sittings {
		for _, p := range []movement.Pair{s.NS, s.EW} {
			if out[p] == nil {
				out[p] = map[int]int{}
			}
			out[p][s.Set]++
		}
	}
	return out
}

func TestNobodyPlaysASetTwice(t *testing.T) {
	for tables := 3; tables <= 15; tables++ {
		m, err := movement.Mitchell(tables, tables, 2)
		if err != nil {
			t.Fatal(err)
		}
		for p, sets := range playedSets(m) {
			if len(sets) != tables {
				t.Errorf("%d tables: %s plays %d sets", tables, p, len(sets))
			}
			for set, n := range sets {
				if n != 1 {
					t.Errorf("%d tables: %s plays set %d %d times", tables, p, set, n)
				}
			}
		}
	}
}

func TestEvenTablesSkipHalfway(t *testing.T) {
	m, err := movement.Mitchell(6, 6, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(m.Name, "skip after round 3") {
		t.Errorf("%s", m.Name)
	}
	// Before the skip 1EW is at table 3 in round 3; after it, table 5 in round 4.
	at := func(round int) int {
		for _, s := range m.Round(round) {
			if s.EW.String() == "1EW" {
				return s.Table
			}
		}
		return 0
	}
	if at(3) != 3 || at(4) != 5 {
		t.Errorf("1EW at table %d then %d", at(3), at(4))
	}
	// So east west pair 1 never meets north south pair 4, and meets pair 1 again in the
	// last round.
	met := map[string]int{}
	for _, s := range m.Sittings {
		if s.EW.String() == "1EW" {
			met[s.NS.String()]++
		}
	}
	if met["4NS"] != 0 || met["1NS"] != 2 || len(met) != 5 {
		t.Errorf("1EW meets %v", met)
	}
}

func TestFewerRoundsThanTables(t *testing.T) {
	m, err := movement.Mitchell(9, 6, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(m.Sittings) != 54 || m.Rounds != 6 {
		t.Errorf("%d sittings", len(m.Sittings))
	}
	if first, last := m.Boards(9); first != 25 || last != 27 {
		t.Errorf("set 9 is boards %d to %d", first, last)
	}
}

func TestMitchellRefusals(t *testing.T) {
	for _, c := range [][3]int{{2, 2, 3}, {5, 6, 3}, {5, 0, 3}, {5, 5, 0}} {
		if _, err := movement.Mitchell(c[0], c[1], c[2]); err == nil {
			t.Errorf("Mitchell%v accepted", c)
		}
	}
}

func TestPairsAndPhantoms(t *testing.T) {
	m, _ := movement.Mitchell(4, 4, 3)
	pairs := m.Pairs()
	if len(pairs) != 8 || pairs[0].String() != "1NS" || pairs[7].String() != "4EW" {
		t.Errorf("%v", pairs)
	}
	ghost, _ := movement.ParsePair("4ew")
	m, err := m.WithPhantom(ghost)
	if err != nil {
		t.Fatal(err)
	}
	out := 0
	for _, s := range m.Sittings {
		if m.SitsOut(s) {
			out++
		}
	}
	if out != 4 || !strings.HasSuffix(m.Name, "4EW sitting out") {
		t.Errorf("%d sit outs, %s", out, m.Name)
	}
	if _, err := m.WithPhantom(movement.Pair{Line: movement.NSLine, Number: 9}); err == nil {
		t.Error("a pair not in the movement became the phantom")
	}
}

func TestParsePair(t *testing.T) {
	for in, want := range map[string]string{"3": "3", "12ns": "12NS", " 7EW ": "7EW"} {
		p, err := movement.ParsePair(in)
		if err != nil || p.String() != want {
			t.Errorf("ParsePair(%q) = %v %v", in, p, err)
		}
	}
	for _, bad := range []string{"", "NS", "0", "x3", "-2EW"} {
		if _, err := movement.ParsePair(bad); err == nil {
			t.Errorf("ParsePair(%q) accepted", bad)
		}
	}
}
