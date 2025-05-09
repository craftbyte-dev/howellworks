package render

import (
	"encoding/csv"
	"encoding/json"
	"io"
	"sort"
	"strconv"

	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/score"
)

func fieldOrder(s score.Session) []movement.Line {
	lines := make([]movement.Line, 0, len(s.Fields))
	for l := range s.Fields {
		lines = append(lines, l)
	}
	sort.Slice(lines, func(i, j int) bool { return lines[i] < lines[j] })
	return lines
}

func fieldKey(l movement.Line) string {
	switch l {
	case movement.NSLine:
		return "NS"
	case movement.EWLine:
		return "EW"
	}
	return "all"
}

// StandingsCSV writes every field's placings, one pair to a row.
func StandingsCSV(w io.Writer, s score.Session) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"field", "rank", "pair", "boards", "matchpoints", "top", "percent"})
	for _, l := range fieldOrder(s) {
		for _, st := range s.Fields[l] {
			cw.Write([]string{fieldKey(l), st.Rank, st.Pair.String(), strconv.Itoa(st.Boards),
				Number(st.MP), Number(st.Top), Fixed(st.Percent)})
		}
	}
	cw.Flush()
	return cw.Error()
}

// ResultsCSV writes every result of every board with its matchpoints.
func ResultsCSV(w io.Writer, s score.Session) error {
	cw := csv.NewWriter(w)
	cw.Write([]string{"board", "ns", "ew", "contract", "declarer", "lead", "result", "ns_score", "ns_mp", "ew_mp"})
	for _, b := range s.Boards {
		for _, r := range b.Results {
			row := []string{strconv.Itoa(b.Number), r.NS.String(), r.EW.String()}
			switch {
			case r.Adjusted != nil:
				row = append(row, "A"+strconv.Itoa(r.Adjusted.NS)+"/"+strconv.Itoa(r.Adjusted.EW), "", "", "", "")
			case r.Contract.Passed:
				row = append(row, "Pass", "", "", "", "0")
			default:
				lead := ""
				if r.Lead != nil {
					lead = r.Lead.String()
				}
				row = append(row, r.Contract.Short(), r.Contract.Declarer.String(), lead,
					contract.Result(r.Contract, r.Tricks), strconv.Itoa(r.Score))
			}
			row = append(row, Number(r.NSMP), Number(r.EWMP))
			cw.Write(row)
		}
	}
	cw.Flush()
	return cw.Error()
}

type jsonStanding struct {
	Rank    string  `json:"rank"`
	Pair    string  `json:"pair"`
	Boards  int     `json:"boards"`
	MP      float64 `json:"matchpoints"`
	Top     float64 `json:"top"`
	Percent float64 `json:"percent"`
}

type jsonResult struct {
	NS       string  `json:"ns"`
	EW       string  `json:"ew"`
	Contract string  `json:"contract"`
	Declarer string  `json:"declarer,omitempty"`
	Result   string  `json:"result,omitempty"`
	Score    *int    `json:"ns_score,omitempty"`
	NSMP     float64 `json:"ns_mp"`
	EWMP     float64 `json:"ew_mp"`
}

type jsonBoard struct {
	Board   int          `json:"board"`
	Top     float64      `json:"top"`
	Results []jsonResult `json:"results"`
}

type jsonSession struct {
	Event  string                    `json:"event,omitempty"`
	Fields map[string][]jsonStanding `json:"fields"`
	Boards []jsonBoard               `json:"boards"`
}

// SessionJSON writes the whole session, standings and boards, as one JSON document.
func SessionJSON(w io.Writer, event string, s score.Session) error {
	doc := jsonSession{Event: event, Fields: map[string][]jsonStanding{}, Boards: []jsonBoard{}}
	for _, l := range fieldOrder(s) {
		for _, st := range s.Fields[l] {
			doc.Fields[fieldKey(l)] = append(doc.Fields[fieldKey(l)], jsonStanding{
				Rank: st.Rank, Pair: st.Pair.String(), Boards: st.Boards, MP: st.MP, Top: st.Top, Percent: st.Percent,
			})
		}
	}
	for _, b := range s.Boards {
		jb := jsonBoard{Board: b.Number, Top: b.Top}
		for _, r := range b.Results {
			jr := jsonResult{NS: r.NS.String(), EW: r.EW.String(), NSMP: r.NSMP, EWMP: r.EWMP}
			switch {
			case r.Adjusted != nil:
				jr.Contract = "A" + strconv.Itoa(r.Adjusted.NS) + "/" + strconv.Itoa(r.Adjusted.EW)
			case r.Contract.Passed:
				jr.Contract = "Pass"
				zero := 0
				jr.Score = &zero
			default:
				score := r.Score
				jr.Contract, jr.Declarer, jr.Score = r.Contract.Short(), r.Contract.Declarer.String(), &score
				jr.Result = contract.Result(r.Contract, r.Tricks)
			}
			jb.Results = append(jb.Results, jr)
		}
		doc.Boards = append(doc.Boards, jb)
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}
