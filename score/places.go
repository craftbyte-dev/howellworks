package score

import "strconv"

// Places gives the placings of a list already sorted best first, where values are the
// scores it was sorted on: "1", "2", and "3=" for each of two or more tied on the same
// score, who share the higher place.
func Places(values []float64) []string {
	out := make([]string, len(values))
	for i := 0; i < len(values); {
		j := i
		for j < len(values) && values[j] == values[i] {
			j++
		}
		place := strconv.Itoa(i + 1)
		if j-i > 1 {
			place += "="
		}
		for k := i; k < j; k++ {
			out[k] = place
		}
		i = j
	}
	return out
}
