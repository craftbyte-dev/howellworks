package render_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/render"
)

func TestTableCardOfAMitchell(t *testing.T) {
	m, _ := movement.Mitchell(3, 3, 2)
	got := render.TableCard(m, 2)
	want := `Table 2
Round   NS   EW  Boards
    1  2NS  2EW  3-4
    2  2NS  1EW  5-6
    3  2NS  3EW  1-2
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestPairCardOfAHowell(t *testing.T) {
	m, _ := movement.Howell(8, 7, 1)
	got := render.PairCard(m, movement.Pair{Number: 8})
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 9 || lines[0] != "Pair 8" || !strings.HasPrefix(lines[1], "Round  Table  Sit  Against") {
		t.Fatalf("got\n%s", got)
	}
	for _, l := range lines[2:] {
		if !strings.Contains(l, " NS ") {
			t.Errorf("the stationary pair moves: %q", l)
		}
	}
	if lines[2] != "    1      1  NS         1  1" {
		t.Errorf("round 1: %q", lines[2])
	}
}

func TestCardsShowTheSitOut(t *testing.T) {
	m, _ := movement.Mitchell(3, 3, 2)
	ghost := movement.Pair{Line: movement.EWLine, Number: 3}
	m, _ = m.WithPhantom(ghost)
	if got := render.TableCard(m, 3); !strings.Contains(got, "    1  3NS  out  5-6") {
		t.Errorf("got\n%s", got)
	}
	got := render.PairCard(m, movement.Pair{Line: movement.NSLine, Number: 3})
	if !strings.Contains(got, "\n    1      3  out\n") {
		t.Errorf("got\n%s", got)
	}
	nsOut, _ := movement.Mitchell(3, 3, 2)
	nsOut, _ = nsOut.WithPhantom(movement.Pair{Line: movement.NSLine, Number: 1})
	if got := render.TableCard(nsOut, 1); !strings.Contains(got, "    1  out  1EW") {
		t.Errorf("got\n%s", got)
	}
}

func TestSummary(t *testing.T) {
	h, _ := movement.Howell(6, 5, 4)
	got := render.Summary(h)
	for _, want := range []string{
		"Howell, 6 pairs with shared boards\n",
		"3 tables, 5 rounds of 4 boards, 20 boards in all\n",
		"Tables share boards",
		"Comparisons between two pairs:",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %q in\n%s", want, got)
		}
	}
	skip, _ := movement.Mitchell(4, 4, 3)
	if got := render.Summary(skip); strings.Count(got, "Warning:") != 4 {
		t.Errorf("got\n%s", got)
	}
}
