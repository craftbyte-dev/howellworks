package cli

import (
	"fmt"
	"strconv"

	"github.com/craftbyte-dev/howellworks/bridge"
	"github.com/craftbyte-dev/howellworks/contract"
	"github.com/craftbyte-dev/howellworks/imps"
	"github.com/craftbyte-dev/howellworks/render"
)

func init() {
	register("score", command{
		summary: "score a contract and result by the duplicate table",
		usage:   "howellworks score CONTRACT DECLARER RESULT [--board N | --vul None|NS|EW|All]",
		run:     scoreCommand,
	})
	register("imps", command{
		summary: "convert a score difference, or two scores, to IMPs",
		usage:   "howellworks imps DIFFERENCE | howellworks imps SCORE SCORE | howellworks imps --table",
		run:     impsCommand,
	})
}

func scoreCommand(e env, argv []string) error {
	a, err := parseArgs(argv, []string{"board", "vul"}, nil)
	if err != nil {
		return usagef("%v", err)
	}
	if len(a.words) != 3 {
		return usagef("want a contract, a declarer and a result")
	}
	c, err := contract.Parse(a.words[0] + " " + a.words[1])
	if err != nil {
		return usagef("%v", err)
	}
	tricks, err := contract.ParseResult(a.words[2], c)
	if err != nil {
		return usagef("%v", err)
	}
	vul := bridge.NoneVul
	board, err := a.int("board", 0)
	switch {
	case err != nil:
		return usagef("%v", err)
	case board < 0:
		return usagef("--board %d", board)
	case board > 0 && a.value("vul", "") != "":
		return usagef("give --board or --vul, not both")
	case board > 0:
		vul = bridge.VulnerabilityOf(board)
	default:
		vul, err = bridge.ParseVulnerability(a.value("vul", "None"))
		if err != nil {
			return usagef("%v", err)
		}
	}
	declarerVul := vul.Vulnerable(c.Declarer.Side())
	score := contract.Score(c, declarerVul, tricks)
	state := "not vulnerable"
	if declarerVul {
		state = "vulnerable"
	}
	fmt.Fprintf(e.stdout, "%s %s, %s: %d to %s\n", c, contract.Result(c, tricks), state, score, c.Declarer.Side())
	fmt.Fprintf(e.stdout, "NS %d  EW %d\n", contract.NSScore(c, vul, tricks), -contract.NSScore(c, vul, tricks))
	return nil
}

func impsCommand(e env, argv []string) error {
	a, err := parseArgs(argv, nil, []string{"table"})
	if err != nil {
		return usagef("%v", err)
	}
	if a.has("table") {
		if len(a.words) > 0 {
			return usagef("--table takes no scores")
		}
		t := render.Table{Head: []string{"Difference", "IMPs"}, Right: []bool{true, true}}
		for _, r := range imps.Table() {
			t.Add(r.String(), strconv.Itoa(r.IMPs))
		}
		fmt.Fprint(e.stdout, t.Text())
		return nil
	}
	var nums []int
	for _, w := range a.words {
		n, err := strconv.Atoi(w)
		if err != nil {
			return usagef("%q is not a score", w)
		}
		nums = append(nums, n)
	}
	switch len(nums) {
	case 1:
		fmt.Fprintf(e.stdout, "%d\n", imps.FromDifference(nums[0]))
	case 2:
		fmt.Fprintf(e.stdout, "%d\n", imps.FromDifference(nums[0]-nums[1]))
	default:
		return usagef("want one difference or two scores")
	}
	return nil
}
