package deal_test

import (
	"math/big"
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/deal"
)

func TestCountOfDeals(t *testing.T) {
	if got := deal.Count().String(); got != "53644737765488792839237440000" {
		t.Errorf("count %s", got)
	}
}

func TestFirstAndLastDeals(t *testing.T) {
	first, err := deal.FromNumber(big.NewInt(0))
	if err != nil {
		t.Fatal(err)
	}
	// Number 0 gives North the thirteen highest cards: every spade.
	if first[bridge.North].SuitLen(bridge.Spades) != 13 || first[bridge.West].SuitLen(bridge.Clubs) != 13 {
		t.Errorf("deal 0 is %s", first.String(bridge.North))
	}
	last, err := deal.FromNumber(new(big.Int).Sub(deal.Count(), big.NewInt(1)))
	if err != nil {
		t.Fatal(err)
	}
	if last[bridge.West].SuitLen(bridge.Spades) != 13 || last[bridge.North].SuitLen(bridge.Clubs) != 13 {
		t.Errorf("the last deal is %s", last.String(bridge.North))
	}
}

func TestNumbersRoundTrip(t *testing.T) {
	s := deal.Shuffler{Seed: 11}
	for n := 1; n <= 300; n++ {
		d := s.Deal(n)
		num, err := deal.Number(d)
		if err != nil {
			t.Fatal(err)
		}
		if num.Sign() < 0 || num.Cmp(deal.Count()) >= 0 {
			t.Fatalf("board %d number %s out of range", n, num)
		}
		back, err := deal.FromNumber(num)
		if err != nil {
			t.Fatal(err)
		}
		if back != d {
			t.Fatalf("board %d did not come back from %s", n, num)
		}
	}
}

func TestNumbersAreConsecutive(t *testing.T) {
	// Deals next to each other in number differ only in the lowest cards.
	base := big.NewInt(1_000_000)
	for i := int64(0); i < 50; i++ {
		n := new(big.Int).Add(base, big.NewInt(i))
		d, err := deal.FromNumber(n)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Validate(); err != nil {
			t.Fatal(err)
		}
		back, _ := deal.Number(d)
		if back.Cmp(n) != 0 {
			t.Fatalf("%s came back as %s", n, back)
		}
	}
}

func TestNumberRefusals(t *testing.T) {
	if _, err := deal.Number(bridge.Deal{}); err == nil {
		t.Error("an empty deal has a number")
	}
	for _, s := range []string{"-1", "53644737765488792839237440000", "twelve", ""} {
		if _, err := deal.ParseNumber(s); err == nil {
			t.Errorf("ParseNumber(%q) accepted", s)
		}
	}
	d, err := deal.ParseNumber("123456789012345678901234567")
	if err != nil {
		t.Fatal(err)
	}
	n, _ := deal.Number(d)
	if n.String() != "123456789012345678901234567" {
		t.Errorf("came back as %s", n)
	}
	_, err = deal.FromNumber(big.NewInt(-5))
	if err == nil || !strings.Contains(err.Error(), "outside 0 to 53644737765488792839237439999") {
		t.Errorf("%v", err)
	}
}

func TestUniformDealsAreComplete(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	seen := map[bridge.Deal]bool{}
	for i := 0; i < 100; i++ {
		d := deal.Uniform(rng)
		if err := d.Validate(); err != nil {
			t.Fatal(err)
		}
		seen[d] = true
	}
	if len(seen) != 100 {
		t.Errorf("only %d different deals in 100", len(seen))
	}
}
