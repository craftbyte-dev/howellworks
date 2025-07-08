package render_test

import (
	"encoding/csv"
	"encoding/json"
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/render"
	"github.com/craftbyte-dev/howellworks/version"
)

func TestStandingsCSV(t *testing.T) {
	var out strings.Builder
	if err := render.StandingsCSV(&out, scored(t)); err != nil {
		t.Fatal(err)
	}
	rows, err := csv.NewReader(strings.NewReader(out.String())).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 11 || strings.Join(rows[0], ",") != "field,rank,pair,boards,matchpoints,top,percent" {
		t.Fatalf("%d rows: %v", len(rows), rows[0])
	}
	if strings.Join(rows[1], ",") != "NS,1,2NS,1,3,3,100.00" {
		t.Errorf("first row %v", rows[1])
	}
	if rows[6][0] != "EW" {
		t.Errorf("east west after north south: %v", rows[6])
	}
}

func TestResultsCSV(t *testing.T) {
	var out strings.Builder
	if err := render.ResultsCSV(&out, scored(t)); err != nil {
		t.Fatal(err)
	}
	want := `board,ns,ew,contract,declarer,lead,result,ns_score,ns_mp,ew_mp
1,1NS,1EW,4S,N,HK,=,420,2,1
1,2NS,2EW,4S,N,,+1,450,3,0
1,3NS,3EW,4S,N,S2,-1,-50,0,3
1,4NS,4EW,Pass,,,,0,1,2
1,5NS,5EW,A60/40,,,,,1.8,1.2
`
	if out.String() != want {
		t.Errorf("got\n%s\nwant\n%s", out.String(), want)
	}
}

func TestSessionJSON(t *testing.T) {
	var out strings.Builder
	if err := render.SessionJSON(&out, "Tuesday pairs", scored(t)); err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Generator string `json:"generator"`
		Event     string `json:"event"`
		Fields    map[string][]struct {
			Rank    string  `json:"rank"`
			Pair    string  `json:"pair"`
			Percent float64 `json:"percent"`
		} `json:"fields"`
		Boards []struct {
			Board   int `json:"board"`
			Results []struct {
				Contract string `json:"contract"`
				Score    *int   `json:"ns_score"`
			} `json:"results"`
		} `json:"boards"`
	}
	if err := json.Unmarshal([]byte(out.String()), &doc); err != nil {
		t.Fatal(err)
	}
	if doc.Generator != version.Generator || !strings.HasPrefix(out.String(), "{\n  \"generator\": \"howellworks ") {
		t.Errorf("generator %q", doc.Generator)
	}
	if doc.Event != "Tuesday pairs" || len(doc.Fields["NS"]) != 5 || doc.Fields["EW"][0].Pair != "3EW" {
		t.Errorf("%+v", doc)
	}
	res := doc.Boards[0].Results
	if len(res) != 5 || *res[1].Score != 450 || res[4].Score != nil || *res[3].Score != 0 || res[3].Contract != "Pass" {
		t.Errorf("%+v", res)
	}
}
