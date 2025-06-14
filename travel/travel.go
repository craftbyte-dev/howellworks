// Package travel reads the travellers of a session: one line for each time a board was
// played, with the pairs, the contract and the result.
package travel

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/movement"
)

// Adjusted is an artificial score given by the director, as a percentage to each side.
type Adjusted struct {
	NS, EW int
}

// String writes the artificial score as a traveller does: "A60/40".
func (a Adjusted) String() string {
	return "A" + strconv.Itoa(a.NS) + "/" + strconv.Itoa(a.EW)
}

// Result is one line of a traveller.
type Result struct {
	Board    int
	NS, EW   movement.Pair
	Contract contract.Contract
	Lead     *bridge.Card
	Tricks   int
	Score    int // to North and South
	Adjusted *Adjusted
	Line     int
}

// Error is a problem on one line of a traveller file.
type Error struct {
	Line int
	Msg  string
}

func (e *Error) Error() string { return fmt.Sprintf("line %d: %s", e.Line, e.Msg) }

// Read parses a traveller file. Each line is
//
//	board ns ew contract declarer lead result [score]
//
// as in "7 3 5 4S N HK +1 450". A passed board is "7 3 5 pass", and an artificial score is
// "7 3 5 A60/40", the percentages to north south and east west. The lead may be "-" when
// it was not written down, and the score, when given, must be the one the contract and
// result earn. Blank lines and lines starting with # are skipped. In a Mitchell the two
// pair numbers belong to the north south and east west fields; otherwise to one field.
func Read(r io.Reader, mitchell bool) ([]Result, error) {
	sc := bufio.NewScanner(r)
	var out []Result
	n := 0
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		res, err := parseLine(strings.Fields(line), mitchell)
		if err != nil {
			return nil, &Error{Line: n, Msg: err.Error()}
		}
		res.Line = n
		out = append(out, res)
	}
	return out, sc.Err()
}

func parseLine(f []string, mitchell bool) (Result, error) {
	if len(f) < 4 {
		return Result{}, fmt.Errorf("want a board, two pairs and a result, got %d fields", len(f))
	}
	var res Result
	board, err := strconv.Atoi(f[0])
	if err != nil || board < 1 {
		return Result{}, fmt.Errorf("board %q is not a number from 1 up", f[0])
	}
	res.Board = board
	nsLine, ewLine := movement.Single, movement.Single
	if mitchell {
		nsLine, ewLine = movement.NSLine, movement.EWLine
	}
	for i, line := range []movement.Line{nsLine, ewLine} {
		p, err := parsePair(f[1+i], line, mitchell)
		if err != nil {
			return Result{}, err
		}
		if i == 0 {
			res.NS = p
		} else {
			res.EW = p
		}
	}
	if !mitchell && res.NS == res.EW {
		return Result{}, fmt.Errorf("pair %d cannot play against itself", res.NS.Number)
	}
	rest := f[3:]
	if t := rest[0]; len(t) > 1 && (t[0] == 'A' || t[0] == 'a') && t[1] >= '0' && t[1] <= '9' {
		adj, err := parseAdjusted(rest[0])
		if err != nil {
			return Result{}, err
		}
		if len(rest) > 1 {
			return Result{}, fmt.Errorf("nothing may follow an artificial score")
		}
		res.Adjusted = &adj
		return res, nil
	}
	c, err := contract.Parse(rest[0])
	if err == nil && c.Passed {
		res.Contract = c
		if len(rest) > 1 && rest[1] != "0" {
			return Result{}, fmt.Errorf("a passed board scores 0, not %s", rest[1])
		}
		return res, nil
	}
	if len(rest) < 4 {
		return Result{}, fmt.Errorf("want contract, declarer, lead and result")
	}
	c, err = contract.Parse(rest[0] + " " + rest[1])
	if err != nil {
		return Result{}, err
	}
	res.Contract = c
	if rest[2] != "-" {
		lead, err := bridge.ParseCard(rest[2])
		if err != nil {
			return Result{}, fmt.Errorf("lead: %v", err)
		}
		res.Lead = &lead
	}
	tricks, err := contract.ParseResult(rest[3], c)
	if err != nil {
		return Result{}, err
	}
	res.Tricks = tricks
	res.Score = contract.NSScore(c, bridge.VulnerabilityOf(board), tricks)
	if len(rest) > 4 {
		given, err := strconv.Atoi(rest[4])
		if err != nil {
			return Result{}, fmt.Errorf("score %q is not a number", rest[4])
		}
		if given != res.Score {
			return Result{}, fmt.Errorf("board %d, %s %s scores %d to north south, not %d",
				board, c, contract.Result(c, tricks), res.Score, given)
		}
	}
	if len(rest) > 5 {
		return Result{}, fmt.Errorf("%d fields after the score", len(rest)-5)
	}
	return res, nil
}

// parsePair reads a pair number, in the field its column gives unless it names its own
// field, as an east west pair sitting north south after an arrow switch is written "3EW".
func parsePair(tok string, line movement.Line, mitchell bool) (movement.Pair, error) {
	if num, err := strconv.Atoi(tok); err == nil && num >= 1 {
		return movement.Pair{Line: line, Number: num}, nil
	}
	p, err := movement.ParsePair(tok)
	if err != nil || p.Line == movement.Single || !mitchell {
		return movement.Pair{}, fmt.Errorf("pair %q is not a number from 1 up", tok)
	}
	return p, nil
}

func parseAdjusted(s string) (Adjusted, error) {
	a, b, _ := strings.Cut(s[1:], "/")
	ns, err1 := strconv.Atoi(a)
	ew, err2 := strconv.Atoi(b)
	if err1 != nil || err2 != nil || ns < 0 || ns > 100 || ew < 0 || ew > 100 {
		return Adjusted{}, fmt.Errorf("artificial score %q: want A and two percentages, as A60/40", s)
	}
	return Adjusted{NS: ns, EW: ew}, nil
}

// ByBoard groups results by board number.
func ByBoard(results []Result) map[int][]Result {
	out := map[int][]Result{}
	for _, r := range results {
		out[r.Board] = append(out[r.Board], r)
	}
	return out
}
