package teams

import (
	"bufio"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// ByeVP is what a team scores for a round it sits out, as many Swiss events give it.
const ByeVP = 12

// Result is one match of a Swiss event, or a bye when Away is empty.
type Result struct {
	Round    int
	Home     string
	Away     string
	HomeVP   float64
	AwayVP   float64
	FileLine int
}

// Event is a Swiss teams event: its teams in seeding order and the results so far.
type Event struct {
	Teams   []string
	Results []Result
}

// ReadEvent reads a Swiss event file. Teams are listed first, one to a line, in seeding
// order: "team Harrogate". Results follow: "1 Harrogate Ripon 15.06 4.94", the round, the
// two teams and their victory points, or "1 York bye". Team names are single words.
func ReadEvent(r io.Reader) (Event, error) {
	var ev Event
	known := map[string]bool{}
	sc := bufio.NewScanner(r)
	n := 0
	for sc.Scan() {
		n++
		f := strings.Fields(sc.Text())
		if len(f) == 0 || strings.HasPrefix(f[0], "#") {
			continue
		}
		fail := func(format string, a ...any) (Event, error) {
			return Event{}, fmt.Errorf("line %d: %s", n, fmt.Sprintf(format, a...))
		}
		if f[0] == "team" {
			if len(f) != 2 {
				return fail("want team and one name")
			}
			if known[f[1]] {
				return fail("team %s listed twice", f[1])
			}
			known[f[1]] = true
			ev.Teams = append(ev.Teams, f[1])
			continue
		}
		round, err := strconv.Atoi(f[0])
		if err != nil || round < 1 {
			return fail("%q is neither a team nor a round number", f[0])
		}
		res := Result{Round: round, FileLine: n}
		switch {
		case len(f) == 3 && f[2] == "bye":
			res.Home, res.HomeVP = f[1], ByeVP
		case len(f) == 5:
			res.Home, res.Away = f[1], f[2]
			if res.HomeVP, err = strconv.ParseFloat(f[3], 64); err != nil {
				return fail("%q is not a score", f[3])
			}
			if res.AwayVP, err = strconv.ParseFloat(f[4], 64); err != nil {
				return fail("%q is not a score", f[4])
			}
		default:
			return fail("want a round, two teams and their scores, or a team and bye")
		}
		for _, t := range []string{res.Home, res.Away} {
			if t != "" && !known[t] {
				return fail("no team %s", t)
			}
		}
		if res.Home == res.Away {
			return fail("%s cannot play itself", res.Home)
		}
		ev.Results = append(ev.Results, res)
	}
	return ev, sc.Err()
}

// Standing is one team's place in the event.
type Standing struct {
	Team    string
	VP      float64
	Matches int
	Byes    int
	Rank    string
}

// Standings totals the victory points and ranks the teams, seeding order breaking ties.
func (ev Event) Standings() []Standing {
	byTeam := map[string]*Standing{}
	seed := map[string]int{}
	var out []*Standing
	for i, t := range ev.Teams {
		s := &Standing{Team: t}
		byTeam[t], seed[t] = s, i
		out = append(out, s)
	}
	for _, r := range ev.Results {
		h := byTeam[r.Home]
		h.VP += r.HomeVP
		if r.Away == "" {
			h.Byes++
			continue
		}
		h.Matches++
		a := byTeam[r.Away]
		a.VP += r.AwayVP
		a.Matches++
	}
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].VP != out[j].VP {
			return out[i].VP > out[j].VP
		}
		return seed[out[i].Team] < seed[out[j].Team]
	})
	res := make([]Standing, len(out))
	for i, s := range out {
		s.VP = float64(int(s.VP*100+0.5)) / 100
		res[i] = *s
	}
	for i := 0; i < len(res); {
		j := i
		for j < len(res) && res[j].VP == res[i].VP {
			j++
		}
		place := strconv.Itoa(i + 1)
		if j-i > 1 {
			place += "="
		}
		for k := i; k < j; k++ {
			res[k].Rank = place
		}
		i = j
	}
	return res
}

// Pairing is one match of the next round, the higher placed team first.
type Pairing struct{ Home, Away string }

// Draw pairs the teams for the next round as a Swiss does: the leader against the highest
// team it has not met, and so on down, going back to change an earlier pairing when the
// teams left cannot all be paired without a rematch. With an odd number of teams the
// lowest placed team that has not yet had a bye sits out.
func (ev Event) Draw() ([]Pairing, string, error) {
	met := map[[2]string]bool{}
	for _, r := range ev.Results {
		if r.Away != "" {
			met[[2]string{r.Home, r.Away}] = true
			met[[2]string{r.Away, r.Home}] = true
		}
	}
	standings := ev.Standings()
	var order []string
	bye := ""
	for _, s := range standings {
		order = append(order, s.Team)
	}
	if len(order)%2 == 1 {
		for i := len(standings) - 1; i >= 0; i-- {
			if standings[i].Byes == 0 {
				bye = standings[i].Team
				break
			}
		}
		if bye == "" {
			bye = standings[len(standings)-1].Team
		}
		for i, t := range order {
			if t == bye {
				order = append(order[:i:i], order[i+1:]...)
				break
			}
		}
	}
	var pairs []Pairing
	used := make([]bool, len(order))
	var place func() bool
	place = func() bool {
		first := -1
		for i := range order {
			if !used[i] {
				first = i
				break
			}
		}
		if first < 0 {
			return true
		}
		used[first] = true
		for j := first + 1; j < len(order); j++ {
			if used[j] || met[[2]string{order[first], order[j]}] {
				continue
			}
			used[j] = true
			pairs = append(pairs, Pairing{order[first], order[j]})
			if place() {
				return true
			}
			pairs = pairs[:len(pairs)-1]
			used[j] = false
		}
		used[first] = false
		return false
	}
	if !place() {
		return nil, "", fmt.Errorf("the %d teams cannot all be paired without a rematch", len(order))
	}
	return pairs, bye, nil
}
