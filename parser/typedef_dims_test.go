package parser

import (
	"strings"
	"testing"

	"github.com/jfetkotto/svparse/v2/ast"
)

// The unpacked dimensions after a typedef's name make it an array type (LRM
// 6.18); they must not be skipped with the rest of the header.
func TestTypedefUnpackedDims(t *testing.T) {
	body := moduleBody(t, `typedef rec_t list_t [3];
typedef rec_t span_t [3-1:0];
typedef int dyn_t [];
typedef int q_t [$];
typedef int map_t [int];
typedef int grid_t [2][3];
typedef logic [7:0] byte_t [4];
typedef struct { int a; } recs_t [2];
typedef logic [7:0] plain_t;`)
	want := []struct {
		name string
		dims int
	}{{"list_t", 1}, {"span_t", 1}, {"dyn_t", 1}, {"q_t", 1}, {"map_t", 1}, {"grid_t", 2}, {"byte_t", 1}, {"recs_t", 1}, {"plain_t", 0}}
	if len(body) != len(want) {
		t.Fatalf("got %d declarations, want %d: %+v", len(body), len(want), body)
	}
	for i, w := range want {
		td, ok := body[i].(*ast.Typedef)
		if !ok || td.Name != w.name || len(td.UnpackedDims) != w.dims {
			t.Errorf("%d: got %+v, want %s with %d dims", i, body[i], w.name, w.dims)
			continue
		}
		if w.name == "dyn_t" {
			continue // "[]" has no expression
		}
		for _, d := range td.UnpackedDims {
			if d.LeftExpr == nil && !d.Wildcard {
				t.Errorf("%s: a dimension's expression was not parsed: %+v", w.name, d)
			}
		}
	}
	// The packed part of byte_t stays on the type.
	if a := body[6].(*ast.Typedef).Underlying.(*ast.TypeAlias); len(a.Type.PackedDims) != 1 {
		t.Errorf("byte_t lost its packed dimension: %+v", a.Type)
	}
	if _, ok := body[7].(*ast.Typedef).Underlying.(*ast.Struct); !ok {
		t.Errorf("recs_t is not a struct typedef: %+v", body[7])
	}
}

func TestTypedefUnpackedDimsDump(t *testing.T) {
	f, _ := parseDecls(t, "module m; typedef rec_t list_t [3]; endmodule")
	if got := ast.Dump(f); !strings.Contains(got, "(typedef list_t [3]") {
		t.Errorf("dump lacks the dimension:\n%s", got)
	}
}

func TestTypedefUnpackedDimsRecover(t *testing.T) {
	f, errs := parseSrc(t, "module top;\ntypedef rec_t list_t [3]\nlogic done;\nendmodule")
	if len(errs) == 0 {
		t.Fatal("expected an error for the missing ';'")
	}
	body := f.Decls[0].(*ast.Container).Body
	if len(body) != 2 {
		t.Fatalf("want the typedef and done, got %+v", body)
	}
}
