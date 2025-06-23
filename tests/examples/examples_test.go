// Package examples_test runs the command line over the files in examples/, so that every
// example in the README keeps working.
package examples_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/cli"
	"github.com/craftbyte-dev/howellworks/eval"
	"github.com/craftbyte-dev/howellworks/pbn"
)

func example(parts ...string) string {
	return filepath.Join(append([]string{"..", "..", "examples"}, parts...)...)
}

func run(t *testing.T, argv ...string) string {
	t.Helper()
	var out, errOut strings.Builder
	if code := cli.Run(argv, strings.NewReader(""), &out, &errOut); code != cli.OK {
		t.Fatalf("%v exited %d: %s", argv, code, errOut.String())
	}
	if errOut.Len() > 0 {
		t.Errorf("%v warned: %s", argv, errOut.String())
	}
	return out.String()
}

func TestClubNightBoardsAreComplete(t *testing.T) {
	f, err := os.Open(example("club-night", "boards.pbn"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	games, err := pbn.Read(f)
	if err != nil {
		t.Fatal(err)
	}
	if len(games) != 15 {
		t.Fatalf("%d boards", len(games))
	}
	for _, g := range games {
		b, err := g.Board()
		if err != nil {
			t.Fatal(err)
		}
		if err := b.Deal.Validate(); err != nil || !b.Standard() {
			t.Errorf("board %d: %v", b.Number, err)
		}
	}
}

func TestClubNightScoresCleanly(t *testing.T) {
	trav := example("club-night", "travellers.txt")
	names := example("club-night", "names.txt")
	out := run(t, "session", "--mitchell", "5", "--boards", "3", "--names", names, "--event", "Wetherby Tuesday pairs", trav)
	if !strings.Contains(out, "North south\n") || !strings.Contains(out, "Carter and Moss") {
		t.Errorf("%s", out)
	}
	var doc struct {
		Fields map[string][]struct {
			Percent float64 `json:"percent"`
		} `json:"fields"`
	}
	data := run(t, "session", "--mitchell", "5", "--boards", "3", "--format", "json", trav)
	if err := json.Unmarshal([]byte(data), &doc); err != nil {
		t.Fatal(err)
	}
	// Both fields average fifty per cent between them, artificial scores aside.
	for field, rows := range doc.Fields {
		total := 0.0
		for _, r := range rows {
			total += r.Percent
		}
		if mean := total / float64(len(rows)); mean < 49 || mean > 51 {
			t.Errorf("%s field averages %.2f", field, mean)
		}
	}
	page := run(t, "session", "--mitchell", "5", "--boards", "3", "--format", "html", "--pbn", example("club-night", "boards.pbn"), trav)
	if strings.Count(page, `class="hand"`) != 15 {
		t.Error("the web page is missing hands")
	}
}

func TestTeamsExamples(t *testing.T) {
	out := run(t, "match", "--home", "Harrogate", "--away", "Ripon", example("teams", "match.txt"))
	if !strings.Contains(out, "IMPs  Harrogate ") || strings.Count(out, "\n") != 20 {
		t.Errorf("%s", out)
	}
	out = run(t, "swiss", example("teams", "swiss.txt"))
	if !strings.Contains(out, "\nRound 4\n") || strings.Count(out, "  ") < 10 {
		t.Errorf("%s", out)
	}
}

func TestDealingExample(t *testing.T) {
	out := run(t, "deal", "--seed", "7", "--boards", "1-4", "--spec", example("dealing", "1nt-transfer.txt"))
	games, err := pbn.Read(strings.NewReader(out))
	if err != nil || len(games) != 4 {
		t.Fatalf("%v %d", err, len(games))
	}
	for _, g := range games {
		b, _ := g.Board()
		if hcp := eval.HCP(b.Deal[bridge.North]); hcp < 15 || hcp > 17 {
			t.Errorf("board %d north has %d points", b.Number, hcp)
		}
	}
}
