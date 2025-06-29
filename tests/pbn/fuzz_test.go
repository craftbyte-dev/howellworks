package pbn_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/pbn"
)

// FuzzRead feeds the reader any text. Whatever it accepts must survive being written and
// read back, and asking a game for its board, auction or table must never panic.
func FuzzRead(f *testing.F) {
	f.Add(twoBoards)
	f.Add(played)
	f.Add("[Board \"1\"]\n[Auction \"N\"]\n1S Pass 2S Pass\n4S AP\n")
	f.Add("[Board \"1\"]\n[OptimumResultTable \"Declarer;Denomination\\2R;Result\\2R\"]\nN NT 9\n")
	f.Add("[Event \"a \\\"b\\\" \\\\\"]\n{ open\n")
	// A tag given twice in one game, which once read and wrote back as the first value.
	f.Add("[Board\"1\"]\n[0\"0\"]\n[Declarer\"0\"]\n[0\"1\"]")
	f.Fuzz(func(t *testing.T, text string) {
		games, err := pbn.Read(strings.NewReader(text))
		if err != nil {
			return
		}
		for _, g := range games {
			g.Board()
			g.Auction()
			g.Table()
		}
		var out strings.Builder
		if err := pbn.Write(&out, games); err != nil {
			t.Fatal(err)
		}
		back, err := pbn.Read(strings.NewReader(out.String()))
		if err != nil {
			t.Fatalf("written file does not read back: %v\n%s", err, out.String())
		}
		if len(back) != len(games) {
			t.Fatalf("%d games became %d", len(games), len(back))
		}
		for i, g := range games {
			for _, tag := range g.Tags {
				if got := back[i].Get(tag.Name); got != tag.Value && !strings.ContainsAny(tag.Value, "\n") {
					t.Fatalf("game %d tag %s: %q came back as %q", i, tag.Name, tag.Value, got)
				}
			}
		}
	})
}
