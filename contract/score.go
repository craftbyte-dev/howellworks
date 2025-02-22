package contract

import "github.com/craftbyte-dev/howellworks/bridge"

// trickValue is the score for one trick bid and made, before doubling: 20 in a minor, 30 in a
// major or for no trumps after the first, which scores 40.
func trickValue(s Strain, first bool) int {
	switch {
	case s.Minor():
		return 20
	case s == NoTrump && first:
		return 40
	}
	return 30
}

// ContractPoints is the trick score of the tricks bid, which decides whether the contract is
// a game: 100 or more is a game.
func ContractPoints(c Contract) int {
	if c.Passed {
		return 0
	}
	points := 0
	for i := 0; i < c.Level; i++ {
		points += trickValue(c.Strain, i == 0)
	}
	return points << c.Doubling
}

// Score is the duplicate score of a result to the declaring side, positive when the contract
// makes and negative when it goes down.
func Score(c Contract, vulnerable bool, tricks int) int {
	if c.Passed {
		return 0
	}
	over := tricks - c.Tricks()
	if over < 0 {
		return -undertricks(c.Doubling, vulnerable, -over)
	}
	score := ContractPoints(c)
	switch {
	case score >= 100 && vulnerable:
		score += 500
	case score >= 100:
		score += 300
	default:
		score += 50
	}
	switch c.Level {
	case 6:
		score += pick(vulnerable, 750, 500)
	case 7:
		score += pick(vulnerable, 1500, 1000)
	}
	switch c.Doubling {
	case Undoubled:
		score += over * trickValue(c.Strain, false)
	case Doubled:
		score += 50 + over*pick(vulnerable, 200, 100)
	case Redoubled:
		score += 100 + over*pick(vulnerable, 400, 200)
	}
	return score
}

// undertricks is the penalty for going down, which grows for the fourth and later tricks
// when not vulnerable and doubled.
func undertricks(d Doubling, vulnerable bool, down int) int {
	if d == Undoubled {
		return down * pick(vulnerable, 100, 50)
	}
	penalty := 0
	for i := 1; i <= down; i++ {
		switch {
		case vulnerable && i == 1:
			penalty += 200
		case vulnerable:
			penalty += 300
		case i == 1:
			penalty += 100
		case i <= 3:
			penalty += 200
		default:
			penalty += 300
		}
	}
	if d == Redoubled {
		penalty *= 2
	}
	return penalty
}

func pick(vulnerable bool, yes, no int) int {
	if vulnerable {
		return yes
	}
	return no
}

// NSScore is the score of a result to North and South, the figure a traveller records.
func NSScore(c Contract, v bridge.Vulnerability, tricks int) int {
	if c.Passed {
		return 0
	}
	side := c.Declarer.Side()
	score := Score(c, v.Vulnerable(side), tricks)
	if side == bridge.EW {
		return -score
	}
	return score
}

// Making reports the most tricks a contract can be scored with: thirteen, less the tricks it
// needs, beyond which a result is impossible.
func Making(c Contract) (over int) {
	return 13 - c.Tricks()
}
