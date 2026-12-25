// Package cli parses commands and connects the packages that do the work.
package cli

import (
	"errors"
	"fmt"
)

// Version is set by release builds.
var Version = "dev"

// Run executes one command line, without the program name.
func Run(args []string) error {
	if len(args) == 0 || args[0] == "--help" || args[0] == "-h" || (len(args) == 1 && args[0] == "help") {
		fmt.Println(usage)
		return nil
	}
	if args[0] == "--version" {
		fmt.Println("souei", Version)
		return nil
	}
	if args[0] == "help" {
		if len(args) != 2 {
			return errors.New("usage: souei help [command]")
		}
		args = []string{args[1], "--help"}
	}
	if args[0] == "ui" {
		return runUI(args[1:])
	}
	return runCore(args[0], args[1:])
}
