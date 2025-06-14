package score_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/score"
)

func TestPlaces(t *testing.T) {
	cases := map[string][]float64{
		"":             nil,
		"1":            {50},
		"1 2 3":        {60, 55, 40},
		"1= 1= 3":      {60, 60, 40},
		"1 2= 2= 2= 5": {70, 60, 60, 60, 10},
		"1= 1=":        {0, 0},
	}
	for want, values := range cases {
		if got := strings.Join(score.Places(values), " "); got != want {
			t.Errorf("Places(%v) = %q, want %q", values, got, want)
		}
	}
}
