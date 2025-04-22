package score

import (
	"math"
	"sort"

	"github.com/craftbyte-dev/howellworks/imps"
	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/travel"
)

// Method is how a pairs event scored at IMPs compares each result.
type Method int

// The two ways of scoring pairs at IMPs.
const (
	// CrossIMPs compares each result with every other and averages the IMPs.
	CrossIMPs Method = iota
	// Butler compares each result with a datum: the mean of the other results with the
	// highest and lowest left out, rounded to the nearest ten.
	Butler
)

// IMPBoard is one board scored at IMPs.
type IMPBoard struct {
	Number  int
	Datum   int // the Butler datum; zero for cross IMPs
	Results []IMPScored
}

// IMPScored is one result with the IMPs each side earned.
type IMPScored struct {
	travel.Result
	NSIMPs, EWIMPs float64
}

// adjustedIMPs gives an artificial score three IMPs for every ten per cent above or below
// average, so that A60/40 is plus three to one side and minus three to the other.
func adjustedIMPs(pct int) float64 { return float64(pct-50) * 0.3 }

// ScoreIMPs scores one board by the method given.
func ScoreIMPs(number int, results []travel.Result, m Method) IMPBoard {
	b := IMPBoard{Number: number}
	var played []int
	for _, r := range results {
		if r.Adjusted == nil {
			played = append(played, r.Score)
		}
	}
	if m == Butler {
		b.Datum = Datum(played)
	}
	for _, r := range results {
		s := IMPScored{Result: r}
		switch {
		case r.Adjusted != nil:
			s.NSIMPs, s.EWIMPs = adjustedIMPs(r.Adjusted.NS), adjustedIMPs(r.Adjusted.EW)
		case m == Butler:
			s.NSIMPs = float64(imps.FromDifference(r.Score - b.Datum))
			s.EWIMPs = -s.NSIMPs
		default:
			total, n := 0, 0
			for _, other := range played {
				total += imps.FromDifference(r.Score - other)
				n++
			}
			if n > 1 {
				// The result was compared with itself once, for nothing.
				s.NSIMPs = round2(float64(total) / float64(n-1))
			}
			s.EWIMPs = -s.NSIMPs
		}
		b.Results = append(b.Results, s)
	}
	return b
}

// Datum is the Butler datum of a board's scores: their mean, with the highest and the lowest
// left out when there are five or more, rounded to the nearest ten.
func Datum(scores []int) int {
	if len(scores) == 0 {
		return 0
	}
	s := append([]int(nil), scores...)
	sort.Ints(s)
	if len(s) >= 5 {
		s = s[1 : len(s)-1]
	}
	total := 0
	for _, v := range s {
		total += v
	}
	return 10 * int(math.Round(float64(total)/float64(len(s))/10))
}

// IMPSession is a session scored at IMPs.
type IMPSession struct {
	Boards []IMPBoard
	Fields map[movement.Line][]Standing // MP holds each pair's IMPs
}

// ScoreSessionIMPs scores every board at IMPs and totals each pair, ranked by total.
func ScoreSessionIMPs(results []travel.Result, m Method) IMPSession {
	byBoard := travel.ByBoard(results)
	numbers := make([]int, 0, len(byBoard))
	for n := range byBoard {
		numbers = append(numbers, n)
	}
	sort.Ints(numbers)
	s := IMPSession{Fields: map[movement.Line][]Standing{}}
	totals := map[movement.Pair]*Standing{}
	add := func(p movement.Pair, v float64) {
		if totals[p] == nil {
			totals[p] = &Standing{Pair: p}
		}
		totals[p].MP += v
		totals[p].Boards++
	}
	for _, n := range numbers {
		b := ScoreIMPs(n, byBoard[n], m)
		s.Boards = append(s.Boards, b)
		for _, r := range b.Results {
			add(r.NS, r.NSIMPs)
			add(r.EW, r.EWIMPs)
		}
	}
	for _, st := range totals {
		st.MP = round2(st.MP)
		st.Percent = st.MP // ranked on the IMP total
		s.Fields[st.Pair.Line] = append(s.Fields[st.Pair.Line], *st)
	}
	for line, field := range s.Fields {
		rank(field)
		s.Fields[line] = field
	}
	return s
}
