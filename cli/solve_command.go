package cli

import (
	"bytes"
	"fmt"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/dds"
	"github.com/craftbyte-dev/howellworks/par"
	"github.com/craftbyte-dev/howellworks/pbn"
	"github.com/craftbyte-dev/howellworks/render"
	"github.com/craftbyte-dev/howellworks/version"
)

func init() {
	register("solve", command{
		summary: "double dummy table and par for every board of a PBN file",
		usage:   "howellworks solve [--board N] [--max-nodes N] [--max-table N] [--workers N] [--write OUT.pbn] FILE.pbn",
		run:     solveCommand,
	})
	register("ending", command{
		summary: "tricks each side takes from a position, double dummy",
		usage:   "howellworks ending --strain NT|S|H|D|C --leader SEAT DEAL",
		run:     endingCommand,
	})
}

func solveCommand(e env, argv []string) error {
	a, err := parseArgs(argv, []string{"board", "max-nodes", "max-table", "workers", "write"}, nil)
	if err != nil {
		return usagef("%v", err)
	}
	if len(a.words) != 1 {
		return usagef("want one PBN file")
	}
	opt, err := searchOptions(a)
	if err != nil {
		return err
	}
	only, err := a.int("board", 0)
	if err != nil {
		return usagef("%v", err)
	}
	boards, games, err := readBoards(e, a.words[0])
	if err != nil {
		return err
	}
	shown := 0
	for i, b := range boards {
		if only != 0 && b.Number != only {
			continue
		}
		table, known, err := games[i].Table()
		if err != nil {
			return fmt.Errorf("%s:%v", a.words[0], err)
		}
		if !known {
			if table, _, err = dds.SolveTable(b.Deal, opt); err != nil {
				return fmt.Errorf("board %d: %v", b.Number, err)
			}
		}
		p := par.Of(table, b.Vulnerability, b.Dealer)
		games[i].SetTable(table, p)
		if !games[i].Has("Generator") {
			// A hand record names the program that added its tables, unless it already
			// names the one that dealt it.
			games[i].Set("Generator", version.Generator)
		}
		if shown > 0 {
			fmt.Fprintln(e.stdout)
		}
		fmt.Fprint(e.stdout, render.Recap(b, &table, &p))
		shown++
	}
	if shown == 0 {
		return fmt.Errorf("no board %d in %s", only, a.words[0])
	}
	if path := a.value("write", ""); path != "" {
		var buf bytes.Buffer
		if err := pbn.Write(&buf, games); err != nil {
			return err
		}
		return writeOutput(e, path, buf.Bytes())
	}
	return nil
}

func endingCommand(e env, argv []string) error {
	a, err := parseArgs(argv, []string{"strain", "leader", "max-nodes", "max-table"}, nil)
	if err != nil {
		return usagef("%v", err)
	}
	if len(a.words) != 1 {
		return usagef("want one deal, as N:AK.. QJ.. T9.. 87..")
	}
	strain, err := contract.ParseStrain(a.value("strain", "NT"))
	if err != nil {
		return usagef("%v", err)
	}
	leader, err := bridge.ParseSeat(a.value("leader", ""))
	if err != nil {
		return usagef("--leader: %v", err)
	}
	opt, err := searchOptions(a)
	if err != nil {
		return err
	}
	d, err := bridge.ParseDeal(a.words[0])
	if err != nil {
		return usagef("%v", err)
	}
	r, err := dds.Solve(dds.Position{Hands: d, Strain: strain, Leader: leader}, opt)
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "In %s with %s on lead: North South %d, East West %d (%d positions)\n",
		strain, leader.Name(), r.NS, r.EW, r.Nodes)
	return nil
}

// searchOptions reads the limits a double dummy search runs under: how many positions it
// may visit and remember, and how many strains it searches at once.
func searchOptions(a args) (dds.Options, error) {
	var opt dds.Options
	for _, o := range []struct {
		name     string
		fallback int
		into     *int
	}{
		{"max-nodes", 200_000_000, &opt.MaxNodes},
		{"max-table", 0, &opt.MaxTable},
		{"workers", 0, &opt.Workers},
	} {
		n, err := a.int(o.name, o.fallback)
		if err != nil || n < 0 || o.name == "max-nodes" && n == 0 {
			return opt, usagef("--%s must be a whole number from 1", o.name)
		}
		*o.into = n
	}
	return opt, nil
}
