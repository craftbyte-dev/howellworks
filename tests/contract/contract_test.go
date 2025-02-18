package contract_test

import (
	"strings"
	"testing"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
)

func TestParseTheWaysScorersWriteAContract(t *testing.T) {
	cases := map[string]string{
		"4S N":         "4S by N",
		"4s n":         "4S by N",
		"3NTxS":        "3NTX by S",
		"3n e":         "3NT by E",
		"6HXX by West": "6HXX by W",
		"2D* E":        "2DX by E",
		"1CR S":        "1CXX by S",
		"7NT by North": "7NT by N",
		"pass":         "Pass",
		"AP":           "Pass",
		" 5 C X  w ":   "5CX by W",
	}
	for in, want := range cases {
		c, err := contract.Parse(in)
		if err != nil {
			t.Errorf("Parse(%q): %v", in, err)
			continue
		}
		if c.String() != want {
			t.Errorf("Parse(%q) = %s, want %s", in, c, want)
		}
	}
}

func TestParseRefusesWhatIsNotAContract(t *testing.T) {
	for in, want := range map[string]string{
		"":     "level",
		"8S N": "level",
		"4":    "no strain",
		"4Q N": "not a strain",
		"4S":   "no declarer",
		"4SX":  "no declarer",
		"4S Q": "not a seat",
	} {
		_, err := contract.Parse(in)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("Parse(%q) = %v, want %q", in, err, want)
		}
	}
}

func TestContractNeedsLevelPlusSix(t *testing.T) {
	c, _ := contract.Parse("4H S")
	if c.Tricks() != 10 || c.Short() != "4H" || c.Declarer != bridge.South {
		t.Errorf("%+v", c)
	}
	if contract.PassedOut.Short() != "Pass" || contract.PassedOut.String() != "Pass" {
		t.Error("passed out names")
	}
}

func TestParseResult(t *testing.T) {
	c, _ := contract.Parse("4H S")
	for in, want := range map[string]int{"=": 10, "+1": 11, "-3": 7, "12": 12, "m": 10, "": 10, "+3": 13} {
		got, err := contract.ParseResult(in, c)
		if err != nil || got != want {
			t.Errorf("ParseResult(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, bad := range []string{"+4", "-11", "14", "made it", "x"} {
		if _, err := contract.ParseResult(bad, c); err == nil {
			t.Errorf("ParseResult(%q) accepted", bad)
		}
	}
	if n, err := contract.ParseResult("anything", contract.PassedOut); n != 0 || err != nil {
		t.Error("a passed out board takes no tricks")
	}
}

func TestResultText(t *testing.T) {
	c, _ := contract.Parse("3NT W")
	for tricks, want := range map[int]string{9: "=", 10: "+1", 6: "-3"} {
		if got := contract.Result(c, tricks); got != want {
			t.Errorf("Result(%d) = %q, want %q", tricks, got, want)
		}
	}
	if contract.Result(contract.PassedOut, 0) != "" {
		t.Error("passed out result")
	}
}

func TestStrains(t *testing.T) {
	for in, want := range map[string]contract.Strain{"c": contract.Clubs, "D": contract.Diamonds, "nt": contract.NoTrump, "N": contract.NoTrump} {
		got, err := contract.ParseStrain(in)
		if err != nil || got != want {
			t.Errorf("ParseStrain(%q) = %v %v", in, got, err)
		}
	}
	if _, err := contract.ParseStrain("Z"); err == nil {
		t.Error("Z accepted")
	}
	if !contract.Hearts.Major() || contract.Hearts.Minor() || !contract.Clubs.Minor() || contract.NoTrump.Major() {
		t.Error("major and minor wrong")
	}
	if _, ok := contract.NoTrump.Suit(); ok {
		t.Error("no trumps has a suit")
	}
	if s, ok := contract.Spades.Suit(); !ok || s != bridge.Spades {
		t.Error("spades is not spades")
	}
	if contract.Strain(9).String() != "Strain(9)" {
		t.Error("out of range strain name")
	}
}
