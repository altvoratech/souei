// Command souei maps a project and its interface into offline pages.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/altvoratech/souei/internal/cli"
)

func main() {
	if err := cli.Run(os.Args[1:]); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
