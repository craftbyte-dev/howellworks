package bridge_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
)

// The deal of board 1 in many a club's first session: each hand a complete suit.
const sorted = "N:AKQJT98765432... .AKQJT98765432.. ..AKQJT98765432. ...AKQJT98765432"

func TestParseHandInDotNotation(t *testing.T) {
	h, err := bridge.ParseHand("AKQ2.J109.-.876543")
	if err != nil {
		t.Fatal(err)
	}
	if h.Len() != 13 || h.SuitLen(bridge.Diamonds) != 0 || h.SuitLen(bridge.Clubs) != 6 {
		t.Errorf("lengths %d %d %d", h.Len(), h.SuitLen(bridge.Diamonds), h.SuitLen(bridge.Clubs))
	}
	if got := h.String(); got != "AKQ2.JT9..876543" {
		t.Errorf("String %q", got)
	}
}

func TestParseHandRefusesWhatIsNotAHand(t *testing.T) {
	for in, want := range map[string]string{
		"AKQ.JT9.876":       "four suits",
		"AKQ.JT9.876.54X":   "not a rank in clubs",
		"AKQA.JT9.876.5432": "SA twice",
	} {
		_, err := bridge.ParseHand(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParseHand(%q) = %v, want %q", in, err, want)
		}
	}
}

func TestParseDealRoundTrips(t *testing.T) {
	d, err := bridge.ParseDeal(sorted)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Validate(); err != nil {
		t.Fatal(err)
	}
	if d[bridge.East].SuitLen(bridge.Hearts) != 13 || d[bridge.West].SuitLen(bridge.Clubs) != 13 {
		t.Error("hands went to the wrong seats")
	}
	if got := d.String(bridge.North); got != sorted {
		t.Errorf("String\n got %s\nwant %s", got, sorted)
	}
	if got := d.String(bridge.South); !strings.HasPrefix(got, "S:..AKQJT98765432. ") {
		t.Errorf("from South %s", got)
	}
}

func TestParseDealFromAnotherSeatAndWithAHandUnknown(t *testing.T) {
	d, err := bridge.ParseDeal("E:AK... - .AK.. ..AK.")
	if err != nil {
		t.Fatal(err)
	}
	if d[bridge.East].Len() != 2 || !d[bridge.South].Empty() || d[bridge.West].SuitLen(bridge.Hearts) != 2 {
		t.Error("seats are wrong")
	}
	if d[bridge.North].SuitLen(bridge.Diamonds) != 2 {
		t.Error("North should hold the diamonds")
	}
	if err := d.Validate(); err == nil {
		t.Error("a partial deal validated")
	}
	if got := d.String(bridge.North); got != "N:..AK. AK... - .AK.." {
		t.Errorf("String %s", got)
	}
	seat, ok := d.Owner(bridge.Card{Suit: bridge.Clubs, Rank: bridge.Ace})
	if ok {
		t.Errorf("an undealt card is held by %v", seat)
	}
	seat, ok = d.Owner(bridge.Card{Suit: bridge.Hearts, Rank: bridge.King})
	if !ok || seat != bridge.West {
		t.Errorf("HK held by %v %v", seat, ok)
	}
}

func TestParseDealRefusals(t *testing.T) {
	for in, want := range map[string]string{
		"AKQ... - - -":              "colon",
		"X:AKQ... - - -":            "not a seat",
		"N:AKQ... - -":              "four hands",
		"N:AKQ... AKQ... - -":       "dealt to two hands",
		"N:AKQ.. - - -":             "four suits",
		"N:AKQJT98765432.A.. - - -": "more than 13",
	} {
		_, err := bridge.ParseDeal(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("ParseDeal(%q) = %v, want %q", in, err, want)
		}
	}
}

func TestSuitNames(t *testing.T) {
	if bridge.Clubs.Name() != "clubs" || bridge.Spades.Name() != "spades" || bridge.Suit(5).Name() != "Suit(5)" {
		t.Error("suit names are wrong")
	}
	if bridge.Diamonds.Name() != "diamonds" || bridge.Hearts.Name() != "hearts" {
		t.Error("red suit names are wrong")
	}
}
