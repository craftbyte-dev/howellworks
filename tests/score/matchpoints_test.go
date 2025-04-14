package score_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/score"
	"github.com/craftbyte-dev/howellworks/travel"
)

func results(t *testing.T, text string) []travel.Result {
	t.Helper()
	rs, err := travel.Read(strings.NewReader(text), true)
	if err != nil {
		t.Fatal(err)
	}
	return rs
}

func TestMatchpointsOnAFullBoard(t *testing.T) {
	rs := results(t, `1 1 1 4S N - = 420
1 2 2 4S N - +1 450
1 3 3 4S N - = 420
1 4 4 4S N - -1 -50
1 5 5 2S N - +2 170`)
	b := score.Matchpoints(1, rs, 5)
	if b.Top != 4 || b.Played != 5 {
		t.Fatalf("top %v played %d", b.Top, b.Played)
	}
	want := []float64{2.5, 4, 2.5, 0, 1}
	for i, s := range b.Results {
		if s.NS != want[i] || s.NS+s.EW != 4 {
			t.Errorf("result %d: %v %v, want %v", i, s.NS, s.EW, want[i])
		}
	}
	if b.Percent(b.Results[1].NS) != 100 || b.Percent(b.Results[0].NS) != 62.5 {
		t.Error("percentages")
	}
}

func TestAdjustedScoresTakeTheirShareOfTheTop(t *testing.T) {
	rs := results(t, `2 1 1 3NT S - = 600
2 2 2 3NT S - +1 630
2 3 3 A60/40
2 4 4 3NT S - -1 -100`)
	b := score.Matchpoints(2, rs, 4)
	// Three results really played, factored up to four: the top is 3.
	if b.Top != 3 || b.Played != 3 {
		t.Fatalf("top %v played %d", b.Top, b.Played)
	}
	adj := b.Results[2]
	if adj.NS != 1.8 || adj.EW != 1.2 {
		t.Errorf("A60/40 gives %v %v", adj.NS, adj.EW)
	}
	// Neuberg: 1 matchpoint of a top of 2 becomes (1 + 0.5) * 4/3 - 0.5 = 1.5.
	if b.Results[0].NS != 1.5 || b.Results[1].NS != 2.83 || b.Results[3].NS != 0.17 {
		t.Errorf("factored %v %v %v", b.Results[0].NS, b.Results[1].NS, b.Results[3].NS)
	}
}

func TestBoardPlayedFewerTimes(t *testing.T) {
	rs := results(t, "3 1 1 1NT S - = 90\n3 2 2 1NT S - +1 120")
	b := score.Matchpoints(3, rs, 4)
	// Two results factored to four: the winner gets (1 + 0.5) * 2 - 0.5 = 2.5 of 3.
	if b.Top != 3 || b.Results[1].NS != 2.5 || b.Results[0].NS != 0.5 {
		t.Errorf("top %v %+v", b.Top, b.Results)
	}
}

func TestAllTied(t *testing.T) {
	rs := results(t, "4 1 1 pass\n4 2 2 pass\n4 3 3 pass")
	b := score.Matchpoints(4, rs, 3)
	for _, s := range b.Results {
		if s.NS != 1 || s.EW != 1 {
			t.Errorf("%+v", s)
		}
	}
	single := score.Matchpoints(5, results(t, "5 1 1 pass"), 1)
	if single.Top != 0 || single.Percent(single.Results[0].NS) != 50 {
		t.Errorf("a board played once: %+v", single)
	}
}
