package driver

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// In one compilation unit the files are preprocessed in order, each from the
// macros the one before left, and parsed meanwhile on other goroutines. That
// must give what handling them one after another gives, though a file's
// expansions are still being parsed while the next file redefines or undefines
// the macro (run with -race), and stop at a file that cannot be read.
func TestSingleUnitPipelineMatchesSequential(t *testing.T) {
	dir := t.TempDir()
	var files []string
	for i := range 24 {
		src := fmt.Sprintf("`define W%d %d\n`define BODY logic [`W%d-1:0] v%d;\nmodule m%d; `BODY wire [`W0:0] k; endmodule\n", i, i+2, i, i, i)
		switch i % 3 {
		case 1:
			src += "`undef BODY\n`define BODY wrong(\n"
		case 2:
			src += fmt.Sprintf("module bad%d; logic [3:0 x; endmodule\n", i)
		}
		p := filepath.Join(dir, fmt.Sprintf("f%02d.sv", i))
		if err := os.WriteFile(p, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
		files = append(files, p)
	}
	for _, missing := range []int{-1, 17} {
		fs := append([]string(nil), files...)
		if missing >= 0 {
			fs[missing] = filepath.Join(dir, "absent.sv")
		}
		opts := Options{Files: fs, SingleUnit: true}
		got := parseFiles(opts)

		opts.lexed = &preprocessor.LexCache{}
		var macros *preprocessor.Macros
		want := make([]parsedFile, len(fs))
		for i, p := range fs {
			want[i], macros = parseFile(opts, p, macros)
			if want[i].err != nil {
				break
			}
		}
		for i := range fs {
			g, w := got[i], want[i]
			if (g.err == nil) != (w.err == nil) || fmt.Sprint(g.diags) != fmt.Sprint(w.diags) || dump(g.file) != dump(w.file) {
				t.Errorf("missing %d, file %d: the pipeline gave err %v, %d diags, tree\n%s\none after another err %v, %d diags, tree\n%s",
					missing, i, g.err, len(g.diags), dump(g.file), w.err, len(w.diags), dump(w.file))
			}
		}
	}
}

func dump(f *ast.File) string {
	if f == nil {
		return "<nil>"
	}
	return ast.Dump(f)
}
