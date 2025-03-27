package dds_test

import (
	"errors"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/dds"
)

func position(t *testing.T, deal string, strain contract.Strain, leader bridge.Seat, trick ...string) dds.Position {
	t.Helper()
	d, err := bridge.ParseDeal(deal)
	if err != nil {
		t.Fatal(err)
	}
	p := dds.Position{Hands: d, Strain: strain, Leader: leader}
	for _, s := range trick {
		c, err := bridge.ParseCard(s)
		if err != nil {
			t.Fatal(err)
		}
		p.Trick = append(p.Trick, c)
	}
	return p
}

func solve(t *testing.T, p dds.Position) dds.Result {
	t.Helper()
	r, err := dds.Solve(p, dds.Options{})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestTopCardsCashInNoTrumps(t *testing.T) {
	// North has the top three spades and leads: three tricks.
	p := position(t, "N:AKQ... JT9... 876... 543...", contract.NoTrump, bridge.North)
	if r := solve(t, p); r.NS != 3 || r.EW != 0 {
		t.Errorf("%+v", r)
	}
}

func TestTrumpsRuff(t *testing.T) {
	// West is void in hearts and ruffs North's winners in spades.
	p := position(t, "N:.AKQ.. .JT9.. .876.. 432...", contract.Spades, bridge.North)
	if r := solve(t, p); r.NS != 0 || r.EW != 3 {
		t.Errorf("in spades %+v", r)
	}
	p.Strain = contract.NoTrump
	if r := solve(t, p); r.NS != 3 {
		t.Errorf("in no trumps %+v", r)
	}
}

func TestASimpleFinesse(t *testing.T) {
	// South leads towards North's AQ. With the king on South's left, two tricks; with it on
	// the right, only one.
	onside := position(t, "N:AQ.2.. 76.5.. 54.4.. K3.3..", contract.NoTrump, bridge.South)
	if r := solve(t, onside); r.NS != 2 {
		t.Errorf("king onside: %+v", r)
	}
	offside := position(t, "N:AQ.2.. K3.3.. 54.4.. 76.5..", contract.NoTrump, bridge.South)
	if r := solve(t, offside); r.NS != 1 {
		t.Errorf("king offside: %+v", r)
	}
}

func TestASimpleSqueeze(t *testing.T) {
	// South cashes the club ace and West, guarding spades with KQ and hearts with the king,
	// has to let one guard go. Leading a spade first takes only one trick.
	p := position(t, "N:A2.4.. ..432. 3.Q..A KQ.K..", contract.NoTrump, bridge.South)
	if r := solve(t, p); r.NS != 3 {
		t.Errorf("squeeze %+v", r)
	}
	// With East holding the heart king instead, there is no squeeze.
	p = position(t, "N:A2.4.. .K.43. 3.Q..A KQ..2.", contract.NoTrump, bridge.South)
	if r := solve(t, p); r.NS != 2 {
		t.Errorf("no squeeze %+v", r)
	}
}

func TestATrickInProgress(t *testing.T) {
	// West led the spade jack and North covered with the queen. East covers with the king,
	// so each side takes one of the two tricks left.
	p := position(t, "N:A... K2... 76... 3...", contract.NoTrump, bridge.West, "SJ", "SQ")
	if r := solve(t, p); r.NS != 1 || r.EW != 1 {
		t.Errorf("%+v", r)
	}
}

func TestBadPositions(t *testing.T) {
	cases := []struct {
		p    dds.Position
		want string
	}{
		{position(t, "N:AK... Q... J... T...", contract.NoTrump, bridge.North), "same number of cards"},
		{position(t, "N:A... K... Q... J...", contract.NoTrump, bridge.North, "SA"), "played and still held"},
		{position(t, "N:A... K... Q... J...", contract.NoTrump, bridge.North, "S2", "S3", "S4", "S5"), "at most three"},
		{position(t, "N:A.2.. KQ.3.. 54.4.. T.5..", contract.NoTrump, bridge.West, "HJ", "S9"), "North did not follow suit"},
	}
	for _, c := range cases {
		if _, err := dds.Solve(c.p, dds.Options{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%v, want %q", err, c.want)
		}
	}
	twice := position(t, "N:A... K... Q... J...", contract.NoTrump, bridge.North)
	twice.Hands[bridge.East] = twice.Hands[bridge.North]
	if _, err := dds.Solve(twice, dds.Options{}); err == nil || !strings.Contains(err.Error(), "in two hands") {
		t.Errorf("%v", err)
	}
}

func TestNodeLimit(t *testing.T) {
	p := position(t, "N:AQ.2.. K3.3.. 54.4.. 76.5..", contract.NoTrump, bridge.South)
	_, err := dds.Solve(p, dds.Options{MaxNodes: 3})
	if !errors.Is(err, dds.ErrTooHard) {
		t.Errorf("%v", err)
	}
}

func TestWholeDealsWithEachHandOneSuit(t *testing.T) {
	p := position(t, "N:AKQJT98765432... .AKQJT98765432.. ..AKQJT98765432. ...AKQJT98765432", contract.NoTrump, bridge.East)
	if r := solve(t, p); r.EW != 13 {
		t.Errorf("East cashes thirteen hearts: %+v", r)
	}
	p.Leader = bridge.North
	if r := solve(t, p); r.NS != 13 {
		t.Errorf("North cashes thirteen spades: %+v", r)
	}
	p.Strain = contract.Clubs
	if r := solve(t, p); r.NS != 0 || r.EW != 13 {
		t.Errorf("in clubs West ruffs everything: %+v", r)
	}
}

func TestEightCardEndingsStayCheap(t *testing.T) {
	rng := rand.New(rand.NewPCG(8, 8))
	for i := 0; i < 10; i++ {
		d := ending(rng, 8)
		_, err := dds.Solve(dds.Position{Hands: d, Strain: contract.Strains[i%5], Leader: bridge.Seat(i % 4)}, dds.Options{MaxNodes: 400_000})
		if err != nil {
			t.Fatalf("ending %d: %v", i, err)
		}
	}
}
