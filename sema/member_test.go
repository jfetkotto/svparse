package sema

import (
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// memberSelects returns each member select of the module body's expressions
// with the scope it is written in.
func memberSelects(t *testing.T, src string) (*Model, []*ast.MemberSelect, *Scope) {
	t.Helper()
	c := NewCompilation(Options{})
	f := parseFile(t, "m.sv", src)
	c.AddFile(f)
	m := c.Model()
	var out []*ast.MemberSelect
	var scope *Scope
	ast.Inspect(f, func(n ast.Node) bool {
		if sc, ok := m.ScopeOf(n); ok {
			scope = sc
		}
		if ms, ok := n.(*ast.MemberSelect); ok {
			out = append(out, ms)
		}
		return true
	})
	return m, out, scope
}

// A class member selected through a handle is the member's symbol (LRM 8.5),
// found even though two classes use the name; a struct field has none.
func TestMemberSymbolOfClassMember(t *testing.T) {
	m, sels, scope := memberSelects(t, `
class a; int x; endclass
class b; int x; endclass
module m;
  typedef struct { int x; } s_t;
  a ha = new; b hb = new; s_t st;
  initial begin ha.x = 1; hb.x = 2; st.x = 3; end
endmodule`)
	if len(sels) != 3 {
		t.Fatalf("got %d member selects", len(sels))
	}
	sa, _ := m.MemberSymbol(scope, sels[0])
	sb, _ := m.MemberSymbol(scope, sels[1])
	if sa == nil || sb == nil || sa == sb {
		t.Fatalf("each handle's x is its own class's member: %v %v", sa, sb)
	}
	if got, known := m.MemberSymbol(scope, sels[2]); got != nil || !known {
		t.Errorf("a struct field is known but not a symbol, got %v, %v", got, known)
	}
}

// The member's own position is recorded.
func TestMemberSelectRecordsMemberPosition(t *testing.T) {
	_, sels, _ := memberSelects(t, "module m; int a; initial a.\n  bb = 1; endmodule")
	if len(sels) == 0 || sels[0].MemberLine != 1 || sels[0].MemberCharacter != 2 {
		t.Fatalf("got %+v", sels)
	}
}

// A hierarchical name through an instance is the signal it names (LRM 23.6).
func TestMemberSymbolOfHierarchicalName(t *testing.T) {
	m, sels, scope := memberSelects(t, `
module leaf; logic sig; endmodule
module top;
  leaf u();
  initial u.sig = 1;
endmodule`)
	if len(sels) != 1 {
		t.Fatalf("got %d member selects", len(sels))
	}
	if sym, _ := m.MemberSymbol(scope, sels[0]); sym == nil || sym.Name != "sig" {
		t.Errorf("got %v, want sig", sym)
	}
	if n := len(m.UpwardRefs()); n != 0 {
		t.Errorf("binding left %d upward references", n)
	}
}

// A select on something whose type is unknown is not known to be anything.
func TestMemberSymbolUnknownOnUnresolvedType(t *testing.T) {
	m, sels, scope := memberSelects(t, "module m;\n  nosuch_t h;\n  initial h.x = 1;\nendmodule")
	if sym, known := m.MemberSymbol(scope, sels[0]); sym != nil || known {
		t.Errorf("got %v, %v; want nil, false", sym, known)
	}
}
