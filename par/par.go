// Package par finds the par result of a deal: the contract both sides would reach if each
// knew the double dummy result and bid to make the most of it, the one side bidding as high
// as pays and the other sacrificing where going down doubled costs less than letting the
// contract stand.
package par

import (
	"fmt"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/dds"
)

// Result is the par contract and its score to North and South.
type Result struct {
	Score     int
	Contract  contract.Contract // Passed when nobody can bid with profit
	Declarers []bridge.Seat     // every member of the side who takes as many tricks
	Tricks    int
}

// String writes the result as hand records do: "NS 420 4S by N" or "EW 500 5DX by NS",
// with the side that scores first.
func (r Result) String() string {
	if r.Contract.Passed {
		return "0 passed out"
	}
	side := "NS"
	score := r.Score
	if score < 0 {
		side, score = "EW", -score
	}
	var who strings.Builder
	for _, s := range r.Declarers {
		who.WriteString(s.String())
	}
	return fmt.Sprintf("%s %d %s by %s", side, score, r.Contract.Short(), who.String())
}

// bid is one of the 35 contracts in bidding order: 1C is 0 and 7NT is 34.
func bid(i int) (level int, strain contract.Strain) {
	return i/5 + 1, contract.Strains[i%5]
}

type game struct {
	table  dds.Table
	vul    bridge.Vulnerability
	scores [2][35]int // NS score if this side ends in this contract, doubled when it fails
	memo   map[[2]int]int
}

// Of finds par for a deal's double dummy table. The dealer's side has the first chance to
// bid, which decides par when both sides can make the same contract.
func Of(t dds.Table, v bridge.Vulnerability, dealer bridge.Seat) Result {
	g := &game{table: t, vul: v, memo: map[[2]int]int{}}
	for side := bridge.NS; side <= bridge.EW; side++ {
		for i := 0; i < 35; i++ {
			g.scores[side][i] = g.score(side, i)
		}
	}
	first, second := dealer.Side(), dealer.Side().Other()
	// If the dealer's side passes, the other side passes it out or opens.
	value, at, by := 0, -1, second
	for i := 0; i < 35; i++ {
		if v := g.after(i, second); better(second, v, value) {
			value, at = v, i
		}
	}
	// The dealer's side opens only where that does better than passing.
	for i := 0; i < 35; i++ {
		if v := g.after(i, first); better(first, v, value) {
			value, at, by = v, i, first
		}
	}
	if at < 0 {
		return Result{Contract: contract.PassedOut}
	}
	i, side := g.final(at, by)
	return g.result(i, side, value)
}

// better reports whether a is better than b for a side, the scores being North and South's.
func better(side bridge.Side, a, b int) bool {
	if side == bridge.NS {
		return a > b
	}
	return a < b
}

// score is North and South's score when a side plays contract i: undoubled when it makes,
// doubled when it goes down, from the side's better declarer.
func (g *game) score(side bridge.Side, i int) int {
	level, strain := bid(i)
	declarer, tricks := g.table.Best(side, strain)
	c := contract.Contract{Level: level, Strain: strain, Declarer: declarer}
	if tricks < c.Tricks() {
		c.Doubling = contract.Doubled
	}
	return contract.NSScore(c, g.vul, tricks)
}

// after is the value of the auction once a side has bid contract i: the other side passes
// and lets it stand, or bids higher.
func (g *game) after(i int, by bridge.Side) int {
	k := [2]int{i, int(by)}
	if v, ok := g.memo[k]; ok {
		return v
	}
	other := by.Other()
	v := g.scores[by][i]
	for j := i + 1; j < 35; j++ {
		if w := g.after(j, other); better(other, w, v) {
			v = w
		}
	}
	g.memo[k] = v
	return v
}

// final follows the best line from a bid to the contract the auction ends in.
func (g *game) final(i int, by bridge.Side) (int, bridge.Side) {
	for {
		other := by.Other()
		stand := g.scores[by][i]
		target := g.after(i, by)
		if target == stand {
			return i, by
		}
		next := -1
		for j := i + 1; j < 35; j++ {
			if g.after(j, other) == target {
				next = j
				break
			}
		}
		i, by = next, other
	}
}

func (g *game) result(i int, side bridge.Side, ns int) Result {
	level, strain := bid(i)
	_, tricks := g.table.Best(side, strain)
	c := contract.Contract{Level: level, Strain: strain}
	if tricks < level+6 {
		c.Doubling = contract.Doubled
	}
	r := Result{Score: ns, Tricks: tricks}
	for _, seat := range side.Seats() {
		if g.table.Tricks(seat, strain) == tricks {
			r.Declarers = append(r.Declarers, seat)
		}
	}
	c.Declarer = r.Declarers[0]
	r.Contract = c
	return r
}
