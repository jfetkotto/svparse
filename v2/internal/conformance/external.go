package conformance

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/internal/driver"
)

// Lib is a library the sv-tests runner adds to every test carrying its tag:
// its files go before the test's own, its directories join the include path
// (conf/runners/libs.json upstream, where "uvm" is the UVM library).
type Lib struct {
	Files   []string `json:"files"`
	IncDirs []string `json:"incdirs"`
}

// LoadLibs reads the libraries of a full sv-tests checkout at root. Their
// paths are joined onto root/third_party (upstream writes them relative to
// third_party), so they are absolute when root is.
func LoadLibs(root string) (map[string]Lib, error) {
	data, err := os.ReadFile(filepath.Join(root, "conf", "runners", "libs.json"))
	if err != nil {
		return nil, err
	}
	var libs map[string]Lib
	if err := json.Unmarshal(data, &libs); err != nil {
		return nil, err
	}
	base := filepath.Join(root, "third_party")
	for name, l := range libs {
		for i, f := range l.Files {
			l.Files[i] = filepath.Join(base, f)
		}
		for i, d := range l.IncDirs {
			l.IncDirs[i] = filepath.Join(base, d)
		}
		libs[name] = l
	}
	return libs, nil
}

// RunExternal runs the test at path (absolute, in a full sv-tests checkout)
// the way the svparse command would: through the driver, with the files,
// include directories, defines and top module its metadata names, and the
// libraries of its tags. A test that names :files: is those files; otherwise
// it is the test file itself.
func RunExternal(ctx context.Context, path string, meta Metadata, libs map[string]Lib) Result {
	ran := min(meta.HighestStage(), MaxImplemented)
	res := Result{Ran: ran}
	if ran == 0 {
		return res
	}

	dir := filepath.Dir(path)
	// One compilation unit, as upstream's runners give a test's files on one
	// command line: bsg_defines.sv's macros reach the files after it.
	opts := driver.Options{Defines: meta.Defines, Elaborate: ran >= StageElaboration, SingleUnit: true}
	for _, tag := range meta.Tags {
		if l, ok := libs[tag]; ok {
			opts.Files = append(opts.Files, l.Files...)
			opts.IncludeDirs = append(opts.IncludeDirs, l.IncDirs...)
		}
	}
	if len(meta.Files) == 0 {
		opts.Files = append(opts.Files, path)
	}
	for _, f := range meta.Files {
		opts.Files = append(opts.Files, absUnder(dir, f))
	}
	for _, d := range meta.IncDirs {
		opts.IncludeDirs = append(opts.IncludeDirs, absUnder(dir, d))
	}
	if meta.TopModule != "" {
		opts.Tops = []string{meta.TopModule}
	}

	out, err := driver.Analyze(ctx, opts)
	if err != nil {
		res.Diagnostics = []string{err.Error()}
	} else {
		for _, d := range out.Diagnostics {
			if d.Severity != diag.Error {
				continue
			}
			// A parsing-only test is judged on what preprocessing and parsing
			// report, as in Run.
			if ran < StageElaboration && d.Code != diag.CodeSyntaxError && d.Code != diag.CodePreprocessorError {
				continue
			}
			res.Diagnostics = append(res.Diagnostics, d.String())
		}
	}
	res.Failed = len(res.Diagnostics) > 0
	res.Deferred = meta.ShouldFail && !res.Failed && meta.HighestStage() > MaxImplemented && meta.LowestStage() > MaxImplemented
	return res
}

// absUnder makes a metadata path absolute: upstream's generators write
// absolute paths, and a relative one is taken from the test's directory.
func absUnder(dir, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(dir, p)
}
