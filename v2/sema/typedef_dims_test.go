package sema

import "testing"

// A typedef with unpacked dimensions after its name is an array of its
// underlying type, the last dimension innermost (LRM 6.18, 7.4.2).
func TestTypedefUnpackedDimsResolve(t *testing.T) {
	m, c := model(t, `package p;
  typedef struct { int a; int b; } rec_t;
  typedef rec_t list_t [3];
  typedef int grid_t [2][3];
  typedef logic [7:0] byte_t [4];
  typedef struct { int a; } recs_t [2];
  typedef int dyn_t [];
  localparam int N = 5;
  typedef int sized_t [N-1:0];
  list_t l; grid_t g; byte_t b; recs_t r; dyn_t d; sized_t s;
endpackage
`)
	pk := defScope(t, m, c, "p")
	typeOf := func(name string) Type {
		sym, ok := pk.Own(name)
		if !ok {
			t.Fatalf("no %s", name)
		}
		ty, ds := m.TypeOf(sym)
		if len(ds) != 0 {
			t.Errorf("%s: %v", name, ds)
		}
		return Resolve(ty)
	}
	if ua, ok := typeOf("l").(*UnpackedArray); !ok || ua.Range.Size() != 3 || Resolve(ua.Elem).String() == "" {
		t.Errorf("list_t = %v", typeOf("l"))
	} else if _, ok := Resolve(ua.Elem).(*Struct); !ok {
		t.Errorf("list_t element = %v", ua.Elem)
	}
	if ua, ok := typeOf("g").(*UnpackedArray); !ok || ua.Range.Size() != 2 {
		t.Errorf("grid_t = %v", typeOf("g"))
	} else if in, ok := Resolve(ua.Elem).(*UnpackedArray); !ok || in.Range.Size() != 3 {
		t.Errorf("grid_t inner = %v", ua.Elem)
	}
	if ua, ok := typeOf("b").(*UnpackedArray); !ok || ua.Range.Size() != 4 || widthOf(ua.Elem) != 8 {
		t.Errorf("byte_t = %v", typeOf("b"))
	}
	if ua, ok := typeOf("r").(*UnpackedArray); !ok || ua.Range.Size() != 2 {
		t.Errorf("recs_t = %v", typeOf("r"))
	}
	if _, ok := typeOf("d").(*DynamicArray); !ok {
		t.Errorf("dyn_t = %v", typeOf("d"))
	}
	if ua, ok := typeOf("s").(*UnpackedArray); !ok || ua.Range.Size() != 5 {
		t.Errorf("sized_t = %v", typeOf("s"))
	}
}
