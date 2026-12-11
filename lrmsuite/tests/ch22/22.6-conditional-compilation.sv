// lrm: 22.6
// expect: pass
`define A
module m;
`ifdef A
  int a;
`else
  int b;
`endif
`ifndef B
  int c;
`endif
`ifdef B
  int d;
`elsif A
  int e;
`else
  int f;
`endif
`ifdef (A)
  int g;
`endif
`ifdef (A || B)
  int i;
`endif
`ifdef A
  `ifdef B
    int j;
  `else
    int k;
  `endif
`endif
  initial begin a = 1; c = 1; e = 1; k = 1; end
endmodule
