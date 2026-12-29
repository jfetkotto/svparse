package elab

import (
	"fmt"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
	"github.com/jfetkotto/svparse/v2/sema"
)

// checkPartSelects reports an indexed part-select, "v[base +: width]" or
// "v[base -: width]", whose width is not positive in the instance that
// elaborates it (LRM 11.5.1). The width is a constant expression, so it can
// depend on a parameter: "[3 +: W]" is fine where W is 4 and an error where an
// instance leaves it 0, which is why this is decided per elaborated node and
// not when the module is first read.
func (e *elaborator) checkPartSelects(d *Design) {
	analysed := map[string]bool{}
	var keys Keyer
	d.Walk(func(n *Node) bool {
		if e.cancelled() {
			return false
		}
		if n.Scope == nil || n.Env == nil {
			return true
		}
		key := keys.Key(n)
		if key != "" && analysed[key] {
			return true
		}
		if e.replay(passPartSelects, key) {
			analysed[key] = true
			return true
		}
		e.capture()
		inst := e.model.NewInstance(n.Env)
		for _, decl := range n.Body() {
			e.addAll(partWidths(inst, n.Scope, decl))
		}
		if key != "" && !inst.UsedHierarchy() {
			analysed[key] = true
			e.store(passPartSelects, key, n)
		}
		e.capturing = false
		return true
	})
	e.checkIgnored(func(x ignored, inst *sema.Instance, _ bool) (ds []diag.Diagnostic) {
		for _, item := range x.items() {
			ds = append(ds, partWidths(inst, x.scope, item)...)
		}
		return ds
	})
}

// partWidths finds the indexed part-selects in root, written in s, whose width is
// not positive in inst.
func partWidths(inst *sema.Instance, s *sema.Scope, root ast.Node) (out []diag.Diagnostic) {
	const form = "the width of an indexed part-select must be positive, it is %d here"
	ast.Inspect(root, func(x ast.Node) bool {
		switch x := x.(type) {
		case *ast.GenerateIf, *ast.GenerateFor, *ast.GenerateCase, *ast.GenerateBlock:
			return false // elaborated as nodes of their own
		case *ast.RangeSelect:
			if x.Kind == ast.RangeColon || x.Right == nil {
				return true
			}
			c, ds := inst.Eval(s, x.Right)
			if len(ds) == 0 && c.Kind == sema.ConstInt && c.Int.IsKnown() {
				if w, ok := c.Int64(); ok && w <= 0 {
					out = append(out, diag.Diagnostic{Code: diag.CodeInvalidExpression, Clause: "11.5.1", Severity: diag.Error, Range: x.Right.Pos(), Message: fmt.Sprintf(form, w), Form: form})
				}
			}
		}
		return true
	})
	return out
}
