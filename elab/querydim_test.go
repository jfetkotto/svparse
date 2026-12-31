package elab

import "testing"

// The loop's implicit localparam and an override each select a dimension for
// the particular scope in which the call is made (LRM 27.4, 23.10, 20.7.1).
func TestQueryDimensionInInstance(t *testing.T) {
	const branch = `module m #(parameter D=1); int a[2][][4]; if(D==1) initial $display($size(a,2)); endmodule module top; `
	const loop = `module m #(parameter N=1); int a[2][][4]; for(genvar j=0;j<N;j++) begin:g initial $display($size(a,2)); end endmodule module top; `
	const assign = `module m #(parameter D=1, K=2); int a[2][][4]; if(D==1) begin:g initial begin int x; x=$size(a,K); end end endmodule module top; `
	const comb = `module m #(parameter D=1, K=2); int a[2][][4]; if(D==1) begin:g int x; always_comb x=$size(a,K); end endmodule module top; `
	const init = `module m #(parameter D=1, K=2); int a[2][][4]; if(D==1) begin:g int x=$size(a,K); end endmodule module top; `
	const iter = `module m #(parameter D=1); int item[2][][4]; int v[2][3][4]; if(D==1) begin:g initial begin int x; x = v.sum() with ($size(item,2)); end end endmodule module top; m #(1) u(); endmodule`
	const iterBad = `module m #(parameter D=1); int item[3][4]; int v[2][3][]; if(D==1) begin:g initial begin int x; x = v.sum() with ($size(item,2)); end end endmodule module top; m #(1) u(); endmodule`
	for _, tc := range []struct {
		src  string
		want int
	}{
		{iter, 0},
		{iterBad, 1},
		{assign + "m #(1) u(); endmodule", 1},
		{assign + "m #(2) u(); endmodule", 0},
		{assign + "m #(1,3) u(); endmodule", 0},
		{comb + "m #(1) u(); endmodule", 1},
		{comb + "m #(2) u(); endmodule", 0},
		{comb + "m #(1,3) u(); endmodule", 0},
		{init + "m #(1) u(); endmodule", 1},
		{init + "m #(2) u(); endmodule", 0},
		{init + "m #(1,3) u(); endmodule", 0},
		{branch + "m #(2) u(); endmodule", 0},
		{branch + "m #(1) u(); endmodule", 1},
		{loop + "m #(0) u(); endmodule", 0},
		{loop + "m #(1) u(); endmodule", 1},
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
