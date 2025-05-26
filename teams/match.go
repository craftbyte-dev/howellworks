// Package teams scores teams of four: a match board by board from its two rooms, victory
// points, and the Swiss draw that pairs teams round by round.
package teams

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/imps"
)

// Room is the result at one table: the contract and the tricks taken.
type Room struct {
	Contract contract.Contract
	Tricks   int
	Score    int // to North and South
}

// Board is one board of a match. The home team sits north south in the open room and east
// west in the closed room, so its net score is the open room's north south score less the
// closed room's.
type Board struct {
	Number       int
	Open, Closed Room
	Net          int // to the home team
	IMPs         int // to the home team
}

// Match is a match scored.
type Match struct {
	Home, Away string
	Boards     []Board
	For        int // IMPs won by the home team
	Against    int
}

// Margin is the home team's lead in IMPs.
func (m Match) Margin() int { return m.For - m.Against }

// VictoryPoints is each team's share of the twenty, home team first.
func (m Match) VictoryPoints() (home, away float64, err error) {
	w, l, err := imps.VictoryPoints(m.Margin(), len(m.Boards))
	if m.Margin() < 0 {
		return l, w, err
	}
	return w, l, err
}

// ReadMatch reads a match's results, a board to a line with the two rooms separated by a
// bar, as in "7 4S N = | 4S N -1" or "8 pass | 1NT S +1". Blank lines and lines starting
// with # are skipped.
func ReadMatch(r io.Reader) ([]Board, error) {
	sc := bufio.NewScanner(r)
	var out []Board
	n := 0
	seen := map[int]int{}
	for sc.Scan() {
		n++
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		b, err := parseBoard(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %v", n, err)
		}
		if first, ok := seen[b.Number]; ok {
			return nil, fmt.Errorf("line %d: board %d already given on line %d", n, b.Number, first)
		}
		seen[b.Number] = n
		out = append(out, b)
	}
	return out, sc.Err()
}

func parseBoard(line string) (Board, error) {
	num, rest, _ := strings.Cut(line, " ")
	board, err := strconv.Atoi(num)
	if err != nil || board < 1 {
		return Board{}, fmt.Errorf("board %q is not a number from 1 up", num)
	}
	open, closed, ok := strings.Cut(rest, "|")
	if !ok {
		return Board{}, fmt.Errorf("want the two rooms separated by |")
	}
	b := Board{Number: board}
	vul := bridge.VulnerabilityOf(board)
	for i, text := range []string{open, closed} {
		room, err := parseRoom(strings.Fields(text), vul)
		if err != nil {
			return Board{}, fmt.Errorf("%s room: %v", []string{"open", "closed"}[i], err)
		}
		if i == 0 {
			b.Open = room
		} else {
			b.Closed = room
		}
	}
	b.Net = b.Open.Score - b.Closed.Score
	b.IMPs = imps.FromDifference(b.Net)
	return b, nil
}

func parseRoom(f []string, vul bridge.Vulnerability) (Room, error) {
	if len(f) == 1 {
		c, err := contract.Parse(f[0])
		if err != nil || !c.Passed {
			return Room{}, fmt.Errorf("want a contract, a declarer and a result, or pass")
		}
		return Room{Contract: c}, nil
	}
	if len(f) != 3 {
		return Room{}, fmt.Errorf("want a contract, a declarer and a result, or pass")
	}
	c, err := contract.Parse(f[0] + " " + f[1])
	if err != nil {
		return Room{}, err
	}
	tricks, err := contract.ParseResult(f[2], c)
	if err != nil {
		return Room{}, err
	}
	return Room{Contract: c, Tricks: tricks, Score: contract.NSScore(c, vul, tricks)}, nil
}

// Score totals a match's boards.
func Score(home, away string, boards []Board) Match {
	m := Match{Home: home, Away: away, Boards: boards}
	for _, b := range boards {
		if b.IMPs > 0 {
			m.For += b.IMPs
		} else {
			m.Against -= b.IMPs
		}
	}
	return m
}
