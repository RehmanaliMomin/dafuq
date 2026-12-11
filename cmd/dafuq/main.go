// Command dafuq fixes your previous console command.
package main

import (
	"os"

	"github.com/RehmanaliMomin/dafuq/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}
