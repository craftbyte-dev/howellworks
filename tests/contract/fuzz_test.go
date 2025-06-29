package contract_test

import (
	"testing"

	"github.com/craftbyte-dev/howellworks/contract"
)

// FuzzParse checks that any contract the parser accepts prints as one it reads back the
// same, and scores without going outside the possible range.
func FuzzParse(f *testing.F) {
	for _, s := range []string{"4S N", "3NTxS", "6HXX by West", "pass", "7nt e", "1CR S"} {
		f.Add(s, 9)
	}
	f.Fuzz(func(t *testing.T, text string, tricks int) {
		c, err := contract.Parse(text)
		if err != nil {
			return
		}
		back, err := contract.Parse(c.String())
		if err != nil || back != c {
			t.Fatalf("%q parsed as %v, which reads back as %v (%v)", text, c, back, err)
		}
		tricks = ((tricks % 14) + 14) % 14
		if s := contract.Score(c, tricks%2 == 0, tricks); s > 2980 || s < -7600 {
			t.Fatalf("%v with %d tricks scores %d", c, tricks, s)
		}
	})
}
