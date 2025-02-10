package bridge

import (
	"fmt"
	"strings"
)

// Seat is a compass position at the table, clockwise from North.
type Seat int8

// The seats in the order play goes round the table.
const (
	North Seat = iota
	East
	South
	West
)

// Seats lists the seats clockwise from North.
var Seats = [4]Seat{North, East, South, West}

var seatNames = [4]string{"North", "East", "South", "West"}

// String gives the seat's initial.
func (s Seat) String() string {
	if s < North || s > West {
		return fmt.Sprintf("Seat(%d)", int(s))
	}
	return seatNames[s][:1]
}

// Name gives the seat's full name.
func (s Seat) Name() string {
	if s < North || s > West {
		return s.String()
	}
	return seatNames[s]
}

// Next is the seat on this one's left, who plays after it.
func (s Seat) Next() Seat { return (s + 1) % 4 }

// Partner is the seat opposite.
func (s Seat) Partner() Seat { return (s + 2) % 4 }

// Prev is the seat on this one's right, who plays before it.
func (s Seat) Prev() Seat { return (s + 3) % 4 }

// Side is the partnership the seat belongs to.
func (s Seat) Side() Side {
	if s == North || s == South {
		return NS
	}
	return EW
}

// ParseSeat reads a seat as its initial or full name in any case.
func ParseSeat(s string) (Seat, error) {
	t := strings.ToLower(strings.TrimSpace(s))
	for i, name := range seatNames {
		lower := strings.ToLower(name)
		if t == lower || t == lower[:1] {
			return Seat(i), nil
		}
	}
	return 0, fmt.Errorf("not a seat: %q", s)
}

// Side is one of the two partnerships.
type Side int8

// The two partnerships.
const (
	NS Side = iota
	EW
)

// String gives "NS" or "EW".
func (s Side) String() string {
	if s == NS {
		return "NS"
	}
	return "EW"
}

// Other is the opposing partnership.
func (s Side) Other() Side { return 1 - s }

// Seats gives the two seats of the partnership, North or East first.
func (s Side) Seats() [2]Seat {
	if s == NS {
		return [2]Seat{North, South}
	}
	return [2]Seat{East, West}
}

// ParseSide reads "NS", "N-S", "EW" or "E-W" in any case.
func ParseSide(s string) (Side, error) {
	t := strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(s), "-", ""))
	switch t {
	case "NS":
		return NS, nil
	case "EW":
		return EW, nil
	}
	return 0, fmt.Errorf("not a side: %q", s)
}
