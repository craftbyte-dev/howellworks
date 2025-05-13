package cli

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/render"
)

func init() {
	register("movement", command{
		summary: "lay out a Mitchell or Howell and print its guide cards",
		usage: "howellworks movement (--mitchell TABLES | --howell PAIRS) [--rounds N] [--boards N]\n" +
			"       [--phantom PAIR] [--arrow-switch ROUND,...] [--cards tables|pairs|all]",
		run: movementCommand,
	})
}

// buildMovement makes the movement an event's options describe.
func buildMovement(a args) (movement.Movement, error) {
	_, mitchell := a.values["mitchell"]
	_, howell := a.values["howell"]
	if mitchell == howell {
		return movement.Movement{}, usagef("give one of --mitchell TABLES and --howell PAIRS")
	}
	boards, err := a.int("boards", 3)
	if err != nil {
		return movement.Movement{}, usagef("%v", err)
	}
	var m movement.Movement
	if mitchell {
		tables, err := a.int("mitchell", 0)
		if err != nil {
			return m, usagef("%v", err)
		}
		rounds, err := a.int("rounds", tables)
		if err != nil {
			return m, usagef("%v", err)
		}
		m, err = movement.Mitchell(tables, rounds, boards)
		if err != nil {
			return m, usagef("%v", err)
		}
	} else {
		pairs, err := a.int("howell", 0)
		if err != nil {
			return m, usagef("%v", err)
		}
		rounds, err := a.int("rounds", pairs-1)
		if err != nil {
			return m, usagef("%v", err)
		}
		m, err = movement.Howell(pairs, rounds, boards)
		if err != nil {
			return m, usagef("%v", err)
		}
	}
	if text := a.value("arrow-switch", ""); text != "" {
		var rounds []int
		for _, part := range strings.Split(text, ",") {
			r, err := strconv.Atoi(strings.TrimSpace(part))
			if err != nil {
				return m, usagef("--arrow-switch %q: want round numbers", text)
			}
			rounds = append(rounds, r)
		}
		var err error
		if m, err = m.ArrowSwitch(rounds...); err != nil {
			return m, usagef("%v", err)
		}
	}
	if text := a.value("phantom", ""); text != "" {
		p, err := movement.ParsePair(text)
		if err != nil {
			return m, usagef("%v", err)
		}
		if m, err = m.WithPhantom(p); err != nil {
			return m, usagef("%v", err)
		}
	}
	return m, nil
}

var movementOptions = []string{"mitchell", "howell", "rounds", "boards", "phantom", "arrow-switch"}

func movementCommand(e env, argv []string) error {
	a, err := parseArgs(argv, append([]string{"cards"}, movementOptions...), nil)
	if err != nil {
		return usagef("%v", err)
	}
	if len(a.words) > 0 {
		return usagef("movement takes only options")
	}
	cards := a.value("cards", "tables")
	if cards != "tables" && cards != "pairs" && cards != "all" {
		return usagef("--cards %q: want tables, pairs or all", cards)
	}
	m, err := buildMovement(a)
	if err != nil {
		return err
	}
	fmt.Fprint(e.stdout, render.Summary(m))
	if cards != "pairs" {
		for t := 1; t <= m.Tables; t++ {
			fmt.Fprintf(e.stdout, "\n%s", render.TableCard(m, t))
		}
	}
	if cards != "tables" {
		for _, p := range m.Pairs() {
			if m.Phantom != nil && p == *m.Phantom {
				continue
			}
			fmt.Fprintf(e.stdout, "\n%s", render.PairCard(m, p))
		}
	}
	return nil
}
