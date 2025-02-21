// Command casingworks plans the compost, rooms, air and crops of a mushroom farm and keeps
// the record of what each room did.
package main

import (
	"os"

	"github.com/craftbyte-dev/casingworks/cli"
)

func main() {
	os.Exit(cli.Run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
