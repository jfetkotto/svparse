// lrm: 11.5.1
// expect: pass
module m;
  logic [7:0] v;
  int i;
  logic r;
  initial begin i = 9; r = v[i]; end
endmodule
