package elab

import "testing"

// The loop's implicit localparam and an override each select a dimension for
// the particular scope in which the call is made (LRM 27.4, 23.10, 20.7.1).
func TestQueryDimensionInInstance(t *testing.T) {
	for _, tc := range []struct {
		src  string
		want int
	}{
		{`module top; int a[2][][4]; for(genvar j=1;j<=3;j++) begin:g initial $display($size(a,j)); end endmodule`, 1},
		{`module top; int a[2][][4]; for(genvar j=1;j<=3;j+=2) begin:g initial $display($size(a,j)); end endmodule`, 0},
		{`module m #(parameter D=1); int a[2][][4]; initial $display($size(a,D)); endmodule module top; m #(2) u(); m #(3) v(); endmodule`, 1},
		{`module m #(parameter D=2); int a[2][][4]; initial $display($size(a,D)); endmodule module top; m #(1) u(); endmodule`, 0},
		{`module m #(parameter D=2); int a[2][][4]; initial $display($size(a,D)); endmodule module top; m u(); endmodule`, 1},
	} {
		ds := judgedFrom(t, tc.src, "top", false)
		if len(ds) != tc.want || len(ds) > 0 && ds[0].Clause != "20.7.1" {
			t.Errorf("%s: want %d 20.7.1 errors, got %v", tc.src, tc.want, ds)
		}
	}
}
