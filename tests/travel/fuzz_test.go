package travel_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/score"
	"github.com/craftbyte-dev/howellworks/travel"
)

// FuzzRead checks that whatever the traveller reader accepts can be scored, and that every
// matchpoint it gives lies between nothing and the top.
func FuzzRead(f *testing.F) {
	f.Add(travellers, true)
	f.Add("5 8 2 2H W C4 = -110", false)
	f.Add("1 2EW 1NS 1NT W - -1 100", true)
	f.Fuzz(func(t *testing.T, text string, mitchell bool) {
		rs, err := travel.Read(strings.NewReader(text), mitchell)
		if err != nil {
			return
		}
		s := score.Score(rs)
		for _, b := range s.Boards {
			for _, r := range b.Results {
				if r.NSMP < 0 || r.NSMP > b.Top+1e-9 || r.EWMP < 0 || r.EWMP > b.Top+1e-9 {
					t.Fatalf("board %d: %v and %v of a top of %v", b.Number, r.NSMP, r.EWMP, b.Top)
				}
			}
		}
	})
}
