package movement_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
)

// The field sizes whose Howell has two tables sharing boards.
var shared = map[int]bool{4: true, 6: true, 10: true}

func TestCompleteHowellsForEveryFieldSize(t *testing.T) {
	for pairs := 4; pairs <= 24; pairs += 2 {
		m, err := movement.Howell(pairs, pairs-1, 2)
		if err != nil {
			t.Fatalf("%d pairs: %v", pairs, err)
		}
		if got := strings.HasSuffix(m.Name, "with shared boards"); got != shared[pairs] {
			t.Errorf("%d pairs: %s", pairs, m.Name)
		}
		if m.Tables != pairs/2 || m.Sets != pairs-1 || len(m.Pairs()) != pairs {
			t.Fatalf("%d pairs: %d tables, %d sets, %d pairs", pairs, m.Tables, m.Sets, len(m.Pairs()))
		}
		met := map[[2]int]int{}
		for r := 1; r <= m.Rounds; r++ {
			sets, seated := map[int]bool{}, map[int]bool{}
			for _, s := range m.Round(r) {
				if sets[s.Set] && !shared[pairs] {
					t.Errorf("%d pairs round %d: set %d at two tables", pairs, r, s.Set)
				}
				sets[s.Set] = true
				for _, p := range []int{s.NS.Number, s.EW.Number} {
					if seated[p] {
						t.Errorf("%d pairs round %d: pair %d twice", pairs, r, p)
					}
					seated[p] = true
				}
				a, b := min(s.NS.Number, s.EW.Number), max(s.NS.Number, s.EW.Number)
				met[[2]int{a, b}]++
			}
		}
		if len(met) != pairs*(pairs-1)/2 {
			t.Errorf("%d pairs: %d of %d meetings", pairs, len(met), pairs*(pairs-1)/2)
		}
		for pair, sets := range playedSets(m) {
			if len(sets) != pairs-1 {
				t.Errorf("%d pairs: pair %s plays %d different sets", pairs, pair, len(sets))
			}
		}
	}
}

func TestHowellSitsEachPairBothWays(t *testing.T) {
	m, _ := movement.Howell(10, 9, 3)
	ns := map[int]int{}
	for _, s := range m.Sittings {
		ns[s.NS.Number]++
	}
	// The stationary pair sits north south throughout; the rest half and half.
	if ns[10] != 9 {
		t.Errorf("pair 10 north south %d times", ns[10])
	}
	for p := 1; p <= 9; p++ {
		if ns[p] != 4 {
			t.Errorf("pair %d north south %d times", p, ns[p])
		}
	}
	if m.Name != "Howell, 10 pairs with shared boards" || m.TotalBoards() != 27 {
		t.Errorf("%s %d", m.Name, m.TotalBoards())
	}
}

func TestShortHowell(t *testing.T) {
	m, err := movement.Howell(12, 7, 3)
	if err != nil {
		t.Fatal(err)
	}
	if m.Rounds != 7 || len(m.Sittings) != 42 {
		t.Errorf("%d rounds %d sittings", m.Rounds, len(m.Sittings))
	}
}

func TestHowellRefusals(t *testing.T) {
	for _, c := range [][3]int{{2, 1, 2}, {7, 6, 2}, {8, 8, 2}, {8, 0, 2}, {8, 7, 0}} {
		if _, err := movement.Howell(c[0], c[1], c[2]); err == nil {
			t.Errorf("Howell%v accepted", c)
		}
	}
}
