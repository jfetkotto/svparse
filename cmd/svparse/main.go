// Command svparse checks, elaborates and lints SystemVerilog.
//
//	svparse check     [flags] files...   syntax, semantic checks and elaboration
//	svparse lint      [flags] files...   everything check does, plus lint rules
//	svparse elab      [flags] files...   print the elaborated instance hierarchy
//	svparse dump-ast  [flags] files...   print the syntax tree
//	svparse init      [--force] [--print] [dir]   write a default .svparse.yaml
//
// Flags:
//
//	-I dir            add an include directory (repeatable)
//	-D name[=value]   define a macro (repeatable)
//	--top name        elaborate this module as a root (repeatable)
//	-f listfile       read a file list: sources, -f lists, +incdir+, +define+;
//	                  paths are relative to the list
//	--config file     lint configuration (default: .svparse.yaml if present)
//	--format text|json
//	--werror          make warnings fail the run
//	--mfcu            one compilation unit: shared $unit and macros
//	--default-nettype wire|none
//	--keep-unresolved keep instances of undefined modules as black boxes
//	--list-rules      (lint) print the available rules and exit
//
// The exit status is 0 when there are no errors, 1 when there are, and 2 for a
// usage or file error.
package main

import (
	"os"
	"runtime/debug"

	"github.com/jfetkotto/svparse/v2/internal/cli"
)

// gcPercent is the collector's target for a run unless GOGC says otherwise.
// A run allocates far more than it keeps, and doubling the default target is
// 6 to 8% faster on the benchmark designs for at most a third more peak
// memory; a long-lived host, such as a language server, makes its own choice.
const gcPercent = 200

func main() {
	if _, set := os.LookupEnv("GOGC"); !set {
		debug.SetGCPercent(gcPercent)
	}
	os.Exit(cli.Run(os.Args[1:], os.Stdout, os.Stderr))
}
