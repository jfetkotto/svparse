package diag

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// TestSetKeepsDiagnosticsThatDiffer checks that a change to any one of the code,
// file, range or message makes a diagnostic new, and that Related does not.
func TestSetKeepsDiagnosticsThatDiffer(t *testing.T) {
	base := Diagnostic{Code: "multiple-drivers", Message: "m", Range: ast.Position{File: "f", Line: 1, Character: 2, EndLine: 3, EndCharacter: 4}}
	var s Set
	if !s.Add(base) || s.Add(base) {
		t.Fatal("an identical diagnostic must be added once")
	}
	other := base
	other.Related = []Related{{Message: "the other driver"}}
	if s.Add(other) {
		t.Error("Related must not make a diagnostic new")
	}
	for name, mutate := range map[string]func(*Diagnostic){
		"code":    func(d *Diagnostic) { d.Code = "other-code" },
		"file":    func(d *Diagnostic) { d.Range.File = "g" },
		"message": func(d *Diagnostic) { d.Message = "n" },
		"line":    func(d *Diagnostic) { d.Range.Line++ },
		"char":    func(d *Diagnostic) { d.Range.Character++ },
		"endline": func(d *Diagnostic) { d.Range.EndLine++ },
		"endchar": func(d *Diagnostic) { d.Range.EndCharacter++ },
	} {
		d := base
		mutate(&d)
		if !s.Add(d) {
			t.Errorf("a diagnostic differing in %s was dropped as a duplicate", name)
		}
	}
	if s.Len() != 8 {
		t.Errorf("Len = %d, want 8", s.Len())
	}
}
