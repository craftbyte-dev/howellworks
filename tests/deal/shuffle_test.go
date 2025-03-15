package deal_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/deal"
	"github.com/craftbyte-dev/howellworks/eval"
)

func TestShuffledDealsAreComplete(t *testing.T) {
	s := deal.Shuffler{Seed: 20250304}
	for n := 1; n <= 200; n++ {
		if err := s.Deal(n).Validate(); err != nil {
			t.Fatalf("board %d: %v", n, err)
		}
	}
}

func TestTheSameSeedDealsTheSameBoards(t *testing.T) {
	a := deal.Shuffler{Seed: 7}
	b := deal.Shuffler{Seed: 7}
	c := deal.Shuffler{Seed: 8}
	if a.Deal(5) != b.Deal(5) {
		t.Error("the same seed gave two deals")
	}
	if a.Deal(5) == c.Deal(5) {
		t.Error("two seeds gave one deal")
	}
	if a.Deal(5) == a.Deal(6) {
		t.Error("two boards share a deal")
	}
}

func TestBoardsCarryTheirNumbers(t *testing.T) {
	boards, err := deal.Shuffler{Seed: 1}.Boards(9, 16)
	if err != nil {
		t.Fatal(err)
	}
	if len(boards) != 8 || boards[0].Number != 9 || boards[7].Number != 16 {
		t.Fatalf("%d boards", len(boards))
	}
	for _, b := range boards {
		if !b.Standard() {
			t.Errorf("board %d is not standard", b.Number)
		}
	}
	if len(deal.Duplicates(boards)) != 0 {
		t.Error("a seeded set has duplicates")
	}
	for _, r := range [][2]int{{0, 3}, {5, 4}, {1, 1001}} {
		if _, err := (deal.Shuffler{}).Boards(r[0], r[1]); err == nil {
			t.Errorf("boards %d to %d accepted", r[0], r[1])
		}
	}
}

func TestShuffledPointsLookLikeRealDeals(t *testing.T) {
	// Over many hands the average is ten points, and about one hand in seventy (1.44 per
	// cent) has 20 or more.
	s := deal.Shuffler{Seed: 99}
	total, strong, hands := 0, 0, 0
	for n := 1; n <= 4000; n++ {
		d := s.Deal(n)
		for _, seat := range bridge.Seats {
			p := eval.HCP(d[seat])
			total += p
			if p >= 20 {
				strong++
			}
			hands++
		}
	}
	mean := float64(total) / float64(hands)
	if mean < 9.9 || mean > 10.1 {
		t.Errorf("mean %.3f", mean)
	}
	if rate := float64(strong) / float64(hands); rate < 0.011 || rate > 0.018 {
		t.Errorf("20 or more in %.4f of hands", rate)
	}
}

func TestRotateMovesHandsClockwise(t *testing.T) {
	d := deal.Shuffler{Seed: 3}.Deal(1)
	r := deal.Rotate(d, 1)
	if r[bridge.East] != d[bridge.North] || r[bridge.North] != d[bridge.West] {
		t.Error("one turn is wrong")
	}
	if deal.Rotate(d, 4) != d || deal.Rotate(d, -1) != deal.Rotate(d, 3) {
		t.Error("rotation does not wrap")
	}
}

func TestDuplicatesFound(t *testing.T) {
	d := deal.Shuffler{Seed: 3}.Deal(1)
	boards := []bridge.Board{bridge.NewBoard(1, d), bridge.NewBoard(2, deal.Rotate(d, 1)), bridge.NewBoard(3, d)}
	got := deal.Duplicates(boards)
	if len(got) != 1 || got[0] != [2]int{1, 3} {
		t.Errorf("duplicates %v", got)
	}
}
