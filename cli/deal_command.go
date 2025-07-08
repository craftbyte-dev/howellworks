package cli

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/deal"
	"github.com/craftbyte-dev/howellworks/pbn"
	"github.com/craftbyte-dev/howellworks/render"
	"github.com/craftbyte-dev/howellworks/version"
)

func init() {
	register("deal", command{
		summary: "deal a set of boards from a seed, to order if a spec is given, as PBN",
		usage:   "howellworks deal --seed N [--boards 1-16] [--spec FILE] [--event NAME] [--out FILE]",
		run:     dealCommand,
	})
	register("show", command{
		summary: "draw the hand diagrams of a PBN file",
		usage:   "howellworks show [--board N] FILE.pbn",
		run:     showCommand,
	})
}

// readInput reads a named file, or standard input for "-".
func readInput(e env, path string) ([]byte, error) {
	if path == "-" {
		return io.ReadAll(e.stdin)
	}
	return os.ReadFile(path)
}

// writeOutput writes to a named file, or standard output when none is given.
func writeOutput(e env, path string, data []byte) error {
	if path == "" {
		_, err := e.stdout.Write(data)
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

// parseRange reads "1-16" or a single board "7".
func parseRange(s string) (int, int, error) {
	lo, hi, found := strings.Cut(s, "-")
	a, err1 := strconv.Atoi(lo)
	b := a
	var err2 error
	if found {
		b, err2 = strconv.Atoi(hi)
	}
	if err1 != nil || err2 != nil {
		return 0, 0, fmt.Errorf("boards %q: want a number or a range such as 1-16", s)
	}
	return a, b, nil
}

func dealCommand(e env, argv []string) error {
	a, err := parseArgs(argv, []string{"seed", "boards", "spec", "event", "out", "tries"}, nil)
	if err != nil {
		return usagef("%v", err)
	}
	if len(a.words) > 0 {
		return usagef("deal takes no file names, only options")
	}
	seedText, ok := a.values["seed"]
	if !ok {
		return usagef("give a --seed, so that the boards can be dealt again")
	}
	seed, err := strconv.ParseUint(seedText, 10, 64)
	if err != nil {
		return usagef("--seed %q is not a whole number", seedText)
	}
	first, last, err := parseRange(a.value("boards", "1-16"))
	if err != nil {
		return usagef("%v", err)
	}
	tries, err := a.int("tries", 1_000_000)
	if err != nil || tries < 1 {
		return usagef("--tries must be a whole number from 1")
	}
	sh := deal.Shuffler{Seed: seed}
	boards, err := sh.Boards(first, last)
	if err != nil {
		return usagef("%v", err)
	}
	if path := a.value("spec", ""); path != "" {
		text, err := readInput(e, path)
		if err != nil {
			return err
		}
		spec, err := deal.ParseSpec(string(text))
		if err != nil {
			return fmt.Errorf("%s: %v", path, err)
		}
		for i := range boards {
			d, _, err := sh.ToOrder(spec, boards[i].Number, tries)
			if err != nil {
				return fmt.Errorf("board %d: %v", boards[i].Number, err)
			}
			boards[i].Deal = d
		}
	}
	var games []pbn.Game
	for _, b := range boards {
		g := pbn.FromBoard(b)
		g.Set("Event", a.value("event", ""))
		g.Set("Generator", version.Generator+" seed "+seedText)
		games = append(games, g)
	}
	var buf bytes.Buffer
	if err := pbn.Write(&buf, games); err != nil {
		return err
	}
	return writeOutput(e, a.value("out", ""), buf.Bytes())
}

// readBoards reads every board of a PBN file.
func readBoards(e env, path string) ([]bridge.Board, []pbn.Game, error) {
	data, err := readInput(e, path)
	if err != nil {
		return nil, nil, err
	}
	games, err := pbn.Read(bytes.NewReader(data))
	if err != nil {
		return nil, nil, fmt.Errorf("%s:%v", path, err)
	}
	var boards []bridge.Board
	for _, g := range games {
		b, err := g.Board()
		if err != nil {
			return nil, nil, fmt.Errorf("%s:%v", path, err)
		}
		boards = append(boards, b)
	}
	return boards, games, nil
}

func showCommand(e env, argv []string) error {
	a, err := parseArgs(argv, []string{"board"}, nil)
	if err != nil {
		return usagef("%v", err)
	}
	if len(a.words) != 1 {
		return usagef("want one PBN file")
	}
	only, err := a.int("board", 0)
	if err != nil {
		return usagef("%v", err)
	}
	boards, _, err := readBoards(e, a.words[0])
	if err != nil {
		return err
	}
	shown := 0
	for _, b := range boards {
		if only != 0 && b.Number != only {
			continue
		}
		if shown > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprint(e.stdout, render.Diagram(b))
		shown++
	}
	if shown == 0 {
		return fmt.Errorf("no board %d in %s", only, a.words[0])
	}
	return nil
}
