// lrm: 11.5.3
// expect: pass
module m;
  logic [7:0] a [4];
  int i;
  wire [7:0] w [4];
  assign w[0] = 8'h0;
  assign w[1][3:0] = 4'h1;
  initial a[i] = 8'h1;
endmodule
