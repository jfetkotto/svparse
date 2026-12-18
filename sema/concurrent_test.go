package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/parser"
	"github.com/jfetkotto/svparse/v2/preprocessor"
)

type each func(ast.Node)

func (f each) Visit(n ast.Node) ast.Visitor {
	if n != nil {
		f(n)
	}
	return f
}

func FuzzQuery(f *testing.F) {
	// A class that is its own base through a typedef or a qualified name (LRM 8.13).
	f.Add("package p; typedef class A; typedef A T; class A extends T; int x; function new(); super.new(); x = super.x; endfunction endclass typedef class B; class C extends p::B; endclass class B extends C; endclass endpackage module m; p::A a = new; initial a.x = 1; endmodule")
	f.Add("module m; typedef struct packed {logic [3:0] a;} s_t; s_t s = '{default: 1}; int q[$]; initial q = q.find(it) with (it.index > top.u.x + s.a); endmodule")
	f.Add("class c; c next; int v; endclass module m; c h; localparam P = P + 1; initial h.next.v += $bits(nope_t) + a.b.c; endmodule")
	f.Fuzz(func(t *testing.T, src string) {
		toks, _ := preprocessor.Preprocess("f.sv", src, nil)
		file, _ := parser.Parse("f.sv", toks)
		c := NewCompilation(Options{})
		c.AddFile(file)
		m := c.Model()
		in := m.NewInstance(nil)
		budget := 2000
		for _, d := range file.Decls {
			s, ok := m.ScopeOf(d)
			if !ok {
				continue
			}
			ast.Walk(each(func(n ast.Node) {
				if e, ok := n.(ast.Expr); ok && budget > 0 {
					budget--
					be, _ := m.Query(s, e)
					m.QueryAssign(s, be.Type(), e)
					m.QueryAssign(s, nil, e)
					in.Query(s, e)
				}
			}), d)
		}
	})
}
