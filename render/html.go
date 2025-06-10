package render

import (
	"html/template"
	"io"
	"strconv"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/score"
)

var page = template.Must(template.New("page").Parse(`<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8">
<title>{{.Title}}</title>
<style>
body { font-family: Georgia, serif; margin: 2em auto; max-width: 52em; color: #222; }
table { border-collapse: collapse; margin: 0.5em 0 1.5em; }
th, td { padding: 0.15em 0.6em; border-bottom: 1px solid #ddd; }
td.n { text-align: right; font-variant-numeric: tabular-nums; }
.hand { font-family: monospace; white-space: pre; }
</style>
</head>
<body>
<h1>{{.Title}}</h1>
{{range .Fields}}<h2>{{.Name}}</h2>
<table>
<tr><th>Rank</th><th>Pair</th><th>Names</th><th>MPs</th><th>Pct</th></tr>
{{range .Rows}}<tr><td class="n">{{.Rank}}</td><td>{{.Pair}}</td><td>{{.Names}}</td><td class="n">{{.MP}}</td><td class="n">{{.Pct}}</td></tr>
{{end}}</table>
{{end}}{{range .Boards}}<h2 id="board-{{.Number}}">Board {{.Number}}</h2>
{{if .Hand}}<div class="hand">{{.Hand}}</div>
{{end}}<table>
<tr><th>NS</th><th>EW</th><th>Contract</th><th>By</th><th>Result</th><th>Score</th><th>NS MPs</th><th>EW MPs</th></tr>
{{range .Rows}}<tr><td>{{.NS}}</td><td>{{.EW}}</td><td>{{.Contract}}</td><td>{{.By}}</td><td>{{.Result}}</td><td class="n">{{.Score}}</td><td class="n">{{.NSMP}}</td><td class="n">{{.EWMP}}</td></tr>
{{end}}</table>
{{end}}</body>
</html>
`))

type htmlStanding struct{ Rank, Pair, Names, MP, Pct string }

type htmlField struct {
	Name string
	Rows []htmlStanding
}

type htmlResult struct{ NS, EW, Contract, By, Result, Score, NSMP, EWMP string }

type htmlBoard struct {
	Number int
	Hand   string
	Rows   []htmlResult
}

type htmlPage struct {
	Title  string
	Fields []htmlField
	Boards []htmlBoard
}

// SessionHTML writes a results sheet as a web page: the rankings of each field, then every
// board's traveller, with the hand and its points when the deals are known. Names and
// titles are escaped, so whatever a scorer types is shown as typed.
func SessionHTML(w io.Writer, title string, s score.Session, deals map[int]bridge.Board, names map[movement.Pair]string) error {
	if title == "" {
		title = "Results"
	}
	p := htmlPage{Title: title}
	for _, l := range fieldOrder(s) {
		f := htmlField{Name: FieldName(l)}
		for _, st := range s.Fields[l] {
			f.Rows = append(f.Rows, htmlStanding{st.Rank, st.Pair.String(), names[st.Pair], Number(st.MP), Fixed(st.Percent)})
		}
		p.Fields = append(p.Fields, f)
	}
	for _, b := range s.Boards {
		hb := htmlBoard{Number: b.Number}
		if board, ok := deals[b.Number]; ok {
			hb.Hand = Diagram(board)
		}
		rows := append([]score.Scored(nil), b.Results...)
		sortScored(rows)
		for _, r := range rows {
			hr := htmlResult{NS: r.NS.String(), EW: r.EW.String(), NSMP: Number(r.NSMP), EWMP: Number(r.EWMP)}
			switch {
			case r.Adjusted != nil:
				hr.Contract = "A" + strconv.Itoa(r.Adjusted.NS) + "/" + strconv.Itoa(r.Adjusted.EW)
			case r.Contract.Passed:
				hr.Contract, hr.Score = "Pass", "0"
			default:
				hr.Contract, hr.By = r.Contract.Short(), r.Contract.Declarer.String()
				hr.Result, hr.Score = contract.Result(r.Contract, r.Tricks), strconv.Itoa(r.Score)
			}
			hb.Rows = append(hb.Rows, hr)
		}
		p.Boards = append(p.Boards, hb)
	}
	return page.Execute(w, p)
}
