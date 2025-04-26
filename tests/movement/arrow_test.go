package movement_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/movement"
)

func TestArrowSwitchTheLastRound(t *testing.T) {
	m, _ := movement.Mitchell(5, 5, 3)
	sw, err := m.ArrowSwitch(5)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(sw.Name, "arrow switch in round 5") {
		t.Errorf("%s", sw.Name)
	}
	for _, s := range sw.Round(5) {
		if !s.Switched || s.NS.Line != movement.EWLine || s.EW.Line != movement.NSLine {
			t.Errorf("%+v", s)
		}
	}
	for _, s := range sw.Round(4) {
		if s.Switched {
			t.Errorf("round 4 switched: %+v", s)
		}
	}
	if m.Round(5)[0].Switched {
		t.Error("switching changed the original movement")
	}
	if got := problems(sw); got != "" {
		t.Errorf("%s", got)
	}
	two, _ := m.ArrowSwitch(4, 5)
	if !strings.HasSuffix(two.Name, "round 4 and 5") {
		t.Errorf("%s", two.Name)
	}
}

func TestArrowSwitchRefusals(t *testing.T) {
	h, _ := movement.Howell(8, 7, 3)
	if _, err := h.ArrowSwitch(7); err == nil {
		t.Error("a Howell switched its arrows")
	}
	m, _ := movement.Mitchell(5, 5, 3)
	if _, err := m.ArrowSwitch(6); err == nil {
		t.Error("round 6 of 5 switched")
	}
	if _, err := (movement.Movement{}).ArrowSwitch(1); err == nil {
		t.Error("an empty movement switched")
	}
}
