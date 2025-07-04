package cli

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/render"
	"github.com/craftbyte-dev/howellworks/score"
	"github.com/craftbyte-dev/howellworks/travel"
)

func init() {
	register("session", command{
		summary: "score a session's travellers by matchpoints or IMPs",
		usage: "howellworks session (--mitchell TABLES | --howell PAIRS) [movement options]\n" +
			"       [--imps butler|cross] [--format text|csv|json|html] [--pbn FILE] [--names FILE] [--event NAME]\n" +
			"       [--overall] [--travellers] [--frequencies] [--card PAIR] [--corrections FILE] TRAVELLERS",
		run: sessionCommand,
	})
}

// readNames reads a file of pair names, one pair to a line: "3NS Ayres and Brook".
func readNames(e env, path string) (map[movement.Pair]string, error) {
	names := map[movement.Pair]string{}
	if path == "" {
		return names, nil
	}
	data, err := readInput(e, path)
	if err != nil {
		return nil, err
	}
	for i, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		id, name, _ := strings.Cut(line, " ")
		p, err := movement.ParsePair(id)
		if err != nil {
			return nil, fmt.Errorf("%s: line %d: %v", path, i+1, err)
		}
		names[p] = strings.TrimSpace(name)
	}
	return names, nil
}

func sessionCommand(e env, argv []string) error {
	valued := append([]string{"imps", "format", "names", "event", "pbn", "card", "corrections"}, movementOptions...)
	a, err := parseArgs(argv, valued, []string{"overall", "travellers", "frequencies"})
	if err != nil {
		return usagef("%v", err)
	}
	if len(a.words) != 1 {
		return usagef("want one travellers file")
	}
	format := a.value("format", "text")
	if format != "text" && format != "csv" && format != "json" && format != "html" {
		return usagef("--format %q: want text, csv, json or html", format)
	}
	if a.value("pbn", "") != "" && format != "html" {
		return usagef("--pbn adds the hands to an html sheet")
	}
	method := a.value("imps", "")
	if method != "" && method != "butler" && method != "cross" {
		return usagef("--imps %q: want butler or cross", method)
	}
	if method != "" && format != "text" {
		return usagef("IMP scoring is written as text only")
	}
	m, err := buildMovement(a)
	if err != nil {
		return err
	}
	if a.has("overall") && m.Sittings[0].NS.Line == movement.Single {
		return usagef("--overall ranks the two fields of a Mitchell together; a Howell has one")
	}
	names, err := readNames(e, a.value("names", ""))
	if err != nil {
		return err
	}
	data, err := readInput(e, a.words[0])
	if err != nil {
		return err
	}
	mitchell := m.Sittings[0].NS.Line != movement.Single
	results, err := travel.Read(bytes.NewReader(data), mitchell)
	if err != nil {
		return fmt.Errorf("%s: %v", a.words[0], err)
	}
	if path := a.value("corrections", ""); path != "" {
		text, err := readInput(e, path)
		if err != nil {
			return err
		}
		fixes, err := travel.Read(bytes.NewReader(text), mitchell)
		if err != nil {
			return fmt.Errorf("%s: %v", path, err)
		}
		var changes []travel.Change
		if results, changes, err = travel.Correct(results, fixes); err != nil {
			return fmt.Errorf("%s: %v", path, err)
		}
		for _, c := range changes {
			fmt.Fprintf(e.stderr, "corrected: %s\n", c)
		}
	}
	problems := travel.Lint(results, m)
	for _, p := range problems {
		fmt.Fprintf(e.stderr, "warning: %s\n", p)
	}
	event := a.value("event", "")
	var out bytes.Buffer
	switch {
	case method != "":
		writeIMPSession(&out, event, m, results, method, names)
	case format == "csv":
		s := score.Score(results)
		if err := render.StandingsCSV(&out, s); err != nil {
			return err
		}
	case format == "html":
		deals := map[int]bridge.Board{}
		if path := a.value("pbn", ""); path != "" {
			boards, _, err := readBoards(e, path)
			if err != nil {
				return err
			}
			for _, b := range boards {
				deals[b.Number] = b
			}
		}
		if err := render.SessionHTML(&out, event, score.Score(results), deals, names); err != nil {
			return err
		}
	case format == "json":
		if err := render.SessionJSON(&out, event, score.Score(results)); err != nil {
			return err
		}
	default:
		s := score.Score(results)
		if event != "" {
			fmt.Fprintf(&out, "%s\n%s\n\n", event, m.Name)
		}
		if a.has("overall") {
			fmt.Fprintf(&out, "%s\n%s", "Overall", render.Ranking(s.Overall(), names))
		} else {
			first := true
			for _, l := range []movement.Line{movement.Single, movement.NSLine, movement.EWLine} {
				if field, ok := s.Fields[l]; ok {
					if !first {
						out.WriteByte('\n')
					}
					first = false
					fmt.Fprintf(&out, "%s\n%s", render.FieldName(l), render.Ranking(field, names))
				}
			}
		}
		if text := a.value("card", ""); text != "" {
			p, err := movement.ParsePair(text)
			if err != nil {
				return usagef("--card: %v", err)
			}
			card, err := render.PersonalCard(s, p, names[p])
			if err != nil {
				return err
			}
			fmt.Fprintf(&out, "\n%s", card)
		}
		if a.has("frequencies") {
			for _, b := range s.Boards {
				fmt.Fprintf(&out, "\n%s", render.FrequencyTable(b))
			}
		}
		if a.has("travellers") {
			for _, b := range s.Boards {
				fmt.Fprintf(&out, "\n%s", render.Traveller(b))
			}
		}
	}
	if _, err := e.stdout.Write(out.Bytes()); err != nil {
		return err
	}
	if len(problems) > 0 {
		return errFindings
	}
	return nil
}

func writeIMPSession(out *bytes.Buffer, event string, m movement.Movement, results []travel.Result, method string, names map[movement.Pair]string) {
	how := score.Butler
	title := "Butler IMPs"
	if method == "cross" {
		how, title = score.CrossIMPs, "Cross IMPs"
	}
	s := score.ScoreSessionIMPs(results, how)
	if event != "" {
		fmt.Fprintf(out, "%s\n%s\n\n", event, m.Name)
	}
	fmt.Fprintf(out, "%s\n", title)
	first := true
	for _, l := range []movement.Line{movement.Single, movement.NSLine, movement.EWLine} {
		if field, ok := s.Fields[l]; ok {
			if !first {
				out.WriteByte('\n')
			}
			first = false
			fmt.Fprintf(out, "%s\n%s", render.FieldName(l), render.IMPRanking(field, names))
		}
	}
}
