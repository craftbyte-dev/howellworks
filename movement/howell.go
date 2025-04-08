package movement

import "fmt"

// Howell is the movement for one field of pairs, every pair meeting every other once. It is
// built by the circle method: the highest numbered pair stays north south at table 1 and the
// rest move round a circle, so that in round r pair r meets it and the pairs r+k and r-k
// meet at table k+1.
//
// The board sets are given so that no table plays the same set as another in a round and
// no pair meets a set twice. With the circle positions fixed, that comes down to choosing an
// offset for each table such that the offsets differ, and the offset of the first table and
// each other table's offset plus or minus its distance on the circle are all different.
func Howell(pairs, rounds, boardsPerRound int) (Movement, error) {
	if pairs < 4 || pairs%2 != 0 {
		return Movement{}, fmt.Errorf("a Howell needs an even number of pairs, four or more, not %d", pairs)
	}
	m := pairs - 1 // pairs on the circle, and rounds and sets in the complete movement
	if rounds < 1 || rounds > m {
		return Movement{}, fmt.Errorf("a Howell of %d pairs has 1 to %d rounds, not %d", pairs, m, rounds)
	}
	if boardsPerRound < 1 {
		return Movement{}, fmt.Errorf("%d boards a round", boardsPerRound)
	}
	tables := pairs / 2
	offsets, ok := howellOffsets(tables, m, false)
	shared := false
	if !ok {
		// For 4, 6 and 10 pairs no such offsets exist, and two tables share a set each
		// round, passing the boards between them, as the printed movements do.
		offsets, ok = howellOffsets(tables, m, true)
		shared = true
	}
	if !ok {
		return Movement{}, fmt.Errorf("no board order found for a Howell of %d pairs", pairs)
	}
	mv := Movement{
		Name:   fmt.Sprintf("Howell, %d pairs", pairs),
		Tables: tables, Rounds: rounds, Sets: m, BoardsPerRound: boardsPerRound,
	}
	if shared {
		mv.Name += " with shared boards"
		mv.Shared = true
	}
	for r := 0; r < rounds; r++ {
		mv.Sittings = append(mv.Sittings, Sitting{
			Round: r + 1, Table: 1,
			NS:  Pair{Number: pairs},
			EW:  Pair{Number: r + 1},
			Set: mod(r+offsets[0], m) + 1,
		})
		for k := 1; k < tables; k++ {
			mv.Sittings = append(mv.Sittings, Sitting{
				Round: r + 1, Table: k + 1,
				NS:  Pair{Number: mod(r+k, m) + 1},
				EW:  Pair{Number: mod(r-k, m) + 1},
				Set: mod(r+offsets[k], m) + 1,
			})
		}
	}
	return mv, nil
}

// howellOffsets searches for the table offsets described at Howell, trying the smallest
// offsets first so that the answer is always the same. When share is set two tables may
// take the same offset, and so play the same set, though an unused one is tried first.
func howellOffsets(tables, m int, share bool) ([]int, bool) {
	offsets := make([]int, tables)
	usedOffset := make([]bool, m)
	usedSeen := make([]bool, m) // what a pair sees: offset less its distance round the circle
	var place func(k int) bool
	place = func(k int) bool {
		if k == tables {
			return true
		}
		for i := 0; i < 2*m; i++ {
			g := i % m
			if usedOffset[g] != (i >= m) || i >= m && !share {
				continue
			}
			wasUsed := usedOffset[g]
			seen := []int{g}
			if k > 0 {
				seen = []int{mod(g-k, m), mod(g+k, m)}
				if seen[0] == seen[1] {
					continue
				}
			}
			clash := false
			for _, v := range seen {
				if usedSeen[v] {
					clash = true
				}
			}
			if clash {
				continue
			}
			offsets[k], usedOffset[g] = g, true
			for _, v := range seen {
				usedSeen[v] = true
			}
			if place(k + 1) {
				return true
			}
			usedOffset[g] = wasUsed
			for _, v := range seen {
				usedSeen[v] = false
			}
		}
		return false
	}
	return offsets, place(0)
}
