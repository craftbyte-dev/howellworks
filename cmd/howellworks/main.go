// Command howellworks scores duplicate bridge: travellers to matchpoints and IMPs, Mitchell
// and Howell movements with their guide cards, dealing, PBN hand records, the double dummy
// result and par.
package main

import (
	"os"

	"github.com/craftbyte-dev/howellworks/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
