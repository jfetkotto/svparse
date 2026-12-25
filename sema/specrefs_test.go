package sema

import (
	"slices"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/internal/specgen"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

// What the name check follows from a declaration is what the binder follows,
// and what LRM 26.3 says the name is: a class declared below in the scope is
// passed over for one further out.
func TestChecksFollowWhatTheBinderDoes(t *testing.T) {
	n := 1000
	if testing.Short() {
		n = 100
	}
	compared, hidden := 0, 0
	for seed := range n {
		g := specgen.New(int64(seed))
		src := g.Source()
		toks, _ := preprocessor.Preprocess("r.sv", src, nil)
		f, errs := parser.Parse("r.sv", toks)
		if len(errs) != 0 {
			t.Fatalf("%s\n%v", src, errs)
		}
		c := NewCompilation(Options{SingleUnit: true})
		c.AddFile(f)
		m := c.Model()
		want := map[int][]int{}
		for _, r := range g.Refs {
			want[r.At] = append(want[r.At], r.To)
		}
		if g.Hidden > 0 {
			hidden++
		}
		ast.Inspect(f, func(x ast.Node) bool {
			cl, ok := x.(*ast.Class)
			if !ok || cl.Name == "Base" {
				return true
			}
			s, _ := m.ScopeOf(cl)
			line := cl.Pos().Line + 1
			var checks, binds []int
			at := func(cs *Symbol) int { return cs.Decl.Pos().Line + 1 }
			ast.Inspect(cl, func(x ast.Node) bool {
				var specialized *Scope // where the binder makes an environment
				b := m.probeBinder(s)
				switch x := x.(type) {
				case *ast.Type:
					if x.PackageQualifier == "" || x.Name != "A" {
						return true
					}
					b.resolveType(x)
				case *ast.ScopedName:
					if x.Name == "A" {
						b.typeFromName(x) // "type(C#(i)::A)"
						break
					}
					if x.Name != "V" {
						return true
					}
					be := b.bindSelf(x)
					n, ok := be.(*BName)
					if !ok || n.Sym == nil {
						t.Fatalf("line %d: not bound\n%s", line, specgen.Numbered(src))
					}
					specialized = n.Sym.Scope
				default:
					return true
				}
				var class, member *Symbol
				for _, sym := range refsIn(s, x) {
					if sym.Kind == SymClass {
						class = sym
					} else if sym.Name == "A" || sym.Name == "V" {
						member = sym
					}
				}
				if class == nil || member == nil {
					t.Fatalf("line %d: not followed\n%s", line, specgen.Numbered(src))
				}
				if specialized == nil {
					for ps := range b.probing().given {
						if ps.cs == class.Child {
							specialized = ps.cs
						}
					}
				}
				checks = append(checks, at(class))
				if specialized != nil && specialized == class.Child {
					binds = append(binds, at(class))
				}
				if member.Scope != class.Child && class.Child.Node.(*ast.Class).ExtendsTypes == nil {
					t.Errorf("line %d: the member is of another class\n%s", line, specgen.Numbered(src))
				}
				compared++
				return false
			})
			w := want[line]
			slices.Sort(w)
			slices.Sort(checks)
			slices.Sort(binds)
			if !slices.Equal(checks, w) || !slices.Equal(binds, w) {
				t.Fatalf("seed %d, line %d: the check follows the classes of lines %v and the binder those of %v, want %v\n%s", seed, line, checks, binds, w, specgen.Numbered(src))
			}
			return false
		})
	}
	t.Logf("%d references of %d designs, %d of which pass over a later class", compared, n, hidden)
	if compared == 0 || hidden == 0 {
		t.Error("nothing was compared")
	}
}
