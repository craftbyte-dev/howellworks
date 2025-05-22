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
)

func init() {
	register("solve", command{
		summary: "double dummy table and par for every board of a PBN file",
		usage:   "howellworks solve [--board N] [--max-nodes N] [--write OUT.pbn] FILE.pbn",
		run:     solveCommand,
	})
	register("ending", command{
		summary: "tricks each side takes from a position, double dummy",
		usage:   "howellworks ending --strain NT|S|H|D|C --leader SEAT DEAL",
		run:     endingCommand,
	})
}

func solveCommand(e env, argv []string) error {
	a, err := parseArgs(argv, []string{"board", "max-nodes", "write"}, nil)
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
	limit, err := a.int("max-nodes", 200_000_000)
	if err != nil || limit < 1 {
		return usagef("--max-nodes must be a whole number from 1")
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
			if table, _, err = dds.SolveTable(b.Deal, dds.Options{MaxNodes: limit}); err != nil {
				return fmt.Errorf("board %d: %v", b.Number, err)
			}
		}
		p := par.Of(table, b.Vulnerability, b.Dealer)
		games[i].SetTable(table, p)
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
	a, err := parseArgs(argv, []string{"strain", "leader", "max-nodes"}, nil)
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
	limit, err := a.int("max-nodes", 200_000_000)
	if err != nil {
		return usagef("%v", err)
	}
	d, err := bridge.ParseDeal(a.words[0])
	if err != nil {
		return usagef("%v", err)
	}
	r, err := dds.Solve(dds.Position{Hands: d, Strain: strain, Leader: leader}, dds.Options{MaxNodes: limit})
	if err != nil {
		return err
	}
	fmt.Fprintf(e.stdout, "In %s with %s on lead: North South %d, East West %d (%d positions)\n",
		strain, leader.Name(), r.NS, r.EW, r.Nodes)
	return nil
}
