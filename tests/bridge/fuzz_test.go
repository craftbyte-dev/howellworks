package bridge_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
)

// FuzzParseDeal checks that any deal the parser accepts writes out and reads back the
// same from whichever seat it is written.
func FuzzParseDeal(f *testing.F) {
	f.Add(sorted)
	f.Add("E:AK... - .AK.. ..AK.")
	f.Add("N:AQ93.KJ4.T87.Q52 - - -")
	f.Fuzz(func(t *testing.T, text string) {
		d, err := bridge.ParseDeal(text)
		if err != nil {
			return
		}
		for _, seat := range bridge.Seats {
			back, err := bridge.ParseDeal(d.String(seat))
			if err != nil || back != d {
				t.Fatalf("%q from %v came back as %v (%v)", text, seat, back, err)
			}
		}
	})
}
