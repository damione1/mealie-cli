// Command mealie is a command line client for the Mealie recipe manager API.
package main

import (
	"os"

	"github.com/damione1/mealie-cli/internal/cli"
)

func main() {
	os.Exit(cli.Main(os.Args[1:]))
}
