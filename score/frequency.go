package score

import "sort"

// Frequency is one score on a board, how many times it was scored and what it earned.
type Frequency struct {
	Score  int // to north south
	Count  int
	NSMP   float64
	EWMP   float64
	Titles []string // the contracts that scored it, most common first
}

// Frequencies lists a board's scores from the north south side, best first, as a frequency
// table shows them: each score once, with how many tables reached it, the matchpoints it
// earned each way and the contracts behind it. Artificial scores are left out.
func Frequencies(b Board) []Frequency {
	byScore := map[int]*Frequency{}
	contracts := map[int]map[string]int{}
	for _, r := range b.Results {
		if r.Adjusted != nil {
			continue
		}
		f := byScore[r.Score]
		if f == nil {
			f = &Frequency{Score: r.Score, NSMP: r.NSMP, EWMP: r.EWMP}
			byScore[r.Score] = f
			contracts[r.Score] = map[string]int{}
		}
		f.Count++
		title := "Pass"
		if !r.Contract.Passed {
			title = r.Contract.Short() + " " + r.Contract.Declarer.String()
		}
		contracts[r.Score][title]++
	}
	out := make([]Frequency, 0, len(byScore))
	for score, f := range byScore {
		counts := contracts[score]
		for t := range counts {
			f.Titles = append(f.Titles, t)
		}
		sort.Slice(f.Titles, func(i, j int) bool {
			a, b := f.Titles[i], f.Titles[j]
			if counts[a] != counts[b] {
				return counts[a] > counts[b]
			}
			return a < b
		})
		out = append(out, *f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Score > out[j].Score })
	return out
}

// Popular is the contract reached most often on a board, and how many times; ties go to
// the one that sorts first.
func Popular(b Board) (string, int) {
	counts := map[string]int{}
	for _, r := range b.Results {
		if r.Adjusted != nil {
			continue
		}
		title := "Pass"
		if !r.Contract.Passed {
			title = r.Contract.Short() + " " + r.Contract.Declarer.String()
		}
		counts[title]++
	}
	best, n := "", 0
	for t, c := range counts {
		if c > n || c == n && t < best {
			best, n = t, c
		}
	}
	return best, n
}
