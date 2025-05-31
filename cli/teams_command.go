package cli

import (
	"bytes"
	"fmt"
	"strconv"

	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/imps"
	"github.com/craftbyte-dev/howellworks/render"
	"github.com/craftbyte-dev/howellworks/teams"
)

func init() {
	register("match", command{
		summary: "score a teams match from its two rooms",
		usage:   "howellworks match [--home NAME] [--away NAME] FILE",
		run:     matchCommand,
	})
	register("swiss", command{
		summary: "standings of a Swiss teams event and the draw for its next round",
		usage:   "howellworks swiss FILE",
		run:     swissCommand,
	})
	register("vp", command{
		summary: "victory points for an IMP margin, or the whole scale",
		usage:   "howellworks vp --boards N [MARGIN]",
		run:     vpCommand,
	})
}

func roomText(r teams.Room) string {
	if r.Contract.Passed {
		return "Pass"
	}
	return r.Contract.Short() + " " + r.Contract.Declarer.String() + " " + contract.Result(r.Contract, r.Tricks)
}

func matchCommand(e env, argv []string) error {
	a, err := parseArgs(argv, []string{"home", "away"}, nil)
	if err != nil {
		return usagef("%v", err)
	}
	if len(a.words) != 1 {
		return usagef("want one match file")
	}
	data, err := readInput(e, a.words[0])
	if err != nil {
		return err
	}
	boards, err := teams.ReadMatch(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s: %v", a.words[0], err)
	}
	if len(boards) == 0 {
		return fmt.Errorf("%s: no boards", a.words[0])
	}
	m := teams.Score(a.value("home", "Home"), a.value("away", "Away"), boards)
	t := render.Table{
		Head:  []string{"Board", "Open room", "NS", "Closed room", "NS", "Net", m.Home, m.Away},
		Right: []bool{true, false, true, false, true, true, true, true},
	}
	for _, b := range m.Boards {
		forHome, forAway := "", ""
		switch {
		case b.IMPs > 0:
			forHome = strconv.Itoa(b.IMPs)
		case b.IMPs < 0:
			forAway = strconv.Itoa(-b.IMPs)
		}
		t.Add(strconv.Itoa(b.Number), roomText(b.Open), strconv.Itoa(b.Open.Score),
			roomText(b.Closed), strconv.Itoa(b.Closed.Score), strconv.Itoa(b.Net), forHome, forAway)
	}
	home, away, err := m.VictoryPoints()
	if err != nil {
		return err
	}
	fmt.Fprint(e.stdout, t.Text())
	fmt.Fprintf(e.stdout, "\nIMPs  %s %d, %s %d\nVPs   %s %s, %s %s\n",
		m.Home, m.For, m.Away, m.Against, m.Home, render.Fixed(home), m.Away, render.Fixed(away))
	return nil
}

func swissCommand(e env, argv []string) error {
	a, err := parseArgs(argv, nil, nil)
	if err != nil {
		return usagef("%v", err)
	}
	if len(a.words) != 1 {
		return usagef("want one event file")
	}
	data, err := readInput(e, a.words[0])
	if err != nil {
		return err
	}
	ev, err := teams.ReadEvent(bytes.NewReader(data))
	if err != nil {
		return fmt.Errorf("%s: %v", a.words[0], err)
	}
	if len(ev.Teams) < 2 {
		return fmt.Errorf("%s: a Swiss needs two teams or more", a.words[0])
	}
	t := render.Table{Head: []string{"Rank", "Team", "Matches", "VPs"}, Right: []bool{true, false, true, true}}
	for _, s := range ev.Standings() {
		t.Add(s.Rank, s.Team, strconv.Itoa(s.Matches+s.Byes), render.Fixed(s.VP))
	}
	fmt.Fprint(e.stdout, t.Text())
	pairs, bye, err := ev.Draw()
	if err != nil {
		return err
	}
	next := 1
	for _, r := range ev.Results {
		next = max(next, r.Round+1)
	}
	d := render.Table{Head: []string{"Table", "Home", "Away"}, Right: []bool{true, false, false}}
	for i, p := range pairs {
		d.Add(strconv.Itoa(i+1), p.Home, p.Away)
	}
	fmt.Fprintf(e.stdout, "\nRound %d\n%s", next, d.Text())
	if bye != "" {
		fmt.Fprintf(e.stdout, "Bye: %s\n", bye)
	}
	return nil
}

func vpCommand(e env, argv []string) error {
	a, err := parseArgs(argv, []string{"boards"}, nil)
	if err != nil {
		return usagef("%v", err)
	}
	boards, err := a.int("boards", 0)
	if err != nil || boards < 1 {
		return usagef("give --boards, the length of the match")
	}
	switch len(a.words) {
	case 0:
		rows, _ := imps.Scale(boards)
		t := render.Table{Head: []string{"Margin", "Winner", "Loser"}, Right: []bool{true, true, true}}
		for _, r := range rows {
			margin := strconv.Itoa(r.Margin)
			if r.Winner == 20 {
				margin += "+"
			}
			t.Add(margin, render.Fixed(r.Winner), render.Fixed(r.Loser))
		}
		fmt.Fprint(e.stdout, t.Text())
	case 1:
		margin, err := strconv.Atoi(a.words[0])
		if err != nil {
			return usagef("%q is not an IMP margin", a.words[0])
		}
		w, l, _ := imps.VictoryPoints(margin, boards)
		fmt.Fprintf(e.stdout, "%s to %s\n", render.Fixed(w), render.Fixed(l))
	default:
		return usagef("want at most one margin")
	}
	return nil
}
