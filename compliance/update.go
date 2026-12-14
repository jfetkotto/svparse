// Commands that bring a vendored or fetched corpus up to date.
package main

import (
	_ "embed"
	"os"
	"os/exec"
)

// updates is filled by the suites that can be rewritten.
var updates = map[string]func(args []string) error{}

//go:embed fetch-sv-tests.sh
var fetchScript string

func init() {
	commands["update"] = command{"update grammar | update slang <checkout>", func(args []string) error {
		if len(args) == 0 || updates[args[0]] == nil {
			return errorf("usage: update grammar | update slang <checkout>")
		}
		return updates[args[0]](args[1:])
	}}
	commands["fetch"] = command{"fetch sv-tests <dir>", func(args []string) error {
		if len(args) != 2 || args[0] != "sv-tests" {
			return errorf("usage: fetch sv-tests <dir>")
		}
		cmd := exec.Command("sh", "-s", "--", args[1])
		stdin, err := cmd.StdinPipe()
		if err != nil {
			return err
		}
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Start(); err != nil {
			return err
		}
		_, err = stdin.Write([]byte(fetchScript))
		stdin.Close()
		if werr := cmd.Wait(); werr != nil {
			return werr
		}
		return err
	}}
}
