package version_test

import (
	"regexp"
	"testing"

	"github.com/craftbyte-dev/howellworks/version"
)

func TestVersionIsThreeNumbers(t *testing.T) {
	if !regexp.MustCompile(`^\d+\.\d+\.\d+$`).MatchString(version.Number) {
		t.Errorf("%q", version.Number)
	}
	if version.Generator != "howellworks "+version.Number {
		t.Errorf("%q", version.Generator)
	}
}
