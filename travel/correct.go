package travel

import (
	"fmt"

	"github.com/craftbyte-dev/howellworks/contract"
)

// Change is one correction applied: the result it replaced and the one it put in.
type Change struct {
	Was, Now Result
}

func (c Change) String() string {
	return fmt.Sprintf("board %d, %s against %s: %s now %s", c.Now.Board, c.Now.NS, c.Now.EW, describe(c.Was), describe(c.Now))
}

func describe(r Result) string {
	switch {
	case r.Adjusted != nil:
		return r.Adjusted.String()
	case r.Contract.Passed:
		return "passed out"
	}
	return r.Contract.String() + " " + contract.Result(r.Contract, r.Tricks)
}

// Correct applies a director's corrections to a session's results. Each correction is a
// traveller line for a board already scored, matched by board and pairs, and takes the
// place of the result recorded: a score keyed wrongly, or an artificial score awarded
// after a ruling. A correction with no result to replace, or two for the same result, is
// refused, since it most likely names the wrong board or pairs.
func Correct(results, corrections []Result) ([]Result, []Change, error) {
	type key struct {
		board  int
		ns, ew string
	}
	at := map[key]int{}
	for i, r := range results {
		at[key{r.Board, r.NS.String(), r.EW.String()}] = i
	}
	out := append([]Result(nil), results...)
	var changes []Change
	seen := map[key]int{}
	for _, c := range corrections {
		k := key{c.Board, c.NS.String(), c.EW.String()}
		if first, ok := seen[k]; ok {
			return nil, nil, fmt.Errorf("correction on line %d: board %d, %s against %s corrected again, first on line %d", c.Line, c.Board, c.NS, c.EW, first)
		}
		seen[k] = c.Line
		i, ok := at[k]
		if !ok {
			return nil, nil, fmt.Errorf("correction on line %d: no result for board %d, %s against %s", c.Line, c.Board, c.NS, c.EW)
		}
		changes = append(changes, Change{Was: out[i], Now: c})
		out[i] = c
	}
	return out, changes, nil
}
