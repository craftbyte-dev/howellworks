package dds_test

import (
	"math/rand/v2"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/dds"
	"github.com/craftbyte-dev/howellworks/play"
)

// reference is plain minimax over every legal card, with no pruning, no table and no
// grouping of touching cards: slow, but too simple to be wrong.
func reference(hands bridge.Deal, strain contract.Strain, leader bridge.Seat, trick []bridge.Card) int {
	player := bridge.Seat((int(leader) + len(trick)) % 4)
	h := hands[player]
	if h.Empty() {
		return 0
	}
	var legal []bridge.Card
	if len(trick) > 0 && h.SuitLen(trick[0].Suit) > 0 {
		for _, r := range h.Ranks(trick[0].Suit) {
			legal = append(legal, bridge.Card{Suit: trick[0].Suit, Rank: r})
		}
	} else {
		legal = h.Cards()
	}
	best := -1
	if player.Side() == bridge.EW {
		best = 99
	}
	for _, c := range legal {
		next := hands
		next[player] = h.Without(c)
		t := append(append([]bridge.Card{}, trick...), c)
		var v int
		if len(t) == 4 {
			w := play.Trick{Leader: leader, Cards: t}.Winner(strain)
			v = reference(next, strain, w, nil)
			if w.Side() == bridge.NS {
				v++
			}
		} else {
			v = reference(next, strain, leader, t)
		}
		if player.Side() == bridge.NS && v > best || player.Side() == bridge.EW && v < best {
			best = v
		}
	}
	return best
}

// ending deals n cards to each hand from a shuffled pack.
func ending(rng *rand.Rand, n int) bridge.Deal {
	pack := rng.Perm(52)
	var d bridge.Deal
	for i := 0; i < 4*n; i++ {
		seat := bridge.Seat(i % 4)
		d[seat] = d[seat].With(bridge.CardAt(pack[i]))
	}
	return d
}

func TestSolverAgreesWithPlainMinimax(t *testing.T) {
	rng := rand.New(rand.NewPCG(2025, 3))
	for i := 0; i < 300; i++ {
		n := 2 + i%3
		d := ending(rng, n)
		strain := contract.Strains[rng.IntN(5)]
		leader := bridge.Seat(rng.IntN(4))
		got, err := dds.Solve(dds.Position{Hands: d, Strain: strain, Leader: leader}, dds.Options{})
		if err != nil {
			t.Fatal(err)
		}
		want := reference(d, strain, leader, nil)
		if got.NS != want {
			t.Fatalf("%s in %s, %s to lead: solver %d, minimax %d", d.String(bridge.North), strain, leader.Name(), got.NS, want)
		}
	}
}

func TestSolverAgreesInTheMiddleOfATrick(t *testing.T) {
	rng := rand.New(rand.NewPCG(7, 7))
	checked := 0
	for checked < 100 {
		d := ending(rng, 4)
		leader := bridge.Seat(rng.IntN(4))
		lead := d[leader].Cards()[rng.IntN(4)]
		d[leader] = d[leader].Without(lead)
		trick := []bridge.Card{lead}
		next := leader.Next()
		follow := d[next].Cards()
		if d[next].SuitLen(lead.Suit) > 0 {
			follow = nil
			for _, r := range d[next].Ranks(lead.Suit) {
				follow = append(follow, bridge.Card{Suit: lead.Suit, Rank: r})
			}
		}
		second := follow[rng.IntN(len(follow))]
		d[next] = d[next].Without(second)
		trick = append(trick, second)
		strain := contract.Strains[rng.IntN(5)]
		got, err := dds.Solve(dds.Position{Hands: d, Strain: strain, Leader: leader, Trick: trick}, dds.Options{})
		if err != nil {
			t.Fatal(err)
		}
		if want := reference(d, strain, leader, trick); got.NS != want {
			t.Fatalf("solver %d, minimax %d", got.NS, want)
		}
		checked++
	}
}

func TestASmallTableStillGivesTheRightAnswer(t *testing.T) {
	rng := rand.New(rand.NewPCG(48, 48))
	for i := 0; i < 60; i++ {
		d := ending(rng, 4)
		strain := contract.Strains[i%5]
		leader := bridge.Seat(i % 4)
		got, err := dds.Solve(dds.Position{Hands: d, Strain: strain, Leader: leader}, dds.Options{MaxTable: 50})
		if err != nil {
			t.Fatal(err)
		}
		if want := reference(d, strain, leader, nil); got.NS != want {
			t.Fatalf("with 50 positions remembered: solver %d, minimax %d", got.NS, want)
		}
	}
}
