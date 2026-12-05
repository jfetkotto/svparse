package elab

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
	"github.com/jfetkotto/svparse/v2/diag"
)

// portList prints an unresolved node's connections as "name=expr" ("=expr"
// for a positional one, "name=" for an open one).
func portList(n *Node) string {
	var parts []string
	for _, b := range n.Ports {
		e := ""
		if b.Expr != nil {
			e = ast.ExprString(b.Expr)
		}
		parts = append(parts, b.Name+"="+e)
	}
	return strings.Join(parts, " ")
}

func hasCode(ds []diag.Diagnostic, code string) int {
	k := 0
	for _, d := range ds {
		if d.Code == code {
			k++
		}
	}
	return k
}

func TestUnresolvedInstance(t *testing.T) {
	src := `
module top (input a, output y, inout p);
  wire n;
  cellx #(.W(3)) u_cell (.A(a), .Z(n), .PAD(p));
  assign y = n;
endmodule
`
	d, ds := elaborate(t, src, Options{KeepUnresolved: true})
	if hasCode(ds, diag.CodeUnknownModule) != 1 || len(ds) != 1 {
		t.Fatalf("want one unknown-module error, got %v", ds)
	}
	u := d.Tops[0].Child("u_cell")
	if u == nil {
		t.Fatal("u_cell was dropped")
	}
	if u.Kind != KindUnresolved || u.ModuleName != "cellx" || u.Def != nil || u.Scope != nil || u.Path() != "top.u_cell" {
		t.Fatalf("node: kind %d module %q path %s", u.Kind, u.ModuleName, u.Path())
	}
	if len(u.Overrides) != 1 || u.Overrides[0].Name != "W" || ast.ExprString(u.Overrides[0].Expr) != "3" {
		t.Errorf("overrides: %+v", u.Overrides)
	}
	if got := portList(u); got != "A=a Z=n PAD=p" {
		t.Errorf("ports: %s", got)
	}
	for _, b := range u.Ports {
		if b.Port != nil || b.Kind != ConnNamed {
			t.Errorf("port %s: %+v", b.Name, b)
		}
	}
	if d.Count != 2 {
		t.Errorf("count %d", d.Count)
	}
}

func TestUnresolvedOff(t *testing.T) {
	d, ds := elaborate(t, "module top; wire a; cellx u (.A(a)); endmodule\n", Options{})
	if hasCode(ds, diag.CodeUnknownModule) != 1 || len(d.Tops[0].Children) != 0 {
		t.Fatalf("option off: %v, %d children", ds, len(d.Tops[0].Children))
	}
}

func TestUnresolvedArray(t *testing.T) {
	d, _ := elaborate(t, "module top; wire [2:0] a; cellx u [2:0] (.A(a)); endmodule\n", Options{KeepUnresolved: true})
	var names []string
	for _, c := range d.Tops[0].Children {
		if c.Kind != KindUnresolved || portList(c) != "A=a" {
			t.Errorf("%s: kind %d ports %s", c.Name, c.Kind, portList(c))
		}
		names = append(names, c.Name)
	}
	if got := strings.Join(names, " "); got != "u[2] u[1] u[0]" {
		t.Errorf("elements: %s", got)
	}
}

func TestUnresolvedConnections(t *testing.T) {
	src := `
module top;
  wire a, n, p, q, r;
  cellx u1 (a, n, p);
  cellx u2 (a, , p);
  cellx u3 (.q, .r(), .*);
  cellx #(4, 5) u4 ();
endmodule
`
	d, ds := elaborate(t, src, Options{KeepUnresolved: true})
	if hasCode(ds, diag.CodeUnknownModule) != 4 || len(ds) != 4 {
		t.Fatalf("diagnostics %v", ds)
	}
	top := d.Tops[0]
	for _, c := range []struct{ name, want string }{
		{"u1", "=a =n =p"},
		{"u2", "=a = =p"},
		{"u3", "q=q r="},
		{"u4", ""},
	} {
		if got := portList(top.Child(c.name)); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
	if b := top.Child("u1").Ports; b[0].Kind != ConnPositional {
		t.Errorf("u1 kind %d", b[0].Kind)
	}
	if b := top.Child("u3").Ports; b[0].Kind != ConnImplicit || b[1].Kind != ConnNone {
		t.Errorf("u3 kinds %d %d", b[0].Kind, b[1].Kind)
	}
	if ov := top.Child("u4").Overrides; len(ov) != 2 || ov[0].Name != "" || ast.ExprString(ov[1].Expr) != "5" {
		t.Errorf("u4 overrides %+v", ov)
	}
}

func TestUnresolvedImplicitNets(t *testing.T) {
	src := "module top; cellx u (.A(ext), .B(ext2[0])); endmodule\n"
	d, _ := elaborate(t, src, Options{KeepUnresolved: true})
	nets := d.Tops[0].ImplicitNets
	if len(nets) != 1 || nets[0].Name != "ext" {
		t.Errorf("implicit nets %+v", nets)
	}
	_, ds := elaborate(t, src, Options{KeepUnresolved: true, DefaultNettype: "none"})
	if hasCode(ds, diag.CodeUndeclared) == 0 {
		t.Errorf("default_nettype none: %v", ds)
	}
}

func TestUnresolvedWalk(t *testing.T) {
	src := `
module leaf (input i); endmodule
module top;
  wire a;
  cellx u (.A(a));
  genvar k;
  for (k = 0; k < 2; k++) begin : g
    cellx v (a);
    leaf w (.i(a));
  end
endmodule
bind cellx leaf b (.i(1'b0));
`
	d, _ := elaborate(t, src, Options{KeepUnresolved: true, Tops: []string{"top"}})
	k := 0
	d.Walk(func(n *Node) bool {
		if n.Kind == KindUnresolved {
			k++
			_ = n.SpecializationKey()
		}
		return true
	})
	if k != 3 {
		t.Errorf("walked %d unresolved nodes", k)
	}
	if ref, ok := d.ResolveHier([]string{"top", "g[1]", "v"}); !ok || ref.Node.Kind != KindUnresolved {
		t.Errorf("ResolveHier: %+v %v", ref, ok)
	}
	if _, ok := d.ResolveHier([]string{"top", "u", "x"}); ok {
		t.Error("resolved a name inside a black box")
	}
}
