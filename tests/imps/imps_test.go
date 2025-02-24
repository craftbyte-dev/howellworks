package imps_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/imps"
)

func TestBandEdgesOfTheScale(t *testing.T) {
	cases := map[int]int{
		0: 0, 10: 0, 20: 1, 40: 1, 50: 2, 80: 2, 90: 3, 120: 3, 130: 4, 160: 4,
		170: 5, 210: 5, 220: 6, 260: 6, 270: 7, 310: 7, 320: 8, 360: 8, 370: 9, 420: 9,
		430: 10, 490: 10, 500: 11, 590: 11, 600: 12, 740: 12, 750: 13, 890: 13,
		900: 14, 1090: 14, 1100: 15, 1290: 15, 1300: 16, 1490: 16, 1500: 17, 1740: 17,
		1750: 18, 1990: 18, 2000: 19, 2240: 19, 2250: 20, 2490: 20, 2500: 21, 2990: 21,
		3000: 22, 3490: 22, 3500: 23, 3990: 23, 4000: 24, 7600: 24,
	}
	for diff, want := range cases {
		if got := imps.FromDifference(diff); got != want {
			t.Errorf("%d: %d IMPs, want %d", diff, got, want)
		}
		if got := imps.FromDifference(-diff); got != -want {
			t.Errorf("-%d: %d IMPs, want %d", diff, got, -want)
		}
	}
}

func TestFamiliarSwings(t *testing.T) {
	// A vulnerable game made at one table and a part score at the other.
	if got := imps.FromDifference(620 - 170); got != 10 {
		t.Errorf("game swing %d", got)
	}
	// An overtrick in 3NT.
	if got := imps.FromDifference(630 - 600); got != 1 {
		t.Errorf("overtrick %d", got)
	}
	// A slam bid and made against a game.
	if got := imps.FromDifference(1430 - 680); got != 13 {
		t.Errorf("slam swing %d", got)
	}
}

func TestFloatDifferencesRoundFirst(t *testing.T) {
	if imps.FromDifferenceFloat(14.9) != 0 || imps.FromDifferenceFloat(15) != 1 || imps.FromDifferenceFloat(-45.2) != -2 || imps.FromDifferenceFloat(44.9) != 1 {
		t.Error("rounding before the scale is wrong")
	}
}

func TestTableIsContiguous(t *testing.T) {
	table := imps.Table()
	if len(table) != imps.Max+1 {
		t.Fatalf("%d bands", len(table))
	}
	for i := 1; i < len(table); i++ {
		if table[i].From != table[i-1].To+10 {
			t.Errorf("gap between %v and %v", table[i-1], table[i])
		}
		if table[i].IMPs != i {
			t.Errorf("band %d is worth %d", i, table[i].IMPs)
		}
	}
	if table[0].String() != "0-10" || table[24].String() != "4000+" {
		t.Errorf("names %s %s", table[0], table[24])
	}
	for _, r := range table[:24] {
		if imps.FromDifference(r.From) != r.IMPs || imps.FromDifference(r.To) != r.IMPs {
			t.Errorf("band %v does not convert to itself", r)
		}
	}
}

func TestMatchTotals(t *testing.T) {
	var m imps.Match
	for _, net := range []int{450, -30, 0, -1100, 60} {
		m.Add(net)
	}
	if m.For != 12 || m.Against != 16 || m.Margin() != -4 {
		t.Errorf("match %+v margin %d", m, m.Margin())
	}
}
