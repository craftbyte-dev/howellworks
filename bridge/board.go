package bridge

import (
	"fmt"
	"strings"
)

// Vulnerability says which sides are vulnerable on a board.
type Vulnerability int8

// The four vulnerabilities.
const (
	NoneVul Vulnerability = iota
	NSVul
	EWVul
	BothVul
)

// String gives the vulnerability as PBN writes it.
func (v Vulnerability) String() string {
	switch v {
	case NoneVul:
		return "None"
	case NSVul:
		return "NS"
	case EWVul:
		return "EW"
	case BothVul:
		return "All"
	}
	return fmt.Sprintf("Vulnerability(%d)", int(v))
}

// Vulnerable reports whether a side is vulnerable.
func (v Vulnerability) Vulnerable(s Side) bool {
	switch v {
	case BothVul:
		return true
	case NSVul:
		return s == NS
	case EWVul:
		return s == EW
	}
	return false
}

// ParseVulnerability reads the PBN names and the ones clubs write on their boards:
// None, Love or "-"; NS or N-S; EW or E-W; All or Both.
func ParseVulnerability(s string) (Vulnerability, error) {
	switch strings.ToLower(strings.ReplaceAll(strings.TrimSpace(s), "-", "")) {
	case "none", "love", "":
		return NoneVul, nil
	case "ns":
		return NSVul, nil
	case "ew":
		return EWVul, nil
	case "all", "both":
		return BothVul, nil
	}
	return 0, fmt.Errorf("not a vulnerability: %q", s)
}

// The vulnerability of boards 1 to 16, the cycle every set of boards repeats.
var vulCycle = [16]Vulnerability{
	NoneVul, NSVul, EWVul, BothVul,
	NSVul, EWVul, BothVul, NoneVul,
	EWVul, BothVul, NoneVul, NSVul,
	BothVul, NoneVul, NSVul, EWVul,
}

// Dealer is the seat that deals a board: North on board 1, then round the table.
func Dealer(board int) Seat {
	if board < 1 {
		panic(fmt.Sprintf("board %d", board))
	}
	return Seat((board - 1) % 4)
}

// VulnerabilityOf is the standard vulnerability of a board number.
func VulnerabilityOf(board int) Vulnerability {
	if board < 1 {
		panic(fmt.Sprintf("board %d", board))
	}
	return vulCycle[(board-1)%16]
}

// Board is one deal with its number and the conditions it is played under.
type Board struct {
	Number        int
	Dealer        Seat
	Vulnerability Vulnerability
	Deal          Deal
}

// NewBoard is a board with the dealer and vulnerability its number gives.
func NewBoard(number int, d Deal) Board {
	return Board{Number: number, Dealer: Dealer(number), Vulnerability: VulnerabilityOf(number), Deal: d}
}

// Standard reports whether the board's dealer and vulnerability are the ones its number
// gives, which a hand record from a duplicating machine always has.
func (b Board) Standard() bool {
	return b.Number >= 1 && b.Dealer == Dealer(b.Number) && b.Vulnerability == VulnerabilityOf(b.Number)
}
