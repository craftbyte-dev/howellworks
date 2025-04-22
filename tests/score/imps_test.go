package score_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/score"
)

func TestButlerDatum(t *testing.T) {
	cases := []struct {
		scores []int
		want   int
	}{
		{nil, 0},
		{[]int{420}, 420},
		{[]int{420, 450}, 440},                // 435 rounds up
		{[]int{420, 420, 450, -50, 170}, 340}, // top and bottom out: 420 420 170 is 336.7
		{[]int{-620, -620, -650, 100, 200, -620}, -440}, // -650 and 200 out
	}
	for _, c := range cases {
		if got := score.Datum(c.scores); got != c.want {
			t.Errorf("Datum(%v) = %d, want %d", c.scores, got, c.want)
		}
	}
}

func TestButlerScores(t *testing.T) {
	rs := results(t, `1 1 1 4S N - = 420
1 2 2 4S N - = 420
1 3 3 4S N - +1 450
1 4 4 4S N - -1 -50
1 5 5 2S N - +2 170`)
	b := score.ScoreIMPs(1, rs, score.Butler)
	if b.Datum != 340 {
		t.Fatalf("datum %d", b.Datum)
	}
	want := []float64{2, 2, 3, -9, -5}
	for i, r := range b.Results {
		if r.NSIMPs != want[i] || r.EWIMPs != -want[i] {
			t.Errorf("result %d: %v %v, want %v", i, r.NSIMPs, r.EWIMPs, want[i])
		}
	}
}

func TestCrossIMPs(t *testing.T) {
	rs := results(t, `1 1 1 4S N - = 420
1 2 2 4S N - +1 450
1 3 3 2S N - +2 170
1 4 4 A60/40`)
	b := score.ScoreIMPs(1, rs, score.CrossIMPs)
	// 420 against 450 is -1, against 170 is +6: 5 over two comparisons.
	got := []float64{b.Results[0].NSIMPs, b.Results[1].NSIMPs, b.Results[2].NSIMPs}
	want := []float64{2.5, 4, -6.5}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("result %d: %v, want %v", i, got[i], want[i])
		}
	}
	if adj := b.Results[3]; adj.NSIMPs != 3 || adj.EWIMPs != -3 {
		t.Errorf("A60/40: %v %v", adj.NSIMPs, adj.EWIMPs)
	}
	if b.Datum != 0 {
		t.Error("cross IMPs have no datum")
	}
}

func TestIMPSessionTotals(t *testing.T) {
	s := score.ScoreSessionIMPs(results(t, threeTables), score.Butler)
	if len(s.Boards) != 3 {
		t.Fatalf("%d boards", len(s.Boards))
	}
	ns := s.Fields[movement.NSLine]
	// Board 1 datum 270: 1NS +4, 2NS +5, 3NS -8. Board 2 datum 450: +4, +4, -7.
	// Board 3 datum -30: 1NS +4, 2NS -2, 3NS -2.
	if ns[0].Pair.Number != 1 || ns[0].MP != 12 || ns[0].Rank != "1" {
		t.Errorf("%+v", ns[0])
	}
	if ns[2].Pair.Number != 3 || ns[2].MP != -17 {
		t.Errorf("%+v", ns[2])
	}
	one := score.ScoreSessionIMPs(results(t, "9 1 1 pass"), score.CrossIMPs)
	if st := one.Fields[movement.NSLine][0]; st.MP != 0 {
		t.Errorf("a board played once: %+v", st)
	}
}
