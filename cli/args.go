package cli

import (
	"fmt"
	"strconv"
	"strings"
)

// args holds a command's words once options are taken out. Options are written with two
// dashes, "--board 7" or "--board=7", so that a result such as "-2" stays a word.
type args struct {
	words  []string
	values map[string]string
	flags  map[string]bool
}

// parseArgs splits a command line by the options the command takes: those that need a value
// and those that are switches. Anything else starting with two dashes is an error.
func parseArgs(in []string, valued, switches []string) (args, error) {
	a := args{values: map[string]string{}, flags: map[string]bool{}}
	isValued := map[string]bool{}
	for _, v := range valued {
		isValued[v] = true
	}
	isSwitch := map[string]bool{}
	for _, s := range switches {
		isSwitch[s] = true
	}
	for i := 0; i < len(in); i++ {
		w := in[i]
		if w == "--" {
			a.words = append(a.words, in[i+1:]...)
			break
		}
		if !strings.HasPrefix(w, "--") {
			a.words = append(a.words, w)
			continue
		}
		name, value, hasValue := strings.Cut(w[2:], "=")
		switch {
		case isSwitch[name]:
			if hasValue {
				return a, fmt.Errorf("--%s takes no value", name)
			}
			a.flags[name] = true
		case isValued[name]:
			if !hasValue {
				if i+1 >= len(in) {
					return a, fmt.Errorf("--%s needs a value", name)
				}
				i++
				value = in[i]
			}
			a.values[name] = value
		default:
			return a, fmt.Errorf("unknown option --%s", name)
		}
	}
	return a, nil
}

func (a args) has(name string) bool { return a.flags[name] }

func (a args) value(name, fallback string) string {
	if v, ok := a.values[name]; ok {
		return v
	}
	return fallback
}

func (a args) int(name string, fallback int) (int, error) {
	v, ok := a.values[name]
	if !ok {
		return fallback, nil
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("--%s %q is not a whole number", name, v)
	}
	return n, nil
}
