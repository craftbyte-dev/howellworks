package bridge_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
)

func card(t *testing.T, s string) bridge.Card {
	t.Helper()
	c, err := bridge.ParseCard(s)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestHandAddsAndRemovesCards(t *testing.T) {
	h := bridge.HandOf(card(t, "SA"), card(t, "SK"), card(t, "H2"), card(t, "SA"))
	if h.Len() != 3 {
		t.Fatalf("len %d, want 3", h.Len())
	}
	if !h.Has(card(t, "SK")) || h.Has(card(t, "SQ")) {
		t.Error("Has is wrong")
	}
	h = h.Without(card(t, "SK")).With(card(t, "C9"))
	if h.SuitLen(bridge.Spades) != 1 || h.SuitLen(bridge.Clubs) != 1 {
		t.Errorf("suit lengths %d %d", h.SuitLen(bridge.Spades), h.SuitLen(bridge.Clubs))
	}
	if h.Empty() || !(bridge.Hand{}).Empty() {
		t.Error("Empty is wrong")
	}
}

func TestHandCardsComeSpadesFirstHighestFirst(t *testing.T) {
	h := bridge.HandOf(card(t, "C2"), card(t, "SQ"), card(t, "D9"), card(t, "SA"), card(t, "HT"))
	var got string
	for _, c := range h.Cards() {
		got += c.String() + " "
	}
	if got != "SA SQ HT D9 C2 " {
		t.Errorf("cards %q", got)
	}
}

func TestHighestAndLowestInASuit(t *testing.T) {
	h := bridge.HandOf(card(t, "H2"), card(t, "HK"), card(t, "H7"))
	hi, ok := h.Highest(bridge.Hearts)
	if !ok || hi.Rank != bridge.King {
		t.Errorf("highest %v %v", hi, ok)
	}
	lo, ok := h.Lowest(bridge.Hearts)
	if !ok || lo.Rank != bridge.Two {
		t.Errorf("lowest %v %v", lo, ok)
	}
	if _, ok := h.Highest(bridge.Spades); ok {
		t.Error("a void has a highest card")
	}
	if _, ok := h.Lowest(bridge.Clubs); ok {
		t.Error("a void has a lowest card")
	}
	ace := bridge.HandOf(card(t, "DA"))
	if c, _ := ace.Highest(bridge.Diamonds); c.Rank != bridge.Ace {
		t.Errorf("highest of a singleton ace is %v", c)
	}
}

func TestUnionIntersectAndMasks(t *testing.T) {
	a := bridge.HandOf(card(t, "SA"), card(t, "SK"))
	b := bridge.HandOf(card(t, "SK"), card(t, "SQ"))
	if a.Union(b).Len() != 3 || a.Intersect(b).Len() != 1 {
		t.Error("union or intersection is wrong")
	}
	m := a.Mask(bridge.Spades)
	if m != 1<<14|1<<13 {
		t.Errorf("mask %b", m)
	}
	c := bridge.Hand{}.WithMask(bridge.Clubs, 0xffff)
	if c.SuitLen(bridge.Clubs) != 13 {
		t.Errorf("a full mask holds %d clubs, want 13", c.SuitLen(bridge.Clubs))
	}
	if got := c.Ranks(bridge.Clubs); len(got) != 13 || got[0] != bridge.Ace || got[12] != bridge.Two {
		t.Errorf("ranks %v", got)
	}
}
