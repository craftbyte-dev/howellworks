package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/eval"
	"github.com/craftbyte-dev/howellworks/render"
)

func init() {
	register("eval", command{
		summary: "points, controls, losers, quick tricks and shape of hands",
		usage:   "howellworks eval HAND | howellworks eval --deal DEAL | howellworks eval --pbn FILE",
		run:     evalCommand,
	})
}

func halves(n int) string {
	if n%2 == 0 {
		return strconv.Itoa(n / 2)
	}
	return fmt.Sprintf("%d.5", n/2)
}

func evalRow(t *render.Table, who string, h bridge.Hand) {
	sh := eval.ShapeOf(h)
	kind := ""
	switch {
	case sh.Balanced():
		kind = "balanced"
	case sh.SemiBalanced():
		kind = "semi balanced"
	}
	t.Add(who, h.String(), strconv.Itoa(eval.HCP(h)), strconv.Itoa(eval.Controls(h)),
		strconv.Itoa(eval.Losers(h)), halves(eval.QuickTricks(h)), sh.String(), kind)
}

func evalTable() render.Table {
	return render.Table{
		Head:  []string{"Hand", "Cards", "HCP", "Controls", "Losers", "QT", "Shape", ""},
		Right: []bool{false, false, true, true, true, true, false, false},
	}
}

func evalDeal(e env, d bridge.Deal, title string) {
	t := evalTable()
	for _, seat := range bridge.Seats {
		evalRow(&t, seat.Name(), d[seat])
	}
	if title != "" {
		fmt.Fprintln(e.stdout, title)
	}
	fmt.Fprint(e.stdout, t.Text())
	sides := eval.Sides(d)
	for _, side := range []bridge.Side{bridge.NS, bridge.EW} {
		suit, n := sides[side].Fit()
		fmt.Fprintf(e.stdout, "%s %d points, longest fit %d %s\n", side, sides[side].HCP, n, suit.Name())
	}
}

func evalCommand(e env, argv []string) error {
	a, err := parseArgs(argv, []string{"deal", "pbn"}, nil)
	if err != nil {
		return usagef("%v", err)
	}
	given := len(a.words)
	for _, k := range []string{"deal", "pbn"} {
		if _, ok := a.values[k]; ok {
			given++
		}
	}
	if given != 1 {
		return usagef("give one hand, one --deal or one --pbn file")
	}
	switch {
	case len(a.words) == 1:
		h, err := bridge.ParseHand(a.words[0])
		if err != nil {
			return usagef("%v", err)
		}
		t := evalTable()
		evalRow(&t, "Hand", h)
		fmt.Fprint(e.stdout, t.Text())
		if eval.RuleOfTwenty(h) {
			fmt.Fprintln(e.stdout, "Passes the rule of twenty")
		}
	case a.values["deal"] != "":
		d, err := bridge.ParseDeal(a.values["deal"])
		if err != nil {
			return usagef("%v", err)
		}
		evalDeal(e, d, "")
	default:
		boards, _, err := readBoards(e, a.values["pbn"])
		if err != nil {
			return err
		}
		for i, b := range boards {
			if i > 0 {
				fmt.Fprintln(e.stdout)
			}
			evalDeal(e, b.Deal, strings.TrimSpace(fmt.Sprintf("Board %d", b.Number)))
		}
	}
	return nil
}
