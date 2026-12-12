package cli

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/jfetkotto/svparse/v2/lint"
)

// configFile is the lint configuration read when --config names none.
const configFile = ".svparse.yaml"

// runInit writes a configuration with every rule at its default level, so that
// there is something complete to edit. It does not replace a file unless
// asked, as that file holds someone's choices.
func runInit(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("svparse init", flag.ContinueOnError)
	flags.SetOutput(stderr)
	force := flags.Bool("force", false, "overwrite an existing "+configFile)
	printOnly := flags.Bool("print", false, "print the file instead of writing it")
	var dirs []string
	for {
		if err := flags.Parse(args); err != nil {
			return 2
		}
		if args = flags.Args(); len(args) == 0 {
			break
		}
		dirs = append(dirs, args[0])
		args = args[1:]
	}
	if len(dirs) > 1 {
		fmt.Fprintln(stderr, "svparse init: at most one directory")
		return 2
	}
	text := defaultConfig()
	if *printOnly {
		fmt.Fprint(stdout, text)
		return 0
	}
	path := configFile
	if len(dirs) == 1 {
		path = filepath.Join(dirs[0], configFile)
	}
	mode := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if *force {
		mode = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	f, err := os.OpenFile(path, mode, 0o644)
	if errors.Is(err, fs.ErrExist) {
		fmt.Fprintf(stderr, "svparse init: %s exists; --force overwrites it\n", path)
		return 2
	}
	if err == nil {
		_, err = f.WriteString(text)
		err = errors.Join(err, f.Close())
	}
	if err != nil {
		fmt.Fprintf(stderr, "svparse init: %v\n", err)
		return 2
	}
	fmt.Fprintf(stdout, "wrote %s\n", path)
	return 0
}

// defaultConfig is the text init writes. It is built from the registered
// rules, so it cannot fall behind them.
func defaultConfig() string {
	var sb strings.Builder
	sb.WriteString(`# svparse lint configuration.
# A rule's level is error, warning, info, hint or off.
rules:
`)
	for _, r := range lint.Rules() {
		fmt.Fprintf(&sb, "  # %s (LRM %s)\n  %s: %s\n", r.Doc, r.Clause, r.Name, r.Severity)
	}
	sb.WriteString(`
# Findings in files matching these globs are dropped. "*" matches within a path
# segment and "**" across segments; quote a glob that starts with "*".
ignore: []
#  - third_party/**
#  - "**/generated/*.sv"
`)
	return sb.String()
}
