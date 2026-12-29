package sema

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/svint"
)

// TestPlainIndexMatchesEvaluator works random indexes out both ways. Where plain
// arithmetic has a value, it must be the evaluator's.
func TestPlainIndexMatchesEvaluator(t *testing.T) { plainMatches(t, false) }

// TestPlainConditionMatchesEvaluator is the same for conditions on loop variables.
func TestPlainConditionMatchesEvaluator(t *testing.T) { plainMatches(t, true) }

func plainMatches(t *testing.T, conditions bool) {
	r := rand.New(rand.NewSource(1))
	leaves := []string{"i", "i", "j", "A", "B", "C", "D", "S", "3", "4'd15", "4'sd9", "8'hff", "'1", "7", "(i)", "2'd3", "64'h1_0000_0000", "-1", "p"}
	var gen func(depth int) string
	gen = func(depth int) string {
		if depth == 0 || r.Intn(4) == 0 {
			return leaves[r.Intn(len(leaves))]
		}
		return fmt.Sprintf("(%s %s %s)", gen(depth-1), []string{"+", "-", "*", "/", "%", "&", "|", "^", "<<", ">>"}[r.Intn(10)], gen(depth-1))
	}
	var condition func(depth int) string
	condition = func(depth int) string {
		switch {
		case depth == 0 || r.Intn(3) == 0:
			return gen(r.Intn(3))
		case r.Intn(6) == 0:
			return "!(" + condition(depth-1) + ")"
		}
		return fmt.Sprintf("(%s %s %s)", condition(depth-1), []string{"==", "!=", "<", "<=", ">", ">=", "&&", "||", "+"}[r.Intn(9)], condition(depth-1))
	}
	plain := 0
	for _, typ := range []string{"int", "byte", "integer", "logic [3:0]", "int unsigned"} {
		for range 800 {
			e := gen(3)
			if conditions {
				e = condition(3)
			}
			src := "module m; int p; localparam logic [3:0] A = 14, B = 9; localparam byte C = 100; localparam int D = 2000000000; localparam logic signed [3:0] S = -3; logic [7:0] x; initial for (" + typ + " i = 0; i < 9; i++) for (int j = 1; j < 4; j++) x[" + e + "] = 1; endmodule"
			m, _ := model(t, src)
			var at *Scope
			var index ast.Expr
			def, _ := m.comp.Lookup("m")
			c := &checker{m: m, quiet: true}
			ast.Inspect(def.Decl, func(n ast.Node) bool {
				if x, ok := n.(*ast.For); ok {
					at, _ = m.ScopeOf(x)
				}
				if x, ok := n.(*ast.Index); ok && index == nil {
					index = x.Index
				}
				return true
			})
			if at == nil || index == nil {
				t.Fatal(src)
			}
			vars := loopVars(at, []ast.Expr{index})
			if len(vars) == 0 {
				continue
			}
			es := c.plainIndexes(at, []ast.Expr{index}, vars)
			if conditions {
				es = []*indexExpr{c.plainCondition(at, index, vars)}
			}
			if es == nil || es[0] == nil {
				continue
			}
			for i := range int64(9) {
				for j := int64(1); j < 4; j++ {
					env := c.loopEnv(2)
					var vals []int64
					for _, v := range vars {
						k := i
						if v.Name == "j" {
							k = j
						}
						vals = append(vals, k)
						env.Vars[v] = intConst(svint.FromInt64(32, k).AsSigned())
					}
					got, ok := es[0].value(vals)
					if !ok {
						continue
					}
					plain++
					if want, ok := c.evalIndex(at, index, env); !ok || got != want && !(conditions && got != 0 && want != 0) {
						t.Fatalf("%s i = %d, j = %d: %s is %d, the evaluator gives %d, %v", typ, i, j, e, got, want, ok)
					}
				}
			}
		}
	}
	if plain < 5000 {
		t.Errorf("only %d values from plain arithmetic", plain)
	}
}

func TestAddSpan(t *testing.T) {
	var out []span
	for _, v := range []int64{0, 1, 2, 5, 6, 4} {
		out = addSpan(out, span{v, v})
	}
	if got := joinSpans(out); !slices.Equal(got, []span{{0, 2}, {4, 6}}) {
		t.Errorf("got %v", got)
	}
}
