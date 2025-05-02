package render_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/dds"
	"github.com/craftbyte-dev/howellworks/par"
	"github.com/craftbyte-dev/howellworks/render"
)

func sevenBoard(t *testing.T) bridge.Board {
	t.Helper()
	d, err := bridge.ParseDeal("N:AK65.Q874.K3.A52 QJ.AK3.QJ987.KJ6 T972.J962.A5.Q83 843.T5.T642.T974")
	if err != nil {
		t.Fatal(err)
	}
	return bridge.NewBoard(7, d)
}

func TestDiagram(t *testing.T) {
	got := render.Diagram(sevenBoard(t))
	want := `Board 7             North 16
Dealer South        S AK65
Vul All             H Q874
                    D K3
                    C A52
West 0                                  East 17
S 843                                   S QJ
H T5                                    H AK3
D T642                                  D QJ987
C T974              South 7             C KJ6
                    S T972
                    H J962
                    D A5
                    C Q83
`
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
}

func TestDiagramShowsAVoid(t *testing.T) {
	d, _ := bridge.ParseDeal("N:AKQJT98765432... .AKQJT98765432.. ..AKQJT98765432. ...AKQJT98765432")
	got := render.Diagram(bridge.NewBoard(1, d))
	if !strings.Contains(got, "S AKQJT98765432\n") || !strings.Contains(got, "H -") {
		t.Errorf("got\n%s", got)
	}
}

func TestRecapAddsTheTableAndPar(t *testing.T) {
	b := sevenBoard(t)
	var tab dds.Table
	tab[4][0] = 9
	p := par.Of(tab, b.Vulnerability, b.Dealer)
	got := render.Recap(b, &tab, &p)
	if !strings.Contains(got, "\nTricks double dummy\n     NT  S  H  D  C\nN    9  0") {
		t.Errorf("got\n%s", got)
	}
	if !strings.HasSuffix(got, "\nPar NS 600 3NT by N\n") {
		t.Errorf("no par in\n%s", got)
	}
	if plain := render.Recap(b, nil, nil); plain != render.Diagram(b) {
		t.Error("a recap with nothing known is not the diagram")
	}
}
