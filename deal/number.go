package deal

import (
	"fmt"
	"math/big"
	"math/rand/v2"

	"github.com/craftbyte-dev/howellworks/bridge"
)

// Count is the number of different deals: 52! / (13!)^4, about 5.36 times ten to the 28.
func Count() *big.Int {
	return multinomial([4]int64{13, 13, 13, 13})
}

// multinomial is n! / (a! b! c! d!) for the slot counts given, n being their sum.
func multinomial(slots [4]int64) *big.Int {
	n := slots[0] + slots[1] + slots[2] + slots[3]
	out := new(big.Int).MulRange(1, n)
	if n == 0 {
		out.SetInt64(1)
	}
	for _, s := range slots {
		if s > 1 {
			out.Quo(out, new(big.Int).MulRange(1, s))
		}
	}
	return out
}

// Number gives a complete deal its place among all deals, from 0 up to Count less one. The
// cards are taken from the spade ace down to the club two, and each one splits the deals
// that remain by the seat it goes to, North first, so that the numbers of the deals that
// put a card in an earlier seat come before.
func Number(d bridge.Deal) (*big.Int, error) {
	if err := d.Validate(); err != nil {
		return nil, err
	}
	slots := [4]int64{13, 13, 13, 13}
	remaining := int64(52)
	total := Count()
	rank := new(big.Int)
	share := new(big.Int)
	for i := 51; i >= 0; i-- {
		owner, _ := d.Owner(bridge.CardAt(i))
		for seat := bridge.North; seat < owner; seat++ {
			share.Mul(total, big.NewInt(slots[seat]))
			share.Quo(share, big.NewInt(remaining))
			rank.Add(rank, share)
		}
		total.Mul(total, big.NewInt(slots[owner]))
		total.Quo(total, big.NewInt(remaining))
		slots[owner]--
		remaining--
	}
	return rank, nil
}

// FromNumber is the deal a number stands for, the inverse of Number.
func FromNumber(n *big.Int) (bridge.Deal, error) {
	total := Count()
	if n.Sign() < 0 || n.Cmp(total) >= 0 {
		return bridge.Deal{}, fmt.Errorf("deal number %s is outside 0 to %s", n, new(big.Int).Sub(total, big.NewInt(1)))
	}
	rest := new(big.Int).Set(n)
	slots := [4]int64{13, 13, 13, 13}
	remaining := int64(52)
	share := new(big.Int)
	var d bridge.Deal
	for i := 51; i >= 0; i-- {
		for seat := bridge.North; seat <= bridge.West; seat++ {
			share.Mul(total, big.NewInt(slots[seat]))
			share.Quo(share, big.NewInt(remaining))
			if rest.Cmp(share) < 0 || seat == bridge.West {
				d[seat] = d[seat].With(bridge.CardAt(i))
				total.Set(share)
				slots[seat]--
				break
			}
			rest.Sub(rest, share)
		}
		remaining--
	}
	return d, nil
}

// ParseNumber reads a deal number written in decimal.
func ParseNumber(s string) (bridge.Deal, error) {
	n, ok := new(big.Int).SetString(s, 10)
	if !ok {
		return bridge.Deal{}, fmt.Errorf("deal number %q is not a whole number", s)
	}
	return FromNumber(n)
}

// Uniform picks a deal by drawing its number evenly from all deals, which gives every deal
// the same chance exactly, where a shuffle relies on the generator to do so.
func Uniform(rng *rand.Rand) bridge.Deal {
	total := Count()
	// Rejection sampling over the smallest power of two above the count.
	bitLen := total.BitLen()
	buf := make([]byte, (bitLen+7)/8)
	for {
		for i := range buf {
			buf[i] = byte(rng.Uint32())
		}
		if extra := len(buf)*8 - bitLen; extra > 0 {
			buf[0] &= 0xff >> extra
		}
		n := new(big.Int).SetBytes(buf)
		if n.Cmp(total) < 0 {
			d, _ := FromNumber(n)
			return d
		}
	}
}
