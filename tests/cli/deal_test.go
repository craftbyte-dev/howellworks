package cli_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/cli"
	"github.com/craftbyte-dev/howellworks/eval"
	"github.com/craftbyte-dev/howellworks/pbn"
)

func TestDealWritesPBN(t *testing.T) {
	r := run("", "deal", "--seed", "2025", "--boards", "1-4", "--event", "Club night")
	if r.code != cli.OK {
		t.Fatalf("%+v", r)
	}
	games, err := pbn.Read(strings.NewReader(r.out))
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 4 || games[0].Get("Event") != "Club night" || games[3].Get("Board") != "4" {
		t.Fatalf("%d games", len(games))
	}
	if !strings.HasPrefix(games[0].Get("Generator"), "howellworks ") {
		t.Errorf("generator %q", games[0].Get("Generator"))
	}
	again := run("", "deal", "--seed", "2025", "--boards", "1-4", "--event", "Club night")
	if again.out != r.out {
		t.Error("the same seed dealt different boards")
	}
}

func TestDealToASpecIntoAFile(t *testing.T) {
	dir := t.TempDir()
	spec := filepath.Join(dir, "spec.txt")
	if err := os.WriteFile(spec, []byte("south: hcp 20-21, balanced\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(dir, "boards.pbn")
	r := run("", "deal", "--seed", "8", "--boards", "5", "--spec", spec, "--out", out)
	if r.code != cli.OK || r.out != "" {
		t.Fatalf("%+v", r)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	games, err := pbn.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	b, err := games[0].Board()
	if err != nil {
		t.Fatal(err)
	}
	south := b.Deal[2]
	if p := eval.HCP(south); b.Number != 5 || p < 20 || p > 21 || !eval.ShapeOf(south).Balanced() {
		t.Errorf("board %d south %s", b.Number, south)
	}
}

func TestDealErrors(t *testing.T) {
	cases := map[string][]string{
		"give a --seed":       {"deal"},
		"not a whole number":  {"deal", "--seed", "x"},
		"want a number":       {"deal", "--seed", "1", "--boards", "a-b"},
		"range starting at 1": {"deal", "--seed", "1", "--boards", "0-3"},
		"no file names":       {"deal", "--seed", "1", "boards.pbn"},
		"--tries":             {"deal", "--seed", "1", "--tries", "0"},
	}
	for want, argv := range cases {
		if r := run("", argv...); r.code != cli.Usage || !strings.Contains(r.err, want) {
			t.Errorf("%v: %+v", argv, r)
		}
	}
	r := run("north: spades 13\nsouth: spades 1+\n", "deal", "--seed", "1", "--boards", "1", "--spec", "-", "--tries", "50")
	if r.code != cli.Failed || !strings.Contains(r.err, "board 1: no deal fitted in 50 tries") {
		t.Errorf("%+v", r)
	}
	r = run("north: lots\n", "deal", "--seed", "1", "--spec", "-")
	if r.code != cli.Failed || !strings.Contains(r.err, "-: line 1") {
		t.Errorf("%+v", r)
	}
	if r := run("", "deal", "--seed", "1", "--spec", "/no/such/file"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}

func TestShowDrawsDiagrams(t *testing.T) {
	boards := run("", "deal", "--seed", "3", "--boards", "1-2").out
	r := run(boards, "show", "-")
	if r.code != cli.OK || strings.Count(r.out, "Board ") != 2 || !strings.Contains(r.out, "Dealer East") {
		t.Errorf("%+v", r)
	}
	r = run(boards, "show", "--board", "2", "-")
	if strings.Count(r.out, "Board ") != 1 || !strings.HasPrefix(r.out, "Board 2 ") {
		t.Errorf("%+v", r)
	}
	if r := run(boards, "show", "--board", "9", "-"); r.code != cli.Failed || !strings.Contains(r.err, "no board 9") {
		t.Errorf("%+v", r)
	}
	if r := run("[Board \"x\"]\n", "show", "-"); r.code != cli.Failed || !strings.Contains(r.err, "-:1:1") {
		t.Errorf("%+v", r)
	}
	if r := run("[Board 1]\n", "show", "-"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
	if r := run("", "show"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("", "show", "--board", "x", "f"); r.code != cli.Usage {
		t.Errorf("%+v", r)
	}
	if r := run("", "show", "/no/such.pbn"); r.code != cli.Failed {
		t.Errorf("%+v", r)
	}
}
