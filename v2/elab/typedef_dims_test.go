package elab

import (
	"strings"
	"testing"
)

func TestTypedefUnpackedDims(t *testing.T) {
	src := `
package p;
  typedef struct { int a; int b; } st_E;
  typedef st_E ty_List  [3-1:0];
  typedef st_E ty_List2 [3];

  localparam ty_List  V1 = '{'{a:1,b:2}, '{a:1,b:2}, '{a:1,b:2}};
  localparam st_E     V2 [3] = '{3{'{a:1,b:2}}};
  localparam st_E     V3 [3] = '{'{a:1,b:2}, '{a:1,b:2}, '{a:1,b:2}};
  localparam ty_List2 V4 = '{3{'{a:1,b:2}}};
  localparam int      V5 [3] = '{3{7}};
  localparam ty_List  V6 = '{default:'{a:1,b:2}};

  function automatic ty_List2 make3();
    make3 = '{3{'{a:4,b:5}}};
  endfunction
  localparam ty_List2 V7 = make3();
endpackage
module top;
  if (p::V1[1].a == 1) begin : la_1 end
  if (p::V2[1].a == 1) begin : la_2 end
  if (p::V3[1].a == 1) begin : la_3 end
  if (p::V4[1].a == 1) begin : la_4 end
  if (p::V5[1] == 7)   begin : la_5 end
  if (p::V6[1].a == 1) begin : la_6 end
  if (p::V7[2].b == 5) begin : la_7 end
endmodule
`
	d := mustElab(t, src, Options{Tops: []string{"top"}})
	var names []string
	for _, c := range d.Tops[0].Children {
		names = append(names, c.Name)
	}
	if got := strings.Join(names, " "); got != "la_1 la_2 la_3 la_4 la_5 la_6 la_7" {
		t.Errorf("blocks: %s", got)
	}
}
