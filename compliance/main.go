// Command compliance runs every compliance suite (suites/) through svparse and
// compares each case with what its suite says should happen.
//
//	go run . verify [suite|case...]   everything; fails on any difference from the baselines
//	go run . explain <case>           one case: what was expected, what was reported
//	go run . prune                    remove baseline lines of cases that now pass
//	go run . lint                     check the headers of the lrm suite
//
// Run it from the compliance directory. See README.md.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"sort"
)

type command struct {
	usage string
	run   func(args []string) error
}

// commands is filled by the file that implements each one.
var commands = map[string]command{}

// errFailed ends a command whose findings have already been printed.
var errFailed = errors.New("differs from the baseline")

func main() {
	if len(os.Args) > 1 && os.Args[1] == "worker" {
		serve(os.Stdin, os.Stdout)
		return
	}
	var cmd command
	if len(os.Args) > 1 {
		cmd = commands[os.Args[1]]
	}
	if cmd.run == nil {
		usage()
		os.Exit(2)
	}
	if _, err := os.Stat("suites"); err != nil {
		fmt.Fprintln(os.Stderr, "compliance: run it from the compliance directory")
		os.Exit(2)
	}
	if err := cmd.run(os.Args[2:]); err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			fmt.Fprintln(os.Stderr, "compliance:", err)
		}
		os.Exit(1)
	}
}

func usage() {
	names := make([]string, 0, len(commands))
	for n := range commands {
		names = append(names, n)
	}
	sort.Strings(names)
	fmt.Fprintln(os.Stderr, "usage:")
	for _, n := range names {
		fmt.Fprintf(os.Stderr, "  go run . %s\n", commands[n].usage)
	}
}
