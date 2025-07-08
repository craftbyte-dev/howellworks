package render_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/movement"
	"github.com/craftbyte-dev/howellworks/render"
)

func TestSessionHTML(t *testing.T) {
	var out strings.Builder
	names := map[movement.Pair]string{{Line: movement.NSLine, Number: 2}: "Ayres & <Brook>"}
	deals := map[int]bridge.Board{1: sevenBoard(t)}
	if err := render.SessionHTML(&out, "Tuesday <pairs>", scored(t), deals, names); err != nil {
		t.Fatal(err)
	}
	page := out.String()
	for _, want := range []string{
		"<!doctype html>",
		"<title>Tuesday &lt;pairs&gt;</title>",
		"<h2>North south</h2>",
		"<td>Ayres &amp; &lt;Brook&gt;</td>",
		`<h2 id="board-1">Board 1</h2>`,
		`<div class="hand">Board 7`,
		"<td>4S</td><td>N</td><td>&#43;1</td><td class=\"n\">450</td>", // the template escapes a plus sign
		"<td>A60/40</td>",
		"<footer>Scored by howellworks ",
		"<td>Pass</td><td></td><td></td><td class=\"n\">0</td>",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("missing %q", want)
		}
	}
	if strings.Contains(page, "<Brook>") || strings.Contains(page, "<pairs>") {
		t.Error("a name was not escaped")
	}
}

func TestSessionHTMLWithoutHandsOrTitle(t *testing.T) {
	var out strings.Builder
	if err := render.SessionHTML(&out, "", scored(t), nil, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "<h1>Results</h1>") || strings.Contains(out.String(), `class="hand"`) {
		t.Errorf("%s", out.String())
	}
}
